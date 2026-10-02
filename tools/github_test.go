package tools

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	mcpserver "github.com/mark3labs/mcp-go/server"
	"github.com/shotah/github-mcp/server"
)

func TestToolNamesLocked(t *testing.T) {
	t.Parallel()
	re := regexp.MustCompile(`^[a-z]+_[a-z]+`)
	names := ToolNames()
	want := map[string]bool{
		ToolIssuesList: true, ToolIssuesGet: true, ToolIssuesSearch: true, ToolIssuesCreate: true,
		ToolPullsList: true, ToolPullsGet: true, ToolPullsCreate: true,
		ToolChecksList: true, ToolAccount: true, ToolContents: true,
	}
	if len(names) != len(want) {
		t.Fatalf("names = %v", names)
	}
	for _, name := range names {
		if !re.MatchString(name) {
			t.Errorf("tool %q does not match ^[a-z]+_[a-z]+", name)
		}
		if strings.HasPrefix(name, server.ServerName) {
			t.Errorf("tool %q starts with server id %s", name, server.ServerName)
		}
		if !want[name] {
			t.Errorf("unexpected tool %q", name)
		}
		delete(want, name)
	}
	for missing := range want {
		t.Errorf("missing tool %q", missing)
	}
}

func TestRegisteredDescriptions(t *testing.T) {
	t.Parallel()
	client, err := NewClient("https://example.test", "token")
	if err != nil {
		t.Fatal(err)
	}
	s := server.New()
	n, err := Register(s, client)
	if err != nil || n != len(ToolNames()) {
		t.Fatalf("register = %d %v", n, err)
	}
	if _, err := Register(s, nil); err == nil {
		t.Fatal("nil client was accepted")
	}
	got := listTools(t, s)
	want := map[string]string{
		ToolIssuesList: descIssuesList, ToolIssuesGet: descIssuesGet,
		ToolIssuesSearch: descIssuesSearch, ToolIssuesCreate: descIssuesCreate,
		ToolPullsList: descPullsList, ToolPullsGet: descPullsGet, ToolPullsCreate: descPullsCreate,
		ToolChecksList: descChecksList, ToolAccount: descAccount, ToolContents: descContents,
	}
	if len(got) != len(want) {
		t.Fatalf("registered %d tools, want %d", len(got), len(want))
	}
	for name, prefix := range want {
		if !strings.HasPrefix(got[name], prefix) {
			t.Errorf("%s description %q does not start with %q", name, got[name], prefix)
		}
	}
}

func TestNewClient(t *testing.T) {
	t.Parallel()
	if _, err := NewClient("", "  "); err == nil {
		t.Fatal("empty token accepted")
	}
	if _, err := NewClient("://bad", "token"); err == nil {
		t.Fatal("bad base accepted")
	}
	c, err := NewClient("https://example.test/", " token ")
	if err != nil || c.base != "https://example.test" || c.token != "token" {
		t.Fatalf("client = %+v %v", c, err)
	}
}

func TestValidation(t *testing.T) {
	t.Parallel()
	c, err := NewClient("https://example.test", "token")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := c.IssuesList(ctx, "", "widgets", "", 0); err == nil {
		t.Fatal("missing owner accepted")
	}
	if _, err := c.IssuesList(ctx, "../x", "widgets", "", 0); err == nil {
		t.Fatal("bad owner accepted")
	}
	if _, err := c.IssuesList(ctx, "acme", "widgets", "nope", 0); err == nil {
		t.Fatal("bad state accepted")
	}
	if _, err := c.IssuesGet(ctx, "acme", "widgets", 0); err == nil {
		t.Fatal("missing number accepted")
	}
	if _, err := c.IssuesSearch(ctx, "", "", "  ", 0); err == nil {
		t.Fatal("blank query accepted")
	}
	if _, err := c.IssuesSearch(ctx, "acme", "", "bug", 0); err == nil {
		t.Fatal("owner without repo accepted")
	}
	if _, err := c.IssuesCreate(ctx, "acme", "widgets", "  ", ""); err == nil {
		t.Fatal("blank title accepted")
	}
	if _, err := c.PullsCreate(ctx, "acme", "widgets", "t", "bad ref", "main", ""); err == nil {
		t.Fatal("bad head accepted")
	}
	if _, err := c.PullsCreate(ctx, "acme", "widgets", "t", "-main", "main", ""); err == nil {
		t.Fatal("leading dash ref accepted")
	}
	if _, err := c.ChecksList(ctx, "acme", "widgets", "a..b"); err == nil {
		t.Fatal("dotdot ref accepted")
	}
	if _, err := c.Contents(ctx, "acme", "widgets", "../secret", ""); err == nil {
		t.Fatal("path escape accepted")
	}
	if _, err := c.Contents(ctx, "acme", "widgets", "", ""); err == nil {
		t.Fatal("empty path accepted")
	}
}

