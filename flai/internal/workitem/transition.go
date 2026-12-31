package workitem

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/workflow"
)

// The helpers below read a move by what the workflow says of it (ADR-0301
// §2, §3): the kind of the state it reaches, the effects of its transition,
// and who may make it, so that flai move, flai accept, the formula commands,
// and the previews name no state.

// Accepts reports whether moving an item of type typ from one state to the
// other is an acceptance in w: its transition gives the accept effect. On the
// baseline, an epic's or a story's move from review to done.
func Accepts(w workflow.Workflow, typ, from, to string) bool {
	t, ok := w.Find(typ, from, to)
	return ok && t.HasEffect(workflow.EffectAccept)
}

// AcceptSource is the state the acceptance of an item of type typ leaves
// from in w, the first its transition names, empty when w has none.
func AcceptSource(w workflow.Workflow, typ string) string {
	t, ok := w.WithEffect(typ, workflow.EffectAccept)
	if !ok || len(t.From) == 0 {
		return ""
	}
	return t.From[0]
}

// AcceptTarget is the state the acceptance of an item of type typ reaches in
// w, else w's first state of the accepted kind.
func AcceptTarget(w workflow.Workflow, typ string) string {
	if t, ok := w.WithEffect(typ, workflow.EffectAccept); ok {
		return t.To
	}
	return FirstOfKind(w, workflow.KindAccepted)
}

// AcceptSuites are the suites the verify of w's acceptance of an item of type
// typ lists, as a copy, nil when it gives none (ADR-0312 §3); a file with none
// of ADR-0312's keys reads as the baseline's, whose acceptance gives all.
func AcceptSuites(w workflow.Workflow, typ string) *workflow.Suites {
	v := AcceptVerify(w, typ)
	if v == nil {
		return nil
	}
	return &v.Suites
}

// AcceptVerify is the verify of w's acceptance of an item of type typ, as a
// copy, nil when it gives none; a file with none of ADR-0312's keys reads as
// the baseline's.
func AcceptVerify(w workflow.Workflow, typ string) *workflow.Verify {
	if !w.UsesSuiteKeys() {
		w = workflow.Baseline()
	}
	t, ok := w.WithEffect(typ, workflow.EffectAccept)
	if !ok || t.Verify == nil {
		return nil
	}
	v := *t.Verify
	v.Suites.Names = slices.Clone(v.Suites.Names)
	v.When = t.Verify.WhenOf()
	return &v
}

// AcceptWhen is the when of the verify of w's acceptance of an item of type
// typ, as a copy, nil when it gives none (ADR-0359 §3): the acceptance's
// gates and the merge queue's eligibility read it.
func AcceptWhen(w workflow.Workflow, typ string) map[string][]string {
	return AcceptVerify(w, typ).WhenOf()
}

// AcceptSuitesFor are the suites w's acceptance of an item of type typ needs
// of a story whose claim and changed paths are these, and left, those its
// verify's when leaves to the merge queue's batch, sorted by name
// (ADR-0359 §2). While the queue can batch (batches), a suite when names
// whose patterns match neither the claim nor a changed path is left, and
// taken out of a list; all stays all, so that a suite added later is still
// needed, and a gate that judges tiers leaves left's out itself. While the
// queue cannot batch, or the verify gives no when, it is AcceptSuites and
// nothing is left.
func AcceptSuitesFor(w workflow.Workflow, typ string, claim, changed []string, batches bool) (need *workflow.Suites, left []string) {
	v := AcceptVerify(w, typ)
	if v == nil {
		return nil, nil
	}
	need = &v.Suites
	if !batches {
		return need, nil
	}
	if _, left = v.Split(claim, changed); len(left) > 0 && !need.All {
		need.Names = slices.DeleteFunc(need.Names, func(s string) bool { return slices.Contains(left, s) })
	}
	return need, left
}

// StoryAcceptSuites is AcceptSuitesFor of story id's acceptance in r's
// workflow, with its claim as Holds.Claim reads it from r's items and the
// paths changed: the claim is read only while the queue can batch and the
// acceptance's verify gives when, and is none when the items cannot be read
// or do not hold the story, so that the changed paths alone decide, as the
// close-out decides (ADR-0233, ADR-0359 §2).
func (r *Repo) StoryAcceptSuites(id string, changed []string, batches bool) (need *workflow.Suites, left []string) {
	w := r.Flow()
	if !batches || len(AcceptWhen(w, Story)) == 0 {
		return AcceptSuites(w, Story), nil
	}
	return AcceptSuitesFor(w, Story, r.storyClaim(w, id), changed, true)
}

