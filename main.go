package main

import (
	"fmt"
	"os"

	"github.com/mark3labs/mcp-go/server"
	"github.com/penjani/trustmrr-mcp-go/tools"
)

func main() {
	apiKey := os.Getenv("TRUSTMRR_API_KEY")
	if apiKey == "" {
		fmt.Fprintf(os.Stderr, "TRUSTMRR_API_KEY environment variable is required\n")
		os.Exit(1)
	}

	s := server.NewMCPServer(
		"trustmrr-mcp",
		"0.1.0",
	)

	tools.Register(s, apiKey)

	if err := server.ServeStdio(s); err != nil {
		fmt.Fprintf(os.Stderr, "server error: %v\n", err)
		os.Exit(1)
	}
}
