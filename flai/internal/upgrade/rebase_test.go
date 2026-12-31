package upgrade

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/gittest"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
)

// The base, upstream, and story text of two.txt: main and the story each
// rewrote its first and its fifth line apart, around three lines both hold,
// so that the three-way merge leaves two conflict blocks.
const (
	rebaseBase  = "the first line of the shared file\nthe second line of the shared file\nthe third line of the shared file\nthe fourth line of the shared file\nthe fifth line of the shared file\n"
	rebaseMain  = "main rewrote the opening of the file\nthe second line of the shared file\nthe third line of the shared file\nthe fourth line of the shared file\nmain rewrote the closing of the file\n"
	rebaseStory = "the story rewrote the opening differently\nthe second line of the shared file\nthe third line of the shared file\nthe fourth line of the shared file\nthe story rewrote the closing differently\n"
)

// rebaseStoryID is the story whose rebase these tests record.
const rebaseStoryID = "S-0001"

// rebaseNow is when the stops in these tests are recorded and decided.
var rebaseNow = time.Date(2026, 12, 22, 14, 0, 0, 0, time.UTC)

// rebaseAt is rebaseNow as a merge records it.
const rebaseAt = "2026-12-22T14:00:00Z"

// rebaseSession saves, in a new main checkout, story S-0001's rebase merge as
// a stop on two.txt leaves it, with its three copies and the three-way merge
// in the worktree, and answers the root and the merge.
func rebaseSession(t *testing.T) (string, *RebaseMerge) {
	t.Helper()
	root := t.TempDir()
	wt := filepath.Join(root, ".flai-cache", "worktrees", rebaseStoryID)
	dir := RebasePath(root, rebaseStoryID)
	sessionWrite(t, dir, "base/two.txt", rebaseBase)
	sessionWrite(t, dir, "main/two.txt", rebaseMain)
	sessionWrite(t, dir, "story/two.txt", rebaseStory)
	sessionWrite(t, wt, "two.txt", string(MergeFile([]byte(rebaseBase), true, []byte(rebaseMain), []byte(rebaseStory)).Text))
	m := &RebaseMerge{Story: rebaseStoryID, Worktree: wt, Branch: "story/" + rebaseStoryID, Main: "abc", Replayed: "def", Round: 1, StartedAt: rebaseAt, StoppedAt: rebaseAt}
	m.Files = []File{{Path: "two.txt", Class: Conflict, Status: StatusPending, HasBase: true}}
	if err := (rebaseStore{root: root, story: rebaseStoryID}).write(m); err != nil {
		t.Fatal(err)
	}
	return root, m
}

// rebaseFile is the merge's two.txt as it is saved, failing t when the merge
// or the file is missing.
func rebaseFile(t *testing.T, root string) File {
	const path = "two.txt"
	t.Helper()
	m, err := LoadRebase(root, rebaseStoryID)
	if err != nil {
		t.Fatal(err)
	}
	f := m.File(path)
	if f == nil {
		t.Fatalf("the merge has no file %s: %+v", path, m.Files)
	}
	return *f
}

// noGit is a Runner that fails t on any call.
type noGit struct{ t *testing.T }

func (r noGit) Run(_, name string, args ...string) (string, error) {
	r.t.Fatalf("unexpected %s %v", name, args)
	return "", nil
}

func (r noGit) RunInput(_, name, _ string, args ...string) (string, error) {
	return r.Run("", name, args...)
}

func (noGit) LookPath(name string) (string, error) { return name, nil }

