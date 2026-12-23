package serve

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/upgrade"
)

// upgradeWatchLab is a project whose template upgrade session a test
// fabricates, as upgrade.Save writes it, and whose watch's notifications it
// keeps, each as a line.
type upgradeWatchLab struct {
	t     *testing.T
	root  string
	logs  *bytes.Buffer
	w     *upgradeWatch
	notes []string
	// sent is the notifications of the last look as the watch sent them
	sent []upgradeNote
	// at moves each worktree file's modification time on, so the watch sees
	// it change whatever the clock's granularity
	at time.Time
}

func newUpgradeWatchLab(t *testing.T) *upgradeWatchLab {
	t.Helper()
	lab := &upgradeWatchLab{t: t, root: t.TempDir(), logs: &bytes.Buffer{}, at: time.Now()}
	log := slog.New(slog.NewJSONHandler(lab.logs, nil))
	lab.w = newUpgradeWatch(Entry{Key: "p", Name: "p", Root: lab.root}, log, &sync.WaitGroup{})
	lab.w.notify = func(method string, params any) bool {
		n, ok := params.(upgradeNote)
		if method != UpgradeChanged || !ok {
			t.Errorf("told %s with %#v, want %s with an upgradeNote", method, params, UpgradeChanged)
			return true
		}
		if n.Project != "p" {
			t.Errorf("told %+v naming the project %q, want p", n, n.Project)
		}
		who := n.To
		if n.Story != "" {
			who = n.Story
			if n.To != "" {
				t.Errorf("told %+v naming both a story and a template version", n)
			}
		}
		line := who + " " + n.Step
		for _, s := range []string{n.Path, n.Status, n.Decision} {
			if s != "" {
				line += " " + s
			}
		}
		if n.Block != 0 {
			line += fmt.Sprintf(" #%d", n.Block)
		}
		lab.notes = append(lab.notes, line)
		lab.sent = append(lab.sent, n)
		return true
	}
	return lab
}

// session is a session to version to, as flai upgrade start leaves it, with
// a.txt and b.txt pending, written in its worktree.
func (lab *upgradeWatchLab) session(to, startedAt string) *upgrade.Session {
	lab.t.Helper()
	s := &upgrade.Session{
		From:      "1.0.0",
		To:        to,
		Branch:    upgrade.BranchName(to),
		Worktree:  upgrade.WorktreePath(lab.root),
		StartedBy: "operator",
		StartedAt: startedAt,
		Files: []upgrade.File{
			{Path: "a.txt", Class: upgrade.Merge, Status: upgrade.StatusPending},
			{Path: "b.txt", Class: upgrade.Conflict, Status: upgrade.StatusPending},
		},
	}
	lab.write("a.txt", "a\n")
	lab.write("b.txt", "b\n")
	lab.save(s)
	return s
}

// save writes s as the project's session.
func (lab *upgradeWatchLab) save(s *upgrade.Session) {
	lab.t.Helper()
	if err := upgrade.Save(lab.root, s); err != nil {
		lab.t.Fatal(err)
	}
}

// write writes content as path in the session's worktree.
func (lab *upgradeWatchLab) write(path, content string) {
	lab.t.Helper()
	lab.writeIn(upgrade.WorktreePath(lab.root), path, content)
}

// writeIn writes content as path in worktree, moving its modification time
// on.
func (lab *upgradeWatchLab) writeIn(worktree, path, content string) {
	lab.t.Helper()
	p := filepath.Join(worktree, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		lab.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		lab.t.Fatal(err)
	}
	lab.at = lab.at.Add(time.Second)
	if err := os.Chtimes(p, lab.at, lab.at); err != nil {
		lab.t.Fatal(err)
	}
}

// end clears the session's state as flai upgrade finish and abandon do,
// after keeping s as finished when finished.
func (lab *upgradeWatchLab) end(s *upgrade.Session, finished bool) {
	lab.t.Helper()
	if finished {
		b, err := json.Marshal(s)
		if err != nil {
			lab.t.Fatal(err)
		}
		dir := filepath.Join(upgrade.StatePath(lab.root), upgrade.FinishedDir)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			lab.t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "v"+s.To+".json"), b, 0o644); err != nil {
			lab.t.Fatal(err)
		}
	}
	if err := upgrade.Clear(lab.root); err != nil {
		lab.t.Fatal(err)
	}
}

