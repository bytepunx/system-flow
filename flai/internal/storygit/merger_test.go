package storygit

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/execx"
)

// stubMerger stands in for the story's rebase merge package upgrade keeps:
// it records each call, answers whether the merger can run with can and
// why, records a stop by reading the paths left unmerged, all of them
// pending, holds the merge open until it is finished, and stages the merge's
// files with git add. approve approves every file, as the merger and the
// operator would once each block is settled.
type stubMerger struct {
	t        *testing.T
	wt       string
	can      bool
	why      string
	fail     error // what Record answers, when set
	open     bool
	st       MergeState
	recorded int
	staged   int
	finished []string
}

func (s *stubMerger) merger() *Merger {
	return &Merger{
		CanRun: func() (bool, string) { return s.can, s.why },
		Record: func() (MergeState, error) {
			if s.fail != nil {
				// a failed record may have rewritten a path, as RecordRebase
				// writes each file's merge before it saves the merge
				for _, p := range Conflicts(execx.System{}, s.wt) {
					write(s.t, s.wt, p, "half recorded\n")
				}
				return MergeState{}, s.fail
			}
			s.recorded++
			paths := Conflicts(execx.System{}, s.wt)
			head, _ := (execx.System{}).Run(s.wt, "git", "rev-parse", "--verify", "main")
			if s.open {
				s.st.Round++
			} else {
				s.st = MergeState{Round: 1, Main: head}
			}
			s.open, s.st.Files, s.st.Pending = true, paths, slices.Clone(paths)
			return s.st, nil
		},
		Open: func() (MergeState, bool, error) { return s.st, s.open, nil },
		Stage: func() error {
			s.staged++
			git(s.t, s.wt, append([]string{"add", "-A", "--"}, s.st.Files...)...)
			return nil
		},
		Finish: func(outcome string) error {
			s.finished = append(s.finished, outcome)
			s.open = false
			return nil
		},
	}
}

// approve writes each file of the merge as text, as the merger settles it,
// and approves them all.
func (s *stubMerger) approve(text string) {
	for _, p := range s.st.Files {
		write(s.t, s.wt, p, text)
	}
	s.st.Pending = nil
}

// mergerOptions are syncOptions for story with m as the merger.
func mergerOptions(o SyncOptions, m *stubMerger) SyncOptions {
	o.Merger = m.merger()
	return o
}

