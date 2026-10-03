package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	mcpserver "github.com/mark3labs/mcp-go/server"
	"github.com/shotah/github-mcp/server"
	"github.com/shotah/github-mcp/tools"
	"github.com/spf13/cobra"
)

// missingToken is the stderr line and the initialize instructions when no token is set.
const missingToken = "GITHUB_TOKEN is not set" //nolint:gosec // G101: status text naming the unset variable

func main() {
	var apiBase string
	cmd := &cobra.Command{
		Use:   "github-mcp",
		Short: "GitHub issues, pulls, and checks over MCP stdio",
		RunE: func(_ *cobra.Command, _ []string) error {
			token := os.Getenv("GITHUB_TOKEN")
			if token == "" {
				token = os.Getenv("GH_TOKEN")
			}
			return run(apiBase, token)
		},
	}
	cmd.Flags().StringVar(&apiBase, "api-base", "", "GitHub API base URL (default https://api.github.com)")
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// run serves the catalog. With no token it still finishes initialize and publishes nothing.
func run(apiBase, token string) error {
	s, n, err := build(apiBase, token)
	if err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, startupNote(n))
	return mcpserver.ServeStdio(s, mcpserver.WithErrorLogger(log.New(os.Stderr, "", log.LstdFlags)))
}

func startupNote(toolCount int) string {
	if toolCount == 0 {
		return missingToken
	}
	return fmt.Sprintf("github-mcp: published %d tools", toolCount)
}

// build registers tools when token is set. An empty token returns a server with no tools.
func build(apiBase, token string) (*mcpserver.MCPServer, int, error) {
	if strings.TrimSpace(token) == "" {
		s := server.New(mcpserver.WithInstructions(missingToken))
		return s, 0, nil
	}
	client, err := tools.NewClient(apiBase, token)
	if err != nil {
		return nil, 0, err
	}
	s := server.New()
	n, err := tools.Register(s, client)
	if err != nil {
		return nil, 0, err
	}
	return s, n, nil
}
