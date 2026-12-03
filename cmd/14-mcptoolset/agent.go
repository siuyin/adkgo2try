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
	base   http.RoundTripper
	header string
	value  string
}

func (t *headerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.Header.Set(t.header, t.value)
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
			//header: "X-Tavily-Access-Mode",
			//value:  "keyless",
			header: "Authorization",
			value:  "Bearer " + dflt.EnvString("TAVILY_API_KEY", "your-api-key"),
		},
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
