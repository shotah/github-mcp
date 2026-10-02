// Package tools is the GitHub catalog. The host publishes these as github__issues_list.
package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const (
	defaultBase = "https://api.github.com"
	apiVersion  = "2022-11-28"
	maxResponse = 1 << 20
)

// Client calls the GitHub REST API. Token is a bearer token, never a tool argument.
type Client struct {
	base   string
	token  string
	client *http.Client
}

// NewClient checks the token and the API base. An empty base uses api.github.com.
func NewClient(base, token string) (*Client, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, errors.New("GITHUB_TOKEN is required")
	}
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	if base == "" {
		base = defaultBase
	}
	if _, err := url.ParseRequestURI(base); err != nil {
		return nil, errors.New("invalid --api-base")
	}
	return &Client{base: base, token: token, client: http.DefaultClient}, nil
}

type apiMessage struct {
	Message string `json:"message"`
}

func (c *Client) do(ctx context.Context, method, path string, query url.Values, payload any) ([]byte, error) {
	endpoint := c.base + path
	if len(query) > 0 {
		endpoint += "?" + query.Encode()
	}
	var body io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body) //nolint:gosec // G704: base is --api-base or api.github.com; path is escaped
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("X-GitHub-Api-Version", apiVersion)
	req.Header.Set("User-Agent", "github-mcp")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > maxResponse {
		return nil, errors.New("response is too large")
	}
	if resp.StatusCode >= 300 {
		var msg apiMessage
		if json.Unmarshal(raw, &msg) != nil || strings.TrimSpace(msg.Message) == "" {
			return nil, errors.New(resp.Status)
		}
		return nil, errors.New(msg.Message)
	}
	return raw, nil
}
