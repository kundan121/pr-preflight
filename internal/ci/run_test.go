package ci

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeDocker records calls and answers from a script table.
type fakeDocker struct {
	calls    []string
	startErr error
	exits    map[string]int // script -> exit code
	hang     string         // script that blocks until the context ends
}

func (f *fakeDocker) Start(_ context.Context, image string) (string, error) {
	f.calls = append(f.calls, "start "+image)
	if f.startErr != nil {
		return "", f.startErr
	}
	return "c1", nil
}

func (f *fakeDocker) CopyIn(_ context.Context, id, _ string) error {
	f.calls = append(f.calls, "cp "+id)
	return nil
}

func (f *fakeDocker) Exec(ctx context.Context, _, dir string, env []string, script string, out io.Writer) (int, error) {
	if script == prelude {
		f.calls = append(f.calls, "prelude")
		return 0, nil
	}
	f.calls = append(f.calls, fmt.Sprintf("exec [%s] %s", dir, script))
	if script == f.hang {
		<-ctx.Done()
		return -1, ctx.Err()
	}
	for i := 1; i <= 40; i++ {
		fmt.Fprintf(out, "%s line %d\n", script, i)
	}
	fmt.Fprint(out, "no newline at end")
	if !strings.Contains(strings.Join(env, " "), "CI=true") {
		return 99, nil
	}
	return f.exits[script], nil
}

func (f *fakeDocker) Stop(id string) { f.calls = append(f.calls, "stop "+id) }

func plan() *Plan {
	return &Plan{Jobs: []Job{
		{Workflow: ".github/workflows/ci.yml", ID: "test", Image: "golang:1.23", Steps: []Step{
			{Run: "go vet ./...", Kind: KindLint, Line: 10},
			{Uses: "golangci/golangci-lint-action", Kind: KindLint, Skip: "GitHub action; runs only on GitHub"},
			{Run: "go test ./...", Kind: KindTest, Dir: "sub", Line: 12},
			{Run: "make lint", Kind: KindLint, Line: 14},
		}},
		{Workflow: ".github/workflows/ci.yml", ID: "only-actions", Image: "node:20", Steps: []Step{
			{Uses: "x/y", Kind: KindLint, Skip: "GitHub action; runs only on GitHub"},
		}},
	}}
}

func TestRunStopsAtFailure(t *testing.T) {
	d := &fakeDocker{exits: map[string]int{"go test ./...": 1}}
	logs := t.TempDir()
	var progress strings.Builder
	res := Run(context.Background(), d, plan(), RunOptions{RepoDir: "/repo", LogDir: logs, Progress: &progress})
	if len(res) != 2 {
		t.Fatalf("results = %+v", res)
	}
	want := "start golang:1.23|cp c1|prelude|exec [] go vet ./...|exec [sub] go test ./...|stop c1"
	if got := strings.Join(d.calls, "|"); got != want {
		t.Errorf("calls:\n%s\nwant:\n%s", got, want)
	}
	st := res[0].Steps
	if !st[0].Ran || st[0].Exit != 0 || st[1].Ran || st[1].Why != "GitHub action; runs only on GitHub" {
		t.Errorf("first steps = %+v / %+v", st[0], st[1])
	}
	if !st[2].Failed() || st[3].Ran || st[3].Why != "an earlier step in the job failed" {
		t.Errorf("failure handling = %+v / %+v", st[2], st[3])
	}
	if len(st[2].Tail) != TailLines || st[2].Tail[TailLines-1] != "no newline at end" {
		t.Errorf("tail = %q", st[2].Tail)
	}
	data, err := os.ReadFile(st[2].Log)
	if err != nil || !strings.HasPrefix(string(data), "$ go test ./...\n") || !strings.Contains(string(data), "line 1\n") {
		t.Errorf("log %s: %v %q", st[2].Log, err, data)
	}
	if filepath.Dir(st[2].Log) != logs {
		t.Errorf("log dir = %s", st[2].Log)
	}
	// The job with nothing runnable never starts a container.
	if len(res[1].Steps) != 1 || res[1].Steps[0].Ran {
		t.Errorf("only-actions = %+v", res[1].Steps)
	}
	if !strings.Contains(progress.String(), "[2/3] ci.yml / test: go test ./... ... exit 1") {
		t.Errorf("progress:\n%s", progress.String())
	}
}

// missingDocker answers "not found" for one script.
type missingDocker struct{ fakeDocker }

func (m *missingDocker) Exec(ctx context.Context, id, dir string, env []string, script string, out io.Writer) (int, error) {
	if script == "go vet ./..." {
		m.calls = append(m.calls, "exec [] "+script)
		fmt.Fprintln(out, "sh: 1: go: not found")
		return 127, nil
	}
	return m.fakeDocker.Exec(ctx, id, dir, env, script, out)
}

