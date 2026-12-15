// Command pr-preflight checks a contribution against a repository's written
// contributing rules before the pull request is opened.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/kundan121/pr-preflight/internal/gitrepo"
	"github.com/kundan121/pr-preflight/internal/report"
	"github.com/kundan121/pr-preflight/internal/rules"
	"github.com/kundan121/pr-preflight/internal/sources"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

const usage = `pr-preflight: check a contribution against a repo's written rules

Usage:
  pr-preflight rules [flags] [path]   list the rules the repo wrote down, with file:line
  pr-preflight check [flags] [path]   check the current branch against those rules
  pr-preflight ci [flags] [path]      show the lint/test commands CI runs on PRs, as check --run would run them
  pr-preflight version

Flags for rules:
  --json                    print JSON instead of markdown
  --default-branch <name>   the repo's default branch (default: read from git origin/HEAD)

Flags for check (plus --json and --default-branch):
  --base <branch>           branch the PR will target (default: the documented target, else the default branch)
  --body <file>             your PR description, to check template sections, linked issue and AI disclosure
  --issue <n>               the issue the PR is for
  --ai-used                 you used AI tools for this change (checks the disclosure rule, if any)
  --online                  look up --issue on GitHub (read-only; uses GITHUB_TOKEN if set)
  --user <login>            your GitHub login, to check you are the assignee
  --run                     run the CI lint/test commands in Docker (one throwaway container per job)
  --job <text>              with --run, only jobs whose name contains <text>
  --timeout <duration>      with --run, limit per command (default: the workflow's timeout-minutes, else 10m;
                            if you pass it, it wins over the workflow)
  --offline                 with --run, give containers no network and don't fetch
                            submodules that aren't checked out locally
  --testing <file>          with --run, where to write the Testing draft (default: .git/pr-preflight/testing.md)

Flags for ci: --json, --job <text>

check exits 0 if nothing failed, 1 if a check failed, 2 on usage errors and
3 if pr-preflight itself hit an error.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "version", "--version":
		fmt.Fprintln(stdout, "pr-preflight", version)
		return 0
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	case "rules":
		return runRules(args[1:], stdout, stderr)
	case "check":
		return runCheck(args[1:], stdout, stderr)
	case "ci":
		return runCI(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "pr-preflight: unknown command %q\n\n%s", args[0], usage)
		return 2
	}
}

func runRules(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("rules", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "print JSON")
	defBranch := fs.String("default-branch", "", "default branch")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 1 {
		fmt.Fprintln(stderr, "pr-preflight rules: give at most one path")
		return 2
	}
	path := "."
	if fs.NArg() == 1 {
		path = fs.Arg(0)
	}
	if fi, err := os.Stat(path); err != nil || !fi.IsDir() {
		fmt.Fprintf(stderr, "pr-preflight rules: %s is not a directory\n", path)
		return 2
	}
	if *defBranch == "" {
		*defBranch = gitrepo.Repo{Dir: path}.DefaultBranch()
	}
	srcs, err := sources.Collect(path)
	if err != nil {
		fmt.Fprintf(stderr, "pr-preflight rules: %v\n", err)
		return 1
	}
	reqs := rules.Extract(srcs, rules.Options{DefaultBranch: *defBranch})
	meta := report.RulesMeta{Path: path, DefaultBranch: *defBranch, Sources: []string{}}
	for _, s := range srcs {
		if s.Kind.RuleSource() {
			meta.Sources = append(meta.Sources, s.Path)
		}
	}
	if *asJSON {
		err = report.RulesJSON(stdout, meta, reqs)
	} else {
		err = report.RulesMarkdown(stdout, meta, reqs)
	}
	if err != nil {
		fmt.Fprintf(stderr, "pr-preflight rules: %v\n", err)
		return 1
	}
	return 0
}
