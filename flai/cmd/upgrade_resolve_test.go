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
		"\nlines on disk: 1 template, 2 settled\n",
		lineRow(upgrade.Line{Number: 1, Text: "edited by the project", Class: upgrade.ClassSettled}) + "\n",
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
	if !strings.Contains(out, ": 1 pending, 0 approved; blocks 0 open, 1 merged\n") || !strings.Contains(out, "  pending  conflict  plain.txt  1 template, 2 settled; blocks 0 open, 1 merged\n") {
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

// The base, main, and story text of a story's rebase merge's plain.txt: main
// and the story each rewrote its first and its fifth line apart, around three
// lines both hold, so that the merge has two conflict blocks.
const (
	rebaseBase  = "the first line\nthe second line\nthe third line\nthe fourth line\nthe fifth line\n"
	rebaseMain  = "main's first line\nthe second line\nthe third line\nthe fourth line\nmain's fifth line\n"
	rebaseStory = "the story's first line\nthe second line\nthe third line\nthe fourth line\nthe story's fifth line\n"
)

// rebaseStoryID is the story whose rebase merge these tests work on.
const rebaseStoryID = "S-0042"

// rebaseProject saves in dest, a project's main checkout, story S-0042's
// rebase merge as a stop on plain.txt leaves it: its base, main, and story
// copies kept, and the story's worktree holding their merge, main's lines
// in the two blocks. It answers the story's worktree.
func rebaseProject(t *testing.T, dest string) string {
	t.Helper()
	wt := filepath.Join(dest, ".flai-cache", "worktrees", rebaseStoryID)
	dir := upgrade.RebasePath(dest, rebaseStoryID)
	writeFile(t, dir, "base/plain.txt", rebaseBase)
	writeFile(t, dir, "main/plain.txt", rebaseMain)
	writeFile(t, dir, "story/plain.txt", rebaseStory)
	writeFile(t, wt, "plain.txt", string(upgrade.MergeFile([]byte(rebaseBase), true, []byte(rebaseMain), []byte(rebaseStory)).Text))
	m := upgrade.RebaseMerge{Story: rebaseStoryID, Worktree: wt, Branch: "story/" + rebaseStoryID, Main: "abc1234def5678", Replayed: "fed8765cba4321", Round: 1,
		StartedBy: "olive", StartedAt: resolveAt, StoppedAt: resolveAt,
		Files: []upgrade.File{{Path: "plain.txt", Class: upgrade.Conflict, Status: upgrade.StatusPending, HasBase: true}}}
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, upgrade.SessionFile, string(b))
	return wt
}

// rebaseProjectAlone is a project with S-0042's rebase merge and no template
// upgrade session, and the story's worktree.
func rebaseProjectAlone(t *testing.T) (string, string) {
	t.Helper()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	dest := tempProject(t)
	return dest, rebaseProject(t, dest)
}

