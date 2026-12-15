package ci

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Docker is the small part of the docker CLI that Run uses. Tests use a fake.
type Docker interface {
	// Start runs a container from image that stays up until Stop. It is
	// started with --rm, so stopping it also removes it.
	Start(ctx context.Context, image string) (id string, err error)
	// CopyIn copies the contents of dir to /work in the container.
	CopyIn(ctx context.Context, id, dir string) error
	// Exec runs script with bash (or sh) in /work/<dir> and returns the
	// exit code. Output goes to out.
	Exec(ctx context.Context, id, dir string, env []string, script string, out io.Writer) (int, error)
	Stop(id string)
}

// Outcome is what happened to one planned step.
type Outcome struct {
	Step     Step          `json:"step"`
	Ran      bool          `json:"ran"`
	Exit     int           `json:"exit"`
	Duration time.Duration `json:"duration_ns"`
	Tail     []string      `json:"tail,omitempty"` // last lines of output
	Log      string        `json:"log,omitempty"`
	Why      string        `json:"why,omitempty"`     // why it didn't run, or what went wrong
	Missing  string        `json:"missing,omitempty"` // a command the image doesn't have
	Doubt    string        `json:"doubt,omitempty"`   // why a failure may be the environment's, not the change's
	Allowed  bool          `json:"allowed,omitempty"` // failed, but the step has continue-on-error
	Notes    []string      `json:"notes,omitempty"`
}

// Failed reports whether the step ran and failed in a way that points at the
// change: not a command missing from the image, not something the local
// environment likely caused, and not a step CI allows to fail.
func (o Outcome) Failed() bool {
	return o.Ran && o.Exit != 0 && o.Missing == "" && o.Doubt == "" && !o.Allowed
}

// Shaky reports a failure that doesn't count as Failed: it may come from the
// environment, or CI allows it.
func (o Outcome) Shaky() bool {
	return o.Ran && o.Exit != 0 && o.Missing == "" && !o.Failed()
}

// Reason says why a Shaky outcome isn't counted as a failure.
func (o Outcome) Reason() string {
	if o.Doubt != "" {
		return o.Doubt
	}
	if o.Allowed {
		return "the workflow allows this step to fail (continue-on-error)"
	}
	return ""
}

// notFoundRes match "command not found" messages from shells, Go's os/exec
// and Bun/Node. Only bare command names count: a missing "./scripts/x.sh"
// is a file in the repo, and a change that removes it really breaks CI.
var notFoundRes = []*regexp.Regexp{
	regexp.MustCompile(`(?:^|: )([\w.+-]+): (?:command )?not found\s*$`),
	regexp.MustCompile(`exec: "([\w.+-]+)": executable file not found in \$PATH`),
	regexp.MustCompile(`[Ee]xecutable not found in \$PATH: "([\w.+-]+)"`),
	regexp.MustCompile(`spawn ([\w.+-]+) ENOENT`),
}

// missingCommand finds a "not found" message for a command near the end of
// the output.
func missingCommand(tail []string) string {
	for i := len(tail) - 1; i >= 0 && i >= len(tail)-8; i-- {
		for _, re := range notFoundRes {
			if m := re.FindStringSubmatch(tail[i]); m != nil {
				return m[1]
			}
		}
	}
	return ""
}

// JobOutcome is the result of one job.
type JobOutcome struct {
	Job   Job       `json:"job"`
	Steps []Outcome `json:"steps"`
}

// RunOptions for Run.
type RunOptions struct {
	RepoDir      string
	LogDir       string        // a log file per step goes here ("" = none)
	Timeout      time.Duration // per step, unless the workflow sets timeout-minutes
	ForceTimeout bool          // use Timeout even where the workflow sets one (an explicit --timeout)
	StartTimeout time.Duration // pulling and starting the image
	Progress     io.Writer     // one line per step ("" = quiet)
}

// TailLines is how many output lines an Outcome keeps.
const TailLines = 30

