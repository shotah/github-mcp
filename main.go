package main

import (
	"fmt"
	"log"
	"os"

	mcpserver "github.com/mark3labs/mcp-go/server"
	"github.com/shotah/github-mcp/server"
	"github.com/shotah/github-mcp/tools"
	"github.com/spf13/cobra"
)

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
			client, err := tools.NewClient(apiBase, token)
			if err != nil {
				return err
			}
			s := server.New()
			n, err := tools.Register(s, client)
			if err != nil {
				return err
			}
			fmt.Fprintf(os.Stderr, "github-mcp: published %d tools\n", n)
			return mcpserver.ServeStdio(s, mcpserver.WithErrorLogger(log.New(os.Stderr, "", log.LstdFlags)))
		},
	}
	cmd.Flags().StringVar(&apiBase, "api-base", "", "GitHub API base URL (default https://api.github.com)")
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
