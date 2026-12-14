// Package github is a tiny read-only GitHub REST client, used only for the
// optional `check --online` lookups (issue state and assignees). It never
// writes anything.
package github

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Client reads from the GitHub REST API.
type Client struct {
	BaseURL string // default https://api.github.com
	Token   string // optional; raises the rate limit and allows private repos
	HTTP    *http.Client
}

// Issue is the part of an issue the checks look at.
type Issue struct {
	Number    int
	State     string
	Assignees []string
	IsPR      bool
}

// Issue fetches owner/repo#n.
func (c *Client) Issue(ctx context.Context, slug string, n int) (*Issue, error) {
	base := c.BaseURL
	if base == "" {
		base = "https://api.github.com"
	}
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 15 * time.Second}
	}
	url := fmt.Sprintf("%s/repos/%s/issues/%d", strings.TrimRight(base, "/"), slug, n)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "pr-preflight")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	var raw struct {
		Number    int    `json:"number"`
		State     string `json:"state"`
		Assignees []struct {
			Login string `json:"login"`
		} `json:"assignees"`
		PullRequest *struct{} `json:"pull_request"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("GET %s: %w", url, err)
	}
	is := &Issue{Number: raw.Number, State: raw.State, IsPR: raw.PullRequest != nil}
	for _, a := range raw.Assignees {
		is.Assignees = append(is.Assignees, a.Login)
	}
	return is, nil
}