// baseEnv is set for every step. The GITHUB_* files exist so steps that
// write to them don't fail; nothing reads them back.
var baseEnv = []string{
	"CI=true", "GITHUB_EVENT_NAME=pull_request", "GITHUB_WORKSPACE=/work",
	"GITHUB_OUTPUT=/tmp/prp/output", "GITHUB_ENV=/tmp/prp/env", "GITHUB_PATH=/tmp/prp/path",
	"GITHUB_STEP_SUMMARY=/tmp/prp/summary", "RUNNER_OS=Linux", "RUNNER_TEMP=/tmp",
}

// prelude prepares a fresh container. sudo is a pass-through because steps
// often use it and the container already runs as root.
const prelude = `mkdir -p /tmp/prp && for f in output env path summary; do : > /tmp/prp/$f; done
command -v sudo >/dev/null 2>&1 || { printf '#!/bin/sh\nexec "$@"\n' > /usr/local/bin/sudo && chmod +x /usr/local/bin/sudo; } 2>/dev/null
true`

// Run runs the plan's jobs, one fresh container per job. A job stops at its
// first failing step, as on GitHub, except after a command missing from the
// image or a continue-on-error step.
func Run(ctx context.Context, d Docker, p *Plan, opt RunOptions) []JobOutcome {
	if opt.Timeout == 0 {
		opt.Timeout = 10 * time.Minute
	}
	if opt.StartTimeout == 0 {
		opt.StartTimeout = 15 * time.Minute
	}
	progress := opt.Progress
	if progress == nil {
		progress = io.Discard
	}
	total, _ := p.Counts()
	n := 0
	var out []JobOutcome
	for ji, j := range p.Jobs {
		jo := JobOutcome{Job: j}
		notRun := func(from int, why string) {
			for _, s := range j.Steps[from:] {
				o := Outcome{Step: s, Why: s.Skip}
				if o.Why == "" {
					o.Why = why
				}
				jo.Steps = append(jo.Steps, o)
			}
		}
		runnable := false
		for _, s := range j.Steps {
			runnable = runnable || s.Skip == ""
		}
		if !runnable {
			notRun(0, "")
			out = append(out, jo)
			continue
		}
		fmt.Fprintf(progress, "pr-preflight: starting %s for %s\n", j.Image, j.Label())
		sctx, cancel := context.WithTimeout(ctx, opt.StartTimeout)
		id, err := d.Start(sctx, j.Image)
		if err == nil {
			// Copy first: exec runs in /work, which the copy creates.
			if err = d.CopyIn(sctx, id, opt.RepoDir); err != nil {
				d.Stop(id)
			} else {
				_, _ = d.Exec(sctx, id, "", nil, prelude, io.Discard)
			}
		}
		cancel()
		if err != nil {
			notRun(0, "container didn't start: "+oneLine(err.Error()))
			out = append(out, jo)
			continue
		}
		missing := "" // first command found missing in this job
		for si, s := range j.Steps {
			if s.Skip != "" {
				jo.Steps = append(jo.Steps, Outcome{Step: s, Why: s.Skip})
				continue
			}
			n++
			o := runStep(ctx, d, id, s, opt, fmt.Sprintf("%02d-%02d-%s", ji+1, si+1, slug(j.ID+"-"+firstNonEmpty(s.Name, s.Title()))))
			if o.Ran && o.Exit != 0 && o.Missing == "" && o.Doubt == "" {
				switch {
				case len(j.Services) > 0:
					o.Doubt = "the job uses services (" + strings.Join(j.Services, ", ") + ") that weren't started"
				case missing != "":
					o.Doubt = "may be caused by `" + missing + "` missing from the image earlier in the job"
				}
			}
			if o.Ran && o.Exit != 0 && s.AllowFail {
				o.Allowed = true
			}
			fmt.Fprintf(progress, "pr-preflight: [%d/%d] %s: %s ... %s\n", n, total, j.Label(), s.Title(), status(o))
			switch {
			case o.Missing != "":
				// A missing command usually left nothing half done, so carry
				// on and say so rather than hide the rest of the job.
				if missing == "" {
					missing = o.Missing
				}
				o.Notes = append(o.Notes, "`"+o.Missing+"` wasn't in the image; the job carried on with the next step")
			case o.Allowed:
				o.Notes = append(o.Notes, "failed, but the step has continue-on-error, so the job carried on (as on GitHub)")
			}
			jo.Steps = append(jo.Steps, o)
			if o.Missing != "" || o.Allowed {
				continue
			}
			if !o.Ran || o.Exit != 0 {
				why := "an earlier step in the job failed"
				for _, rest := range j.Steps[si+1:] {
					if rest.Skip == "" {
						n++
					}
				}
				notRun(si+1, why)
				break
			}
		}
		d.Stop(id)
		out = append(out, jo)
	}
	return out
}

