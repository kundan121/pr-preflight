package ci

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for rel, body := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

const goWorkflow = `name: CI
on:
  push:
    branches: [main]
  pull_request:
env:
  GOFLAGS: -mod=readonly
jobs:
  test:
    strategy:
      matrix:
        os: [windows-latest, ubuntu-latest]
        go: ["1.22", "1.23"]
    runs-on: ${{ matrix.os }}
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: ${{ matrix.go }}
      - run: go mod download
      - name: Vet
        run: go vet ./...
      - name: Test
        run: go test -race ./...
        env:
          TOKEN: ${{ secrets.TOKEN }}
          LEVEL: debug
      - name: Lint
        uses: golangci/golangci-lint-action@v6
      - name: Only on push
        if: github.event_name == 'push'
        run: make release
      - name: Upload
        run: bash <(curl -s https://codecov.io/bash)
      - name: Build docs
        run: make docs
  windows:
    runs-on: windows-latest
    steps:
      - run: go test ./...
  docs:
    runs-on: ubuntu-latest
    steps:
      - run: make docs
  skipped-on-pr:
    if: github.event_name == 'push'
    runs-on: ubuntu-latest
    steps:
      - run: go test ./...
  reusable:
    uses: ./.github/workflows/lint-reusable.yml
  boxed:
    runs-on: ubuntu-latest
    container:
      image: python:3.12-slim
    defaults:
      run:
        working-directory: py
    steps:
      - run: pip install -r requirements.txt
      - run: pytest -q
      - shell: pwsh
        run: Invoke-Pester
`

