package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/siuyin/dflt"
	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/cmd/launcher"
	"google.golang.org/adk/v2/cmd/launcher/full"
	"google.golang.org/adk/v2/memory"
	"google.golang.org/adk/v2/model/gemini"
	"google.golang.org/adk/v2/session"
	"google.golang.org/adk/v2/session/compaction"
	"google.golang.org/adk/v2/session/database"
	"google.golang.org/adk/v2/tool"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	// Try MODEL=gemini-4-live go run ./cmd/01-get-started, or MODEL=gemini-3.8-live and click on the phone icon in ADK webui.
	modelName := dflt.EnvString("MODEL", "gemini-3.5-flash-lite")
	ctx := context.Background()
	model, _ := gemini.NewModel(ctx, modelName, nil)
	a, _ := llmagent.New(llmagent.Config{
		Name:        "researcher",
		Model:       model,
		Instruction: "You help users research topics thoroughly.",
		//Tools:       []tool.Tool{geminitool.GoogleSearch{}},
		Tools:     []tool.Tool{},
		OutputKey: "user:research_notes",
	})

	sessSvc, err := sqliteSessSvc()
	if err != nil {
		log.Fatal(err)
	}

	compactionCfg := &compaction.Config{
		CompactionInterval: 2,
		OverlapSize:        1,
	}

	config := &launcher.Config{
		//SessionService: session.InMemoryService(),
		SessionService: sessSvc,
		Compaction:     compactionCfg,
		MemoryService:  memory.InMemoryService(),
		AgentLoader:    agent.NewSingleLoader(a),
	}

	l := full.NewLauncher()
	if err := l.Execute(ctx, config, os.Args[1:]); err != nil {
		log.Fatalf("Run failed: %v\n\n%s", err, l.CommandLineSyntax())
	}
}

func sqliteSessSvc() (session.Service, error) {
	gormLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
		},
	)

	db, err := gorm.Open(sqlite.Open("test.db"), &gorm.Config{Logger: gormLogger})
	sessSvc, err := database.NewSessionServiceFromDB(db)
	//sessSvc, err := database.NewSessionService(sqlite.Open("test.db"),
	//&gorm.Config{Logger: gormLogger})
	if err != nil {
		return nil, err
	}

	if err := database.AutoMigrate(sessSvc); err != nil {
		return nil, err
	}

	if err := purgeOldSessions(sessSvc, "researcher", "user", dflt.EnvString("MAX_SESSION_AGE", "72h")); err != nil {
		return nil, err
	}

	if err := db.WithContext(context.Background()).Exec("VACUUM").Error; err != nil {
		return nil, err
	}

	return sessSvc, nil
}

func purgeOldSessions(svc session.Service, appName string, userID string, maxAgeStr string) error {
	maxAge, err := time.ParseDuration(maxAgeStr)
	if err != nil {
		return err
	}

	ctx := context.Background()
	listResp, err := svc.List(ctx, &session.ListRequest{
		AppName: appName,
		UserID:  userID,
	})
	if err != nil {
		return err
	}

	cutoff := time.Now().Add(-maxAge)
	for _, s := range listResp.Sessions {
		if s.LastUpdateTime().Before(cutoff) {
			err := svc.Delete(ctx, &session.DeleteRequest{
				AppName:   appName,
				UserID:    userID,
				SessionID: s.ID(),
			})
			if err != nil {
				return err
			}
		}
	}

	return nil
}