func TestRunCarriesOnAfterMissingCommand(t *testing.T) {
	d := &missingDocker{}
	res := Run(context.Background(), d, plan(), RunOptions{})
	st := res[0].Steps
	if st[0].Missing != "go" || st[0].Failed() || len(st[0].Notes) != 1 {
		t.Errorf("missing step = %+v", st[0])
	}
	if !st[2].Ran || !st[3].Ran {
		t.Errorf("later steps should still run: %+v / %+v", st[2], st[3])
	}
}

// scriptedDocker answers each script with a fixed exit code and output.
type scriptedDocker struct {
	fakeDocker
	answers map[string]struct {
		code int
		out  string
	}
	ran []string
}

func (s *scriptedDocker) Exec(_ context.Context, _, _ string, _ []string, script string, out io.Writer) (int, error) {
	if script == prelude {
		return 0, nil
	}
	s.ran = append(s.ran, script)
	a := s.answers[script]
	fmt.Fprint(out, a.out)
	return a.code, nil
}

func scripted(answers map[string]struct {
	code int
	out  string
}) *scriptedDocker {
	return &scriptedDocker{answers: answers}
}

func oneJob(services []string, steps ...Step) *Plan {
	return &Plan{Jobs: []Job{{Workflow: "ci.yml", ID: "t", Image: "img", Services: services, Steps: steps}}}
}

func TestRunEnvironmentDoubts(t *testing.T) {
	type a = struct {
		code int
		out  string
	}
	// After a missing command, a later failure may be caused by it.
	d := scripted(map[string]a{"pnpm install": {127, "sh: 1: pnpm: not found\n"}, "pnpm test": {127, "sh: 1: pnpm: not found\n"}, "npm test": {1, "Cannot find module x\n"}})
	res := Run(context.Background(), d, oneJob(nil, Step{Run: "pnpm install"}, Step{Run: "npm test"}, Step{Run: "echo after"}), RunOptions{})
	st := res[0].Steps
	if st[0].Missing != "pnpm" || st[1].Failed() || !st[1].Shaky() || st[1].Doubt != "may be caused by `pnpm` missing from the image earlier in the job" {
		t.Errorf("after missing: %+v / %+v", st[0], st[1])
	}
	if st[2].Ran {
		t.Errorf("job should stop at the doubtful failure: %+v", st[2])
	}

	// A missing repo script is a real failure.
	d = scripted(map[string]a{"./scripts/check.sh": {127, "sh: 1: ./scripts/check.sh: not found\n"}})
	res = Run(context.Background(), d, oneJob(nil, Step{Run: "./scripts/check.sh"}), RunOptions{})
	if o := res[0].Steps[0]; !o.Failed() || o.Missing != "" {
		t.Errorf("missing repo script: %+v", o)
	}

	// Jobs with services: failures are doubtful.
	d = scripted(map[string]a{"go test ./...": {1, "dial tcp 127.0.0.1:5432: connection refused\n"}})
	res = Run(context.Background(), d, oneJob([]string{"postgres"}, Step{Run: "go test ./..."}), RunOptions{})
	if o := res[0].Steps[0]; o.Failed() || o.Doubt != "the job uses services (postgres) that weren't started" {
		t.Errorf("services: %+v", o)
	}

	// continue-on-error: the job carries on and the failure isn't counted.
	d = scripted(map[string]a{"make flaky": {2, "boom\n"}})
	res = Run(context.Background(), d, oneJob(nil, Step{Run: "make flaky", AllowFail: true}, Step{Run: "make test"}), RunOptions{})
	st = res[0].Steps
	if !st[0].Allowed || st[0].Failed() || !st[0].Shaky() || !st[1].Ran {
		t.Errorf("continue-on-error: %+v / %+v", st[0], st[1])
	}

	// docker exec errors and kills.
	d = scripted(map[string]a{"a": {137, ""}, "b": {125, ""}})
	res = Run(context.Background(), d, &Plan{Jobs: []Job{
		{Workflow: "ci.yml", ID: "x", Steps: []Step{{Run: "a"}}},
		{Workflow: "ci.yml", ID: "y", Steps: []Step{{Run: "b"}}},
	}}, RunOptions{})
	if o := res[0].Steps[0]; o.Failed() || !strings.Contains(o.Doubt, "exit 137") {
		t.Errorf("137: %+v", o)
	}
	if o := res[1].Steps[0]; o.Failed() || !strings.Contains(o.Doubt, "exit 125") {
		t.Errorf("125: %+v", o)
	}
}

