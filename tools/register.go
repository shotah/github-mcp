package tools

import (
	"context"
	"errors"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	mcpserver "github.com/mark3labs/mcp-go/server"
)

// Tool names — service_verb, no server-id prefix.
// Host mcp.toml name is github → github__issues_list, …
const (
	ToolIssuesList   = "issues_list"
	ToolIssuesGet    = "issues_get"
	ToolIssuesSearch = "issues_search"
	ToolIssuesCreate = "issues_create"
	ToolPullsList    = "pulls_list"
	ToolPullsGet     = "pulls_get"
	ToolPullsCreate  = "pulls_create"
	ToolChecksList   = "checks_list"
	ToolAccount      = "account_get"
	ToolContents     = "contents_get"
)

const (
	descIssuesList   = "List issues in a repository."
	descIssuesGet    = "Read one issue by number."
	descIssuesSearch = "Search issues by query."
	descIssuesCreate = "Create one issue."
	descPullsList    = "List pull requests in a repository."
	descPullsGet     = "Read one pull request by number."
	descPullsCreate  = "Create one pull request."
	descChecksList   = "List check runs for a ref."
	descAccount      = "Read the authenticated GitHub account."
	descContents     = "Read one file from a remote repository."
)

// ToolNames is the catalog. Diff and local files stay on git and fs.
func ToolNames() []string {
	return []string{
		ToolIssuesList, ToolIssuesGet, ToolIssuesSearch, ToolIssuesCreate,
		ToolPullsList, ToolPullsGet, ToolPullsCreate,
		ToolChecksList, ToolAccount, ToolContents,
	}
}

