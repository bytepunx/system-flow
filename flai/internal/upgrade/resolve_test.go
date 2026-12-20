package upgrade

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The template's and the project's text of conflicts.txt, which differ in
// its first and last lines around a line both hold: two conflicts, with no
// base.
const (
	resolveTemplate = "verbatim v2 of the first line\nthe shared middle of the file\nlast template line here\n"
	resolveProject  = "edited by the project at first\nthe shared middle of the file\nlast project line here\n"
)

// resolveSession saves, in a new main checkout, a session as start leaves it
// for conflicts.txt, a conflict whose worktree file holds the template's
// text, and new.txt, an added file, and answers the root and the session.
func resolveSession(t *testing.T) (string, *Session) {
	t.Helper()
	root := t.TempDir()
	wt := WorktreePath(root)
	sessionWrite(t, wt, "conflicts.txt", resolveTemplate)
	sessionWrite(t, StatePath(root), "template/conflicts.txt", resolveTemplate)
	sessionWrite(t, StatePath(root), "project/conflicts.txt", resolveProject)
	sessionWrite(t, wt, "new.txt", "new\n")
	sessionWrite(t, StatePath(root), "template/new.txt", "new\n")
	s := &Session{To: "2.0.0", Branch: BranchName("2.0.0"), Worktree: wt, StartCommit: "abc"}
	s.Files = []File{
		{Path: "conflicts.txt", Class: Conflict, Status: StatusPending},
		{Path: "new.txt", Class: Add, Status: StatusPending},
	}
	if err := Save(root, s); err != nil {
		t.Fatal(err)
	}
	return root, s
}

// resolveBlocks is StartBlocks of path, failing t on an error.
func resolveBlocks(t *testing.T, root, path string) *FileBlocks {
	t.Helper()
	fb, err := StartBlocks(root, path)
	if err != nil {
		t.Fatal(err)
	}
	return fb
}

// resolveRaw reads the session file's bytes, for checking that a refusal
// wrote nothing.
func resolveRaw(t *testing.T, root string) string {
	t.Helper()
	return sessionRead(t, StatePath(root), SessionFile)
}

func TestStartBlocksAreTheFileAsStartLeftItEachOpen(t *testing.T) {
	root, _ := resolveSession(t)
	fb := resolveBlocks(t, root, "./conflicts.txt")
	if fb.Path != "conflicts.txt" || fb.Class != Conflict || fb.Status != StatusPending {
		t.Errorf("file: %+v", fb.FileStatus)
	}
	if len(fb.Blocks) != 2 {
		t.Fatalf("blocks: %+v, want the two conflicts", fb.Blocks)
	}
	for i, b := range fb.Blocks {
		if b.ID != i+1 || b.Kind != ClassConflict || b.Decision != DecisionOpen || b.Note != "" || b.Hash != BlockHash(b.Block) {
			t.Errorf("block %d: %+v", i+1, b)
		}
	}
	if got := strings.Join(fb.Blocks[0].Project, "\n"); got != "edited by the project at first" {
		t.Errorf("block 1's project side: %q", got)
	}
	if !reflect.DeepEqual(fb.BlockCounts, map[string]int{DecisionOpen: 2, DecisionMerged: 0}) {
		t.Errorf("block counts %v", fb.BlockCounts)
	}
	if len(fb.Stale) != 0 || len(fb.Lines) != 3 || fb.Lines[1].Class != ClassTemplate {
		t.Errorf("stale %+v, lines %+v", fb.Stale, fb.Lines)
	}
	if nw := resolveBlocks(t, root, "new.txt"); len(nw.Blocks) != 0 || !reflect.DeepEqual(nw.BlockCounts, map[string]int{DecisionOpen: 0, DecisionMerged: 0}) {
		t.Errorf("new.txt: %+v", nw)
	}
	if _, err := StartBlocks(root, "other.txt"); err == nil || !strings.Contains(err.Error(), "flai upgrade status lists") {
		t.Errorf("StartBlocks of a path the session lacks: %v", err)
	}
}

