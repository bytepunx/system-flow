package cmd

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/sendback"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/upgrade"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// I-0066: a rebase conflict during a story's sync was git-added unresolved,
// and acceptance fast-forwarded main onto the markers. Acceptance must refuse
// such a branch, naming each marker's path and line and merging nothing, and
// accept it once the conflict is resolved and committed (S-0253). The refusal
// says to send the story back for its agent to resolve them, not to resolve
// them by hand (ADR-0248).
func TestAcceptRefusesABranchCarryingConflictMarkers(t *testing.T) {
	t.Parallel()
	root, wt, doc := conflictedStoryInReview(t)
	storyFile := filepath.Join(root, "wip/kanban/stories/S-0001-conflicted.md")
	mainBefore := gitIn(t, root, "rev-parse", "main")

	_, errOut, code := runIn(t, root, "accept", "S-0001")
	if code == 0 {
		t.Fatal("acceptance must refuse a branch carrying conflict markers")
	}
	for _, want := range []string{
		"story/S-0001 carries merge conflict markers at design/x.md:4, design/x.md:8;",
		"send S-0001 back to in-progress so that its agent resolves each conflict in .flai-cache/worktrees/S-0001, keeping what both sides meant, removes the markers, commits, and moves it to review again (ADR-0248)",
	} {
		if !strings.Contains(errOut, want) {
			t.Errorf("the refusal must say %q:\n%s", want, errOut)
		}
	}
	if strings.Contains(errOut, "accept again") {
		t.Errorf("the refusal must not ask the operator to resolve the markers:\n%s", errOut)
	}
	if strings.Contains(errOut, "design/x.md:6") {
		t.Errorf("the divider is not a marker:\n%s", errOut)
	}
	if got := gitIn(t, root, "rev-parse", "main"); got != mainBefore {
		t.Errorf("main moved from %s to %s", mainBefore, got)
	}
	if after, _ := os.ReadFile(storyFile); !strings.Contains(string(after), "status: review") {
		t.Error("a refused acceptance must leave the story in review")
	}
	if gitIn(t, root, "branch", "--list", "story/S-0001") == "" {
		t.Error("a refused acceptance must keep the story branch")
	}
	if _, err := os.Stat(wt); err != nil {
		t.Errorf("a refused acceptance must keep the worktree: %v", err)
	}

	// resolved and committed, the branch is accepted
	_ = os.WriteFile(doc, []byte("\n# X\n\nours and theirs\nend\n"), 0o644)
	gitIn(t, wt, "add", "-A")
	gitIn(t, wt, "commit", "-q", "-m", "docs: [S-0001] resolve x")
	if _, errOut, code := runIn(t, root, "accept", "S-0001"); code != 0 {
		t.Fatalf("a resolved branch must be accepted: %d %s", code, errOut)
	}
	if got := gitIn(t, root, "show", "main:design/x.md"); !strings.Contains(got, "ours and theirs") {
		t.Errorf("main must carry the resolution:\n%s", got)
	}
	if gitIn(t, root, "branch", "--list", "story/S-0001") != "" {
		t.Error("an accepted story's branch is removed")
	}
}

// S-0276: the acceptance preview, flai accept --dry-run, which the
// dashboard's Accept dialog shows, names the same markers as a blocker before
// Accept is pressed, and names none once they are resolved.
func TestAcceptPreviewReportsConflictMarkers(t *testing.T) {
	t.Parallel()
	root, wt, doc := conflictedStoryInReview(t)
	mainBefore := gitIn(t, root, "rev-parse", "main")

	js, errOut, code := runIn(t, root, "accept", "S-0001", "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("a dry run reports blockers rather than failing: %d %s", code, errOut)
	}
	var res struct {
		Blockers []string `json:"blockers"`
	}
	if err := json.Unmarshal([]byte(js), &res); err != nil {
		t.Fatalf("%v: %s", err, js)
	}
	want := "story/S-0001 carries merge conflict markers at design/x.md:4, design/x.md:8; send S-0001 back to in-progress so that its agent resolves each conflict in .flai-cache/worktrees/S-0001"
	if len(res.Blockers) != 1 || !strings.HasPrefix(res.Blockers[0], want) {
		t.Errorf("the preview must name each marker as the one blocker, starting %q: %q", want, res.Blockers)
	}
	if text, _, _ := runIn(t, root, "accept", "S-0001", "--dry-run"); !strings.Contains(text, "blocked: "+want) {
		t.Errorf("the dry run's text must name the blocker:\n%s", text)
	}
	if got := gitIn(t, root, "rev-parse", "main"); got != mainBefore {
		t.Errorf("a dry run moved main from %s to %s", mainBefore, got)
	}

	// resolved and committed, the preview names no blocker
	_ = os.WriteFile(doc, []byte("\n# X\n\nours and theirs\nend\n"), 0o644)
	gitIn(t, wt, "add", "-A")
	gitIn(t, wt, "commit", "-q", "-m", "docs: [S-0001] resolve x")
	js, errOut, code = runIn(t, root, "accept", "S-0001", "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("%d %s", code, errOut)
	}
	res.Blockers = nil
	if err := json.Unmarshal([]byte(js), &res); err != nil {
		t.Fatalf("%v: %s", err, js)
	}
	if len(res.Blockers) != 0 {
		t.Errorf("a clean branch has no blocker: %q", res.Blockers)
	}
}

// S-0337: an acceptance whose rebase of the story's branch stops on a
// conflict is refused, and the stop is a line of the conflict log, met at
// acceptance; the rebase itself is aborted by the send back (ADR-0248), so
// none waits in the worktree.
func TestAcceptLogsTheConflictItsRebaseStopsOn(t *testing.T) {
	t.Parallel()
	root, wt, doc := conflictedStoryInReview(t)
	_ = os.WriteFile(doc, []byte("\n# X\n\nthe story's\nend\n"), 0o644)
	gitIn(t, wt, "commit", "-q", "-am", "docs: [S-0001] resolve x")
	_ = os.WriteFile(filepath.Join(root, "design", "x.md"), []byte("\n# X\n\nmain's\nend\n"), 0o644)
	gitIn(t, root, "add", "design/x.md")
	gitIn(t, root, "commit", "-q", "-m", "docs: main's x")
	mainBefore := gitIn(t, root, "rev-parse", "HEAD")

	_, errOut, code := runIn(t, root, "accept", "S-0001")
	if code == 0 || !strings.Contains(errOut, "stopped on conflicts in design/x.md") {
		t.Fatalf("acceptance must refuse the stopped rebase: %d %s", code, errOut)
	}
	got, err := storygit.ReadConflicts(filepath.Join(root, ".flai-cache"))
	if err != nil {
		t.Fatal(err)
	}
	want := []storygit.Conflict{{At: time.Date(2026, 9, 15, 21, 0, 0, 0, time.UTC), Story: "S-0001", Where: storygit.WhereAccept, Paths: []string{"design/x.md"}, Main: mainBefore}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("conflict log: %+v, want %+v", got, want)
	}
	if storygit.RebaseInProgress(execx.System{}, wt) {
		t.Error("the rebase still waits in the worktree")
	}
}