func status(o Outcome) string {
	switch {
	case !o.Ran:
		return "not run (" + o.Why + ")"
	case o.Missing != "":
		return fmt.Sprintf("exit %d (%s isn't in the image)", o.Exit, o.Missing)
	case o.Shaky():
		return fmt.Sprintf("exit %d (not counted: %s)", o.Exit, o.Reason())
	case o.Why != "":
		return o.Why
	}
	return fmt.Sprintf("exit %d (%s)", o.Exit, o.Duration.Round(time.Second))
}

func runStep(ctx context.Context, d Docker, id string, s Step, opt RunOptions, logName string) Outcome {
	o := Outcome{Step: s}
	tail := &tailWriter{max: TailLines}
	var w io.Writer = tail
	if opt.LogDir != "" {
		if err := os.MkdirAll(opt.LogDir, 0o755); err == nil {
			p := filepath.Join(opt.LogDir, logName+".log")
			if f, err := os.Create(p); err == nil {
				defer f.Close()
				fmt.Fprintf(f, "$ %s\n", s.Run)
				w = io.MultiWriter(tail, f)
				o.Log = p
			}
		}
	}
	limit := opt.Timeout
	if s.Timeout > 0 && !opt.ForceTimeout {
		limit = s.Timeout
	}
	sctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	start := time.Now()
	env := append(append([]string{}, baseEnv...), s.Env...)
	code, err := d.Exec(sctx, id, s.Dir, env, s.Run, w)
	o.Duration = time.Since(start)
	o.Tail = tail.lines()
	switch {
	case errors.Is(sctx.Err(), context.DeadlineExceeded):
		// Says more about the machine than the change.
		o.Ran, o.Exit, o.Doubt = true, -1, fmt.Sprintf("timed out after %s", limit)
	case err != nil:
		o.Why = "couldn't run: " + oneLine(err.Error())
	default:
		o.Ran, o.Exit = true, code
		switch code {
		case 0:
		case 125:
			o.Doubt = "docker exec itself failed (exit 125)"
		case 137:
			o.Doubt = "the process was killed (exit 137, often out of memory)"
		default:
			o.Missing = missingCommand(o.Tail)
		}
	}
	return o
}

var slugRe = regexp.MustCompile(`[^a-zA-Z0-9]+`)

func slug(s string) string {
	s = strings.Trim(slugRe.ReplaceAllString(strings.ToLower(s), "-"), "-")
	if len(s) > 40 {
		s = strings.TrimRight(s[:40], "-")
	}
	return s
}

func oneLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	return s
}

// errorLineRe picks lines worth keeping from long output: test failures,
// panics and errors. Test runners print them early and bury them under
// passing lines.
var errorLineRe = regexp.MustCompile(`^\s*(--- FAIL|FAIL\b|FAILED|panic:|Error:|error(\[\w+\])?:|ERROR\b|✗|×|✕)`)

// maxErrorLines caps the error lines kept besides the tail.
const maxErrorLines = 20

// tailWriter keeps the last max lines written to it, and the first error
// lines it sees.
type tailWriter struct {
	max    int
	buf    []string
	part   []byte
	errs   []string
	errIdx []int // line numbers of errs
	total  int
}

func (t *tailWriter) Write(p []byte) (int, error) {
	data := append(t.part, p...)
	for {
		i := bytes.IndexByte(data, '\n')
		if i < 0 {
			break
		}
		t.add(strings.TrimRight(string(data[:i]), "\r"))
		data = data[i+1:]
	}
	t.part = append([]byte{}, data...)
	return len(p), nil
}

