package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/siuyin/dflt"
	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/cmd/launcher"
	"google.golang.org/adk/v2/cmd/launcher/full"
	"google.golang.org/adk/v2/model/openaimodel"
	"google.golang.org/adk/v2/tool"
	"google.golang.org/adk/v2/tool/functiontool"
	"google.golang.org/genai"
)

func main() {
	ctx := context.Background()
	apiKey := dflt.EnvString("OPENAI_KEY", "none")
	baseURL := dflt.EnvString("BASEURL", "http://localhost:11434/v1")
	modelName := dflt.EnvString("MODEL", "qwen3.5:2b")
	model, err := openaimodel.NewModel(ctx, modelName, &openaimodel.ClientConfig{
		APIKey:  apiKey,
		BaseURL: baseURL,
	})
	if err != nil {
		log.Fatal(err)
	}

	weatherTool, err := functiontool.New(functiontool.Config{
		Name:        "get_weather",
		Description: "Returns the current weather for a given city.",
	}, getWeather)
	if err != nil {
		log.Fatalf("Failed to create tool: %v", err)
	}
	timeTool, err := functiontool.New(functiontool.Config{
		Name:        "get_time",
		Description: "Returns the current time for a given city.",
	}, getTime)
	if err != nil {
		log.Fatalf("Failed to create tool: %v", err)
	}

	a, err := llmagent.New(llmagent.Config{
		Name:        "researcher",
		Model:       model,
		Description: "Researcher using only local knowledge.",
		Instruction: `You are a helful researcher. 
You have access to a weather tool that provides the weather forecast for a given city.
You also have a time tool that provides the current time for a city.
Use the weather tool and/or time tool, if asked about the weather and/or time.
Provide the time report verbatim.
Otherwise, do not guess. If you do not know the answer, reply with "I don't know"`,
		GenerateContentConfig: &genai.GenerateContentConfig{
			ThinkingConfig: &genai.ThinkingConfig{
				ThinkingBudget: new((int32)(dflt.EnvIntMust("THINK_BUDGET", 0))),
			},
		},
		Tools: []tool.Tool{weatherTool, timeTool},
	})
	if err != nil {
		log.Fatal(err)
	}

	config := &launcher.Config{
		AgentLoader: agent.NewSingleLoader(a),
	}

	l := full.NewLauncher()
	if err = l.Execute(ctx, config, os.Args[1:]); err != nil {
		log.Fatalf("Run failed: %v\n\n%s", err, l.CommandLineSyntax())
	}

}

type cityInput struct {
	City string `json:"city"`
}

type toolOutput struct {
	Report string `json:"report"`
}

// getWeather is a stand-in for a real weather API so the sample runs offline
// once the model call returns. It shows a plain Go function surfaced to an
// OpenAI model as a tool via ADK's function-calling support.
func getWeather(_ agent.Context, in cityInput) (toolOutput, error) {
	return toolOutput{
		Report: fmt.Sprintf("It is currently 22°C and sunny in %s.", in.City),
	}, nil
}

func getTime(_ agent.Context, in cityInput) (toolOutput, error) {
	return toolOutput{
		Report: fmt.Sprintf("Current UTC time in %s is: %s", in.City, time.Now().Format(time.RFC1123)),
	}, nil
}