func TestARebaseMergeHasTheStopsConflictBlocksOverTheUpstreamsText(t *testing.T) {
	root, _ := rebaseSession(t)
	st := RebaseStore(root, rebaseStoryID)
	fb, err := StartBlocksIn(st, "two.txt")
	if err != nil {
		t.Fatal(err)
	}
	if len(fb.Blocks) != 2 {
		t.Fatalf("blocks = %+v, want two", fb.Blocks)
	}
	for i, b := range fb.Blocks {
		if b.ID != i+1 || b.Kind != ClassConflict || b.Decision != DecisionOpen {
			t.Errorf("block %d = %+v, want conflict %d, open", i, b.Block, i+1)
		}
	}
	if got := fb.Blocks[0].Project; !reflect.DeepEqual(got, []string{"the story rewrote the opening differently"}) {
		t.Errorf("block 1's story lines = %q", got)
	}
	if got := fb.Blocks[0].Template; !reflect.DeepEqual(got, []string{"main rewrote the opening of the file"}) {
		t.Errorf("block 1's upstream lines = %q", got)
	}
	status, err := StatusIn(st)
	if err != nil {
		t.Fatal(err)
	}
	if status.Rebase == nil || status.Rebase.Story != rebaseStoryID || status.Session != nil || status.Pending != 1 || status.BlockCounts[DecisionOpen] != 2 {
		t.Errorf("StatusIn = %+v, want the story's merge with one pending file and two open blocks", status)
	}
	if _, err := StartBlocksIn(st, "other.txt"); err == nil || !strings.Contains(err.Error(), "flai upgrade status --story S-0001 lists") {
		t.Errorf("StartBlocksIn of a file the merge lacks: %v", err)
	}
	if _, err := StartBlocksIn(RebaseStore(root, "S-0002"), "two.txt"); !errors.Is(err, ErrNoRebaseMerge) {
		t.Errorf("StartBlocksIn of a story with no merge: %v, want ErrNoRebaseMerge", err)
	}
}

func TestARebaseMergeFileIsApprovedOnceEveryBlockIsMerged(t *testing.T) {
	root, m := rebaseSession(t)
	st := RebaseStore(root, rebaseStoryID)
	merged := "main and the story both rewrote the opening\nthe second line of the shared file\nthe third line of the shared file\nthe fourth line of the shared file\nmain and the story both rewrote the closing\n"
	sessionWrite(t, m.Worktree, "two.txt", merged)
	if _, err := ResolveIn(st, "two.txt", 1, "kept both openings' intent", false, "merger", rebaseNow); err != nil {
		t.Fatal(err)
	}
	if f := rebaseFile(t, root); f.Status != StatusPending {
		t.Fatalf("after one of two blocks merged the file is %s, want pending", f.Status)
	}
	if _, err := ResolveIn(st, "two.txt", 2, "kept both closings' intent", false, "merger", rebaseNow); err != nil {
		t.Fatal(err)
	}
	f := rebaseFile(t, root)
	h, err := DiskHash(m.Worktree, "two.txt")
	if err != nil {
		t.Fatal(err)
	}
	want := File{Path: "two.txt", Class: Conflict, Status: StatusApproved, HasBase: true, ApprovedHash: h, ApprovedBy: "merger", ApprovedAt: rebaseAt}
	if f != want {
		t.Errorf("the file once every block is merged = %+v, want %+v", f, want)
	}
	all, pending, err := AllApproved(st)
	if err != nil || !all || len(pending) != 0 {
		t.Errorf("AllApproved = %v, %v, %v; want every file approved", all, pending, err)
	}
	sessionWrite(t, m.Worktree, "two.txt", merged+"a line written after the approval\n")
	if all, pending, err := AllApproved(st); err != nil || all || !reflect.DeepEqual(pending, []string{"two.txt"}) {
		t.Errorf("AllApproved after the file changed = %v, %v, %v; want two.txt pending again", all, pending, err)
	}
}

