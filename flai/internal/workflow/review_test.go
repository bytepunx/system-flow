package workflow

import (
	"os"
	"slices"
	"testing"
)

// renamedFlow is a board whose in-progress is doing and whose review is
// awaiting, neither with an alias, with testing, of the active kind, added
// between them: a name read anywhere in place of a kind or an effect gives
// the wrong answer under it (S-0743).
const renamedFlow = `---
title: Board
updated: 2026-11-15
status: active
states:
  - {name: backlog, kind: queue, initial: true, order: true}
  - {name: ready, kind: queue, order: true, limit: true}
  - {name: doing, kind: active, limit: true}
  - {name: testing, kind: active, limit: true}
  - {name: awaiting, kind: waiting, limit: true}
  - {name: done, kind: accepted}
  - {name: cancelled, kind: cancelled}
transitions:
  - {from: backlog, to: ready, effects: [commit]}
  - {from: ready, to: doing, effects: [pull]}
  - {from: doing, to: testing}
  - {from: testing, to: awaiting}
  - {from: awaiting, to: done, types: [epic, story], by: [acceptance], effects: [accept]}
  - {from: awaiting, to: done, types: [task]}
  - {from: doing, to: done, types: [task]}
  - {from: awaiting, to: doing, effects: [send-back]}
  - {from: testing, to: doing}
  - {from: doing, to: ready}
  - {from: ready, to: backlog}
  - {from: [backlog, ready, doing, testing], to: cancelled, effects: [cancel]}
  - {from: awaiting, to: cancelled, by: [cascade], effects: [cancel]}
  - {from: cancelled, to: backlog, effects: [reopen]}
---
`

// S-0743: the roles the review passes read come from kinds and effects: the
// baseline's review, in-progress, done, and cancelled, and the renamed
// board's awaiting, doing, and testing in their places.
func TestReviewRoles(t *testing.T) {
	for _, c := range []struct {
		name                 string
		w                    Workflow
		waiting, back, added string
	}{
		{"baseline", Baseline(), "review", "in-progress", ""},
		{"renamed", mustParse(t, renamedFlow), "awaiting", "doing", "testing"},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := c.w
			if got := w.AcceptFrom(TypeStory); !slices.Equal(got, []string{c.waiting}) {
				t.Errorf("AcceptFrom(story) = %v, want [%s]", got, c.waiting)
			}
			if got := w.AcceptFrom(TypeTask); got != nil {
				t.Errorf("AcceptFrom(task) = %v: no task transition gives accept", got)
			}
			if !w.AwaitsAcceptance(TypeStory, c.waiting) {
				t.Errorf("%s does not await the acceptance", c.waiting)
			}
			for _, s := range []string{c.back, c.added, "ready", "done", "cancelled", ""} {
				if s != "" && w.AwaitsAcceptance(TypeStory, s) {
					t.Errorf("%s awaits the acceptance", s)
				}
			}
			tr, ok := w.SendBack(TypeStory, c.waiting)
			if !ok || tr.To != c.back {
				t.Errorf("SendBack(story, %s) = %v %v, want a move to %s", c.waiting, tr, ok, c.back)
			}
			if _, ok := w.SendBack(TypeStory, c.back); ok {
				t.Errorf("SendBack(story, %s) found a move: no send-back leaves from it", c.back)
			}
			if !w.Gives(TypeStory, c.waiting, c.back, EffectSendBack) {
				t.Errorf("%s to %s gives no send-back", c.waiting, c.back)
			}
			if w.Gives(TypeStory, c.back, "ready", EffectSendBack) {
				t.Errorf("%s to ready gives a send-back", c.back)
			}
			if !w.Gives(TypeStory, c.waiting, "done", EffectAccept) || !w.Gives(TypeStory, c.back, "cancelled", EffectCancel) {
				t.Error("the acceptance or the cancellation gives no effect of its own")
			}
			if w.Gives(TypeStory, "done", c.back, EffectSendBack) {
				t.Error("a move the workflow lacks gives an effect")
			}
			for _, s := range []string{"done", "cancelled"} {
				if !w.Closed(s) {
					t.Errorf("%s is not closed", s)
				}
			}
			for _, s := range []string{"backlog", "ready", c.back, c.waiting, c.added, "nowhere"} {
				if s != "" && w.Closed(s) {
					t.Errorf("%s is closed", s)
				}
			}
			for _, s := range []string{c.back, c.added, c.waiting} {
				if s != "" && !w.Underway(s) {
					t.Errorf("%s is not underway", s)
				}
			}
			for _, s := range []string{"backlog", "ready", "done", "cancelled", "nowhere"} {
				if w.Underway(s) {
					t.Errorf("%s is underway", s)
				}
			}
		})
	}
}

