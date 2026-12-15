// Package gitrepo reads what pr-preflight needs from a local clone: the
// commits and changed files of the current branch against a base, and a few
// facts about origin. It never changes the contributor's repo. The only
// thing that can touch the network is InitSubmodules, for a submodule that
// isn't checked out locally.
package gitrepo

import (
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// Repo is a local git work tree.
type Repo struct {
	Dir string
}

// Commit is one commit on the branch.
type Commit struct {
	SHA     string
	Parents int // 2 or more for a merge commit
	Subject string
	Body    string // full message without the subject line
}

// Short returns the abbreviated SHA.
func (c Commit) Short() string {
	if len(c.SHA) > 10 {
		return c.SHA[:10]
	}
	return c.SHA
}

func (r Repo) git(args ...string) (string, error) {
	return r.gitEnv(nil, args...)
}

// gitEnv runs git with extra environment variables on top of the current
// environment.
func (r Repo) gitEnv(env []string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", r.Dir}, args...)...)
	if env != nil {
		cmd.Env = append(os.Environ(), env...)
	}
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(errb.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), msg)
	}
	return out.String(), nil
}

// IsRepo reports whether Dir is inside a git work tree.
func (r Repo) IsRepo() bool {
	out, err := r.git("rev-parse", "--is-inside-work-tree")
	return err == nil && strings.TrimSpace(out) == "true"
}

