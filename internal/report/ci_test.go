package report

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kundan121/pr-preflight/internal/ci"
)

// TestGoldenCI runs the CI planner on every committed corpus repo and
// compares the plan with testdata/golden-ci/<name>.md. Regenerate with:
// go test ./internal/report -run TestGoldenCI -update
func TestGoldenCI(t *testing.T) {
	f, err := os.Open(filepath.Join(testdata, "corpus", "manifest.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		c := strings.Split(sc.Text(), "\t")
		if len(c) != 6 || strings.HasPrefix(c[0], "#") || c[5] != "copy" {
			continue
		}
		name, branch := c[0], c[3]
		t.Run(name, func(t *testing.T) {
			p, err := ci.Load(filepath.Join(testdata, "corpus", name, "repo"), ci.Options{Base: branch})
			if err != nil {
				t.Fatal(err)
			}
			var got bytes.Buffer
			if err := PlanMarkdown(&got, name, p); err != nil {
				t.Fatal(err)
			}
			golden := filepath.Join(testdata, "golden-ci", name+".md")
			if *update {
				if err := os.MkdirAll(filepath.Dir(golden), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(golden, got.Bytes(), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatalf("%v (run with -update to create it)", err)
			}
			if !bytes.Equal(got.Bytes(), want) {
				t.Errorf("output differs from %s; run with -update if the change is intended", golden)
			}
		})
	}
}

func TestTestingMarkdown(t *testing.T) {
	job := ci.Job{Workflow: ".github/workflows/ci.yml", ID: "test", Image: "golang:1.23", Notes: []string{"matrix: only the first combination (go=1.23)"}}
	vet := ci.Step{Run: "go vet ./...", Line: 10}
	lint := ci.Step{Uses: "golangci/golangci-lint-action", Line: 12}
	tst := ci.Step{Run: "go test ./...\necho done", Line: 14}
	res := []ci.JobOutcome{{Job: job, Steps: []ci.Outcome{
		{Step: vet, Ran: true, Duration: 3 * time.Second},
		{Step: lint, Why: "GitHub action; runs only on GitHub"},
		{Step: tst, Ran: true, Exit: 1, Duration: 61500 * time.Millisecond, Tail: []string{"--- FAIL: TestX", "FAIL"}},
	}}}
	skipped := []ci.Skipped{{Workflow: ".github/workflows/ci.yml", Job: "windows", Line: 30, Why: "runs on windows-latest"}}
	var b bytes.Buffer
	if err := TestingMarkdown(&b, TestingMeta{Version: "v0.1.0", Commit: "abc123def456"}, res, skipped); err != nil {
		t.Fatal(err)
	}
	want := "## Testing\n\n" +
		"Ran the PR checks from the repo's CI workflows locally in Docker on commit abc123def456 (pr-preflight v0.1.0):\n\n" +
		"- ✅ `go vet ./...` (ci.yml / test, `golang:1.23`): exit 0, 3s\n" +
		"- ❌ `go test ./...` (+1 lines) (ci.yml / test, `golang:1.23`): exit 1, 1m2s\n\n" +
		"  ```\n  --- FAIL: TestX\n  FAIL\n  ```\n\n" +
		"Not run:\n\n" +
		"- `golangci/golangci-lint-action` (ci.yml / test, ci.yml:12): GitHub action; runs only on GitHub\n" +
		"- job ci.yml / windows (ci.yml:30): runs on windows-latest\n\n" +
		"Notes:\n\n" +
		"- ci.yml / test: matrix: only the first combination (go=1.23)\n" +
		"- " + RootNote + "\n"
	if b.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", b.String(), want)
	}

	b.Reset()
	miss := []ci.JobOutcome{{Job: job, Steps: []ci.Outcome{{Step: ci.Step{Run: "make e2e", Line: 20, Notes: []string{"env PR_BODY not set (it uses ${{ github.event.pull_request.body }})"}}, Ran: true, Exit: 2, Missing: "docker"}}}}
	if err := TestingMarkdown(&b, TestingMeta{Version: "dev"}, miss, nil); err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{
		"Nothing from the repo's CI could be run locally.",
		"- `make e2e` (ci.yml / test, ci.yml:20): started, but `docker` isn't in the image `golang:1.23` (exit 2)",
		"- ci.yml / test, ci.yml:20: env PR_BODY not set",
	} {
		if !strings.Contains(b.String(), w) {
			t.Errorf("missing %q in:\n%s", w, b.String())
		}
	}

	// Failures that may be the environment's are ⚠️, with the reason; a
	// dirty tree is noted.
	b.Reset()
	shaky := []ci.JobOutcome{{Job: job, Steps: []ci.Outcome{
		{Step: ci.Step{Run: "go test ./db/...", Line: 30}, Ran: true, Exit: 1, Doubt: "the job uses services (pg) that weren't started", Tail: []string{"dial tcp: connection refused"}},
		{Step: ci.Step{Run: "make slow", Line: 31}, Ran: true, Exit: -1, Doubt: "timed out after 10m0s"},
		{Step: ci.Step{Run: "make flaky", Line: 32}, Ran: true, Exit: 2, Allowed: true},
	}}}
	if err := TestingMarkdown(&b, TestingMeta{Version: "dev", Commit: "abc", Dirty: true}, shaky, nil); err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{
		"- ⚠️ `go test ./db/...` (ci.yml / test, `golang:1.23`): exit 1, not counted as a failure: the job uses services (pg) that weren't started, <1s",
		"  dial tcp: connection refused",
		"- ⚠️ `make slow` (ci.yml / test, `golang:1.23`): timed out after 10m0s, <1s",
		"- ⚠️ `make flaky` (ci.yml / test, `golang:1.23`): exit 2, not counted as a failure: the workflow allows this step to fail (continue-on-error), <1s",
		"- " + DirtyNote,
	} {
		if !strings.Contains(b.String(), w) {
			t.Errorf("missing %q in:\n%s", w, b.String())
		}
	}
	if strings.Contains(b.String(), "❌") {
		t.Errorf("no ❌ expected:\n%s", b.String())
	}

	b.Reset()
	if err := TestingMarkdown(&b, TestingMeta{Version: "dev"}, nil, nil); err != nil {
		t.Fatal(err)
	}
	if b.String() != "## Testing\n\nNothing from the repo's CI could be run locally.\n" {
		t.Errorf("empty: %q", b.String())
	}
}