func TestResolveRecordsMergedWithItsNoteAndStatusShowsIt(t *testing.T) {
	root, s := resolveSession(t)
	d, err := Resolve(root, "conflicts.txt", 1, "  kept the project's first line over the template's  ", false, "merger", approveNow)
	if err != nil {
		t.Fatal(err)
	}
	want := Decision{Path: "conflicts.txt", Block: 1, Kind: ClassConflict, Decision: DecisionMerged, Note: "kept the project's first line over the template's", By: "merger", At: approveAt}
	want.Hash = d.Hash
	if *d != want || d.Hash == "" {
		t.Errorf("Resolve = %+v, want %+v", *d, want)
	}
	back, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if got := back.Decision("conflicts.txt", 1); got == nil || *got != want {
		t.Errorf("the session records %+v", got)
	}

	// the merger rewrites the file: the blocks on disk move, the start blocks do not
	sessionWrite(t, s.Worktree, "conflicts.txt", "edited by the project at first\nthe shared middle of the file\nlast template line here\n")
	fb := resolveBlocks(t, root, "conflicts.txt")
	if len(fb.Blocks) != 2 || fb.Blocks[0].Decision != DecisionMerged || fb.Blocks[0].Note != want.Note || fb.Blocks[0].By != "merger" || fb.Blocks[0].At != approveAt || fb.Blocks[0].Hash != d.Hash {
		t.Errorf("block 1 after its resolution: %+v", fb.Blocks)
	}
	if fb.Blocks[1].Decision != DecisionOpen {
		t.Errorf("block 2 is %s, want open", fb.Blocks[1].Decision)
	}
	for _, l := range fb.Lines {
		if l.Number == 1 && l.Class != ClassSettled {
			t.Errorf("the merger's line on disk is %+v, want a settled line of its merged block", l)
		}
	}
	if fb.Counts[ClassSettled] != 2 || fb.Counts[ClassProject] != 0 {
		t.Errorf("the lines on disk count %v, want the merger's line and the template line it replaced settled", fb.Counts)
	}

	st, err := StatusOf(root)
	if err != nil {
		t.Fatal(err)
	}
	if c := approveFile(t, st, "conflicts.txt"); !reflect.DeepEqual(c.BlockCounts, map[string]int{DecisionOpen: 1, DecisionMerged: 1}) {
		t.Errorf("conflicts.txt's block counts %v", c.BlockCounts)
	}
	if !reflect.DeepEqual(st.BlockCounts, map[string]int{DecisionOpen: 1, DecisionMerged: 1}) {
		t.Errorf("the session's block counts %v", st.BlockCounts)
	}
}

func TestResolveOpenKeepsTheBlockOpenWithItsNoteAndAgainReplaces(t *testing.T) {
	root, _ := resolveSession(t)
	if _, err := Resolve(root, "conflicts.txt", 2, "merged it", false, "merger", approveNow); err != nil {
		t.Fatal(err)
	}
	d, err := Resolve(root, "conflicts.txt", 2, "the two last lines say different things; the operator chooses", true, "merger", approveNow)
	if err != nil {
		t.Fatal(err)
	}
	if d.Decision != DecisionOpen || d.Block != 2 {
		t.Errorf("Resolve --open = %+v", d)
	}
	back, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(back.Decisions) != 1 || back.Decisions[0].Decision != DecisionOpen || back.Decisions[0].Note != d.Note {
		t.Errorf("resolving again did not replace the decision: %+v", back.Decisions)
	}
	fb := resolveBlocks(t, root, "conflicts.txt")
	if b := fb.Blocks[1]; b.Decision != DecisionOpen || b.Note != d.Note {
		t.Errorf("block 2 left open: %+v", b)
	}
	if !reflect.DeepEqual(fb.BlockCounts, map[string]int{DecisionOpen: 2, DecisionMerged: 0}) {
		t.Errorf("block counts %v", fb.BlockCounts)
	}
}