// Register publishes the catalog. c is an already-checked API client.
func Register(s *mcpserver.MCPServer, c *Client) (int, error) {
	if c == nil {
		return 0, errors.New("client is required")
	}
	names := ToolNames()
	for _, name := range names {
		switch name {
		case ToolIssuesList:
			s.AddTool(mcp.NewTool(name,
				mcp.WithDescription(descIssuesList+" Pull requests are omitted. state is open, closed, or all."),
				mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner.")),
				mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name.")),
				mcp.WithString("state", mcp.Description("open, closed, or all. Default open.")),
				mcp.WithNumber("limit", mcp.Description("Maximum issues. Default 20, max 50.")),
				mcp.WithReadOnlyHintAnnotation(true),
			), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
				owner, repo, err := requireOwnerRepo(req)
				if err != nil {
					return toolErr(err), nil
				}
				text, err := c.IssuesList(ctx, owner, repo, req.GetString("state", ""), req.GetInt("limit", 0))
				return textCall(text, err)
			})
		case ToolIssuesGet:
			s.AddTool(mcp.NewTool(name,
				mcp.WithDescription(descIssuesGet+" A pull request number is refused."),
				mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner.")),
				mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name.")),
				mcp.WithNumber("number", mcp.Required(), mcp.Description("Issue number.")),
				mcp.WithReadOnlyHintAnnotation(true),
			), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
				owner, repo, err := requireOwnerRepo(req)
				if err != nil {
					return toolErr(err), nil
				}
				text, err := c.IssuesGet(ctx, owner, repo, req.GetInt("number", 0))
				return textCall(text, err)
			})
		case ToolIssuesSearch:
			s.AddTool(mcp.NewTool(name,
				mcp.WithDescription(descIssuesSearch+" Add is:issue to skip pull requests. owner and repo narrow the search to one repo."),
				mcp.WithString("query", mcp.Required(), mcp.Description("GitHub issue search query.")),
				mcp.WithString("owner", mcp.Description("Optional repository owner. Requires repo.")),
				mcp.WithString("repo", mcp.Description("Optional repository name. Requires owner.")),
				mcp.WithNumber("limit", mcp.Description("Maximum hits. Default 20, max 50.")),
				mcp.WithReadOnlyHintAnnotation(true),
			), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
				query, err := req.RequireString("query")
				if err != nil || strings.TrimSpace(query) == "" {
					return toolErr(errQuery), nil
				}
				text, err := c.IssuesSearch(ctx, req.GetString("owner", ""), req.GetString("repo", ""), query, req.GetInt("limit", 0))
				return textCall(text, err)
			})
		case ToolIssuesCreate:
			s.AddTool(mcp.NewTool(name,
				mcp.WithDescription(descIssuesCreate+" Does not edit an existing issue."),
				mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner.")),
				mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name.")),
				mcp.WithString("title", mcp.Required(), mcp.Description("Issue title.")),
				mcp.WithString("body", mcp.Description("Issue body.")),
				mcp.WithDestructiveHintAnnotation(true),
			), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
				owner, repo, err := requireOwnerRepo(req)
				if err != nil {
					return toolErr(err), nil
				}
				title, err := req.RequireString("title")
				if err != nil || strings.TrimSpace(title) == "" {
					return toolErr(errTitle), nil
				}
				text, err := c.IssuesCreate(ctx, owner, repo, title, req.GetString("body", ""))
				return textCall(text, err)
			})
		case ToolPullsList:
			s.AddTool(mcp.NewTool(name,
				mcp.WithDescription(descPullsList+" state is open, closed, or all."),
				mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner.")),
				mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name.")),
				mcp.WithString("state", mcp.Description("open, closed, or all. Default open.")),
				mcp.WithNumber("limit", mcp.Description("Maximum pull requests. Default 20, max 50.")),
				mcp.WithReadOnlyHintAnnotation(true),
			), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
				owner, repo, err := requireOwnerRepo(req)
				if err != nil {
					return toolErr(err), nil
				}
				text, err := c.PullsList(ctx, owner, repo, req.GetString("state", ""), req.GetInt("limit", 0))
				return textCall(text, err)
			})
		case ToolPullsGet:
			s.AddTool(mcp.NewTool(name,
				mcp.WithDescription(descPullsGet+" The diff stays on git__diff_get."),
				mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner.")),
				mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name.")),
				mcp.WithNumber("number", mcp.Required(), mcp.Description("Pull request number.")),
				mcp.WithReadOnlyHintAnnotation(true),
			), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
				owner, repo, err := requireOwnerRepo(req)
				if err != nil {
					return toolErr(err), nil
				}
				text, err := c.PullsGet(ctx, owner, repo, req.GetInt("number", 0))
				return textCall(text, err)
			})
		case ToolPullsCreate:
			s.AddTool(mcp.NewTool(name,
				mcp.WithDescription(descPullsCreate+" head and base are branch names. This does not push."),
				mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner.")),
				mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name.")),
				mcp.WithString("title", mcp.Required(), mcp.Description("Pull request title.")),
				mcp.WithString("head", mcp.Required(), mcp.Description("Branch that contains the changes.")),
				mcp.WithString("base", mcp.Required(), mcp.Description("Branch the changes merge into.")),
				mcp.WithString("body", mcp.Description("Pull request body.")),
				mcp.WithDestructiveHintAnnotation(true),
			), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
				owner, repo, err := requireOwnerRepo(req)
				if err != nil {
					return toolErr(err), nil
				}
				title, err := req.RequireString("title")
				if err != nil || strings.TrimSpace(title) == "" {
					return toolErr(errTitle), nil
				}
				head, err := req.RequireString("head")
				if err != nil || strings.TrimSpace(head) == "" {
					return toolErr(errHead), nil
				}
				base, err := req.RequireString("base")
				if err != nil || strings.TrimSpace(base) == "" {
					return toolErr(errHead), nil
				}
				text, err := c.PullsCreate(ctx, owner, repo, title, head, base, req.GetString("body", ""))
				return textCall(text, err)
			})
		case ToolChecksList:
			s.AddTool(mcp.NewTool(name,
				mcp.WithDescription(descChecksList+" ref is a branch, tag, or sha. Empty uses HEAD."),
				mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner.")),
				mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name.")),
				mcp.WithString("ref", mcp.Description("Branch, tag, or commit. Default HEAD.")),
				mcp.WithReadOnlyHintAnnotation(true),
			), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
				owner, repo, err := requireOwnerRepo(req)
				if err != nil {
					return toolErr(err), nil
				}
				text, err := c.ChecksList(ctx, owner, repo, req.GetString("ref", ""))
				return textCall(text, err)
			})
		case ToolAccount:
			s.AddTool(mcp.NewTool(name,
				mcp.WithDescription(descAccount+" Uses the token's user."),
				mcp.WithReadOnlyHintAnnotation(true),
			), func(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
				text, err := c.Account(ctx)
				return textCall(text, err)
			})
		case ToolContents:
			s.AddTool(mcp.NewTool(name,
				mcp.WithDescription(descContents+" One file or one directory level. A binary file is a one-line marker."),
				mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner.")),
				mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name.")),
				mcp.WithString("path", mcp.Required(), mcp.Description("File or directory path in the repository.")),
				mcp.WithString("ref", mcp.Description("Branch, tag, or commit. Default is the default branch.")),
				mcp.WithReadOnlyHintAnnotation(true),
			), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
				owner, repo, err := requireOwnerRepo(req)
				if err != nil {
					return toolErr(err), nil
				}
				path, err := req.RequireString("path")
				if err != nil || strings.TrimSpace(path) == "" {
					return toolErr(errPath), nil
				}
				text, err := c.Contents(ctx, owner, repo, path, req.GetString("ref", ""))
				return textCall(text, err)
			})
		default:
			return 0, errors.New("unknown tool " + name)
		}
	}
	return len(names), nil
}

func requireOwnerRepo(req mcp.CallToolRequest) (string, string, error) {
	owner, err := req.RequireString("owner")
	if err != nil || strings.TrimSpace(owner) == "" {
		return "", "", errRepo
	}
	repo, err := req.RequireString("repo")
	if err != nil || strings.TrimSpace(repo) == "" {
		return "", "", errRepo
	}
	return owner, repo, nil
}

func textCall(text string, err error) (*mcp.CallToolResult, error) {
	if err != nil {
		return toolErr(err), nil
	}
	return mcp.NewToolResultText(text), nil
}

func toolErr(err error) *mcp.CallToolResult {
	return mcp.NewToolResultError(err.Error())
}