// look looks and gives what the look told.
func (lab *upgradeWatchLab) look() []string {
	lab.notes, lab.sent = nil, nil
	lab.w.look()
	return lab.notes
}

// ADR-0398: a session is told as it starts, as a file of it is written in
// its worktree, as a file's status changes, as a block's decision is
// recorded or replaced, and as it is finished; a look at an unchanged
// session tells nothing.
func TestTheUpgradeWatchTellsASessionsChangesAndItsFinish(t *testing.T) {
	t.Parallel()
	lab := newUpgradeWatchLab(t)
	sameLines(t, lab.look(), nil)
	s := lab.session("2.0.0", "2026-12-20T10:00:00Z")
	sameLines(t, lab.look(), []string{"2.0.0 started"})
	sameLines(t, lab.look(), nil)

	lab.write("b.txt", "merged\n")
	sameLines(t, lab.look(), []string{"2.0.0 file b.txt"})
	sameLines(t, lab.look(), nil)
	// written again with the same content: nothing to tell
	lab.write("b.txt", "merged\n")
	sameLines(t, lab.look(), nil)

	s.Files[0].Status = upgrade.StatusApproved
	lab.save(s)
	sameLines(t, lab.look(), []string{"2.0.0 status a.txt approved"})

	s.Decide(upgrade.Decision{Path: "b.txt", Block: 1, Kind: "conflict", Hash: "h1", Decision: upgrade.DecisionOpen, Note: "left", By: "merger", At: "2026-12-20T10:01:00Z"})
	lab.save(s)
	sameLines(t, lab.look(), []string{"2.0.0 block b.txt open #1"})
	s.Decide(upgrade.Decision{Path: "b.txt", Block: 1, Kind: "conflict", Hash: "h1", Decision: upgrade.DecisionMerged, Note: "merged", By: "merger", At: "2026-12-20T10:02:00Z"})
	lab.save(s)
	sameLines(t, lab.look(), []string{"2.0.0 block b.txt merged #1"})

	// a file written and its approval undone in one look, as Refresh does
	lab.write("a.txt", "changed\n")
	s.Files[0].Status = upgrade.StatusPending
	lab.save(s)
	sameLines(t, lab.look(), []string{"2.0.0 file a.txt", "2.0.0 status a.txt pending"})

	lab.end(s, true)
	sameLines(t, lab.look(), []string{"2.0.0 finished"})
	sameLines(t, lab.look(), nil)
}

// A session that ends with no finished record of its own is abandoned, even
// beside the record of an earlier session to the same version; a session
// replaced by another between two looks is told ended, then the new one
// started.
func TestTheUpgradeWatchTellsAnAbandonedSessionAndOneReplaced(t *testing.T) {
	t.Parallel()
	lab := newUpgradeWatchLab(t)
	lab.look()
	first := lab.session("2.0.0", "2026-12-20T10:00:00Z")
	sameLines(t, lab.look(), []string{"2.0.0 started"})
	lab.end(first, true)
	lab.session("2.0.0", "2026-12-20T11:00:00Z")
	sameLines(t, lab.look(), []string{"2.0.0 finished", "2.0.0 started"})
	lab.end(nil, false)
	sameLines(t, lab.look(), []string{"2.0.0 abandoned"})

	lab.session("3.0.0", "2026-12-20T12:00:00Z")
	sameLines(t, lab.look(), []string{"3.0.0 started"})
	lab.end(nil, false)
	lab.session("3.1.0", "2026-12-20T13:00:00Z")
	sameLines(t, lab.look(), []string{"3.0.0 abandoned", "3.1.0 started"})
}