// CurrentBranch returns the checked-out branch name ("" if detached).
func (r Repo) CurrentBranch() string {
	out, err := r.git("symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// DefaultBranch reads origin's HEAD ("" if unknown).
func (r Repo) DefaultBranch() string {
	out, err := r.git("symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD")
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(strings.TrimSpace(out), "origin/")
}

// Head returns the full SHA of HEAD.
func (r Repo) Head() (string, error) {
	out, err := r.git("rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// Dirty reports whether the work tree has uncommitted changes or untracked
// files (ignored files don't count).
func (r Repo) Dirty() bool {
	out, err := r.git("status", "--porcelain")
	return err == nil && strings.TrimSpace(out) != ""
}

// Snapshot clones the repo into dest (which must not exist yet) and checks
// out HEAD's commit, so dest holds exactly what is committed: no local
// edits, untracked files or build output. It returns the commit SHA.
func (r Repo) Snapshot(dest string) (string, error) {
	sha, err := r.Head()
	if err != nil {
		return "", err
	}
	src, err := filepath.Abs(r.Dir)
	if err != nil {
		return "", err
	}
	if _, err := r.git("clone", "--quiet", "--no-checkout", src, dest); err != nil {
		return "", err
	}
	if _, err := (Repo{Dir: dest}).git("-c", "advice.detachedHead=false", "checkout", "--quiet", "--detach", sha); err != nil {
		return "", err
	}
	return sha, nil
}

// InitSubmodules checks out the submodules of a Snapshot in dest, the way
// actions/checkout does with `submodules: true`. A submodule already checked
// out in r is cloned from there, so it works offline and matches what the
// contributor has. Others come from their configured URL, with relative URLs
// resolved against the base repo (upstream if r has it, else origin); with
// offline set they are skipped and an error says so. git is never allowed to
// stop and ask for a password, and no credentials from r's remote URLs end
// up in dest. It does nothing when the commit has no .gitmodules.
func (r Repo) InitSubmodules(dest string, offline bool) (err error) {
	if _, err := os.Stat(filepath.Join(dest, ".gitmodules")); err != nil {
		return nil
	}
	d := Repo{Dir: dest}
	// `submodule init` resolves ../lib.git against the snapshot's origin,
	// which is the local clone. Point origin at the base repo for the init
	// only, then put it back: dest is copied into the job container.
	if base := r.baseRemoteURL(); base != "" {
		orig, gerr := d.git("remote", "get-url", "origin")
		if gerr != nil {
			return gerr
		}
		if _, err := d.git("remote", "set-url", "origin", base); err != nil {
			return err
		}
		defer func() {
			if _, rerr := d.git("remote", "set-url", "origin", strings.TrimSpace(orig)); rerr != nil && err == nil {
				err = rerr
			}
		}()
	}
	if _, err := d.git("submodule", "init"); err != nil {
		return err
	}
	src, err := filepath.Abs(r.Dir)
	if err != nil {
		return err
	}
	// -z: "key\nvalue\0" per entry, so paths with spaces parse correctly.
	out, _ := d.git("config", "-z", "-f", ".gitmodules", "--get-regexp", `^submodule\..*\.path$`)
	var localPaths, remote []string
	for _, entry := range strings.Split(out, "\x00") {
		key, path, ok := strings.Cut(entry, "\n")
		if !ok {
			continue
		}
		name := strings.TrimSuffix(strings.TrimPrefix(key, "submodule."), ".path")
		local := filepath.Join(src, filepath.FromSlash(path))
		// An unchecked-out submodule is an empty directory inside the parent's
		// work tree, so look for its own .git rather than asking git.
		if _, err := os.Stat(filepath.Join(local, ".git")); err == nil {
			if _, err := d.git("config", "submodule."+name+".url", local); err != nil {
				return err
			}
			localPaths = append(localPaths, path)
		} else {
			remote = append(remote, path)
		}
	}
	args := []string{"-c", "protocol.file.allow=always", "submodule", "update", "--init", "--quiet"}
	env := r.noPromptEnv()
	if offline {
		// No --recursive: a nested submodule would come from the network.
		if len(localPaths) > 0 {
			if _, err := d.gitEnv(env, append(append(args, "--"), localPaths...)...); err != nil {
				return err
			}
		}
		if len(remote) > 0 {
			return fmt.Errorf("--offline: skipped submodules that aren't checked out locally: %s", strings.Join(remote, ", "))
		}
		return nil
	}
	_, err = d.gitEnv(env, append(args, "--recursive")...)
	return err
}

// baseRemoteURL is the URL of the repo the PR goes to: upstream if r has
// that remote (the fork workflow), else origin. Credentials are stripped.
func (r Repo) baseRemoteURL() string {
	for _, name := range []string{"upstream", "origin"} {
		if out, err := r.git("remote", "get-url", name); err == nil && strings.TrimSpace(out) != "" {
			return stripCredentials(strings.TrimSpace(out))
		}
	}
	return ""
}

// stripCredentials drops userinfo from http(s) URLs (a token can sit in the
// user or password part) and the password from other URL schemes. scp-style
// git@host:path has no password and is left alone.
func stripCredentials(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.User == nil {
		return raw
	}
	if u.Scheme == "http" || u.Scheme == "https" {
		u.User = nil
	} else {
		u.User = url.User(u.User.Username())
	}
	return u.String()
}

// noPromptEnv makes git fail instead of asking for a password: no terminal
// prompt, no Git Credential Manager window, and ssh in batch mode unless the
// user has their own ssh command set up.
func (r Repo) noPromptEnv() []string {
	env := []string{"GIT_TERMINAL_PROMPT=0", "GCM_INTERACTIVE=never"}
	custom, _ := r.git("config", "--get", "core.sshCommand")
	if os.Getenv("GIT_SSH_COMMAND") == "" && os.Getenv("GIT_SSH") == "" && strings.TrimSpace(custom) == "" {
		env = append(env, "GIT_SSH_COMMAND=ssh -o BatchMode=yes")
	}
	return env
}

// GitDir returns the absolute path of the .git directory.
func (r Repo) GitDir() (string, error) {
	out, err := r.git("rev-parse", "--absolute-git-dir")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// ErrNoBase means none of the candidate refs for the base branch exist.
var ErrNoBase = errors.New("base branch not found")

// ResolveBase finds a ref for the base branch, preferring the remote copy
// (upstream/, then origin/) over a local branch of the same name.
func (r Repo) ResolveBase(branch string) (string, error) {
	for _, ref := range []string{"upstream/" + branch, "origin/" + branch, branch} {
		if _, err := r.git("rev-parse", "--verify", "--quiet", ref+"^{commit}"); err == nil {
			return ref, nil
		}
	}
	return "", fmt.Errorf("%w: tried upstream/%s, origin/%s and %s", ErrNoBase, branch, branch, branch)
}

// Commits lists commits reachable from HEAD but not from base, oldest first.
func (r Repo) Commits(base string) ([]Commit, error) {
	const sep = "\x1e"
	out, err := r.git("log", "--reverse", "--format=%H%x1f%P%x1f%B"+sep, base+"..HEAD")
	if err != nil {
		return nil, err
	}
	var cs []Commit
	for _, rec := range strings.Split(out, sep) {
		rec = strings.TrimLeft(rec, "\n")
		if rec == "" {
			continue
		}
		sha, rest, ok := strings.Cut(rec, "\x1f")
		if !ok {
			continue
		}
		parents, msg, ok := strings.Cut(rest, "\x1f")
		if !ok {
			continue
		}
		msg = strings.TrimRight(msg, "\n")
		subject, body, _ := strings.Cut(msg, "\n")
		cs = append(cs, Commit{SHA: sha, Parents: len(strings.Fields(parents)), Subject: strings.TrimSpace(subject), Body: strings.TrimSpace(body)})
	}
	return cs, nil
}

// ChangedFiles lists files added or modified on the branch since it left
// base (merge-base diff, like a PR's "Files changed" tab). Deleted files are
// left out: deleting a test or a changeset shouldn't count as adding one.
func (r Repo) ChangedFiles(base string) ([]string, error) {
	out, err := r.git("diff", "--name-only", "--no-renames", "--diff-filter=d", base+"...HEAD")
	if err != nil {
		return nil, err
	}
	var files []string
	for _, l := range strings.Split(out, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			files = append(files, l)
		}
	}
	return files, nil
}

var slugRe = regexp.MustCompile(`github\.com[:/]+([\w.-]+)/([\w.-]+?)(?:\.git)?/?$`)

// GitHubSlug returns owner/repo for a GitHub remote ("upstream" preferred,
// since a contributor's origin is usually their fork), or "" if none.
func (r Repo) GitHubSlug() string {
	for _, remote := range []string{"upstream", "origin"} {
		out, err := r.git("remote", "get-url", remote)
		if err != nil {
			continue
		}
		if m := slugRe.FindStringSubmatch(strings.TrimSpace(out)); m != nil {
			return m[1] + "/" + m[2]
		}
	}
	return ""
}
