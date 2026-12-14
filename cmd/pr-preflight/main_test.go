package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{"no args", nil, 2, "", "Usage:"},
		{"version", []string{"version"}, 0, "pr-preflight dev", ""},
		{"help", []string{"--help"}, 0, "Usage:", ""},
		{"check bad path", []string{"check", "/does/not/exist"}, 2, "", "not a git work tree"},
		{"unknown", []string{"frobnicate"}, 2, "", `unknown command "frobnicate"`},
		{"rules bad path", []string{"rules", "/does/not/exist"}, 2, "", "is not a directory"},
		{"rules two paths", []string{"rules", ".", "."}, 2, "", "at most one path"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errb bytes.Buffer
			code := run(tt.args, &out, &errb)
			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d", code, tt.wantCode)
			}
			if !strings.Contains(out.String(), tt.wantStdout) {
				t.Errorf("stdout = %q, want it to contain %q", out.String(), tt.wantStdout)
			}
			if !strings.Contains(errb.String(), tt.wantStderr) {
				t.Errorf("stderr = %q, want it to contain %q", errb.String(), tt.wantStderr)
			}
		})
	}
}

func fixtureRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	body := "# Contributing\n\n## Pull requests\n\nPlease open PRs against the `develop` branch.\nAll commits must be signed off (DCO).\n"
	if err := os.WriteFile(filepath.Join(dir, "CONTRIBUTING.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestRulesMarkdown(t *testing.T) {
	dir := fixtureRepo(t)
	var out, errb bytes.Buffer
	if code := run([]string{"rules", "--default-branch", "main", dir}, &out, &errb); code != 0 {
		t.Fatalf("exit %d, stderr %s", code, errb.String())
	}
	for _, want := range []string{"## target-branch (auto-checkable)", "CONTRIBUTING.md:5", "## dco-signoff", "CONTRIBUTING.md:6", `"develop" differs from the default branch "main"`} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output missing %q:\n%s", want, out.String())
		}
	}
}

func TestRulesJSON(t *testing.T) {
	dir := fixtureRepo(t)
	var out, errb bytes.Buffer
	if code := run([]string{"rules", "--json", dir}, &out, &errb); code != 0 {
		t.Fatalf("exit %d, stderr %s", code, errb.String())
	}
	var doc struct {
		Sources      []string `json:"sources"`
		Requirements []struct {
			ID       string `json:"id"`
			Category string `json:"category"`
			Evidence []struct {
				File string `json:"file"`
				Line int    `json:"line"`
			} `json:"evidence"`
		} `json:"requirements"`
	}
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
		t.Fatalf("bad JSON: %v\n%s", err, out.String())
	}
	if len(doc.Sources) != 1 || len(doc.Requirements) < 2 {
		t.Fatalf("unexpected doc: %+v", doc)
	}
	for _, r := range doc.Requirements {
		if r.ID == "" || len(r.Evidence) == 0 || r.Evidence[0].File != "CONTRIBUTING.md" {
			t.Errorf("requirement without evidence: %+v", r)
		}
	}
}
