package upgrade

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// The base, template, and project text of dropped.txt: the template changes
// its last line, and the project adds a line after its second, apart from
// that change, which the file as Start left it drops.
const (
	droppedBase     = "alpha line one\nbeta line two\ngamma line three\ndelta line four\nepsilon line five\n"
	droppedTemplate = "alpha line one\nbeta line two\ngamma line three\ndelta line four\nepsilon line five v2\n"
	droppedProject  = "alpha line one\nbeta line two\nthe project's own added line\ngamma line three\ndelta line four\nepsilon line five\n"
)

// droppedSession saves, in a new main checkout, a session as start leaves it
// for dropped.txt, with its base, whose worktree file holds the template's
// text, and answers the root and the session.
func droppedSession(t *testing.T) (string, *Session) {
	t.Helper()
	root := t.TempDir()
	wt := WorktreePath(root)
	sessionWrite(t, wt, "dropped.txt", droppedTemplate)
	sessionWrite(t, StatePath(root), "base/dropped.txt", droppedBase)
	sessionWrite(t, StatePath(root), "template/dropped.txt", droppedTemplate)
	sessionWrite(t, StatePath(root), "project/dropped.txt", droppedProject)
	s := &Session{To: "2.0.0", Branch: BranchName("2.0.0"), Worktree: wt, StartCommit: "abc"}
	s.Files = []File{{Path: "dropped.txt", Class: Conflict, Status: StatusPending, HasBase: true}}
	if err := Save(root, s); err != nil {
		t.Fatal(err)
	}
	return root, s
}

func TestRestoreOfAConflictPutsTheProjectsLinesBackAndSettlesThem(t *testing.T) {
	root, s := resolveSession(t)
	if _, err := Approve(root, []string{"conflicts.txt"}, "operator", approveNow); err != nil {
		t.Fatal(err)
	}
	d, err := Restore(root, "./conflicts.txt", 1, "operator", approveNow)
	if err != nil {
		t.Fatal(err)
	}
	want := Decision{Path: "conflicts.txt", Block: 1, Kind: ClassConflict, Decision: DecisionRestored, Note: "restored by operator", By: "operator", At: approveAt}
	want.Hash = d.Hash
	if *d != want || d.Hash == "" {
		t.Errorf("Restore = %+v, want %+v", *d, want)
	}
	disk := "edited by the project at first\nthe shared middle of the file\nlast template line here\n"
	if got := sessionRead(t, s.Worktree, "conflicts.txt"); got != disk {
		t.Errorf("the file after Restore:\n%s\nwant\n%s", got, disk)
	}
	back, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if f := back.File("conflicts.txt"); f.Status != StatusPending || f.ApprovedHash != "" {
		t.Errorf("the approved file Restore changed is %+v, want pending", f)
	}
	if got := back.Decision("conflicts.txt", 1); got == nil || *got != want {
		t.Errorf("the session records %+v", got)
	}

	fb := resolveBlocks(t, root, "conflicts.txt")
	if fb.Blocks[0].Decision != DecisionRestored || fb.Blocks[1].Decision != DecisionOpen {
		t.Errorf("blocks after Restore: %+v", fb.Blocks)
	}
	if !reflect.DeepEqual(fb.Counts, map[string]int{ClassSettled: 2, ClassTemplate: 1, ClassConflict: 1}) {
		t.Errorf("the lines on disk count %v, want the restored line and the template's dropped one settled: %+v", fb.Counts, fb.Lines)
	}
	if !reflect.DeepEqual(fb.BlockCounts, map[string]int{DecisionOpen: 1, DecisionMerged: 0, DecisionRestored: 1}) {
		t.Errorf("block counts %v", fb.BlockCounts)
	}

	// restoring again finds the project's lines in place and writes nothing more
	if _, err := Restore(root, "conflicts.txt", 1, "operator", approveNow); err != nil {
		t.Fatal(err)
	}
	if got := sessionRead(t, s.Worktree, "conflicts.txt"); got != disk {
		t.Errorf("the file after a second Restore:\n%s", got)
	}
}

