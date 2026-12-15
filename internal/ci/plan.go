package ci

import (
	"bufio"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Step kinds.
const (
	KindLint  = "lint"
	KindTest  = "test"
	KindBuild = "build"
	KindSetup = "setup"
	KindOther = "other"
)

// Plan is what pr-preflight would run for a pull request.
type Plan struct {
	Jobs     []Job     `json:"jobs"`
	Skipped  []Skipped `json:"skipped,omitempty"`  // PR jobs that can't run locally
	Ignored  []string  `json:"ignored,omitempty"`  // PR jobs with no lint/test step
	Warnings []string  `json:"warnings,omitempty"` // unreadable workflows
}

// Job is one workflow job that runs lint or test commands on PRs.
type Job struct {
	Workflow string   `json:"workflow"`
	ID       string   `json:"id"`
	Name     string   `json:"name,omitempty"`
	Line     int      `json:"line"`
	Image    string   `json:"image"`
	ImageWhy string   `json:"image_why"`
	Services []string `json:"services,omitempty"` // service containers CI starts and we don't
	Notes    []string `json:"notes,omitempty"`
	Steps    []Step   `json:"steps"`
}

// Label is "workflow / job".
func (j Job) Label() string {
	return path.Base(j.Workflow) + " / " + j.ID
}

// Step is one step of a planned job. Skip says why it won't run locally.
type Step struct {
	Name  string   `json:"name,omitempty"`
	Line  int      `json:"line"`
	Kind  string   `json:"kind"`
	Run   string   `json:"run,omitempty"`
	Uses  string   `json:"uses,omitempty"`
	Dir   string   `json:"dir,omitempty"`
	Env   []string `json:"env,omitempty"`
	Skip  string   `json:"skip,omitempty"`
	Notes []string `json:"notes,omitempty"`
	// AllowFail is continue-on-error: a failure doesn't stop the job or
	// fail the run on GitHub.
	AllowFail bool          `json:"allow_fail,omitempty"`
	Timeout   time.Duration `json:"timeout_ns,omitempty"` // from timeout-minutes
}

// Title is a one-line description of the step: the first line of the
// command, the action, or the name.
func (s Step) Title() string {
	if s.Run != "" {
		lines := strings.Split(strings.TrimSpace(s.Run), "\n")
		for _, l := range lines {
			if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
				return l
			}
		}
		return strings.TrimSpace(lines[0])
	}
	if s.Uses != "" {
		return s.Uses
	}
	return s.Name
}

// More is the number of other non-empty command lines.
func (s Step) More() int {
	if s.Run == "" {
		return 0
	}
	n := 0
	for _, l := range strings.Split(s.Run, "\n") {
		if strings.TrimSpace(l) != "" {
			n++
		}
	}
	return n - 1
}

// Code is the title in backticks, with a note if the script is longer.
func (s Step) Code() string {
	c := "`" + s.Title() + "`"
	switch n := s.More(); {
	case n == 1:
		c += " (+1 line)"
	case n > 1:
		c += fmt.Sprintf(" (+%d lines)", n)
	}
	return c
}

// Skipped is a PR job that won't run locally, with the reason.
type Skipped struct {
	Workflow string `json:"workflow"`
	Job      string `json:"job"`
	Line     int    `json:"line"`
	Why      string `json:"why"`
}

// Options for Load.
type Options struct {
	Base string // target branch, for github.base_ref
}

const maxWorkflowSize = 1 << 20