// storyClaim is story id's claim under w, as Holds.Claim reads it from r's
// items, nil when they cannot be read or do not hold it.
func (r *Repo) storyClaim(w workflow.Workflow, id string) []string {
	items, err := r.List(false)
	if err != nil {
		return nil
	}
	for _, it := range items {
		if it.Type == Story && CanonicalID(it.ID) == CanonicalID(id) {
			return NewHoldsIn(w, items, r.Manifest.Projects).Claim(it)
		}
	}
	return nil
}

// CancelledState is w's first state of the cancelled kind, where an item
// closes undelivered.
func CancelledState(w workflow.Workflow) string { return FirstOfKind(w, workflow.KindCancelled) }

// FirstOfKind is the name of w's first state of kind in board order, empty
// when there is none.
func FirstOfKind(w workflow.Workflow, kind string) string {
	if states := w.OfKind(kind); len(states) > 0 {
		return states[0].Name
	}
	return ""
}

// IsKind reports whether state, by its name or an alias, is of kind in w.
func IsKind(w workflow.Workflow, state, kind string) bool {
	return kind != "" && w.Kind(state) == kind
}

// PermitMove is nil when m may make the move of it to the state to in w, by
// its transition's by (ADR-0301 §3), else a rule refusal naming the
// transition, who may make it, and the command that does. A move w has no
// transition for, or one only a parent's cancellation makes, is Move's to
// refuse, in its own words.
func PermitMove(w workflow.Workflow, it *Item, to string, m workflow.Mover) error {
	t, ok := w.Find(it.Type, it.Status, to)
	if !ok || cascadeOnly(t) {
		return nil
	}
	err := t.Permits(m)
	if err == nil {
		return nil
	}
	command := fmt.Sprintf("flai move %s %s", it.ID, t.To)
	if len(t.By) == 1 && t.By[0] == workflow.ByAcceptance {
		command = "flai accept " + it.ID
	}
	return fmt.Errorf("rule: %s: %w (%s)", it.ID, err, command)
}

// MoveResult is what a transition did beyond the item itself.
type MoveResult struct {
	Warnings []string
	// Skipped are those of Warnings that name a rule a move skipped because
	// this flai does not implement it (ADR-0427): the item's, those of what
	// a cancellation took along, and its epic's.
	Skipped []string
	// Cancelled lists the items cancelled with the one that was moved, in
	// the order of CancelPlan, each as it was before: a cancelled parent
	// takes everything open under it along (S-0070).
	Cancelled []Cascaded
	// RolledUp lists the items above one that entered done whose usage was
	// summed again (S-0143).
	RolledUp []string
	// Followed is the walk the moved story's epic took with it, nil when it
	// took none (S-0200).
	Followed *Followed
	// ResolvedThreads are the answered threads the story's move to review
	// resolved with it (ADR-0403 §3).
	ResolvedThreads []string
}

// movesToReview reports whether moving an item of type typ from one state to
// the other in w is a story's move to review (ADR-0403 §3): from a state of
// the active kind into one of the waiting kind, where its agent's work ends.
// On the baseline, in-progress to review; a validating lane after review,
// entered from a waiting state, is not.
func movesToReview(w workflow.Workflow, typ, from, to string) bool {
	return typ == Story && IsKind(w, from, workflow.KindActive) && IsKind(w, to, workflow.KindWaiting)
}

// Cascaded is one item a cancellation takes with it, and the state it was in.
type Cascaded struct {
	ID    string `json:"id"`
	Type  string `json:"type"`
	Title string `json:"title"`
	From  string `json:"from"`
}

// CancelPlan lists what cancelling id would cancel with it: every open,
// unarchived story under an epic and every open task under those, or the
// open tasks under a story. Each story is followed by its tasks.
func CancelPlan(items []*Item, id string) []*Item {
	var out []*Item
	for _, c := range Children(items, id) {
		if c.Archived {
			continue
		}
		if !c.Closed() {
			out = append(out, c)
		}
		// A closed story can still hold open tasks (cancelled by an older
		// flai, or edited by hand); the cascade closes those too.
		out = append(out, CancelPlan(items, c.ID)...)
	}
	return out
}

