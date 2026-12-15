package report

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"path"
	"strings"
	"time"

	"github.com/kundan121/pr-preflight/internal/ci"
)

func stepLoc(j ci.Job, s ci.Step) string {
	return fmt.Sprintf("%s:%d", path.Base(j.Workflow), s.Line)
}

// PlanMarkdown prints what `check --run` would run.
func PlanMarkdown(out io.Writer, repo string, p *ci.Plan) error {
	w := bufio.NewWriter(out)
	fmt.Fprintf(w, "# pr-preflight ci: %s\n\n", repo)
	run, skipped := p.Counts()
	if len(p.Jobs) == 0 {
		fmt.Fprintln(w, "No workflow job runs lint or test commands on pull requests.")
	} else {
		jobs := fmt.Sprintf("%d jobs run", len(p.Jobs))
		if len(p.Jobs) == 1 {
			jobs = "1 job runs"
		}
		fmt.Fprintf(w, "%s lint or test commands on pull requests. %s would run in Docker with `check --run`; %d can't run locally.\n",
			jobs, plural(run, "step"), skipped)
	}
	for _, j := range p.Jobs {
		fmt.Fprintf(w, "\n## %s\n\n", j.Label())
		fmt.Fprintf(w, "Image `%s`, from %s.\n", j.Image, j.ImageWhy)
		for _, n := range j.Notes {
			fmt.Fprintf(w, "Note: %s.\n", n)
		}
		fmt.Fprintln(w)
		for i, s := range j.Steps {
			if s.Skip != "" {
				fmt.Fprintf(w, "%d. not run (%s): %s (%s)\n", i+1, s.Skip, s.Code(), stepLoc(j, s))
			} else {
				dir := ""
				if s.Dir != "" {
					dir = " in `" + s.Dir + "`"
				}
				fmt.Fprintf(w, "%d. %s: %s%s (%s)\n", i+1, s.Kind, s.Code(), dir, stepLoc(j, s))
			}
			for _, n := range s.Notes {
				fmt.Fprintf(w, "   - %s\n", n)
			}
		}
	}
	if len(p.Skipped) > 0 {
		fmt.Fprintln(w, "\n## Jobs that can't run locally")
		fmt.Fprintln(w)
		for _, s := range p.Skipped {
			fmt.Fprintf(w, "- %s / %s (%s:%d): %s\n", path.Base(s.Workflow), s.Job, path.Base(s.Workflow), s.Line, s.Why)
		}
	}
	if len(p.Ignored) > 0 {
		if len(p.Ignored) == 1 {
			fmt.Fprintln(w, "\n1 other PR job has no lint or test step and is left out.")
		} else {
			fmt.Fprintf(w, "\n%d other PR jobs have no lint or test step and are left out.\n", len(p.Ignored))
		}
	}
	for _, x := range p.Warnings {
		fmt.Fprintf(w, "\nWarning: %s\n", x)
	}
	return w.Flush()
}

// PlanJSON prints the plan as JSON.
func PlanJSON(out io.Writer, p *ci.Plan) error {
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	return enc.Encode(p)
}

func dur(d time.Duration) string {
	if d < time.Second {
		return "<1s"
	}
	return d.Round(time.Second).String()
}

// RootNote explains the main way a local run differs from GitHub's.
const RootNote = "Commands ran as root inside the container. GitHub runs them as a non-root user, so a test that expects a permission error can fail here and pass there."

// DirtyNote says the run didn't include uncommitted changes.
const DirtyNote = "The working tree had uncommitted or untracked changes. They weren't included: the run used the commit above."

// TestingMeta describes what was run.
type TestingMeta struct {
	Version string
	Commit  string // the commit that was copied into the containers
	Dirty   bool   // the working tree had changes that weren't included
}

// TestingMarkdown writes a draft "Testing" section for a PR description. It
// lists only what actually ran, with real exit codes, and then what didn't
// run and why.
func TestingMarkdown(out io.Writer, meta TestingMeta, results []ci.JobOutcome, skippedJobs []ci.Skipped) error {
	w := bufio.NewWriter(out)
	fmt.Fprintln(w, "## Testing")
	fmt.Fprintln(w)
	var ran, notRun []string
	var notes []string
	for _, jo := range results {
		j := jo.Job
		for _, n := range j.Notes {
			notes = append(notes, j.Label()+": "+n)
		}
		for _, o := range jo.Steps {
			s := o.Step
			for _, n := range s.Notes {
				if o.Ran {
					notes = append(notes, fmt.Sprintf("%s, %s: %s", j.Label(), stepLoc(j, s), n))
				}
			}
			for _, n := range o.Notes {
				notes = append(notes, fmt.Sprintf("%s, %s: %s", j.Label(), stepLoc(j, s), n))
			}
			if o.Missing != "" {
				notRun = append(notRun, fmt.Sprintf("- %s (%s, %s): started, but `%s` isn't in the image `%s` (exit %d)", s.Code(), j.Label(), stepLoc(j, s), o.Missing, j.Image, o.Exit))
				continue
			}
			if !o.Ran {
				notRun = append(notRun, fmt.Sprintf("- %s (%s, %s): %s", s.Code(), j.Label(), stepLoc(j, s), o.Why))
				continue
			}
			mark, res := "✅", fmt.Sprintf("exit %d", o.Exit)
			switch {
			case o.Failed():
				mark = "❌"
			case o.Shaky():
				mark = "⚠️"
				if o.Exit >= 0 {
					res += ", not counted as a failure: " + o.Reason()
				} else {
					res = o.Reason()
				}
			}
			line := fmt.Sprintf("- %s %s (%s, `%s`): %s, %s", mark, s.Code(), j.Label(), j.Image, res, dur(o.Duration))
			if o.Exit != 0 && len(o.Tail) > 0 {
				line += "\n\n  ```\n"
				for _, l := range o.Tail {
					line += "  " + l + "\n"
				}
				line += "  ```"
			}
			ran = append(ran, line)
		}
	}
	for _, s := range skippedJobs {
		notRun = append(notRun, fmt.Sprintf("- job %s / %s (%s:%d): %s", path.Base(s.Workflow), s.Job, path.Base(s.Workflow), s.Line, s.Why))
	}
	if len(ran) == 0 {
		fmt.Fprintln(w, "Nothing from the repo's CI could be run locally.")
	} else {
		on := ""
		if meta.Commit != "" {
			on = " on commit " + meta.Commit
		}
		fmt.Fprintf(w, "Ran the PR checks from the repo's CI workflows locally in Docker%s (pr-preflight %s):\n\n", on, meta.Version)
		fmt.Fprintln(w, strings.Join(ran, "\n"))
	}
	if len(notRun) > 0 {
		fmt.Fprintln(w, "\nNot run:")
		fmt.Fprintln(w)
		fmt.Fprintln(w, strings.Join(notRun, "\n"))
	}
	if len(ran) > 0 {
		notes = append(notes, RootNote)
		if meta.Dirty {
			notes = append(notes, DirtyNote)
		}
	}
	if len(notes) > 0 {
		fmt.Fprintln(w, "\nNotes:")
		fmt.Fprintln(w)
		for _, n := range notes {
			fmt.Fprintf(w, "- %s\n", n)
		}
	}
	return w.Flush()
}
