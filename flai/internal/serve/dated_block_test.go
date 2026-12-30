package serve

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// blockedUntil blocks story until until as its agent does with flai block
// --until.
func (lab *agentLab) blockedUntil(story string, until time.Time) {
	lab.t.Helper()
	if _, err := lab.repo.BlockUntil(lab.storyNow(story), until, "the weeks end then", "builder-"+story, workflow.Mover{Who: workflow.MoverAgent}, time.Now(), workitem.MoveChecks{}); err != nil {
		lab.t.Fatal(err)
	}
}

// blockedByReason blocks story with no date, as flai block does.
func (lab *agentLab) blockedByReason(story, reason string) {
	lab.t.Helper()
	it := lab.storyNow(story)
	if err := workitem.BlockItem(it, reason, time.Now()); err != nil {
		lab.t.Fatal(err)
	}
	if err := lab.repo.Save(it); err != nil {
		lab.t.Fatal(err)
	}
}

// endsBlocked runs story's agent, which pulls it, blocks it as block does,
// and ends.
func (lab *agentLab) endsBlocked(story string, block func()) *AgentRun {
	lab.t.Helper()
	lab.l.look(context.Background(), false)
	waitFor(lab.t, "its agent runs", func() bool { return lab.run(story).live() })
	lab.move(story, workitem.InProgress)
	block()
	lab.release(story)
	waitFor(lab.t, "its agent ends", func() bool { return !lab.run(story).live() })
	return lab.run(story)
}

// S-1094, I-0512, ADR-0418: with one lane, a story whose agent blocks it
// until a date leaves the lane, and the next ready story's agent starts at
// the next look; blocked with no date it keeps the lane, as S-1014 did. The
// first look past the date closes the block, and the story's agent starts
// once the lane is free.
func TestAStoryBlockedUntilADateGivesItsLaneToTheNext(t *testing.T) {
	ctx := context.Background()
	t.Run("until a date", func(t *testing.T) {
		lab := newAgentLab(t)
		at := time.Now()
		lab.budgetClock(&at)
		until := at.Add(16 * 24 * time.Hour).UTC().Truncate(time.Second)
		lab.limit(1)
		lab.hold()
		waits, next := lab.ready("Waits for a date"), lab.ready("Next in order")
		run := lab.endsBlocked(waits, func() { lab.blockedUntil(waits, until) })
		if want := "waits in ready until " + until.Format(workitem.TimeFormat); run.Outcome != OutcomeWorked || run.Why != want {
			t.Errorf("its run ended %s, %q, want worked, %q", run.Outcome, run.Why, want)
		}
		if a := runActivity(lab.repo, lab.state(), nil)[waits]; a.State != ActivityWorked || a.Why != run.Why {
			t.Errorf("its card shows %s, %q", a.State, a.Why)
		}
		lab.endedAgo(waits, time.Hour) // it started before its story went back to ready
		lab.l.look(ctx, false)
		waitFor(t, "the next story's agent runs", func() bool { return lab.run(next).live() })
		lab.move(next, workitem.InProgress)

		// a second before the date nothing is closed or started
		at = until.Add(-time.Second)
		lab.l.look(ctx, false)
		if !lab.storyNow(waits).IsBlocked() || lab.run(waits).live() {
			t.Fatalf("before the date: %+v, %+v", lab.blocks(waits), lab.run(waits))
		}
		// on it the block closes, and the story waits for the lane
		at = until
		lab.l.look(ctx, false)
		if b := lab.blocks(waits); len(b) != 1 || b[0].Until != until.Format(workitem.TimeFormat) {
			t.Fatalf("on the date: %+v", b)
		}
		if lab.run(waits).live() || !strings.Contains(lab.state().Waiting, "limit leaves no room for "+waits) {
			t.Fatalf("started over the limit: %+v", lab.state())
		}
		if n := lab.logged("story unblocked: the date it waited for has come"); n != 1 {
			t.Errorf("logged %d times:\n%s", n, lab.logText())
		}
		// review full holds it too; a free lane and a free review start it
		lab.limits(1, 1)
		lab.move(next, workitem.Review)
		lab.l.look(ctx, false)
		if lab.run(waits).live() || lab.storyNow(waits).IsBlocked() {
			t.Fatalf("started while review is full: %+v", lab.state())
		}
		lab.limits(1, 3)
		_ = os.Remove(lab.outDir + "/release-" + waits)
		lab.l.look(ctx, false)
		waitFor(t, "its agent runs again", func() bool { return lab.run(waits).live() })
		lab.release(waits)
		lab.release(next)
	})
	t.Run("with no date", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.limit(1)
		lab.hold()
		waits, next := lab.ready("Waits"), lab.ready("Next in order")
		lab.endsBlocked(waits, func() { lab.blockedByReason(waits, "no figure exists until 2027-01-04") })
		lab.l.look(ctx, false)
		if lab.run(next) != nil || lab.storyNow(waits).Status != workitem.InProgress {
			t.Errorf("a block with no date gave up the lane: %+v", lab.state())
		}
	})
}