// Load reads .github/workflows/*.yml under root and plans the PR jobs.
func Load(root string, opt Options) (*Plan, error) {
	dir := filepath.Join(root, ".github", "workflows")
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return &Plan{}, nil
	}
	if err != nil {
		return nil, err
	}
	p := &Plan{}
	for _, e := range entries {
		name := e.Name()
		if e.Type()&os.ModeSymlink != 0 || e.IsDir() || !(strings.HasSuffix(name, ".yml") || strings.HasSuffix(name, ".yaml")) {
			continue
		}
		rel := ".github/workflows/" + name
		fi, err := e.Info()
		if err != nil || fi.Size() > maxWorkflowSize {
			p.Warnings = append(p.Warnings, rel+": skipped (unreadable or over 1 MB)")
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			p.Warnings = append(p.Warnings, fmt.Sprintf("%s: %v", rel, err))
			continue
		}
		w, err := parseWorkflow(rel, data)
		if err != nil {
			p.Warnings = append(p.Warnings, fmt.Sprintf("%s: %v", rel, err))
			continue
		}
		planWorkflow(p, root, w, opt)
	}
	return p, nil
}

func planWorkflow(p *Plan, root string, w *workflow, opt Options) {
	if !w.OnPR {
		return
	}
	for _, j := range w.Jobs {
		loc := fmt.Sprintf("%s:%d", w.Path, j.Line)
		skip := func(why string) {
			p.Skipped = append(p.Skipped, Skipped{Workflow: w.Path, Job: j.ID, Line: j.Line, Why: why})
		}
		if j.Uses != "" {
			if hasCheckWords(j.ID + " " + j.Name + " " + j.Uses) {
				skip("calls the reusable workflow " + j.Uses + ", which isn't followed")
			} else {
				p.Ignored = append(p.Ignored, loc+" "+j.ID)
			}
			continue
		}
		sc := newScope(opt.Base)
		sc.matrix = firstMatrix(j.Matrix)
		out := Job{Workflow: w.Path, ID: j.ID, Name: j.Name, Line: j.Line, Services: j.Services}
		if len(j.Services) > 0 {
			out.Notes = append(out.Notes, "uses services ("+strings.Join(j.Services, ", ")+"); they aren't started, so failures here are marked as possibly environment-caused")
		}

		runsOn, unresolved := sc.expand(strings.Join(j.RunsOn, " "))
		switch {
		case unresolved != "":
			out.Notes = append(out.Notes, "runs-on uses "+unresolved+"; assumed Linux")
		case runsOn != "" && !isLinux(runsOn) && !strings.Contains(runsOn, "self-hosted"):
			if planSteps(&out, root, w, j, sc) {
				skip("runs on " + runsOn)
			}
			continue
		}
		if len(sc.matrix) > 0 {
			var kv []string
			for _, k := range sortedKeys(sc.matrix) {
				kv = append(kv, k+"="+sc.matrix[k])
			}
			out.Notes = append(out.Notes, "matrix: only the first combination ("+strings.Join(kv, ", ")+")")
		}
		if j.If != "" {
			if v, known := sc.cond(j.If); known && !v {
				continue // doesn't run for pull requests
			} else if !known {
				out.Notes = append(out.Notes, fmt.Sprintf("job condition `%s` can't be checked locally; assumed true", strings.TrimSpace(j.If)))
			}
		}
		if !planSteps(&out, root, w, j, sc) {
			p.Ignored = append(p.Ignored, loc+" "+j.ID)
			continue
		}
		p.Jobs = append(p.Jobs, out)
	}
}