func TestRestoreOfAProjectDroppedBlockInsertsItsLinesWhereTheFileNowHasItsPlace(t *testing.T) {
	root, s := droppedSession(t)
	fb := resolveBlocks(t, root, "dropped.txt")
	if len(fb.Blocks) != 1 || fb.Blocks[0].Kind != ClassProjectDropped || fb.Blocks[0].After != 2 {
		t.Fatalf("blocks as Start left dropped.txt: %+v, want one project-dropped after line 2", fb.Blocks)
	}
	// the merger writes a line at the top: the block's place moves down one
	sessionWrite(t, s.Worktree, "dropped.txt", "a header the merger wrote\n"+droppedTemplate)
	if _, err := Restore(root, "dropped.txt", 1, "operator", approveNow); err != nil {
		t.Fatal(err)
	}
	want := "a header the merger wrote\nalpha line one\nbeta line two\nthe project's own added line\ngamma line three\ndelta line four\nepsilon line five v2\n"
	if got := sessionRead(t, s.Worktree, "dropped.txt"); got != want {
		t.Errorf("the file after Restore:\n%s\nwant\n%s", got, want)
	}
	fb = resolveBlocks(t, root, "dropped.txt")
	if fb.Blocks[0].Decision != DecisionRestored {
		t.Errorf("block 1 after Restore: %+v", fb.Blocks[0])
	}
	if !reflect.DeepEqual(fb.Counts, map[string]int{ClassProject: 1, ClassTemplate: 5, ClassSettled: 1}) {
		t.Errorf("the lines on disk count %v, want the restored line settled: %+v", fb.Counts, fb.Lines)
	}
	if l := fb.Lines[3]; l.Number != 4 || l.Class != ClassSettled {
		t.Errorf("the restored line is %+v, want line 4 settled", l)
	}
}

// Start's text is the template's, which holds every template line, so a
// block of the file as Start left it is never template-dropped; restored
// still writes a template-dropped block's template lines.
func TestRestoredWritesATemplateDroppedBlocksTemplateLines(t *testing.T) {
	text := []byte("one line\r\ntwo line\r\n")
	start := Classify(nil, false, text, text, text)
	b := Block{ID: 9, Kind: ClassTemplateDropped, After: 1, Template: []string{"the template's line"}, Project: []string{}}
	out, changed := restored(start, text, b)
	if want := "one line\r\nthe template's line\r\ntwo line\r\n"; !changed || string(out) != want {
		t.Errorf("restored = %q, %v; want %q", out, changed, want)
	}
	if _, changed := restored(start, out, b); changed {
		t.Error("restored wrote the block again where the file holds it")
	}
}

func TestApproveBlockKeepsTheDiskAndSettlesTheBlocksLines(t *testing.T) {
	root, s := resolveSession(t)
	if _, err := Approve(root, []string{"conflicts.txt"}, "operator", approveNow); err != nil {
		t.Fatal(err)
	}
	before := sessionRead(t, s.Worktree, "conflicts.txt")
	d, err := ApproveBlock(root, "conflicts.txt", 2, "operator", approveNow)
	if err != nil {
		t.Fatal(err)
	}
	if d.Decision != DecisionApproved || d.Block != 2 || d.Kind != ClassConflict || d.Note != "approved as it is on disk by operator" || d.By != "operator" || d.At != approveAt {
		t.Errorf("ApproveBlock = %+v", d)
	}
	if after := sessionRead(t, s.Worktree, "conflicts.txt"); after != before {
		t.Errorf("ApproveBlock changed the file:\n%s", after)
	}
	fb := resolveBlocks(t, root, "conflicts.txt")
	if fb.Status != StatusApproved || fb.Blocks[1].Decision != DecisionApproved || fb.Blocks[0].Decision != DecisionOpen {
		t.Errorf("after ApproveBlock: %+v, blocks %+v", fb.FileStatus, fb.Blocks)
	}
	if !reflect.DeepEqual(fb.Counts, map[string]int{ClassConflict: 1, ClassTemplate: 1, ClassSettled: 1}) {
		t.Errorf("the lines on disk count %v, want block 2's template line settled: %+v", fb.Counts, fb.Lines)
	}
	if !reflect.DeepEqual(fb.BlockCounts, map[string]int{DecisionOpen: 1, DecisionMerged: 0, DecisionApproved: 1}) {
		t.Errorf("block counts %v", fb.BlockCounts)
	}
}

func TestResolvedMergedLinesCountAsSettled(t *testing.T) {
	root, s := resolveSession(t)
	if _, err := Resolve(root, "conflicts.txt", 1, "kept the project's first line", false, "merger", approveNow); err != nil {
		t.Fatal(err)
	}
	sessionWrite(t, s.Worktree, "conflicts.txt", "edited by the project at first\nthe shared middle of the file\nlast template line here\n")
	fb := resolveBlocks(t, root, "conflicts.txt")
	if !reflect.DeepEqual(fb.Counts, map[string]int{ClassSettled: 2, ClassTemplate: 1, ClassConflict: 1}) {
		t.Errorf("the lines on disk count %v, want the merged block's lines settled: %+v", fb.Counts, fb.Lines)
	}
	if l := fb.Lines[0]; l.Class != ClassSettled {
		t.Errorf("the merger's line is %+v, want it settled", l)
	}
}

