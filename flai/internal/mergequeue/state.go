package mergequeue

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/atomicfile"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/filelock"
	"github.com/bytepunx/system-flow/flai/internal/release"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// State is the merge queue's state file (ADR-0173): what is enqueued,
// whether the queue is held, by the operator or by its preflight, the batch
// under verification, and each story's
// last outcome. Update is its only writer.
type State struct {
	// Enqueued are the stories enqueued, in the order they were.
	Enqueued []Enqueued `json:"enqueued"`
	// Held says the queue builds no batch until it is resumed, and HeldBy
	// and HeldAt, in UTC, who held it and when.
	Held   bool      `json:"held,omitempty"`
	HeldBy string    `json:"held_by,omitempty"`
	HeldAt time.Time `json:"held_at,omitzero"`
	// Preflight is the hold of the landing's preflight on what it found on
	// the main checkout (ADR-0234), apart from Held: flai queue hold and
	// resume leave it, and the look that finds main clean clears it; nil
	// while it does not hold the queue.
	Preflight *PreflightHold `json:"preflight,omitempty"`
	// Batch is the batch under verification; nil when there is none.
	Batch *Batch `json:"batch,omitempty"`
	// Outcomes are each story's last outcome, one per story.
	Outcomes []Outcome `json:"outcomes"`
}

// PreflightHold is the queue held by the landing's preflight (ADR-0234):
// when the hold began, in UTC, the main branch's head when the preflight
// last found something, each finding, and the thread flai serve opened to
// the operator for it.
type PreflightHold struct {
	Since time.Time `json:"since"`
	Main  string    `json:"main,omitempty"`
	// Findings are what holds the queue, each with its file, line, rule,
	// and message, in the main checkout.
	Findings []verify.FileFinding `json:"findings"`
	// Thread is the ID of the one thread flai serve opens to the operator
	// for the hold; "" until it is opened.
	Thread string `json:"thread,omitempty"`
	// FlaiBehind is why the findings may be the running flai's rather than
	// the files' (ADR-0311), as the last look found it; nil when the
	// running flai is not behind main's flai sub-project, or a flai built
	// from main confirmed them.
	FlaiBehind *FlaiBehind `json:"flai_behind,omitempty"`
}

// FlaiBehind is why the preflight's findings may be the running flai's
// rather than the files' (ADR-0311): how far the running flai is behind
// main's flai sub-project, and why checking main again with a flai built
// from main did not settle them.
type FlaiBehind struct {
	release.Behind
	// Why says why the second check did not settle the findings: the
	// manifest names no flai.command, the command gave no result, or the
	// flai it runs is behind main too.
	Why string `json:"why"`
}

// PreflightHeld reports whether the landing's preflight holds the queue.
func (s *State) PreflightHeld() bool { return s.Preflight != nil }

// SetPreflightThread records thread as the thread opened for the preflight
// hold in the queue's state in cacheDir, and reports false, changing
// nothing, when the preflight does not hold the queue.
func SetPreflightThread(cacheDir, thread string) (bool, error) {
	set := false
	_, err := Update(cacheDir, func(s *State) error {
		if s.Preflight != nil {
			s.Preflight.Thread, set = thread, true
		}
		return nil
	})
	return set, err
}

// Enqueued is a story enqueued: who enqueued it and when, in UTC, and, when
// the orchestrator enqueued it under accept_reviews, what it vouched for the
// story with (ADR-0093), which the queue lands the story with.
type Enqueued struct {
	Story string    `json:"story"`
	By    string    `json:"by"`
	At    time.Time `json:"at"`
	// Verified is the commit the orchestrator's verifier checked, the head of
	// the story's branch when it was enqueued, as given; "" for anyone else.
	Verified string `json:"verified,omitempty"`
	// Evidence is the orchestrator's evidence, a Verdict: line and one
	// "- <n>: <files>" item per ticked criterion, as given; "" for anyone else.
	Evidence string `json:"evidence,omitempty"`
}

