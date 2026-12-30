package upgrade

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/lock"
)

// finishNow is when the sessions in these tests finish, an hour after they
// start.
var finishNow = sessionNow.Add(time.Hour)

// finishTrailer ends the merge commits in these tests.
const finishTrailer = "Co-Authored-By: Someone <someone@example.com>"

// finishApprove approves, as they are on disk in the worktree, every file
// of the session in root that is pending, without approve.go.
func finishApprove(t *testing.T, root string) {
	t.Helper()
	s, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	for i := range s.Files {
		f := &s.Files[i]
		if f.Status == StatusApproved {
			continue
		}
		h, err := DiskHash(s.Worktree, f.Path)
		if err != nil {
			t.Fatal(err)
		}
		f.Status, f.ApprovedHash, f.ApprovedBy, f.ApprovedAt = StatusApproved, h, "operator", sessionNow.Format(time.RFC3339)
	}
	if err := Save(root, s); err != nil {
		t.Fatal(err)
	}
}

// finishOptions are the options that finish the fixture's session.
func finishOptions(f *sessionFix, fields *string) FinishOptions {
	return FinishOptions{
		Runner:      f.runner,
		Root:        f.root,
		WriteFields: func(p string) error { *fields = p; return nil },
		Trailers:    []string{finishTrailer},
		By:          "operator",
		Now:         finishNow,
	}
}

// finishGone fails t unless the session's worktree, branch, and state are
// gone and its record is kept.
func finishGone(t *testing.T, f *sessionFix, s *Session, res *Finished) {
	t.Helper()
	if _, err := os.Stat(s.Worktree); err == nil {
		t.Errorf("the worktree %s is still there", s.Worktree)
	}
	if got := f.git(t, f.root, "branch", "--list", s.Branch); got != "" {
		t.Errorf("the branch %s is still there", s.Branch)
	}
	if got := f.git(t, f.root, "worktree", "list", "--porcelain"); strings.Contains(got, s.Worktree) {
		t.Errorf("git still lists the worktree:\n%s", got)
	}
	if _, err := Load(f.root); !errors.Is(err, ErrNoSession) {
		t.Errorf("Load after finish = %v, want ErrNoSession", err)
	}
	rec := filepath.Join(StatePath(f.root), FinishedDir, "v10.0.0.json")
	if res.Record != rec {
		t.Errorf("record %s, want %s", res.Record, rec)
	}
	b, err := os.ReadFile(rec)
	if err != nil {
		t.Fatalf("the finished record: %v", err)
	}
	if got := string(b); !strings.Contains(got, `"finished_at": "2026-12-19T11:00:00Z"`) || !strings.Contains(got, res.Commit) || !strings.Contains(got, `"to": "10.0.0"`) {
		t.Errorf("the finished record lacks its time, commit, or session:\n%s", got)
	}
}

func TestSummaryListsEachClassWithCountsInSessionOrder(t *testing.T) {
	s := &Session{From: "v9.9.9", To: "10.0.0", Files: []File{
		{Path: "README.md", Class: Replace},
		{Path: "CLAUDE.md", Class: Merge},
		{Path: "plain.txt", Class: Conflict},
		{Path: "new.txt", Class: Add},
		{Path: "b.txt", Class: Add},
	}}
	got := Summary(s, []string{"plain.txt", "README.md"}, []string{"A: a", "B: b"})
	want := "chore: upgrade the template from v9.9.9 to v10.0.0\n" +
		"\nAdded (2):\n- new.txt\n- b.txt\n" +
		"\nMerged (1):\n- CLAUDE.md\n" +
		"\nReplaced (2):\n- README.md\n- plain.txt\n" +
		"\nSettled by hand (2):\n- README.md\n- plain.txt\n" +
		"\nA: a\nB: b\n"
	if got != want {
		t.Errorf("Summary =\n%s\nwant\n%s", got, want)
	}
	only := Summary(&Session{From: "1.0.0", To: "1.1.0", Files: []File{{Path: "old.md", Class: Remove}}}, nil, nil)
	if only != "chore: upgrade the template from v1.0.0 to v1.1.0\n\nRemoved (1):\n- old.md\n" {
		t.Errorf("Summary with one section and no trailers = %q", only)
	}
}

func TestPendingErrorNamesTheFilesAndWhatToDo(t *testing.T) {
	err := error(&PendingError{Paths: []string{"a.md", "b.md"}})
	want := "2 file(s) of the template upgrade are pending: a.md, b.md; approve each with flai upgrade approve <path>, or all with --all, then finish again"
	if err.Error() != want {
		t.Errorf("Error() = %q", err.Error())
	}
}

