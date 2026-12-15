package gitrepo

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kundan121/pr-preflight/internal/testgit"
)

func TestRepo(t *testing.T) {
	dir := testgit.Clone(t, "develop", map[string]string{"README.md": "hi\n", "main.go": "package main\n"})
	testgit.Commit(t, dir, "feat: add thing\n\nLonger body.\n\nSigned-off-by: Test Author <author@example.com>", map[string]string{"thing.go": "package main\n"})
	testgit.Commit(t, dir, "fix typo", map[string]string{"README.md": "hello\n"})

	r := Repo{Dir: dir}
	if !r.IsRepo() {
		t.Fatal("IsRepo = false")
	}
	if got := r.CurrentBranch(); got != "feature" {
		t.Errorf("CurrentBranch = %q", got)
	}
	if got := r.DefaultBranch(); got != "develop" {
		t.Errorf("DefaultBranch = %q, want develop", got)
	}
	ref, err := r.ResolveBase("develop")
	if err != nil || ref != "origin/develop" {
		t.Fatalf("ResolveBase = %q, %v", ref, err)
	}
	if _, err := r.ResolveBase("nope"); !errors.Is(err, ErrNoBase) {
		t.Errorf("ResolveBase(nope) err = %v, want ErrNoBase", err)
	}

	cs, err := r.Commits(ref)
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) != 2 || cs[0].Subject != "feat: add thing" || cs[1].Subject != "fix typo" {
		t.Fatalf("Commits = %+v", cs)
	}
	if cs[0].Body != "Longer body.\n\nSigned-off-by: Test Author <author@example.com>" || cs[1].Body != "" {
		t.Errorf("bodies = %q / %q", cs[0].Body, cs[1].Body)
	}
	if len(cs[0].Short()) != 10 {
		t.Errorf("Short = %q", cs[0].Short())
	}

	files, err := r.ChangedFiles(ref)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(files, []string{"README.md", "thing.go"}) {
		t.Errorf("ChangedFiles = %v", files)
	}

	// Deleted files are not "changed" for the checks; a merge commit with a
	// custom message is still seen as a merge.
	testgit.Git(t, dir, "rm", "-q", "main.go")
	testgit.Git(t, dir, "commit", "-q", "-m", "drop main.go")
	testgit.Git(t, dir, "checkout", "-q", "-b", "side", "HEAD~1")
	testgit.Commit(t, dir, "side work", map[string]string{"side.go": "package main\n"})
	testgit.Git(t, dir, "checkout", "-q", "feature")
	testgit.Git(t, dir, "merge", "-q", "--no-ff", "-m", "sync with side", "side")
	if files, _ = r.ChangedFiles(ref); !slices.Equal(files, []string{"README.md", "side.go", "thing.go"}) {
		t.Errorf("ChangedFiles after delete = %v", files)
	}
	cs, _ = r.Commits(ref)
	if last := cs[len(cs)-1]; last.Subject != "sync with side" || last.Parents != 2 || cs[0].Parents != 1 {
		t.Errorf("merge commit = %+v, first parents %d", last, cs[0].Parents)
	}

	if got := r.GitHubSlug(); got != "" {
		t.Errorf("GitHubSlug with a local origin = %q, want empty", got)
	}
	testgit.Git(t, dir, "remote", "add", "upstream", "https://github.com/acme/widget.git")
	if got := r.GitHubSlug(); got != "acme/widget" {
		t.Errorf("GitHubSlug = %q, want acme/widget", got)
	}
}