// Batch is the batch under verification: its stories, in the order they are
// rebased, the branch and worktree it is built in, when it started, the step
// it is at, its result once verified, and why it was dropped, when it was.
type Batch struct {
	ID       string `json:"id,omitempty"`
	Branch   string `json:"branch,omitempty"`
	Worktree string `json:"worktree,omitempty"`
	// Base is the main branch's commit the batch was built on.
	Base    string   `json:"base,omitempty"`
	Stories []string `json:"stories"`
	// Suites are the suites the batch and its bisection run: [all] for
	// every suite, the list the workflow's verify_at.batch gives, or none,
	// [], for a workflow that names no suite for the batch (ADR-0312 §6);
	// nil for a batch recorded before batches named their suites, which ran
	// every suite.
	Suites []string `json:"suites"`
	// LeftOut are the stories selected for the batch whose rebase onto it
	// stopped, in the order they were selected.
	LeftOut []LeftOut `json:"left_out,omitempty"`
	// StartedAt is when the batch was built, in UTC.
	StartedAt time.Time `json:"started_at,omitzero"`
	Step      string    `json:"step"`
	// Result is the batch's verification once it finished; nil before.
	Result *Result `json:"result,omitempty"`
	// Dropped is why the batch was dropped, by whom and when; nil while it
	// was not.
	Dropped *Dropped `json:"dropped,omitempty"`
	// Heads are each story's heads, in the order rebased; Bisect is the
	// bisection of a batch that failed, and Landing the landing of the
	// stories it lets land, each nil until it begins (S-0400).
	Heads   []Head   `json:"heads,omitempty"`
	Bisect  *Bisect  `json:"bisect,omitempty"`
	Landing *Landing `json:"landing,omitempty"`
	// Stalled is the landing waiting on main (ADR-0234): one of its
	// acceptances failed while the preflight found the main checkout not
	// clean, so the batch is kept, with its landing and its heads, and lands
	// on from the commits it verified once a look finds main clean; nil
	// while the landing does not wait.
	Stalled *Stalled `json:"stalled,omitempty"`
}

// Stalled is a batch's landing waiting on main (ADR-0234): the story whose
// acceptance failed on the main checkout's state, what the acceptance said,
// and when, in UTC.
type Stalled struct {
	Story  string    `json:"story"`
	Reason string    `json:"reason"`
	At     time.Time `json:"at"`
}

// LeftOut is a story left out of a batch, left out, waiting, or sent back,
// and the paths its rebase onto the batch stopped on, none when it stopped
// on no conflict.
type LeftOut struct {
	Story string   `json:"story"`
	Paths []string `json:"paths,omitempty"`
}

// Result is a batch's verification: whether it passed, the step or test
// tier it stopped at when it did not, its findings in short and in full,
// when it finished, in UTC, and the folder its tiers' whole output was kept
// in.
type Result struct {
	Passed    bool   `json:"passed"`
	StoppedAt string `json:"stopped_at,omitempty"`
	Summary   string `json:"summary,omitempty"`
	// Findings are the failing tier's findings as flai verify prints them
	// under it, every line of each, a plain tier's failure lines and the tail
	// of its output among them, cut to findingsMax characters; "" when it
	// passed, its tiers could not run, or the failing tier had none.
	Findings   string    `json:"findings,omitempty"`
	FinishedAt time.Time `json:"finished_at"`
	// Log is the folder, relative to the project's root and slash-separated,
	// holding a <tier>.log of each tier that ran, as BatchLogs names it for
	// the batch and a step-<n> folder below it for its bisection's n-th step;
	// "" when nothing was written there.
	Log string `json:"log,omitempty"`
}

// Dropped is why a batch was dropped, who dropped it, and when, in UTC.
type Dropped struct {
	Reason string    `json:"reason"`
	By     string    `json:"by"`
	At     time.Time `json:"at"`
}