// ADR-0248: the acceptance by hand, without --by orchestrator, of a story
// whose rebase stops on a conflict the merge steps cannot settle leaves no
// rebase for the operator: it aborts the rebase, leaving the worktree clean
// at the branch's head and main merging nothing, moves the story back to
// in-progress as flai with the path in the reason, opens one thread on it by
// flai naming the path, the branch, and the acceptance, and says the story
// was sent back without telling the operator to resolve anything; with --json
// it is the refusal sent_back, exiting 4. Accepted again once the story is
// back in review, it writes on the same thread.
func TestAnAcceptanceByHandSendsBackAStoryWhoseRebaseItCannotSettle(t *testing.T) {
	t.Parallel()
	root, head := orchestratedStoryInReview(t, false)
	wt := filepath.Join(root, ".flai-cache", "worktrees", "S-0001")
	_ = os.WriteFile(filepath.Join(root, "cli", "feature.go"), []byte("package cli\n\n// main's\n"), 0o644)
	gitIn(t, root, "add", "cli/feature.go")
	gitIn(t, root, "commit", "-q", "-m", "feat: main's feature")
	mainBefore := gitIn(t, root, "rev-parse", "main")

	_, errOut, code := runIn(t, root, "accept", "S-0001", "--by", "alex")
	if code == 0 {
		t.Fatalf("the send back is not an acceptance: %d %s", code, errOut)
	}
	for _, want := range []string{"S-0001 was sent back to in-progress", "stopped on conflicts in cli/feature.go", "which the acceptance of S-0001 by alex cannot settle", "its agent resolves them on TH-"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("the refusal must say %q:\n%s", want, errOut)
		}
	}
	for _, no := range []string{"git rebase --continue", "resolve them and", "orchestrator"} {
		if strings.Contains(errOut, no) {
			t.Errorf("the refusal must not say %q:\n%s", no, errOut)
		}
	}

	// the worktree is clean at the branch's head, and main moved by the send
	// back's commit alone
	if storygit.RebaseInProgress(execx.System{}, wt) {
		t.Error("the rebase still waits in the worktree")
	}
	if st := gitIn(t, wt, "status", "--porcelain"); st != "" {
		t.Errorf("the worktree is not clean:\n%s", st)
	}
	if got := gitIn(t, wt, "rev-parse", "HEAD"); got != head {
		t.Errorf("the worktree is at %s, want the branch's head %s", got, head)
	}
	sentBackMergingNothing(t, root, mainBefore, "S-0001")

	// the story is in progress, moved by flai with the path in the reason
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	story, err := repo.Get("S-0001")
	if err != nil {
		t.Fatal(err)
	}
	last := story.Transitions[len(story.Transitions)-1]
	if story.Status != workitem.InProgress || last.To != workitem.InProgress || last.By != "flai" {
		t.Errorf("the story is sent back by flai: %s, last %+v", story.Status, last)
	}
	if want := "moved to in-progress: the rebase of story/S-0001 onto main stopped on conflicts in cli/feature.go, which the acceptance of S-0001 by alex cannot settle, so it aborted the rebase; its agent settles it"; !strings.Contains(story.Body, want) {
		t.Errorf("the reason must name the path and the acceptance:\n%s", story.Body)
	}

	// one thread, by flai, naming the path, the branch, and the acceptance,
	// addressed to the agent
	all, err := threads.For(repo, "S-0001")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 || !all[0].Open() || all[0].Opener() != "flai" ||
		all[0].Title != "Acceptance sent back: story/S-0001 stopped rebasing onto main on conflicts in cli/feature.go" {
		t.Fatalf("threads: %+v", all)
	}
	text := all[0].Entries()[0].Text
	for _, want := range []string{"The acceptance of S-0001 by alex rebased `story/S-0001` onto `main`", "- `cli/feature.go`", "This thread is for S-0001's agent", "run `flai stream sync S-0001`", "move S-0001 to review again"} {
		if !strings.Contains(text, want) {
			t.Errorf("the thread must say %q:\n%s", want, text)
		}
	}
	rebaseActionOnSendBack(t, all[0].Entries()[0], "S-0001", "`git add` it", "`flai stream sync S-0001`")

	// back in review, the dashboard's acceptance, --json, sends it back again
	// as the refusal sent_back, writing on the same thread; later, since an
	// entry at the same time by the same author joins the last
	backToReviewBehindMain(t, root, "S-0001")
	later := time.Date(2026, 9, 15, 21, 5, 0, 0, time.UTC)
	out, errOut, code := runInAt(t, root, later, "accept", "S-0001", "--by", "alex", "--json")
	if code != exitDocRefused {
		t.Fatalf("the send back exits %d: %d %s\n%s", exitDocRefused, code, errOut, out)
	}
	var res struct {
		Refused sentBack `json:"refused"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	r := res.Refused
	if r.ID != "S-0001" || !r.SentBack || r.Branch != "story/S-0001" || r.Base != "main" || !reflect.DeepEqual(r.Conflicts, []string{"cli/feature.go"}) || r.Thread != all[0].ID {
		t.Errorf("--json must say the story was sent back, with the paths and the thread: %+v", r)
	}
	if !strings.Contains(r.Reason, "which the acceptance of S-0001 by alex cannot settle") || !strings.Contains(r.Reason, "its agent resolves them on "+all[0].ID) {
		t.Errorf("the reason names the acceptance and the thread: %s", r.Reason)
	}
	// S-0922 criterion 3: main gained only the send back's commit and the
	// acceptance's of the wip folder between the two, so the second repeats
	// the first, and flai asks the operator on the thread too, in the same
	// entry as the send back's words, written in the same second
	again, _ := threads.For(repo, "S-0001")
	if len(again) != 1 || len(again[0].Entries()) != 2 || again[0].Entries()[1].Author != "flai" {
		t.Fatalf("the second send back writes on the open thread: %+v", again)
	}
	// the send back's words and the operator's question join one entry, and
	// the send back's action is read out of its middle
	rebaseActionOnSendBack(t, again[0].Entries()[1], "S-0001", "`git add` it", "`flai stream sync S-0001`")
	if ask := again[0].Entries()[1]; !strings.Contains(ask.Text, "\n\n"+sendback.RepeatLine+"\n\n") || !strings.Contains(ask.Text, "`cli/feature.go`") || !sendback.IsRepeat(again[0]) || sendback.IsRepeat(all[0]) {
		t.Errorf("the repeated send back does not ask the operator: %+v", ask)
	}
	if sum := inbox.Summarize(repo, inbox.Reader{Agent: "alex"}, again[0]); sum.Awaiting != "operator" {
		t.Errorf("the repeated send back's thread awaits %q, want the operator", sum.Awaiting)
	}
	if !strings.Contains(r.Reason, "it repeats the send back at 2026-09-15T21:00:00Z") || !strings.Contains(r.Reason, all[0].ID+" awaits the operator") {
		t.Errorf("the reason does not say the send back repeats the first: %s", r.Reason)
	}
	if story, _ = repo.Get("S-0001"); story.Status != workitem.InProgress {
		t.Errorf("the story is sent back again: %s", story.Status)
	}

	// each stop is a line of the conflict log, with main's head
	got, _ := storygit.ReadConflicts(filepath.Join(root, ".flai-cache"))
	if len(got) != 2 || got[0].Where != storygit.WhereAccept || got[1].Where != storygit.WhereAccept || !reflect.DeepEqual(got[1].Paths, []string{"cli/feature.go"}) || got[0].Main == "" || got[1].Main == got[0].Main {
		t.Errorf("conflict log: %+v", got)
	}
}

// S-0922 criterion 3: a story sent back again over the same paths after a
// commit on main outside flai's folders is no repeat: the thread gets the
// send back's words alone, for its agent.
func TestASendBackAfterMainChangedIsNoRepeat(t *testing.T) {
	t.Parallel()
	root, _ := orchestratedStoryInReview(t, false)
	_ = os.WriteFile(filepath.Join(root, "cli", "feature.go"), []byte("package cli\n\n// main's\n"), 0o644)
	gitIn(t, root, "add", "cli/feature.go")
	gitIn(t, root, "commit", "-q", "-m", "feat: main's feature")
	if _, errOut, code := runIn(t, root, "accept", "S-0001", "--by", "alex"); code == 0 || !strings.Contains(errOut, "S-0001 was sent back to in-progress") {
		t.Fatalf("the first acceptance must send S-0001 back: %d %s", code, errOut)
	}
	backToReviewBehindMain(t, root, "S-0001")
	_ = os.WriteFile(filepath.Join(root, "cli", "other.go"), []byte("package cli\n\n// another change\n"), 0o644)
	gitIn(t, root, "add", "cli/other.go")
	gitIn(t, root, "commit", "-q", "-m", "feat: another change")
	_, errOut, code := runInAt(t, root, time.Date(2026, 9, 15, 21, 5, 0, 0, time.UTC), "accept", "S-0001", "--by", "alex")
	if code == 0 || !strings.Contains(errOut, "S-0001 was sent back to in-progress") || strings.Contains(errOut, "repeats the send back") {
		t.Fatalf("the second acceptance must send S-0001 back as no repeat: %d %s", code, errOut)
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	all, err := threads.For(repo, "S-0001")
	if err != nil || len(all) != 1 || len(all[0].Entries()) != 2 || sendback.IsRepeat(all[0]) {
		t.Errorf("the thread of a send back that repeats none: %+v %v", all, err)
	}
}

// S-0922: a send-back wrote its Notes line to the story file and opened its
// thread in the main checkout after the acceptance's commit of the main
// checkout's wip, and left both uncommitted, so the agent's sync rebased
// onto a main without them, and the next acceptance committed the line onto
// main and stopped on it again. The send-back now commits what it writes: in
// a main checkout with nothing uncommitted before the acceptance, git status
// lists neither the story file nor the thread after it.
func TestASendBackCommitsWhatItWritesToTheMainCheckout(t *testing.T) {
	t.Parallel()
	root, _ := orchestratedStoryInReview(t, false)
	_ = os.WriteFile(filepath.Join(root, "cli", "feature.go"), []byte("package cli\n\n// main's\n"), 0o644)
	gitIn(t, root, "add", "cli/feature.go")
	gitIn(t, root, "commit", "-q", "-m", "feat: main's feature")
	// what the main checkout holds before the acceptance is committed, so
	// that what git status lists after it is the acceptance's own writes
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "chore: the main checkout's wip")
	if st := gitIn(t, root, "status", "--porcelain", "--untracked-files=all"); st != "" {
		t.Fatalf("the main checkout is not clean before the acceptance:\n%s", st)
	}

	_, errOut, code := runIn(t, root, "accept", "S-0001", "--by", "alex")
	if code == 0 || !strings.Contains(errOut, "S-0001 was sent back to in-progress") {
		t.Fatalf("the acceptance must send S-0001 back: %d %s", code, errOut)
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	story, err := repo.Get("S-0001")
	if err != nil {
		t.Fatal(err)
	}
	all, err := threads.For(repo, "S-0001")
	if err != nil || len(all) != 1 {
		t.Fatalf("threads: %+v %v", all, err)
	}
	st := gitIn(t, root, "status", "--porcelain", "--untracked-files=all")
	for what, path := range map[string]string{"the story file": story.Path, "the send-back thread": all[0].Path} {
		rel, err := filepath.Rel(repo.Root, path)
		if err != nil || strings.HasPrefix(rel, "..") {
			t.Fatalf("%s %s is not in the main checkout %s: %v", what, path, repo.Root, err)
		}
		if strings.Contains(st, filepath.ToSlash(rel)) {
			t.Errorf("%s %s is left uncommitted in the main checkout:\n%s", what, rel, st)
		}
	}
}

// ADR-0189, ADR-0248: the orchestrator's acceptance whose rebase stops on a
// conflict the merge steps cannot settle logs it, aborts the rebase, leaving
// the worktree clean at the branch's head and main merging nothing, moves the
// story back to in-progress as flai with the path in the reason, opens one
// thread on it naming the path and the branch, and says so, under --json as
// a refusal that exits 4, as the acceptance by hand does.
func TestTheOrchestratorSendsBackAStoryWhoseRebaseItCannotSettle(t *testing.T) {
	t.Parallel()
	root, head := orchestratedStoryInReview(t, true)
	wt := filepath.Join(root, ".flai-cache", "worktrees", "S-0001")
	_ = os.WriteFile(filepath.Join(root, "cli", "feature.go"), []byte("package cli\n\n// main's\n"), 0o644)
	gitIn(t, root, "add", "cli/feature.go")
	gitIn(t, root, "commit", "-q", "-m", "feat: main's feature")
	mainBefore := gitIn(t, root, "rev-parse", "main")

	evidence := "Verdict: pass\n- 1: `cli/feature.go`\n"
	out, errOut, code := runStdin(t, root, evidence, "accept", "S-0001", "--by", "orchestrator", "--verified", head, "--evidence", "-", "--json")
	if code != exitDocRefused {
		t.Fatalf("the send back exits %d: %d %s\n%s", exitDocRefused, code, errOut, out)
	}
	var res struct {
		Refused sentBack `json:"refused"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	r := res.Refused
	if r.ID != "S-0001" || !r.SentBack || r.Branch != "story/S-0001" || r.Base != "main" || !reflect.DeepEqual(r.Conflicts, []string{"cli/feature.go"}) || r.Thread == "" {
		t.Errorf("--json must say the story was sent back, with the paths and the thread: %+v", r)
	}
	for _, want := range []string{"S-0001 was sent back to in-progress", "conflicts in cli/feature.go", "its agent resolves them on " + r.Thread} {
		if !strings.Contains(r.Reason, want) || !strings.Contains(errOut, want) {
			t.Errorf("the refusal must say %q:\nreason %s\nstderr %s", want, r.Reason, errOut)
		}
	}

	// the worktree is clean at the branch's head, and main moved by the send
	// back's commit alone
	if storygit.RebaseInProgress(execx.System{}, wt) {
		t.Error("the rebase still waits in the worktree")
	}
	if st := gitIn(t, wt, "status", "--porcelain"); st != "" {
		t.Errorf("the worktree is not clean:\n%s", st)
	}
	if got := gitIn(t, wt, "rev-parse", "HEAD"); got != head {
		t.Errorf("the worktree is at %s, want the branch's head %s", got, head)
	}
	if got := gitIn(t, wt, "symbolic-ref", "--short", "HEAD"); got != "story/S-0001" {
		t.Errorf("the worktree has %s checked out", got)
	}
	sentBackMergingNothing(t, root, mainBefore, "S-0001")

	// the story is in progress, moved by flai with the path in the reason
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	story, err := repo.Get("S-0001")
	if err != nil {
		t.Fatal(err)
	}
	last := story.Transitions[len(story.Transitions)-1]
	if story.Status != workitem.InProgress || last.To != workitem.InProgress || last.By != "flai" {
		t.Errorf("the story is sent back by flai: %s, last %+v", story.Status, last)
	}
	if want := "moved to in-progress: the rebase of story/S-0001 onto main stopped on conflicts in cli/feature.go, which the acceptance of S-0001 by orchestrator cannot settle"; !strings.Contains(story.Body, want) {
		t.Errorf("the reason must name the path:\n%s", story.Body)
	}

	// one thread, by flai, naming the path and the branch
	all, err := threads.For(repo, "S-0001")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 || all[0].ID != r.Thread || !all[0].Open() || all[0].Opener() != "flai" ||
		all[0].Title != "Acceptance sent back: story/S-0001 stopped rebasing onto main on conflicts in cli/feature.go" {
		t.Fatalf("threads: %+v", all)
	}
	text := all[0].Entries()[0].Text
	for _, want := range []string{"- `cli/feature.go`", "`story/S-0001`", "run `flai stream sync S-0001`", "move S-0001 to review again"} {
		if !strings.Contains(text, want) {
			t.Errorf("the thread must say %q:\n%s", want, text)
		}
	}

	// the stop is a line of the conflict log, as the operator's is
	if got, _ := storygit.ReadConflicts(filepath.Join(root, ".flai-cache")); len(got) != 1 || got[0].Where != storygit.WhereAccept || !reflect.DeepEqual(got[0].Paths, []string{"cli/feature.go"}) {
		t.Errorf("conflict log: %+v", got)
	}
}