func TestAPI(t *testing.T) {
	srv := fakeGitHub(t)
	defer srv.Close()
	c, err := NewClient(srv.URL, "test-token")
	if err != nil {
		t.Fatal(err)
	}
	c.client = srv.Client()
	ctx := context.Background()

	listed, err := c.IssuesList(ctx, "acme", "widgets", "", 0)
	if err != nil || !strings.Contains(listed, "#12") || strings.Contains(listed, "#99") {
		t.Fatalf("issues = %q %v", listed, err)
	}
	got, err := c.IssuesGet(ctx, "acme", "widgets", 12)
	if err != nil || !strings.Contains(got, "author: shotah") || !strings.Contains(got, "truncated") {
		t.Fatalf("issue = %q %v", got, err)
	}
	if _, err := c.IssuesGet(ctx, "acme", "widgets", 3); err == nil {
		t.Fatal("pull number was returned as an issue")
	}
	found, err := c.IssuesSearch(ctx, "acme", "widgets", "bug", 1000)
	if err != nil || !strings.Contains(found, "#12") {
		t.Fatalf("search = %q %v", found, err)
	}
	created, err := c.IssuesCreate(ctx, "acme", "widgets", "New", "body")
	if err != nil || !strings.Contains(created, "created: #7") {
		t.Fatalf("create issue = %q %v", created, err)
	}
	pulls, err := c.PullsList(ctx, "acme", "widgets", "all", 1)
	if err != nil || !strings.Contains(pulls, "topic -> main") {
		t.Fatalf("pulls = %q %v", pulls, err)
	}
	one, err := c.PullsGet(ctx, "acme", "widgets", 4)
	if err != nil || !strings.Contains(one, "head: topic") || !strings.Contains(one, "author: shotah") {
		t.Fatalf("pull = %q %v", one, err)
	}
	opened, err := c.PullsCreate(ctx, "acme", "widgets", "PR", "topic", "main", "")
	if err != nil || !strings.Contains(opened, "created: #4") {
		t.Fatalf("create pull = %q %v", opened, err)
	}
	checks, err := c.ChecksList(ctx, "acme", "widgets", "")
	if err != nil || !strings.Contains(checks, "ci  completed  success") {
		t.Fatalf("checks = %q %v", checks, err)
	}
	if _, err := c.ChecksList(ctx, "acme", "widgets", "none"); err == nil {
		t.Fatal("missing checks ref succeeded")
	}
	who, err := c.Account(ctx)
	if err != nil || !strings.Contains(who, "login: shotah") {
		t.Fatalf("account = %q %v", who, err)
	}
	file, err := c.Contents(ctx, "acme", "widgets", "README.md", "main")
	if err != nil || !strings.Contains(file, "hello") || !strings.Contains(file, "ref: main") {
		t.Fatalf("file = %q %v", file, err)
	}
	dir, err := c.Contents(ctx, "acme", "widgets", "src", "")
	if err != nil || !strings.Contains(dir, "kind: dir") || !strings.Contains(dir, "main.go") {
		t.Fatalf("dir = %q %v", dir, err)
	}
	bin, err := c.Contents(ctx, "acme", "widgets", "bin.dat", "")
	if err != nil || !strings.Contains(bin, "binary file:") {
		t.Fatalf("binary = %q %v", bin, err)
	}
	link, err := c.Contents(ctx, "acme", "widgets", "link", "")
	if err != nil || !strings.Contains(link, "symlink:") {
		t.Fatalf("link = %q %v", link, err)
	}
	sub, err := c.Contents(ctx, "acme", "widgets", "mod", "")
	if err != nil || !strings.Contains(sub, "submodule:") {
		t.Fatalf("submodule = %q %v", sub, err)
	}
	if _, err := c.Contents(ctx, "acme", "widgets", "big.txt", ""); err == nil {
		t.Fatal("huge file accepted")
	}
	if _, err := c.Contents(ctx, "acme", "widgets", "odd.txt", ""); err == nil {
		t.Fatal("odd encoding accepted")
	}
	if _, err := c.IssuesGet(ctx, "acme", "widgets", 404); err == nil {
		t.Fatal("missing issue succeeded")
	}
	empty, err := c.PullsList(ctx, "acme", "empty", "", 0)
	if err != nil || empty != "no pull requests\n" {
		t.Fatalf("empty pulls = %q %v", empty, err)
	}
	none, err := c.IssuesList(ctx, "acme", "empty", "", 0)
	if err != nil || none != "no issues\n" {
		t.Fatalf("empty issues = %q %v", none, err)
	}
	noChecks, err := c.ChecksList(ctx, "acme", "empty", "main")
	if err != nil || noChecks != "no checks\n" {
		t.Fatalf("empty checks = %q %v", noChecks, err)
	}
}

