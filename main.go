package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Input struct {
	Name string `json:"name" jsonSchema:"The name of the person to tell the greeting to"`
}

type Output struct {
	Greeting string `json:"greeting" jsonSchema:"The greeting to tell the user"`
}

func sayHi(ctx context.Context, req *mcp.CallToolRequest, input Input) (
	*mcp.CallToolResult,
	Output,
	error,
) {
	return nil, Output{Greeting: fmt.Sprintf("HI %v", input.Name)}, nil
}

func main() {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "greeter",
		Version: "v1.0.0",
	}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Title:       "Greeter",
		Name:        "Greeter Tool",
		Description: "Greets the user with a greeting",
	}, sayHi)

	handler := mcp.NewStreamableHTTPHandler((func(r *http.Request) *mcp.Server {
		return server
	}), nil)

	if err := http.ListenAndServe("localhost:8080", handler); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
