// Command pr-preflight checks a contribution against a repository's written
// contributing rules before the pull request is opened.
package main

import (
	"fmt"
	"io"
	"os"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

const usage = `pr-preflight: check a contribution against a repo's written rules

Usage:
  pr-preflight version
  pr-preflight rules [path]     (not implemented yet)
  pr-preflight check [path]     (not implemented yet)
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
	case "rules", "check":
		fmt.Fprintf(stderr, "pr-preflight: %q is not implemented yet\n", args[0])
		return 2
	default:
		fmt.Fprintf(stderr, "pr-preflight: unknown command %q\n\n%s", args[0], usage)
		return 2
	}
}