func TestTransportErrors(t *testing.T) {
	big := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = io.Copy(w, strings.NewReader(strings.Repeat("a", maxResponse+2)))
	}))
	defer big.Close()
	c, err := NewClient(big.URL, "token")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Account(context.Background()); err == nil {
		t.Fatal("huge response accepted")
	}

	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("{"))
	}))
	defer bad.Close()
	c, err = NewClient(bad.URL, "token")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Account(context.Background()); err == nil {
		t.Fatal("broken json accepted")
	}

	down := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	c, err = NewClient(down.URL, "token")
	if err != nil {
		t.Fatal(err)
	}
	down.Close()
	if _, err := c.Account(context.Background()); err == nil {
		t.Fatal("closed server succeeded")
	}

	plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte("upstream"))
	}))
	defer plain.Close()
	c, err = NewClient(plain.URL, "token")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Account(context.Background()); err == nil {
		t.Fatal("plain error body accepted")
	}
}

func TestToolHandlers(t *testing.T) {
	srv := fakeGitHub(t)
	defer srv.Close()
	c, err := NewClient(srv.URL, "test-token")
	if err != nil {
		t.Fatal(err)
	}
	c.client = srv.Client()
	s := server.New()
	if _, err := Register(s, c); err != nil {
		t.Fatal(err)
	}
	repo := map[string]any{"owner": "acme", "repo": "widgets"}
	listed, isErr := callTool(t, s, ToolIssuesList, repo)
	if isErr || !strings.Contains(listed, "#12") {
		t.Fatalf("list = %q err=%v", listed, isErr)
	}
	missing, isErr := callTool(t, s, ToolIssuesList, map[string]any{})
	if !isErr || !strings.Contains(missing, "owner") {
		t.Fatalf("missing repo = %q err=%v", missing, isErr)
	}
	got, isErr := callTool(t, s, ToolIssuesGet, map[string]any{"owner": "acme", "repo": "widgets", "number": 12})
	if isErr || !strings.Contains(got, "Fix the jail") {
		t.Fatalf("get = %q err=%v", got, isErr)
	}
	found, isErr := callTool(t, s, ToolIssuesSearch, map[string]any{"query": "bug", "owner": "acme", "repo": "widgets"})
	if isErr || !strings.Contains(found, "#12") {
		t.Fatalf("search = %q err=%v", found, isErr)
	}
	_, isErr = callTool(t, s, ToolIssuesSearch, map[string]any{"query": "  "})
	if !isErr {
		t.Fatal("blank search succeeded")
	}
	created, isErr := callTool(t, s, ToolIssuesCreate, map[string]any{"owner": "acme", "repo": "widgets", "title": "New", "body": "x"})
	if isErr || !strings.Contains(created, "created: #7") {
		t.Fatalf("create = %q err=%v", created, isErr)
	}
	_, isErr = callTool(t, s, ToolIssuesCreate, map[string]any{"owner": "acme", "repo": "widgets"})
	if !isErr {
		t.Fatal("create without title succeeded")
	}
	pulls, isErr := callTool(t, s, ToolPullsList, repo)
	if isErr || !strings.Contains(pulls, "#4") {
		t.Fatalf("pulls = %q err=%v", pulls, isErr)
	}
	one, isErr := callTool(t, s, ToolPullsGet, map[string]any{"owner": "acme", "repo": "widgets", "number": 4})
	if isErr || !strings.Contains(one, "topic") {
		t.Fatalf("pull = %q err=%v", one, isErr)
	}
	opened, isErr := callTool(t, s, ToolPullsCreate, map[string]any{
		"owner": "acme", "repo": "widgets", "title": "PR", "head": "topic", "base": "main",
	})
	if isErr || !strings.Contains(opened, "created: #4") {
		t.Fatalf("open = %q err=%v", opened, isErr)
	}
	_, isErr = callTool(t, s, ToolPullsCreate, map[string]any{"owner": "acme", "repo": "widgets", "title": "PR"})
	if !isErr {
		t.Fatal("pull without head succeeded")
	}
	checks, isErr := callTool(t, s, ToolChecksList, repo)
	if isErr || !strings.Contains(checks, "ci") {
		t.Fatalf("checks = %q err=%v", checks, isErr)
	}
	who, isErr := callTool(t, s, ToolAccount, map[string]any{})
	if isErr || !strings.Contains(who, "shotah") {
		t.Fatalf("account = %q err=%v", who, isErr)
	}
	file, isErr := callTool(t, s, ToolContents, map[string]any{"owner": "acme", "repo": "widgets", "path": "README.md"})
	if isErr || !strings.Contains(file, "hello") {
		t.Fatalf("contents = %q err=%v", file, isErr)
	}
	_, isErr = callTool(t, s, ToolContents, repo)
	if !isErr {
		t.Fatal("contents without path succeeded")
	}
}