// S-0810: a state that runs something sends a story back by its own
// send-back transition: the baseline's review and integrationFlow's
// integration each to in-progress, a state with none nowhere.
func TestSendBackFromAStateThatRuns(t *testing.T) {
	for _, c := range []struct {
		name, from string
		w          Workflow
	}{
		{"baseline", "review", Baseline()},
		{"integration", "integration", mustParse(t, integrationFlow)},
		{"integration by alias", "int", mustParse(t, integrationFlow)},
	} {
		t.Run(c.name, func(t *testing.T) {
			if c.w.StateRuns(c.from) == nil {
				t.Fatalf("%s runs nothing", c.from)
			}
			tr, ok := c.w.SendBack(TypeStory, c.from)
			if !ok || tr.To != "in-progress" || !tr.HasEffect(EffectSendBack) {
				t.Errorf("SendBack(story, %s) = %+v %v, want the send-back to in-progress", c.from, tr, ok)
			}
			if _, ok := c.w.SendBack(TypeStory, "in-progress"); ok {
				t.Error("SendBack(story, in-progress) found a move: no send-back leaves from it")
			}
		})
	}
}

// S-0743: a state named by an alias awaits the acceptance as its state does.
func TestAwaitsAcceptanceByAlias(t *testing.T) {
	w := mustParse(t, renamedFlow)
	for i := range w.States {
		if w.States[i].Name == "awaiting" {
			w.States[i].Aliases = []string{"review"}
		}
	}
	if !w.AwaitsAcceptance(TypeStory, "review") {
		t.Error("review, awaiting's alias, does not await the acceptance")
	}
	if tr, ok := w.SendBack(TypeStory, "review"); !ok || tr.To != "doing" {
		t.Errorf("SendBack(story, review) = %v %v, want a move to doing", tr, ok)
	}
}

// validatingBoard is the fixture with ADR-0394's validating lane after
// review, the only state the acceptance leaves from (S-1011).
const validatingBoard = "testdata/validating-board.md"

// loadValidating is the fixture as flai loads a project's workflow file,
// failing the test on any error-level finding.
func loadValidating(t *testing.T) Workflow {
	t.Helper()
	data, err := os.ReadFile(validatingBoard)
	if err != nil {
		t.Fatal(err)
	}
	w, err := judgeFile(validatingBoard, string(data))
	if err != nil {
		t.Fatalf("the fixture does not load: %v", err)
	}
	return *w
}

// S-1011: the fixture loads with no finding at all.
func TestValidatingBoardLoads(t *testing.T) {
	w := loadValidating(t)
	if fs := w.Findings(); len(fs) > 0 {
		t.Errorf("Findings = %+v, want none", fs)
	}
	if got := w.KlusterStates(); !slices.Equal(got, []string{"validating"}) {
		t.Errorf("KlusterStates = %v, want [validating]", got)
	}
}

// S-1011: on a validating lane the acceptance leaves from validating alone,
// a story waits for its approval in review, and its agent may run in
// validating too; on the baseline, review is both.
func TestApprovalAndAgentStates(t *testing.T) {
	for _, c := range []struct {
		name                     string
		w                        Workflow
		accept, approve, agentIn []string
	}{
		{"baseline", Baseline(), []string{"review"}, []string{"review"}, []string{"ready", "in-progress", "review"}},
		{"validating", loadValidating(t), []string{"validating"}, []string{"review"}, []string{"ready", "in-progress", "review", "validating"}},
		{"renamed", mustParse(t, renamedFlow), []string{"awaiting"}, []string{"awaiting"}, []string{"ready", "doing", "testing", "awaiting"}},
		{"verifying before review", mustParse(t, verifyingBeforeReview), []string{"review"}, []string{"review"}, []string{"ready", "in-progress", "verifying", "review"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := c.w
			for _, typ := range []string{TypeStory, TypeEpic} {
				if got := w.AcceptFrom(typ); !slices.Equal(got, c.accept) {
					t.Errorf("AcceptFrom(%s) = %v, want %v", typ, got, c.accept)
				}
			}
			if got := w.ApproveIn(TypeStory); !slices.Equal(got, c.approve) {
				t.Errorf("ApproveIn(story) = %v, want %v", got, c.approve)
			}
			if got := w.ApproveIn(TypeTask); got != nil {
				t.Errorf("ApproveIn(task) = %v: no task is accepted", got)
			}
			if got := w.AgentIn(TypeStory); !slices.Equal(got, c.agentIn) {
				t.Errorf("AgentIn(story) = %v, want %v", got, c.agentIn)
			}
			for _, s := range w.Names() {
				if got, want := w.AwaitsAcceptance(TypeStory, s), slices.Contains(c.accept, s); got != want {
					t.Errorf("AwaitsAcceptance(story, %s) = %v, want %v", s, got, want)
				}
				if got, want := w.AwaitsApproval(TypeStory, s), slices.Contains(c.approve, s); got != want {
					t.Errorf("AwaitsApproval(story, %s) = %v, want %v", s, got, want)
				}
			}
			if w.AwaitsApproval(TypeStory, "") || w.AwaitsApproval(TypeStory, "nowhere") {
				t.Error("no state, or one the workflow lacks, awaits the approval")
			}
		})
	}
}

