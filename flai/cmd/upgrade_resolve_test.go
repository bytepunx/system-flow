package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/upgrade"
)

// resolveAt is the time runIn's commands record.
const resolveAt = "2026-09-15T21:00:00Z"

// resolveProject makes a project from the mini template, without git, and
// saves in it a session as flai upgrade start leaves it for plain.txt, a
// conflict whose worktree file holds the template's text: one conflict
// block. It answers the project.
func resolveProject(t *testing.T) string {
	t.Helper()
	_, dest := localUpgrade(t)
	wt := upgrade.WorktreePath(dest)
	tmpl := "verbatim v2\nthe shared tail of the file\n"
	writeFile(t, wt, "plain.txt", tmpl)
	writeFile(t, upgrade.StatePath(dest), "template/plain.txt", tmpl)
	writeFile(t, upgrade.StatePath(dest), "project/plain.txt", "edited by the project\nthe shared tail of the file\n")
	s := &upgrade.Session{From: "9.9.9", To: "10.0.0", Branch: upgrade.BranchName("10.0.0"), Worktree: wt, StartCommit: "abc"}
	s.Files = []upgrade.File{{Path: "plain.txt", Class: upgrade.Conflict, Status: upgrade.StatusPending}}
	if err := upgrade.Save(dest, s); err != nil {
		t.Fatal(err)
	}
	return dest
}

// resolveSessionBytes is the session file of dest as it is on disk.
func resolveSessionBytes(t *testing.T, dest string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(upgrade.StatePath(dest), upgrade.SessionFile))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// S-1018: flai upgrade resolve records a block merged with its note, and
// flai upgrade status and status <path> show the decision, in text
// (ADR-0398 §4, §5).
func TestUpgradeResolveRecordsAndStatusShowsIt(t *testing.T) {
	t.Parallel()
	dest := resolveProject(t)

	out, errOut, code := runIn(t, dest, "upgrade", "status", "plain.txt")
	if code != 0 {
		t.Fatalf("upgrade status plain.txt: %d %s", code, errOut)
	}
	for _, want := range []string{
		"plain.txt: conflict, pending, in the template upgrade from 9.9.9 to 10.0.0\n",
		"blocks 1 open, 0 merged, as flai upgrade start left the file\n",
		"\nblock 1: conflict, open\n  base: (none)\n  template:\n    verbatim v2\n  project:\n    edited by the project\n\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("status plain.txt before a resolution lacks %q:\n%s", want, out)
		}
	}

	out, errOut, code = runIn(t, dest, "upgrade", "resolve", "plain.txt", "1", "--note", "kept the project's first line")
	if code != 0 || out != "plain.txt block 1 (conflict): merged\n  note: kept the project's first line\n" {
		t.Fatalf("upgrade resolve: %d %s\n%s", code, errOut, out)
	}

	// the merger writes the project's line: the file's lines on disk change, block 1 stays
	writeFile(t, upgrade.WorktreePath(dest), "plain.txt", "edited by the project\nthe shared tail of the file\n")
	out, errOut, code = runIn(t, dest, "upgrade", "status", "plain.txt")
	if code != 0 {
		t.Fatalf("upgrade status plain.txt: %d %s", code, errOut)
	}
	for _, want := range []string{
		"blocks 0 open, 1 merged, as flai upgrade start left the file\n",
		"\nblock 1: conflict, merged\n  base: (none)\n  template:\n    verbatim v2\n  project:\n    edited by the project\n  note: kept the project's first line\n  by ",
		" at " + resolveAt + "\n",
		"\nlines on disk: 1 template, 1 project, 1 template-dropped\n",
		lineRow(upgrade.Line{Number: 1, Text: "edited by the project", Class: upgrade.ClassProject}) + "\n",
		lineRow(upgrade.Line{Number: 2, Text: "the shared tail of the file", Class: upgrade.ClassTemplate}) + "\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("status plain.txt after the resolution lacks %q:\n%s", want, out)
		}
	}

	out, errOut, code = runIn(t, dest, "upgrade", "status")
	if code != 0 {
		t.Fatalf("upgrade status: %d %s", code, errOut)
	}
	if !strings.Contains(out, ": 1 pending, 0 approved; blocks 0 open, 1 merged\n") || !strings.Contains(out, "  pending  conflict  plain.txt  1 template, 1 project, 1 template-dropped; blocks 0 open, 1 merged\n") {
		t.Errorf("status lacks the block counts:\n%s", out)
	}
}