// planSteps fills in the job's image and steps. It reports false when the
// job has no lint or test step, in which case it isn't planned.
func planSteps(out *Job, root string, w *workflow, j job, sc scope) bool {
	for k, v := range w.Env {
		sc.env[k] = v
	}
	for k, v := range j.Env {
		sc.env[k] = v
	}
	var tc []toolchain
	var steps []Step
	last := -1
	for _, s := range j.Steps {
		st := Step{Name: s.Name, Line: s.Line, Timeout: minutes(firstNonEmpty(s.Timeout, j.Timeout), sc)}
		if s.ContinueOnError != "" {
			if v, known := sc.cond(s.ContinueOnError); known {
				st.AllowFail = v
			} else {
				st.Notes = append(st.Notes, fmt.Sprintf("continue-on-error `%s` can't be checked locally; assumed false", s.ContinueOnError))
			}
		}
		where := fmt.Sprintf("%s:%d", w.Path, s.Line)
		if s.If != "" {
			if v, known := sc.cond(s.If); known && !v {
				continue
			} else if !known {
				st.Notes = append(st.Notes, fmt.Sprintf("condition `%s` can't be checked locally; assumed true", strings.TrimSpace(s.If)))
			}
		}
		if s.Uses != "" {
			name := actionName(s.Uses)
			if t, ok := detectToolchain(name, s.With, root, sc, where); ok {
				tc = append(tc, t)
				continue
			}
			if quietAction(name) {
				continue
			}
			st.Uses = name
			st.Kind = classify(s.Name, name)
			st.Skip = "GitHub action; runs only on GitHub"
			if strings.HasPrefix(name, "./") {
				st.Skip = "local action; composite actions aren't run"
			}
		} else {
			text, unresolved := sc.expand(s.Run)
			st.Run = text
			st.Kind = classify(s.Name, text)
			shell := firstNonEmpty(s.Shell, j.Defaults.Shell, w.Defaults.Shell)
			switch {
			case unresolved != "":
				st.Skip = "uses " + unresolved + ", which only exists on GitHub"
			case shell != "" && shell != "bash" && shell != "sh" && !strings.HasPrefix(shell, "bash ") && !strings.HasPrefix(shell, "sh "):
				st.Skip = "shell " + shell + " isn't supported"
			default:
				st.Skip = neverLocal(text)
			}
			dir, _ := sc.expand(firstNonEmpty(s.Dir, j.Defaults.Dir, w.Defaults.Dir))
			st.Dir = dir
			env := map[string]string{}
			for k, v := range sc.env {
				env[k] = v
			}
			for k, v := range s.Env {
				env[k] = v
			}
			for _, k := range sortedKeys(env) {
				v, unresolved := sc.expand(env[k])
				if unresolved != "" {
					st.Notes = append(st.Notes, "env "+k+" not set (it uses "+unresolved+")")
					continue
				}
				st.Env = append(st.Env, k+"="+v)
			}
		}
		steps = append(steps, st)
		if st.Kind == KindLint || st.Kind == KindTest {
			last = len(steps) - 1
		}
	}
	if last < 0 {
		return false
	}
	out.Steps = steps[:last+1]

	img, _ := sc.expand(j.Container)
	switch {
	case img != "" && !strings.Contains(img, "${{"):
		out.Image, out.ImageWhy = img, fmt.Sprintf("job container (%s:%d)", w.Path, j.Line)
	case len(tc) > 0:
		out.Image, out.ImageWhy = tc[0].image, tc[0].why
		for _, t := range tc[1:] {
			if t.image != tc[0].image {
				out.Notes = append(out.Notes, "also sets up "+t.name+"; it isn't in the image")
			}
		}
	default:
		out.Image, out.ImageWhy = fallbackImage, "no setup action found; generic image"
	}
	return true
}

// minutes reads a timeout-minutes value (0 if unset or not a number).
func minutes(v string, sc scope) time.Duration {
	v, unresolved := sc.expand(v)
	if v == "" || unresolved != "" {
		return 0
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
	if err != nil || f <= 0 {
		return 0
	}
	return time.Duration(f * float64(time.Minute))
}

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}

func actionName(uses string) string {
	if i := strings.Index(uses, "@"); i > 0 {
		return uses[:i]
	}
	return uses
}

// quietAction is an action that doesn't matter locally (checkout is done by
// copying the repo; caches and artifacts are only about CI speed or output).
func quietAction(name string) bool {
	switch name {
	case "actions/checkout", "actions/cache", "actions/cache/restore", "actions/cache/save",
		"actions/upload-artifact", "actions/download-artifact", "actions/github-script":
		return true
	}
	return strings.HasPrefix(name, "actions/cache")
}