// The first look records an open session and tells nothing of it; changes
// after it are told.
func TestTheUpgradeWatchsFirstLookTellsNothing(t *testing.T) {
	t.Parallel()
	lab := newUpgradeWatchLab(t)
	s := lab.session("2.0.0", "2026-12-20T10:00:00Z")
	s.Decide(upgrade.Decision{Path: "b.txt", Block: 1, Hash: "h1", Decision: upgrade.DecisionMerged, Note: "n"})
	lab.save(s)
	sameLines(t, lab.look(), nil)
	sameLines(t, lab.look(), nil)
	lab.write("a.txt", "new\n")
	sameLines(t, lab.look(), []string{"2.0.0 file a.txt"})
}

// A file of the session removed from the worktree, as a removed path is, is
// written; a session that cannot be read keeps the last look and is logged
// once, and is judged again once it can be.
func TestTheUpgradeWatchTellsARemovedFileAndLogsAnUnreadableSessionOnce(t *testing.T) {
	t.Parallel()
	lab := newUpgradeWatchLab(t)
	lab.look()
	s := lab.session("2.0.0", "2026-12-20T10:00:00Z")
	lab.look()
	if err := os.Remove(filepath.Join(upgrade.WorktreePath(lab.root), "a.txt")); err != nil {
		t.Fatal(err)
	}
	sameLines(t, lab.look(), []string{"2.0.0 file a.txt"})

	state := filepath.Join(upgrade.StatePath(lab.root), upgrade.SessionFile)
	if err := os.WriteFile(state, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	sameLines(t, lab.look(), nil)
	sameLines(t, lab.look(), nil)
	if n := strings.Count(lab.logs.String(), `"msg":"template upgrade session not read"`); n != 1 {
		t.Errorf("logged the unreadable session %d times, want once:\n%s", n, lab.logs)
	}
	s.Files[1].Status = upgrade.StatusApproved
	lab.save(s)
	sameLines(t, lab.look(), []string{"2.0.0 status b.txt approved"})
}

// With no dashboard to tell the watch does not look.
func TestTheUpgradeWatchDoesNotLookWithNoDashboard(t *testing.T) {
	t.Parallel()
	lab := newUpgradeWatchLab(t)
	lab.w.notify = nil
	lab.session("2.0.0", "2026-12-20T10:00:00Z")
	lab.w.look()
	if lab.w.looked || lab.w.session != nil {
		t.Errorf("the watch looked with no dashboard: %+v", lab.w.session)
	}
}

// say appends a message by author to the conversation on block n of path,
// as flai upgrade block --say does, moving its file's modification time on.
func (lab *upgradeWatchLab) say(path string, n int, author, text string) {
	lab.t.Helper()
	lab.sayIn(filepath.Join(upgrade.StatePath(lab.root), upgrade.ConversationsDir), path, n, author, text)
}

// sayIn is say for the conversations kept under dir.
func (lab *upgradeWatchLab) sayIn(dir, path string, n int, author, text string) {
	lab.t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(path), fmt.Sprintf("%d.jsonl", n))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		lab.t.Fatal(err)
	}
	b, err := json.Marshal(upgrade.Message{Author: author, At: "2026-12-20T10:05:00Z", Text: text})
	if err != nil {
		lab.t.Fatal(err)
	}
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		lab.t.Fatal(err)
	}
	if _, err := f.Write(append(b, '\n')); err != nil {
		lab.t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		lab.t.Fatal(err)
	}
	lab.at = lab.at.Add(time.Second)
	if err := os.Chtimes(p, lab.at, lab.at); err != nil {
		lab.t.Fatal(err)
	}
}

// S-1021, ADR-0398 §6: a message added to a block's conversation is told as
// said, naming the file and the block, once a look however many messages it
// gained, the blocks in order by path and number; a conversation the watch
// already saw, or of a path the session does not hold, tells nothing.
func TestTheUpgradeWatchTellsAMessageOnABlocksConversation(t *testing.T) {
	t.Parallel()
	lab := newUpgradeWatchLab(t)
	lab.session("2.0.0", "2026-12-20T10:00:00Z")
	lab.say("b.txt", 2, "operator", "said before the watch looked")
	sameLines(t, lab.look(), nil)

	lab.say("b.txt", 1, "operator", "keep the project's line")
	sameLines(t, lab.look(), []string{"2.0.0 said b.txt #1"})
	sameLines(t, lab.look(), nil)

	lab.say("b.txt", 1, "merger", "kept it")
	sameLines(t, lab.look(), []string{"2.0.0 said b.txt #1"})

	lab.say("b.txt", 2, "operator", "and this one")
	lab.say("b.txt", 2, "merger", "done")
	lab.say("a.txt", 3, "operator", "and here")
	sameLines(t, lab.look(), []string{"2.0.0 said a.txt #3", "2.0.0 said b.txt #2"})

	lab.say("gone.txt", 1, "operator", "not the session's")
	sameLines(t, lab.look(), nil)
}

