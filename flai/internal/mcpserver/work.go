package mcpserver

import (
	"context"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/issues"
	"github.com/bytepunx/system-flow/flai/internal/perf"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// What wait_for_work answers with (S-0097).
const (
	WorkResume = "resume" // this agent's own story is still in progress
	WorkThread = "thread" // a thread awaiting this agent was written to while it waited
	WorkPull   = "pull"   // a story is ready, the in-progress limit leaves room for it, and review is under its limit

	WaitingForRoom   = "room"   // a story is ready, and the in-progress limit is full
	WaitingForReview = "review" // a story is ready, and review is full: it waits on acceptance (S-0243)
	WaitingForReady  = "ready"  // no story is ready
	WaitingForHeld   = "held"   // every ready story is blocked, or held by an open story's claim or its after (S-0128, S-0130, S-1094)
)

// WorkIn bounds one wait.
type WorkIn struct {
	TimeoutSeconds int `json:"timeout_seconds,omitempty" jsonschema:"how long to wait in seconds; the tool's description gives the default and the most this server holds; call it again when it times out"`
}

// WorkOut is what an idle agent should do next, or why there is nothing yet.
type WorkOut struct {
	Reason     string               `json:"reason" jsonschema:"resume: your story is still in progress, go back to it; thread: a thread awaiting you, awaiting 'you' as inbox says, was written to; pull: pull story now; empty when it timed out"`
	Story      *workitem.BoardCard  `json:"story,omitempty" jsonschema:"the story to resume or to pull"`
	Threads    []ThreadSummary      `json:"threads" jsonschema:"threads awaiting you, those you take part in or on your own story, that were written to since wait_for_work last answered; never one awaiting the operator or another"`
	Ready      []workitem.BoardCard `json:"ready" jsonschema:"stories ready to pull, in pull order; one an open story's claim holds (an overlap with a story in progress holds only when a trial merge of that story's branch at this one's base conflicts, ADR-0230), or that waits for a story it names in after, carries held with the reason and what clears it, and is not offered; nor is one that is blocked"`
	CanPull    bool                 `json:"can_pull" jsonschema:"whether the in-progress limit leaves room and review is under its limit, so that one may be pulled"`
	PullHold   string               `json:"pull_hold,omitempty" jsonschema:"why no story may be pulled now: the in-progress limit is full, or review is full and waits on acceptance"`
	WaitingFor string               `json:"waiting_for,omitempty" jsonschema:"when it timed out: room, when a story is ready but the in-progress limit is full; review, when a story is ready but review is full and waits on the operator's acceptance; held, when every ready story is held or blocked (ready says which: held gives the reason, and item_get gives a blocked one's); ready, when no story is ready"`
	TimedOut   bool                 `json:"timed_out"`
	// review is set when review being full, not the in-progress limit, is
	// what holds the pull (S-0243).
	review bool
}

// work says what an idle agent should do now, if anything: resume its own
// story, answer a thread written to since `since`, or pull the first ready
// story that is neither held nor blocked when the in-progress limit leaves
// room and review is under its limit (a held or blocked one keeps its place
// and is offered once clear, S-0128, S-1094; a full review holds every one,
// S-0243). A thread that was already
// awaiting the agent before is not work here, so one the agent cannot answer
// does not wake it again and again; inbox lists every thread awaiting it. Only
// a thread awaiting the agent counts, so the operator's threads never wake it
// (ADR-0181).
func (s *server) work(ctx context.Context, since time.Time) (WorkOut, error) {
	view, err := s.boardView(ctx, false)
	if err != nil {
		return WorkOut{}, err
	}
	out := WorkOut{Ready: view.ReadyInPullOrder(), CanPull: view.CanPull(), PullHold: view.PullHold(), Threads: []ThreadSummary{}}
	// the hold is review's only when the in-progress limit has room
	out.review = out.PullHold != "" && out.PullHold == view.ReviewHold()
	if out.Ready == nil {
		out.Ready = []workitem.BoardCard{}
	}
	// the story in progress is in a state of kind active (ADR-0301 §2)
	for _, st := range s.repo.Flow().OfKind(workflow.KindActive) {
		for _, c := range view.Columns[st.Name] {
			if c.Type == workitem.Story && s.mine(c.ID) {
				card := c
				out.Reason, out.Story = WorkResume, &card
				return out, nil
			}
		}
	}
	done := perf.Track(ctx, "threads.read")
	all, err := threads.List(s.repo)
	done()
	if err != nil {
		return WorkOut{}, err
	}
	r := s.reader()
	for _, th := range all {
		if !th.Open() {
			continue
		}
		sum := s.summary(r, th)
		updated, err := time.Parse(workitem.TimeFormat, th.Updated)
		if sum.Awaiting == "you" && err == nil && !updated.Before(since.Truncate(time.Second)) {
			out.Threads = append(out.Threads, sum)
		}
	}
	switch {
	case len(out.Threads) > 0:
		out.Reason = WorkThread
	case out.CanPull && workitem.FirstClear(out.Ready) != nil:
		out.Reason, out.Story = WorkPull, workitem.FirstClear(out.Ready)
	case out.CanPull && len(out.Ready) > 0:
		out.WaitingFor = WaitingForHeld
	case len(out.Ready) > 0 && out.review:
		out.WaitingFor = WaitingForReview
	case len(out.Ready) > 0:
		out.WaitingFor = WaitingForRoom
	default:
		out.WaitingFor = WaitingForReady
	}
	return out, nil
}

// trialJudge is the judge by which repo's holds let an overlap with a story
// in progress hold a ready story only when a trial merge of that story's
// branch at the ready story's base conflicts (ADR-0230), so that
// wait_for_work, story_start, inbox, board, and promote_candidates agree with
// flai serve; nil, the overlap alone, without a runner to run git with or
// outside a git checkout, where no story has a branch to trial-merge.
func trialJudge(repo *workitem.Repo, r execx.Runner) workitem.TrialJudge {
	if r == nil {
		return nil
	}
	return storygit.NewTrialJudge(r, repo, issues.FilesIn(repo, repo.MainRoot, r, time.Now))
}

// mine says whether a story's narrative was last worked on under this
// agent's name, which is how a story in progress is known to be its own.
func (s *server) mine(id string) bool {
	n, err := workitem.ReadNarrative(s.repo.NarrativePath(id))
	return err == nil && n.Agent != "" && n.Agent == s.agent
}

func (s *server) waitForWork(ctx context.Context, req *mcp.CallToolRequest, in WorkIn) (*mcp.CallToolResult, WorkOut, error) {
	timeout := holdFor(in.TimeoutSeconds, workWait, s.maxWait)
	s.workMu.Lock()
	since := s.workSince
	s.workMu.Unlock()
	if since.IsZero() {
		since = s.now()
	}
	answer := func(out WorkOut) WorkOut {
		s.workMu.Lock()
		s.workSince = s.now()
		s.workMu.Unlock()
		return out
	}
	// The fingerprint comes before the first look, as in waitForEvents: a
	// change made while the look runs (trial merges make it long on a loaded
	// host) is then a change to the fingerprint rather than part of it, and
	// wakes the hold (I-0246). The first heartbeat follows the fingerprint, so
	// that it says the wait would see a change.
	before := s.snapshot()
	out, err := s.work(ctx, since)
	if err != nil {
		return nil, WorkOut{}, err
	}
	if out.Reason != "" {
		return nil, answer(out), nil
	}
	deadline := s.after(timeout)
	defer keepAlive(ctx, req, s.beat)()
	tick := time.NewTicker(s.poll)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil, out, ctx.Err()
		case <-deadline:
			out.TimedOut = true
			return nil, answer(out), nil
		case <-s.closing:
			out.TimedOut = true
			return nil, answer(out), nil
		case <-tick.C:
			now := s.snapshot()
			if len(diff(before, now)) == 0 {
				continue
			}
			before = now
			if out, err = s.work(ctx, since); err != nil {
				return nil, WorkOut{}, err
			}
			if out.Reason != "" {
				return nil, answer(out), nil
			}
		}
	}
}