var (
	lintRe  = regexp.MustCompile(`(?i)lint|golangci|eslint|prettier|\bruff\b|flake8|\bblack\b|isort|gofmt|gofumpt|go vet|staticcheck|clippy|cargo fmt|rustfmt|\bmypy\b|pyright|\btsc\b|typecheck|type-check|check:types|pre-commit|shellcheck|biome|stylelint|format:check|fmt-check|format --check|\bcheck\b`)
	testRe  = regexp.MustCompile(`(?i)(^|[\s/:;&|(])(test|tests|pytest|jest|vitest|mocha|tox|nox|ctest|rspec|phpunit|unittest)\b|cargo nextest`)
	buildRe = regexp.MustCompile(`(?i)\bbuild\b|\bcompile\b|\bmake\b`)
	setupRe = regexp.MustCompile(`(?i)\binstall\b|\bnpm ci\b|\byarn(\s+install\b|\s*$)|\bpip\b|poetry|uv sync|go mod download|\bbundle\b|apt-get|corepack|go get|rustup|component add`)
)

func hasCheckWords(s string) bool {
	return lintRe.MatchString(s) || testRe.MatchString(s)
}

var rank = map[string]int{KindOther: 0, KindSetup: 1, KindBuild: 2, KindTest: 3, KindLint: 3}

// classify labels a step from its command lines, falling back to its name.
// A line that installs something is setup even if it names a linter.
func classify(name, text string) string {
	best := KindOther
	for _, l := range strings.Split(text, "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") || strings.HasPrefix(l, "echo ") || strings.HasPrefix(l, "printf ") {
			continue
		}
		if k := lineKind(l); rank[k] > rank[best] {
			best = k
		}
	}
	if nk := lineKind(name); rank[nk] == 3 && rank[best] < 3 {
		return nk
	}
	return best
}

func lineKind(s string) string {
	switch {
	case setupRe.MatchString(s):
		return KindSetup
	case lintRe.MatchString(s):
		return KindLint
	case testRe.MatchString(s):
		return KindTest
	case buildRe.MatchString(s):
		return KindBuild
	}
	return KindOther
}

var neverLocalRes = []struct {
	re  *regexp.Regexp
	why string
}{
	{regexp.MustCompile(`(?m)(^|[\s;&|(])(docker|docker-compose|podman)\s+[a-z]`), "needs Docker inside the container"},
	{regexp.MustCompile(`(?m)(^|[\s;&|(])gh\s+(pr|api|release|issue|run|workflow|repo)\b`), "calls the GitHub API"},
	{regexp.MustCompile(`\b(npm|pnpm|yarn)\s+publish\b|twine upload|cargo publish|goreleaser`), "publishes a release"},
	{regexp.MustCompile(`git\s+push\b`), "pushes to git"},
	{regexp.MustCompile(`(?i)codecov|coveralls`), "uploads coverage"},
}

// neverLocal says why a command shouldn't run locally ("" if it can).
func neverLocal(cmd string) string {
	for _, n := range neverLocalRes {
		if n.re.MatchString(cmd) {
			return n.why
		}
	}
	return ""
}

const fallbackImage = "buildpack-deps:bookworm"

type toolchain struct {
	name, image, why string
}

var setupActions = []struct {
	match, name, repo, key, fileKey, def string
}{
	{"setup-go", "Go", "golang", "go-version", "go-version-file", ""},
	{"setup-node", "Node.js", "node", "node-version", "node-version-file", "lts"},
	{"setup-python", "Python", "python", "python-version", "python-version-file", "3"},
	{"setup-java", "Java", "eclipse-temurin", "java-version", "java-version-file", "21"},
	{"setup-bun", "Bun", "oven/bun", "bun-version", "bun-version-file", ""},
	{"rust-toolchain", "Rust", "rust", "toolchain", "", ""},
	{"setup-rust", "Rust", "rust", "toolchain", "", ""},
	{"setup-ruby", "Ruby", "ruby", "ruby-version", "", ""},
	{"setup-dotnet", ".NET", "mcr.microsoft.com/dotnet/sdk", "dotnet-version", "", "8.0"},
}

