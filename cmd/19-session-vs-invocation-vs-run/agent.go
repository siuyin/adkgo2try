package main

import (
	"context"
	"fmt"
	"iter"
	"log"

	"github.com/google/uuid"
	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/runner"
	"google.golang.org/adk/v2/session"
	"google.golang.org/genai"
)

func runIDInspector(name string) func(ctx agent.InvocationContext) iter.Seq2[*session.Event, error] {
	return func(ctx agent.InvocationContext) iter.Seq2[*session.Event, error] {
		return func(yield func(*session.Event, error) bool) {
			var sessionID string
			if sess := ctx.Session(); sess != nil {
				sessionID = sess.ID()
			}
			invocationID := ctx.InvocationID()

			// Simulate two internal steps/node runs within a single invocation.
			for step := 1; step <= 2; step++ {
				runID := uuid.NewString()[:8]
				msg := fmt.Sprintf(
					"agent=%s step=%d | sessionID=%s | invocationID=%s | runID=%s",
					name, step, sessionID, invocationID, runID,
				)
				fmt.Println(msg)

				ev := session.NewEvent(ctx, invocationID)
				ev.Author = name
				ev.Content = genai.NewContentFromText(msg, genai.RoleModel)

				if !yield(ev, nil) {
					return
				}
			}
		}
	}
}

func main() {
	ctx := context.Background()
	const appName = "id_demo_app"
	const userID = "user_1"
	const agentName = "inspector"

	inspectorAgent, err := agent.New(agent.Config{
		Name:        agentName,
		Description: "Shows SessionID vs InvocationID vs runID",
		Run:         runIDInspector(agentName),
	})
	if err != nil {
		log.Fatalf("create agent: %v", err)
	}

	sessionService := session.InMemoryService()
	created, err := sessionService.Create(ctx, &session.CreateRequest{
		AppName: appName,
		UserID:  userID,
	})
	if err != nil {
		log.Fatalf("create session: %v", err)
	}
	sessID := created.Session.ID()

	r, err := runner.New(runner.Config{
		AppName:        appName,
		Agent:          inspectorAgent,
		SessionService: sessionService,
	})
	if err != nil {
		log.Fatalf("create runner: %v", err)
	}

	for turn, prompt := range []string{"First turn", "Second turn", "Third turn"} {
		fmt.Printf("--- Turn %d (%s) ---\n", turn+1, prompt)
		userMsg := genai.NewContentFromText(prompt, genai.RoleUser)
		for _, err := range r.Run(ctx, userID, sessID, userMsg, agent.RunConfig{}) {
			if err != nil {
				log.Fatalf("run error: %v", err)
			}
		}
	}
}
