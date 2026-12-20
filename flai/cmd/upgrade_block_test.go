package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/upgrade"
)

// plainOnDisk is plain.txt of dest's template upgrade worktree as it is on
// disk.
func plainOnDisk(t *testing.T, dest string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(upgrade.WorktreePath(dest), "plain.txt"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// plainBlocks is flai upgrade status plain.txt --json in dest.
func plainBlocks(t *testing.T, dest string) upgrade.FileBlocks {
	t.Helper()
	out, errOut, code := runIn(t, dest, "--json", "upgrade", "status", "plain.txt")
	var fb upgrade.FileBlocks
	if err := json.Unmarshal([]byte(out), &fb); code != 0 || err != nil {
		t.Fatalf("status plain.txt --json: %d %v %s\n%s", code, err, errOut, out)
	}
	return fb
}

// S-1021: flai upgrade block --restore puts the project's line of a conflict
// back in the worktree, and status shows the block restored and its lines
// settled, in text and JSON (ADR-0398 §5, §6).
func TestUpgradeBlockRestore(t *testing.T) {
	t.Parallel()
	dest := resolveProject(t)

	out, errOut, code := runIn(t, dest, "upgrade", "block", "plain.txt", "1", "--restore")
	if code != 0 || out != "plain.txt block 1 (conflict): restored: the project's lines are back in the worktree; it is settled\n" {
		t.Fatalf("upgrade block --restore: %d %s\n%s", code, errOut, out)
	}
	if got := plainOnDisk(t, dest); got != "edited by the project\nthe shared tail of the file\n" {
		t.Errorf("the worktree's plain.txt after --restore:\n%s", got)
	}

	fb := plainBlocks(t, dest)
	if len(fb.Blocks) != 1 || fb.Blocks[0].Decision != upgrade.DecisionRestored || fb.Blocks[0].By == "" || fb.Blocks[0].At != resolveAt {
		t.Errorf("status plain.txt --json blocks after --restore: %+v", fb.Blocks)
	}
	// the template's line the restore dropped, then the project's line put back, both settled
	if fb.BlockCounts[upgrade.DecisionRestored] != 1 || len(fb.Lines) != 3 || fb.Lines[0].Text != "verbatim v2" || fb.Lines[0].Class != upgrade.ClassSettled || fb.Lines[1].Text != "edited by the project" || fb.Lines[1].Class != upgrade.ClassSettled {
		t.Errorf("status plain.txt --json after --restore: %+v", fb)
	}

	out, errOut, code = runIn(t, dest, "upgrade", "status", "plain.txt")
	if code != 0 {
		t.Fatalf("upgrade status plain.txt: %d %s", code, errOut)
	}
	for _, want := range []string{
		"blocks 0 open, 0 merged, 1 restored, as flai upgrade start left the file\n",
		"\nblock 1: conflict, restored\n",
		"\nlines on disk: 1 template, 2 settled\n",
		lineRow(upgrade.Line{Number: 1, Text: "edited by the project", Class: upgrade.ClassSettled}) + "\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("status plain.txt after --restore lacks %q:\n%s", want, out)
		}
	}
	if out, _, _ := runIn(t, dest, "upgrade", "status"); !strings.Contains(out, "; blocks 0 open, 0 merged, 1 restored\n") {
		t.Errorf("status after --restore lacks the restored count:\n%s", out)
	}
}

// S-1021: flai upgrade block --approve leaves the file as it is on disk, and
// status shows the block approved and its lines settled; --json prints the
// decision (ADR-0398 §5, §6).
func TestUpgradeBlockApprove(t *testing.T) {
	t.Parallel()
	dest := resolveProject(t)
	before := plainOnDisk(t, dest)

	out, errOut, code := runIn(t, dest, "upgrade", "block", "plain.txt", "1", "--approve")
	if code != 0 || out != "plain.txt block 1 (conflict): approved as it is on disk; it is settled\n" {
		t.Fatalf("upgrade block --approve: %d %s\n%s", code, errOut, out)
	}
	if got := plainOnDisk(t, dest); got != before {
		t.Errorf("--approve changed the worktree's plain.txt:\n%s", got)
	}

	out, errOut, code = runIn(t, dest, "--json", "upgrade", "block", "./plain.txt", "1", "--approve")
	var d upgrade.Decision
	if err := json.Unmarshal([]byte(out), &d); code != 0 || err != nil {
		t.Fatalf("block --approve --json: %d %v %s\n%s", code, err, errOut, out)
	}
	if d.Path != "plain.txt" || d.Block != 1 || d.Kind != upgrade.ClassConflict || d.Decision != upgrade.DecisionApproved || d.By == "" || d.At != resolveAt || d.Hash == "" {
		t.Errorf("block --approve --json: %+v", d)
	}

	fb := plainBlocks(t, dest)
	if len(fb.Blocks) != 1 || fb.Blocks[0].Decision != upgrade.DecisionApproved || fb.BlockCounts[upgrade.DecisionApproved] != 1 {
		t.Errorf("status plain.txt --json after --approve: %+v", fb)
	}
	// the template's line in the block's place is settled, the tail stays the template's
	if len(fb.Lines) != 2 || fb.Lines[0].Text != "verbatim v2" || fb.Lines[0].Class != upgrade.ClassSettled || fb.Lines[1].Class != upgrade.ClassTemplate {
		t.Errorf("status plain.txt --json lines after --approve: %+v", fb.Lines)
	}
	out, _, _ = runIn(t, dest, "upgrade", "status", "plain.txt")
	for _, want := range []string{
		"blocks 0 open, 0 merged, 1 approved, as flai upgrade start left the file\n",
		"\nblock 1: conflict, approved\n",
		lineRow(upgrade.Line{Number: 1, Text: "verbatim v2", Class: upgrade.ClassSettled, Block: 1}) + "\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("status plain.txt after --approve lacks %q:\n%s", want, out)
		}
	}
}

