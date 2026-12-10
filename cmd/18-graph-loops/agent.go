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
	a, err := newLoopedWorkflow()
	if err != nil {
		log.Fatal("could not create looped agent workflow: ", err)
	}

	config := &launcher.Config{
		AgentLoader: agent.NewSingleLoader(a),
	}
	l := full.NewLauncher()
	if err = l.Execute(context.Background(), config, os.Args[1:]); err != nil {
		log.Fatalf("Run failed: %v\n\n%s", err, l.CommandLineSyntax())
	}
}

func newLoopedWorkflow() (agent.Agent, error) {
	writerNode := workflow.NewFunctionNode("writer", writeDraft, workflow.NodeConfig{})
	criticNode := workflow.NewFunctionNode("critic", reviewDraft, workflow.NodeConfig{})
	routerNode := workflow.NewEmittingFunctionNode("router", routeVerdict, workflow.NodeConfig{})
	refinerNode := workflow.NewFunctionNode("refiner", refineDraft, workflow.NodeConfig{})
	doneNode := workflow.NewFunctionNode("done", reportDone, workflow.NodeConfig{})

	eb := workflow.NewEdgeBuilder()
	eb.Add(workflow.Start, writerNode)
	eb.Add(writerNode, criticNode)
	eb.Add(criticNode, routerNode)
	eb.AddRoutes(routerNode, map[string]workflow.Node{
		"REFINE": refinerNode,
		"DONE":   doneNode,
	})
	eb.AddRoute(refinerNode, criticNode, workflow.Default) // this is the way to create a loop-back
	//eb.Add(refinerNode, criticNode) // error: could not create looped agent workflow: non-JoinNode fan-in is not yet supported: node "critic" has 2 unconditional incoming edges; use a JoinNode to converge branches. More complex router needing DynamicNode or JoinNode

	return workflowagent.New(workflowagent.Config{
		Name:  "looped_workflow",
		Edges: eb.Build(),
	})
}

type draft struct {
	Text string `json:"text"`
}

type criticResult struct {
	Draft       draft
	Verdict     string   `json:"verdict"`
	Suggestions []string `json:"suggestions"`
}

func writeDraft(_ agent.Context, topic string) (draft, error) {
	return draft{Text: "Draft about " + topic + ": placeholder content"}, nil
}

func reviewDraft(_ agent.Context, d draft) (criticResult, error) {
	if strings.Contains(d.Text, "improved") {
		return criticResult{Draft: d, Verdict: "DONE"}, nil
	}

	return criticResult{
		Draft:   d,
		Verdict: "REFINE",
		Suggestions: []string{"Add more detail.",
			"Mark the text as improved",
		}}, nil
}

func routeVerdict(ctx agent.Context, r criticResult, emit func(*session.Event) error) (any, error) {
	ev := session.NewEvent(ctx, ctx.InvocationID())
	ev.Routes = []string{r.Verdict}
	ev.Output = r
	if err := emit(ev); err != nil {
		return nil, err
	}

	return nil, nil
}

func refineDraft(_ agent.Context, r criticResult) (draft, error) {
	return draft{"improved: " + r.Draft.Text + " incorporating: " + strings.Join(r.Suggestions, ", ")}, nil
}

func reportDone(_ agent.Context, r criticResult) (string, error) {
	return fmt.Sprintf("refinement complete. Final Verdict: %s\nOutput: %q", r.Verdict, r.Draft.Text), nil
}