// Outcome is a story's last outcome in the queue, when it came, in UTC, and
// what it came to in a sentence.
type Outcome struct {
	Story   string    `json:"story"`
	Outcome string    `json:"outcome"`
	At      time.Time `json:"at"`
	Detail  string    `json:"detail,omitempty"`
	// Base and Head are, for a story left out of a batch, waiting, or sent
	// back, the main branch's commit the batch was built on and the story's
	// head then.
	Base string `json:"base,omitempty"`
	Head string `json:"head,omitempty"`
}

// OutcomeAcceptedByHand is the outcome of a story in the queue that someone
// accepted with flai accept rather than the queue landing it.
const OutcomeAcceptedByHand = "accepted_by_hand"

// OutcomeWaiting is the outcome of a story selected for a batch whose rebase
// onto it stopped on paths inside the manifest's claims.shared alone that the
// merge steps could not settle: it is left out of the batch, stays enqueued,
// is shown waiting with the paths, and is never sent back for them
// (ADR-0175).
const OutcomeWaiting = "waiting"

// OutcomeSentBack is the outcome of a story selected for a batch whose rebase
// onto it stopped on a path outside claims.shared that no story ahead in the
// batch changed, a conflict with the main branch itself: it is sent back to
// in-progress with the paths as the reason and leaves the queue (ADR-0175).
const OutcomeSentBack = "sent_back"

// lockWait is how long Update waits for another writer of the state, flai
// serve's loop or a shell's flai queue, to finish with it.
const lockWait = 10 * time.Second

// StatePath is where the queue's state is in the cache folder cacheDir, the
// main checkout's .flai-cache.
func StatePath(cacheDir string) string {
	return filepath.Join(cacheDir, "merge-queue", "state.json")
}

// BatchLogs is the folder, in the cache folder cacheDir, that the tiers of
// the batch with the ID id write their whole output to, beside the queue's
// state, so that it outlives the batch's worktree.
func BatchLogs(cacheDir, id string) string {
	return filepath.Join(cacheDir, "merge-queue", "batches", id)
}

// ReadState is the queue's state in cacheDir: empty, with no batch and no
// outcomes, when there is no file.
func ReadState(cacheDir string) (State, error) {
	empty := State{Enqueued: []Enqueued{}, Outcomes: []Outcome{}}
	path := StatePath(cacheDir)
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return empty, nil
	}
	if err != nil {
		return empty, fmt.Errorf("read the merge queue's state at %s: %w; check that the project's .flai-cache is readable", path, err)
	}
	st := empty
	if err := json.Unmarshal(data, &st); err != nil {
		return empty, fmt.Errorf("read the merge queue's state at %s: %w; fix the file, or delete it to empty the queue, and enqueue its stories again", path, err)
	}
	st.fill()
	return st, nil
}

// Update reads the queue's state in cacheDir under a lock beside it, lets fn
// change it, and writes what fn leaves in one step, so that flai serve and a
// shell never write the state at once and no write is lost. An error from fn
// writes nothing and is returned as it is; a state fn leaves as it was is
// not written. A write appends its Events to the event log; one it cannot
// append is logged at warn, and the write stands.
func Update(cacheDir string, fn func(*State) error) (State, error) {
	path := StatePath(cacheDir)
	unlock, err := filelock.Lock(path+".lock", lockWait)
	if err != nil {
		return State{}, fmt.Errorf("write the merge queue's state at %s: %w", path, err)
	}
	defer unlock()
	st, err := ReadState(cacheDir)
	if err != nil {
		return State{}, err
	}
	before, err := json.Marshal(st)
	if err != nil {
		return State{}, fmt.Errorf("write the merge queue's state at %s: %w", path, err)
	}
	if err := fn(&st); err != nil {
		return State{}, err
	}
	st.fill()
	after, err := json.Marshal(st)
	if err != nil {
		return State{}, fmt.Errorf("write the merge queue's state at %s: %w", path, err)
	}
	if bytes.Equal(before, after) {
		return st, nil
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return State{}, fmt.Errorf("write the merge queue's state at %s: %w", path, err)
	}
	if err := atomicfile.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		return State{}, fmt.Errorf("write the merge queue's state at %s: %w; check that the project's .flai-cache is writable", path, err)
	}
	if err := logEvents(cacheDir, before, st, time.Now()); err != nil {
		slog.Default().Warn("merge queue events not logged", "component", "mergequeue", "path", EventsPath(cacheDir),
			"detail", "the state was written, but the events of this write are missing from the event log, so the queue's measures undercount them", "err", err)
	}
	return st, nil
}

