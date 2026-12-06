package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/siuyin/dflt"
	"google.golang.org/genai"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/cmd/launcher"
	"google.golang.org/adk/v2/cmd/launcher/full"
	"google.golang.org/adk/v2/model/gemini"
	"google.golang.org/adk/v2/tool"
	"google.golang.org/adk/v2/tool/functiontool"
)

type CityArgs struct {
	City string `json:"city"`
}

func main() {
	ctx := context.Background()

	// 1. Setup the model.
	// Note: Authentication is handled via GOOGLE_API_KEY environment variable.
	modelName := dflt.EnvString("MODEL", "gemini-3.5-flash-lite")
	model, err := gemini.NewModel(ctx, modelName, &genai.ClientConfig{
		APIKey: os.Getenv("GOOGLE_API_KEY"),
	})
	if err != nil {
		log.Fatalf("Failed to create model: %v", err)
	}

	weatherTool, err := functiontool.New[CityArgs, map[string]any](
		functiontool.Config{
			Name:        "get_weather",
			Description: "Retrieves the current weather report for a specified city.",
		},
		func(ctx agent.Context, args CityArgs) (map[string]any, error) {
			wthr, err := weatherAPI(args.City)
			if err != nil {
				return map[string]any{
					"status":        "error",
					"error_message": error(err),
				}, nil
			}
			return map[string]any{
				"status": "success",
				"report": wthr,
			}, nil
		},
	)
	if err != nil {
		log.Fatalf("Failed to create get_weather tool: %v", err)
	}

	currentTimeTool, err := functiontool.New[CityArgs, map[string]any](
		functiontool.Config{
			Name:        "get_current_time",
			Description: "Returns the current time in a specified city.",
		},
		func(ctx agent.Context, args CityArgs) (map[string]any, error) {
			var tzIdentifier string
			if strings.EqualFold(args.City, "new york") {
				tzIdentifier = "America/New_York"
			} else if strings.EqualFold(args.City, "singapore") {
				tzIdentifier = "Asia/Singapore"
			} else {
				return map[string]any{
					"status":        "error",
					"error_message": "Sorry, I don't have timezone information for " + args.City + ".",
				}, nil
			}

			tz, err := time.LoadLocation(tzIdentifier)
			if err != nil {
				return nil, err
			}

			now := time.Now().In(tz)
			report := "The current time in " + args.City + " is " + now.Format("2006-01-02 15:04:05 MST-0700")
			return map[string]any{
				"status": "success",
				"report": report,
			}, nil
		},
	)
	if err != nil {
		log.Fatalf("Failed to create get_current_time tool: %v", err)
	}

	// 2. Define the agent.
	a, err := llmagent.New(llmagent.Config{
		Name:        "weather_time_agent",
		Model:       model,
		Description: "Agent to answer questions about the time and weather in a city.",
		Instruction: "You are a helpful agent who can answer user questions about the time and weather in a city.",
		Tools: []tool.Tool{
			weatherTool,
			currentTimeTool,
		},
	})
	if err != nil {
		log.Fatalf("Failed to create agent: %v", err)
	}

	// 3. Configure the launcher and run.
	config := &launcher.Config{
		AgentLoader: agent.NewSingleLoader(a),
	}

	l := full.NewLauncher()
	if err = l.Execute(ctx, config, os.Args[1:]); err != nil {
		log.Fatalf("Run failed: %v\n\n%s", err, l.CommandLineSyntax())
	}
}

func weatherAPI(city string) (string, error) {
	const baseURL = "https://api.weatherapi.com/v1/current.json"
	fullURL := fmt.Sprintf("%s?key=%s&q=%s", baseURL, dflt.EnvString("WEATHERAPI_KEY", "your_api_key"), url.PathEscape(city))
	resp, err := http.Get(fullURL)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}

	str := string(b)
	if strings.Contains(str, "error") {
		return "", fmt.Errorf("weather info for %q not found.", city)
	}

	return str, nil
}