// I-0315, ADR-0276: an acceptance whose rebase stopped on a design document
// outside claims.shared, where the story and a story accepted before it each
// added a section at one spot, sent the story back. It now merges the file by
// sections and lands the story, with main's section and then the story's on
// main, and opens no thread.
func testAcceptMergesBySectionsADesignDocumentOutsideTheSharedPaths(t *testing.T) {
	root, wt := sectionStories(t)
	issueStoryInReview(t, root, "S-0001", "T-0001")

	_, errOut, code := runIn(t, root, "accept", "S-0001", "--by", "alex")
	if code != 0 {
		t.Fatalf("the acceptance stopped on %s: %d %s", causesDoc, code, errOut)
	}
	if strings.Contains(errOut, "sent back") {
		t.Errorf("the story was sent back:\n%s", errOut)
	}
	hasBothCauses(t, "main's "+causesDoc, gitIn(t, root, "show", "main:"+causesDoc))
	if gitIn(t, root, "branch", "--list", "story/S-0001") != "" {
		t.Error("an accepted story's branch is removed")
	}
	if _, err := os.Stat(wt); err == nil {
		t.Error("an accepted story's worktree is removed")
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if all, err := threads.For(repo, "S-0001"); err != nil || len(all) != 0 {
		t.Errorf("an acceptance that lands opens no thread: %v %+v", err, all)
	}
}

// I-0346, ADR-0287: S-0688 and S-0666 each changed a different sentence of
// one one-line paragraph of a design document; once S-0666 was accepted,
// S-0688's acceptance stopped on it and sent S-0688 back to in-progress. The
// section merge now merges the paragraph by sentences, so the acceptance
// lands the story, with main's sentence and the story's in the paragraph on
// main, and sends nothing back.
func testAcceptLandsAStoryThatChangedAnotherSentenceOfAParagraphMainChanged(t *testing.T) {
	root, wt := sentenceStories(t,
		[]string{adaptersFirstMain, adaptersSecond, adaptersThird},
		[]string{adaptersFirst, adaptersSecond, adaptersThirdStorys})
	acceptLands(t, root, wt, adaptersDoc, adaptersText(adaptersFirstMain, adaptersSecond, adaptersThirdStorys))
}

// I-0387, ADR-0314: S-0799 and S-0805 on main, and S-0797, each inserted
// words at different places of one table row and of one sentence of a
// paragraph of a design document; once the first was accepted, the second's
// acceptance stopped on it and sent it back. The section merge now merges
// those lines by their words, so the acceptance lands the story, with main's
// words and the story's on main, and sends nothing back.
func testAcceptLandsAStoryThatInsertedOtherWordsIntoATableRowAndASentenceMainChanged(t *testing.T) {
	root, wt := cliStories(t, cliRowMain, cliSentenceMain, cliRowStorys, cliSentenceStorys)
	acceptLands(t, root, wt, cliDoc, cliText(cliRowBoth, cliSentenceBoth))
}

// acceptLands puts S-0002 in review and fails t unless its acceptance lands
// it with doc on main as want, removes its branch and worktree, archives it,
// and opens no send-back thread.
func acceptLands(t *testing.T, root, wt, doc, want string) {
	t.Helper()
	issueStoryInReview(t, root, "S-0002", "T-0002")

	_, errOut, code := runIn(t, root, "accept", "S-0002", "--by", "alex")
	if code != 0 {
		t.Fatalf("the acceptance stopped on %s: %d %s", doc, code, errOut)
	}
	if strings.Contains(errOut, "sent back") {
		t.Errorf("the story was sent back:\n%s", errOut)
	}
	isText(t, "main's "+doc, gitIn(t, root, "show", "main:"+doc), want)
	if gitIn(t, root, "branch", "--list", "story/S-0002") != "" {
		t.Error("an accepted story's branch is removed")
	}
	if _, err := os.Stat(wt); err == nil {
		t.Error("an accepted story's worktree is removed")
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	story, err := repo.Get("S-0002")
	if err != nil {
		t.Fatal(err)
	}
	if story.Status != workitem.Done || !story.Archived {
		t.Errorf("the story is accepted and archived: %s, archived %v", story.Status, story.Archived)
	}
	all, err := threads.For(repo, "S-0002")
	if err != nil {
		t.Fatal(err)
	}
	for _, th := range all {
		if strings.HasPrefix(th.Title, "Acceptance sent back") {
			t.Errorf("an acceptance that lands opens no send-back thread: %+v", th)
		}
	}
}

// I-0346, ADR-0287, ADR-0314: where both stories changed the same sentence of
// the paragraph at the same point, each inserting its own word there, neither
// the sentence merge nor the word merge can keep both, so the acceptance still
// sends the story back, as it sends back any rebase it cannot settle: the
// worktree is clean at the branch's head, main keeps the first story's
// sentence, and the story is in progress again, moved by flai.
func testAcceptSendsBackAStoryThatChangedTheSentenceOfAParagraphMainChanged(t *testing.T) {
	root, wt := sentenceStories(t,
		[]string{adaptersFirst, adaptersSecondMain, adaptersThird},
		[]string{adaptersFirst, adaptersSecondAtMain, adaptersThird})
	acceptSendsBack(t, root, wt, adaptersDoc, adaptersText(adaptersFirst, adaptersSecondMain, adaptersThird))
}

// I-0387, ADR-0314: where both stories inserted different words at the same
// place of a table row, the word merge cannot tell which go first, so the
// acceptance still sends the story back.
func testAcceptSendsBackAStoryThatInsertedWordsWhereMainInsertedIntoATableRow(t *testing.T) {
	root, wt := cliStories(t, cliRowMain, cliSentence, cliRowAtMains, cliSentence)
	acceptSendsBack(t, root, wt, cliDoc, cliText(cliRowMain, cliSentence))
}

// acceptSendsBack puts S-0002 in review and fails t unless its acceptance
// stops on doc and sends it back, as it sends back any rebase it cannot
// settle: the worktree is clean at the branch's head, main merged nothing and
// holds doc as want, and the story is in progress again, moved by flai.
func acceptSendsBack(t *testing.T, root, wt, doc, want string) {
	t.Helper()
	issueStoryInReview(t, root, "S-0002", "T-0002")
	head := gitIn(t, wt, "rev-parse", "HEAD")
	mainBefore := gitIn(t, root, "rev-parse", "main")

	_, errOut, code := runIn(t, root, "accept", "S-0002", "--by", "alex")
	if code == 0 {
		t.Fatalf("the send back is not an acceptance: %d %s", code, errOut)
	}
	for _, says := range []string{"S-0002 was sent back to in-progress", "stopped on conflicts in " + doc, "its agent resolves them on TH-"} {
		if !strings.Contains(errOut, says) {
			t.Errorf("the refusal must say %q:\n%s", says, errOut)
		}
	}
	if storygit.RebaseInProgress(execx.System{}, wt) {
		t.Error("the rebase still waits in the worktree")
	}
	if st := gitIn(t, wt, "status", "--porcelain"); st != "" {
		t.Errorf("the worktree is not clean:\n%s", st)
	}
	if got := gitIn(t, wt, "rev-parse", "HEAD"); got != head {
		t.Errorf("the worktree is at %s, want the branch's head %s", got, head)
	}
	sentBackMergingNothing(t, root, mainBefore, "S-0002")
	isText(t, "main's "+doc, gitIn(t, root, "show", "main:"+doc), want)
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	story, err := repo.Get("S-0002")
	if err != nil {
		t.Fatal(err)
	}
	last := story.Transitions[len(story.Transitions)-1]
	if story.Status != workitem.InProgress || last.To != workitem.InProgress || last.By != "flai" {
		t.Errorf("the story is sent back by flai: %s, last %+v", story.Status, last)
	}
}

// sentBackMergingNothing fails t unless the acceptance that sent story back
// merged nothing: main moved from mainBefore by the send back's own commit
// alone, which changes only paths under wip (S-0922).
func sentBackMergingNothing(t *testing.T, root, mainBefore, story string) {
	t.Helper()
	if got := gitIn(t, root, "rev-parse", "main~1"); got != mainBefore {
		t.Errorf("main is not one commit on from %s, where it was before the acceptance: main~1 is %s", mainBefore, got)
	}
	if got, want := gitIn(t, root, "log", "-1", "--format=%s", "main"), "chore: ["+story+"] send back to its agent"; got != want {
		t.Errorf("main's last commit is %q, want the send back's %q", got, want)
	}
	changed := strings.Fields(gitIn(t, root, "diff", "--name-only", mainBefore, "main"))
	if len(changed) == 0 {
		t.Error("the send back's commit changes nothing")
	}
	for _, p := range changed {
		if !strings.HasPrefix(p, "wip/") {
			t.Errorf("the send back's commit changes %s, outside wip", p)
		}
	}
}

// conflictedStoryInReview makes a project with story S-0001 in review whose
// branch commits design/x.md with an unresolved conflict, its markers at
// lines 4 and 8, and returns the main checkout, the story's worktree, and
// the file.
func conflictedStoryInReview(t *testing.T) (root, wt, doc string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root = tempProject(t)
	for _, d := range []string{"wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents", "wip/archive", "design"} {
		_ = os.MkdirAll(filepath.Join(root, d), 0o755)
		_ = os.WriteFile(filepath.Join(root, d, ".gitkeep"), nil, 0o644)
	}
	_ = os.WriteFile(filepath.Join(root, ".gitignore"), []byte(".flai-cache/\n"), 0o644)
	gitIn(t, root, "init", "-q", "-b", "main")
	gitIn(t, root, "config", "user.email", "t@t")
	gitIn(t, root, "config", "user.name", "t")
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "init")
	for _, args := range [][]string{{"epic", "new", "Epic"}, {"story", "new", "Conflicted", "--epic", "E-0001"}} {
		if _, errOut, code := runIn(t, root, args...); code != 0 {
			t.Fatal(errOut)
		}
	}
	storyFile := filepath.Join(root, "wip/kanban/stories/S-0001-conflicted.md")
	s, _ := os.ReadFile(storyFile)
	_ = os.WriteFile(storyFile, []byte(strings.Replace(string(s), "## Acceptance criteria\n- [ ]\n", "## Acceptance criteria\n- [x] done\n", 1)), 0o644)
	for _, args := range [][]string{
		{"move", "S-0001", "ready"}, {"move", "S-0001", "in-progress"}, {"stream", "open", "S-0001"},
		{"task", "new", "Do it", "--story", "S-0001"},
		{"move", "T-0001", "ready"}, {"move", "T-0001", "in-progress"}, {"move", "T-0001", "done"},
	} {
		if _, errOut, code := runIn(t, root, args...); code != 0 {
			t.Fatalf("flai %v: %s", args, errOut)
		}
	}
	wt = filepath.Join(root, ".flai-cache", "worktrees", "S-0001")
	doc = filepath.Join(wt, "design", "x.md")
	// The markers are built so that no line of this file is one. The file
	// opens with a blank line, which a reader that trims git's output would
	// lose and so misnumber every marker.
	conflicted := "\n# X\n\n" +
		strings.Repeat("<", 7) + " HEAD\nours\n" +
		strings.Repeat("=", 7) + "\ntheirs\n" +
		strings.Repeat(">", 7) + " f0f5443 (docs: [S-0201] keep both)\nend\n"
	_ = os.WriteFile(doc, []byte(conflicted), 0o644)
	gitIn(t, wt, "add", "-A")
	gitIn(t, wt, "commit", "-q", "-m", "docs: [S-0001] x")
	if _, errOut, code := runIn(t, root, "move", "S-0001", "review"); code != 0 {
		t.Fatal(errOut)
	}
	return root, wt, doc
}

// ADR-0248: a rebase the acceptance's sync found already in progress in the
// story's worktree, which it did not start, is sent back too, with a thread
// that tells the agent flai left the rebase as it was and how to finish or
// abort it; nothing in it, nor in the words the sync stop gives the operator
// otherwise, asks the operator to resolve a conflict.
func TestASendBackOverARebaseFoundInProgressLeavesItToTheAgent(t *testing.T) {
	t.Parallel()
	stop := &syncStopped{Story: "S-0001", Base: "main", Worktree: ".flai-cache/worktrees/S-0001", RebaseInProgress: true, Found: true, Conflicts: []string{"cli/x.go"}}
	text := sentBackText("S-0001", "story/S-0001", "the acceptance of S-0001 by alex", stop)
	for _, want := range []string{
		"The acceptance of S-0001 by alex found a rebase of `story/S-0001` already in progress in `.flai-cache/worktrees/S-0001`, which it did not start and left as it was",
		"- `cli/x.go`",
		"This thread is for S-0001's agent, which settles the conflicts; the operator does not.",
		"`git add` it, and run `flai stream sync S-0001`, which continues the rebase, or run `git rebase --abort` and then `flai stream sync S-0001`",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the thread text lacks %q:\n%s", want, text)
		}
	}
	// ADR-0294: the sync continues a resolved stop, so no one is told to
	if strings.Contains(text, "aborted") || strings.Contains(text, "rebase --continue") {
		t.Errorf("the thread text says flai aborted a rebase it did not start, or to continue it by hand:\n%s", text)
	}
	if !strings.Contains(text, sendback.RebaseAgain("S-0001")) {
		t.Errorf("the thread text does not name the operator's Rebase and resolve:\n%s", text)
	}
	stop.Found = false
	text = sentBackText("S-0001", "story/S-0001", "the acceptance of S-0001 by alex", stop)
	if !strings.Contains(text, "flai aborted the rebase, so `story/S-0001` and `main` are as they were") ||
		!strings.Contains(text, "`git add` it, and run `flai stream sync S-0001` again, which continues the rebase") || strings.Contains(text, "rebase --continue") {
		t.Errorf("the thread text of a stop the acceptance made does not say the rebase was aborted and how the sync continues it:\n%s", text)
	}
}