// fill makes the state's lists empty rather than null, so that every
// surface shows [].
func (s *State) fill() {
	if s.Enqueued == nil {
		s.Enqueued = []Enqueued{}
	}
	if s.Outcomes == nil {
		s.Outcomes = []Outcome{}
	}
}

// EnqueuedAs is story's place in the queue, who enqueued it and when, and
// whether it is enqueued.
func (s *State) EnqueuedAs(story string) (Enqueued, bool) {
	for _, e := range s.Enqueued {
		if sameStory(e.Story, story) {
			return e, true
		}
	}
	return Enqueued{}, false
}

// Enqueue puts story at the end of the queue as enqueued by by at at, and
// reports false, changing nothing, when it is enqueued already.
func (s *State) Enqueue(story, by string, at time.Time) bool {
	return s.EnqueueEntry(Enqueued{Story: story, By: by, At: at})
}

// EnqueueEntry puts e at the end of the queue, its time in UTC, with what it
// records, and reports false, changing nothing, when its story is enqueued
// already: that entry keeps its place and what it recorded.
func (s *State) EnqueueEntry(e Enqueued) bool {
	if _, ok := s.EnqueuedAs(e.Story); ok {
		return false
	}
	e.At = e.At.UTC()
	s.Enqueued = append(s.Enqueued, e)
	return true
}

// Dequeue takes story out of the queue, and reports false when it was not
// enqueued.
func (s *State) Dequeue(story string) bool {
	n := len(s.Enqueued)
	s.Enqueued = slices.DeleteFunc(s.Enqueued, func(e Enqueued) bool { return sameStory(e.Story, story) })
	return len(s.Enqueued) != n
}

// Hold holds the queue as by at at, and reports false, keeping who held it
// first and when, when it is held already.
func (s *State) Hold(by string, at time.Time) bool {
	if s.Held {
		return false
	}
	s.Held, s.HeldBy, s.HeldAt = true, by, at.UTC()
	return true
}

// Resume lets the queue build batches again, and reports false when it was
// not held.
func (s *State) Resume() bool {
	if !s.Held {
		return false
	}
	s.Held, s.HeldBy, s.HeldAt = false, "", time.Time{}
	return true
}

// RecordOutcome records o as its story's last outcome, in place of the one
// before.
func (s *State) RecordOutcome(o Outcome) {
	o.At = o.At.UTC()
	s.Outcomes = slices.DeleteFunc(s.Outcomes, func(x Outcome) bool { return sameStory(x.Story, o.Story) })
	s.Outcomes = append(s.Outcomes, o)
}

// HoldsStory reports whether the batch under verification holds story.
func (s *State) HoldsStory(story string) bool {
	return s.Batch != nil && slices.ContainsFunc(s.Batch.Stories, func(x string) bool { return sameStory(x, story) })
}

// DropBatchHolding marks the batch that holds story dropped, for reason, by
// by at at, and reports false when no batch holds it or the batch was
// dropped already.
func (s *State) DropBatchHolding(story, reason, by string, at time.Time) bool {
	if !s.HoldsStory(story) || s.Batch.Dropped != nil {
		return false
	}
	s.Batch.Dropped = &Dropped{Reason: reason, By: by, At: at.UTC()}
	return true
}

