package mergequeue

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/release"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// writeState writes data as the queue's state in cacheDir.
func writeState(t *testing.T, cacheDir, data string) {
	t.Helper()
	path := StatePath(cacheDir)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

// ADR-0173: the state is one file in the main checkout's .flai-cache.
func TestTheStateIsInTheCachesMergeQueueFolder(t *testing.T) {
	if got, want := StatePath("/p/.flai-cache"), filepath.Join("/p/.flai-cache", "merge-queue", "state.json"); got != want {
		t.Errorf("state path %s, want %s", got, want)
	}
}

// With no file the queue has nothing enqueued, no batch, and no outcomes,
// and that is no error.
func TestAMissingStateReadsAsEmpty(t *testing.T) {
	st, err := ReadState(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if st.Batch != nil || st.Enqueued == nil || len(st.Enqueued) != 0 || st.Outcomes == nil || len(st.Outcomes) != 0 {
		t.Errorf("state %+v, want empty lists and no batch", st)
	}
}

// The state holds the stories enqueued with who and when, the batch and its
// step, and each story's last outcome.
func TestTheStateReadsEnqueuedTheBatchAndTheOutcomes(t *testing.T) {
	dir := t.TempDir()
	writeState(t, dir, `{
  "enqueued": [{"story": "S-0002", "by": "orchestrator", "at": "2026-10-19T08:00:00Z"}, {"story": "S-0003", "by": "alex", "at": "2026-10-19T08:05:00Z"}],
  "batch": {"stories": ["S-0002", "S-0003"], "step": "verifying"},
  "outcomes": [{"story": "S-0001", "outcome": "landed", "at": "2026-10-19T07:00:00Z", "detail": "merged with S-0004"}]
}`)
	st, err := ReadState(dir)
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 10, 19, 8, 5, 0, 0, time.UTC)
	if len(st.Enqueued) != 2 || !reflect.DeepEqual(st.Enqueued[1], Enqueued{Story: "S-0003", By: "alex", At: at}) {
		t.Errorf("enqueued %+v", st.Enqueued)
	}
	if st.Batch == nil || strings.Join(st.Batch.Stories, ",") != "S-0002,S-0003" || st.Batch.Step != "verifying" {
		t.Errorf("batch %+v", st.Batch)
	}
	want := Outcome{Story: "S-0001", Outcome: "landed", At: time.Date(2026, 10, 19, 7, 0, 0, 0, time.UTC), Detail: "merged with S-0004"}
	if len(st.Outcomes) != 1 || st.Outcomes[0] != want {
		t.Errorf("outcomes %+v, want %+v", st.Outcomes, want)
	}
}

// Lists written as null, or left out, read as empty lists, so that every
// surface shows [] rather than null.
func TestTheStatesListsAreNeverNull(t *testing.T) {
	dir := t.TempDir()
	writeState(t, dir, `{"enqueued": null}`)
	st, err := ReadState(dir)
	if err != nil {
		t.Fatal(err)
	}
	if st.Enqueued == nil || st.Outcomes == nil || st.Batch != nil {
		t.Errorf("state %+v, want empty lists and no batch", st)
	}
}

// A malformed state is an error naming the file and what to do.
func TestAMalformedStateIsAnErrorNamingTheFile(t *testing.T) {
	dir := t.TempDir()
	writeState(t, dir, `{"enqueued": [`)
	_, err := ReadState(dir)
	if err == nil {
		t.Fatal("a malformed state read without error")
	}
	for _, says := range []string{StatePath(dir), "merge queue's state", "delete it"} {
		if !strings.Contains(err.Error(), says) {
			t.Errorf("error %q does not say %q", err, says)
		}
	}
}

// Update writes what fn leaves, and ReadState reads it back with the batch's
// branch, worktree, result, and drop, and the hold, under snake_case names.
func TestUpdateWritesTheStateReadStateReads(t *testing.T) {
	dir := t.TempDir()
	at := time.Date(2026, 10, 19, 9, 0, 0, 0, time.UTC)
	batch := &Batch{ID: "B-1", Branch: "merge-queue/B-1", Worktree: "/p/.flai-cache/merge-queue/B-1", Stories: []string{"S-0002"}, StartedAt: at, Step: "verify"}
	batch.Result = &Result{Passed: false, StoppedAt: "integration", Summary: "TestX failed", FinishedAt: at}
	batch.Dropped = &Dropped{Reason: "S-0002 was accepted by hand by alex", By: "alex", At: at}
	want := State{Enqueued: []Enqueued{{Story: "S-0002", By: "alex", At: at}}, Held: true, HeldBy: "alex", HeldAt: at, Batch: batch, Outcomes: []Outcome{}}
	got, err := Update(dir, func(s *State) error { *s = want; return nil })
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(StatePath(dir))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{`"held": true`, `"held_by"`, `"held_at"`, `"branch"`, `"worktree"`, `"started_at"`, `"stopped_at"`, `"finished_at"`, `"dropped"`, `"reason"`} {
		if !strings.Contains(string(data), name) {
			t.Errorf("the state file has no %s:\n%s", name, data)
		}
	}
	read, err := ReadState(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, st := range []State{got, read} {
		if !st.Held || st.HeldBy != "alex" || !st.HeldAt.Equal(at) || st.Batch == nil || *st.Batch.Result != *want.Batch.Result || *st.Batch.Dropped != *want.Batch.Dropped || st.Batch.Branch != "merge-queue/B-1" || st.Batch.Worktree == "" || !st.Batch.StartedAt.Equal(at) {
			t.Errorf("state %+v, batch %+v", st, st.Batch)
		}
	}
}

// A state with no hold and no result leaves those fields out of its file.
func TestAnUnheldStateLeavesTheHoldOut(t *testing.T) {
	dir := t.TempDir()
	if _, err := Update(dir, func(s *State) error { s.Enqueue("S-0001", "alex", time.Now()); return nil }); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(StatePath(dir))
	for _, name := range []string{"held", "preflight", "batch", "dropped"} {
		if strings.Contains(string(data), name) {
			t.Errorf("the state file has %s:\n%s", name, data)
		}
	}
}

// An error from fn writes nothing, and a state left as it was is not
// written: no file appears for either.
func TestUpdateWritesNothingOnAnErrorOrNoChange(t *testing.T) {
	dir := t.TempDir()
	refused := errors.New("refused")
	if _, err := Update(dir, func(s *State) error { s.Enqueue("S-0001", "alex", time.Now()); return refused }); !errors.Is(err, refused) {
		t.Errorf("err %v, want fn's", err)
	}
	if _, err := Update(dir, func(s *State) error { s.Dequeue("S-0001"); return nil }); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(StatePath(dir)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a state file was written: %v", err)
	}
}

// Concurrent writers each take the lock in turn, so that none loses
// another's write.
func TestConcurrentUpdatesLoseNoWrite(t *testing.T) {
	dir := t.TempDir()
	const writers = 16
	var wg sync.WaitGroup
	errs := make(chan error, writers)
	for i := range writers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := Update(dir, func(s *State) error {
				s.Enqueue(fmt.Sprintf("S-%04d", i+1), "alex", time.Now())
				return nil
			})
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	st, err := ReadState(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Enqueued) != writers {
		t.Errorf("%d enqueued, want %d: %+v", len(st.Enqueued), writers, st.Enqueued)
	}
}

// A malformed state is not overwritten: Update stops with ReadState's error.
func TestUpdateOfAMalformedStateIsAnError(t *testing.T) {
	dir := t.TempDir()
	writeState(t, dir, `{"enqueued": [`)
	if _, err := Update(dir, func(*State) error { return nil }); err == nil || !strings.Contains(err.Error(), "delete it") {
		t.Errorf("err %v, want ReadState's", err)
	}
}

// Enqueue keeps the first enqueuer, Dequeue reports a story not enqueued,
// and both match an ID however it is written.
func TestEnqueueAndDequeue(t *testing.T) {
	at := time.Date(2026, 10, 19, 9, 0, 0, 0, time.FixedZone("x", 3600))
	var s State
	if !s.Enqueue("S-0001", "alex", at) || s.Enqueue("s-1", "orchestrator", at.Add(time.Hour)) {
		t.Fatal("enqueue twice")
	}
	if e, ok := s.EnqueuedAs("S-1"); !ok || e.By != "alex" || e.At.Location() != time.UTC {
		t.Errorf("enqueued as %+v %v", e, ok)
	}
	if s.Dequeue("S-0002") || !s.Dequeue("s-0001") || len(s.Enqueued) != 0 {
		t.Errorf("dequeue: %+v", s.Enqueued)
	}
}

// S-0403: EnqueueEntry records the orchestrator's verified commit and
// evidence with the story, in UTC, and a second entry for it keeps the
// first's place and what it recorded; both are written to the state file.
func TestEnqueueEntryRecordsTheOrchestratorsEvidence(t *testing.T) {
	dir := t.TempDir()
	at := time.Date(2026, 10, 19, 9, 0, 0, 0, time.FixedZone("x", 3600))
	first := Enqueued{Story: "S-0001", By: "orchestrator", At: at, Verified: "4f1c2a9", Evidence: "Verdict: pass\n- 1: `cli/feature.go`"}
	if _, err := Update(dir, func(s *State) error {
		if !s.EnqueueEntry(first) || s.EnqueueEntry(Enqueued{Story: "s-1", By: "alex", At: at, Verified: "other", Evidence: "other"}) {
			t.Error("enqueue twice")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	st, err := ReadState(dir)
	if err != nil {
		t.Fatal(err)
	}
	first.At = at.UTC()
	if len(st.Enqueued) != 1 || !reflect.DeepEqual(st.Enqueued[0], first) || st.Enqueued[0].At.Location() != time.UTC {
		t.Errorf("enqueued %+v, want %+v", st.Enqueued, first)
	}
	data, err := os.ReadFile(StatePath(dir))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"verified": "4f1c2a9"`) || !strings.Contains(string(data), `"evidence": "Verdict: pass\n- 1: `+"`cli/feature.go`"+`"`) {
		t.Errorf("the state file does not record the verified commit and the evidence:\n%s", data)
	}
	var plain State
	plain.Enqueue("S-0002", "alex", at)
	if data, _ := json.Marshal(plain.Enqueued[0]); strings.Contains(string(data), "verified") || strings.Contains(string(data), "evidence") {
		t.Errorf("an enqueue by anyone else records neither: %s", data)
	}
}

// Hold records who held the queue and when, a second hold keeps the first,
// and Resume clears it.
func TestHoldAndResume(t *testing.T) {
	at := time.Date(2026, 10, 19, 9, 0, 0, 0, time.UTC)
	var s State
	if s.Resume() {
		t.Error("resumed a queue not held")
	}
	if !s.Hold("alex", at) || s.Hold("orchestrator", at.Add(time.Hour)) || s.HeldBy != "alex" || !s.HeldAt.Equal(at) {
		t.Errorf("hold: %+v", s)
	}
	if !s.Resume() || s.Held || s.HeldBy != "" || !s.HeldAt.IsZero() {
		t.Errorf("resume: %+v", s)
	}
}

// RecordOutcome keeps one outcome per story, the last.
func TestRecordOutcomeReplacesTheStorysLast(t *testing.T) {
	at := time.Date(2026, 10, 19, 9, 0, 0, 0, time.UTC)
	s := State{Outcomes: []Outcome{{Story: "S-0001", Outcome: "landed", At: at}, {Story: "S-0002", Outcome: "landed", At: at}}}
	s.RecordOutcome(Outcome{Story: "S-1", Outcome: "failed", At: at.Add(time.Hour)})
	if len(s.Outcomes) != 2 || s.Outcomes[0].Story != "S-0002" || s.Outcomes[1].Outcome != "failed" {
		t.Errorf("outcomes %+v", s.Outcomes)
	}
}

// DropBatchHolding drops only a batch that holds the story, and only once.
func TestDropBatchHolding(t *testing.T) {
	at := time.Date(2026, 10, 19, 9, 0, 0, 0, time.UTC)
	s := State{Batch: &Batch{Stories: []string{"S-0001", "S-0002"}, Step: "verify"}}
	if s.DropBatchHolding("S-0003", "x", "alex", at) || s.Batch.Dropped != nil {
		t.Error("dropped a batch that does not hold the story")
	}
	if !s.DropBatchHolding("S-2", "why", "alex", at) || *s.Batch.Dropped != (Dropped{Reason: "why", By: "alex", At: at}) {
		t.Errorf("dropped %+v", s.Batch.Dropped)
	}
	if s.DropBatchHolding("S-0001", "again", "bo", at) || s.Batch.Dropped.Reason != "why" {
		t.Error("dropped a batch twice")
	}
	var none State
	if none.DropBatchHolding("S-0001", "x", "alex", at) {
		t.Error("dropped no batch")
	}
}

// ADR-0173: a story accepted by hand leaves the queue, the batch that holds
// it is dropped saying so, and its outcome is recorded; a story not in the
// queue writes no state.
func TestAcceptedByHandLeavesTheQueueAndDropsTheBatch(t *testing.T) {
	at := time.Date(2026, 10, 19, 9, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	if _, err := AcceptedByHand(dir, "S-0001", "alex", at); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(StatePath(dir)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a story not in the queue wrote a state: %v", err)
	}
	writeState(t, dir, `{"enqueued": [{"story": "S-0001", "by": "orchestrator", "at": "2026-10-19T08:00:00Z"}, {"story": "S-0002", "by": "alex", "at": "2026-10-19T08:05:00Z"}],
  "batch": {"stories": ["S-0001", "S-0002"], "step": "verify"}}`)
	st, err := AcceptedByHand(dir, "S-0001", "alex", at)
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Enqueued) != 1 || st.Enqueued[0].Story != "S-0002" {
		t.Errorf("enqueued %+v", st.Enqueued)
	}
	if st.Batch == nil || st.Batch.Dropped == nil || *st.Batch.Dropped != (Dropped{Reason: "S-0001 was accepted by hand by alex", By: "alex", At: at}) {
		t.Errorf("batch %+v", st.Batch)
	}
	want := Outcome{Story: "S-0001", Outcome: OutcomeAcceptedByHand, At: at, Detail: "accepted by hand by alex"}
	if len(st.Outcomes) != 1 || st.Outcomes[0] != want {
		t.Errorf("outcomes %+v, want %+v", st.Outcomes, want)
	}
	if read, _ := ReadState(dir); len(read.Enqueued) != 1 || read.Batch.Dropped == nil {
		t.Errorf("not written: %+v", read)
	}
}

// A refusal names every reason by kind after its sentence.
func TestARefusalNamesEachReason(t *testing.T) {
	r := &Refusal{Story: "S-0002", Text: "S-0002 is not enqueued", Reasons: []Reason{{Kind: KindVerifyMissing, Text: "no verify"}, {Kind: KindThreadOpen, Text: "TH-1 open"}}}
	if got := r.Error(); got != "S-0002 is not enqueued: verify_missing: no verify; thread_open: TH-1 open" {
		t.Errorf("refusal %q", got)
	}
	if got := (&Refusal{Text: "nothing to remove"}).Error(); got != "nothing to remove" {
		t.Errorf("refusal %q", got)
	}
}

// ADR-0402: a refusal's actions are its own, then its reasons', each once,
// and its JSON names them all as actions, which the host API serves; its
// words are as they were.
func TestARefusalCarriesItsActionsAndItsReasons(t *testing.T) {
	r := &Refusal{Story: "S-0002", Text: "S-0002 is not enqueued", Acts: []actions.Action{actions.Accept("S-0002")}, Reasons: []Reason{
		{Kind: KindVerifyMissing, Text: "no verify", Actions: []actions.Action{actions.CloseOut("S-0002")}},
		{Kind: KindVerifyStale, Text: "stale", Actions: []actions.Action{actions.CloseOut("S-0002")}},
		{Kind: KindKluster, Text: "not deployed", Actions: []actions.Action{actions.Deploy("S-0002")}},
	}}
	want := []actions.Action{actions.Accept("S-0002"), actions.CloseOut("S-0002"), actions.Deploy("S-0002")}
	if got := r.Actions(); !reflect.DeepEqual(got, want) {
		t.Errorf("actions %+v, want %+v", got, want)
	}
	if got := r.Error(); got != "S-0002 is not enqueued: verify_missing: no verify; verify_stale: stale; kluster: not deployed" {
		t.Errorf("refusal %q", got)
	}
	raw, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var data struct {
		Actions []actions.Action `json:"actions"`
	}
	if err := json.Unmarshal(raw, &data); err != nil || len(data.Actions) != 3 || data.Actions[0].Method != "accept.run" || data.Actions[1].Method != "verify.run" || data.Actions[2].Method != "kluster.deploy" {
		t.Errorf("the refusal's JSON names actions %+v (%v), want accept.run, verify.run, kluster.deploy: %s", data.Actions, err, raw)
	}
	if raw, _ := json.Marshal(&Refusal{Text: "nothing to remove"}); strings.Contains(string(raw), "actions") {
		t.Errorf("a refusal with no actions names none: %s", raw)
	}
}

// B95: under pull-request acceptance an enqueue is refused with the story's
// acceptance as its action.
func TestUnderPullRequestAcceptanceTheEnqueueOffersTheAcceptance(t *testing.T) {
	repo := project(t, "pull-request")
	var refused *Refusal
	_, err := Add(scriptedGit{}, repo, "S-0001", "alex", t1)
	if !errors.As(err, &refused) || !strings.HasSuffix(refused.Text, "accept it with flai accept S-0001") {
		t.Fatalf("enqueue under pull-request acceptance: %v; want it refused", err)
	}
	if got := refused.Actions(); !reflect.DeepEqual(got, []actions.Action{actions.Accept("S-0001")}) {
		t.Errorf("the refusal carries %+v, want accept.run of S-0001", got)
	}
}

// B2: the steps LaneHeldText names are the story's move into the lane, its
// acceptance there, and the queue resumed.
func TestTheLaneHeldOffersTheMoveTheAcceptanceAndTheResume(t *testing.T) {
	lane := workflow.Lane{State: "validating", Approve: "review"}
	got := LaneHeldActions("S-0003", lane)
	if len(got) != 3 {
		t.Fatalf("actions %+v, want three", got)
	}
	if a := got[0]; a.Method != "item.move" || a.Params["id"] != "S-0003" || a.Params["to"] != "validating" || a.Follow.Kind != actions.FollowLane {
		t.Errorf("the move %+v, want item.move of S-0003 to validating, followed in the lane", a)
	}
	if !reflect.DeepEqual(got[1], actions.Accept("S-0003")) || !reflect.DeepEqual(got[2], actions.ResumeQueue()) {
		t.Errorf("then %+v, want accept.run of S-0003 and queue.hold held false", got[1:])
	}
	text := LaneHeldText("S-0003", lane, "")
	for _, w := range []string{"flai move S-0003 validating", "flai accept S-0003", "flai queue resume"} {
		if !strings.Contains(text, w) {
			t.Errorf("the words %q no longer say %q", text, w)
		}
	}
}

// ADR-0234: the preflight's hold is a field of its own, written and read back
// with each finding, apart from the operator's hold: flai queue hold and
// resume leave it as it is.
func TestThePreflightHoldRoundTripsAndTheOperatorsHoldLeavesIt(t *testing.T) {
	repo := project(t, "")
	dir := repo.CacheDir()
	open := &PreflightHold{Since: t0, Main: "c0ffee", Findings: []verify.FileFinding{
		{Tier: "markdown", Checkout: verify.CheckoutMain, Path: "wip/notes/n.md", Line: 3, Column: 7, Level: "error", Rule: "MD051", Alias: "link-fragments", Message: "Link fragments should be valid"},
	}}
	if _, err := Update(dir, func(s *State) error { s.Preflight = open; return nil }); err != nil {
		t.Fatal(err)
	}
	read := func() State {
		t.Helper()
		st, err := ReadState(dir)
		if err != nil {
			t.Fatal(err)
		}
		return st
	}
	if st := read(); !st.PreflightHeld() || !reflect.DeepEqual(st.Preflight, open) || st.Held {
		t.Fatalf("read back %+v, want %+v and the operator's hold off", st.Preflight, open)
	}
	if ch, err := Hold(repo, "alex", t1); err != nil || !ch.Changed {
		t.Fatalf("hold: %+v, %v", ch, err)
	}
	if st := read(); !st.Held || !reflect.DeepEqual(st.Preflight, open) {
		t.Errorf("the operator's hold changed the preflight's: %+v", st.Preflight)
	}
	if ch, err := Resume(repo, "alex", t1); err != nil || !ch.Changed {
		t.Fatalf("resume: %+v, %v", ch, err)
	}
	if st := read(); st.Held || !reflect.DeepEqual(st.Preflight, open) {
		t.Errorf("flai queue resume cleared or changed the preflight's hold: %+v", st.Preflight)
	}
}

// ADR-0311: the cause on a preflight hold, how far the running flai is
// behind main's flai sub-project and why the second check did not settle
// it, is written flat under flai_behind and read back as it was.
func TestThePreflightHoldsCauseRoundTrips(t *testing.T) {
	dir := t.TempDir()
	behind := &FlaiBehind{Behind: release.Behind{Running: "1.99.0", Commit: "abc1234", By: "commit", From: "abc1234", Main: "c0ffee", Path: "flai",
		Commits: 3, Newest: "1.99.0", Message: "flai 1.99.0 lacks 3 commits"}, Why: "the manifest names no flai.command"}
	hold := &PreflightHold{Since: t0, Main: "c0ffee", Thread: "TH-0001", FlaiBehind: behind, Findings: []verify.FileFinding{
		{Tier: PreflightCheckTier, Checkout: verify.CheckoutMain, Path: "design/workflows/roles/story.md", Line: 1, Level: "error", Rule: "roles.file", Message: "not a role file"},
	}}
	if _, err := Update(dir, func(s *State) error { s.Preflight = hold; return nil }); err != nil {
		t.Fatal(err)
	}
	st, err := ReadState(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(st.Preflight, hold) {
		t.Errorf("read back %+v, want %+v", st.Preflight, hold)
	}
	data, err := os.ReadFile(StatePath(dir))
	if err != nil {
		t.Fatal(err)
	}
	var raw struct {
		Preflight struct {
			FlaiBehind map[string]any `json:"flai_behind"`
		} `json:"preflight"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]any{"running": "1.99.0", "path": "flai", "commits": float64(3), "why": "the manifest names no flai.command"} {
		if got := raw.Preflight.FlaiBehind[key]; got != want {
			t.Errorf("flai_behind.%s is %v, want %v, in %s", key, got, want, data)
		}
	}
}

// SetPreflightThread records the thread on the preflight's hold, and sets
// nothing while the preflight does not hold the queue.
func TestSetPreflightThread(t *testing.T) {
	dir := t.TempDir()
	if set, err := SetPreflightThread(dir, "TH-0001"); err != nil || set {
		t.Errorf("set %v, %v with no hold; want nothing set", set, err)
	}
	if _, err := os.Stat(StatePath(dir)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a thread with no hold wrote the state: %v", err)
	}
	if _, err := Update(dir, func(s *State) error {
		s.Preflight = &PreflightHold{Since: t0, Findings: []verify.FileFinding{{Path: "wip/notes/n.md", Rule: "MD051"}}}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if set, err := SetPreflightThread(dir, "TH-0001"); err != nil || !set {
		t.Fatalf("set %v, %v; want the thread set", set, err)
	}
	if st, err := ReadState(dir); err != nil || st.Preflight == nil || st.Preflight.Thread != "TH-0001" {
		t.Errorf("state %+v, %v; want the hold's thread TH-0001", st.Preflight, err)
	}
}

// S-0868: a state file an older flai wrote with an entry's keep_removals,
// which the queue no longer reads, reads without error, the entry as it was
// enqueued, and the state's next change drops the field.
func TestAStateWithAnOlderFlaisKeepRemovalsReads(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Dir(StatePath(dir)), 0o755); err != nil {
		t.Fatal(err)
	}
	old := `{"enqueued": [{"story": "S-0001", "by": "orchestrator", "at": "2026-11-27T09:00:00Z", "verified": "4f1c2a9", "evidence": "Verdict: pass", "keep_removals": [{"path": "docs/guide.md", "reason": "rewritten"}]}]}`
	if err := os.WriteFile(StatePath(dir), []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := ReadState(dir)
	if err != nil {
		t.Fatalf("a state with keep_removals must read: %v", err)
	}
	if en, ok := st.EnqueuedAs("S-0001"); !ok || en.By != "orchestrator" || en.Verified != "4f1c2a9" || en.Evidence != "Verdict: pass" {
		t.Errorf("S-0001 read back %+v, want it enqueued as it was", en)
	}
	if _, err := Update(dir, func(s *State) error {
		s.Enqueue("S-0002", "alex", time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC))
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(StatePath(dir))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "keep_removals") {
		t.Errorf("the state written again must drop keep_removals:\n%s", data)
	}
}

// ADR-0394 §3: under the validating lane an approval is the enqueue of a
// story in review, kept with who gave it; a story in the lane already is
// refused, naming the lane, and one in progress is refused, naming review.
func TestUnderTheLaneAnApprovalOfAStoryInReviewIsKept(t *testing.T) {
	repo := runBoard(t, project(t, ""), laneBoard)
	g := scriptedGit{}
	inReview, _ := story(t, repo, "In review", []bool{true}, t0.Add(time.Hour))
	inLane, _ := story(t, repo, "In the lane", []bool{true}, t0.Add(time.Hour))
	moveTo(t, repo, inLane, "validating", t0.Add(2*time.Hour))
	working, _ := story(t, repo, "Working", []bool{true})
	for _, s := range []*workitem.Item{inReview, inLane, working} {
		passed(t, repo, g, s.ID, "c0ffee"+s.ID)
	}

	ch, err := AddWith(g, repo, inReview.ID, "orchestrator", t1, AddOptions{Verified: "c0ffee" + inReview.ID, Evidence: "Verdict: pass"})
	if err != nil || !ch.Changed {
		t.Fatalf("approve %s in review: %+v, %v; want it kept", inReview.ID, ch, err)
	}
	if en, ok := ch.State.EnqueuedAs(inReview.ID); !ok || en.By != "orchestrator" || !en.At.Equal(t1) || en.Verified != "c0ffee"+inReview.ID {
		t.Errorf("%s approved as %+v, want by the orchestrator at %s with its verified commit", inReview.ID, en, t1)
	}

	var refused *Refusal
	_, err = Add(g, repo, inLane.ID, "alex", t1)
	if !errors.As(err, &refused) || !strings.Contains(refused.Text, "in the validating lane validating already") {
		t.Errorf("approve %s in the lane: %v; want it refused, naming the lane", inLane.ID, err)
	}
	_, err = Add(g, repo, working.ID, "alex", t1)
	want := working.ID + " is not enqueued: the merge queue takes a story in review, and " + working.ID + " is in-progress; move it to review once its work is done"
	if !errors.As(err, &refused) || refused.Text != want {
		t.Errorf("approve %s in progress: %v; want the refusal %q", working.ID, err, want)
	}
	st, err := ReadState(repo.CacheDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Enqueued) != 1 {
		t.Errorf("enqueued %+v, want %s alone", st.Enqueued, inReview.ID)
	}
}

// ADR-0394 §10: on S-0815's board, whose integration state has no limit, so
// no lane, flai queue add takes a story in integration, the state the
// acceptance leaves from, and refuses one in review, naming integration, as
// before.
func TestWithNoLaneAddTakesAStoryTheAcceptanceLeavesFrom(t *testing.T) {
	repo := runBoard(t, project(t, ""), suitesBoard)
	g := scriptedGit{}
	inReview, _ := story(t, repo, "In review", []bool{true}, t0.Add(time.Hour))
	integrating, _ := story(t, repo, "Integrating", []bool{true}, t0.Add(time.Hour))
	moveTo(t, repo, integrating, "integration", t0.Add(2*time.Hour))
	for _, s := range []*workitem.Item{inReview, integrating} {
		passed(t, repo, g, s.ID, "c0ffee"+s.ID)
	}
	var refused *Refusal
	_, err := Add(g, repo, inReview.ID, "alex", t1)
	want := inReview.ID + " is not enqueued: the merge queue takes a story in integration, and " + inReview.ID + " is review; move it to integration once its work is done"
	if !errors.As(err, &refused) || refused.Text != want {
		t.Errorf("add %s in review: %v; want the refusal %q", inReview.ID, err, want)
	}
	if ch, err := Add(g, repo, integrating.ID, "alex", t1); err != nil || !ch.Changed {
		t.Errorf("add %s in integration: %+v, %v; want it enqueued", integrating.ID, ch, err)
	}
}

// ADR-0394 §5: the lane runs the landing's preflight before a pull as the
// queue does before a batch: a finding records the hold in the queue's state
// and holds the pull, and a clean look clears it; with no pull to make and
// no hold, the preflight does not run.
func TestPreflightLookHoldsTheLanesPullInTheQueuesState(t *testing.T) {
	repo := project(t, "")
	g := scriptedGit{}
	g.script("main", "rev-parse", "--abbrev-ref", "HEAD")
	g.script("m1", "rev-parse", "--verify", "--quiet", "refs/heads/main^{commit}")
	var report PreflightReport
	runs := 0
	d := Deps{Runner: g, Now: func() time.Time { return t1 }, Preflight: func(context.Context, *workitem.Repo) (PreflightReport, error) {
		runs++
		return report, nil
	}}
	look := func(pulling bool) (bool, State) {
		t.Helper()
		ok, err := PreflightLook(context.Background(), d, repo, pulling)
		if err != nil {
			t.Fatal(err)
		}
		st, err := ReadState(repo.CacheDir())
		if err != nil {
			t.Fatal(err)
		}
		return ok, st
	}
	if ok, _ := look(false); !ok || runs != 0 {
		t.Fatalf("no pull, no hold: may pull %v after %d preflights, want true after none", ok, runs)
	}
	report.Findings = []verify.FileFinding{{Tier: "lint", Checkout: verify.CheckoutMain, Path: "a.md", Message: "x"}}
	if ok, st := look(true); ok || st.Preflight == nil || !st.Preflight.Since.Equal(t1) || st.Preflight.Main != "m1" {
		t.Fatalf("a finding: may pull %v, hold %+v; want the pull held since %s at main m1", ok, st.Preflight, t1)
	}
	report.Findings = nil
	if ok, st := look(false); !ok || st.Preflight != nil || runs != 2 {
		t.Fatalf("main clean: may pull %v, hold %+v after %d preflights; want the hold cleared by a second", ok, st.Preflight, runs)
	}
}

// ADR-0399, S-1026: under the validating lane the operator's approval of a
// story whose flai verify has not finished at the head of its branch is kept,
// with what the lane waits for, and the story stays ineligible, so the lane
// does not pull it. A verify that failed refuses the approval, as does an
// unfinished one the enqueue the orchestrator vouches for, and any enqueue in
// a workflow with no lane.
func TestUnderTheLaneTheOperatorsApprovalDoesNotWaitForTheVerify(t *testing.T) {
	repo := runBoard(t, project(t, ""), laneBoard)
	g := scriptedGit{}
	missing, _ := story(t, repo, "Missing", []bool{true}, t0.Add(time.Hour))
	stale, _ := story(t, repo, "Stale", []bool{true}, t0.Add(time.Hour))
	passed(t, repo, g, stale.ID, "0ld")
	g.head(stale.ID, "n3w")
	failed, _ := story(t, repo, "Failed", []bool{true}, t0.Add(time.Hour))
	if err := verify.SaveReport(repo, verify.Report{Story: failed.ID, Commit: "bad", StoppedAt: "go-test"}); err != nil {
		t.Fatal(err)
	}
	g.head(failed.ID, "bad")

	var refused *Refusal
	vouch := AddOptions{Verified: "c0ffee", Evidence: "Verdict: pass", Vouch: func(*workitem.Item) error { return nil }}
	if _, err := AddWith(g, repo, missing.ID, "orchestrator", t1, vouch); !errors.As(err, &refused) || len(refused.Reasons) != 1 || refused.Reasons[0].Kind != KindVerifyMissing {
		t.Errorf("the orchestrator's approval with no verify: %v; want it refused as %s", err, KindVerifyMissing)
	}
	for id, kind := range map[string]string{missing.ID: KindVerifyMissing, stale.ID: KindVerifyStale} {
		ch, err := Add(g, repo, id, "alex", t1)
		if err != nil || !ch.Changed || len(ch.Waits) != 1 || ch.Waits[0].Kind != kind {
			t.Errorf("approve %s: %+v, %v; want it kept, waiting for %s", id, ch, err, kind)
		}
	}
	if _, err := Add(g, repo, failed.ID, "alex", t1); !errors.As(err, &refused) || len(refused.Reasons) != 1 || refused.Reasons[0].Kind != KindVerifyFailed {
		t.Errorf("approve %s, its verify failed: %v; want it refused as %s", failed.ID, err, KindVerifyFailed)
	}
	q := compute(t, g, repo)
	if len(q.Eligible) != 0 || len(q.Approvals()) != 2 {
		t.Errorf("eligible %v, approvals %+v; want none eligible and two approved", ids(q.Eligible), q.Approvals())
	}

	batched := project(t, "")
	unverified, _ := story(t, batched, "Unverified", []bool{true}, t0.Add(time.Hour))
	if _, err := Add(g, batched, unverified.ID, "alex", t1); !errors.As(err, &refused) || refused.Reasons[0].Kind != KindVerifyMissing {
		t.Errorf("enqueue with no lane and no verify: %v; want it refused as %s", err, KindVerifyMissing)
	}
}
