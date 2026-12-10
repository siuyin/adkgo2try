package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/workflowagent"
	"google.golang.org/adk/v2/cmd/launcher"
	"google.golang.org/adk/v2/cmd/launcher/full"
	"google.golang.org/adk/v2/session"
	"google.golang.org/adk/v2/workflow"
)

func main() {
	rootAgent, err := newResumeOrRequestInputAgent()
	if err != nil {
		log.Fatalf("failed to create workflow agent: %v", err)
	}

	launcherCfg := &launcher.Config{
		AgentLoader: agent.NewSingleLoader(rootAgent),
	}
	l := full.NewLauncher()

	if err := l.Execute(context.Background(), launcherCfg, os.Args[1:]); err != nil {
		log.Fatalf("Run failed: %v\n\n%s", err, l.CommandLineSyntax())
	}
}

func newResumeOrRequestInputAgent() (agent.Agent, error) {
	rerun := true

	ask := workflow.NewEmittingFunctionNode("ask",
		func(ctx agent.Context, label string, emit func(*session.Event) error) (*float64, error) {
			log.Printf("Run label: %s, invocationID: %s\n", label, ctx.InvocationID())

			reply, err := workflow.ResumeOrRequestInput(ctx, emit, session.RequestInput{
				//InterruptID: "myID-" + uuid.NewString(), Message: "Enter a number", // does not work as rerun from the top generates a fresh new ID
				InterruptID: "numID-" + ctx.InvocationID(), Message: "Enter a number", // works: because invocation id is generated fresh only on a new invocation. It is stable within an invocation.
			})
			if err != nil {
				// ErrNodeInterrupted on first pass — workflow pauses here.
				return nil, err
			}

			num, ok := reply.(float64)
			if !ok {
				return nil, fmt.Errorf("could not parse number")
			}
			log.Printf("After resume or request input. invocationID: %s, runID:%s, userInput: %v\n", ctx.InvocationID(), ctx.RunID(), num)
			num = num + 1

			return &num, nil
		}, workflow.NodeConfig{RerunOnResume: &rerun}) // try rerun=false, the num+1 is skipped

	double := workflow.NewFunctionNode("double",
		func(_ agent.Context, inp *float64) (float64, error) {
			return (*inp) * 2.0, nil
		}, workflow.NodeConfig{})

	return workflowagent.New(workflowagent.Config{
		Name:        "hitl_resume_or_request_input",
		Description: "HITL workflow to resume or request for input",
		Edges:       workflow.Chain(workflow.Start, ask, double),
	})
}
