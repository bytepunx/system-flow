package serve

import (
	"context"
	"fmt"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// The validating lane's pull (ADR-0394 § Decision 2, step 1, and choices 2,
// 3, 5, 7, and 9). For a project whose workflow has the validating lane
// (workflow.Lane), flai serve's verify pass looks, beside its look for state
// jobs (lookStates), at the stories approved for the lane. While the lane
// holds fewer stories than its WIP limit, and flai queue hold does not hold
// its pull, it moves the first approved story that is eligible now from the
// state before the lane into the lane, by the lane's transition, as flai,
// and the next while room is left. The approval order is the merge queue's
// (mergequeue.Queue.Approvals): first approved first. An approved story
// that is not eligible, such as one a thread holds, is passed over and keeps
// its place; a story not approved stays where it is. The state job starts on
// the story's entry at the next look for state jobs, and flai accept --lane
// lands it as its approver once that job passes.
//
// Before it pulls, it runs the landing's preflight on the main checkout, as
// the merge queue does before a batch (ADR-0234, mergequeue.PreflightLook).
// On a finding the lane pulls nothing and keeps one thread to the operator
// open on the hold (holdFollower, in laneHold's words), which the look that
// finds main clean resolves before the lane pulls again. The merge queue's
// pass builds no batch in a project with the lane, so the lane alone follows
// the hold there.
//
// The approval, the merge queue's enqueue of the story (mergequeue.Enqueued:
// who approved it and when, and for the orchestrator the commit it verified
// and its evidence), is the record of who approved it. The pull leaves it in
// the queue's state, where the landing reads it, until the story lands or is
// sent back.

const (
	// laneEnteredMethod is the journal method of a story's entry into the
	// lane, and laneHoldMethod that of the preflight's hold on the lane
	// beginning and clearing. Neither is a validation: flai stats counts
	// none of them among the close-outs, the rebase and resolve jobs, or the
	// state jobs.
	laneEnteredMethod = "lane.entered"
	laneHoldMethod    = "lane.hold"
	// laneLimitDefault is the WIP limit of a lane that wip/kanban/board.md
	// gives none: ADR-0394 choice 2 refines ADR-0301 §2 so that such a lane
	// has the limit 1, not none, since a lane with no limit would pull every
	// approved story at once, and they would race as they did before it.
	laneLimitDefault = 1
	// laneHoldTitle is the title of the one thread flai serve opens to the
	// operator for the preflight's hold on the lane.
	laneHoldTitle = "The validating lane is held: the main checkout has files a landing would fail on"
)

// laneHold are the validating lane's words for the preflight's hold.
var laneHold = holdWords{name: "validating lane", title: laneHoldTitle, subject: "lane",
	halts: "pulls no story", stops: "pulls no approved story into it", resumes: "pulls approved stories again"}

// Why the lane pulled nothing, as the reason field of the log line that says
// so, once, when it changes.
const (
	laneNotPulledHeld       = "held"
	laneNotPulledUnreadable = "unreadable"
	laneNotPulledPreflight  = "preflight"
)

// lanePull is what the verify pass keeps for the validating lane's pull
// between looks; only the pass's own loop reads and writes it.
type lanePull struct {
	// queue is repo's merge queue as it stands at now, mergequeue.ComputeAt
	// but in a test.
	queue func(r execx.Runner, repo *workitem.Repo, now time.Time) (mergequeue.Queue, error)
	// preflight runs the landing's preflight on the main checkout; nil is
	// mergequeue.MainPreflight.
	preflight mergequeue.Preflighter
	// hold follows the preflight's hold on the lane: its thread to the
	// operator and its journal entries.
	hold *holdFollower
	// said is the reason last logged for the lane pulling nothing, "" when it
	// last could pull.
	said string
	// refused is, by story, why the move into the lane was last refused, as
	// logged, so that a refusal that stands is logged once.
	refused map[string]string
}

// newLanePull is the lane's pull of the verify pass p, journalling the
// preflight's hold through p.
func newLanePull(p *verifyPass) lanePull {
	return lanePull{queue: mergequeue.ComputeAt, refused: map[string]string{}, hold: newHoldFollower(laneHold, func(at time.Time, outcome, detail string) {
		p.journal(hostapi.Entry{At: at.UTC().Format(time.RFC3339), Method: laneHoldMethod, By: queueAuthor, Outcome: outcome, Detail: detail})
	})}
}

// lookLane pulls approved stories into the project's validating lane while
// it has room, as the comment at the head of this file says; a project whose
// workflow has no lane pulls nothing. It pulls nothing while an upgrade waits
// on the drain (ADR-0320), so that no story waits in the lane for a state
// job that cannot start, nor while flai queue hold holds the pull. What it
// could not read, the hold, and the preflight's findings are logged once,
// until they change; nothing here fails the look.
func (p *verifyPass) lookLane(ctx context.Context) {
	if _, holding := p.drain.holding(); holding {
		return
	}
	repo, err := openRepo(p.o, p.e.Root)
	if err != nil {
		return
	}
	flow := repo.Flow()
	lane, ok := flow.Lane(workflow.TypeStory)
	if !ok {
		return
	}
	was, err := mergequeue.ReadState(repo.CacheDir())
	if err != nil {
		p.laneNotPulled(laneNotPulledUnreadable, "flai serve could not read the merge queue's state, which holds the approvals, so the validating lane pulls no story: fix what the error names", err)
		return
	}
	if was.Held {
		p.laneNotPulled(laneNotPulledHeld, "flai queue hold holds the validating lane's pull, so flai serve moves no story into it: the operator may move one by hand, and flai queue resume lets it pull again", nil,
			"held_by", was.HeldBy)
		return
	}
	items, err := repo.List(false)
	if err != nil {
		p.laneNotPulled(laneNotPulledUnreadable, "flai serve could not list the items, so the validating lane pulls no story: fix the item file the error names", err)
		return
	}
	limit, err := laneLimit(repo, lane)
	if err != nil {
		p.laneNotPulled(laneNotPulledUnreadable, "flai serve could not read the validating lane's WIP limit, so the lane pulls no story: fix wip/kanban/board.md", err)
		return
	}
	in := laneHolds(flow, lane, items)
	var next []mergequeue.Approval
	if in < limit {
		q, err := p.lane.queue(gitOf(p.o), repo, p.o.Now())
		if err != nil {
			p.laneNotPulled(laneNotPulledUnreadable, "flai serve could not work out which approved stories are eligible, so the validating lane pulls no story: fix what the error names", err)
			return
		}
		for _, a := range q.Approvals() {
			if len(a.Reasons) == 0 {
				next = append(next, a)
			}
		}
	}
	log := p.o.Logger.With("root", p.e.Root, "key", p.e.Key)
	d := mergequeue.Deps{Runner: gitOf(p.o), Now: p.o.Now, Preflight: p.lane.preflight, Log: log}
	clean, err := mergequeue.PreflightLook(ctx, d, repo, len(next) > 0)
	if err != nil {
		if ctx.Err() == nil {
			p.laneNotPulled(laneNotPulledPreflight, "the landing's preflight on the main checkout could not run, so the validating lane pulls no story; the next look runs it again", err)
		}
		return
	}
	if now, err := mergequeue.ReadState(repo.CacheDir()); err == nil {
		p.lane.hold.follow(p.o, p.e, repo, was.Preflight, now.Preflight)
	} else {
		p.o.Logger.Warn("merge queue state not read after the validating lane's preflight; the next look follows its hold", "component", "serve", "root", p.e.Root, "key", p.e.Key, "err", err.Error())
	}
	if !clean {
		return
	}
	p.laneMayPull()
	for _, a := range next {
		if in >= limit || ctx.Err() != nil {
			return
		}
		if p.enterLane(repo, flow, lane, a, in+1, limit) {
			in++
		}
	}
}

// enterLane moves approved story a from the state before the lane into it,
// by the lane's transition, as flai, the lane then holding in of its limit,
// and journals the entry; it reports whether the story entered. A story no
// longer in the state before the lane is left as it is, and a move the
// workflow's rules refuse is logged at warn, once while the refusal stands,
// the story keeping its approval and its place for a later look.
func (p *verifyPass) enterLane(repo *workitem.Repo, flow workflow.Workflow, lane workflow.Lane, a mergequeue.Approval, in, limit int) bool {
	warn := func(msg string, err error) {
		p.o.Logger.Warn(msg, "component", "serve", "root", p.e.Root, "key", p.e.Key, "story", a.Story, "lane", lane.State, "err", err.Error())
	}
	it, err := repo.Get(a.Story)
	if err != nil {
		warn("approved story not read; the validating lane pulls it at a later look", err)
		return false
	}
	if s, ok := flow.State(it.Status); !ok || s.Name != lane.Approve {
		return false
	}
	at := p.o.Now().UTC()
	approved := fmt.Sprintf("approved by %s at %s", a.Approved.By, a.Approved.At.UTC().Format(time.RFC3339))
	reason := fmt.Sprintf("%s; flai serve pulled it into the validating lane %s, first in approval order among the eligible, the lane then holding %d of its limit of %d (ADR-0394)",
		approved, lane.State, in, limit)
	if _, err := repo.Transition(it, lane.State, workflow.MoverFlai, reason, at); err != nil {
		if p.lane.refused[a.Story] != err.Error() {
			p.lane.refused[a.Story] = err.Error()
			warn("approved story not moved into the validating lane; it keeps its approval and its place", err)
		}
		return false
	}
	delete(p.lane.refused, a.Story)
	p.journal(hostapi.Entry{At: at.Format(time.RFC3339), Method: laneEnteredMethod, By: a.Approved.By, Outcome: "done",
		Detail: laneEnteredDetail(a, lane, in, limit)})
	p.o.Logger.Info("story entered the validating lane", "component", "serve", "root", p.e.Root, "key", p.e.Key, "story", a.Story, "lane", lane.State,
		"from", lane.Approve, "approved_by", a.Approved.By, "approved_at", a.Approved.At.UTC().Format(time.RFC3339), "in", in, "limit", limit)
	return true
}

// laneEnteredDetail is the journal's detail of approved story a's entry into
// lane, the lane then holding in of its limit: the story first, as the state
// job's entries begin, then where it came from, who approved it and when,
// and the lane's room after it.
func laneEnteredDetail(a mergequeue.Approval, lane workflow.Lane, in, limit int) string {
	return fmt.Sprintf("%s entered %s from %s, approved by %s at %s; the lane holds %d of its limit of %d, room for %d more",
		a.Story, lane.State, lane.Approve, a.Approved.By, a.Approved.At.UTC().Format(time.RFC3339), in, limit, max(0, limit-in))
}

// laneHolds is how many of items are stories in lane, by their state's name
// or an alias; an epic counts in no limit.
func laneHolds(flow workflow.Workflow, lane workflow.Lane, items []*workitem.Item) int {
	n := 0
	for _, it := range items {
		if it.Type != workitem.Story {
			continue
		}
		if s, ok := flow.State(it.Status); ok && s.Name == lane.State {
			n++
		}
	}
	return n
}

// laneLimit is lane's WIP limit: the one wip/kanban/board.md gives it under
// its name or an alias, as Board.WIPLimits reads it, which is 1 where
// board.md gives none or is not there (ADR-0394 choice 2), or
// laneLimitDefault, 1, where it gives 0, since a lane with no limit would
// pull every approved story at once.
func laneLimit(repo *workitem.Repo, lane workflow.Lane) (int, error) {
	b, err := repo.LoadBoard()
	if err != nil {
		return 0, err
	}
	if n := b.WIPLimits[lane.State]; n > 0 {
		return n, nil
	}
	return laneLimitDefault, nil
}

// laneNotPulled logs once, until the reason changes, that the lane pulls no
// story and why: a warning with err when something could not be read or
// run, a lifecycle event otherwise.
func (p *verifyPass) laneNotPulled(reason, detail string, err error, fields ...any) {
	if p.lane.said == reason {
		return
	}
	p.lane.said = reason
	args := append([]any{"component", "serve", "root", p.e.Root, "key", p.e.Key, "reason", reason, "detail", detail}, fields...)
	if err != nil {
		p.o.Logger.Warn("validating lane pulls no story", append(args, "err", err.Error())...)
		return
	}
	p.o.Logger.Info("validating lane pulls no story", args...)
}

// laneMayPull logs, once, that a lane said to pull nothing may pull again.
func (p *verifyPass) laneMayPull() {
	if p.lane.said == "" {
		return
	}
	p.o.Logger.Info("validating lane may pull again", "component", "serve", "root", p.e.Root, "key", p.e.Key, "was", p.lane.said)
	p.lane.said = ""
}