// Transition is the shared implementation behind flai move and the MCP
// item_move tool: load the context, apply the rules, save the item and the
// board, and rewrite the stream index. It does not finalize a draft story;
// TransitionAll does when asked. It logs each rule the move skipped (ADR-0427),
// since flai serve, the merge queue, and an acceptance's stop, which move
// stories by it, report no warnings of their own.
func (r *Repo) Transition(it *Item, to, by, reason string, now time.Time) (warnings []string, err error) {
	res, err := r.TransitionAll(it, to, by, reason, now, false)
	if err != nil {
		return nil, err
	}
	for _, w := range res.Skipped {
		slog.Default().Warn("workflow policy warning", "component", "workitem", "item", it.ID, "detail", w)
	}
	return res.Warnings, nil
}

// TransitionAll is Transition that also reports what went with the item. A
// move to cancelled cancels everything open under the item with the same
// actor and time, and a note naming the item that caused it. Every move is
// validated before any file is written, so a refusal changes nothing. With
// finalize, a draft story moved to ready is finalized with the move (S-0199).
// A moved story's epic follows it, short of done, in the same write
// (S-0200); the stories a cancellation takes along do not move their epic.
// A story's or an epic's move is made under the board lock (ADR-0306).
func (r *Repo) TransitionAll(it *Item, to, by, reason string, now time.Time, finalize bool) (*MoveResult, error) {
	return r.TransitionChecked(it, to, by, reason, now, finalize, MoveChecks{})
}

// TransitionChecked is TransitionAll with checks answering the
// kluster-verified rule (ADR-0312), the rebased rule (S-1027), and the
// evidence the criteria-ticked rule judges (ADR-0404), and the threads the
// no-open-question rule reads (ADR-0410), where the move's transition names
// them, and resolving the answered threads at a story's move to review
// (ADR-0403 §3): flai move and item_move pass the host's.
// TransitionAll passes none, so the rules say nothing of the moves it makes,
// and they resolve no thread.
func (r *Repo) TransitionChecked(it *Item, to, by, reason string, now time.Time, finalize bool, checks MoveChecks) (*MoveResult, error) {
	res, err := r.transitionAll(it, to, by, reason, now, finalize, checks)
	if err != nil {
		return nil, err
	}
	items, err := r.List(false)
	if err != nil {
		return nil, err
	}
	return res, r.WriteIndex(items, now)
}