func TestFinishRefusesWhileAFileIsPending(t *testing.T) {
	f := sessionFixture(t)
	if _, err := Start(f.opts); err != nil {
		t.Fatal(err)
	}
	finishApprove(t, f.root)
	s, err := Load(f.root)
	if err != nil {
		t.Fatal(err)
	}
	s.File("new.txt").Status, s.File("new.txt").ApprovedHash = StatusPending, ""
	if err := Save(f.root, s); err != nil {
		t.Fatal(err)
	}
	var fields string
	_, err = Finish(finishOptions(f, &fields))
	var pe *PendingError
	if !errors.As(err, &pe) || !reflect.DeepEqual(pe.Paths, []string{"new.txt"}) {
		t.Fatalf("Finish = %v, want a PendingError naming new.txt", err)
	}
	sessionMainUnchanged(t, f)
	if fields != "" {
		t.Errorf("WriteFields was called with %s", fields)
	}
	if got := f.git(t, s.Worktree, "log", "-1", "--format=%s"); got != AppliedSubject("10.0.0") {
		t.Errorf("the branch gained a commit: %s", got)
	}
	if _, err := Load(f.root); err != nil {
		t.Errorf("the session is gone: %v", err)
	}
}

func TestFinishLandsTheBranchOnMainInOneMergeCommitWithItsSummary(t *testing.T) {
	f := sessionFixture(t)
	s, err := Start(f.opts)
	if err != nil {
		t.Fatal(err)
	}
	sessionWrite(t, s.Worktree, "README.md", "# p v2\nedited by hand\n")
	finishApprove(t, f.root)
	var fields string
	checked := ""
	o := finishOptions(f, &fields)
	o.Check = func(wt string) error { checked = wt; return nil }
	res, err := Finish(o)
	if err != nil {
		t.Fatal(err)
	}
	if fields != filepath.Join(s.Worktree, "system-flow.yaml") || checked != s.Worktree {
		t.Errorf("WriteFields got %q, Check got %q", fields, checked)
	}
	if got := f.git(t, f.root, "rev-parse", "HEAD"); got != res.Commit {
		t.Errorf("main is at %s, Finish answered %s", got, res.Commit)
	}
	parents := strings.Fields(f.git(t, f.root, "rev-list", "--parents", "-n", "1", "HEAD"))
	if len(parents) != 3 || parents[1] != f.head {
		t.Fatalf("the merge commit's parents are %v, want main's %s and the branch's", parents[1:], f.head)
	}
	if got := f.git(t, f.root, "log", "-1", "--format=%s"); got != "chore: upgrade the template from v9.9.9 to v10.0.0" {
		t.Errorf("subject %q", got)
	}
	body := f.git(t, f.root, "log", "-1", "--format=%B")
	for _, want := range []string{"Added (1):\n- new.txt", "Merged (1):\n- CLAUDE.md", "Replaced (2):\n", "- README.md", "- plain.txt", "Settled by hand (1):\n- README.md"} {
		if !strings.Contains(body, want) {
			t.Errorf("the message lacks %q:\n%s", want, body)
		}
	}
	if !strings.HasSuffix(body, finishTrailer) || res.Message != body+"\n" {
		t.Errorf("the message does not end with the trailer, or differs from Finish's:\n%s", body)
	}
	if !reflect.DeepEqual(res.Settled, []string{"README.md"}) || !reflect.DeepEqual(res.Added, []string{"new.txt"}) {
		t.Errorf("settled %v, added %v", res.Settled, res.Added)
	}
	if got := sessionRead(t, f.root, "new.txt"); got != "brand new\n" {
		t.Errorf("main's new.txt = %q", got)
	}
	if got := sessionRead(t, f.root, "README.md"); got != "# p v2\nedited by hand\n" {
		t.Errorf("main's README.md = %q", got)
	}
	l, err := lock.Load(f.root)
	if err != nil || l == nil || l.Template.Applied != "2026-12-19T11:00:00Z" || l.Template.Version != "10.0.0" {
		t.Errorf("main's lock = %+v, %v", l, err)
	}
	if got := f.git(t, f.root, "log", "--format=%s", f.head+".."+parents[2]); got != LayerSubject("10.0.0")+"\n"+AppliedSubject("10.0.0") {
		t.Errorf("the branch's commits are:\n%s", got)
	}
	if st := f.git(t, f.root, "status", "--porcelain"); st != "" {
		t.Errorf("the main checkout is not clean:\n%s", st)
	}
	finishGone(t, f, s, res)
}

