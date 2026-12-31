package hostapi

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// status is main.status's answer for c, which must be one.
func (c *clone) status() MainStatus {
	c.t.Helper()
	res, e := MethodsFor("1.0.0", time.Now, c.host())[methodMainStatus](c.t.Context(), c.project(), json.RawMessage(`{}`))
	if e != nil {
		c.t.Fatal(e)
	}
	var st MainStatus
	if err := json.Unmarshal(res.(Written).Data, &st); err != nil {
		c.t.Fatal(err)
	}
	return st
}

// S-1096: on main, main.status names the branch and the remote, and has
// nothing else to show; it changes nothing.
func TestMainStatusOnMain(t *testing.T) {
	c := realClone(t)
	before := c.state()
	st := c.status()
	if st.Checked != "main" || st.Main != "main" || !st.OnMain || st.Rebase || st.Merge {
		t.Errorf("on main: %+v", st)
	}
	if st.Remote == nil || *st.Remote != (MainRemote{Name: "origin", URL: c.origin}) {
		t.Errorf("the remote is %+v, want origin at %s", st.Remote, c.origin)
	}
	if st.Ahead == nil || st.Stashes == nil || st.Branches == nil || len(st.Ahead)+len(st.Stashes)+len(st.Branches) != 0 {
		t.Errorf("nothing else to show: %+v, want empty lists", st)
	}
	if after := c.state(); after != before {
		t.Errorf("the read changed the main checkout from\n%s\nto\n%s", before, after)
	}
}

// S-1096, I-0490's second instance: a main checkout left on another branch
// says so, with the commits main lacks, which of them change wip, and whether
// main can be fast-forwarded to them.
func TestMainStatusOffMainListsTheCommitsMainLacks(t *testing.T) {
	c := realClone(t)
	c.git("switch", "-q", "-c", "template-upgrade")
	c.write(c.root, "docs.txt", "docs\n")
	c.commit(c.root, "docs: the upgrade")
	c.write(c.root, "wip/kanban/board.md", "board\n")
	c.commit(c.root, "chore: the board")
	st := c.status()
	if st.Checked != "template-upgrade" || st.Main != "main" || st.OnMain || st.AheadCount != 2 || !st.AheadWip || !st.FastForward || len(st.Ahead) != 2 {
		t.Fatalf("off main: %+v", st)
	}
	if a := st.Ahead[0]; a.Commit != c.git("rev-parse", "HEAD") || a.Subject != "chore: the board" || !a.Wip {
		t.Errorf("the newest commit is %+v", a)
	}
	if a := st.Ahead[1]; a.Subject != "docs: the upgrade" || a.Wip {
		t.Errorf("the older commit is %+v", a)
	}

	// main gains a commit of its own: it has diverged
	c.git("switch", "-q", "main")
	c.git("commit", "-q", "--allow-empty", "-m", "main's own")
	c.git("switch", "-q", "template-upgrade")
	if st = c.status(); st.FastForward || st.AheadCount != 2 {
		t.Errorf("diverged: %+v, want main not to be fast-forwarded", st)
	}

	// a detached HEAD is no branch, and its commits are listed all the same
	c.git("switch", "-q", "--detach")
	if st = c.status(); st.Checked != "" || st.OnMain || st.AheadCount != 2 {
		t.Errorf("detached: %+v", st)
	}

	// a long branch is listed in part and counted whole
	for range maxAhead {
		c.git("commit", "-q", "--allow-empty", "-m", "more")
	}
	if st = c.status(); st.AheadCount != maxAhead+2 || len(st.Ahead) != maxAhead || !st.AheadWip {
		t.Errorf("a long branch: %d of %d listed, wip %t", len(st.Ahead), st.AheadCount, st.AheadWip)
	}
}

// S-1096: a rebase or a merge that waits in the main checkout is said.
func TestMainStatusSaysWhatWaits(t *testing.T) {
	c := realClone(t)
	c.write(filepath.Join(c.root, ".git"), "MERGE_HEAD", c.git("rev-parse", "HEAD")+"\n")
	c.write(filepath.Join(c.root, ".git", "rebase-merge"), "head-name", "refs/heads/main\n")
	if st := c.status(); !st.Rebase || !st.Merge {
		t.Errorf("answered %+v, want a rebase and a merge waiting", st)
	}
}

// S-1096: the stashes main.stash made are listed newest first with their
// hold, story, time, and paths, a deleted and an untracked file among them,
// and one the operator made by hand is left out.
func TestMainStatusListsTheStashesFlaiMade(t *testing.T) {
	c := realClone(t)
	c.write(c.root, "b.txt", "b\n")
	c.commit(c.root, "b")
	stash := func(at time.Time, params string) {
		t.Helper()
		c.calls++
		m := methodsFrom(map[string]spec{methodMainStash: mainStashSpec(func() time.Time { return at }, systemGit)}, nil, time.Now, Host{})[methodMainStash]
		if _, e := m(t.Context(), c.project(), json.RawMessage(strings.Replace(params, rid, queueRid(c.calls), 1))); e != nil {
			t.Fatal(e)
		}
	}
	c.write(c.root, "a.txt", "changed\n")
	if err := os.Remove(filepath.Join(c.root, "b.txt")); err != nil {
		t.Fatal(err)
	}
	c.write(c.root, "new/ö.txt", "new\n")
	stash(stashAt, `{"paths":["a.txt","b.txt","new/ö.txt"],"hold":"dirty_main","story":"S-0123",`+rid+`}`)
	c.write(c.root, "a.txt", "by hand\n")
	c.git("stash", "push", "-q", "-m", "my own: flai is not named first")
	c.write(c.root, "a.txt", "changed again\n")
	stash(stashAt.Add(time.Hour), `{"paths":["a.txt"],"hold":"preflight",`+rid+`}`)

	st := c.status()
	if len(st.Stashes) != 2 {
		t.Fatalf("listed %+v, want flai's two", st.Stashes)
	}
	if s := st.Stashes[0]; s.Hold != "preflight" || s.Story != "" || s.At != "2026-12-25T01:20:00Z" || !slices.Equal(s.Paths, []string{"a.txt"}) || s.Commit != c.git("rev-parse", "stash@{0}") {
		t.Errorf("the newest is %+v", s)
	}
	if s := st.Stashes[1]; s.Stash != "flai: dirty_main hold for S-0123 at 2026-12-25T00:20:00Z" || s.Hold != "dirty_main" || s.Story != "S-0123" || !slices.Equal(s.Paths, []string{"a.txt", "b.txt", "new/ö.txt"}) || s.Commit != c.git("rev-parse", "stash@{2}") {
		t.Errorf("the older is %+v", s)
	}
}