// transitionAll is TransitionAll's move and its writes of the items and the
// board, short of the stream index. A move of a story or an epic, which can
// take stories along, holds the board lock from its reading of the items and
// the board until it has saved them, so that two moves made at once write
// the board one after the other and neither writes back a board read before
// the other's change (ADR-0306, I-0375). Each Save inside takes and lets go
// of the items lock, after the board lock, never before it. A task's move
// takes no board lock and writes no board. checks answer the item's own
// move's kluster-verified, rebased, and criteria-ticked rules; the moves a
// cancellation takes along have none to answer.
func (r *Repo) transitionAll(it *Item, to, by, reason string, now time.Time, finalize bool, checks MoveChecks) (*MoveResult, error) {
	if it.Type != Task {
		unlock, err := r.LockBoard()
		if err != nil {
			return nil, err
		}
		defer unlock()
	}
	all, err := r.List(true)
	if err != nil {
		return nil, err
	}
	var items []*Item
	for _, x := range all {
		if !x.Archived {
			items = append(items, x)
		}
	}
	board, err := r.LoadBoard()
	if err != nil {
		return nil, err
	}
	res := &MoveResult{Cancelled: []Cascaded{}}
	from := it.Status
	res.Warnings, err = r.Move(it, to, MoveOptions{By: by, Reason: reason, Now: now, Items: items, Board: board, Finalize: finalize, Kluster: checks.Kluster, Rebase: checks.Rebase, Evidence: checks.Evidence, OpenThreads: checks.OpenThreads})
	if err != nil {
		return nil, err
	}
	// Move recorded the state's current name, never an alias (ADR-0301 §6)
	to = it.Status
	res.Skipped = r.skippedFrom(it, from, to)
	wf := r.Flow()
	changed := []*Item{it}
	storyMoved := it.Type == Story
	// a cancellation takes everything open under the item to the state it
	// reached, along the workflow's transitions (ADR-0028)
	if IsKind(wf, to, workflow.KindCancelled) {
		cause := fmt.Sprintf("%s cancelled: %s", it.ID, reason)
		for _, c := range CancelPlan(items, it.ID) {
			skipped := r.SkippedRules(c, to)
			res.Warnings, res.Skipped = append(res.Warnings, skipped...), append(res.Skipped, skipped...)
			was := Cascaded{ID: c.ID, Type: c.Type, Title: c.Title, From: c.Status}
			if _, err := r.Move(c, to, MoveOptions{By: by, Reason: cause, Now: now, Items: items, Board: board, Cascade: true}); err != nil {
				return nil, fmt.Errorf("%s cannot be cancelled with %s, so nothing was changed: %w", c.ID, it.ID, err)
			}
			res.Cancelled = append(res.Cancelled, was)
			changed = append(changed, c)
			storyMoved = storyMoved || c.Type == Story
		}
	}
	if it.Type == Story {
		// The archive counts: a story accepted and archived still holds its epic.
		epic, followed, err := r.Follow(all, it, from, by, now, false)
		if err != nil {
			return nil, err
		}
		if followed != nil {
			changed = append(changed, epic)
			res.Followed = followed
			skipped := r.SkippedFollowing(epic, followed)
			res.Warnings, res.Skipped = append(res.Warnings, skipped...), append(res.Skipped, skipped...)
		}
	}
	// the move to review resolves the answered threads its agent opened, all
	// or none with the move: before the first save, and undone when a save
	// fails (ADR-0403 §3)
	var undo func() error
	if checks.ResolveAnswered != nil && movesToReview(wf, it.Type, from, to) {
		done, err := checks.ResolveAnswered(it)
		if err != nil {
			return nil, fmt.Errorf("%s stays %s: %w", it.ID, from, err)
		}
		if len(done.Threads) > 0 {
			res.ResolvedThreads, undo = done.Threads, done.Undo
		}
		if done.Warning != "" {
			res.Warnings = append(res.Warnings, done.Warning)
		}
	}
	failed := func(err error) error { return reopen(err, res.ResolvedThreads, undo) }
	for _, c := range changed {
		if err := r.Save(c); err != nil {
			return nil, failed(err)
		}
	}
	if IsKind(wf, to, workflow.KindAccepted) {
		if res.RolledUp, err = r.RollUp(it); err != nil {
			return nil, failed(err)
		}
	}
	if storyMoved {
		// The order is normalised against the items as this move leaves
		// them, so a stale name an earlier write left goes (ADR-0306 §4).
		board.NormalizeOrder(wf, movedOver(items, changed), r.unparsedStories())
		if err := board.Save(now.Format("2006-01-02")); err != nil {
			return nil, failed(err)
		}
	}
	return res, nil
}

// reopen is err, a move's save that failed, after undo opened the threads
// the move resolved again, saying whether it did; err alone when the move
// resolved none.
func reopen(err error, resolved []string, undo func() error) error {
	if undo == nil {
		return err
	}
	which := strings.Join(resolved, ", ")
	if uerr := undo(); uerr != nil {
		return fmt.Errorf("%w; and the threads resolved with the move (%s) could not all be opened again: %w", err, which, uerr)
	}
	return fmt.Errorf("%w; the threads resolved with the move (%s) are open again as they were", err, which)
}

// movedOver is items with each of changed in place of the item of its ID,
// and added when items has none: the active items as a move leaves them,
// since the item moved may be the caller's copy and not the one listed.
func movedOver(items, changed []*Item) []*Item {
	byID := make(map[string]*Item, len(changed))
	for _, c := range changed {
		byID[c.ID] = c
	}
	out := make([]*Item, 0, len(items)+len(changed))
	for _, x := range items {
		if c, ok := byID[x.ID]; ok {
			out = append(out, c)
			delete(byID, x.ID)
			continue
		}
		out = append(out, x)
	}
	for _, c := range changed {
		if _, ok := byID[c.ID]; ok {
			out = append(out, c)
		}
	}
	return out
}