// ADR-0400 §1, §4, §5: while the merger can run, a stop on a conflict the
// sync cannot settle is recorded as the story's rebase merge and left
// waiting, the result naming the merge and what happens next; the next sync,
// with the merge's file not approved, refuses touching nothing and names
// what waits; once every file is approved, the sync stages it, continues
// the rebase, finishes the merge as completed, and runs the steps after a
// clean rebase.
func TestSyncHandsAStopToTheMergerAndContinuesOnceEveryFileIsApproved(t *testing.T) {
	repo := syncProject(t)
	story, wt := openStory(t, repo, "S-0001", "docs")
	commitFiles(t, wt, "feat: [S-0001] branch's guide", "docs/guide.md")
	commitFiles(t, repo.MainRoot, "docs: main's guide", "docs/guide.md")
	m := &stubMerger{t: t, wt: wt, can: true}

	res, err := Sync(mergerOptions(syncOptions(repo, story), m))
	if err != nil {
		t.Fatal(err)
	}
	if res.Synced || res.Stopped != StopConflicts || !res.RebaseInProgress() || strings.Join(res.Conflicts, ",") != "docs/guide.md" || m.recorded != 1 || res.MergerOff != "" {
		t.Fatalf("result: %+v, recorded %d", res, m.recorded)
	}
	if res.Merge == nil || res.Merge.Story != "S-0001" || res.Merge.Round != 1 || !res.Merge.Recorded || strings.Join(res.Merge.Pending, ",") != "docs/guide.md" ||
		res.Merge.Status != "flai upgrade status --story S-0001" {
		t.Fatalf("merge: %+v", res.Merge)
	}
	for _, want := range []string{"the merger settles the conflicts in .flai-cache/worktrees/S-0001", "flai upgrade resolve --story S-0001", "flai upgrade block --story S-0001",
		"flai upgrade status --story S-0001 shows what waits", "once every file is approved, flai stages them, and flai stream sync S-0001 continues the rebase"} {
		if !strings.Contains(res.Continue, want) {
			t.Errorf("continue lacks %q: %s", want, res.Continue)
		}
	}
	if want := "The merger has it: S-0001's rebase merge, round 1, 1 of 1 files wait: docs/guide.md; flai upgrade status --story S-0001 shows them"; res.Merge.Line() != want {
		t.Errorf("line: %q, want %q", res.Merge.Line(), want)
	}
	if !RebaseInProgress(execx.System{}, wt) {
		t.Fatal("the rebase is not left waiting for the merger")
	}
	data, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"merge":{"story":"S-0001","round":1,"recorded":true,"files":["docs/guide.md"],"pending":["docs/guide.md"],"status":"flai upgrade status --story S-0001"}`) {
		t.Errorf("json lacks the merge: %s", data)
	}

	// the merge's file is not approved: refused, the rebase as it was
	res, err = Sync(mergerOptions(syncOptions(repo, story), m))
	if err != nil {
		t.Fatal(err)
	}
	if res.Synced || res.Stopped != StopRebaseInProgress || strings.Join(res.Conflicts, ",") != "docs/guide.md" || res.Merge == nil || res.Merge.Recorded || m.recorded != 1 || m.staged != 0 {
		t.Fatalf("with the file pending: %+v, merge %+v", res, res.Merge)
	}
	for _, want := range []string{"1 file(s) of S-0001's rebase merge are not approved yet: docs/guide.md", "flai upgrade status --story S-0001 shows what waits",
		"once every file is approved, run flai stream sync S-0001 again, which continues the rebase"} {
		if !strings.Contains(res.Continue, want) {
			t.Errorf("continue lacks %q: %s", want, res.Continue)
		}
	}
	if !RebaseInProgress(execx.System{}, wt) || strings.Join(Conflicts(execx.System{}, wt), ",") != "docs/guide.md" {
		t.Fatal("the refused sync touched the rebase")
	}

	// the merger can no longer run: still refused, the rebase as it was, and
	// the agent told why and the way back to resolving the stop itself
	m.can, m.why = false, "the rebase-merge host action is off for this project"
	res, err = Sync(mergerOptions(syncOptions(repo, story), m))
	if err != nil {
		t.Fatal(err)
	}
	if res.Synced || res.Stopped != StopRebaseInProgress || res.MergerOff != m.why || m.staged != 0 ||
		!strings.Contains(res.Continue, "the merger cannot run now, so to resolve the conflicts yourself, abort the rebase and run flai stream sync S-0001 again") {
		t.Fatalf("with the merger off and the file pending: %+v", res)
	}
	if !RebaseInProgress(execx.System{}, wt) {
		t.Fatal("the refused sync touched the rebase")
	}
	m.can, m.why = true, ""

	// every file approved: staged, continued, and the merge finished
	m.approve("main's guide and the branch's\n")
	res, err = Sync(mergerOptions(syncOptions(repo, story), m))
	if err != nil {
		t.Fatal(err)
	}
	if !res.Synced || !res.Resumed || res.Stopped != "" || res.Merge != nil || res.MergeFinished != MergeCompleted || m.staged != 1 || !slices.Equal(m.finished, []string{MergeCompleted}) {
		t.Fatalf("once approved: %+v, staged %d, finished %v", res, m.staged, m.finished)
	}
	if RebaseInProgress(execx.System{}, wt) {
		t.Fatal("a rebase still waits")
	}
	if got, _ := (execx.System{}).Run(wt, "git", "show", "HEAD:docs/guide.md"); got != "main's guide and the branch's" {
		t.Errorf("docs/guide.md on the branch: %q", got)
	}
	if ahead, _ := (execx.System{}).Run(wt, "git", "rev-list", "--count", "main..HEAD"); ahead != "1" {
		t.Errorf("the branch is %s commits ahead of main", ahead)
	}
}

// ADR-0400 §6: while the merger cannot run, a stop on conflicts is the
// agent's as before, nothing is recorded, and the result says why the
// merger does not have it.
func TestSyncLeavesAStopToTheAgentWhileTheMergerCannotRun(t *testing.T) {
	repo := syncProject(t)
	story, wt := openStory(t, repo, "S-0001", "docs")
	commitFiles(t, wt, "feat: [S-0001] branch's guide", "docs/guide.md")
	commitFiles(t, repo.MainRoot, "docs: main's guide", "docs/guide.md")
	m := &stubMerger{t: t, wt: wt, why: "flai serve is not running on this host"}

	res, err := Sync(mergerOptions(syncOptions(repo, story), m))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != StopConflicts || res.Merge != nil || m.recorded != 0 || res.MergerOff != "flai serve is not running on this host" {
		t.Fatalf("result: %+v, recorded %d", res, m.recorded)
	}
	if want := "in .flai-cache/worktrees/S-0001, resolve each conflicting path, git add it, then run flai stream sync S-0001 again"; res.Continue != want {
		t.Errorf("continue: %q", res.Continue)
	}
	if data, _ := os.ReadFile(filepath.Join(wt, "docs/guide.md")); !strings.Contains(string(data), "<<<<<<<") {
		t.Errorf("the path lost git's conflict: %q", data)
	}
}

// ADR-0400 §6: a stop the merger cannot record is the agent's, with git's
// conflict put back in each path the record may have rewritten.
func TestSyncLeavesAStopItCannotRecordToTheAgentWithGitsConflict(t *testing.T) {
	repo := syncProject(t)
	story, wt := openStory(t, repo, "S-0001", "docs")
	commitFiles(t, wt, "feat: [S-0001] branch's guide", "docs/guide.md")
	commitFiles(t, repo.MainRoot, "docs: main's guide", "docs/guide.md")
	m := &stubMerger{t: t, wt: wt, can: true, fail: errors.New("disk full")}

	res, err := Sync(mergerOptions(syncOptions(repo, story), m))
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != StopConflicts || res.Merge != nil || !strings.Contains(res.MergerOff, "disk full") || !strings.Contains(res.Continue, "resolve each conflicting path") {
		t.Fatalf("result: %+v", res)
	}
	if data, _ := os.ReadFile(filepath.Join(wt, "docs/guide.md")); !strings.Contains(string(data), "<<<<<<<") || strings.Contains(string(data), "half recorded") {
		t.Errorf("git's conflict is not put back: %q", data)
	}
}

// ADR-0400 §2, §4: a rebase the sync continues once the first round is
// approved, which stops again on a later commit, opens the merge's next
// round, and is continued once that round is approved too.
func TestSyncRecordsALaterStopOfTheSameRebaseAsTheNextRound(t *testing.T) {
	repo := syncProject(t)
	story, wt := openStory(t, repo, "S-0001", "docs")
	commitFiles(t, wt, "feat: [S-0001] branch's guide", "docs/guide.md")
	commitFiles(t, wt, "feat: [S-0001] branch's guide again", "docs/guide.md")
	commitFiles(t, repo.MainRoot, "docs: main's guide", "docs/guide.md")
	m := &stubMerger{t: t, wt: wt, can: true}

	if res, err := Sync(mergerOptions(syncOptions(repo, story), m)); err != nil || res.Merge == nil || res.Merge.Round != 1 {
		t.Fatalf("first stop: %+v %v", res, err)
	}
	m.approve("main's guide and the branch's\n")
	res, err := Sync(mergerOptions(syncOptions(repo, story), m))
	if err != nil {
		t.Fatal(err)
	}
	if res.Synced || res.Stopped != StopConflicts || res.Merge == nil || res.Merge.Round != 2 || !res.Merge.Recorded || m.recorded != 2 || len(m.finished) != 0 {
		t.Fatalf("the later stop: %+v, merge %+v, recorded %d, finished %v", res, res.Merge, m.recorded, m.finished)
	}
	m.approve("main's guide and the branch's again\n")
	res, err = Sync(mergerOptions(syncOptions(repo, story), m))
	if err != nil {
		t.Fatal(err)
	}
	if !res.Synced || res.MergeFinished != MergeCompleted || !slices.Equal(m.finished, []string{MergeCompleted}) {
		t.Fatalf("once the second round is approved: %+v, finished %v", res, m.finished)
	}
	if ahead, _ := (execx.System{}).Run(wt, "git", "rev-list", "--count", "main..HEAD"); ahead != "2" {
		t.Errorf("the branch is %s commits ahead of main", ahead)
	}
}

// ADR-0400 §2: a merge left open when no rebase waits any more, as when
// someone ran git rebase --abort, is finished as aborted by the next sync,
// which then rebases afresh; one whose rebase was continued to its end
// outside the sync is finished as completed.
func TestSyncFinishesAMergeWhoseRebaseEndedOutsideIt(t *testing.T) {
	repo := syncProject(t)
	story, wt := openStory(t, repo, "S-0001", "docs")
	commitFiles(t, wt, "feat: [S-0001] branch's guide", "docs/guide.md")
	commitFiles(t, repo.MainRoot, "docs: main's guide", "docs/guide.md")
	m := &stubMerger{t: t, wt: wt, can: true}
	if res, err := Sync(mergerOptions(syncOptions(repo, story), m)); err != nil || res.Merge == nil {
		t.Fatalf("first stop: %+v %v", res, err)
	}
	git(t, wt, "rebase", "--abort")
	res, err := Sync(mergerOptions(syncOptions(repo, story), m))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(m.finished, []string{MergeAborted}) || res.MergeFinished != MergeAborted || res.Stopped != StopConflicts || res.Merge == nil || m.recorded != 2 {
		t.Fatalf("after the abort: %+v, finished %v, recorded %d", res, m.finished, m.recorded)
	}

	// continued to its end by hand
	write(t, wt, "docs/guide.md", "settled by hand\n")
	git(t, wt, "add", "docs/guide.md")
	git(t, wt, "-c", "core.editor=true", "rebase", "--continue")
	res, err = Sync(mergerOptions(syncOptions(repo, story), m))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(m.finished, []string{MergeAborted, MergeCompleted}) || res.MergeFinished != MergeCompleted || !res.Synced {
		t.Fatalf("after the continue by hand: %+v, finished %v", res, m.finished)
	}
}

// ADR-0400: a stop whose every file flai's three-way merge settled at once
// needs no one: the sync stages them and continues the rebase itself.
func TestSyncContinuesAStopTheMergeSettledWhole(t *testing.T) {
	repo := syncProject(t)
	story, wt := openStory(t, repo, "S-0001", "docs")
	commitFiles(t, wt, "feat: [S-0001] branch's guide", "docs/guide.md")
	commitFiles(t, repo.MainRoot, "docs: main's guide", "docs/guide.md")
	m := &stubMerger{t: t, wt: wt, can: true}
	o := mergerOptions(syncOptions(repo, story), m)
	record := o.Merger.Record
	o.Merger.Record = func() (MergeState, error) {
		st, err := record()
		m.approve("settled whole\n")
		st.Pending = nil
		return st, err
	}
	res, err := Sync(o)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Synced || res.Stopped != "" || res.Merge != nil || m.staged != 1 || !slices.Equal(m.finished, []string{MergeCompleted}) {
		t.Fatalf("result: %+v, staged %d, finished %v", res, m.staged, m.finished)
	}
	if got, _ := (execx.System{}).Run(wt, "git", "show", "HEAD:docs/guide.md"); got != "settled whole" {
		t.Errorf("docs/guide.md on the branch: %q", got)
	}
}