// S-1027, ADR-0400 §8: flai upgrade status --story shows the story's rebase
// merge and one file's blocks, with main's and the story's lines, in text and
// --json, the story added; without --story, in a project that has both, it
// shows the template upgrade session as before.
func TestUpgradeStatusShowsAStorysRebaseMerge(t *testing.T) {
	t.Parallel()
	dest := resolveProject(t)
	wt := rebaseProject(t, dest)

	out, errOut, code := runIn(t, dest, "upgrade", "status", "--story", rebaseStoryID)
	if code != 0 {
		t.Fatalf("upgrade status --story: %d %s", code, errOut)
	}
	for _, want := range []string{
		"S-0042's rebase merge, round 1, of story/S-0042 onto abc1234 in " + wt + ", replaying fed8765: 1 pending, 0 approved; blocks 2 open, 0 merged\n",
		"  pending  conflict  plain.txt  ",
		"; blocks 2 open, 0 merged\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("status --story lacks %q:\n%s", want, out)
		}
	}
	out, errOut, code = runIn(t, dest, "--json", "upgrade", "status", "--story", "s-42")
	var st upgrade.Status
	if err := json.Unmarshal([]byte(out), &st); code != 0 || err != nil {
		t.Fatalf("status --story --json: %d %v %s\n%s", code, err, errOut, out)
	}
	if st.Session != nil || st.Rebase == nil || st.Rebase.Story != rebaseStoryID || st.Pending != 1 || st.BlockCounts[upgrade.DecisionOpen] != 2 || len(st.Files) != 1 {
		t.Errorf("status --story --json: %+v", st)
	}

	out, errOut, code = runIn(t, dest, "upgrade", "status", "--story", rebaseStoryID, "plain.txt")
	if code != 0 {
		t.Fatalf("upgrade status --story plain.txt: %d %s", code, errOut)
	}
	for _, want := range []string{
		"plain.txt: conflict, pending, in S-0042's rebase merge, round 1, of story/S-0042 onto abc1234\n",
		"blocks 2 open, 0 merged, as the rebase's stop left the file\n",
		"\nblock 1: conflict, open\n  base:\n    the first line\n  main:\n    main's first line\n  story:\n    the story's first line\n",
		"\nblock 2: conflict, open\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("status --story plain.txt lacks %q:\n%s", want, out)
		}
	}
	out, errOut, code = runIn(t, dest, "--json", "upgrade", "status", "--story", rebaseStoryID, "plain.txt")
	var fb storyFileBlocks
	if err := json.Unmarshal([]byte(out), &fb); code != 0 || err != nil {
		t.Fatalf("status --story plain.txt --json: %d %v %s\n%s", code, err, errOut, out)
	}
	if fb.Story != rebaseStoryID || fb.FileBlocks == nil || fb.Path != "plain.txt" || len(fb.Blocks) != 2 || fb.Blocks[0].Project[0] != "the story's first line" {
		t.Errorf("status --story plain.txt --json: %s", out)
	}

	// without --story: the template upgrade session, its text and JSON as before
	out, _, _ = runIn(t, dest, "upgrade", "status", "plain.txt")
	if !strings.Contains(out, "plain.txt: conflict, pending, in the template upgrade from 9.9.9 to 10.0.0\n") || !strings.Contains(out, "blocks 1 open, 0 merged, as flai upgrade start left the file\n") || !strings.Contains(out, "\n  template:\n    verbatim v2\n  project:\n") {
		t.Errorf("status plain.txt without --story is not the upgrade session's:\n%s", out)
	}
	out, _, _ = runIn(t, dest, "--json", "upgrade", "status")
	if strings.Contains(out, `"rebase"`) || !strings.Contains(out, `"session": {`) {
		t.Errorf("status --json without --story is not the upgrade session's:\n%s", out)
	}
	if out, _, _ := runIn(t, dest, "--json", "upgrade", "status", "plain.txt"); strings.Contains(out, `"story"`) {
		t.Errorf("status plain.txt --json without --story names a story:\n%s", out)
	}
}

// S-1027: flai upgrade status --story refuses what is not a story's ID and a
// story with no rebase merge open, and without --story says no upgrade
// session is open, though a story's merge is.
func TestUpgradeStatusStoryRefusals(t *testing.T) {
	t.Parallel()
	dest, _ := rebaseProjectAlone(t)
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"--story", "plain"}, "flai upgrade status --story plain: it is not a story's ID"},
		{[]string{"--story", "T-0042"}, "it is not a story's ID"},
		{[]string{"--story", "S-0043"}, "S-0043: no rebase merge is open for the story"},
		{[]string{"--story", rebaseStoryID, "other.txt"}, "flai upgrade status --story S-0042 lists the files"},
		{nil, "no template upgrade session is open"},
	} {
		if _, errOut, code := runIn(t, dest, append([]string{"upgrade", "status"}, c.args...)...); code != 1 || !strings.Contains(errOut, c.want) {
			t.Errorf("status %v: %d %s; want a refusal saying %q", c.args, code, errOut, c.want)
		}
	}
}