// S-1021, ADR-0398 §5: a block restored or approved by the operator, which
// settles it, is told as its decision recorded.
func TestTheUpgradeWatchTellsASettledBlock(t *testing.T) {
	t.Parallel()
	lab := newUpgradeWatchLab(t)
	s := lab.session("2.0.0", "2026-12-20T10:00:00Z")
	sameLines(t, lab.look(), nil)
	s.Decide(upgrade.Decision{Path: "b.txt", Block: 1, Kind: "conflict", Hash: "h1", Decision: upgrade.DecisionRestored, Note: "restored by operator", By: "operator", At: "2026-12-20T10:01:00Z"})
	lab.save(s)
	sameLines(t, lab.look(), []string{"2.0.0 block b.txt restored #1"})
	s.Decide(upgrade.Decision{Path: "a.txt", Block: 2, Kind: "project-dropped", Hash: "h2", Decision: upgrade.DecisionApproved, Note: "approved as it is on disk by operator", By: "operator", At: "2026-12-20T10:02:00Z"})
	lab.save(s)
	sameLines(t, lab.look(), []string{"2.0.0 block a.txt approved #2"})
}

// mergeWorktree is story's worktree in the lab's project.
func (lab *upgradeWatchLab) mergeWorktree(story string) string {
	return filepath.Join(lab.root, ".flai-cache", "worktrees", story)
}

// openMerge records story's rebase merge, started at startedAt, as the first
// stop of its rebase leaves it, with a.go and b.go pending, written in the
// story's worktree.
func (lab *upgradeWatchLab) openMerge(story, startedAt string) *upgrade.RebaseMerge {
	lab.t.Helper()
	m := &upgrade.RebaseMerge{Story: story, Worktree: lab.mergeWorktree(story), Branch: "story/" + story, Main: "0123abc",
		Replayed: "feed001", Round: 1, StartedBy: "flai", StartedAt: startedAt, StoppedAt: startedAt,
		Files: []upgrade.File{
			{Path: "a.go", Class: upgrade.Conflict, Status: upgrade.StatusPending},
			{Path: "b.go", Class: upgrade.Conflict, Status: upgrade.StatusPending},
		}}
	lab.writeIn(m.Worktree, "a.go", "a\n")
	lab.writeIn(m.Worktree, "b.go", "b\n")
	lab.saveMerge(m)
	return m
}

// saveMerge writes m as its story's rebase merge.
func (lab *upgradeWatchLab) saveMerge(m *upgrade.RebaseMerge) {
	lab.t.Helper()
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		lab.t.Fatal(err)
	}
	dir := upgrade.RebasePath(lab.root, m.Story)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		lab.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, upgrade.SessionFile), b, 0o644); err != nil {
		lab.t.Fatal(err)
	}
}

// sayMerge is say for story's rebase merge.
func (lab *upgradeWatchLab) sayMerge(story, path string, n int, author, text string) {
	lab.t.Helper()
	lab.sayIn(filepath.Join(upgrade.RebasePath(lab.root, story), upgrade.ConversationsDir), path, n, author, text)
}

// finishMerge ends story's rebase merge as flai stream sync does once its
// rebase completed or was aborted, as outcome says, at at.
func (lab *upgradeWatchLab) finishMerge(story, outcome string, at time.Time) {
	lab.t.Helper()
	if _, err := upgrade.FinishRebase(lab.root, story, outcome, at); err != nil {
		lab.t.Fatal(err)
	}
}

