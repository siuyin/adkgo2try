package main

import (
	"context"
	"fmt"
	"iter"
	"log"
	"os"

	"github.com/google/uuid"
	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/cmd/launcher"
	"google.golang.org/adk/v2/cmd/launcher/full"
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
				fmt.Printf("\n%s\n", msg)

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
	const agentName = "inspector"

	inspectorAgent, err := agent.New(agent.Config{
		Name:        agentName,
		Description: "Shows SessionID vs InvocationID vs runID",
		Run:         runIDInspector(agentName),
	})
	if err != nil {
		log.Fatalf("create agent: %v", err)
	}

	config := &launcher.Config{
		SessionService: session.InMemoryService(),
		AgentLoader:    agent.NewSingleLoader(inspectorAgent),
	}

	l := full.NewLauncher()
	if err := l.Execute(ctx, config, os.Args[1:]); err != nil {
		log.Fatalf("run failed: %v\n\n%s", err, l.CommandLineSyntax())
	}
}
