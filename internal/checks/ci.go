package checks

import (
	"fmt"
	"strings"
)

func ciCommands(in Input) Result {
	const name = "ci-commands"
	p := in.CI
	if p == nil || len(p.Jobs) == 0 {
		return skip(name, "no CI job runs lint or test commands on pull requests")
	}
	run, skipped := p.Counts()
	var jobs []string
	for _, j := range p.Jobs {
		jobs = append(jobs, j.Label())
	}
	if !in.CIRan {
		var d []string
		for _, j := range p.Jobs {
			for _, s := range j.Steps {
				if len(d) == maxManualItems {
					break
				}
				if s.Skip == "" {
					d = append(d, fmt.Sprintf("%s: %s", j.Label(), s.Code()))
				}
			}
		}
		if run > len(d) {
			d = append(d, fmt.Sprintf("... %d in all (run `pr-preflight ci` to see the plan)", run))
		}
		them := verb(run, "it", "them")
		s := fmt.Sprintf("CI runs %s on PRs (%s); run %s, or rerun with --run to run %s in Docker", plural(run, "command"), strings.Join(jobs, ", "), them, them)
		if skipped > 0 {
			s += fmt.Sprintf(" (%d more can't run locally)", skipped)
		}
		return Result{Check: name, Status: Manual, Summary: s, Details: d}
	}
	var failed, shaky []string
	passed, notRun := 0, 0
	for _, jo := range in.CIResults {
		for _, o := range jo.Steps {
			switch {
			case o.Failed():
				why := fmt.Sprintf("exit %d", o.Exit)
				if o.Why != "" {
					why = o.Why
				}
				line := fmt.Sprintf("%s: %s %s", jo.Job.Label(), o.Step.Code(), why)
				if o.Log != "" {
					line += " (log: " + o.Log + ")"
				}
				failed = append(failed, line)
			case o.Shaky():
				line := fmt.Sprintf("%s: %s exit %d, not counted: %s", jo.Job.Label(), o.Step.Code(), o.Exit, o.Reason())
				if o.Log != "" {
					line += " (log: " + o.Log + ")"
				}
				shaky = append(shaky, line)
			case o.Ran && o.Exit == 0:
				passed++
			default:
				notRun++
			}
		}
	}
	var d []string
	if in.CIDirty {
		d = append(d, "Your working tree has uncommitted changes; the run used the last commit ("+in.CICommit+") without them.")
	}
	if in.TestingFile != "" {
		d = append(d, "Draft Testing section: "+in.TestingFile)
	}
	ran := len(failed) + len(shaky) + passed
	switch {
	case len(failed) > 0:
		details := append(append(failed, shaky...), "The commands ran as root in the container; on GitHub they run as a non-root user. A test that expects a permission error can fail here only.")
		return Result{Check: name, Status: Fail,
			Summary: fmt.Sprintf("%d of %s failed in Docker", len(failed), plural(ran, "CI command")),
			Details: append(details, d...)}
	case len(shaky) > 0:
		return Result{Check: name, Status: Manual,
			Summary: fmt.Sprintf("%d of %s failed in Docker, in ways that may not be your change (environment, or allowed to fail); check %s", len(shaky), plural(ran, "CI command"), verb(len(shaky), "it", "them")),
			Details: append(shaky, d...)}
	case passed == 0:
		return Result{Check: name, Status: Manual, Summary: "none of the CI commands could run locally", Details: d}
	}
	s := allOf(passed, "CI command") + " that could run passed in Docker"
	if notRun > 0 {
		s += fmt.Sprintf("; %d not run (see the Testing draft)", notRun)
	}
	return Result{Check: name, Status: Pass, Summary: s, Details: d}
}