// S-1028, ADR-0400: a story's rebase merge is told, naming the story, as it
// opens, as a file of it is written in the story's worktree, as a file's
// status changes, as a block's decision is recorded, as a message is said on
// a block, as the next stop of its rebase opens its next round, and as its
// rebase completes; a look at an unchanged merge tells nothing.
func TestTheUpgradeWatchTellsAStorysRebaseMerge(t *testing.T) {
	t.Parallel()
	lab := newUpgradeWatchLab(t)
	sameLines(t, lab.look(), nil)
	m := lab.openMerge("S-0042", "2026-12-22T10:00:00Z")
	sameLines(t, lab.look(), []string{"S-0042 started"})
	sameLines(t, lab.look(), nil)

	lab.writeIn(m.Worktree, "b.go", "merged\n")
	sameLines(t, lab.look(), []string{"S-0042 file b.go"})
	m.Files[0].Status = upgrade.StatusApproved
	lab.saveMerge(m)
	sameLines(t, lab.look(), []string{"S-0042 status a.go approved"})

	m.Decide(upgrade.Decision{Path: "b.go", Block: 1, Kind: "conflict", Hash: "h1", Decision: upgrade.DecisionOpen, Note: "left", By: "merger", At: "2026-12-22T10:01:00Z"})
	lab.saveMerge(m)
	sameLines(t, lab.look(), []string{"S-0042 block b.go open #1"})
	m.Decide(upgrade.Decision{Path: "b.go", Block: 1, Kind: "conflict", Hash: "h1", Decision: upgrade.DecisionRestored, Note: "restored by operator", By: "operator", At: "2026-12-22T10:02:00Z"})
	lab.saveMerge(m)
	sameLines(t, lab.look(), []string{"S-0042 block b.go restored #1"})

	lab.sayMerge("S-0042", "b.go", 1, "operator", "keep the story's line")
	sameLines(t, lab.look(), []string{"S-0042 said b.go #1"})
	lab.sayMerge("S-0042", "gone.go", 1, "operator", "not the merge's")
	sameLines(t, lab.look(), nil)

	// the next stop of the same rebase keeps round 1's conversations aside
	// and opens round 2, whose conversations start afresh
	dir := upgrade.RebasePath(lab.root, "S-0042")
	if err := os.MkdirAll(filepath.Join(dir, upgrade.RoundsDir, "1"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(dir, upgrade.ConversationsDir), filepath.Join(dir, upgrade.RoundsDir, "1", upgrade.ConversationsDir)); err != nil {
		t.Fatal(err)
	}
	m.Round, m.Replayed, m.Decisions = 2, "feed002", nil
	m.Files = []upgrade.File{{Path: "b.go", Class: upgrade.Conflict, Status: upgrade.StatusPending}}
	lab.saveMerge(m)
	sameLines(t, lab.look(), []string{"S-0042 started"})
	lab.sayMerge("S-0042", "b.go", 1, "merger", "merged both")
	sameLines(t, lab.look(), []string{"S-0042 said b.go #1"})

	lab.finishMerge("S-0042", upgrade.RebaseCompleted, time.Date(2026, 12, 22, 11, 0, 0, 0, time.UTC))
	sameLines(t, lab.look(), []string{"S-0042 finished"})
	sameLines(t, lab.look(), nil)
}

// S-1028: a story's merge whose rebase was aborted, one superseded by
// another rebase of the story between two looks, and one removed with no
// record, even beside the record of an earlier rebase of the story that
// completed, are abandoned; the stories' merges are told in the order of
// the stories.
func TestTheUpgradeWatchTellsARebaseMergeAbandoned(t *testing.T) {
	t.Parallel()
	lab := newUpgradeWatchLab(t)
	lab.look()
	lab.openMerge("S-0043", "2026-12-22T10:00:00Z")
	lab.openMerge("S-0042", "2026-12-22T10:00:00Z")
	sameLines(t, lab.look(), []string{"S-0042 started", "S-0043 started"})

	lab.finishMerge("S-0042", upgrade.RebaseAborted, time.Date(2026, 12, 22, 11, 0, 0, 0, time.UTC))
	sameLines(t, lab.look(), []string{"S-0042 abandoned"})

	lab.openMerge("S-0043", "2026-12-22T12:00:00Z")
	sameLines(t, lab.look(), []string{"S-0043 abandoned", "S-0043 started"})
	lab.finishMerge("S-0043", upgrade.RebaseCompleted, time.Date(2026, 12, 22, 13, 0, 0, 0, time.UTC))
	sameLines(t, lab.look(), []string{"S-0043 finished"})

	lab.openMerge("S-0043", "2026-12-22T14:00:00Z")
	sameLines(t, lab.look(), []string{"S-0043 started"})
	if err := os.RemoveAll(upgrade.RebasePath(lab.root, "S-0043")); err != nil {
		t.Fatal(err)
	}
	sameLines(t, lab.look(), []string{"S-0043 abandoned"})
}

// S-1028: the template upgrade session's notifications and a story's merge's
// are told in one look, the session's first, each as its own: the session's
// with its version and no story, as before rebase merges were told, and the
// merge's with its story and no version.
func TestTheUpgradeWatchTellsTheSessionAndAStorysMergeApart(t *testing.T) {
	t.Parallel()
	lab := newUpgradeWatchLab(t)
	lab.look()
	s := lab.session("2.0.0", "2026-12-20T10:00:00Z")
	m := lab.openMerge("S-0042", "2026-12-22T10:00:00Z")
	sameLines(t, lab.look(), []string{"2.0.0 started", "S-0042 started"})
	b, err := json.Marshal(lab.sent)
	if err != nil {
		t.Fatal(err)
	}
	if want := `[{"project":"p","step":"started","to":"2.0.0"},{"project":"p","story":"S-0042","step":"started"}]`; string(b) != want {
		t.Errorf("sent %s, want %s", b, want)
	}

	lab.write("b.txt", "merged\n")
	lab.writeIn(m.Worktree, "b.go", "merged\n")
	s.Decide(upgrade.Decision{Path: "b.txt", Block: 1, Kind: "conflict", Hash: "h1", Decision: upgrade.DecisionMerged, Note: "merged", By: "merger", At: "2026-12-20T10:01:00Z"})
	lab.save(s)
	m.Decide(upgrade.Decision{Path: "b.go", Block: 2, Kind: "conflict", Hash: "h2", Decision: upgrade.DecisionApproved, Note: "approved", By: "operator", At: "2026-12-22T10:01:00Z"})
	lab.saveMerge(m)
	sameLines(t, lab.look(), []string{"2.0.0 file b.txt", "2.0.0 block b.txt merged #1", "S-0042 file b.go", "S-0042 block b.go approved #2"})
	b, err = json.Marshal(lab.sent[1])
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"project":"p","step":"block","to":"2.0.0","path":"b.txt","block":1,"decision":"merged"}`; string(b) != want {
		t.Errorf("sent %s, want %s", b, want)
	}
	b, err = json.Marshal(lab.sent[3])
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"project":"p","story":"S-0042","step":"block","path":"b.go","block":2,"decision":"approved"}`; string(b) != want {
		t.Errorf("sent %s, want %s", b, want)
	}
}

// S-1028: merges that cannot be listed are logged once, the last look kept,
// and the session is told meanwhile; once they can be, their changes are
// told.
func TestTheUpgradeWatchLogsUnreadableMergesOnceAndStillTellsTheSession(t *testing.T) {
	t.Parallel()
	lab := newUpgradeWatchLab(t)
	lab.look()
	m := lab.openMerge("S-0042", "2026-12-22T10:00:00Z")
	sameLines(t, lab.look(), []string{"S-0042 started"})

	state := filepath.Join(upgrade.RebasePath(lab.root, "S-0042"), upgrade.SessionFile)
	if err := os.WriteFile(state, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	lab.session("2.0.0", "2026-12-20T10:00:00Z")
	sameLines(t, lab.look(), []string{"2.0.0 started"})
	sameLines(t, lab.look(), nil)
	if n := strings.Count(lab.logs.String(), `"msg":"rebase merges not read"`); n != 1 {
		t.Errorf("logged the unreadable merges %d times, want once:\n%s", n, lab.logs)
	}
	m.Files[1].Status = upgrade.StatusApproved
	lab.saveMerge(m)
	sameLines(t, lab.look(), []string{"S-0042 status b.go approved"})
}