// A main checkout moved to another branch during a session takes no upgrade:
// Finish refuses before it commits anything, keeps the session, and lands it
// once the checkout is back on main.
func TestFinishRefusesAMainCheckoutOffMain(t *testing.T) {
	f := sessionFixture(t)
	s, err := Start(f.opts)
	if err != nil {
		t.Fatal(err)
	}
	finishApprove(t, f.root)
	f.git(t, f.root, "switch", "-q", "-c", "feature")
	var fields string
	_, err = Finish(finishOptions(f, &fields))
	if err == nil {
		t.Fatal("Finish landed on another branch")
	}
	for _, w := range []string{"on the branch feature", "git switch main", "the session stays open"} {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("the refusal %q lacks %q", err, w)
		}
	}
	if fields != "" {
		t.Errorf("WriteFields was called with %s", fields)
	}
	if got := f.git(t, s.Worktree, "log", "-1", "--format=%s"); got != AppliedSubject("10.0.0") {
		t.Errorf("the branch gained a commit: %s", got)
	}
	if got := f.git(t, f.root, "rev-parse", "feature"); got != f.head {
		t.Errorf("feature moved to %s", got)
	}
	if _, err := Load(f.root); err != nil {
		t.Errorf("the session is gone: %v", err)
	}

	f.git(t, f.root, "switch", "-q", "main")
	res, err := Finish(finishOptions(f, &fields))
	if err != nil {
		t.Fatal(err)
	}
	if got := f.git(t, f.root, "rev-parse", "main"); got != res.Commit {
		t.Errorf("main = %s, want the merge commit %s", got, res.Commit)
	}
}

func TestFinishMergesMainIntoTheBranchWhenMainMoved(t *testing.T) {
	f := sessionFixture(t)
	s, err := Start(f.opts)
	if err != nil {
		t.Fatal(err)
	}
	sessionWrite(t, f.root, "other.txt", "main moved\n")
	f.git(t, f.root, "add", "other.txt")
	f.git(t, f.root, "commit", "-q", "-m", "main moved")
	moved := f.git(t, f.root, "rev-parse", "HEAD")
	finishApprove(t, f.root)
	var fields string
	res, err := Finish(finishOptions(f, &fields))
	if err != nil {
		t.Fatal(err)
	}
	parents := strings.Fields(f.git(t, f.root, "rev-list", "--parents", "-n", "1", "HEAD"))
	if len(parents) != 3 || parents[1] != moved {
		t.Fatalf("the merge commit's parents are %v, want main's %s first", parents[1:], moved)
	}
	tip := strings.Fields(f.git(t, f.root, "rev-list", "--parents", "-n", "1", parents[2]))
	if len(tip) != 3 || tip[2] != moved {
		t.Errorf("the branch's tip %v is not a merge of main's %s", tip, moved)
	}
	if got := sessionRead(t, f.root, "other.txt"); got != "main moved\n" {
		t.Errorf("main's other.txt = %q", got)
	}
	if got := sessionRead(t, f.root, "new.txt"); got != "brand new\n" {
		t.Errorf("main's new.txt = %q", got)
	}
	if len(res.Settled) != 0 || strings.Contains(res.Message, "Settled by hand") {
		t.Errorf("nothing was settled by hand, but settled is %v:\n%s", res.Settled, res.Message)
	}
	finishGone(t, f, s, res)
}

func TestFinishStopsOnAConflictWithMainAndLandsOnceItIsResolved(t *testing.T) {
	f := sessionFixture(t)
	s, err := Start(f.opts)
	if err != nil {
		t.Fatal(err)
	}
	sessionWrite(t, f.root, "new.txt", "main's own\n")
	f.git(t, f.root, "add", "new.txt")
	f.git(t, f.root, "commit", "-q", "-m", "main adds new.txt")
	moved := f.git(t, f.root, "rev-parse", "HEAD")
	finishApprove(t, f.root)
	var fields string
	_, err = Finish(finishOptions(f, &fields))
	if err == nil || !strings.Contains(err.Error(), "main changed new.txt since the session started") {
		t.Fatalf("Finish = %v, want a refusal naming new.txt", err)
	}
	if got := f.git(t, f.root, "rev-parse", "HEAD"); got != moved {
		t.Errorf("main moved to %s", got)
	}
	again, err := Load(f.root)
	if err != nil {
		t.Fatal(err)
	}
	if fl := again.File("new.txt"); fl == nil || fl.Status != StatusPending {
		t.Fatalf("new.txt after the conflict: %+v", fl)
	}
	if _, err := Finish(finishOptions(f, &fields)); !errors.As(err, new(*PendingError)) {
		t.Fatalf("Finish with new.txt pending = %v, want a PendingError", err)
	}
	sessionWrite(t, s.Worktree, "new.txt", "brand new\nmain's own\n")
	finishApprove(t, f.root)
	res, err := Finish(finishOptions(f, &fields))
	if err != nil {
		t.Fatal(err)
	}
	if got := sessionRead(t, f.root, "new.txt"); got != "brand new\nmain's own\n" {
		t.Errorf("main's new.txt = %q", got)
	}
	if !reflect.DeepEqual(res.Settled, []string{"new.txt"}) {
		t.Errorf("settled %v, want new.txt", res.Settled)
	}
	finishGone(t, f, s, res)
}