func TestLoadPlan(t *testing.T) {
	root := writeRepo(t, map[string]string{
		".github/workflows/ci.yml":     goWorkflow,
		".github/workflows/push.yml":   "on: push\njobs:\n  t:\n    runs-on: ubuntu-latest\n    steps:\n      - run: go test ./...\n",
		".github/workflows/broken.yml": "on: [pull_request\n",
		".github/workflows/notes.txt":  "not a workflow",
	})
	p, err := Load(root, Options{Base: "main"})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Warnings) != 1 || !strings.Contains(p.Warnings[0], "broken.yml") {
		t.Errorf("warnings = %v", p.Warnings)
	}
	if len(p.Jobs) != 2 {
		t.Fatalf("jobs = %+v", p.Jobs)
	}

	j := p.Jobs[0]
	if j.Label() != "ci.yml / test" || j.Image != "golang:1.22" || !strings.Contains(j.ImageWhy, "setup-go go-version 1.22 (.github/workflows/ci.yml:") {
		t.Errorf("job = %s, image %s (%s)", j.Label(), j.Image, j.ImageWhy)
	}
	if len(j.Notes) != 1 || j.Notes[0] != "matrix: only the first combination (go=1.22, os=ubuntu-latest)" {
		t.Errorf("notes = %v", j.Notes)
	}
	// Steps up to the last lint/test step; checkout, setup and the
	// push-only step are left out.
	var got []string
	for _, s := range j.Steps {
		got = append(got, s.Kind+"|"+s.Title()+"|"+s.Skip)
	}
	want := []string{
		"setup|go mod download|",
		"lint|go vet ./...|",
		"test|go test -race ./...|",
		"lint|golangci/golangci-lint-action|GitHub action; runs only on GitHub",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("steps:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	test := j.Steps[2]
	if strings.Join(test.Env, " ") != "GOFLAGS=-mod=readonly LEVEL=debug" {
		t.Errorf("env = %v", test.Env)
	}
	if len(test.Notes) != 1 || !strings.Contains(test.Notes[0], "env TOKEN not set") {
		t.Errorf("notes = %v", test.Notes)
	}

	box := p.Jobs[1]
	if box.Image != "python:3.12-slim" || !strings.HasPrefix(box.ImageWhy, "job container") {
		t.Errorf("container job image = %s (%s)", box.Image, box.ImageWhy)
	}
	if len(box.Steps) != 2 || box.Steps[0].Dir != "py" || box.Steps[1].Kind != KindTest {
		t.Errorf("container steps = %+v", box.Steps)
	}

	var skipped []string
	for _, s := range p.Skipped {
		skipped = append(skipped, s.Job+": "+s.Why)
	}
	if strings.Join(skipped, "\n") != "windows: runs on windows-latest\nreusable: calls the reusable workflow ./.github/workflows/lint-reusable.yml, which isn't followed" {
		t.Errorf("skipped = %v", skipped)
	}
	if len(p.Ignored) != 1 || !strings.HasSuffix(p.Ignored[0], " docs") {
		t.Errorf("ignored = %v", p.Ignored)
	}
	if run, skip := p.Counts(); run != 5 || skip != 1 {
		t.Errorf("counts = %d, %d", run, skip)
	}
	p.Filter("BOX")
	if len(p.Jobs) != 1 || p.Jobs[0].ID != "boxed" {
		t.Errorf("filter = %+v", p.Jobs)
	}
}

func TestServicesContinueOnErrorTimeout(t *testing.T) {
	root := writeRepo(t, map[string]string{".github/workflows/ci.yml": `on: pull_request
jobs:
  db:
    runs-on: ubuntu-latest
    timeout-minutes: 20
    services:
      postgres:
        image: postgres:16
      redis:
        image: redis
    steps:
      - run: make lint
        continue-on-error: true
      - run: make test
        timeout-minutes: 1.5
      - run: go test ./...
        continue-on-error: ${{ matrix.experimental }}
`})
	p, err := Load(root, Options{})
	if err != nil || len(p.Jobs) != 1 {
		t.Fatalf("Load = %+v, %v", p, err)
	}
	j := p.Jobs[0]
	if strings.Join(j.Services, ",") != "postgres,redis" || !strings.Contains(strings.Join(j.Notes, " "), "uses services (postgres, redis); they aren't started") {
		t.Errorf("services = %v, notes %v", j.Services, j.Notes)
	}
	st := j.Steps
	if !st[0].AllowFail || st[1].AllowFail || st[2].AllowFail {
		t.Errorf("allow fail = %v %v %v", st[0].AllowFail, st[1].AllowFail, st[2].AllowFail)
	}
	if len(st[2].Notes) != 1 || !strings.Contains(st[2].Notes[0], "continue-on-error `${{ matrix.experimental }}` can't be checked locally") {
		t.Errorf("notes = %v", st[2].Notes)
	}
	if st[0].Timeout != 20*time.Minute || st[1].Timeout != 90*time.Second {
		t.Errorf("timeouts = %v %v", st[0].Timeout, st[1].Timeout)
	}
}

func TestLoadNoWorkflows(t *testing.T) {
	p, err := Load(t.TempDir(), Options{})
	if err != nil || len(p.Jobs) != 0 {
		t.Errorf("Load = %+v, %v", p, err)
	}
}

func TestNeverLocalAndShell(t *testing.T) {
	root := writeRepo(t, map[string]string{".github/workflows/ci.yml": `on: pull_request
jobs:
  t:
    runs-on: ubuntu-latest
    steps:
      - run: docker build -t x .
      - run: gh pr comment 1 --body hi
      - run: echo "${{ github.event.pull_request.title }}"
      - run: git push origin HEAD
      - run: npm test
`})
	p, err := Load(root, Options{})
	if err != nil || len(p.Jobs) != 1 {
		t.Fatalf("Load = %+v, %v", p, err)
	}
	var why []string
	for _, s := range p.Jobs[0].Steps {
		why = append(why, s.Skip)
	}
	want := "needs Docker inside the container|calls the GitHub API|uses ${{ github.event.pull_request.title }}, which only exists on GitHub|pushes to git|"
	if strings.Join(why, "|") != want {
		t.Errorf("skips = %q", strings.Join(why, "|"))
	}
	if p.Jobs[0].Image != fallbackImage {
		t.Errorf("image = %s", p.Jobs[0].Image)
	}
}

func TestToolchainVersions(t *testing.T) {
	root := writeRepo(t, map[string]string{
		"go.mod":          "module x\n\ngo 1.23\n\ntoolchain go1.23.4\n",
		"tools/go.mod":    "module y\n\ngo 1.22.1\n",
		".nvmrc":          "# comment\nv20.11\n",
		".python-version": "3.12\n",
	})
	sc := newScope("main")
	sc.matrix["node"] = "18.x"
	for _, tt := range []struct {
		uses  string
		with  map[string]string
		image string
	}{
		{"actions/setup-go", nil, "golang:1.23.4"},
		{"actions/setup-go", map[string]string{"go-version-file": "tools/go.mod"}, "golang:1.22.1"},
		{"actions/setup-go", map[string]string{"go-version": "stable"}, "golang:latest"},
		{"./.github/actions/setup-go", nil, "golang:1.23.4"},
		{"actions/setup-node", map[string]string{"node-version": "${{ matrix.node }}"}, "node:18"},
		{"actions/setup-node", map[string]string{"node-version": "lts/*"}, "node:lts"},
		{"actions/setup-node", map[string]string{"node-version-file": ".nvmrc"}, "node:20.11"},
		{"actions/setup-node", map[string]string{"node-version": "${{ inputs.v }}"}, "node:lts"},
		{"actions/setup-python", map[string]string{"python-version-file": ".python-version"}, "python:3.12"},
		{"actions/setup-python", map[string]string{"python-version": "3.x"}, "python:3"},
		{"actions/setup-python", map[string]string{"python-version-file": "../../etc/passwd"}, "python:3"},
		{"actions/setup-java", map[string]string{"java-version": "17"}, "eclipse-temurin:17"},
		{"oven-sh/setup-bun", map[string]string{"bun-version": "1.1.0"}, "oven/bun:1.1.0"},
		{"dtolnay/rust-toolchain", map[string]string{"toolchain": "1.80.0"}, "rust:1.80.0"},
		{"dtolnay/rust-toolchain", nil, "rust:latest"},
	} {
		tc, ok := detectToolchain(actionName(tt.uses), tt.with, root, sc, "ci.yml:1")
		if !ok || tc.image != tt.image {
			t.Errorf("%s %v: got %q (%v), want %q", tt.uses, tt.with, tc.image, ok, tt.image)
		}
	}
	if _, ok := detectToolchain("actions/checkout", nil, root, sc, ""); ok {
		t.Error("checkout is not a toolchain")
	}
}

func TestClassify(t *testing.T) {
	for _, tt := range []struct{ name, run, want string }{
		{"", "golangci-lint run", KindLint},
		{"", "npm ci\nnpm run lint", KindLint},
		{"", "pip install ruff", KindSetup},
		{"", "rustup component add clippy", KindSetup},
		{"", "go test ./...", KindTest},
		{"", "./test/run.sh", KindTest},
		{"", "make", KindBuild},
		{"Run unit tests", "./scripts/ci.sh", KindTest},
		{"Install deps", "npm ci", KindSetup},
		{"", "echo running pytest\ntrue", KindOther},
		{"", "cargo fmt --check", KindLint},
		{"", "CI=true yarn test", KindTest},
		{"", "yarn", KindSetup},
		{"", "yarn install --frozen-lockfile", KindSetup},
		{"", "bunx vitest run scripts/installation-progress.test.ts", KindTest},
	} {
		if got := classify(tt.name, tt.run); got != tt.want {
			t.Errorf("classify(%q, %q) = %s, want %s", tt.name, tt.run, got, tt.want)
		}
	}
}

func TestNormVersion(t *testing.T) {
	for in, want := range map[string]string{
		"1.23": "1.23", "1.23.x": "1.23", "^20": "20", ">=3.10": "3.10", "v1.2.3": "1.2.3",
		"lts/*": "lts", "lts/iron": "iron", "stable": "", "": "", "1.2 || 1.3": "", `"3.11"`: "3.11",
	} {
		if got := normVersion(in); got != want {
			t.Errorf("normVersion(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestStepCode(t *testing.T) {
	s := Step{Run: "set -e\nmake lint\nmake test\n"}
	if s.Title() != "set -e" || s.More() != 2 || s.Code() != "`set -e` (+2 lines)" {
		t.Errorf("title %q more %d code %q", s.Title(), s.More(), s.Code())
	}
	if c := (Step{Run: "# explain\n\nmake check\n"}).Code(); c != "`make check` (+1 lines)" {
		t.Errorf("comment first: %q", c)
	}
	if (Step{Uses: "a/b"}).Code() != "`a/b`" {
		t.Error("uses title")
	}
}