// sameStory reports whether a and b name the same story, however each is
// written.
func sameStory(a, b string) bool {
	return workitem.CanonicalID(a) == workitem.CanonicalID(b)
}

// Change is what a write to the queue did: its action, the story it was on,
// whether it changed the state, who made it and when, in UTC, and the state
// it left.
type Change struct {
	Action  string    `json:"action"`
	Story   string    `json:"story,omitempty"`
	Changed bool      `json:"changed"`
	By      string    `json:"by"`
	At      time.Time `json:"at"`
	State   State     `json:"state"`
	// Waits is, for the operator's approval of a story for the validating
	// lane, what the lane waits for before it pulls the story: the reasons
	// it is not eligible yet that refuse no approval (ApprovalOf).
	Waits []Reason `json:"waits,omitempty"`
}

// The actions a Change names.
const (
	ActionAdd    = "add"
	ActionRemove = "remove"
	ActionHold   = "hold"
	ActionResume = "resume"
)

// Refusal is a write to the queue refused: the story it was on, a sentence
// saying why and what to do, for a story not eligible, every reason it is
// not, and Acts, the steps the sentence names as actions the dashboard draws
// as buttons (ADR-0402). Its JSON's actions are Actions: Acts and each
// reason's, once each, which the host API serves with their host actions.
type Refusal struct {
	Story   string           `json:"story,omitempty"`
	Text    string           `json:"text"`
	Reasons []Reason         `json:"reasons,omitempty"`
	Acts    []actions.Action `json:"actions,omitempty"`
}

// Actions are the steps the refusal names for the operator: its own, then
// its reasons', each once.
func (r *Refusal) Actions() []actions.Action {
	return actions.Union(r.Acts, ActionsOf(r.Reasons))
}

// MarshalJSON is the refusal with Actions as its actions, so that the host
// API, which serves the actions its data names, serves its reasons' too.
func (r *Refusal) MarshalJSON() ([]byte, error) {
	type plain Refusal
	p := plain(*r)
	p.Acts = r.Actions()
	return json.Marshal(p)
}

// Error is the refusal's sentence, with each reason by kind.
func (r *Refusal) Error() string {
	if len(r.Reasons) == 0 {
		return r.Text
	}
	parts := make([]string, 0, len(r.Reasons))
	for _, x := range r.Reasons {
		parts = append(parts, x.Kind+": "+x.Text)
	}
	return r.Text + ": " + strings.Join(parts, "; ")
}

// Add enqueues story in repo's queue as by at at, once it is a story in
// review and eligible, reading eligibility with Compute through r. A story
// enqueued already is left in its place, with who enqueued it first, and the
// change says nothing changed. Under pull-request acceptance, and for a
// story not in review or not eligible, it is refused with a *Refusal naming
// why. While the workflow has the validating lane, the enqueue is the
// story's approval, of a story in the state before the lane, and one in the
// lane already is refused (ADR-0394 §3); and an approval that waits only for
// the story's flai verify to finish is kept, with Change.Waits saying so
// (ADR-0399).
func Add(r execx.Runner, repo *workitem.Repo, story, by string, at time.Time) (Change, error) {
	return AddWith(r, repo, story, by, at, AddOptions{})
}

// AddOptions are what the orchestrator's enqueue adds (ADR-0093, S-0403):
// the commit its verifier checked and its evidence, recorded with the story,
// and Vouch, the check that they vouch for it.
type AddOptions struct {
	Verified string
	Evidence string
	// Vouch, when set, is called with the story once it is found in review,
	// eligible, and not enqueued already; an error from it refuses the
	// enqueue, as it is, and nothing changes.
	Vouch func(it *workitem.Item) error
}