// S-1027, ADR-0400 §3, §4: flai upgrade resolve --story records a block of
// the story's merge merged, and --open, in text and --json with the story
// and nothing staged while a block is open; it refuses as for the upgrade.
func TestUpgradeResolveOnAStorysRebaseMerge(t *testing.T) {
	t.Parallel()
	dest, _ := rebaseProjectAlone(t)
	before := rebaseMergeBytes(t, dest)
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"plain.txt", "one", "--note", "n"}, "of plain.txt in S-0042's rebase merge: the block is not a number from 1; give its number as flai upgrade status --story S-0042 plain.txt lists it"},
		{[]string{"plain.txt", "3", "--note", "n"}, "the file has blocks 1 to 2"},
		{[]string{"plain.txt", "1"}, "the note is empty"},
	} {
		if _, errOut, code := runIn(t, dest, append([]string{"upgrade", "resolve", "--story", rebaseStoryID}, c.args...)...); code != 1 || !strings.Contains(errOut, c.want) {
			t.Errorf("resolve --story %v: %d %s; want a refusal saying %q", c.args, code, errOut, c.want)
		}
	}
	if after := rebaseMergeBytes(t, dest); after != before {
		t.Errorf("a refused resolve wrote the merge:\n%s", after)
	}

	out, errOut, code := runIn(t, dest, "upgrade", "resolve", "--story", rebaseStoryID, "plain.txt", "1", "--note", "kept the story's first line")
	if code != 0 || out != "plain.txt block 1 (conflict): merged\n  note: kept the story's first line\n" {
		t.Fatalf("resolve --story: %d %s\n%s", code, errOut, out)
	}
	out, errOut, code = runIn(t, dest, "--json", "upgrade", "resolve", "--story", rebaseStoryID, "plain.txt", "2", "--open", "--note", "both rewrote the closing")
	var d storyDecision
	if err := json.Unmarshal([]byte(out), &d); code != 0 || err != nil {
		t.Fatalf("resolve --story --open --json: %d %v %s\n%s", code, err, errOut, out)
	}
	if d.Story != rebaseStoryID || d.Staged == nil || len(d.Staged) != 0 || d.Decision == nil || d.Path != "plain.txt" || d.Block != 2 || d.Decision.Decision != upgrade.DecisionOpen || d.At != resolveAt {
		t.Errorf("resolve --story --open --json: %s", out)
	}
	st := rebaseStatus(t, dest)
	if st.Pending != 1 || st.BlockCounts[upgrade.DecisionOpen] != 1 || st.BlockCounts[upgrade.DecisionMerged] != 1 {
		t.Errorf("status --story after a merged and an open block: %+v", st)
	}
}

// S-1027, ADR-0400 §4: a resolve --story that settles the last open block
// approves the file and stages every file of the merge in the story's
// worktree, and says the next sync continues the rebase.
func TestUpgradeResolveStagesTheStorysMergeOnceEveryFileIsApproved(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("integration: runs real git")
	}
	dest, wt := rebaseProjectAlone(t)
	gitIn(t, wt, "init", "-q", ".")
	if _, errOut, code := runIn(t, dest, "upgrade", "resolve", "--story", rebaseStoryID, "plain.txt", "1", "--note", "kept the story's first line"); code != 0 {
		t.Fatalf("resolve block 1: %d %s", code, errOut)
	}
	if staged := gitIn(t, wt, "diff", "--cached", "--name-only"); staged != "" {
		t.Errorf("staged %q while block 2 is open", staged)
	}
	out, errOut, code := runIn(t, dest, "upgrade", "resolve", "--story", rebaseStoryID, "plain.txt", "2", "--note", "kept the story's fifth line")
	want := "plain.txt block 2 (conflict): merged\n  note: kept the story's fifth line\n" +
		"every file of S-0042's rebase merge is approved: staged 1 file in its worktree (plain.txt); the next flai stream sync continues the rebase\n"
	if code != 0 || out != want {
		t.Fatalf("resolve the last block: %d %s\n%s", code, errOut, out)
	}
	if staged := gitIn(t, wt, "diff", "--cached", "--name-only"); staged != "plain.txt" {
		t.Errorf("staged %q, want plain.txt", staged)
	}
	if st := rebaseStatus(t, dest); st.Approved != 1 || st.Pending != 0 {
		t.Errorf("status --story once every block is merged: %+v", st)
	}
}

// rebaseMergeBytes is S-0042's rebase merge's session file in dest as it is
// on disk.
func rebaseMergeBytes(t *testing.T, dest string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(upgrade.RebasePath(dest, rebaseStoryID), upgrade.SessionFile))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// rebaseStatus is flai upgrade status --story S-0042 --json in dest.
func rebaseStatus(t *testing.T, dest string) upgrade.Status {
	t.Helper()
	out, errOut, code := runIn(t, dest, "--json", "upgrade", "status", "--story", rebaseStoryID)
	var st upgrade.Status
	if err := json.Unmarshal([]byte(out), &st); code != 0 || err != nil {
		t.Fatalf("upgrade status --story --json: %d %v %s\n%s", code, err, errOut, out)
	}
	return st
}
