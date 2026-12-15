package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kundan121/pr-preflight/internal/testgit"
)

// A synthetic repo with the rules phase 2 checks.
var fixtureFiles = map[string]string{
	"CONTRIBUTING.md": `# Contributing

## Pull requests

Please open pull requests against the ` + "`develop`" + ` branch.
All commits must be signed off (DCO): use ` + "`git commit -s`" + `.
Commit messages must follow Conventional Commits.
Add tests for any change in behaviour.
Comment on the issue and wait to be assigned before you start.
Please sign the CLA before your first PR.
`,
	".github/pull_request_template.md": "## Summary\n<!-- what and why -->\n\n## Testing\n<!-- commands you ran -->\n",
	".changeset/config.json":           "{}\n",
	"src/app.ts":                       "export const x = 1\n",
}

const goodBody = "## Summary\nAdds y.\n\n## Testing\nRan the unit tests.\n\nFixes #7\n"

func runCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := run(args, &out, &errb)
	return code, out.String(), errb.String()
}

func writeBody(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "pr.md")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestCheckGoodBranch(t *testing.T) {
	dir := testgit.Clone(t, "develop", fixtureFiles)
	testgit.Commit(t, dir, "feat(app): add y\n\nSigned-off-by: Test Author <author@example.com>", map[string]string{
		"src/app.ts": "export const x = 1\nexport const y = 2\n", "src/app.test.ts": "test\n", ".changeset/brave-cat.md": "---\n---\nadd y\n",
	})
	code, out, errOut := runCLI(t, "check", "--body", writeBody(t, goodBody), "--issue", "7", dir)
	if code != 0 {
		t.Fatalf("exit %d, want 0\nstdout:\n%s\nstderr: %s", code, out, errOut)
	}
	for _, want := range []string{
		"Branch `feature` against `develop` (documented target, ref `origin/develop`): 1 commit, 3 files changed.",
		"⚠️ base-branch: assumed `develop` from the docs", "✅ dco-signoff", "✅ commit-format", "✅ changeset", "✅ pr-template", "✅ tests-touched", "✅ linked-issue",
		"⚠️ assignment", "⚠️ cla", "CONTRIBUTING.md:6",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q\n%s", want, out)
		}
	}
	if strings.Contains(out, "❌") && !strings.Contains(out, "❌ 0 failed") {
		t.Errorf("unexpected failure:\n%s", out)
	}
}

func TestCheckBadBranch(t *testing.T) {
	dir := testgit.Clone(t, "develop", fixtureFiles)
	testgit.Commit(t, dir, "Update app", map[string]string{"src/app.ts": "export const x = 3\n"})
	testgit.Git(t, dir, "branch", "main", "origin/develop") // a local "main" to target by mistake
	code, out, _ := runCLI(t, "check", "--base", "main", "--body", writeBody(t, "## Summary\n<!-- what and why -->\n"), dir)
	if code != 1 {
		t.Fatalf("exit %d, want 1\n%s", code, out)
	}
	for _, want := range []string{
		"❌ base-branch: comparing against `main` (--base), but the docs name `develop`",
		"❌ dco-signoff: 1 of 1 commits have no Signed-off-by line",
		"❌ commit-format: 1 commit doesn't follow conventional-commit format",
		"❌ changeset: the repo uses changesets",
		"❌ pr-template: 2 of 2 required template sections missing or empty",
		"⚠️ tests-touched: 1 source files changed but no test files",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q\n%s", want, out)
		}
	}
}

func TestCheckJSONAndOnline(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		if r.Method != http.MethodGet {
			t.Errorf("non-GET request %s", r.Method)
		}
		_, _ = w.Write([]byte(`{"number":7,"state":"open","assignees":[{"login":"alice"}]}`))
	}))
	defer srv.Close()
	old := githubAPI
	githubAPI = srv.URL
	defer func() { githubAPI = old }()

	dir := testgit.Clone(t, "develop", fixtureFiles)
	testgit.Git(t, dir, "remote", "add", "upstream", "https://github.com/acme/widget.git")
	testgit.Git(t, dir, "fetch", "-q", "origin") // upstream has no refs; base resolves via origin
	testgit.Commit(t, dir, "docs: tweak\n\nSigned-off-by: Test Author <author@example.com>", map[string]string{"README.md": "x\n", ".changeset/a.md": "x\n"})

	code, out, errOut := runCLI(t, "check", "--json", "--online", "--issue", "7", "--user", "alice", dir)
	if gotPath != "/repos/acme/widget/issues/7" {
		t.Errorf("GitHub API path = %q", gotPath)
	}
	var doc struct {
		Base    string `json:"base"`
		Failed  bool   `json:"failed"`
		Results []struct {
			Check  string `json:"check"`
			Status string `json:"status"`
		} `json:"results"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("bad JSON (exit %d, stderr %s): %v\n%s", code, errOut, err, out)
	}
	status := map[string]string{}
	for _, r := range doc.Results {
		status[r.Check] = r.Status
	}
	if doc.Base != "develop" || status["assignment"] != "pass" || status["dco-signoff"] != "pass" {
		t.Errorf("unexpected results: base %q, %v", doc.Base, status)
	}
	if doc.Failed != (code == 1) {
		t.Errorf("failed=%v but exit %d", doc.Failed, code)
	}
}

func TestCheckErrors(t *testing.T) {
	code, _, errOut := runCLI(t, "check", t.TempDir())
	if code != 2 || !strings.Contains(errOut, "not a git work tree") {
		t.Errorf("plain dir: exit %d, %q", code, errOut)
	}
	dir := testgit.Clone(t, "main", map[string]string{"README.md": "x\n"})
	code, _, errOut = runCLI(t, "check", "--base", "nope", dir)
	if code != 2 || !strings.Contains(errOut, "git fetch origin nope") {
		t.Errorf("missing base: exit %d, %q", code, errOut)
	}
	code, _, errOut = runCLI(t, "check", "--body", "/no/such/file", dir)
	if code != 2 || !strings.Contains(errOut, "no such file") {
		t.Errorf("missing body: exit %d, %q", code, errOut)
	}
	// No rules at all: base falls back to the default branch, nothing fails.
	code, out, _ := runCLI(t, "check", dir)
	if code != 0 || !strings.Contains(out, "(default branch, ref `origin/main`)") {
		t.Errorf("no rules: exit %d\n%s", code, out)
	}
}
