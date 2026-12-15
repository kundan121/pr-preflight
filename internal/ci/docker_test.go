package ci

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestCLIRealDocker runs a tiny plan with the real docker CLI. It needs a
// Docker daemon, so it only runs with PRP_DOCKER_TEST=1 (set in CI, where the
// runner has Docker).
func TestCLIRealDocker(t *testing.T) {
	if os.Getenv("PRP_DOCKER_TEST") != "1" {
		t.Skip("set PRP_DOCKER_TEST=1 to run against a real Docker daemon")
	}
	repo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repo, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "sub", "hello.txt"), []byte("hi from the repo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	d := CLI{Offline: true}
	if err := d.Available(context.Background()); err != nil {
		t.Fatal(err)
	}
	p := &Plan{Jobs: []Job{{Workflow: "ci.yml", ID: "t", Image: "alpine:3.20", Steps: []Step{
		{Run: "cat hello.txt && echo \"CI=$CI MODE=$MODE\" && sudo true", Dir: "sub", Env: []string{"MODE=x"}, Kind: KindTest},
		{Run: "touch /work/created && exit 3", Kind: KindLint},
		{Run: "echo never", Kind: KindLint},
	}}}}
	res := Run(context.Background(), d, p, RunOptions{RepoDir: repo, Timeout: time.Minute})
	st := res[0].Steps
	out := strings.Join(st[0].Tail, "\n")
	if !st[0].Ran || st[0].Exit != 0 || !strings.Contains(out, "hi from the repo") || !strings.Contains(out, "CI=true MODE=x") {
		t.Errorf("step 1 = %+v", st[0])
	}
	if !st[1].Failed() || st[1].Exit != 3 {
		t.Errorf("step 2 = %+v", st[1])
	}
	if st[2].Ran {
		t.Errorf("step 3 ran after a failure")
	}
	// The repo on disk is never touched: the container works on a copy.
	if _, err := os.Stat(filepath.Join(repo, "created")); !os.IsNotExist(err) {
		t.Errorf("container wrote into the repo: %v", err)
	}
}
