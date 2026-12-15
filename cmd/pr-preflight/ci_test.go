package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kundan121/pr-preflight/internal/ci"
	"github.com/kundan121/pr-preflight/internal/testgit"
)

const ciWorkflow = `on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with:
          node-version: 20
      - run: npm ci
      - run: npm run lint
      - run: npm test
`

// fakeRunner stands in for the docker CLI.
type fakeRunner struct {
	copied      string // dir given to CopyIn
	copiedFiles []string
	unavailable bool
	fail        string // script that exits 1
	scripts     []string
}

func (f *fakeRunner) Available(context.Context) error {
	if f.unavailable {
		return errors.New("docker isn't available: command not found")
	}
	return nil
}
func (f *fakeRunner) Start(context.Context, string) (string, error) { return "c", nil }
func (f *fakeRunner) CopyIn(_ context.Context, _ string, dir string) error {
	f.copied = dir
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		f.copiedFiles = append(f.copiedFiles, e.Name())
	}
	return nil
}
func (f *fakeRunner) Stop(string) {}
func (f *fakeRunner) Exec(_ context.Context, _, _ string, _ []string, script string, out io.Writer) (int, error) {
	if strings.HasPrefix(script, "mkdir -p /tmp/prp") {
		return 0, nil
	}
	f.scripts = append(f.scripts, script)
	_, _ = io.WriteString(out, "output of "+script+"\n")
	if script == f.fail {
		return 1, nil
	}
	return 0, nil
}

func useFake(t *testing.T, f *fakeRunner) {
	t.Helper()
	old := newDocker
	newDocker = func(bool) dockerRunner { return f }
	t.Cleanup(func() { newDocker = old })
}

func ciRepo(t *testing.T) string {
	t.Helper()
	dir := testgit.Clone(t, "main", map[string]string{".github/workflows/ci.yml": ciWorkflow, "package.json": "{}\n"})
	testgit.Commit(t, dir, "change", map[string]string{"index.js": "x\n"})
	return dir
}

func TestCICommand(t *testing.T) {
	dir := ciRepo(t)
	code, out, errOut := runCLI(t, "ci", dir)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	for _, want := range []string{
		"1 job runs lint or test commands on pull requests. 3 steps would run",
		"Image `node:20`, from setup-node node-version 20 (.github/workflows/ci.yml:7).",
		"1. setup: `npm ci` (ci.yml:10)", "2. lint: `npm run lint` (ci.yml:11)", "3. test: `npm test` (ci.yml:12)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	code, out, _ = runCLI(t, "ci", "--json", "--job", "nomatch", dir)
	if code != 0 || !strings.Contains(out, `"jobs": null`) {
		t.Errorf("filtered JSON: exit %d\n%s", code, out)
	}
	if code, _, _ := runCLI(t, "ci", "/no/such/dir"); code != 2 {
		t.Errorf("bad path exit %d", code)
	}
}

func TestCheckWithoutRunListsCommands(t *testing.T) {
	useFake(t, &fakeRunner{unavailable: true}) // must not be touched
	code, out, _ := runCLI(t, "check", ciRepo(t))
	if code != 0 || !strings.Contains(out, "⚠️ ci-commands: CI runs 3 commands on PRs (ci.yml / test); run them, or rerun with --run") {
		t.Errorf("exit %d\n%s", code, out)
	}
}

func TestCheckRun(t *testing.T) {
	f := &fakeRunner{}
	useFake(t, f)
	dir := ciRepo(t)
	code, out, errOut := runCLI(t, "check", "--run", dir)
	if code != 0 {
		t.Fatalf("exit %d\n%s\n%s", code, out, errOut)
	}
	if strings.Join(f.scripts, "|") != "npm ci|npm run lint|npm test" {
		t.Errorf("scripts = %v", f.scripts)
	}
	tfile := filepath.Join(dir, ".git", "pr-preflight", "testing.md")
	if !strings.Contains(out, "✅ ci-commands: all 3 CI commands that could run passed in Docker") || !strings.Contains(out, tfile) {
		t.Errorf("report:\n%s", out)
	}
	data, err := os.ReadFile(tfile)
	if err != nil || !strings.Contains(string(data), "- ✅ `npm test` (ci.yml / test, `node:20`): exit 0") {
		t.Errorf("testing.md: %v\n%s", err, data)
	}
	if !strings.Contains(errOut, "pr-preflight: [3/3] ci.yml / test: npm test ... exit 0") {
		t.Errorf("progress:\n%s", errOut)
	}
	logs, _ := os.ReadDir(filepath.Join(dir, ".git", "pr-preflight", "logs"))
	if len(logs) != 3 {
		t.Errorf("%d log files, want 3", len(logs))
	}

	// A failing command fails the check; --testing picks the file.
	f2 := &fakeRunner{fail: "npm run lint"}
	useFake(t, f2)
	alt := filepath.Join(t.TempDir(), "out", "t.md")
	code, out, _ = runCLI(t, "check", "--run", "--testing", alt, dir)
	if code != 1 || !strings.Contains(out, "❌ ci-commands: 1 of 2 CI commands failed in Docker") {
		t.Errorf("failing run: exit %d\n%s", code, out)
	}
	data, _ = os.ReadFile(alt)
	if !strings.Contains(string(data), "- `npm test` (ci.yml / test, ci.yml:12): an earlier step in the job failed") {
		t.Errorf("testing.md:\n%s", data)
	}
	if strings.Join(f2.scripts, "|") != "npm ci|npm run lint" {
		t.Errorf("scripts after failure = %v", f2.scripts)
	}
}

func TestCheckRunUsesCommit(t *testing.T) {
	f := &fakeRunner{}
	useFake(t, f)
	dir := ciRepo(t)
	testgit.Write(t, dir, map[string]string{"scratch.txt": "not committed\n"})
	code, out, errOut := runCLI(t, "check", "--run", dir)
	if code != 0 {
		t.Fatalf("exit %d\n%s\n%s", code, out, errOut)
	}
	if f.copied == dir || strings.Contains(strings.Join(f.copiedFiles, " "), "scratch.txt") || !strings.Contains(strings.Join(f.copiedFiles, " "), "index.js") {
		t.Errorf("copied %s: %v", f.copied, f.copiedFiles)
	}
	if !strings.Contains(errOut, "the working tree has uncommitted changes; running on commit") || !strings.Contains(out, "the run used the last commit") {
		t.Errorf("dirty tree not reported:\n%s\n%s", errOut, out)
	}
	data, _ := os.ReadFile(filepath.Join(dir, ".git", "pr-preflight", "testing.md"))
	if !strings.Contains(string(data), "locally in Docker on commit ") || !strings.Contains(string(data), "weren't included") {
		t.Errorf("testing.md:\n%s", data)
	}
	if _, err := os.Stat(f.copied); !os.IsNotExist(err) {
		t.Errorf("snapshot dir left behind: %v", err)
	}
}

func TestCheckRunNoDocker(t *testing.T) {
	useFake(t, &fakeRunner{unavailable: true})
	code, _, errOut := runCLI(t, "check", "--run", ciRepo(t))
	if code != 3 || !strings.Contains(errOut, "--run needs Docker") {
		t.Errorf("exit %d, %q", code, errOut)
	}
}

var _ ci.Docker = (*fakeRunner)(nil)
