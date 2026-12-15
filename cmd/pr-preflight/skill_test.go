// The skill (skill/SKILL.md) is kept in step with the CLI: every flag and
// subcommand it tells an agent to use must exist. This test lives here, not in
// skill/, so that installing the skill copies only SKILL.md.
package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}

func TestFrontmatter(t *testing.T) {
	s := read(t, "../../skill/SKILL.md")
	if !strings.HasPrefix(s, "---\n") {
		t.Fatal("SKILL.md must start with YAML frontmatter")
	}
	front, _, ok := strings.Cut(s[4:], "\n---\n")
	if !ok {
		t.Fatal("frontmatter isn't closed")
	}
	fields := map[string]string{}
	for _, line := range strings.Split(front, "\n") {
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			t.Fatalf("frontmatter line %q isn't key: value", line)
		}
		fields[k] = strings.TrimSpace(v)
	}
	if fields["name"] != "pr-preflight" {
		t.Errorf("name = %q", fields["name"])
	}
	// Claude Code caps the description at 1024 characters.
	if d := fields["description"]; d == "" || len(d) > 1024 {
		t.Errorf("description is %d characters, want 1..1024", len(d))
	}
}

func TestMatchesCLI(t *testing.T) {
	s := read(t, "../../skill/SKILL.md")
	usage := read(t, "main.go")
	for _, f := range regexp.MustCompile(`--[a-z][a-z-]+`).FindAllString(s, -1) {
		if f == "--amend" || f == "--signoff" { // git flags, in the sign-off rule
			continue
		}
		if !strings.Contains(usage, "  "+f+" ") && !strings.Contains(usage, " "+f+",") && !strings.Contains(usage, " "+f+"\n") {
			t.Errorf("SKILL.md mentions %s, which pr-preflight doesn't have", f)
		}
	}
	// Subcommands in inline code, and at the start of a line inside a code block.
	var cmds [][]string
	cmds = append(cmds, regexp.MustCompile("`pr-preflight ([a-z]+)").FindAllStringSubmatch(s, -1)...)
	for _, block := range regexp.MustCompile("(?s)```[a-z]*\n(.*?)```").FindAllStringSubmatch(s, -1) {
		cmds = append(cmds, regexp.MustCompile(`(?m)^\s*pr-preflight ([a-z]+)`).FindAllStringSubmatch(block[1], -1)...)
	}
	if len(cmds) < 3 {
		t.Fatalf("found only %d pr-preflight commands in SKILL.md; is the pattern broken?", len(cmds))
	}
	for _, m := range cmds {
		if !strings.Contains(usage, "pr-preflight "+m[1]+" ") && !strings.Contains(usage, "pr-preflight "+m[1]+"\n") {
			t.Errorf("SKILL.md mentions `pr-preflight %s`, which isn't a subcommand", m[1])
		}
	}
}