func TestARebaseMergeFileIsHeldWhileABlockIsOpen(t *testing.T) {
	root, m := rebaseSession(t)
	st := RebaseStore(root, rebaseStoryID)
	if _, err := ResolveIn(st, "two.txt", 1, "took the story's opening", false, "merger", rebaseNow); err != nil {
		t.Fatal(err)
	}
	if _, err := SayIn(st, "two.txt", 2, "both closings say different things; which holds?", "merger", rebaseNow); err != nil {
		t.Fatal(err)
	}
	if _, err := ResolveIn(st, "two.txt", 2, "left to the operator", true, "merger", rebaseNow); err != nil {
		t.Fatal(err)
	}
	if f := rebaseFile(t, root); f.Status != StatusPending {
		t.Errorf("with block 2 open the file is %s, want pending", f.Status)
	}
	talk, err := ConversationIn(st, "two.txt", 2)
	if err != nil || len(talk) != 1 || talk[0].Author != "merger" {
		t.Errorf("ConversationIn = %+v, %v; want the merger's message", talk, err)
	}
	if _, err := os.Stat(filepath.Join(RebasePath(root, rebaseStoryID), ConversationsDir, "two.txt", "2.jsonl")); err != nil {
		t.Errorf("the conversation is not kept in the merge's folder: %v", err)
	}
	all, pending, err := AllApproved(st)
	if err != nil || all || !reflect.DeepEqual(pending, []string{"two.txt"}) {
		t.Errorf("AllApproved = %v, %v, %v; want two.txt pending", all, pending, err)
	}
	if _, err := StageRebase(noGit{t}, root, rebaseStoryID); err == nil || !strings.Contains(err.Error(), "two.txt") {
		t.Errorf("StageRebase while a file is pending: %v, want a refusal naming two.txt", err)
	}
	// the operator restores the story's closing: the last block is settled
	d, err := RestoreIn(st, "two.txt", 2, "operator", rebaseNow)
	if err != nil {
		t.Fatal(err)
	}
	if d.Decision != DecisionRestored {
		t.Errorf("RestoreIn = %+v", *d)
	}
	if got := sessionRead(t, m.Worktree, "two.txt"); !strings.Contains(got, "the story rewrote the closing differently") {
		t.Errorf("the file after the restore:\n%s", got)
	}
	if f := rebaseFile(t, root); f.Status != StatusApproved || f.ApprovedBy != "operator" {
		t.Errorf("once no block is open the file is %+v, want approved by the operator", f)
	}
}

// stopRunner is a scripted git for a rebase stopped in a worktree: it
// answers the rebase's state folder, REBASE_HEAD, the unmerged paths, and
// writes each stage's copy as git checkout-index does, and records the paths
// git add is given.
type stopRunner struct {
	t        *testing.T
	state    string                    // the rebase's state folder
	replayed string                    // REBASE_HEAD
	stages   map[int]map[string]string // per stage, each unmerged path's text
	added    [][]string                // the paths of each git add
}

func (r *stopRunner) Run(dir, name string, args ...string) (string, error) {
	switch {
	case name != "git":
	case len(args) == 3 && args[0] == "rev-parse" && args[1] == "--git-path":
		if args[2] == "rebase-merge" {
			return r.state, nil
		}
		return filepath.Join(dir, "absent-"+args[2]), nil
	case args[0] == "rev-parse" && args[len(args)-1] == "REBASE_HEAD":
		return r.replayed, nil
	case args[0] == "ls-files":
		var out strings.Builder
		for n := 1; n <= 3; n++ {
			for p := range r.stages[n] {
				fmt.Fprintf(&out, "100644 %040d %d\t%s\x00", n, n, p)
			}
		}
		return strings.TrimSpace(out.String()), nil
	case args[0] == "checkout-index":
		var n int
		var prefix string
		for i, a := range args {
			switch {
			case strings.HasPrefix(a, "--stage="):
				n, _ = strconv.Atoi(strings.TrimPrefix(a, "--stage="))
			case strings.HasPrefix(a, "--prefix="):
				prefix = strings.TrimPrefix(a, "--prefix=")
			case a == "--":
				for _, p := range args[i+1:] {
					sessionWrite(r.t, prefix, p, r.stages[n][p])
				}
				return "", nil
			}
		}
	case args[0] == "add":
		r.added = append(r.added, args[3:])
		return "", nil
	}
	r.t.Fatalf("unexpected %s %v in %s", name, args, dir)
	return "", nil
}

func (r *stopRunner) RunInput(dir, name, _ string, args ...string) (string, error) {
	return r.Run(dir, name, args...)
}

func (*stopRunner) LookPath(name string) (string, error) { return name, nil }

