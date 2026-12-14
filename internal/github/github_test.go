package github

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestIssue(t *testing.T) {
	var auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		switch r.URL.Path {
		case "/repos/acme/widget/issues/7":
			_, _ = w.Write([]byte(`{"number":7,"state":"open","assignees":[{"login":"alice"},{"login":"bob"}]}`))
		case "/repos/acme/widget/issues/8":
			_, _ = w.Write([]byte(`{"number":8,"state":"closed","assignees":[],"pull_request":{}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := &Client{BaseURL: srv.URL + "/", Token: "test-token-not-real"}
	is, err := c.Issue(context.Background(), "acme/widget", 7)
	if err != nil {
		t.Fatal(err)
	}
	if is.Number != 7 || is.State != "open" || is.IsPR || !slices.Equal(is.Assignees, []string{"alice", "bob"}) {
		t.Errorf("issue 7 = %+v", is)
	}
	if auth != "Bearer test-token-not-real" {
		t.Errorf("Authorization = %q", auth)
	}
	is, err = (&Client{BaseURL: srv.URL}).Issue(context.Background(), "acme/widget", 8)
	if err != nil || !is.IsPR || len(is.Assignees) != 0 {
		t.Errorf("issue 8 = %+v, %v", is, err)
	}
	if auth != "" {
		t.Errorf("no token should send no Authorization header, got %q", auth)
	}
	if _, err := c.Issue(context.Background(), "acme/widget", 9); err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("missing issue: err = %v", err)
	}
}