func TestResolveRefusesWritingNothing(t *testing.T) {
	root, _ := resolveSession(t)
	if _, err := Resolve(root, "conflicts.txt", 1, "first", false, "merger", approveNow); err != nil {
		t.Fatal(err)
	}
	before := resolveRaw(t, root)
	for _, c := range []struct {
		name, path string
		n          int
		note, want string
	}{
		{"a path the session lacks", "other.txt", 1, "note", "flai upgrade status lists the files"},
		{"an absolute path", "/conflicts.txt", 1, "note", "the path is absolute"},
		{"block 0", "conflicts.txt", 0, "note", "the file has blocks 1 to 2"},
		{"a block past the last", "conflicts.txt", 3, "note", "the file has blocks 1 to 2"},
		{"a file with no blocks", "new.txt", 1, "note", "the file has no blocks"},
		{"an empty note", "conflicts.txt", 1, " \n", "the note is empty"},
	} {
		d, err := Resolve(root, c.path, c.n, c.note, false, "merger", approveNow)
		if err == nil || d != nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %+v, %v; want a refusal saying %q", c.name, d, err, c.want)
		}
	}
	if after := resolveRaw(t, root); after != before {
		t.Errorf("a refusal wrote the session:\n%s", after)
	}
	if _, err := Resolve(t.TempDir(), "conflicts.txt", 1, "note", false, "merger", approveNow); !errors.Is(err, ErrNoSession) {
		t.Errorf("Resolve with no session: %v, want ErrNoSession", err)
	}
	if _, err := StartBlocks(t.TempDir(), "conflicts.txt"); !errors.Is(err, ErrNoSession) {
		t.Errorf("StartBlocks with no session: %v, want ErrNoSession", err)
	}
}

func TestAStaleDecisionIsReportedAndNotApplied(t *testing.T) {
	root, _ := resolveSession(t)
	if _, err := Resolve(root, "conflicts.txt", 1, "merged it", false, "merger", approveNow); err != nil {
		t.Fatal(err)
	}
	// the project copy changes under the session, so block 1 is no longer the one decided
	sessionWrite(t, StatePath(root), "project/conflicts.txt", "another project line in first place\nthe shared middle of the file\nlast project line here\n")
	s, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	s.Decide(Decision{Path: "conflicts.txt", Block: 7, Kind: ClassConflict, Hash: "x", Decision: DecisionMerged, Note: "gone", By: "merger", At: approveAt})
	if err := Save(root, s); err != nil {
		t.Fatal(err)
	}
	fb := resolveBlocks(t, root, "conflicts.txt")
	for _, b := range fb.Blocks {
		if b.Decision != DecisionOpen || b.Note != "" {
			t.Errorf("block %d took a decision that is not its own: %+v", b.ID, b)
		}
	}
	if len(fb.Stale) != 2 || fb.Stale[0].Block != 1 || fb.Stale[1].Block != 7 {
		t.Errorf("stale: %+v, want the decisions on blocks 1 and 7", fb.Stale)
	}
	st, err := StatusOf(root)
	if err != nil {
		t.Fatal(err)
	}
	if st.BlockCounts[DecisionMerged] != 0 || st.BlockCounts[DecisionOpen] != 2 {
		t.Errorf("status counts a stale decision: %v", st.BlockCounts)
	}
	// resolving the block again replaces its stale decision
	if _, err := Resolve(root, "conflicts.txt", 1, "merged it again", false, "merger", approveNow); err != nil {
		t.Fatal(err)
	}
	if fb := resolveBlocks(t, root, "conflicts.txt"); fb.Blocks[0].Decision != DecisionMerged || len(fb.Stale) != 1 {
		t.Errorf("after resolving again: %+v, stale %+v", fb.Blocks[0], fb.Stale)
	}
}

func TestUpdateWritesOnlyAChangeAndApproveKeepsTheDecisions(t *testing.T) {
	root, _ := resolveSession(t)
	p := filepath.Join(StatePath(root), SessionFile)
	info, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Update(root, refresh); err != nil {
		t.Fatal(err)
	}
	if again, err := os.Stat(p); err != nil || !again.ModTime().Equal(info.ModTime()) {
		t.Errorf("an Update with no change wrote the session: %v", err)
	}
	// an approval after a resolution keeps the decision
	if _, err := Resolve(root, "conflicts.txt", 1, "merged", false, "merger", approveNow); err != nil {
		t.Fatal(err)
	}
	if _, err := Approve(root, []string{"new.txt"}, "operator", approveNow); err != nil {
		t.Fatal(err)
	}
	back, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if back.Decision("conflicts.txt", 1) == nil || back.File("new.txt").Status != StatusApproved {
		t.Errorf("the session lost a writer's change: %+v", back)
	}
}
