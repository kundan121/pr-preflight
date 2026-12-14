// Command pr-preflight checks a contribution against a repository's written
// contributing rules before the pull request is opened.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/kundan121/pr-preflight/internal/report"
	"github.com/kundan121/pr-preflight/internal/rules"
	"github.com/kundan121/pr-preflight/internal/sources"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

const usage = `pr-preflight: check a contribution against a repo's written rules

Usage:
  pr-preflight rules [flags] [path]   list the rules the repo wrote down, with file:line
  pr-preflight check [path]           (not implemented yet)
  pr-preflight version

Flags for rules:
  --json                    print JSON instead of markdown
  --default-branch <name>   the repo's default branch (default: read from git origin/HEAD)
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
		fmt.Fprintf(stderr, "pr-preflight: %q is not implemented yet\n", args[0])
		return 2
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
		*defBranch = gitDefaultBranch(path)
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

// gitDefaultBranch reads origin's HEAD from a clone ("" if unknown). It only
// reads local refs; it never talks to the network.
func gitDefaultBranch(path string) string {
	out, err := exec.Command("git", "-C", path, "symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD").Output()
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(strings.TrimSpace(string(out)), "origin/")
}
