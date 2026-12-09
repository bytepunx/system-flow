package sendback

import (
	"bytes"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// newProject is a project on the baseline workflow with one story in it.
func newProject(t *testing.T) (*workitem.Repo, *workitem.Item) {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "system-flow.yaml"), []byte("version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{"wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	epic, err := repo.Create(workitem.NewOptions{Type: workitem.Epic, Title: "Epic", Owner: "alex", Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	st, err := repo.Create(workitem.NewOptions{Type: workitem.Story, Title: "Send me back", Parent: epic.ID, Owner: "alex", Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	return repo, st
}

// On the baseline workflow a story in review is sent back to in-progress.
func TestTargetIsTheBaselinesInProgress(t *testing.T) {
	t.Parallel()
	repo, st := newProject(t)
	st.Status = workitem.Review
	if got := Target(repo.Flow(), st); got != workitem.InProgress {
		t.Errorf("Target = %q, want %q", got, workitem.InProgress)
	}
}

// ADR-0248: the first send back opens the thread by flai on the story, the
// one flai serve starts its agent on; a later one, while it is open, writes
// on it rather than opening another; once it is resolved, a send back opens
// a new one.
func TestThreadOpensOneThreadByFlaiAndWritesOnItWhileItIsOpen(t *testing.T) {
	t.Parallel()
	repo, st := newProject(t)
	title := storygit.SentBackPrefix + "story/" + st.ID + " stopped rebasing onto main"
	// a minute apart, since entries by one author at one minute are one
	at := time.Now()
	first, err := Thread(repo, st.ID, title, "first", at)
	if err != nil {
		t.Fatal(err)
	}
	if first.Opener() != storygit.SentBackAuthor || first.Title != title || first.Anchor.Item != st.ID {
		t.Errorf("the thread: %+v by %s", first, first.Opener())
	}
	second, err := Thread(repo, st.ID, title+" again", "second", at.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if second.ID != first.ID || len(second.Entries()) != 2 || second.Entries()[1].Text != "second" || second.Entries()[1].Author != storygit.SentBackAuthor {
		t.Errorf("the second send back did not write on the open thread: %+v", second.Entries())
	}
	if _, err := threads.Resolve(repo, first.ID, "flai serve", "back in review", at.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	third, err := Thread(repo, st.ID, title, "third", at.Add(3*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if third.ID == first.ID {
		t.Errorf("a send back after the thread was resolved wrote on it: %s", third.ID)
	}
}

// I-0397: a send back by hand's title begins with the prefix flai serve
// finds the send back's thread by, and gives back who made it; the
// acceptance's and the rebase and resolve job's are not one.
func TestByHandTitleSaysWhoSentItBack(t *testing.T) {
	t.Parallel()
	title := ByHandTitle("alex", "S-0823", "review", "in-progress")
	if want := "Acceptance sent back: alex sent S-0823 back from review to in-progress by hand"; title != want {
		t.Errorf("ByHandTitle = %q, want %q", title, want)
	}
	if by, ok := ByHandMover(title); !ok || by != "alex" || !IsByHand(title) {
		t.Errorf("ByHandMover(%q) = %q, %v", title, by, ok)
	}
	for _, other := range []string{
		storygit.SentBackTitle("story/S-0823", "main", []string{"a.go"}),
		storygit.SentBackPrefix + "story/S-0823 could not be rebased onto main by rebase and resolve",
		"alex sent S-0823 back from review to in-progress by hand",
	} {
		if IsByHand(other) {
			t.Errorf("IsByHand(%q) is true", other)
		}
	}
}

// ADR-0312 §4: a state job's send back's thread is titled with the prefix,
// the story, the state, and what stopped it, and the state reads back from
// it; no other send back's title, nor one without the prefix, names a state,
// and a state job's is no send back by hand.
func TestStateJobTitleNamesTheStateItsJobRanFor(t *testing.T) {
	t.Parallel()
	title := StateJobTitle("S-0823", "integration", "suite smoke failed")
	if want := "Acceptance sent back: S-0823's job on entering integration: suite smoke failed"; title != want {
		t.Errorf("StateJobTitle = %q, want %q", title, want)
	}
	if state, what, ok := StateJobOf(title); !ok || state != "integration" || what != "suite smoke failed" || IsByHand(title) {
		t.Errorf("StateJobOf(%q) = %q, %q, %v; by hand %v", title, state, what, ok, IsByHand(title))
	}
	for _, other := range []string{
		storygit.SentBackTitle("story/S-0823", "main", []string{"a.go"}),
		ByHandTitle("alex", "S-0823", "review", "in-progress"),
		"S-0823's job on entering integration: suite smoke failed",
		storygit.SentBackPrefix + "S-0823's job on entering : nothing",
	} {
		if state, _, ok := StateJobOf(other); ok {
			t.Errorf("StateJobOf(%q) = %q, true", other, state)
		}
	}
}

// S-0923: the title of the thread on a job that waits on another names the
// story, the job, and its id, reads back, and is no send back's, which flai
// serve would start the story's agent on.
func TestJobWaitTitleNamesTheJobAndIsNoSendBack(t *testing.T) {
	t.Parallel()
	title := JobWaitTitle("S-0079", "state job", "S-0079-20261209T172404Z")
	if want := "S-0079's state job S-0079-20261209T172404Z waits on another job"; title != want {
		t.Errorf("JobWaitTitle = %q, want %q", title, want)
	}
	if strings.HasPrefix(title, storygit.SentBackPrefix) {
		t.Errorf("JobWaitTitle = %q begins with %q, which starts the story's agent", title, storygit.SentBackPrefix)
	}
	if story, id, ok := JobWaitOf(title); !ok || story != "S-0079" || id != "S-0079-20261209T172404Z" {
		t.Errorf("JobWaitOf(%q) = %q, %q, %v", title, story, id, ok)
	}
	if story, id, ok := JobWaitOf(JobWaitTitle("S-0079", "rebase and resolve job", "S-0079-1")); !ok || story != "S-0079" || id != "S-0079-1" {
		t.Errorf("JobWaitOf of a rebase and resolve job's = %q, %q, %v", story, id, ok)
	}
	for _, other := range []string{
		StateJobTitle("S-0079", "integration", "suite smoke failed"),
		"S-0079's state job waits on another job",
		"E-0001's state job E-0001-1 waits on another job",
		"S-0079's state job S-0079-1 waits on another job again",
	} {
		if story, id, ok := JobWaitOf(other); ok {
			t.Errorf("JobWaitOf(%q) = %q, %q, true", other, story, id)
		}
	}
}

// I-0397: the operator's move of a story from review to in-progress opens
// the send back's thread by flai with the reason, and a second one while it
// is open writes on it; with no reason the thread says so and has the agent
// ask the mover.
func TestByHandOpensTheSendBacksThreadForTheOperatorsMove(t *testing.T) {
	t.Parallel()
	repo, st := newProject(t)
	at := time.Now()
	th, ok, err := ByHand(repo, repo.Flow(), st, workitem.Review, workitem.InProgress, "alex", "tests missing", at)
	if err != nil || !ok {
		t.Fatalf("ByHand = %v, %v", ok, err)
	}
	if th.Opener() != storygit.SentBackAuthor || th.Anchor.Item != st.ID || !IsByHand(th.Title) || !strings.Contains(th.Entries()[0].Text, "tests missing") {
		t.Errorf("the thread: %q by %s on %s: %q", th.Title, th.Opener(), th.Anchor.Item, th.Entries()[0].Text)
	}
	again, ok, err := ByHand(repo, repo.Flow(), st, workitem.Review, workitem.InProgress, "alex", "", at.Add(time.Minute))
	if err != nil || !ok {
		t.Fatalf("ByHand again = %v, %v", ok, err)
	}
	es := again.Entries()
	if again.ID != th.ID || len(es) != 2 || !strings.Contains(es[1].Text, "gave no reason") || !strings.Contains(es[1].Text, "ask alex on this thread") {
		t.Errorf("the second send back did not write on the open thread: %s %+v", again.ID, es)
	}
	if all, _ := threads.For(repo, st.ID); len(all) != 1 {
		t.Errorf("%d threads on %s, want 1", len(all), st.ID)
	}
}

// I-0397: flai's own send backs open their thread themselves, the story's
// agent is on it already, and a move that is no send back needs no thread.
func TestByHandOpensNoThreadForFlaiTheAgentOrAnotherMove(t *testing.T) {
	t.Parallel()
	repo, st := newProject(t)
	for _, c := range []struct{ from, to, by string }{
		{workitem.Review, workitem.InProgress, storygit.SentBackAuthor},
		{workitem.Review, workitem.InProgress, "agent-" + st.ID},
		{workitem.Ready, workitem.InProgress, "alex"},
	} {
		th, ok, err := ByHand(repo, repo.Flow(), st, c.from, c.to, c.by, "why", time.Now())
		if err != nil || ok || th != nil {
			t.Errorf("ByHand from %s to %s by %s = %v, %v, %v; want no thread", c.from, c.to, c.by, th, ok, err)
		}
	}
	if all, _ := threads.For(repo, st.ID); len(all) != 0 {
		t.Errorf("%d threads on %s, want none", len(all), st.ID)
	}
}

// gitProject is newProject in a git repository on main with everything in
// it committed and its story ready, and a git that runs in its root.
func gitProject(t *testing.T) (*workitem.Repo, *workitem.Item, func(args ...string) string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	repo, st := newProject(t)
	data, _ := os.ReadFile(st.Path)
	if err := os.WriteFile(st.Path, []byte(strings.Replace(string(data), "## Acceptance criteria\n", "## Acceptance criteria\n- [ ] works\n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := repo.Get(st.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Transition(st, workitem.Ready, "alex", "", time.Now()); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) string {
		t.Helper()
		out, err := (execx.System{}).Run(repo.Root, "git", args...)
		if err != nil {
			t.Fatal(out, err)
		}
		return out
	}
	git("init", "-q", "-b", "main")
	for _, kv := range [][2]string{{"user.name", "t"}, {"user.email", "t@t"}, {"commit.gpgsign", "false"}} {
		git("config", kv[0], kv[1])
	}
	git("add", "-A")
	git("commit", "-q", "-m", "init")
	return repo, st, git
}

// rel is path relative to repo's root, as git names it.
func rel(t *testing.T, repo *workitem.Repo, path string) string {
	t.Helper()
	r, err := filepath.Rel(repo.Root, path)
	if err != nil {
		t.Fatal(err)
	}
	return filepath.ToSlash(r)
}

// S-0922 criterion 2: Commit commits on main what the send back wrote since
// Begin, the story's file, the epic that followed it, and the thread, and
// the story's own file even though it was uncommitted before; another
// story's change and a new file under wip that were uncommitted before stay
// uncommitted, and a file staged outside wip stays staged.
func TestCommitCommitsWhatTheSendBackWroteAndLeavesTheRest(t *testing.T) {
	t.Parallel()
	repo, st, git := gitProject(t)
	other, err := repo.Create(workitem.NewOptions{Type: workitem.Story, Title: "Someone else's", Parent: st.Parent, Owner: "alex", Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	git("add", "-A")
	git("commit", "-q", "-m", "another story")
	before := git("rev-parse", "HEAD")
	data, _ := os.ReadFile(other.Path)
	if err := os.WriteFile(other.Path, append(data, []byte("\nhalf-done edit\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	scratch := filepath.Join(repo.Root, "wip", "agents", "scratch.md")
	if err := os.WriteFile(scratch, []byte("# Scratch\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(st.Path)
	if err := os.WriteFile(st.Path, append(data, []byte("\nthe story's own edit\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	if st, err = repo.Get(st.ID); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo.Root, "staged.txt"), []byte("staged\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git("add", "staged.txt")

	w := Begin(execx.System{}, repo, st.ID)
	if _, err := repo.Transition(st, workitem.InProgress, storygit.SentBackAuthor, "sent back", time.Now()); err != nil {
		t.Fatal(err)
	}
	th, err := Thread(repo, st.ID, storygit.SentBackPrefix+"story/"+st.ID+" stopped rebasing onto main", "sent back", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	c := w.Commit(nil, st.Path, th.Path)
	if c == nil {
		t.Fatal("nothing committed")
	}
	epic, err := repo.Get(st.Parent)
	if err != nil {
		t.Fatal(err)
	}
	if c.Subject != "chore: ["+st.ID+"] send back to its agent" {
		t.Errorf("the commit's subject is %q", c.Subject)
	}
	for _, p := range []string{rel(t, repo, epic.Path), rel(t, repo, st.Path), rel(t, repo, th.Path)} {
		if !slices.Contains(c.Paths, p) {
			t.Errorf("the commit of %v leaves out %s", c.Paths, p)
		}
	}
	for _, p := range []string{rel(t, repo, other.Path), "wip/agents/scratch.md", "staged.txt"} {
		if slices.Contains(c.Paths, p) {
			t.Errorf("the commit of %v sweeps in %s, uncommitted before the send back", c.Paths, p)
		}
	}
	if got := git("rev-parse", "HEAD~1"); got != before {
		t.Errorf("the send back's commit is on %s, want on %s", got, before)
	}
	if got := strings.Fields(git("show", "--name-only", "--format=", "HEAD")); !slices.Equal(got, c.Paths) {
		t.Errorf("the commit changes %v, want %v", got, c.Paths)
	}
	if got, want := git("status", "--porcelain", "--untracked-files=all"), "A  staged.txt\n M "+rel(t, repo, other.Path)+"\n?? wip/agents/scratch.md"; got != want {
		t.Errorf("git status after the commit:\n%s\nwant:\n%s", got, want)
	}
}

// S-0922 criterion 2: a commit the main checkout's hook refuses is warned
// of and leaves the send back as it wrote it, uncommitted; outside git,
// Commit commits nothing.
func TestCommitThatFailsIsWarnedOfAndUndoesNothing(t *testing.T) {
	t.Parallel()
	repo, st, git := gitProject(t)
	before := git("rev-parse", "HEAD")
	hook := filepath.Join(repo.Root, ".git", "hooks", "pre-commit")
	if err := os.MkdirAll(filepath.Dir(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hook, []byte("#!/bin/sh\necho refused by the hook\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	w := Begin(execx.System{}, repo, st.ID)
	if _, err := repo.Transition(st, workitem.InProgress, storygit.SentBackAuthor, "sent back", time.Now()); err != nil {
		t.Fatal(err)
	}
	var logged bytes.Buffer
	if c := w.Commit(slog.New(slog.NewTextHandler(&logged, nil)), st.Path); c != nil {
		t.Errorf("committed %+v past the hook", c)
	}
	if got := git("rev-parse", "HEAD"); got != before {
		t.Errorf("main moved to %s", got)
	}
	if !strings.Contains(logged.String(), "level=WARN") || !strings.Contains(logged.String(), "refused by the hook") {
		t.Errorf("the failed commit is not warned of with what the hook said:\n%s", logged.String())
	}
	if got, err := repo.Get(st.ID); err != nil || got.Status != workitem.InProgress {
		t.Errorf("the send back was undone: %v %v", got, err)
	}
	if status := git("status", "--porcelain"); !strings.Contains(status, rel(t, repo, st.Path)) {
		t.Errorf("the story's file is not left uncommitted as the send back wrote it:\n%s", status)
	}
	outside, story := newProject(t)
	if c := Begin(execx.System{}, outside, story.ID).Commit(nil, story.Path); c != nil {
		t.Errorf("committed %+v outside git", c)
	}
}
