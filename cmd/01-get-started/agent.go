package main

import (
	"context"
	"log"
	"os"

	"github.com/siuyin/dflt"
	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/cmd/launcher"
	"google.golang.org/adk/v2/cmd/launcher/full"
	"google.golang.org/adk/v2/model/gemini"
	"google.golang.org/adk/v2/tool"
)

func main() {
	modelName := dflt.EnvString("MODEL", "gemini-3.5-flash-lite")
	ctx := context.Background()
	model, _ := gemini.NewModel(ctx, modelName, nil)
	a, _ := llmagent.New(llmagent.Config{
		Name:        "researcher",
		Model:       model,
		Instruction: "You help users research topics thoroughly.",
		//Tools:       []tool.Tool{geminitool.GoogleSearch{}},
		Tools: []tool.Tool{},
	})
	config := &launcher.Config{
		AgentLoader: agent.NewSingleLoader(a),
	}

	l := full.NewLauncher()
	if err := l.Execute(ctx, config, os.Args[1:]); err != nil {
		log.Fatalf("Run failed: %v\n\n%s", err, l.CommandLineSyntax())
	}
}