func TestSayAddsToABlocksConversationAndStartBlocksAnswersIt(t *testing.T) {
	root, _ := resolveSession(t)
	session := resolveRaw(t, root)
	if _, err := Say(root, "conflicts.txt", 1, "  why was the first line changed?\n", "operator", approveNow); err != nil {
		t.Fatal(err)
	}
	m, err := Say(root, "conflicts.txt", 1, "the template renamed it", "merger", approveNow.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if *m != (Message{Author: "merger", At: "2026-12-19T11:01:00Z", Text: "the template renamed it"}) {
		t.Errorf("Say = %+v", m)
	}
	want := []Message{
		{Author: "operator", At: approveAt, Text: "why was the first line changed?"},
		{Author: "merger", At: "2026-12-19T11:01:00Z", Text: "the template renamed it"},
	}
	got, err := Conversation(root, "conflicts.txt", 1)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Conversation = %+v, %v; want %+v", got, err, want)
	}
	fb := resolveBlocks(t, root, "conflicts.txt")
	if !reflect.DeepEqual(fb.Blocks[0].Conversation, want) || fb.Blocks[0].Decision != DecisionOpen {
		t.Errorf("block 1: %+v", fb.Blocks[0])
	}
	if c := fb.Blocks[1].Conversation; c == nil || len(c) != 0 {
		t.Errorf("block 2's conversation is %#v, want an empty one", c)
	}
	if after := resolveRaw(t, root); after != session {
		t.Errorf("Say wrote the session:\n%s", after)
	}
	if got, err := Conversation(root, "conflicts.txt", 2); err != nil || got == nil || len(got) != 0 {
		t.Errorf("Conversation of a block no one spoke of = %#v, %v", got, err)
	}
	if _, err := Conversation(root, "../conflicts.txt", 1); err == nil {
		t.Error("Conversation of a path that leaves the project gave no error")
	}
}

func TestSayRefusesWritingNothing(t *testing.T) {
	root, _ := resolveSession(t)
	for _, c := range []struct {
		name, path string
		n          int
		text, want string
	}{
		{"empty text", "conflicts.txt", 1, " \n", "the text is empty"},
		{"a block past the last", "conflicts.txt", 3, "text", "the file has blocks 1 to 2"},
		{"a file with no blocks", "new.txt", 1, "text", "so there is none to talk about"},
		{"a path the session lacks", "other.txt", 1, "text", "flai upgrade status lists the files"},
		{"an absolute path", "/conflicts.txt", 1, "text", "the path is absolute"},
	} {
		m, err := Say(root, c.path, c.n, c.text, "operator", approveNow)
		if err == nil || m != nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %+v, %v; want a refusal saying %q", c.name, m, err, c.want)
		}
	}
	if _, err := os.Stat(filepath.Join(StatePath(root), ConversationsDir)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a refused Say wrote a conversation: %v", err)
	}
	if _, err := Say(t.TempDir(), "conflicts.txt", 1, "text", "operator", approveNow); !errors.Is(err, ErrNoSession) {
		t.Errorf("Say with no session: %v, want ErrNoSession", err)
	}
}

func TestRestoreAndApproveBlockRefuseWritingNothing(t *testing.T) {
	root, s := resolveSession(t)
	session, disk := resolveRaw(t, root), sessionRead(t, s.Worktree, "conflicts.txt")
	for _, c := range []struct {
		name, path string
		n          int
		want       string
	}{
		{"a block past the last", "conflicts.txt", 3, "the file has blocks 1 to 2"},
		{"a path the session lacks", "other.txt", 1, "flai upgrade status lists the files"},
		{"an absolute path", "/conflicts.txt", 1, "the path is absolute"},
	} {
		if d, err := Restore(root, c.path, c.n, "operator", approveNow); err == nil || d != nil || !strings.Contains(err.Error(), c.want) || !strings.HasPrefix(err.Error(), "restore ") {
			t.Errorf("Restore of %s: %+v, %v; want a refusal saying %q", c.name, d, err, c.want)
		}
		if d, err := ApproveBlock(root, c.path, c.n, "operator", approveNow); err == nil || d != nil || !strings.Contains(err.Error(), c.want) || !strings.HasPrefix(err.Error(), "approve ") {
			t.Errorf("ApproveBlock of %s: %+v, %v; want a refusal saying %q", c.name, d, err, c.want)
		}
	}
	if resolveRaw(t, root) != session || sessionRead(t, s.Worktree, "conflicts.txt") != disk {
		t.Error("a refusal wrote the session or the file")
	}
}
