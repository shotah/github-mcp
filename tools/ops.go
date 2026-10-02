package tools

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	defaultLimit = 20
	maxLimit     = 50
	maxBody      = 4000
	maxFile      = 256 << 10
)

var (
	errRepo   = errors.New("owner and repo are required")
	errNumber = errors.New("number is required")
	errQuery  = errors.New("query is required")
	errTitle  = errors.New("title is required")
	errHead   = errors.New("head and base are required")
	errPath   = errors.New("path is required")

	nameRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,99}$`)
)

type issue struct {
	Number  int    `json:"number"`
	Title   string `json:"title"`
	State   string `json:"state"`
	Body    string `json:"body"`
	HTMLURL string `json:"html_url"`
	User    struct {
		Login string `json:"login"`
	} `json:"user"`
	PullRequest *struct {
		URL string `json:"url"`
	} `json:"pull_request"`
}

type pull struct {
	Number  int    `json:"number"`
	Title   string `json:"title"`
	State   string `json:"state"`
	Body    string `json:"body"`
	HTMLURL string `json:"html_url"`
	User    struct {
		Login string `json:"login"`
	} `json:"user"`
	Head struct {
		Ref string `json:"ref"`
	} `json:"head"`
	Base struct {
		Ref string `json:"ref"`
	} `json:"base"`
}

type checksBody struct {
	CheckRuns []struct {
		Name       string `json:"name"`
		Status     string `json:"status"`
		Conclusion string `json:"conclusion"`
	} `json:"check_runs"`
}

type account struct {
	Login   string `json:"login"`
	Name    string `json:"name"`
	HTMLURL string `json:"html_url"`
}

type contentFile struct {
	Type     string `json:"type"`
	Path     string `json:"path"`
	Size     int    `json:"size"`
	Encoding string `json:"encoding"`
	Content  string `json:"content"`
}

type contentEntry struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// IssuesList lists issues. Pull requests returned by the issues API are omitted.
func (c *Client) IssuesList(ctx context.Context, owner, repo, state string, limit int) (string, error) {
	path, state, limit, err := repoQuery(owner, repo, state, limit)
	if err != nil {
		return "", err
	}
	raw, err := c.do(ctx, http.MethodGet, path+"/issues", pageQuery(state, limit), nil)
	if err != nil {
		return "", err
	}
	var items []issue
	if err := json.Unmarshal(raw, &items); err != nil {
		return "", err
	}
	var b strings.Builder
	n := 0
	for _, it := range items {
		if it.PullRequest != nil {
			continue
		}
		n++
		fmt.Fprintf(&b, "#%d %s  %s\n%s\n", it.Number, it.State, it.Title, it.HTMLURL)
	}
	if n == 0 {
		return "no issues\n", nil
	}
	return b.String(), nil
}

// IssuesGet reads one issue. A pull-request number is refused.
func (c *Client) IssuesGet(ctx context.Context, owner, repo string, number int) (string, error) {
	path, err := onePath(owner, repo, number, "/issues/")
	if err != nil {
		return "", err
	}
	raw, err := c.do(ctx, http.MethodGet, path, nil, nil)
	if err != nil {
		return "", err
	}
	var it issue
	if err := json.Unmarshal(raw, &it); err != nil {
		return "", err
	}
	if it.PullRequest != nil {
		return "", errors.New("that number is a pull request; use pulls_get")
	}
	return formatIssue(it), nil
}

// IssuesSearch searches issues. owner and repo, when set, narrow the query to that repo.
func (c *Client) IssuesSearch(ctx context.Context, owner, repo, query string, limit int) (string, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return "", errQuery
	}
	owner, repo = strings.TrimSpace(owner), strings.TrimSpace(repo)
	if owner != "" || repo != "" {
		if err := requireRepo(owner, repo); err != nil {
			return "", err
		}
		query += " repo:" + owner + "/" + repo
	}
	q := url.Values{}
	q.Set("q", query)
	q.Set("per_page", strconv.Itoa(cleanLimit(limit)))
	raw, err := c.do(ctx, http.MethodGet, "/search/issues", q, nil)
	if err != nil {
		return "", err
	}
	var found struct {
		Items []issue `json:"items"`
	}
	if err := json.Unmarshal(raw, &found); err != nil {
		return "", err
	}
	var b strings.Builder
	n := 0
	for _, it := range found.Items {
		if it.PullRequest != nil {
			continue
		}
		n++
		fmt.Fprintf(&b, "#%d %s  %s\n%s\n", it.Number, it.State, it.Title, it.HTMLURL)
	}
	if n == 0 {
		return "no issues\n", nil
	}
	return b.String(), nil
}

// IssuesCreate opens one issue.
func (c *Client) IssuesCreate(ctx context.Context, owner, repo, title, body string) (string, error) {
	if err := requireRepo(owner, repo); err != nil {
		return "", err
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return "", errTitle
	}
	payload := map[string]string{"title": title}
	if strings.TrimSpace(body) != "" {
		payload["body"] = body
	}
	raw, err := c.do(ctx, http.MethodPost, repoPrefix(owner, repo)+"/issues", nil, payload)
	if err != nil {
		return "", err
	}
	var it issue
	if err := json.Unmarshal(raw, &it); err != nil {
		return "", err
	}
	return formatCreated(it.Number, it.HTMLURL), nil
}

// PullsList lists pull requests.
func (c *Client) PullsList(ctx context.Context, owner, repo, state string, limit int) (string, error) {
	path, state, limit, err := repoQuery(owner, repo, state, limit)
	if err != nil {
		return "", err
	}
	raw, err := c.do(ctx, http.MethodGet, path+"/pulls", pageQuery(state, limit), nil)
	if err != nil {
		return "", err
	}
	var items []pull
	if err := json.Unmarshal(raw, &items); err != nil {
		return "", err
	}
	if len(items) == 0 {
		return "no pull requests\n", nil
	}
	var b strings.Builder
	for _, it := range items {
		fmt.Fprintf(&b, "#%d %s  %s  %s -> %s\n%s\n", it.Number, it.State, it.Title, it.Head.Ref, it.Base.Ref, it.HTMLURL)
	}
	return b.String(), nil
}

// PullsGet reads one pull request. The diff stays on git__diff_get.
func (c *Client) PullsGet(ctx context.Context, owner, repo string, number int) (string, error) {
	path, err := onePath(owner, repo, number, "/pulls/")
	if err != nil {
		return "", err
	}
	raw, err := c.do(ctx, http.MethodGet, path, nil, nil)
	if err != nil {
		return "", err
	}
	var it pull
	if err := json.Unmarshal(raw, &it); err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "#%d %s\ntitle: %s\nauthor: %s\nhead: %s\nbase: %s\nurl: %s\n", it.Number, it.State, it.Title, it.User.Login, it.Head.Ref, it.Base.Ref, it.HTMLURL)
	if text := clip(it.Body, maxBody); text != "" {
		fmt.Fprintf(&b, "\n%s\n", text)
	}
	return b.String(), nil
}

// PullsCreate opens a pull request. It does not push.
func (c *Client) PullsCreate(ctx context.Context, owner, repo, title, head, base, body string) (string, error) {
	if err := requireRepo(owner, repo); err != nil {
		return "", err
	}
	title = strings.TrimSpace(title)
	head = strings.TrimSpace(head)
	base = strings.TrimSpace(base)
	if title == "" {
		return "", errTitle
	}
	if err := validRef(head); err != nil || head == "" {
		return "", errHead
	}
	if err := validRef(base); err != nil || base == "" {
		return "", errHead
	}
	payload := map[string]string{"title": title, "head": head, "base": base}
	if strings.TrimSpace(body) != "" {
		payload["body"] = body
	}
	raw, err := c.do(ctx, http.MethodPost, repoPrefix(owner, repo)+"/pulls", nil, payload)
	if err != nil {
		return "", err
	}
	var it pull
	if err := json.Unmarshal(raw, &it); err != nil {
		return "", err
	}
	return formatCreated(it.Number, it.HTMLURL), nil
}

// ChecksList lists check runs for a ref. An empty ref uses HEAD.
func (c *Client) ChecksList(ctx context.Context, owner, repo, ref string) (string, error) {
	if err := requireRepo(owner, repo); err != nil {
		return "", err
	}
	ref = strings.TrimSpace(ref)
	if ref == "" {
		ref = "HEAD"
	}
	if err := validRef(ref); err != nil {
		return "", err
	}
	raw, err := c.do(ctx, http.MethodGet, repoPrefix(owner, repo)+"/commits/"+url.PathEscape(ref)+"/check-runs", nil, nil)
	if err != nil {
		return "", err
	}
	var body checksBody
	if err := json.Unmarshal(raw, &body); err != nil {
		return "", err
	}
	if len(body.CheckRuns) == 0 {
		return "no checks\n", nil
	}
	var b strings.Builder
	for _, run := range body.CheckRuns {
		fmt.Fprintf(&b, "%s  %s  %s\n", run.Name, run.Status, run.Conclusion)
	}
	return b.String(), nil
}

// Account reads the token's user.
func (c *Client) Account(ctx context.Context) (string, error) {
	raw, err := c.do(ctx, http.MethodGet, "/user", nil, nil)
	if err != nil {
		return "", err
	}
	var user account
	if err := json.Unmarshal(raw, &user); err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "login: %s\nname: %s\nurl: %s\n", user.Login, user.Name, user.HTMLURL)
	return b.String(), nil
}

// Contents reads one remote file or one directory level.
func (c *Client) Contents(ctx context.Context, owner, repo, path, ref string) (string, error) {
	if err := requireRepo(owner, repo); err != nil {
		return "", err
	}
	escaped, err := contentPath(path)
	if err != nil {
		return "", err
	}
	ref = strings.TrimSpace(ref)
	if err := validRef(ref); err != nil {
		return "", err
	}
	q := url.Values{}
	if ref != "" {
		q.Set("ref", ref)
	}
	raw, err := c.do(ctx, http.MethodGet, repoPrefix(owner, repo)+"/contents/"+escaped, q, nil)
	if err != nil {
		return "", err
	}
	if len(raw) > 0 && raw[0] == '[' {
		return formatDir(path, raw)
	}
	return formatContent(path, ref, raw)
}

func repoQuery(owner, repo, state string, limit int) (string, string, int, error) {
	if err := requireRepo(owner, repo); err != nil {
		return "", "", 0, err
	}
	state, err := cleanState(state)
	if err != nil {
		return "", "", 0, err
	}
	return repoPrefix(owner, repo), state, cleanLimit(limit), nil
}

func onePath(owner, repo string, number int, kind string) (string, error) {
	if err := requireRepo(owner, repo); err != nil {
		return "", err
	}
	if number < 1 {
		return "", errNumber
	}
	return repoPrefix(owner, repo) + kind + strconv.Itoa(number), nil
}

func pageQuery(state string, limit int) url.Values {
	q := url.Values{}
	q.Set("state", state)
	q.Set("per_page", strconv.Itoa(limit))
	return q
}

func requireRepo(owner, repo string) error {
	owner = strings.TrimSpace(owner)
	repo = strings.TrimSpace(repo)
	if owner == "" || repo == "" {
		return errRepo
	}
	if !nameRE.MatchString(owner) || !nameRE.MatchString(repo) {
		return errors.New("invalid owner or repo")
	}
	return nil
}

func cleanState(state string) (string, error) {
	state = strings.ToLower(strings.TrimSpace(state))
	if state == "" {
		return "open", nil
	}
	switch state {
	case "open", "closed", "all":
		return state, nil
	default:
		return "", errors.New("state must be open, closed, or all")
	}
}

func cleanLimit(n int) int {
	if n < 1 {
		return defaultLimit
	}
	if n > maxLimit {
		return maxLimit
	}
	return n
}

func validRef(ref string) error {
	if ref == "" {
		return nil
	}
	if strings.Contains(ref, "..") || strings.HasPrefix(ref, "-") || strings.ContainsAny(ref, " \t\r\n\\") {
		return errors.New("invalid ref")
	}
	for _, r := range ref {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case strings.ContainsRune("._/-", r):
		default:
			return errors.New("invalid ref")
		}
	}
	return nil
}

func contentPath(p string) (string, error) {
	p = strings.Trim(strings.TrimSpace(p), "/")
	if p == "" {
		return "", errPath
	}
	var parts []string
	for part := range strings.SplitSeq(p, "/") {
		if part == "" || part == "." || part == ".." {
			return "", errors.New("invalid path")
		}
		parts = append(parts, url.PathEscape(part))
	}
	return strings.Join(parts, "/"), nil
}

func repoPrefix(owner, repo string) string {
	return "/repos/" + url.PathEscape(owner) + "/" + url.PathEscape(repo)
}

func formatIssue(it issue) string {
	var b strings.Builder
	fmt.Fprintf(&b, "#%d %s\ntitle: %s\nauthor: %s\nurl: %s\n", it.Number, it.State, it.Title, it.User.Login, it.HTMLURL)
	if text := clip(it.Body, maxBody); text != "" {
		fmt.Fprintf(&b, "\n%s\n", text)
	}
	return b.String()
}

func formatCreated(number int, htmlURL string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "created: #%d\n%s\n", number, htmlURL)
	return b.String()
}

func formatDir(path string, raw []byte) (string, error) {
	var entries []contentEntry
	if err := json.Unmarshal(raw, &entries); err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "path: %s\nkind: dir\n", strings.Trim(path, "/"))
	for _, e := range entries {
		fmt.Fprintf(&b, "%s  %s\n", e.Type, e.Name)
	}
	return b.String(), nil
}

func formatContent(path, ref string, raw []byte) (string, error) {
	var file contentFile
	if err := json.Unmarshal(raw, &file); err != nil {
		return "", err
	}
	switch file.Type {
	case "dir":
		return "", errors.New("not a file")
	case "symlink":
		return "symlink: " + file.Path + "\n", nil
	case "submodule":
		return "submodule: " + file.Path + "\n", nil
	case "file", "":
	default:
		return "", errors.New("not a file")
	}
	if file.Size > maxFile {
		return "", fmt.Errorf("file is too large (%d bytes)", file.Size)
	}
	text, err := decodeContent(file)
	if err != nil {
		return "", err
	}
	if strings.ContainsRune(text, 0) {
		return "binary file: " + strings.Trim(path, "/") + "\n", nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "path: %s\n", strings.Trim(path, "/"))
	if ref != "" {
		fmt.Fprintf(&b, "ref: %s\n", ref)
	}
	b.WriteByte('\n')
	b.WriteString(text)
	if text != "" && !strings.HasSuffix(text, "\n") {
		b.WriteByte('\n')
	}
	return b.String(), nil
}

func decodeContent(file contentFile) (string, error) {
	if file.Content == "" {
		return "", nil
	}
	if file.Encoding != "" && file.Encoding != "base64" {
		return "", errors.New("unsupported content encoding")
	}
	raw := strings.ReplaceAll(file.Content, "\n", "")
	decoded, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return "", err
	}
	return string(decoded), nil
}

func clip(s string, limit int) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= limit {
		return s
	}
	return string([]rune(s)[:limit]) + "\n\u2026[truncated]\n"
}
