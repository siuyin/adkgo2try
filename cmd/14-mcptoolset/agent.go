package main

import (
	"context"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/siuyin/dflt"
	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/cmd/launcher"
	"google.golang.org/adk/v2/cmd/launcher/full"
	"google.golang.org/adk/v2/model/gemini"
	"google.golang.org/adk/v2/tool"
	"google.golang.org/adk/v2/tool/mcptoolset"
)

func main() {
	// Try MODEL=gemini-4-live go run ./cmd/14-mcptoolset/, or MODEL=gemini-3.8-live and click on the phone icon in ADK webui.
	modelName := dflt.EnvString("MODEL", "gemini-3.5-flash-lite")
	ctx := context.Background()

	webSearch := searchTool()
	if closer, ok := webSearch.(io.Closer); ok {
		defer closer.Close()
	}

	model, _ := gemini.NewModel(ctx, modelName, nil)
	a, _ := llmagent.New(llmagent.Config{
		Name:  "researcher",
		Model: model,
		Instruction: `You help users research topics thoroughly. 
Always check your available MCP tools to look up live data or perform actions before answering.
If a tool call returns an error, explain the issue clearly to the user instead of guessing.`,
		Toolsets: []tool.Toolset{webSearch},
	})
	config := &launcher.Config{
		AgentLoader: agent.NewSingleLoader(a),
	}

	l := full.NewLauncher()
	if err := l.Execute(ctx, config, os.Args[1:]); err != nil {
		log.Fatalf("Run failed: %v\n\n%s", err, l.CommandLineSyntax())
	}
}

type headerTransport struct {
	base    http.RoundTripper
	headers map[string]string
}

func (t *headerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	for k, v := range t.headers {
		clone.Header[k] = []string{v}
	}
	base := t.base
	if base == nil {
		base = http.DefaultTransport
	}
	return base.RoundTrip(clone)
}

func searchTool() tool.Toolset {
	httpClient := &http.Client{
		Transport: &headerTransport{
			base: http.DefaultTransport,
			headers: map[string]string{
				//"X-Tavily-Access-Mode": "keyless",
				"Authorization":      "Bearer " + dflt.EnvString("TAVILY_API_KEY", "your-api-key"),
				"DEFAULT_PARAMETERS": `{"max_results": 3, "include_raw_content": false}`,
			}},
	}
	tavilyMCP, err := mcptoolset.New(mcptoolset.Config{
		Transport: &mcp.StreamableClientTransport{
			Endpoint:   "https://mcp.tavily.com/mcp/",
			HTTPClient: httpClient,
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	return tavilyMCP
}
