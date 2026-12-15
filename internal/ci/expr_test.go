package ci

import "testing"

func TestExpand(t *testing.T) {
	sc := newScope("develop")
	sc.matrix["go"] = "1.23"
	sc.env["MODE"] = "ci"
	for _, tt := range []struct{ in, out, unresolved string }{
		{"go-${{ matrix.go }}", "go-1.23", ""},
		{"${{env.MODE}} ${{ github.base_ref }} ${{ runner.os }}", "ci develop Linux", ""},
		{"${{ 'lit' }}", "lit", ""},
		{"x ${{ secrets.TOKEN }} ${{ steps.a.outputs.b }}", "x ${{ secrets.TOKEN }} ${{ steps.a.outputs.b }}", "${{ secrets.TOKEN }}"},
		{"plain", "plain", ""},
	} {
		out, un := sc.expand(tt.in)
		if out != tt.out || un != tt.unresolved {
			t.Errorf("expand(%q) = %q, %q; want %q, %q", tt.in, out, un, tt.out, tt.unresolved)
		}
	}
}

func TestCond(t *testing.T) {
	sc := newScope("main")
	sc.matrix["os"] = "ubuntu-latest"
	for _, tt := range []struct {
		in         string
		val, known bool
	}{
		{"", true, true},
		{"always()", true, true},
		{"failure()", false, true},
		{"!cancelled()", true, true},
		{"github.event_name == 'pull_request'", true, true},
		{"${{ github.event_name == 'push' }}", false, true},
		{"github.event_name != 'push' && matrix.os == 'Ubuntu-Latest'", true, true},
		{"github.event_name == 'push' || matrix.os == 'ubuntu-latest'", true, true},
		{"matrix.os == 'windows-latest'", false, true},
		{"true", true, true},
		{"!false", true, true},
		{"needs.changes.outputs.go == 'true'", false, false},
		{"contains(github.event.pull_request.labels.*.name, 'x')", false, false},
		{"success() && steps.x.outcome == 'success'", false, false},
	} {
		v, k := sc.cond(tt.in)
		if v != tt.val || k != tt.known {
			t.Errorf("cond(%q) = %v, %v; want %v, %v", tt.in, v, k, tt.val, tt.known)
		}
	}
}
