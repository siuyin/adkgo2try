package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/workflowagent"
	"google.golang.org/adk/v2/cmd/launcher"
	"google.golang.org/adk/v2/cmd/launcher/full"
	"google.golang.org/adk/v2/session"
	"google.golang.org/adk/v2/workflow"
)

func main() {
	fmt.Println("Enter a for hello, anything else for bye.")

	helloNode := workflow.NewFunctionNode("hello_node",
		func(_ agent.Context, s string) (string, error) { return "Hello World! " + s, nil },
		workflow.NodeConfig{},
	)
	byeNode := workflow.NewFunctionNode("bye_node",
		func(_ agent.Context, s string) (string, error) { return "Goodbye! " + s, nil },
		workflow.NodeConfig{},
	)

	// A Dynamic Node can activate nodes via code.
	myWorkflow := workflow.NewDynamicNode("my_workflow",
		func(ctx agent.Context, _ string, _ func(*session.Event) error) (string, error) {
			userContent := strings.TrimSpace(ctx.UserContent().Parts[0].Text)
			if userContent == "a" {
				return workflow.RunNode[string](ctx, helloNode, "hello: "+userContent)
			}

			return workflow.RunNode[string](ctx, byeNode, "Bye: "+userContent)
		},
		workflow.NodeConfig{},
	)

	a, err := workflowagent.New(workflowagent.Config{
		Name:        "root_agent",
		Description: "A minimal dynamic workflow",
		Edges:       workflow.Chain(workflow.Start, myWorkflow),
	})
	if err != nil {
		log.Fatal(err)
	}

	config := &launcher.Config{
		AgentLoader: agent.NewSingleLoader(a),
	}

	l := full.NewLauncher()
	ctx := context.Background()
	if err := l.Execute(ctx, config, os.Args[1:]); err != nil {
		log.Fatalf("Run failed: %v\n\n%s", err, l.CommandLineSyntax())
	}
}