// stopFixture answers a main checkout with S-0001's worktree, whose rebase
// onto main's commit abc stopped replaying def on two.txt, and a scripted
// git for it.
func stopFixture(t *testing.T) (string, string, *stopRunner) {
	t.Helper()
	root := t.TempDir()
	wt := filepath.Join(root, ".flai-cache", "worktrees", rebaseStoryID)
	state := filepath.Join(t.TempDir(), "rebase-merge")
	sessionWrite(t, state, "head-name", "refs/heads/story/"+rebaseStoryID+"\n")
	sessionWrite(t, state, "onto", "abc\n")
	sessionWrite(t, wt, "two.txt", "<<<<<<< HEAD\ngit's conflict markers\n=======\n>>>>>>> def\n")
	r := &stopRunner{t: t, state: state, replayed: "def", stages: map[int]map[string]string{
		1: {"two.txt": rebaseBase},
		2: {"two.txt": rebaseMain},
		3: {"two.txt": rebaseStory},
	}}
	return root, wt, r
}

func TestRecordRebaseKeepsTheThreeCopiesAndWritesTheMerge(t *testing.T) {
	root, wt, r := stopFixture(t)
	m, err := RecordRebase(RebaseOptions{Runner: r, Root: root, Story: rebaseStoryID, Worktree: wt, By: "agent-S-0001", Now: rebaseNow})
	if err != nil {
		t.Fatal(err)
	}
	want := &RebaseMerge{Story: rebaseStoryID, Worktree: wt, Branch: "story/" + rebaseStoryID, Main: "abc", Replayed: "def", Round: 1, StartedBy: "agent-S-0001", StartedAt: rebaseAt, StoppedAt: rebaseAt,
		Files: []File{{Path: "two.txt", Class: Conflict, Status: StatusPending, HasBase: true}}}
	if !reflect.DeepEqual(m, want) {
		t.Errorf("RecordRebase = %+v, want %+v", m, want)
	}
	dir := RebasePath(root, rebaseStoryID)
	for folder, text := range map[string]string{BaseDir: rebaseBase, MainDir: rebaseMain, StoryDir: rebaseStory} {
		if got := sessionRead(t, dir, folder+"/two.txt"); got != text {
			t.Errorf("the %s copy = %q, want %q", folder, got, text)
		}
	}
	merged := string(MergeFile([]byte(rebaseBase), true, []byte(rebaseMain), []byte(rebaseStory)).Text)
	if got := sessionRead(t, wt, "two.txt"); got != merged || strings.Contains(got, "<<<<<<<") {
		t.Errorf("the worktree's file = %q, want the three-way merge %q", got, merged)
	}
	fb, err := StartBlocksIn(RebaseStore(root, rebaseStoryID), "two.txt")
	if err != nil || len(fb.Blocks) != 2 {
		t.Fatalf("StartBlocksIn = %+v, %v; want two blocks", fb, err)
	}
	again, err := RecordRebase(RebaseOptions{Runner: r, Root: root, Story: rebaseStoryID, Worktree: wt, By: "someone else", Now: rebaseNow.Add(time.Hour)})
	if err != nil || !reflect.DeepEqual(again, want) {
		t.Errorf("recording the same stop again = %+v, %v; want it unchanged", again, err)
	}
}

func TestRecordRebaseApprovesAFileTheMergeSettlesWhole(t *testing.T) {
	root, wt, r := stopFixture(t)
	// main rewrote the opening, the story the closing: no section both changed
	r.stages[2]["two.txt"] = strings.Replace(rebaseBase, "the first line of the shared file", "main rewrote the opening of the file", 1)
	r.stages[3]["two.txt"] = strings.Replace(rebaseBase, "the fifth line of the shared file", "the story rewrote the closing differently", 1)
	m, err := RecordRebase(RebaseOptions{Runner: r, Root: root, Story: rebaseStoryID, Worktree: wt, By: "agent-S-0001", Now: rebaseNow})
	if err != nil {
		t.Fatal(err)
	}
	if f := m.Files[0]; f.Status != StatusApproved || f.ApprovedBy != "agent-S-0001" {
		t.Errorf("a file the merge settles whole = %+v, want approved at once", f)
	}
	staged, err := StageRebase(r, root, rebaseStoryID)
	if err != nil || !reflect.DeepEqual(staged, []string{"two.txt"}) || !reflect.DeepEqual(r.added, [][]string{{"two.txt"}}) {
		t.Errorf("StageRebase = %v, %v, git add %v; want two.txt staged", staged, err, r.added)
	}
}