func detectToolchain(name string, with map[string]string, root string, sc scope, where string) (toolchain, bool) {
	base := path.Base(name)
	for _, a := range setupActions {
		if !strings.Contains(base, a.match) && !(a.repo == "rust" && strings.Contains(name, "rust-toolchain")) {
			continue
		}
		v, src := "", ""
		if raw := with[a.key]; raw != "" {
			if e, unresolved := sc.expand(raw); unresolved == "" {
				v, src = normVersion(e), a.key+" "+strings.TrimSpace(e)
			}
		} else if f := with[a.fileKey]; a.fileKey != "" && f != "" {
			v, src = versionFromFile(root, f), a.fileKey+" "+f
		} else if a.repo == "golang" {
			v, src = versionFromFile(root, "go.mod"), "go.mod"
		}
		tag := v
		if tag == "" {
			tag = a.def
		}
		if tag == "" {
			tag = "latest"
		}
		why := fmt.Sprintf("%s (%s)", base, where)
		if src != "" {
			why = fmt.Sprintf("%s %s (%s)", base, src, where)
		}
		return toolchain{name: a.name, image: a.repo + ":" + tag, why: why}, true
	}
	return toolchain{}, false
}

var tagRe = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z._-]{0,63}$`)

func normVersion(v string) string {
	v = strings.Trim(strings.TrimSpace(v), `"'`)
	if strings.HasPrefix(v, "lts/") {
		v = strings.TrimPrefix(v, "lts/")
		if v == "*" {
			v = "lts"
		}
	}
	v = strings.TrimLeft(v, "^~>=< v")
	for strings.HasSuffix(v, ".x") || strings.HasSuffix(v, ".*") {
		v = v[:len(v)-2]
	}
	switch v {
	case "", "stable", "latest", "*", "x", "oldstable":
		return ""
	}
	if !tagRe.MatchString(v) {
		return ""
	}
	return v
}

var goLineRe = regexp.MustCompile(`^(?:go|toolchain go)\s*(\d+\.\d+(?:\.\d+)?)\s*$`)

// versionFromFile reads a version from go.mod, .nvmrc, .python-version and
// the like. It only reads files inside root.
func versionFromFile(root, rel string) string {
	clean := filepath.Clean(filepath.FromSlash(rel))
	if filepath.IsAbs(clean) || strings.HasPrefix(clean, "..") {
		return ""
	}
	f, err := os.Open(filepath.Join(root, clean))
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	isGoMod := path.Base(filepath.ToSlash(clean)) == "go.mod"
	var goV string
	for sc.Scan() {
		l := strings.TrimSpace(sc.Text())
		if !isGoMod {
			if l != "" && !strings.HasPrefix(l, "#") {
				return normVersion(l)
			}
			continue
		}
		if m := goLineRe.FindStringSubmatch(l); m != nil {
			if strings.HasPrefix(l, "toolchain") {
				return m[1]
			}
			goV = m[1]
		}
	}
	return goV
}

// Counts returns how many steps would run and how many are skipped.
func (p *Plan) Counts() (run, skipped int) {
	for _, j := range p.Jobs {
		for _, s := range j.Steps {
			if s.Skip == "" {
				run++
			} else {
				skipped++
			}
		}
	}
	return run, skipped
}

// Filter keeps the jobs whose ID or name contains sub (case-insensitive).
func (p *Plan) Filter(sub string) {
	if sub == "" {
		return
	}
	var keep []Job
	for _, j := range p.Jobs {
		if strings.Contains(strings.ToLower(j.ID+" "+j.Name+" "+j.Label()), strings.ToLower(sub)) {
			keep = append(keep, j)
		}
	}
	p.Jobs = keep
}
