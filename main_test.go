package main

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	mcpserver "github.com/mark3labs/mcp-go/server"
	"github.com/shotah/github-mcp/tools"
)

func TestBuildMissingToken(t *testing.T) {
	t.Parallel()
	for _, token := range []string{"", "  ", "\t"} {
		s, n, err := build("", token)
		if err != nil || n != 0 || s == nil {
			t.Fatalf("token %q: server=%v n=%d err=%v", token, s, n, err)
		}
		if got := instructions(t, s); got != missingToken {
			t.Fatalf("token %q: instructions %q", token, got)
		}
		if got := len(listToolNames(t, s)); got != 0 {
			t.Fatalf("token %q: published %d tools", token, got)
		}
		if startupNote(n) != missingToken {
			t.Fatalf("startup note %q", startupNote(n))
		}
	}
}

func TestBuildWithToken(t *testing.T) {
	t.Parallel()
	s, n, err := build("https://example.test", "token")
	if err != nil {
		t.Fatal(err)
	}
	if n != len(tools.ToolNames()) {
		t.Fatalf("published %d", n)
	}
	if got := instructions(t, s); got != "" {
		t.Fatalf("instructions %q", got)
	}
	if got := len(listToolNames(t, s)); got != n {
		t.Fatalf("listed %d, published %d", got, n)
	}
	want := fmt.Sprintf("github-mcp: published %d tools", n)
	if startupNote(n) != want {
		t.Fatalf("startup note %q", startupNote(n))
	}
}

func TestBuildRejectsBadBase(t *testing.T) {
	t.Parallel()
	if _, _, err := build("://bad", "token"); err == nil {
		t.Fatal("bad base accepted")
	}
}

func instructions(t *testing.T, s *mcpserver.MCPServer) string {
	t.Helper()
	raw, err := json.Marshal(mcp.JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      mcp.NewRequestId(int64(1)),
		Request: mcp.Request{Method: "initialize"},
	})
	if err != nil {
		t.Fatal(err)
	}
	resp := s.HandleMessage(context.Background(), raw)
	result, ok := resp.(mcp.JSONRPCResponse)
	if !ok {
		t.Fatalf("response %T", resp)
	}
	initResult, ok := result.Result.(mcp.InitializeResult)
	if !ok {
		t.Fatalf("result %T", result.Result)
	}
	return initResult.Instructions
}

func listToolNames(t *testing.T, s *mcpserver.MCPServer) []string {
	t.Helper()
	resp := s.HandleMessage(context.Background(), []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	result, ok := resp.(mcp.JSONRPCResponse)
	if !ok {
		t.Fatalf("response %T", resp)
	}
	listResult, ok := result.Result.(mcp.ListToolsResult)
	if !ok {
		t.Fatalf("result %T", result.Result)
	}
	names := make([]string, 0, len(listResult.Tools))
	for _, tool := range listResult.Tools {
		names = append(names, tool.Name)
	}
	return names
}