// rebaseActionOnSendBack checks that e, an entry of story's send back
// thread, carries the operator's Rebase and resolve of story as its one
// action (ADR-0402, S-1031), read out of its text, which still names agent,
// the agent's commands, and the operator's step by its label, and gives the
// operator no command to type.
func rebaseActionOnSendBack(t *testing.T, e threads.Entry, story string, agent ...string) {
	t.Helper()
	if len(e.Actions) != 1 {
		t.Fatalf("the send back's entry carries %d actions, want Rebase and resolve alone: %+v", len(e.Actions), e.Actions)
	}
	a := e.Actions[0]
	if a.Method != "accept.resolve" || a.Label != "Rebase and resolve" || a.Params["id"] != story || a.Follow != (actions.Follow{Kind: actions.FollowResolve, Story: story}) {
		t.Errorf("the send back's action: %+v, want accept.resolve of %s followed by resolve", a, story)
	}
	if strings.Contains(e.Text, "flai-actions") {
		t.Errorf("the entry's text keeps the actions block:\n%s", e.Text)
	}
	for _, want := range append([]string{"the operator's **Rebase and resolve**"}, agent...) {
		if !strings.Contains(e.Text, want) {
			t.Errorf("the entry's text lacks %q:\n%s", want, e.Text)
		}
	}
	for _, no := range []string{"flai accept", "flai resolve"} {
		if strings.Contains(e.Text, no) {
			t.Errorf("the entry's text gives the operator %q to type:\n%s", no, e.Text)
		}
	}
}

