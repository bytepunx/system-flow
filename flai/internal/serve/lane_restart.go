package serve

import (
	"fmt"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/preview"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// The validating lane's restarts (ADR-0394 choice 6). A state job in the
// lane records, once its rebase passed, the commit of the main branch the
// rebase ran over (closeout.Job.Base), and judges main's move since that
// commit at each step's end and at each poll of a cluster step's wait: only
// when main's head changed since its last judgement, so that a look costs
// one git rev-parse while main stands. The commit does not move with each
// look, as ADR-0282 §3 says of a batch, so a later move that overlaps still
// counts. The judgement is the landing's, preview.LaneMainMove, which reads
// the gate verify_behind_main's own paths, leave-outs, and overlap through
// verify.BehindMainSince (ADR-0395): a move only by paths under flai's
// folders the branch does not change, or by paths outside the story's
// change set, changes nothing, and the job goes on and lands over it. This
// judgement is the job's alone: each suite's flai verify judges the branch
// over the recorded commit (verifyArgv, ADR-0426), so that it does not stop on
// a move the job goes on over, nor send back a story the job restarts.
//
// Any other move ends the job stopped, closeout.OutcomeMainMoved, its later
// steps skipped, sending nothing back, opening no thread, and keeping the
// approval; the next look starts a job for the same entry at main's new head
// (entryHadJob). A job that passed but whose landing main's move refuses
// (landHeldByMain) is restarted the same way, its record's outcome rewritten
// so that it no longer lands. Each restart is journalled once, as
// lane.restarted, after the job's own state.job entry, which flai stats
// counts as the revalidation (metrics.Rework). A story's entry is restarted
// once per head of main: a move to a head it was restarted at already, or to
// a head git cannot say, is logged once and restarts nothing, so that a
// rebase that does not reach main's head never loops.

const (
	// laneRestartedMethod is the journal method of a state job in the lane
	// that main's move restarted. It is no validation itself: the job's own
	// state.job entry is.
	laneRestartedMethod = "lane.restarted"
	// laneLandingStep is the step a restart names when main's move refused
	// the landing of a job that passed.
	laneLandingStep = "landing"
)

// laneRestart is a move of main that ends a lane's state job, seen at the
// end, or in the wait, of its step step.
type laneRestart struct {
	step string
	move preview.LaneMove
}

// mainMoveText says how main moved for a restart of story's job: from which
// commit to which, and the first three paths that overlap the story's
// change, or the judgement's own reason when it names none.
func mainMoveText(story string, m preview.LaneMove) string {
	main := m.Main
	if main == "" {
		main = "the main branch"
	}
	s := fmt.Sprintf("%s moved from %s to %s", main, orUnknown(short(m.From)), orUnknown(short(m.To)))
	if len(m.Paths) > 0 {
		return s + " by paths that overlap " + story + "'s change: " + workitem.Shorten(m.Paths, 3)
	}
	return s + ": " + m.Why
}

// recordBase records, for a job in the lane whose rebase passed, the commit
// of the main branch the rebase ran over: the merge base of the worktree's
// head and main, which is main's head when the rebase ran though main moved
// since. It is what main's moves are judged from, and what each suite's flai
// verify judges the branch over, and main's head is not judged again until it
// moves off it. A base git cannot say is warned of, and the job then judges
// nothing while it runs, its suites judging main's head themselves; its
// landing still judges main.
func (j *stateJob) recordBase() {
	if !j.lane {
		return
	}
	p := j.p
	git := gitOf(p.o)
	warn := func(err error) {
		p.o.Logger.Warn("the commit of main a lane's state job rebased over not read; main's moves are judged at its landing alone", "component", "serve", "root", p.e.Root, "story", j.story, "job_id", j.id, "err", err.Error())
	}
	main, err := storygit.MainBranch(git, p.e.Root)
	if err != nil {
		warn(err)
		return
	}
	out, err := git.Run(j.worktree, "git", "merge-base", "HEAD", "refs/heads/"+main)
	if err != nil {
		warn(err)
		return
	}
	j.over = strings.TrimSpace(out)
	j.judged = j.over
}

// mainMoved judges, for a job in the lane whose rebase recorded the commit
// of main it ran over, main's move since that commit, as the landing judges
// it (preview.LaneMainMove, through p.landing.mainMoved), when main's head
// moved since the last judgement; and reports whether a move that counts
// ends the job, recorded in j.restart as seen at step. A move that does not
// count, or one to a head the story's entry was restarted at already, is
// logged once and the job goes on.
func (j *stateJob) mainMoved(step string) bool {
	if j.restart != nil {
		return true
	}
	if !j.lane || j.over == "" {
		return false
	}
	p := j.p
	repo, err := openRepo(p.o, p.e.Root)
	if err != nil {
		return false
	}
	git := gitOf(p.o)
	head := mainHeadOf(git, repo)
	if head == "" || head == j.judged {
		return false
	}
	j.judged = head
	job := closeout.Job{ID: j.id, Story: j.story, Kind: closeout.KindState, By: j.by, State: j.state, Entry: j.entry, Base: j.over}
	m := p.landing.mainMoved(git, repo, j.item, job)
	if m.To == "" {
		m.To = head
	}
	args := []any{"component", "serve", "root", p.e.Root, "key", p.e.Key, "story", j.story, "job_id", j.id, "step", step, "from", j.over, "to", head}
	switch {
	case m.Why == "":
		p.o.Logger.Info("main moved while a lane's state job ran, only by paths the gate passes over; the job goes on", args...)
		return false
	case p.landing.restartedAt(j.story, j.entry) == m.To:
		p.o.Logger.Warn("main moved while a lane's state job ran, by paths that overlap the story, to the head its entry was restarted at already; the job goes on", append(args, "detail", m.Why)...)
		return false
	}
	j.restart = &laneRestart{step: step, move: m}
	return true
}

// endForRestart sets how job, a state job of story in the lane, ended as
// main's move m restarts it: OutcomeMainMoved, with the reason naming the
// two heads and up to three overlapping paths; and records main's head, so
// that the entry is restarted once per head. Its caller writes job.
func (p *verifyPass) endForRestart(job *closeout.Job, m preview.LaneMove) {
	job.Outcome = closeout.OutcomeMainMoved
	job.Reason = fmt.Sprintf("state job %s on entering %s: %s; flai sent nothing back, opened no thread, and kept the approval, so %s stays in %s and a state job for the same entry starts at the new head (ADR-0394 choice 6)",
		job.ID, job.State, mainMoveText(job.Story, m), job.Story, job.State)
	p.landing.markRestarted(job.Story, job.Entry, m.To)
}

// journalRestart journals lane.restarted once for job, which main's move m
// restarted, seen at step, by flai serve, its detail "<story> job <job>
// step=<step>: restarted in <state>, approval kept: <main> moved from <from>
// to <to> by paths that overlap <story>'s change: <up to three paths>", or
// the judgement's reason in place of the paths when it names none.
func (p *verifyPass) journalRestart(job closeout.Job, m preview.LaneMove, step string) {
	at := p.o.Now().UTC()
	p.journal(hostapi.Entry{At: at.Format(time.RFC3339), Method: laneRestartedMethod, By: queueAuthor, Outcome: "done",
		Detail: fmt.Sprintf("%s job %s step=%s: restarted in %s, approval kept: %s", job.Story, job.ID, step, job.State, mainMoveText(job.Story, m))})
	p.o.Logger.Info("a lane's state job restarted as main moved by paths that overlap the story", "component", "serve", "root", p.e.Root, "key", p.e.Key,
		"story", job.Story, "job_id", job.ID, "step", step, "from", m.From, "to", m.To, "paths", m.Paths)
}

// laneMainMoved restarts story it's state job j, which passed in the lane,
// as main's move m since the job refuses its landing (ADR-0394 choice 6):
// the job's record ends main moved, so that it no longer lands and the next
// look starts a job for the same entry at main's new head, and the restart
// is journalled. A move to a head the entry was restarted at already, or to
// one git cannot say, restarts nothing: the story stays in the lane, its
// approval kept, logged once. The caller holds the story busy.
func (p *verifyPass) laneMainMoved(it *workitem.Item, j closeout.Job, m preview.LaneMove) {
	if m.To == "" || p.landing.restartedAt(it.ID, j.Entry) == m.To {
		p.landWaits(it.ID, landMainMoved, j.ID, m.Why+"; its entry was restarted at this head of main already, or the head cannot be read, so it stays in the validating lane, its approval kept", nil)
		return
	}
	p.endForRestart(&j, m)
	if err := closeout.WriteJob(p.dir(), j); err != nil {
		p.landing.markRestarted(it.ID, j.Entry, "")
		p.landWaits(it.ID, landNotRun, j.ID, "main moved by paths that overlap the story, and flai serve could not record its state job as ended so, so it is not restarted; a later look tries again", err)
		return
	}
	p.landing.forget(it.ID)
	p.journalRestart(j, m, laneLandingStep)
}
