package ci

import (
	"regexp"
	"strconv"
	"strings"
)

var exprRe = regexp.MustCompile(`\$\{\{\s*(.*?)\s*\}\}`)

// scope holds the values a ${{ }} expression can be resolved from locally.
// Anything else (secrets, step outputs, the event payload) is unknown.
type scope struct {
	matrix, env, vars map[string]string
}

func newScope(base string) scope {
	return scope{matrix: map[string]string{}, env: map[string]string{}, vars: map[string]string{
		"github.event_name": "pull_request",
		"github.base_ref":   base,
		"github.workspace":  "/work",
		"runner.os":         "Linux",
		"runner.temp":       "/tmp",
	}}
}

func (s scope) value(e string) (string, bool) {
	e = strings.TrimSpace(e)
	switch {
	case len(e) >= 2 && (e[0] == '\'' && e[len(e)-1] == '\''):
		return strings.ReplaceAll(e[1:len(e)-1], "''", "'"), true
	case e == "true" || e == "false":
		return e, true
	case strings.HasPrefix(e, "matrix."):
		v, ok := s.matrix[strings.TrimPrefix(e, "matrix.")]
		return v, ok
	case strings.HasPrefix(e, "env."):
		v, ok := s.env[strings.TrimPrefix(e, "env.")]
		return v, ok
	}
	if _, err := strconv.ParseFloat(e, 64); err == nil {
		return e, true
	}
	v, ok := s.vars[e]
	return v, ok
}

// expand replaces the ${{ }} expressions it can resolve. It returns the
// first expression it couldn't, or "" if all were resolved.
func (s scope) expand(text string) (string, string) {
	unresolved := ""
	out := exprRe.ReplaceAllStringFunc(text, func(m string) string {
		inner := exprRe.FindStringSubmatch(m)[1]
		if v, ok := s.value(inner); ok {
			return v
		}
		if unresolved == "" {
			unresolved = m
		}
		return m
	})
	return out, unresolved
}

// cond evaluates a simple `if:` condition: comparisons of values joined by
// && and ||, plus the status functions. known is false for anything else.
func (s scope) cond(c string) (val, known bool) {
	c = strings.TrimSpace(c)
	if c == "" {
		return true, true
	}
	if m := exprRe.FindStringSubmatch(c); m != nil && m[0] == c {
		c = m[1]
	}
	for _, f := range []struct{ k, v string }{
		{"!cancelled()", "true"}, {"!failure()", "true"},
		{"always()", "true"}, {"success()", "true"}, {"failure()", "false"}, {"cancelled()", "false"},
	} {
		c = strings.ReplaceAll(c, f.k, f.v)
	}
	if strings.ContainsAny(c, "()") {
		return false, false
	}
	result := false
	for _, or := range strings.Split(c, "||") {
		all := true
		for _, term := range strings.Split(or, "&&") {
			v, ok := s.term(term)
			if !ok {
				return false, false
			}
			all = all && v
		}
		result = result || all
	}
	return result, true
}

func (s scope) term(t string) (bool, bool) {
	t = strings.TrimSpace(t)
	for _, op := range []string{"==", "!="} {
		if a, b, found := strings.Cut(t, op); found {
			av, ok1 := s.value(a)
			bv, ok2 := s.value(b)
			if !ok1 || !ok2 {
				return false, false
			}
			eq := strings.EqualFold(av, bv) // Actions compares strings case-insensitively
			return eq == (op == "=="), true
		}
	}
	neg := strings.HasPrefix(t, "!")
	v, ok := s.value(strings.TrimPrefix(t, "!"))
	if !ok {
		return false, false
	}
	truthy := v != "" && v != "false" && v != "0"
	return truthy != neg, true
}