// backToReviewBehindMain moves story id to review through the repository,
// which runs no rebased check, as for a story that reached review before
// main moved on, or one an acceptance whose rebase stopped sent back: flai
// move refuses it while its branch lacks main (S-1027).
func backToReviewBehindMain(t *testing.T, root, id string) {
	t.Helper()
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	it, err := repo.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.TransitionAll(it, workitem.Review, "t", "", time.Date(2026, 9, 15, 21, 0, 0, 0, time.UTC), false); err != nil {
		t.Fatal(err)
	}
}

// mainChangesFeature commits main's own cli/feature.go in the main checkout
// at root, whose one line differs from the story's, so that the acceptance's
// rebase of S-0001 stops on it and the merger keeps a block of it open, and
// answers main's head before the acceptance.
func mainChangesFeature(t *testing.T, root string) string {
	t.Helper()
	_ = os.WriteFile(filepath.Join(root, "cli", "feature.go"), []byte("package feature\n"), 0o644)
	gitIn(t, root, "add", "cli/feature.go")
	gitIn(t, root, "commit", "-q", "-m", "feat: main's feature")
	return gitIn(t, root, "rev-parse", "main")
}

// ADR-0400 §5: while the merger can run, an acceptance whose rebase stops on
// a conflict it cannot settle does not abort it: it records the stop as the
// story's rebase merge, leaves the rebase waiting in the story's worktree on
// its branch, the main checkout untouched but for the send back's commit,
// and sends the story back with a thread saying the merger has the
// conflict. While the merge is open the story cannot go to review again.
func TestAnAcceptanceHandsTheConflictsToTheMergerWhileItCanRun(t *testing.T) {
	t.Parallel()
	root, _ := orchestratedStoryInReview(t, false)
	wt := filepath.Join(root, ".flai-cache", "worktrees", "S-0001")
	mainBefore := mainChangesFeature(t, root)
	asked := ""
	a := &app{configPath: configOf(t), cwd: root, clock: func() time.Time { return time.Date(2026, 9, 15, 21, 0, 0, 0, time.UTC) },
		mergerCan: func(at string) (bool, string) { asked = at; return true, "" }}

	_, errOut, code := runWithApp(t, a, "accept", "S-0001", "--by", "alex")
	if code == 0 {
		t.Fatalf("the send back is not an acceptance: %d %s", code, errOut)
	}
	for _, want := range []string{"S-0001 was sent back to in-progress", "stopped on conflicts in cli/feature.go",
		"the merger has them: S-0001's rebase merge, round 1, 1 of 1 files wait: cli/feature.go", "the rebase waits in .flai-cache/worktrees/S-0001"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("the refusal must say %q:\n%s", want, errOut)
		}
	}
	if real, _ := filepath.EvalSymlinks(root); asked != root && asked != real {
		t.Errorf("the merger was asked about %q, want the main checkout %s", asked, root)
	}
	if !storygit.RebaseInProgress(execx.System{}, wt) {
		t.Fatal("the rebase does not wait in the story's worktree for the merger")
	}
	if storygit.RebaseInProgress(execx.System{}, root) {
		t.Error("the main checkout is left mid-rebase")
	}
	m, err := upgrade.LoadRebase(root, "S-0001")
	if err != nil || m.Worktree != wt || m.Branch != "story/S-0001" || len(m.Files) != 1 || m.Files[0].Path != "cli/feature.go" {
		t.Fatalf("the merge: %+v, %v", m, err)
	}
	sentBackMergingNothing(t, root, mainBefore, "S-0001")

	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	story, err := repo.Get("S-0001")
	if err != nil {
		t.Fatal(err)
	}
	if last := story.Transitions[len(story.Transitions)-1]; story.Status != workitem.InProgress || last.By != "flai" {
		t.Errorf("the story is sent back by flai: %s, last %+v", story.Status, last)
	}
	if !strings.Contains(story.Body, "so the merger has the conflicts: S-0001's rebase merge") {
		t.Errorf("the reason must say the merger has the conflicts:\n%s", story.Body)
	}
	all, err := threads.For(repo, "S-0001")
	if err != nil || len(all) != 1 || all[0].Title != "Acceptance sent back: story/S-0001 stopped rebasing onto main on conflicts in cli/feature.go" {
		t.Fatalf("threads: %+v, %v", all, err)
	}
	text := all[0].Entries()[0].Text
	for _, want := range []string{"The merger has them: S-0001's rebase merge, round 1", "The rebase waits in `.flai-cache/worktrees/S-0001`, on `story/S-0001`",
		"flai upgrade resolve --story S-0001", "`flai stream sync S-0001` refuses"} {
		if !strings.Contains(text, want) {
			t.Errorf("the thread must say %q:\n%s", want, text)
		}
	}
	rebaseActionOnSendBack(t, all[0].Entries()[0], "S-0001", "`flai stream sync S-0001` continues the rebase")
	if strings.Contains(text, "aborted") {
		t.Errorf("the thread says the rebase was aborted:\n%s", text)
	}

	// S-1027 criterion 1: the open merge's rebase, waiting in the worktree,
	// keeps the story out of review (the worktree's unmerged path refuses it
	// before the rebased rule does)
	if _, errOut, code := runIn(t, root, "move", "S-0001", "review"); code == 0 || !strings.Contains(errOut, "rule: ") {
		t.Errorf("the move to review with the merge open: %d %s", code, errOut)
	}
	if story, _ = repo.Get("S-0001"); story.Status != workitem.InProgress {
		t.Errorf("the story moved to %s with its merge open", story.Status)
	}
}

