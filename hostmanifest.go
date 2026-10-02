// Package main is the github-mcp stdio server.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/shotah/github-mcp/server"
)

func writeHostManifest(w io.Writer) error {
	return json.NewEncoder(w).Encode(map[string]any{
		"name":    server.ServerName,
		"command": "github-mcp",
		"args":    []string{},
		"blurb":   "GitHub issues, pull requests, and checks. Needs GITHUB_TOKEN.",
	})
}

func init() {
	if len(os.Args) > 1 && os.Args[1] == "host-manifest" {
		if err := writeHostManifest(os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		os.Exit(0)
	}
}