// S-1029, ADR-0401 §1: a story waits before the validating lane in review,
// on the baseline, where review is approved and accepted in, and on the
// lane's board, where validating is the lane and not before it; a board's
// own waiting state that an agent moves stories on from is not.
func TestBeforeLane(t *testing.T) {
	for _, c := range []struct {
		name   string
		w      Workflow
		before []string
	}{
		{"baseline", Baseline(), []string{"review"}},
		{"validating", loadValidating(t), []string{"review"}},
		{"renamed", mustParse(t, renamedFlow), []string{"awaiting"}},
		{"verifying before review", mustParse(t, verifyingBeforeReview), []string{"review"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := c.w
			if got := w.BeforeLane(TypeStory); !slices.Equal(got, c.before) {
				t.Errorf("BeforeLane(story) = %v, want %v", got, c.before)
			}
			if got := w.BeforeLane(TypeTask); got != nil {
				t.Errorf("BeforeLane(task) = %v: no task is accepted", got)
			}
			for _, s := range w.Names() {
				if got, want := w.WaitsBeforeLane(TypeStory, s), slices.Contains(c.before, s); got != want {
					t.Errorf("WaitsBeforeLane(story, %s) = %v, want %v", s, got, want)
				}
			}
			if w.WaitsBeforeLane(TypeStory, "") || w.WaitsBeforeLane(TypeStory, "nowhere") {
				t.Error("no state, or one the workflow lacks, waits before the lane")
			}
		})
	}
	w := loadValidating(t)
	for i := range w.States {
		if w.States[i].Name == "review" {
			w.States[i].Aliases = []string{"approval"}
		}
	}
	if !w.WaitsBeforeLane(TypeStory, "approval") {
		t.Error("approval, review's alias, does not wait before the lane")
	}
}

// S-1011: on the fixture, each of review and validating sends a story back
// to in-progress, and the move from validating to review gives no effect.
func TestValidatingLaneSendsBack(t *testing.T) {
	w := loadValidating(t)
	for _, from := range []string{"review", "validating"} {
		if tr, ok := w.SendBack(TypeStory, from); !ok || tr.To != "in-progress" {
			t.Errorf("SendBack(story, %s) = %v %v, want a move to in-progress", from, tr, ok)
		}
	}
	tr, ok := w.Find(TypeStory, "validating", "review")
	if !ok || len(tr.Effects) > 0 {
		t.Errorf("validating to review = %+v %v, want a move with no effect", tr, ok)
	}
	if _, ok := w.Find(TypeStory, "review", "done"); ok {
		t.Error("a story moves from review to done: only validating's acceptance takes it there")
	}
	if !w.Gives(TypeStory, "validating", "done", EffectAccept) {
		t.Error("validating to done gives no accept")
	}
	if _, ok := w.Find(TypeTask, "review", "done"); !ok {
		t.Error("a task no longer moves from review to done")
	}
}

// S-1011: a state named by an alias awaits the approval as its state does.
func TestAwaitsApprovalByAlias(t *testing.T) {
	w := loadValidating(t)
	for i := range w.States {
		if w.States[i].Name == "review" {
			w.States[i].Aliases = []string{"approval"}
		}
	}
	if !w.AwaitsApproval(TypeStory, "approval") {
		t.Error("approval, review's alias, does not await the approval")
	}
}

// verifyingBeforeReview is the baseline board with a state of the project's
// own, verifying, of the waiting kind, before review, that a story's agent
// moves stories on from: it is no validating lane, so review is where a
// story is both approved and accepted.
const verifyingBeforeReview = `---
title: Board
updated: 2026-12-18
status: active
states:
  - {name: backlog, kind: queue, initial: true, order: true}
  - {name: ready, kind: queue, order: true, limit: true}
  - {name: in-progress, kind: active, limit: true}
  - {name: verifying, kind: waiting}
  - {name: review, kind: waiting, limit: true}
  - {name: done, kind: accepted}
  - {name: cancelled, kind: cancelled}
transitions:
  - {from: backlog, to: ready, effects: [commit], rules: [criteria-present, not-draft, after-done]}
  - {from: ready, to: in-progress, effects: [pull], rules: [not-blocked, not-held, task-after]}
  - {from: in-progress, to: verifying}
  - {from: verifying, to: review, rules: [has-task]}
  - {from: review, to: done, types: [epic, story], by: [acceptance], effects: [accept], rules: [children-closed, criteria-ticked]}
  - {from: review, to: done, types: [task], rules: [children-closed]}
  - {from: [verifying, review], to: in-progress, effects: [send-back], rules: [reason-given]}
  - {from: [backlog, ready, in-progress, verifying, review], to: cancelled, effects: [cancel], rules: [reason-given]}
---

# Board
`