func fakeGitHub(t *testing.T) *httptest.Server {
	t.Helper()
	hello := base64.StdEncoding.EncodeToString([]byte("hello"))
	binary := base64.StdEncoding.EncodeToString([]byte{'a', 0, 'b'})
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Requires authentication"})
			return
		}
		if strings.Contains(r.URL.String(), "test-token") {
			t.Errorf("token leaked into the URL: %s", r.URL)
		}
		switch {
		case r.URL.Path == "/user":
			writeJSON(w, http.StatusOK, map[string]string{"login": "shotah", "name": "Shotah", "html_url": "https://github.com/shotah"})
		case r.URL.Path == "/search/issues":
			page := r.URL.Query().Get("per_page")
			if !strings.Contains(r.URL.Query().Get("q"), "repo:acme/widgets") || (page != "20" && page != "50") {
				writeJSON(w, http.StatusBadRequest, map[string]string{"message": "bad search"})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"items": []map[string]any{
				{"number": 12, "title": "Fix the jail", "state": "open", "html_url": "https://github.com/acme/widgets/issues/12"},
				{"number": 99, "title": "PR", "state": "open", "html_url": "https://github.com/acme/widgets/pull/99", "pull_request": map[string]string{"url": "https://api.github.com/pulls/99"}},
			}})
		case r.URL.Path == "/repos/acme/widgets/issues" && r.Method == http.MethodPost:
			writeJSON(w, http.StatusCreated, map[string]any{"number": 7, "html_url": "https://github.com/acme/widgets/issues/7"})
		case r.URL.Path == "/repos/acme/widgets/issues" && r.Method == http.MethodGet:
			if r.URL.Query().Get("state") != "open" || r.URL.Query().Get("per_page") != "20" {
				writeJSON(w, http.StatusBadRequest, map[string]string{"message": "bad list"})
				return
			}
			writeJSON(w, http.StatusOK, []map[string]any{
				{"number": 12, "title": "Fix the jail", "state": "open", "html_url": "https://github.com/acme/widgets/issues/12"},
				{"number": 99, "title": "A pull", "state": "open", "html_url": "https://github.com/acme/widgets/pull/99", "pull_request": map[string]string{"url": "https://api.github.com/pulls/99"}},
			})
		case r.URL.Path == "/repos/acme/empty/issues":
			writeJSON(w, http.StatusOK, []map[string]any{
				{"number": 99, "title": "only a pull", "pull_request": map[string]string{"url": "x"}},
			})
		case r.URL.Path == "/repos/acme/widgets/issues/12":
			writeJSON(w, http.StatusOK, map[string]any{
				"number": 12, "title": "Fix the jail", "state": "open",
				"user":     map[string]string{"login": "shotah"},
				"html_url": "https://github.com/acme/widgets/issues/12",
				"body":     strings.Repeat("a", maxBody+20),
			})
		case r.URL.Path == "/repos/acme/widgets/issues/3":
			writeJSON(w, http.StatusOK, map[string]any{
				"number": 3, "title": "PR", "pull_request": map[string]string{"url": "x"},
			})
		case r.URL.Path == "/repos/acme/widgets/issues/404":
			writeJSON(w, http.StatusNotFound, map[string]string{"message": "Not Found"})
		case r.URL.Path == "/repos/acme/widgets/pulls" && r.Method == http.MethodPost:
			writeJSON(w, http.StatusCreated, map[string]any{"number": 4, "html_url": "https://github.com/acme/widgets/pull/4"})
		case r.URL.Path == "/repos/acme/widgets/pulls" && r.Method == http.MethodGet:
			writeJSON(w, http.StatusOK, []map[string]any{{
				"number": 4, "title": "Add jail", "state": "open",
				"head": map[string]string{"ref": "topic"}, "base": map[string]string{"ref": "main"},
				"html_url": "https://github.com/acme/widgets/pull/4",
			}})
		case r.URL.Path == "/repos/acme/empty/pulls":
			writeJSON(w, http.StatusOK, []any{})
		case r.URL.Path == "/repos/acme/widgets/pulls/4":
			writeJSON(w, http.StatusOK, map[string]any{
				"number": 4, "title": "Add jail", "state": "open", "body": "please",
				"user": map[string]string{"login": "shotah"},
				"head": map[string]string{"ref": "topic"}, "base": map[string]string{"ref": "main"},
				"html_url": "https://github.com/acme/widgets/pull/4",
			})
		case r.URL.Path == "/repos/acme/widgets/commits/HEAD/check-runs" || r.URL.Path == "/repos/acme/widgets/commits/main/check-runs":
			writeJSON(w, http.StatusOK, map[string]any{"check_runs": []map[string]string{{
				"name": "ci", "status": "completed", "conclusion": "success",
			}}})
		case r.URL.Path == "/repos/acme/widgets/commits/none/check-runs":
			writeJSON(w, http.StatusNotFound, map[string]string{"message": "Not Found"})
		case r.URL.Path == "/repos/acme/empty/commits/main/check-runs":
			writeJSON(w, http.StatusOK, map[string]any{"check_runs": []any{}})
		case r.URL.Path == "/repos/acme/widgets/contents/README.md":
			writeJSON(w, http.StatusOK, map[string]any{
				"type": "file", "path": "README.md", "size": 5, "encoding": "base64", "content": hello,
			})
		case r.URL.Path == "/repos/acme/widgets/contents/src":
			writeJSON(w, http.StatusOK, []map[string]string{{"name": "main.go", "type": "file"}})
		case r.URL.Path == "/repos/acme/widgets/contents/bin.dat":
			writeJSON(w, http.StatusOK, map[string]any{
				"type": "file", "path": "bin.dat", "size": 3, "encoding": "base64", "content": binary,
			})
		case r.URL.Path == "/repos/acme/widgets/contents/link":
			writeJSON(w, http.StatusOK, map[string]string{"type": "symlink", "path": "link"})
		case r.URL.Path == "/repos/acme/widgets/contents/mod":
			writeJSON(w, http.StatusOK, map[string]string{"type": "submodule", "path": "mod"})
		case r.URL.Path == "/repos/acme/widgets/contents/big.txt":
			writeJSON(w, http.StatusOK, map[string]any{"type": "file", "size": maxFile + 1, "encoding": "base64", "content": ""})
		case r.URL.Path == "/repos/acme/widgets/contents/odd.txt":
			writeJSON(w, http.StatusOK, map[string]any{"type": "file", "encoding": "utf-16", "content": "eA==", "size": 1})
		default:
			writeJSON(w, http.StatusNotFound, map[string]string{"message": "Not Found"})
		}
	}))
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func listTools(t *testing.T, s *mcpserver.MCPServer) map[string]string {
	t.Helper()
	resp := s.HandleMessage(context.Background(), []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	result, ok := resp.(mcp.JSONRPCResponse)
	if !ok {
		t.Fatalf("expected JSONRPCResponse, got %T", resp)
	}
	listResult, ok := result.Result.(mcp.ListToolsResult)
	if !ok {
		t.Fatalf("expected ListToolsResult, got %T", result.Result)
	}
	names := make(map[string]string, len(listResult.Tools))
	for _, tool := range listResult.Tools {
		names[tool.Name] = tool.Description
	}
	return names
}

func callTool(t *testing.T, s *mcpserver.MCPServer, name string, args map[string]any) (string, bool) {
	t.Helper()
	raw, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "tools/call",
		"params": map[string]any{"name": name, "arguments": args},
	})
	if err != nil {
		t.Fatal(err)
	}
	resp := s.HandleMessage(context.Background(), raw)
	switch r := resp.(type) {
	case mcp.JSONRPCResponse:
		result, ok := r.Result.(*mcp.CallToolResult)
		if !ok {
			t.Fatalf("result %T", r.Result)
		}
		if len(result.Content) == 0 {
			return "", result.IsError
		}
		text, ok := result.Content[0].(mcp.TextContent)
		if !ok {
			t.Fatalf("content %T", result.Content[0])
		}
		return text.Text, result.IsError
	case mcp.JSONRPCError:
		t.Fatalf("protocol error %d: %s", r.Error.Code, r.Error.Message)
	default:
		t.Fatalf("response %T", resp)
	}
	return "", true
}