// S-1096: the branches the clone knows on origin of done and cancelled
// stories are listed at their commits, and no open story's, nor one of no
// story here.
func TestMainStatusListsTheFinishedStoriesBranchesOnOrigin(t *testing.T) {
	c := realClone(t)
	p := harbour(t)
	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	it, err := repo.Get("S-0001")
	if err != nil {
		t.Fatal(err)
	}
	if it.Closed() {
		t.Fatalf("S-0001 is %s, and the test needs it open", it.Status)
	}
	for _, b := range []string{"story/S-0001", "story/S-0999", "feature/spike"} {
		gitIn(t, c.other, "push", "-q", "origin", "HEAD:refs/heads/"+b)
	}
	c.git("fetch", "-q", "origin")
	if got, err := finishedOnOrigin(execx.System{}, c.root, repo); err != nil || len(got) != 0 {
		t.Errorf("with S-0001 open: %+v %v", got, err)
	}
	if _, err := repo.Transition(it, "cancelled", "olive", "not needed", t0.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	got, err := finishedOnOrigin(execx.System{}, c.root, repo)
	want := OriginBranch{Story: "S-0001", Title: it.Title, State: "cancelled", Branch: "story/S-0001", Commit: c.git("rev-parse", "origin/main")}
	if err != nil || len(got) != 1 || !reflect.DeepEqual(got[0], want) {
		t.Errorf("with S-0001 cancelled: %+v %v, want %+v", got, err, want)
	}
}

// S-1096: a project with no remote has none, and a remote's URL is shown
// without what could be a credential.
func TestMainStatusShowsTheRemotesURLWithoutCredentials(t *testing.T) {
	c := realClone(t)
	c.git("remote", "set-url", "origin", "https://olive:s3cret@example.test/r.git")
	res, e := MethodsFor("1.0.0", time.Now, Host{})[methodMainStatus](t.Context(), c.project(), json.RawMessage(`{}`))
	if e != nil || strings.Contains(string(res.(Written).Data), "s3cret") {
		t.Errorf("answered %s %+v, want no password", res.(Written).Data, e)
	}
	if st := c.status(); st.Remote == nil || st.Remote.URL != "https://example.test/r.git" {
		t.Errorf("the remote is %+v", st.Remote)
	}
	c.git("remote", "remove", "origin")
	if st := c.status(); st.Remote != nil {
		t.Errorf("with no remote: %+v", st.Remote)
	}
}

func TestShownURL(t *testing.T) {
	for raw, want := range map[string]string{
		"https://ghp_token@example.test/o/r.git":     "https://example.test/o/r.git",
		"https://example.test/o/r.git?token=x#y":     "https://example.test/o/r.git",
		"ssh://git:s3cret@example.test:2222/o/r.git": "ssh://git@example.test:2222/o/r.git",
		"git@example.test:o/r.git":                   "git@example.test:o/r.git",
		"/srv/git/r.git":                             "/srv/git/r.git",
		"https://olive:p%zz@example.test/r":          "https://example.test/r",
	} {
		if got := shownURL(raw); got != want {
			t.Errorf("shownURL(%q) is %q, want %q", raw, got, want)
		}
	}
}

// failingGit is git that fails each command one of whose args is on.
type failingGit struct {
	execx.System
	on string
}

func (g failingGit) Run(dir, name string, args ...string) (string, error) {
	if slices.Contains(args, g.on) {
		return "fatal: it broke", errors.New("exit status 128")
	}
	return g.System.Run(dir, name, args...)
}

// S-1096: a git command that fails, and a folder with no git, are errors that
// say what could not be read, never nothing to show.
func TestMainStatusAnswersAFailedGitAsAnError(t *testing.T) {
	c := realClone(t)
	c.git("switch", "-q", "-c", "spike")
	c.git("commit", "-q", "--allow-empty", "-m", "spike")
	repo, err := workitem.Open(c.root)
	if err != nil {
		t.Fatal(err)
	}
	for on, says := range map[string]string{"log": "the commits main lacks", "rev-list": "the commits only main has", "remote": "the remotes", "stash": "the stashes", "refs/remotes/origin/story": "the branches on origin"} {
		if _, err := readMainStatus(failingGit{on: on}, c.root, repo); err == nil || !strings.Contains(err.Error(), says) || !strings.Contains(err.Error(), "it broke") {
			t.Errorf("with git %s failing: %v, want an error naming %s", on, err, says)
		}
	}
	p := harbour(t)
	if _, e := MethodsFor("1.0.0", time.Now, Host{})[methodMainStatus](t.Context(), channel.Project{Root: p.Root}, json.RawMessage(`{}`)); e == nil || !strings.Contains(e.Message, "not a git repository") {
		t.Errorf("a folder with no git: %+v", e)
	}
}