// S-1021: flai upgrade block --say twice gives the block a conversation of
// two messages, oldest first, which --json and status <path> show, leaving
// the block's decision and the file as they are (ADR-0398 §6).
func TestUpgradeBlockSay(t *testing.T) {
	t.Parallel()
	dest := resolveProject(t)
	before := plainOnDisk(t, dest)

	out, errOut, code := runIn(t, dest, "--json", "upgrade", "block", "plain.txt", "1", "--say", "keep the project's first line")
	var first blockSaid
	if err := json.Unmarshal([]byte(out), &first); code != 0 || err != nil {
		t.Fatalf("block --say --json: %d %v %s\n%s", code, err, errOut, out)
	}
	by := first.Message.Author
	if by == "" || first.Path != "plain.txt" || first.Block != 1 || first.Message.Text != "keep the project's first line" || first.Message.At != resolveAt || len(first.Conversation) != 1 {
		t.Errorf("block --say --json: %+v", first)
	}

	out, errOut, code = runIn(t, dest, "upgrade", "block", "./plain.txt", "1", "--say", "  and the template's version  ")
	if code != 0 || out != "plain.txt block 1: added "+by+"'s message to its conversation, 2 messages now\n" {
		t.Fatalf("block --say: %d %s\n%s", code, errOut, out)
	}

	fb := plainBlocks(t, dest)
	talk := fb.Blocks[0].Conversation
	if len(talk) != 2 || talk[0].Text != "keep the project's first line" || talk[1].Text != "and the template's version" || fb.Blocks[0].Decision != upgrade.DecisionOpen {
		t.Errorf("status plain.txt --json after two --say: %+v", fb.Blocks)
	}
	if got := plainOnDisk(t, dest); got != before {
		t.Errorf("--say changed the worktree's plain.txt:\n%s", got)
	}

	out, _, _ = runIn(t, dest, "upgrade", "status", "plain.txt")
	want := "\n  conversation:\n    " + by + " at " + resolveAt + ": keep the project's first line\n    " + by + " at " + resolveAt + ": and the template's version\n"
	if !strings.Contains(out, want) {
		t.Errorf("status plain.txt after two --say lacks %q:\n%s", want, out)
	}
}

// S-1021: flai upgrade block refuses no action, two actions, empty --say
// text, a block that is not a number or the file does not have, and a path
// the session does not hold, writing nothing.
func TestUpgradeBlockRefusesWritingNothing(t *testing.T) {
	t.Parallel()
	dest := resolveProject(t)
	before, file := resolveSessionBytes(t, dest), plainOnDisk(t, dest)
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"plain.txt", "1"}, "no action given; give --restore"},
		{[]string{"plain.txt", "1", "--restore", "--approve"}, "--restore and --approve given together"},
		{[]string{"plain.txt", "1", "--approve", "--say", "hi"}, "--approve and --say given together"},
		{[]string{"plain.txt", "1", "--say", " "}, "the text is empty"},
		{[]string{"plain.txt", "one", "--restore"}, "the block is not a number from 1"},
		{[]string{"plain.txt", "2", "--restore"}, "the file has blocks 1 to 1"},
		{[]string{"plain.txt", "2", "--say", "hi"}, "the file has blocks 1 to 1"},
		{[]string{"other.txt", "1", "--approve"}, "flai upgrade status lists the files"},
	} {
		if _, errOut, code := runIn(t, dest, append([]string{"upgrade", "block"}, c.args...)...); code != 1 || !strings.Contains(errOut, c.want) {
			t.Errorf("block %v: %d %s; want a refusal saying %q", c.args, code, errOut, c.want)
		}
	}
	if after := resolveSessionBytes(t, dest); after != before {
		t.Errorf("a refused block action wrote the session:\n%s", after)
	}
	if got := plainOnDisk(t, dest); got != file {
		t.Errorf("a refused block action changed the worktree's plain.txt:\n%s", got)
	}
	if _, err := os.Stat(filepath.Join(upgrade.StatePath(dest), upgrade.ConversationsDir)); !os.IsNotExist(err) {
		t.Errorf("a refused --say wrote a conversation: %v", err)
	}
}