// S-1018: flai upgrade resolve --open keeps the block open with its note,
// resolving again replaces the decision, and --json prints the decision,
// the file, and the session's counts (ADR-0398 §4, §5, §8).
func TestUpgradeResolveOpenAndJSON(t *testing.T) {
	t.Parallel()
	dest := resolveProject(t)
	if _, errOut, code := runIn(t, dest, "upgrade", "resolve", "plain.txt", "1", "--note", "merged"); code != 0 {
		t.Fatalf("upgrade resolve: %d %s", code, errOut)
	}

	out, errOut, code := runIn(t, dest, "--json", "upgrade", "resolve", "./plain.txt", "1", "--open", "--note", "the two first lines say different things")
	var d upgrade.Decision
	if err := json.Unmarshal([]byte(out), &d); code != 0 || err != nil {
		t.Fatalf("resolve --open --json: %d %v %s\n%s", code, err, errOut, out)
	}
	if d.Path != "plain.txt" || d.Block != 1 || d.Kind != upgrade.ClassConflict || d.Decision != upgrade.DecisionOpen || d.Note != "the two first lines say different things" || d.At != resolveAt || d.By == "" || d.Hash == "" {
		t.Errorf("resolve --open --json: %+v", d)
	}
	if out, _, _ := runIn(t, dest, "upgrade", "resolve", "plain.txt", "1", "--open", "--note", "the two first lines say different things"); out != "plain.txt block 1 (conflict): left open for the operator\n  note: the two first lines say different things\n" {
		t.Errorf("resolve --open's text:\n%s", out)
	}

	out, errOut, code = runIn(t, dest, "--json", "upgrade", "status", "plain.txt")
	var fb upgrade.FileBlocks
	if err := json.Unmarshal([]byte(out), &fb); code != 0 || err != nil {
		t.Fatalf("status plain.txt --json: %d %v %s\n%s", code, err, errOut, out)
	}
	if fb.Path != "plain.txt" || len(fb.Blocks) != 1 || fb.Blocks[0].ID != 1 || fb.Blocks[0].Decision != upgrade.DecisionOpen || fb.Blocks[0].Note != d.Note || fb.Blocks[0].Hash != d.Hash {
		t.Errorf("status plain.txt --json blocks: %+v", fb.Blocks)
	}
	if fb.BlockCounts[upgrade.DecisionOpen] != 1 || fb.BlockCounts[upgrade.DecisionMerged] != 0 || len(fb.Stale) != 0 || len(fb.Lines) != 2 || fb.Lines[0].Class != upgrade.ClassConflict {
		t.Errorf("status plain.txt --json: %+v", fb)
	}
	s, err := upgrade.Load(dest)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Decisions) != 1 {
		t.Errorf("resolving again kept %d decisions, want the one", len(s.Decisions))
	}

	st := sessionStatus(t, dest)
	if st.BlockCounts[upgrade.DecisionOpen] != 1 || st.BlockCounts[upgrade.DecisionMerged] != 0 || sessionFile(t, st, "plain.txt").BlockCounts[upgrade.DecisionOpen] != 1 {
		t.Errorf("status --json counts: %v, %+v", st.BlockCounts, st.Files)
	}
}

// S-1018: flai upgrade resolve refuses a block that is not a number, a block
// the file does not have, a path the session does not hold, and an empty
// note, writing nothing; status refuses a path the session does not hold.
func TestUpgradeResolveRefusesWritingNothing(t *testing.T) {
	t.Parallel()
	dest := resolveProject(t)
	before := resolveSessionBytes(t, dest)
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"plain.txt", "one", "--note", "n"}, "the block is not a number from 1"},
		{[]string{"plain.txt", "0", "--note", "n"}, "the block is not a number from 1"},
		{[]string{"plain.txt", "2", "--note", "n"}, "the file has blocks 1 to 1"},
		{[]string{"other.txt", "1", "--note", "n"}, "flai upgrade status lists the files"},
		{[]string{"plain.txt", "1"}, "the note is empty"},
	} {
		if _, errOut, code := runIn(t, dest, append([]string{"upgrade", "resolve"}, c.args...)...); code != 1 || !strings.Contains(errOut, c.want) {
			t.Errorf("resolve %v: %d %s; want a refusal saying %q", c.args, code, errOut, c.want)
		}
	}
	if after := resolveSessionBytes(t, dest); after != before {
		t.Errorf("a refused resolve wrote the session:\n%s", after)
	}
	if _, errOut, code := runIn(t, dest, "upgrade", "status", "other.txt"); code != 1 || !strings.Contains(errOut, "show other.txt in the template upgrade") {
		t.Errorf("status other.txt: %d %s", code, errOut)
	}
}
