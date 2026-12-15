// Package ci reads a repo's GitHub Actions workflows and works out which
// lint and test commands run on pull requests, and which Docker image they
// could run in. Planning never runs anything; Run does, and only inside a
// throwaway container.
package ci

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

// workflow is the part of a workflow file the planner needs.
type workflow struct {
	Path     string
	OnPR     bool
	Env      map[string]string
	Defaults defaults
	Jobs     []job
}

type defaults struct {
	Shell, Dir string
}

type job struct {
	ID, Name  string
	Line      int
	RunsOn    []string // labels, unexpanded
	If        string
	Uses      string // reusable workflow
	Env       map[string]string
	Defaults  defaults
	Matrix    *yaml.Node
	Container string // image, unexpanded
	Services  []string
	Timeout   string // timeout-minutes, unexpanded
	Steps     []step
}

type step struct {
	Name, ID, If, Uses, Run, Shell, Dir string
	ContinueOnError, Timeout            string // unexpanded
	Line                                int
	With, Env                           map[string]string
}

func parseWorkflow(path string, data []byte) (*workflow, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, errors.New("not a YAML mapping")
	}
	w := &workflow{Path: path}
	for _, kv := range pairs(doc.Content[0]) {
		k, v := kv[0].Value, kv[1]
		switch k {
		case "on", "true": // "on" can come back as a bool key in YAML 1.1 tools
			w.OnPR = triggersOnPR(v)
		case "env":
			w.Env = scalarMap(v)
		case "defaults":
			w.Defaults = parseDefaults(v)
		case "jobs":
			if v.Kind != yaml.MappingNode {
				return nil, fmt.Errorf("line %d: jobs is not a mapping", v.Line)
			}
			for _, jkv := range pairs(v) {
				w.Jobs = append(w.Jobs, parseJob(jkv[0], jkv[1]))
			}
		}
	}
	return w, nil
}

func parseJob(key, n *yaml.Node) job {
	j := job{ID: key.Value, Line: key.Line}
	for _, kv := range pairs(n) {
		k, v := kv[0].Value, kv[1]
		switch k {
		case "name":
			j.Name = scalar(v)
		case "runs-on":
			switch v.Kind {
			case yaml.ScalarNode:
				j.RunsOn = []string{v.Value}
			case yaml.SequenceNode:
				for _, it := range v.Content {
					j.RunsOn = append(j.RunsOn, scalar(it))
				}
			case yaml.MappingNode: // {group: ..., labels: ...}
				for _, l := range pairs(v) {
					if l[0].Value == "labels" {
						if l[1].Kind == yaml.ScalarNode {
							j.RunsOn = append(j.RunsOn, l[1].Value)
						}
						for _, it := range l[1].Content {
							j.RunsOn = append(j.RunsOn, scalar(it))
						}
					}
				}
			}
		case "if":
			j.If = scalar(v)
		case "uses":
			j.Uses = scalar(v)
		case "env":
			j.Env = scalarMap(v)
		case "defaults":
			j.Defaults = parseDefaults(v)
		case "strategy":
			for _, s := range pairs(v) {
				if s[0].Value == "matrix" {
					j.Matrix = s[1]
				}
			}
		case "container":
			if v.Kind == yaml.ScalarNode {
				j.Container = v.Value
			}
			for _, c := range pairs(v) {
				if c[0].Value == "image" {
					j.Container = scalar(c[1])
				}
			}
		case "services":
			for _, sv := range pairs(v) {
				j.Services = append(j.Services, sv[0].Value)
			}
		case "timeout-minutes":
			j.Timeout = scalar(v)
		case "steps":
			for _, sn := range v.Content {
				j.Steps = append(j.Steps, parseStep(sn))
			}
		}
	}
	return j
}

func parseStep(n *yaml.Node) step {
	s := step{Line: n.Line}
	for _, kv := range pairs(n) {
		k, v := kv[0].Value, kv[1]
		switch k {
		case "name":
			s.Name = scalar(v)
		case "id":
			s.ID = scalar(v)
		case "if":
			s.If = scalar(v)
		case "uses":
			s.Uses = scalar(v)
		case "run":
			s.Run = scalar(v)
		case "shell":
			s.Shell = scalar(v)
		case "working-directory":
			s.Dir = scalar(v)
		case "continue-on-error":
			s.ContinueOnError = scalar(v)
		case "timeout-minutes":
			s.Timeout = scalar(v)
		case "with":
			s.With = scalarMap(v)
		case "env":
			s.Env = scalarMap(v)
		}
	}
	return s
}

func parseDefaults(n *yaml.Node) defaults {
	var d defaults
	for _, kv := range pairs(n) {
		if kv[0].Value != "run" {
			continue
		}
		for _, r := range pairs(kv[1]) {
			switch r[0].Value {
			case "shell":
				d.Shell = scalar(r[1])
			case "working-directory":
				d.Dir = scalar(r[1])
			}
		}
	}
	return d
}

func triggersOnPR(n *yaml.Node) bool {
	switch n.Kind {
	case yaml.ScalarNode:
		return n.Value == "pull_request"
	case yaml.SequenceNode:
		for _, it := range n.Content {
			if scalar(it) == "pull_request" {
				return true
			}
		}
	case yaml.MappingNode:
		for _, kv := range pairs(n) {
			if kv[0].Value == "pull_request" {
				return true
			}
		}
	}
	return false
}

// pairs returns the key/value nodes of a mapping (nil for anything else).
func pairs(n *yaml.Node) [][2]*yaml.Node {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	var out [][2]*yaml.Node
	for i := 0; i+1 < len(n.Content); i += 2 {
		out = append(out, [2]*yaml.Node{n.Content[i], n.Content[i+1]})
	}
	return out
}

func scalar(n *yaml.Node) string {
	if n == nil || n.Kind != yaml.ScalarNode {
		return ""
	}
	return n.Value
}

// scalarMap reads a mapping of scalars, skipping non-scalar values.
func scalarMap(n *yaml.Node) map[string]string {
	m := map[string]string{}
	for _, kv := range pairs(n) {
		if kv[1].Kind == yaml.ScalarNode {
			m[kv[0].Value] = kv[1].Value
		}
	}
	return m
}

func sortedKeys(m map[string]string) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// firstMatrix picks one matrix combination: the first value of each key,
// preferring a Linux value for keys that look like an OS list. With only
// "include" entries, the first entry is used.
func firstMatrix(n *yaml.Node) map[string]string {
	m := map[string]string{}
	var include *yaml.Node
	for _, kv := range pairs(n) {
		k, v := kv[0].Value, kv[1]
		switch {
		case k == "include":
			include = v
		case k == "exclude":
		case v.Kind == yaml.SequenceNode && len(v.Content) > 0:
			pick := scalar(v.Content[0])
			for _, it := range v.Content {
				if isLinux(scalar(it)) {
					pick = scalar(it)
					break
				}
			}
			if pick != "" {
				m[k] = pick
			}
		}
	}
	if include != nil && include.Kind == yaml.SequenceNode && len(include.Content) > 0 {
		for k, v := range scalarMap(include.Content[0]) {
			if _, ok := m[k]; !ok {
				m[k] = v
			}
		}
	}
	return m
}

func isLinux(label string) bool {
	l := strings.ToLower(label)
	return strings.Contains(l, "ubuntu") || strings.Contains(l, "linux")
}
