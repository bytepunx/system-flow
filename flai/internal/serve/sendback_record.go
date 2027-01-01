package serve

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/mdlint"
	"github.com/bytepunx/system-flow/flai/internal/sendback"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// A send back whose thread could not be written (ADR-0432, I-0614). A rebase
// and resolve job or a state job moves the story to in-progress and then
// writes the thread flai serve starts the story's agent on. When that write
// fails, the job's record names no thread: the launcher starts the agent from
// the record instead, and the job tells the operator in the journal and on a
// thread of flai serve's own on system-flow.yaml.

// sendBackThreadMethod is the journal method of a send back's thread that
// could not be written, one of its own so that flai stats counts the entry as
// no validation.
const sendBackThreadMethod = "sendback.thread"

// unthreadedTitle is the title of the operator's thread on story's send back
// with no thread.
func unthreadedTitle(story string) string {
	return workitem.CleanTitle(fmt.Sprintf("flai serve could not write the thread of %s's send back", story))
}

// startRecordSentBack starts the agent of each story in progress whose last
// move is the send back of its rebase and resolve job or its state job, with
// no thread in the job's record (unthreadedJob, ADR-0432): told the job, its
// reason, and its log, in its last run's session where it has one. It starts
// once per job, only when the story's newest run began before the send back
// and has ended, and like startAcceptSentBack it spends no automatic restart,
// does not wait for room, and leaves alone a story blocked by hand, one flai
// serve never ran an agent for, a run the operator stopped, and one whose
// agent is off or runs elsewhere (refuseHarness).
func (l *launcher) startRecordSentBack(ctx context.Context, cfg AgentConfig, repo *workitem.Repo) {
	items, err := repo.List(false)
	if err != nil {
		return
	}
	// read here, so that a story another send back started at this look is live
	st := l.dir.AgentStates()[l.entry.Root]
	for _, it := range items {
		if it.Type != workitem.Story || !isActive(repo.Flow(), it.Status) || blockedByHand(it) {
			continue
		}
		run := st.Stories[it.ID]
		if run == nil || run.live() || run.Stopped != "" || !startedBefore(run, it.EnteredAt()) {
			continue
		}
		job, ok := l.unthreadedJob(repo, it)
		if !ok {
			continue
		}
		agent := cfg.storyAgent(repo, it) // the default under it, ADR-0251, and the built-in, ADR-0261
		if cfg.refuseHarness(repo, it.ID, agent) != nil {
			continue
		}
		b := &harness.SentBack{Job: job.ID, Log: closeout.JobLogPath(repo.CacheDir(), job), What: job.Reason, Acceptance: true, State: job.State}
		s := readyStory{ID: it.ID, Agent: agent, SentBack: b}
		if run.Session != "" {
			s.Resume, b.Resumed = run, true
		}
		if l.start(ctx, cfg, s) {
			l.log("agent started for a send back with no thread", "story", it.ID, "job_id", job.ID, "resumed", b.Resumed)
		}
	}
}

// unthreadedJob is the job that made it's last move, flai's send back of it,
// and whose record names no thread: its rebase and resolve job or its state
// job. The move's note on the story holds the reason the job gave, which
// names the job and which the job's record begins with, so that the record of
// an earlier send back is not taken for the last move's. False when there is
// none; a record that cannot be read is warned of once and taken as none.
func (l *launcher) unthreadedJob(repo *workitem.Repo, it *workitem.Item) (closeout.Job, bool) {
	reason := sentBackReason(it)
	if reason == "" {
		return closeout.Job{}, false
	}
	for _, read := range []func(cacheDir, story string) (closeout.Job, bool, error){closeout.ReadJob, closeout.ReadStateJob} {
		job, ok, err := read(repo.CacheDir(), it.ID)
		if err != nil {
			l.warnUnreadJob(it.ID, err)
			continue
		}
		if ok && !job.Running() && job.Outcome == closeout.OutcomeSentBack && job.Thread == "" && strings.HasPrefix(job.Reason, reason) {
			return job, true
		}
	}
	return closeout.Job{}, false
}

// warnUnreadJob warns that story's job could not be read, for err, once for
// each error, rather than at each look.
func (l *launcher) warnUnreadJob(story string, err error) {
	key := story + " " + err.Error()
	if l.unread[key] {
		return
	}
	if l.unread == nil {
		l.unread = map[string]bool{}
	}
	l.unread[key] = true
	l.warn("job of a story sent back not read", "story", story, "err", err.Error())
}

// sentBackReason is the first line of the reason it's newest transition, into
// the state it is in, gives, when storygit.SentBackAuthor made it; else "".
func sentBackReason(it *workitem.Item) string {
	n := len(it.Transitions)
	if n == 0 || it.Transitions[n-1].By != storygit.SentBackAuthor || it.Transitions[n-1].To != it.Status {
		return ""
	}
	return moveReason(it, it.Transitions[n-1])
}