// ADR-0400 §6: while the merger cannot run, the acceptance aborts its
// stopped rebase and sends the story back as before, recording no merge.
func TestAnAcceptanceAbortsTheRebaseWhileTheMergerCannotRun(t *testing.T) {
	t.Parallel()
	root, head := orchestratedStoryInReview(t, false)
	wt := filepath.Join(root, ".flai-cache", "worktrees", "S-0001")
	mainChangesFeature(t, root)
	a := &app{configPath: configOf(t), cwd: root, mergerCan: func(string) (bool, string) { return false, "the rebase-merge host action is off" }}

	_, errOut, code := runWithApp(t, a, "accept", "S-0001", "--by", "alex")
	if code == 0 || !strings.Contains(errOut, "flai aborted the rebase, so story/S-0001 and main are as they were") || strings.Contains(errOut, "the merger has them") {
		t.Fatalf("the send back: %d %s", code, errOut)
	}
	if storygit.RebaseInProgress(execx.System{}, wt) || gitIn(t, wt, "rev-parse", "HEAD") != head {
		t.Error("the rebase was not aborted back to the branch's head")
	}
	if _, err := upgrade.LoadRebase(root, "S-0001"); err == nil {
		t.Error("a merge was recorded while the merger cannot run")
	}
}

// laneConflictLanding is laneProject with S-0001 approved by alex and its
// branch changing assets/y.txt beside cli/feature.go, verified and passed by
// its state job laneJob at that head, and main then changing assets/y.txt
// otherwise: a path that selects no tier and is outside the change set the
// verify recorded, so the landing's gate passes over main's move and its
// rebase stops on it. It answers the main checkout, the story's worktree,
// the branch's head, and main's head before the landing.
func laneConflictLanding(t *testing.T) (root, wt, head, mainBefore string) {
	t.Helper()
	root, _ = laneProject(t, false)
	wt = filepath.Join(root, ".flai-cache", "worktrees", "S-0001")
	base := gitIn(t, root, "rev-parse", "main")
	if err := os.MkdirAll(filepath.Join(wt, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wt, "assets", "y.txt"), []byte("the story's\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, wt, "add", "-A")
	gitIn(t, wt, "commit", "-q", "-m", "feat: [S-0001] y")
	head = gitIn(t, root, "rev-parse", "story/S-0001")
	storeS0001SuitesVerify(t, root, head, base, []string{"behavior", "integration"})
	writeLaneJob(t, root, head, nil)
	approveS0001(t, root, "alex", "", "")
	mainBefore = commitOnMain(t, root, "assets/y.txt", "main's\n", "feat: main's y")
	return root, wt, head, mainBefore
}

// laneConflictReturnedToReview fails t unless flai accept --lane, whose
// rebase stopped on assets/y.txt, returned S-0001 from validating to review
// as flai, saying has, kept its approval, left the rebase waiting in wt,
// merged nothing, and committed what the return wrote on main alone.
func laneConflictReturnedToReview(t *testing.T, root, wt, mainBefore, has string) {
	t.Helper()
	story, err := openProject(t, root).Get("S-0001")
	if err != nil {
		t.Fatal(err)
	}
	if last := story.Transitions[len(story.Transitions)-1]; story.Status != workitem.Review || last.By != "flai" {
		t.Errorf("S-0001 is %s, last %+v; want it returned to review by flai", story.Status, last)
	}
	if want := "moved to review: the rebase of story/S-0001 onto main at its landing from validating stopped on conflicts in assets/y.txt, " + has; !strings.Contains(story.Body, want) {
		t.Errorf("the return's reason must say %q:\n%s", want, story.Body)
	}
	if st := readQueueState(t, root); len(st.Enqueued) != 1 || st.Enqueued[0].Story != "S-0001" || st.Enqueued[0].By != "alex" || len(st.Outcomes) != 0 {
		t.Errorf("the approval must be kept: %+v", st)
	}
	if !storygit.RebaseInProgress(execx.System{}, wt) {
		t.Error("the rebase does not wait in the story's worktree")
	}
	if storygit.RebaseInProgress(execx.System{}, root) {
		t.Error("the main checkout is left mid-rebase")
	}
	sentBackMergingNothing(t, root, mainBefore, "S-0001")
}

// ADR-0401 §5, S-1029 criterion 5: while the merger can run, flai accept
// --lane whose rebase stops on a conflict records the stop as the story's
// rebase merge, leaves the rebase waiting, and returns the story from the
// lane to review with its approval kept, opening no thread; with --json it
// is the refusal with sent_back false, returned review, and the merge.
// Before S-1029 it sent the story back to in-progress.
func TestALaneLandingHandsItsConflictToTheMergerAndReturnsTheStoryToReview(t *testing.T) {
	t.Parallel()
	root, wt, _, mainBefore := laneConflictLanding(t)
	a := &app{configPath: configOf(t), cwd: root, clock: func() time.Time { return landedAt },
		mergerCan: func(string) (bool, string) { return true, "" },
		agentCan: func(string, string) error {
			t.Error("the story's agent was asked about while the merger can run")
			return nil
		}}
	out, errOut, code := runWithApp(t, a, "accept", "S-0001", "--by", "alex", "--lane", laneJob, "--json")
	if code != exitDocRefused {
		t.Fatalf("the return exits %d: %d %s\n%s", exitDocRefused, code, errOut, out)
	}
	var res struct {
		Refused sentBack `json:"refused"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	r := res.Refused
	if r.ID != "S-0001" || r.SentBack || r.Returned != workitem.Review || r.Merge == nil || r.Thread != "" || !reflect.DeepEqual(r.Conflicts, []string{"assets/y.txt"}) ||
		!strings.Contains(r.Reason, "S-0001 was returned to review with its approval kept") {
		t.Errorf("--json must say the story was returned with the merge: %+v", r)
	}
	m, err := upgrade.LoadRebase(root, "S-0001")
	if err != nil || m.Worktree != wt || len(m.Files) != 1 || m.Files[0].Path != "assets/y.txt" {
		t.Fatalf("the merge: %+v, %v", m, err)
	}
	laneConflictReturnedToReview(t, root, wt, mainBefore, "which the merger has: S-0001's rebase merge, round 1")
	if all, err := threads.For(openProject(t, root), "S-0001"); err != nil || len(all) != 0 {
		t.Errorf("threads: %+v, %v; want none", all, err)
	}
}

// ADR-0401 §5, S-1029 criterion 5: while the merger cannot run and flai
// serve can start the story's agent, flai accept --lane whose rebase stops
// on a conflict leaves the rebase waiting for the agent, opens the story's
// thread of its own for it, Rebase stopped: S-0001, which flai serve starts
// the agent on, and returns the story to review with its approval kept.
func TestALaneLandingLeavesItsConflictToTheAgentAndReturnsTheStoryToReview(t *testing.T) {
	t.Parallel()
	root, wt, _, mainBefore := laneConflictLanding(t)
	asked := ""
	a := &app{configPath: configOf(t), cwd: root, clock: func() time.Time { return landedAt },
		mergerCan: func(string) (bool, string) { return false, "the rebase-merge host action is off" },
		agentCan:  func(_, story string) error { asked = story; return nil }}
	_, errOut, code := runWithApp(t, a, "accept", "S-0001", "--by", "alex", "--lane", laneJob)
	if code == 0 || !strings.Contains(errOut, "S-0001 was returned to review with its approval kept") {
		t.Fatalf("the return: %d %s", code, errOut)
	}
	if asked != "S-0001" {
		t.Errorf("the story's agent was asked about for %q, want S-0001", asked)
	}
	if _, err := upgrade.LoadRebase(root, "S-0001"); err == nil {
		t.Error("a merge was recorded while the merger cannot run")
	}
	all, err := threads.For(openProject(t, root), "S-0001")
	if err != nil || len(all) != 1 || !all[0].Open() || all[0].Title != "Rebase stopped: S-0001" || all[0].Opener() != "flai" {
		t.Fatalf("threads: %+v, %v; want the story's own for its rebase's stop", all, err)
	}
	text := all[0].Entries()[0].Text
	for _, want := range []string{"landing of S-0001 from the validating lane validating", "- `assets/y.txt`", "it stays in review", "This thread is for S-0001's agent",
		"`flai stream sync S-0001`", "Do not move S-0001 to in-progress for the conflict alone"} {
		if !strings.Contains(text, want) {
			t.Errorf("the thread must say %q:\n%s", want, text)
		}
	}
	laneConflictReturnedToReview(t, root, wt, mainBefore, "which the merger cannot take, so S-0001's agent settles them on "+all[0].ID+", Rebase stopped: S-0001")
	if got := gitIn(t, root, "show", "--name-only", "--format=", "main"); !strings.Contains(got, all[0].Path[len(root)+1:]) {
		t.Errorf("the return's commit does not hold the thread %s:\n%s", all[0].Path, got)
	}
}

// ADR-0401 §5: while neither the merger can run nor the story's agent can be
// started, flai accept --lane whose rebase stops on a conflict aborts it and
// sends the story back to in-progress with the send back's thread, as before
// S-1029. The thread's entry says why the agent cannot be started and
// carries the operator's step that lets it, when there is one, before Rebase
// and resolve (I-0564).
func TestALaneLandingSendsBackAConflictNeitherCanTake(t *testing.T) {
	t.Parallel()
	restart := actions.RestartAgent("S-0001")
	for _, tc := range []struct {
		name  string
		why   string
		steps []actions.Action
	}{
		{"the agent host action off", "the agent host action is off for this project: turning it on is the operator's, with **Turn on agent**", []actions.Action{actions.TurnOn("agent")}},
		{"its agent stopped", "the operator stopped S-0001's agent: the operator's **" + restart.Label + "** starts a new one", []actions.Action{restart}},
		{"no flai serve", "flai serve is not running on this host, and it starts the story's agent: flai serve start, or flai host start", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			root, wt, head, mainBefore := laneConflictLanding(t)
			a := &app{configPath: configOf(t), cwd: root, clock: func() time.Time { return landedAt },
				mergerCan: func(string) (bool, string) { return false, "the rebase-merge host action is off" },
				agentCan:  func(string, string) error { return withActions(errors.New(tc.why), tc.steps...) }}
			_, errOut, code := runWithApp(t, a, "accept", "S-0001", "--by", "alex", "--lane", laneJob)
			if code == 0 || !strings.Contains(errOut, "S-0001 was sent back to in-progress") || !strings.Contains(errOut, "flai aborted the rebase") {
				t.Fatalf("the send back: %d %s", code, errOut)
			}
			if storygit.RebaseInProgress(execx.System{}, wt) || gitIn(t, wt, "rev-parse", "HEAD") != head {
				t.Error("the rebase was not aborted back to the branch's head")
			}
			story, err := openProject(t, root).Get("S-0001")
			if err != nil {
				t.Fatal(err)
			}
			if story.Status != workitem.InProgress {
				t.Errorf("S-0001 is %s, want it sent back to in-progress", story.Status)
			}
			all, err := threads.For(openProject(t, root), "S-0001")
			if err != nil || len(all) != 1 || !strings.HasPrefix(all[0].Title, storygit.SentBackPrefix) {
				t.Fatalf("threads: %+v, %v; want the send back's alone", all, err)
			}
			e := all[0].Entries()[0]
			if says := "flai serve cannot start S-0001's agent on this thread: " + tc.why + "."; !strings.Contains(e.Text, says) {
				t.Errorf("the entry lacks %q:\n%s", says, e.Text)
			}
			if want := slices.Concat(tc.steps, []actions.Action{actions.RebaseAndResolve("S-0001")}); !reflect.DeepEqual(e.Actions, want) {
				t.Errorf("the entry carries %+v, want %+v", e.Actions, want)
			}
			sentBackMergingNothing(t, root, mainBefore, "S-0001")
		})
	}
}