// ansiRe matches terminal escape sequences (colours, cursor moves), which
// test runners print even when CI=true.
var ansiRe = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]|\x1b\][^\x07]*\x07`)

func (t *tailWriter) add(l string) {
	l = ansiRe.ReplaceAllString(l, "")
	t.total++
	if len(t.errs) < maxErrorLines && errorLineRe.MatchString(l) {
		t.errs = append(t.errs, l)
		t.errIdx = append(t.errIdx, t.total)
	}
	t.buf = append(t.buf, l)
	if len(t.buf) > t.max {
		t.buf = t.buf[len(t.buf)-t.max:]
	}
}

// lines returns the tail. If error lines scrolled out of it, they come
// first, then "...", then the last few lines.
func (t *tailWriter) lines() []string {
	out := append([]string{}, t.buf...)
	if len(t.part) > 0 {
		out = append(out, string(t.part))
		if len(out) > t.max {
			out = out[len(out)-t.max:]
		}
	}
	firstInTail := t.total - len(t.buf) + 1
	var early []string
	for i, l := range t.errs {
		if t.errIdx[i] < firstInTail {
			early = append(early, l)
		}
	}
	if len(early) == 0 {
		return out
	}
	keep := 10
	if len(out) < keep {
		keep = len(out)
	}
	return append(append(early, "..."), out[len(out)-keep:]...)
}

// CLI runs the docker command-line client.
type CLI struct {
	Bin     string // "docker" if empty
	Offline bool   // --network none
}

func (c CLI) bin() string {
	if c.Bin == "" {
		return "docker"
	}
	return c.Bin
}

// Available checks that docker is installed and the daemon answers.
func (c CLI) Available(ctx context.Context) error {
	out, err := exec.CommandContext(ctx, c.bin(), "version", "--format", "{{.Server.Version}}").CombinedOutput()
	if err != nil {
		return fmt.Errorf("docker isn't available: %s", oneLine(firstNonEmpty(string(out), err.Error())))
	}
	return nil
}

// Start implements Docker.
func (c CLI) Start(ctx context.Context, image string) (string, error) {
	args := []string{"run", "-d", "--rm", "--label", "pr-preflight=1", "--security-opt", "no-new-privileges",
		"--entrypoint", "tail"}
	if c.Offline {
		args = append(args, "--network", "none")
	}
	args = append(args, image, "-f", "/dev/null")
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, c.bin(), args...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("docker run %s: %s", image, lastLine(firstNonEmpty(stderr.String(), err.Error())))
	}
	return strings.TrimSpace(stdout.String()), nil
}

// CopyIn implements Docker.
func (c CLI) CopyIn(ctx context.Context, id, dir string) error {
	out, err := exec.CommandContext(ctx, c.bin(), "cp", filepath.Clean(dir)+string(filepath.Separator)+".", id+":/work").CombinedOutput()
	if err != nil {
		return fmt.Errorf("docker cp: %s", lastLine(firstNonEmpty(string(out), err.Error())))
	}
	return nil
}

// shellWrapper runs $1 with bash like GitHub does, or sh if there's no bash.
const shellWrapper = `if command -v bash >/dev/null 2>&1; then exec bash --noprofile --norc -eo pipefail -c "$1"; else exec sh -e -c "$1"; fi`

// Exec implements Docker.
func (c CLI) Exec(ctx context.Context, id, dir string, env []string, script string, out io.Writer) (int, error) {
	args := []string{"exec", "-w", "/work"}
	if dir = filepath.ToSlash(dir); strings.HasPrefix(dir, "/") {
		args[2] = dir
	} else if dir != "" {
		args[2] = "/work/" + strings.TrimPrefix(dir, "./")
	}
	for _, e := range env {
		args = append(args, "-e", e)
	}
	args = append(args, id, "sh", "-c", shellWrapper, "pr-preflight", script)
	cmd := exec.CommandContext(ctx, c.bin(), args...)
	cmd.Stdout, cmd.Stderr = out, out
	err := cmd.Run()
	var ee *exec.ExitError
	if errors.As(err, &ee) && ctx.Err() == nil {
		return ee.ExitCode(), nil
	}
	if err != nil {
		return -1, err
	}
	return 0, nil
}

// Stop implements Docker. The container was started with --rm, so this
// also removes it.
func (c CLI) Stop(id string) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	_ = exec.CommandContext(ctx, c.bin(), "stop", "-t", "2", id).Run()
}

func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}