func TestSnapshotAndDirty(t *testing.T) {
	dir := testgit.Clone(t, "main", map[string]string{"README.md": "hi\n"})
	testgit.Commit(t, dir, "add a", map[string]string{"a.txt": "committed\n"})
	r := Repo{Dir: dir}
	if r.Dirty() {
		t.Error("clean tree reported dirty")
	}
	testgit.Write(t, dir, map[string]string{"a.txt": "edited\n", "untracked.txt": "x\n"})
	if !r.Dirty() {
		t.Error("dirty tree reported clean")
	}
	head, _ := r.Head()
	dest := filepath.Join(t.TempDir(), "snap")
	sha, err := r.Snapshot(dest)
	if err != nil || sha != head {
		t.Fatalf("Snapshot = %q, %v (head %q)", sha, err, head)
	}
	if b, _ := os.ReadFile(filepath.Join(dest, "a.txt")); string(b) != "committed\n" {
		t.Errorf("snapshot has %q, want the committed content", b)
	}
	if _, err := os.Stat(filepath.Join(dest, "untracked.txt")); !os.IsNotExist(err) {
		t.Errorf("untracked file copied: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dest, ".git")); err != nil {
		t.Errorf("snapshot has no .git: %v", err)
	}
	if _, err := (Repo{Dir: t.TempDir()}).Snapshot(filepath.Join(t.TempDir(), "x")); err == nil {
		t.Error("snapshot of a non-repo should fail")
	}
	if err := r.InitSubmodules(dest, false); err != nil {
		t.Errorf("InitSubmodules without .gitmodules = %v", err)
	}
}

func TestSnapshotSubmodules(t *testing.T) {
	lib := testgit.Clone(t, "main", map[string]string{"lib.txt": "from lib\n"})
	dir := testgit.Clone(t, "main", map[string]string{"README.md": "hi\n"})
	// A path with a space, to check the .gitmodules parsing.
	testgit.Git(t, dir, "-c", "protocol.file.allow=always", "submodule", "add", "-q", lib, "vendor/my lib")
	// Point the committed URL somewhere that doesn't exist: the local
	// checkout must be used instead, with no network.
	testgit.Git(t, dir, "config", "-f", ".gitmodules", "submodule.vendor/my lib.url", "/nonexistent/lib.git")
	testgit.Git(t, dir, "add", ".gitmodules")
	testgit.Git(t, dir, "commit", "-q", "-m", "add lib")

	r := Repo{Dir: dir}
	for _, offline := range []bool{false, true} {
		dest := filepath.Join(t.TempDir(), "snap")
		if _, err := r.Snapshot(dest); err != nil {
			t.Fatal(err)
		}
		if err := r.InitSubmodules(dest, offline); err != nil {
			t.Fatalf("InitSubmodules(offline=%v) = %v", offline, err)
		}
		if b, _ := os.ReadFile(filepath.Join(dest, "vendor", "my lib", "lib.txt")); string(b) != "from lib\n" {
			t.Errorf("offline=%v: submodule file = %q", offline, b)
		}
	}

	// A submodule that isn't checked out locally falls back to its URL;
	// here that URL is bad, so it fails (without prompting) and the caller
	// warns. With --offline it isn't tried at all.
	plain := filepath.Join(t.TempDir(), "plain")
	testgit.Git(t, filepath.Dir(plain), "clone", "-q", dir, plain)
	p := Repo{Dir: plain}
	dest := filepath.Join(t.TempDir(), "snap2")
	if _, err := p.Snapshot(dest); err != nil {
		t.Fatal(err)
	}
	if err := p.InitSubmodules(dest, false); err == nil {
		t.Error("InitSubmodules with an unreachable URL should fail")
	}
	dest = filepath.Join(t.TempDir(), "snap3")
	if _, err := p.Snapshot(dest); err != nil {
		t.Fatal(err)
	}
	if err := p.InitSubmodules(dest, true); err == nil || !strings.Contains(err.Error(), "--offline") || !strings.Contains(err.Error(), "vendor/my lib") {
		t.Errorf("offline InitSubmodules = %v, want a --offline skip error", err)
	}
}

// A relative submodule URL resolves against the contributor's origin, as on
// GitHub, not against the folder the clone happens to be in.
func TestSnapshotRelativeSubmodule(t *testing.T) {
	work := testgit.Clone(t, "main", map[string]string{"README.md": "hi\n"})
	upstream := strings.TrimSpace(testgit.Git(t, work, "remote", "get-url", "origin"))
	lib := testgit.Clone(t, "main", map[string]string{"lib.txt": "from lib\n"})
	testgit.Git(t, filepath.Dir(upstream), "clone", "-q", "--bare", lib, filepath.Join(filepath.Dir(upstream), "lib.git"))
	testgit.Git(t, work, "-c", "protocol.file.allow=always", "submodule", "add", "-q", "../lib.git", "lib")
	testgit.Git(t, work, "commit", "-q", "-m", "add lib")

	// A clone that lives somewhere else and has no submodule checked out,
	// but whose origin is the upstream.
	other := filepath.Join(t.TempDir(), "elsewhere", "work")
	testgit.Git(t, t.TempDir(), "clone", "-q", work, other)
	testgit.Git(t, other, "remote", "set-url", "origin", upstream)
	o := Repo{Dir: other}
	dest := filepath.Join(t.TempDir(), "snap")
	if _, err := o.Snapshot(dest); err != nil {
		t.Fatal(err)
	}
	if err := o.InitSubmodules(dest, false); err != nil {
		t.Fatalf("InitSubmodules = %v", err)
	}
	if b, _ := os.ReadFile(filepath.Join(dest, "lib", "lib.txt")); string(b) != "from lib\n" {
		t.Errorf("submodule file = %q", b)
	}
}
func TestNotARepo(t *testing.T) {
	r := Repo{Dir: t.TempDir()}
	if r.IsRepo() || r.CurrentBranch() != "" || r.DefaultBranch() != "" {
		t.Error("a plain directory should not look like a repo")
	}
}

func TestSlugForms(t *testing.T) {
	for url, want := range map[string]string{
		"https://github.com/acme/widget.git": "acme/widget",
		"https://github.com/acme/widget":     "acme/widget",
		"git@github.com:acme/wid.get.git":    "acme/wid.get",
		"https://gitlab.com/acme/widget.git": "",
	} {
		got := ""
		if m := slugRe.FindStringSubmatch(url); m != nil {
			got = m[1] + "/" + m[2]
		}
		if got != want {
			t.Errorf("%s: got %q, want %q", url, got, want)
		}
	}
}