func TestRunStepTimeoutFromWorkflow(t *testing.T) {
	d := &fakeDocker{hang: "sleep"}
	res := Run(context.Background(), d, oneJob(nil, Step{Run: "sleep", Timeout: 30 * time.Millisecond}), RunOptions{Timeout: time.Hour})
	if o := res[0].Steps[0]; o.Doubt != "timed out after 30ms" {
		t.Errorf("step timeout: %+v", o)
	}
	// An explicit --timeout beats the workflow's value.
	d = &fakeDocker{hang: "sleep"}
	res = Run(context.Background(), d, oneJob(nil, Step{Run: "sleep", Timeout: time.Hour}), RunOptions{Timeout: 30 * time.Millisecond, ForceTimeout: true})
	if o := res[0].Steps[0]; o.Doubt != "timed out after 30ms" {
		t.Errorf("forced timeout: %+v", o)
	}
}

func TestRunStartFailure(t *testing.T) {
	d := &fakeDocker{startErr: errors.New("pull access denied\nmore")}
	res := Run(context.Background(), d, plan(), RunOptions{})
	for _, o := range res[0].Steps {
		if o.Ran {
			t.Errorf("step ran after start failure: %+v", o)
		}
	}
	if res[0].Steps[0].Why != "container didn't start: pull access denied" || res[0].Steps[1].Why != "GitHub action; runs only on GitHub" {
		t.Errorf("reasons = %q / %q", res[0].Steps[0].Why, res[0].Steps[1].Why)
	}
}

func TestRunTimeout(t *testing.T) {
	d := &fakeDocker{hang: "go vet ./..."}
	res := Run(context.Background(), d, plan(), RunOptions{Timeout: 50 * time.Millisecond})
	o := res[0].Steps[0]
	if o.Failed() || !o.Shaky() || o.Doubt != "timed out after 50ms" {
		t.Errorf("timeout outcome = %+v", o)
	}
	if d.calls[len(d.calls)-1] != "stop c1" {
		t.Errorf("container not stopped: %v", d.calls)
	}
}

func TestMissingCommand(t *testing.T) {
	for tail, want := range map[string]string{
		"/bin/sh: 1: docker: not found\nmake: *** [Makefile:12: x] Error 127": "docker",
		"bash: line 1: bun: command not found":                                "bun",
		"sh: make: not found":                                                 "make",
		"open config.json: file not found here":                               "",
		"--- FAIL: TestX\nFAIL":                                               "",
		"sh: 1: ./scripts/check.sh: not found":                                "",
		`exec: "./bin/tool": executable file not found in $PATH`:              "",
		`NativeBuildFailed: Executable not found in $PATH: "cc"`:              "cc",
		`exec: "gcc": executable file not found in $PATH`:                     "gcc",
		"Error: spawn git ENOENT":                                             "git",
	} {
		if got := missingCommand(strings.Split(tail, "\n")); got != want {
			t.Errorf("missingCommand(%q) = %q, want %q", tail, got, want)
		}
	}
}

func TestTailKeepsEarlyErrors(t *testing.T) {
	tw := &tailWriter{max: 5}
	fmt.Fprint(tw, "start\n--- FAIL: TestA (0.1s)\n    a_test.go:3: boom\nFAIL\tpkg/a\t0.2s\n")
	for i := 0; i < 20; i++ {
		fmt.Fprintf(tw, "ok  \tpkg/%d\n", i)
	}
	fmt.Fprint(tw, "FAIL")
	got := strings.Join(tw.lines(), "|")
	want := "--- FAIL: TestA (0.1s)|FAIL\tpkg/a\t0.2s|...|ok  \tpkg/16|ok  \tpkg/17|ok  \tpkg/18|ok  \tpkg/19|FAIL"
	if got != want {
		t.Errorf("lines:\n%q\nwant\n%q", got, want)
	}
	color := &tailWriter{max: 5}
	fmt.Fprint(color, "\x1b[2m Tests \x1b[22m \x1b[1m\x1b[31m51 failed\x1b[39m\x1b[22m\n")
	if got := color.lines(); len(got) != 1 || got[0] != " Tests  51 failed" {
		t.Errorf("ANSI not stripped: %q", got)
	}
	short := &tailWriter{max: 5}
	fmt.Fprint(short, "Error: x\ny\n")
	if strings.Join(short.lines(), "|") != "Error: x|y" {
		t.Errorf("short = %q", short.lines())
	}
}

func TestSlug(t *testing.T) {
	if got := slug("Test / Run: go test ./... with a very long name that goes on"); got != "test-run-go-test-with-a-very-long-name-t" {
		t.Errorf("slug = %q", got)
	}
}