// verifyUnfinished are the kinds of the reasons that say a story's flai
// verify has not finished at the head of its branch, not that it failed: they
// refuse the merge queue's enqueue and the orchestrator's approval, but not
// the operator's approval for the validating lane, which pulls the story once
// they clear (ADR-0399).
var verifyUnfinished = []string{KindVerifyMissing, KindVerifyRunning, KindVerifyStale, KindVerifySuites}

// ApprovalOf is what the operator's approval of story meets in q, the queue
// of a workflow with the validating lane (ADR-0399): refused, the reasons
// that refuse it, and waits, those that let it be kept and that the lane
// waits for before it pulls the story, a flai verify not finished at the head
// of its branch. A story approved already has nothing refused, since
// approving it again changes nothing.
func (q Queue) ApprovalOf(story string) (refused, waits []Reason) {
	_, approved := (&State{Enqueued: q.Enqueued}).EnqueuedAs(story)
	for _, e := range q.Ineligible {
		if !sameStory(e.Story, story) {
			continue
		}
		for _, reason := range e.Reasons {
			switch {
			case slices.Contains(verifyUnfinished, reason.Kind):
				waits = append(waits, reason)
			case !approved:
				refused = append(refused, reason)
			}
		}
	}
	return refused, waits
}

// LaneHeldText is why an acceptance of story id, waiting for its approval in
// the state before lane, is refused while flai queue hold, by heldBy when
// known, holds the lane's pull, and how the operator lands it by hand
// (ADR-0394, ADR-0397 §2).
func LaneHeldText(id string, lane workflow.Lane, heldBy string) string {
	held := "flai queue hold"
	if heldBy != "" {
		held += " by " + heldBy
	}
	return fmt.Sprintf("the validating lane's pull is held (%s), so %s's acceptance in %s, which is its approval, is refused: to land it by hand, the operator moves it into the lane with flai move %s %s and accepts it there with flai accept %s; flai queue resume lets the lane pull approved stories again (ADR-0394)", held, id, lane.Approve, id, lane.State, id)
}

// LaneHeldActions are the steps LaneHeldText names for story id as actions:
// its move into lane's state, its acceptance there, and the queue resumed.
func LaneHeldActions(id string, lane workflow.Lane) []actions.Action {
	return []actions.Action{actions.MoveIntoLane(id, lane.State), actions.Accept(id), actions.ResumeQueue()}
}

// AddWith is Add with what o adds: o.Verified and o.Evidence recorded with
// the story it enqueues, once o.Vouch, when set, passes it. A story enqueued
// already keeps what it was enqueued with first.
func AddWith(r execx.Runner, repo *workitem.Repo, story, by string, at time.Time, o AddOptions) (Change, error) {
	ch := Change{Action: ActionAdd, Story: story, By: by, At: at.UTC()}
	if repo.Manifest.Acceptance.PullRequest() {
		return ch, &Refusal{Story: story, Text: fmt.Sprintf("%s is not enqueued: %s; accept it with flai accept %s", story, OffUnderPullRequest, story), Acts: []actions.Action{actions.Accept(story)}}
	}
	it, err := repo.Get(story)
	if err != nil {
		return ch, fmt.Errorf("find %s to enqueue it in the merge queue: %w", story, err)
	}
	ch.Story = it.ID
	if it.Type != workitem.Story {
		return ch, &Refusal{Story: it.ID, Text: fmt.Sprintf("%s is not enqueued: the merge queue takes stories only, and %s is a %s", it.ID, it.ID, it.Type)}
	}
	if flow := repo.Flow(); !takes(flow, it.Type, it.Status) {
		review := reviewIn(flow)
		if lane, ok := flow.Lane(it.Type); ok && flow.AwaitsAcceptance(it.Type, it.Status) {
			return ch, &Refusal{Story: it.ID, Text: fmt.Sprintf("%s is not approved: it is in the validating lane %s already, past its approval, so it needs none; the lane takes a story approved in %s", it.ID, lane.State, lane.Approve)}
		}
		return ch, &Refusal{Story: it.ID, Text: fmt.Sprintf("%s is not enqueued: the merge queue takes a story in %s, and %s is %s; move it to %s once its work is done", it.ID, review, it.ID, it.Status, review)}
	}
	q, err := Compute(r, repo)
	if err != nil {
		return ch, err
	}
	if _, ok := (&State{Enqueued: q.Enqueued}).EnqueuedAs(it.ID); !ok {
		refused, waits := q.ApprovalOf(it.ID)
		if q.Lane == "" || o.Vouch != nil {
			// only the operator's approval for the lane may wait
			refused, waits = slices.Concat(waits, refused), nil
		}
		if len(refused) > 0 {
			return ch, &Refusal{Story: it.ID, Text: fmt.Sprintf("%s is not enqueued: it is not eligible for the merge queue", it.ID), Reasons: refused}
		}
		ch.Waits = waits
		if o.Vouch != nil {
			if err := o.Vouch(it); err != nil {
				return ch, err
			}
		}
	}
	ch.State, err = Update(repo.CacheDir(), func(s *State) error {
		ch.Changed = s.EnqueueEntry(Enqueued{Story: it.ID, By: by, At: at, Verified: o.Verified, Evidence: o.Evidence})
		return nil
	})
	return ch, err
}