func TestASecondStopOfTheRebaseOpensANewRound(t *testing.T) {
	root, wt, r := stopFixture(t)
	o := RebaseOptions{Runner: r, Root: root, Story: rebaseStoryID, Worktree: wt, By: "agent-S-0001", Now: rebaseNow}
	if _, err := RecordRebase(o); err != nil {
		t.Fatal(err)
	}
	st := RebaseStore(root, rebaseStoryID)
	if _, err := SayIn(st, "two.txt", 1, "a word on round one", "operator", rebaseNow); err != nil {
		t.Fatal(err)
	}
	if _, err := ResolveIn(st, "two.txt", 1, "merged in round one", false, "merger", rebaseNow); err != nil {
		t.Fatal(err)
	}
	r.replayed = "fed"
	r.stages = map[int]map[string]string{2: {"later.txt": "main's later file\n"}, 3: {"later.txt": "the story's later file\n"}}
	o.Now = rebaseNow.Add(time.Hour)
	m, err := RecordRebase(o)
	if err != nil {
		t.Fatal(err)
	}
	if m.Round != 2 || m.Replayed != "fed" || m.StartedAt != rebaseAt || m.StoppedAt != "2026-12-22T15:00:00Z" || len(m.Decisions) != 0 {
		t.Errorf("the second stop = %+v, want round 2 of the same merge with no decisions", m)
	}
	if len(m.Files) != 1 || m.Files[0].Path != "later.txt" || m.Files[0].HasBase {
		t.Errorf("the second stop's files = %+v, want later.txt with no base", m.Files)
	}
	if len(m.Rounds) != 1 || m.Rounds[0].Round != 1 || m.Rounds[0].Replayed != "def" || m.Rounds[0].Files[0].Path != "two.txt" || len(m.Rounds[0].Decisions) != 1 {
		t.Errorf("the earlier rounds = %+v, want round 1 with its file and decision", m.Rounds)
	}
	dir := RebasePath(root, rebaseStoryID)
	if got := sessionRead(t, dir, "rounds/1/main/two.txt"); got != rebaseMain {
		t.Errorf("round 1's main copy = %q", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "rounds", "1", ConversationsDir, "two.txt", "1.jsonl")); err != nil {
		t.Errorf("round 1's conversation is not kept: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, BaseDir)); !os.IsNotExist(err) {
		t.Errorf("round 2 has a base folder though no path has a base: %v", err)
	}
	if got := sessionRead(t, dir, "story/later.txt"); got != "the story's later file\n" {
		t.Errorf("round 2's story copy = %q", got)
	}
	to, err := FinishRebase(root, rebaseStoryID, RebaseCompleted, o.Now)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(root, ".flai-cache", "merge", FinishedDir, rebaseStoryID, "20261222T150000Z"); to != want {
		t.Errorf("FinishRebase moved the merge to %s, want %s", to, want)
	}
	if got := sessionRead(t, to, SessionFile); !strings.Contains(got, `"outcome": "completed"`) {
		t.Errorf("the finished merge does not record its outcome:\n%s", got)
	}
	if _, err := LoadRebase(root, rebaseStoryID); !errors.Is(err, ErrNoRebaseMerge) {
		t.Errorf("LoadRebase after the finish: %v, want ErrNoRebaseMerge", err)
	}
	if ms, err := RebaseMerges(root); err != nil || len(ms) != 0 {
		t.Errorf("RebaseMerges after the finish = %v, %v; want none", ms, err)
	}
}

// ADR-0428 §2: a merge whose stop went to the story's agent, the rebase
// still waiting, is finished as superseded, not as aborted; an outcome that
// is none of the three is refused and leaves the merge open.
func TestMergeStallEndsARebaseMergeAsSuperseded(t *testing.T) {
	root, wt, r := stopFixture(t)
	if _, err := RecordRebase(RebaseOptions{Runner: r, Root: root, Story: rebaseStoryID, Worktree: wt, By: "flai", Now: rebaseNow}); err != nil {
		t.Fatal(err)
	}
	if _, err := FinishRebase(root, rebaseStoryID, "handed over", rebaseNow); err == nil || !strings.Contains(err.Error(), `"handed over" is none of completed, aborted, and superseded`) {
		t.Errorf("FinishRebase with an unknown outcome: %v", err)
	}
	if _, err := LoadRebase(root, rebaseStoryID); err != nil {
		t.Errorf("the refused finish closed the merge: %v", err)
	}
	to, err := FinishRebase(root, rebaseStoryID, RebaseSuperseded, rebaseNow)
	if err != nil {
		t.Fatal(err)
	}
	if got := sessionRead(t, to, SessionFile); !strings.Contains(got, `"outcome": "superseded"`) {
		t.Errorf("the finished merge does not record its outcome:\n%s", got)
	}
}

func TestRecordRebaseRefusesWritingNothing(t *testing.T) {
	root, wt, r := stopFixture(t)
	r.state = filepath.Join(t.TempDir(), "absent")
	if _, err := RecordRebase(RebaseOptions{Runner: r, Root: root, Story: rebaseStoryID, Worktree: wt}); err == nil || !strings.Contains(err.Error(), "no rebase waits") {
		t.Errorf("RecordRebase with no rebase waiting: %v", err)
	}
	_, wt, r = stopFixture(t)
	r.stages = map[int]map[string]string{}
	if _, err := RecordRebase(RebaseOptions{Runner: r, Root: root, Story: rebaseStoryID, Worktree: wt}); err == nil || !strings.Contains(err.Error(), "no path unmerged") {
		t.Errorf("RecordRebase with nothing unmerged: %v", err)
	}
	_, wt, r = stopFixture(t)
	if _, err := RecordRebase(RebaseOptions{Runner: r, Root: root, Story: "../S-0001", Worktree: wt}); err == nil || !strings.Contains(err.Error(), "not a story's ID") {
		t.Errorf("RecordRebase of a malformed story: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".flai-cache", "merge")); !os.IsNotExist(err) {
		t.Errorf("a refused record wrote %s: %v", filepath.Join(root, ".flai-cache", "merge"), err)
	}
}

// rebaseGit runs real git in dir, failing t on an error.
func rebaseGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := execx.System{}.Run(dir, "git", args...)
	if err != nil {
		t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
	}
	return out
}

func TestAStoppedRebaseIsMergedStagedAndContinuedRoundByRound(t *testing.T) {
	if testing.Short() {
		t.Skip("integration: needs real git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	gittest.Identity(t, "Tester", "tester@example.com")
	r := execx.System{}
	root := t.TempDir()
	branch := "story/" + rebaseStoryID
	base := "the first line of the file\nthe second line of the file\nthe third line of the file\nthe fourth line of the file\nthe fifth line of the file\nthe sixth line of the file\n"
	line := func(text, from, to string) string { return strings.Replace(text, from, to, 1) }
	rebaseGit(t, root, "init", "-q", "-b", "main")
	sessionWrite(t, root, ".gitignore", ".flai-cache/\n")
	sessionWrite(t, root, "f.txt", base)
	rebaseGit(t, root, "add", "-A")
	rebaseGit(t, root, "commit", "-q", "-m", "base")
	rebaseGit(t, root, "branch", branch)
	mainText := line(line(base, "the first line of the file", "main rewrote the first line"), "the fifth line of the file", "main rewrote the fifth line")
	sessionWrite(t, root, "f.txt", mainText)
	rebaseGit(t, root, "commit", "-q", "-am", "main")
	wt := filepath.Join(root, ".flai-cache", "worktrees", rebaseStoryID)
	rebaseGit(t, root, "worktree", "add", "-q", wt, branch)
	first := line(base, "the first line of the file", "the story rewrote the first line")
	sessionWrite(t, wt, "f.txt", first)
	rebaseGit(t, wt, "commit", "-q", "-am", "story one")
	second := line(first, "the fifth line of the file", "the story rewrote the fifth line")
	sessionWrite(t, wt, "f.txt", second)
	rebaseGit(t, wt, "commit", "-q", "-am", "story two")
	if _, err := r.Run(wt, "git", "-c", "core.editor=true", "rebase", "main"); err == nil || !storygit.RebaseInProgress(r, wt) {
		t.Fatalf("the rebase did not stop: %v", err)
	}

	o := RebaseOptions{Runner: r, Root: root, Story: rebaseStoryID, Worktree: wt, By: "agent-S-0001", Now: rebaseNow}
	m, err := RecordRebase(o)
	if err != nil {
		t.Fatal(err)
	}
	head := strings.TrimSpace(rebaseGit(t, root, "rev-parse", "main"))
	if m.Round != 1 || m.Branch != branch || m.Main != head || len(m.Files) != 1 || m.Files[0].Path != "f.txt" || !m.Files[0].HasBase {
		t.Fatalf("the first stop = %+v, want round 1 on f.txt onto %s", m, head)
	}
	dir := RebasePath(root, rebaseStoryID)
	for folder, text := range map[string]string{BaseDir: base, MainDir: mainText, StoryDir: first} {
		if got := sessionRead(t, dir, folder+"/f.txt"); got != text {
			t.Errorf("round 1's %s copy = %q, want %q", folder, got, text)
		}
	}
	st := RebaseStore(root, rebaseStoryID)
	fb, err := StartBlocksIn(st, "f.txt")
	if err != nil || len(fb.Blocks) != 1 || fb.Blocks[0].Kind != ClassConflict {
		t.Fatalf("round 1's blocks = %+v, %v; want one conflict", fb, err)
	}
	// the merger rewrites the section and resolves it: the file is approved
	resolved := line(mainText, "main rewrote the first line", "main and the story rewrote the first line")
	sessionWrite(t, wt, "f.txt", resolved)
	if _, err := ResolveIn(st, "f.txt", 1, "kept both", false, "merger", rebaseNow); err != nil {
		t.Fatal(err)
	}
	if staged, err := StageRebase(r, root, rebaseStoryID); err != nil || !reflect.DeepEqual(staged, []string{"f.txt"}) {
		t.Fatalf("StageRebase = %v, %v", staged, err)
	}
	if left, err := storygit.ResolvedStop(r, wt, branch); err != nil || len(left) != 0 {
		t.Fatalf("after staging, the stop still waits on %v, %v", left, err)
	}
	if err := storygit.ContinueRebase(r, wt); err == nil {
		t.Fatal("the rebase did not stop on the story's second commit")
	}

	o.Now = rebaseNow.Add(time.Hour)
	if m, err = RecordRebase(o); err != nil {
		t.Fatal(err)
	}
	if m.Round != 2 || len(m.Rounds) != 1 || m.Files[0].Status != StatusPending {
		t.Fatalf("the second stop = %+v, want round 2 with f.txt pending", m)
	}
	if got := sessionRead(t, dir, MainDir+"/f.txt"); got != resolved {
		t.Errorf("round 2's main copy = %q, want round 1's resolution %q", got, resolved)
	}
	if _, err := ResolveIn(st, "f.txt", 1, "which fifth line holds is the operator's", true, "merger", o.Now); err != nil {
		t.Fatal(err)
	}
	if _, err := StageRebase(r, root, rebaseStoryID); err == nil {
		t.Fatal("StageRebase staged a file whose block is open")
	}
	final := line(resolved, "main rewrote the fifth line", "main and the story rewrote the fifth line")
	sessionWrite(t, wt, "f.txt", final)
	if _, err := ResolveIn(st, "f.txt", 1, "kept both", false, "merger", o.Now); err != nil {
		t.Fatal(err)
	}
	if _, err := StageRebase(r, root, rebaseStoryID); err != nil {
		t.Fatal(err)
	}
	if err := storygit.ContinueRebase(r, wt); err != nil || storygit.RebaseInProgress(r, wt) {
		t.Fatalf("the rebase did not complete: %v", err)
	}
	if got := rebaseGit(t, wt, "show", "HEAD:f.txt"); got != strings.TrimSpace(final) {
		t.Errorf("the story's head holds %q, want %q", got, final)
	}
	if _, err := FinishRebase(root, rebaseStoryID, RebaseCompleted, o.Now); err != nil {
		t.Fatal(err)
	}
}