// S-1094: a run whose story waits in ready under a block with no date is
// failed still, and one under a dated block has worked, its question open or
// answered: the answer starts nothing before the date.
func TestARunThatEndedUnderADatedBlockHasWorked(t *testing.T) {
	ctx := context.Background()
	lab := newAgentLab(t)
	lab.hold()
	asks := lab.ready("Asks and waits for a date")
	var th string
	run := lab.endsBlocked(asks, func() {
		th = lab.opensToTheOperator(asks, "builder-"+asks, "Measure past the holidays?").ID
		lab.l.look(ctx, false) // flai serve's awaiting block, which the dated one replaces
		lab.blockedUntil(asks, time.Now().Add(24*time.Hour))
	})
	if run.Outcome != OutcomeWorked {
		t.Errorf("ended %s: %s", run.Outcome, run.Why)
	}
	lab.endedAgo(asks, time.Hour)
	started := lab.run(asks).Started
	lab.l.look(ctx, false)
	lab.answers(th)
	lab.l.look(ctx, false)
	if r := lab.run(asks); r.live() || r.Started != started || !lab.storyNow(asks).IsBlocked() {
		t.Errorf("started before the date: %+v, %+v", r, lab.blocks(asks))
	}

	undated := lab.ready("Waits with no date")
	run = lab.endsBlocked(undated, func() {
		lab.blockedByReason(undated, "waiting on the key")
		lab.move(undated, workitem.Ready)
	})
	if run.Outcome != OutcomeFailed || !strings.Contains(run.Why, "blocked: waiting on the key") {
		t.Errorf("ended %s: %s", run.Outcome, run.Why)
	}
}

// S-1094, ADR-0418 § 4: a flai serve started after the date closes the block
// at its first look, whether or not the agent action is on, in whatever open
// state the story is, and leaves every other block as it is.
func TestTheFirstLookPastTheDateClosesDatedBlocksAlone(t *testing.T) {
	ctx := context.Background()
	lab := newAgentLab(t)
	lab.cfg.Enabled = false
	until := time.Now().Add(24 * time.Hour)
	dated := []string{lab.backlog("In backlog", nil), lab.ready("In ready"), lab.inProgress("Was in progress")}
	for _, id := range dated {
		lab.blockedUntil(id, until)
	}
	later, byHand, awaits, cancelled := lab.ready("Later"), lab.ready("By hand"), lab.inProgress("Awaits"), lab.ready("Cancelled")
	lab.blockedUntil(later, until.Add(48*time.Hour))
	lab.blockedByReason(byHand, "waiting on the key")
	th := lab.opensToTheOperator(awaits, "orchestrator", "Which?")
	// closed by hand with its block left open, which a move never does
	it := lab.storyNow(cancelled)
	it.Status, it.Blocked = workitem.Cancelled, []workitem.Block{{From: until.Add(-time.Hour).UTC().Format(workitem.TimeFormat), Reason: workitem.DatedReason(until, "x")}}
	if err := lab.repo.Save(it); err != nil {
		t.Fatal(err)
	}

	lab.o.Now = func() time.Time { return until.Add(time.Hour) }
	lab.launcher().look(ctx, false)
	for _, id := range dated {
		if it := lab.storyNow(id); it.IsBlocked() || len(it.Blocked) != 1 {
			t.Errorf("%s in %s is still blocked: %+v", id, it.Status, it.Blocked)
		}
	}
	for id, want := range map[string]string{
		later:     "until ",
		byHand:    "waiting on the key",
		awaits:    workitem.AwaitingOperatorReason(th.ID),
		cancelled: "until ",
	} {
		if reason, open := lab.openBlock(id); !open || !strings.HasPrefix(reason, want) {
			t.Errorf("%s: blocked %q (open %v), want %q", id, reason, open, want)
		}
	}
}

// S-1094: a story that cannot be read is warned of, and the others' blocks
// close all the same.
func TestADatedBlockThatCannotBeClosedStopsNoOther(t *testing.T) {
	lab := newAgentLab(t)
	lab.cfg.Enabled = false
	gone, other := lab.ready("Gone"), lab.ready("Other")
	until := time.Now().Add(time.Hour)
	lab.blockedUntil(gone, until)
	lab.blockedUntil(other, until)
	items := map[string]*workitem.Item{gone: lab.storyNow(gone), other: lab.storyNow(other)}
	if err := os.Remove(items[gone].Path); err != nil {
		t.Fatal(err)
	}
	workitem.ItemsChanged(lab.root)
	lab.l.now = func() time.Time { return until }
	if !lab.l.closeDatedBlocks(lab.repo, items) || lab.storyNow(other).IsBlocked() {
		t.Errorf("the other story is still blocked: %+v", lab.blocks(other))
	}
	if n := lab.logged("story's dated block not closed"); n != 1 {
		t.Errorf("warned %d times:\n%s", n, lab.logText())
	}
}