// Remove takes story out of repo's queue as by at at, and marks dropped the
// batch that holds it, so that the queue does not land a story no one has
// enqueued. A story not enqueued is refused with a *Refusal.
func Remove(repo *workitem.Repo, story, by string, at time.Time) (Change, error) {
	id := workitem.CanonicalID(story)
	ch := Change{Action: ActionRemove, Story: id, By: by, At: at.UTC()}
	var err error
	ch.State, err = Update(repo.CacheDir(), func(s *State) error {
		if !s.Dequeue(id) {
			return &Refusal{Story: id, Text: fmt.Sprintf("%s is not enqueued in the merge queue, so there is nothing to remove; flai queue lists what is", id)}
		}
		s.DropBatchHolding(id, id+" was removed from the queue by "+by, by, at)
		ch.Changed = true
		return nil
	})
	return ch, err
}

// Hold holds repo's queue as by at at: it builds no batch until resumed. A
// queue held already keeps who held it first, and the change says nothing
// changed.
func Hold(repo *workitem.Repo, by string, at time.Time) (Change, error) {
	ch := Change{Action: ActionHold, By: by, At: at.UTC()}
	var err error
	ch.State, err = Update(repo.CacheDir(), func(s *State) error {
		ch.Changed = s.Hold(by, at)
		return nil
	})
	return ch, err
}

// Resume lets repo's queue build batches again, as by at at. A queue not
// held is left as it is, and the change says nothing changed.
func Resume(repo *workitem.Repo, by string, at time.Time) (Change, error) {
	ch := Change{Action: ActionResume, By: by, At: at.UTC()}
	var err error
	ch.State, err = Update(repo.CacheDir(), func(s *State) error {
		ch.Changed = s.Resume()
		return nil
	})
	return ch, err
}

// AcceptedByHand takes story, which by accepted with flai accept at at, out
// of the queue in cacheDir, marks dropped the batch that holds it, and
// records the acceptance as its outcome. A story neither enqueued nor in the
// batch leaves the state as it was.
func AcceptedByHand(cacheDir, story, by string, at time.Time) (State, error) {
	return Update(cacheDir, func(s *State) error {
		dequeued, batched := s.Dequeue(story), s.HoldsStory(story)
		s.DropBatchHolding(story, story+" was accepted by hand by "+by, by, at)
		if dequeued || batched {
			s.RecordOutcome(Outcome{Story: story, Outcome: OutcomeAcceptedByHand, At: at, Detail: "accepted by hand by " + by})
		}
		return nil
	})
}