// moveReason is the first line of the reason move, a transition of it, gives
// in its note, as workitem's move writes it: "- <at>: moved to <state>:
// <reason>"; "" when it has none.
func moveReason(it *workitem.Item, move workitem.Transition) string {
	note, last := "- "+move.At+": moved to "+move.To+": ", ""
	for line := range strings.Lines(it.Body) {
		if reason, ok := strings.CutPrefix(strings.TrimRight(line, "\r\n"), note); ok {
			last = reason
		}
	}
	return last
}

// unthreaded tells the operator that job, of kind method's journal entries,
// sent story back with no thread, since writing it failed with err, and says
// the same in the job's reason (ADR-0432): in the journal, and on a thread by
// flai serve on system-flow.yaml, or an entry on the one open, in words that
// do not change and with err in a block, naming whether flai serve starts the
// story's agent from the job's record, and with the operator's step when it
// cannot. It answers the thread, nil when it could not be written either,
// which the journal then says too.
func (p *verifyPass) unthreaded(repo *workitem.Repo, job *closeout.Job, err error) *threads.Thread {
	story, log := job.Story, closeout.JobLogPath(repo.CacheDir(), *job)
	detail := fmt.Sprintf("%s job %s sent %s back, and its thread could not be opened: %v", story, job.ID, story, err)
	agent, acts := p.unthreadedAgent(story)
	text := fmt.Sprintf("flai serve's job %s sent %s back to its agent, and could not write the thread that says why:\n\n%s\n\n%s\n\n"+
		"What kept this thread from being written, such as a full disk, may keep others: see to that, then resolve this thread. The job's whole output is in `%s`.",
		job.ID, story, mdlint.Fenced(err.Error()), agent, log)
	th, told := p.tellOperator(repo, unthreadedTitle(story), text, acts)
	if told != nil {
		p.o.Logger.Warn("operator's thread on a send back with no thread not opened", "component", "serve", "root", p.e.Root, "story", story, "job_id", job.ID, "err", told.Error())
		detail += fmt.Sprintf("; nor could the operator's on %s: %v", manifest.File, told)
	} else {
		detail += "; the operator is told on " + th.ID
	}
	p.journal(hostapi.Entry{Method: sendBackThreadMethod, By: job.By, Outcome: "failed", Detail: detail})
	job.Reason += fmt.Sprintf("; but its thread could not be opened (%v), so this record says why it was sent back", err)
	return th
}

// unthreadedAgent is what the operator's thread on story's send back with no
// thread says of its agent, with the operator's steps when flai serve cannot
// start it from the job's record.
func (p *verifyPass) unthreadedAgent(story string) (string, []actions.Action) {
	if why := p.agentCanRun(story); why != nil {
		return fmt.Sprintf("flai serve starts %s's agent from the job's record once it can, and now it cannot: %v.", story, why), carriedActions(why)
	}
	if p.o.Dir.AgentStates()[p.e.Root].Stories[story] == nil {
		restart := actions.RestartAgent(story)
		return fmt.Sprintf("flai serve has run no agent for %s on this host, so it starts none. Whoever works %s reads why in the story's notes; **%s** has flai serve start one.", story, story, restart.Label), []actions.Action{restart}
	}
	return fmt.Sprintf("flai serve starts %s's agent from the job's record instead, so the send back needs nothing from you, unless the story is blocked.", story), nil
}

// tellOperator writes text with acts on the open thread by flai serve on
// system-flow.yaml titled title, or opens it, and quotes text whole when the
// project's markdown lint refuses it, as sendback.Thread does.
func (p *verifyPass) tellOperator(repo *workitem.Repo, title, text string, acts []actions.Action) (*threads.Thread, error) {
	th, err := p.writeOperator(repo, title, text, acts)
	var refused *mdlint.Error
	if errors.As(err, &refused) {
		return p.writeOperator(repo, title, sendback.QuotedWhole(text, refused), acts)
	}
	return th, err
}

// writeOperator writes text as it is, as tellOperator says.
func (p *verifyPass) writeOperator(repo *workitem.Repo, title, text string, acts []actions.Action) (*threads.Thread, error) {
	now := p.o.Now()
	open, err := threads.OpenByFlai(repo, manifest.File, forgeAuthor, title)
	if err != nil {
		return nil, err
	}
	if len(open) > 0 {
		return threads.ReplyWith(repo, open[0].ID, forgeAuthor, text, now, threads.Marks{Actions: acts})
	}
	return threads.NewByFlai(repo, threads.NewOptions{Title: title, On: manifest.File, Author: forgeAuthor, Text: text, Now: now, Actions: acts})
}
