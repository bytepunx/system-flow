package serve

import (
	"context"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/forge"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/sendback"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/verifyrecord"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// resume starts again each agent that ended waiting for an answer or a
// reply, once what answers it is there (answered), in the session it had,
// when its story is underway: in a state of the active or the waiting kind,
// in progress or in review in the baseline. Such a story is counted
// in the limit already, and it holds others rather than being held
// (ADR-0046), so neither holds it back. A story in ready is started again by
// the look, once nothing holds it and the limit has room, like any other;
// one in backlog waits until it is ready (S-0182). A blocked story's agent is
// started again only for the answer to the question it asked, not for a
// message or a conversation that closed, which its first inbox lists once it
// is (ADR-0154); a blocked story in ready is never started, so the look needs
// no such rule. flai serve's own awaiting block (markAwaiting) is no such
// block (ADR-0410 § 3): the look has closed it already when no thread on
// the story awaits the operator any longer, and kept it, naming the next,
// when another still does; one an agent or the operator wrote is left
// open (ADR-0205). A story whose agent runs elsewhere is left alone,
// answered or not (ADR-0242), and so is every story while the project's
// agent block turns the story's agent off (ADR-0372 § 4). A reply on any
// other thread on the story, or one that comes after a run that ended
// otherwise than asking, starts its agent through startOnReplies, which
// leaves to resume each run that what answers it would start here. A run
// whose question the delegate decided is started in the same way, told that the
// delegate did, in place of the operator.
func (l *launcher) resume(ctx context.Context, cfg AgentConfig, repo *workitem.Repo) {
	st := l.dir.AgentStates()[l.entry.Root]
	for id, run := range st.Stories {
		if !asked(run) {
			continue
		}
		answer := answered(repo, run)
		if answer == "" {
			continue
		}
		it, err := repo.Get(id)
		if err != nil || !isUnderway(repo.Flow(), it.Status) || harness.Elsewhere(repo.AgentOf(it)) || agentOff(id, "agent", repo.Manifest.Agent) != nil {
			continue
		}
		if blockedByHand(it) && answer != run.Thread {
			continue
		}
		s := readyStory{ID: id, Agent: cfg.storyAgent(repo, it), Asked: run, Answer: answer}
		if answer == run.Thread && delegateDecided(repo, answer) {
			// told that the delegate decided, and not the operator (ADR-0433 §5)
			s.SentBack = &harness.SentBack{Thread: answer, Replied: true, Reply: threads.Delegate, Decided: true}
			if run.Session != "" {
				s.Resume, s.SentBack.Resumed = run, true
			}
		}
		l.start(ctx, cfg, s)
	}
}

// delegateDecided reports whether the newest reply to the owner of thread is a
// decision of the delegate's, or the resolve that ended the wait for its act
// (ADR-0436), the one reply a resolved thread has.
func delegateDecided(repo *workitem.Repo, thread string) bool {
	th, err := threads.Get(repo, thread)
	if err != nil {
		return false
	}
	_, reply := threads.ReplyToOwner(repo, th)
	return reply != nil && (reply.Decision != nil || !th.Open())
}

// startSentBack starts the agent of each story in a state of the active kind
// and not blocked, but by flai serve's own awaiting block (blockedByHand), that
// flai sent back from review on a failing required check or a requested change,
// while the thread flai serve opened for it is open (ADR-0167): in its last
// run's session, told the thread, or, when that run has no session, in a new
// one, told to take the story up. It starts once per send back: only when the
// story's newest run started before flai sent it back and has ended. A story
// flai serve never ran an agent for is worked from a session of its own, whose
// inbox lists the thread, so nothing is started beside it. Like resume, it
// spends no automatic restart and does not wait for room under the in-progress
// limit, whose place the story kept, and it leaves alone a run the operator
// stopped, which waits for their retry, a story that nothing can start, and one
// whose agent runs elsewhere (ADR-0242).
func (l *launcher) startSentBack(ctx context.Context, cfg AgentConfig, repo *workitem.Repo) {
	st := l.dir.AgentStates()[l.entry.Root]
	// only a story whose pull request flai serve has read can have been sent back
	files, _ := filepath.Glob(forge.StatusPath(repo.CacheDir(), "*"))
	for _, f := range files {
		it, err := repo.Get(strings.TrimSuffix(filepath.Base(f), ".json"))
		if err != nil || it.Type != workitem.Story || !isActive(repo.Flow(), it.Status) || blockedByHand(it) {
			continue
		}
		run := st.Stories[it.ID]
		if run == nil || run.live() || run.Stopped != "" {
			continue
		}
		b, what, ok := sentBackFor(repo, it.ID)
		if !ok {
			continue
		}
		if at, err := time.Parse(time.RFC3339, b.At); err != nil || !startedBefore(run, at) {
			continue
		}
		agent := cfg.storyAgent(repo, it) // the default under it, ADR-0251, and the built-in, ADR-0261
		if cfg.refuseHarness(repo, it.ID, agent) != nil {
			continue
		}
		s := readyStory{ID: it.ID, Agent: agent, SentBack: &harness.SentBack{Thread: b.Thread, What: what}}
		if run.Session != "" {
			s.Resume, s.SentBack.Resumed = run, true
		}
		if l.start(ctx, cfg, s) {
			l.log("agent started for a send back", "story", it.ID, "thread", b.Thread, "resumed", s.SentBack.Resumed)
		}
	}
	l.startQueueSentBack(ctx, cfg, repo, st)
	l.startAcceptSentBack(ctx, cfg, repo, st)
	l.startReplySentBack(ctx, cfg, repo, st)
	l.startKlusterSentBack(ctx, cfg, repo, st)
	l.startRebaseStopped(ctx, cfg, repo, st)
	l.startRecordSentBack(ctx, cfg, repo)
	// last, so that a story any start above is for is told that, and not the
	// reply alone
	l.startOnReplies(ctx, cfg, repo)
}

// startOnReplies starts the agent of each story in progress whose last run
// has ended without having read a reply on an open thread on it, one of its
// tasks, or its narrative (replyStarts, ADR-0407 § 3, ADR-0412): a reply to
// the story's agent as threads.ReplyToOwner finds it, by anyone but that
// agent, whether the run worked, asked, or failed, and whoever opened the
// thread, not only the answer to its own question that resume starts it for.
// It is started in its last run's session, told the thread and who replied,
// or, when that run has no session, in a new one, told to take the story up
// and the thread. It starts once per reply: the run it starts begins after
// the reply, and so has read it whatever it does (replyRead), and two
// replies before it, on one thread or on two, start it once, told the
// newest. Like startSentBack, it spends no automatic restart and does not
// wait for room under the in-progress limit. A story that nothing can start,
// or whose agent runs elsewhere or the manifest turns off (refuseHarness),
// is left with its reply awaiting the agent, recording nothing, and so is
// one the budget state holds (start's gate, S-0534): a later look starts it
// once that no longer holds it. noteReplySentBackOff logs why one is not
// started.
func (l *launcher) startOnReplies(ctx context.Context, cfg AgentConfig, repo *workitem.Repo) {
	for _, r := range replyStarts(repo, l.dir.AgentStates()[l.entry.Root]) {
		agent := cfg.storyAgent(repo, r.it) // the default under it, ADR-0251, and the built-in, ADR-0261
		if cfg.refuseHarness(repo, r.it.ID, agent) != nil {
			continue
		}
		s := readyStory{ID: r.it.ID, Agent: agent, SentBack: &harness.SentBack{Thread: r.reply.Thread, Replied: true, Reply: r.reply.Entry.Author, Decided: r.reply.Decided}}
		if r.run.Session != "" {
			s.Resume, s.SentBack.Resumed = r.run, true
		}
		if l.start(ctx, cfg, s) {
			l.log("agent started for a reply", "story", r.it.ID, "thread", r.reply.Thread, "by", r.reply.Entry.Author, "resumed", s.SentBack.Resumed)
		}
	}
}

// replyStart is a story whose agent waits to be started on a reply on a
// thread on it (startOnReplies): the story, its newest run, and the newest
// such reply.
type replyStart struct {
	it    *workitem.Item
	run   *AgentRun
	reply threads.OwnerReply
}

// replyStarts are the stories, in ID order, whose agent startOnReplies
// starts, each with the newest reply it is started on: a story in a state of
// the active kind, not in review or the validating lane, which a reply sends
// back first (S-1061), with no block but flai serve's own awaiting block
// (blockedByHand), since a block an agent or the operator wrote
// holds its agent (ADR-0407 § 4), and with a newest run that started, has
// ended, not stopped by the operator nor held for its start's wait, and that
// resume does not start for an answer first; and an open thread whose owner
// is that story's agent with a reply to it, by anyone but the run's agent,
// that the run had not read when it ended (replyRead). A story flai serve sent back on
// the operator's reply (replySentBacks) is left to startReplySentBack, and
// one flai serve never ran an agent for to the session that works it. None
// when the threads or the stories cannot be read, which, as resume does with
// what it cannot read, starts nothing.
func replyStarts(repo *workitem.Repo, st AgentState) []replyStart {
	all, err := threads.RepliesToOwners(repo)
	if err != nil {
		return nil
	}
	replies := slices.DeleteFunc(all, func(r threads.OwnerReply) bool { return r.Owner.Kind != threads.OwnerStory })
	if len(replies) == 0 {
		return nil
	}
	sentBack := map[string]bool{}
	for _, b := range replySentBacks(repo, st) {
		sentBack[b.it.ID] = true
	}
	byStory := map[string]replyStart{}
	for _, r := range replies {
		it, err := repo.Get(r.Owner.Story)
		if err != nil || it.Type != workitem.Story || !isActive(repo.Flow(), it.Status) || blockedByHand(it) || sentBack[it.ID] {
			continue
		}
		run := st.Stories[it.ID]
		if run == nil || run.Started == "" || run.Ended == "" || run.live() || run.startHeld() || run.Stopped != "" || run.Outcome == OutcomeStopped {
			continue
		}
		if asked(run) && answered(repo, run) != "" {
			continue // resume starts it for the answer
		}
		if r.Entry.Author == run.Agent || strings.HasPrefix(r.Entry.Author, run.Agent+"-") {
			continue
		}
		at, err := time.Parse(time.RFC3339, r.Entry.At)
		if err != nil || replyRead(repo, run, r.Thread, at) {
			continue
		}
		if kept, seen := byStory[it.ID]; seen && kept.reply.Entry.At > r.Entry.At {
			continue
		}
		byStory[it.ID] = replyStart{it: it, run: run, reply: r}
	}
	out := make([]replyStart, 0, len(byStory))
	for _, id := range slices.Sorted(maps.Keys(byStory)) {
		out = append(out, byStory[id])
	}
	return out
}

// blockedByHand reports whether it has an open block that an agent or the
// operator wrote: any but flai serve's own awaiting block (markAwaiting),
// whose reason names the thread on it that awaits the operator. The starters
// that skip a blocked story skip it for such a block alone, so that the
// awaiting block costs no story an automatic restart, a send back's start,
// or a start on a reply (ADR-0410 § 3).
func blockedByHand(it *workitem.Item) bool {
	for _, b := range it.Blocked {
		if b.Until == "" && workitem.AwaitingThread(b.Reason) == "" {
			return true
		}
	}
	return false
}

// startRebaseStopped starts the agent of each story waiting before the
// validating lane, in review with the lane or the baseline
// (isWaitingBeforeLane), and not blocked by hand (blockedByHand), whose rebase
// stopped on conflicts that flai serve left waiting in its worktree for it
// while the merger cannot run, with the story's own thread for it
// (rebaseStoppedTitle) open (ADR-0401 §3): told that the story stays where it
// is, and how it settles the stop, continues the rebase, and asks for the
// close-out, in its last run's session where it has one, and in a new one
// otherwise, a story flai serve never ran an agent for included, since no
// session works a story in review. It starts once per stop: only when the
// story's newest run started before the thread's newest stop (newestStop) and
// has ended. For a later stop on the thread it starts only while a rebase
// still waits in the worktree, since a run live as the stop was written may
// have settled it; a worktree git cannot read has none (ADR-0428 §3). Like
// startSentBack, it spends no automatic restart, and it leaves alone a run the
// operator stopped, a story that nothing can start, and one whose agent runs
// elsewhere (refuseHarness).
func (l *launcher) startRebaseStopped(ctx context.Context, cfg AgentConfig, repo *workitem.Repo, st AgentState) {
	for _, th := range rebaseStoppedThreads(repo) {
		it, err := repo.Get(th.Anchor.Item)
		if err != nil || it.Type != workitem.Story || !isWaitingBeforeLane(repo.Flow(), it.Status) || blockedByHand(it) {
			continue
		}
		at, later, ok := newestStop(th)
		if !ok {
			continue
		}
		run := st.Stories[it.ID]
		if run != nil && (run.live() || run.Stopped != "" || !startedBefore(run, at)) {
			continue
		}
		if later && !storygit.RebaseInProgress(l.git, repo.WorktreePath(it.ID)) {
			continue
		}
		agent := cfg.storyAgent(repo, it) // the default under it, ADR-0251, and the built-in, ADR-0261
		if cfg.refuseHarness(repo, it.ID, agent) != nil {
			continue
		}
		s := readyStory{ID: it.ID, Agent: agent, SentBack: &harness.SentBack{Thread: th.ID, Stays: it.Status}}
		if run != nil && run.Session != "" {
			s.Resume, s.SentBack.Resumed = run, true
		}
		if l.start(ctx, cfg, s) {
			l.log("agent started for its rebase's stop", "story", it.ID, "thread", th.ID, "stays", it.Status, "resumed", s.SentBack.Resumed)
		}
	}
}

// resolveRebaseStopped resolves, as flai, each story's open thread for a
// rebase's stop its agent settles (rebaseStoppedTitle) once no rebase waits
// in the story's worktree and a close-out that began after the thread's
// newest stop (newestStop, ADR-0428 §3) has passed at its branch's head, as
// the verify record keeps it at that commit (ADR-0401 §3), whatever state the
// story is in. A worktree whose head git cannot read, or a record that cannot
// be read, resolves nothing; a thread that cannot be resolved is warned of and
// tried again at the next look.
func (l *launcher) resolveRebaseStopped(repo *workitem.Repo) {
	for _, th := range rebaseStoppedThreads(repo) {
		id := th.Anchor.Item
		at, _, ok := newestStop(th)
		if !ok {
			continue
		}
		worktree := repo.WorktreePath(id)
		if storygit.RebaseInProgress(l.git, worktree) {
			continue
		}
		out, err := l.git.Run(worktree, "git", "rev-parse", "HEAD")
		head := strings.TrimSpace(out)
		if err != nil || head == "" {
			continue
		}
		rec, ok, err := verifyrecord.Read(verifyrecord.CommitPath(repo.CacheDir(), id, head))
		if err != nil || !ok || !rec.Passed || rec.Commit != head || rec.RanAt.Before(at) {
			continue
		}
		why := fmt.Sprintf("no rebase waits in %s's worktree, and its close-out passed at its branch's head %s, at %s", id, short(head), rec.RanAt.UTC().Format(time.RFC3339))
		if _, err := threads.Resolve(repo, th.ID, storygit.SentBackAuthor, why, l.now()); err != nil {
			l.warn("rebase stop's thread not resolved", "story", id, "thread", th.ID, "err", err.Error())
			continue
		}
		l.log("rebase stop's thread resolved", "story", id, "thread", th.ID, "head", head)
	}
}

// rebaseStoppedThreads are the open threads of stories' own for a rebase's
// stop their agents settle (isRebaseStopped); none when the threads cannot
// be read, which starts and resolves nothing.
func rebaseStoppedThreads(repo *workitem.Repo) []*threads.Thread {
	all, err := threads.List(repo)
	if err != nil {
		return nil
	}
	var out []*threads.Thread
	for _, th := range all {
		if isRebaseStopped(th) {
			out = append(out, th)
		}
	}
	return out
}

// newestStop is when the newest rebase's stop on th, a story's thread for
// them (isRebaseStopped), was written, and whether it is a later one than the
// stop that opened the thread: OpenRebaseStopped writes each later stop as a
// reply on the thread still open (ADR-0428 §3). An entry that says a
// close-out did not continue the rebase (isUncontinued) counts as a stop
// once, until the next real one: an agent that keeps asking for its close-out
// and never settles the stop would otherwise be started without end. ok is
// false when th holds no
// stop, or its newest one's time cannot be read.
func newestStop(th *threads.Thread) (at time.Time, later, ok bool) {
	var stops []threads.Entry
	again := false
	for _, e := range th.Entries() {
		if !isStop(e) || again && isUncontinued(e.Text) {
			continue
		}
		again = isUncontinued(e.Text)
		stops = append(stops, e)
	}
	if len(stops) == 0 {
		return time.Time{}, false, false
	}
	at, err := time.Parse(time.RFC3339, stops[len(stops)-1].At)
	return at, len(stops) > 1, err == nil
}

// isStop reports whether e, an entry on a story's thread for its rebase's
// stops, is one: by storygit.SentBackAuthor, but neither of the two other
// entries flai writes there under that name. One is the note that resolved
// the thread, which a reply since may have opened again. The other is why
// flai could not send the story back on the operator's reply there
// (isRefusedText).
func isStop(e threads.Entry) bool {
	return e.Author == storygit.SentBackAuthor && !threads.Resolves(e) && !isRefusedText(e.Text)
}

// startKlusterSentBack starts the agent of each story flai serve's kluster pass
// sent back to in-progress because its deploy, or its checks run against its
// namespace, failed (ADR-0254 §5a), as startSentBack does a forge's: one the
// send back kept with what the pass tried still stands where it put it
// (klusterKept), not blocked by hand (blockedByHand), with the thread flai
// serve opened for it still open, whose last run started before the send back
// and has ended, told of the thread and what failed, in its last run's session
// where it has one. The send back names its thread, so no thread is matched by
// its title.
func (l *launcher) startKlusterSentBack(ctx context.Context, cfg AgentConfig, repo *workitem.Repo, st AgentState) {
	root := mainCheckout(repo)
	for _, ns := range slices.Sorted(maps.Keys(klusterTriedNamespaces(root))) {
		t, ok := readKlusterTried(root, ns)
		if !ok || t.SentBack == nil {
			continue
		}
		it, err := repo.Get(t.Story)
		if err != nil || it.Type != workitem.Story || !klusterKept(it, t) || blockedByHand(it) || !openThread(repo, t.SentBack.Thread) {
			continue
		}
		run := st.Stories[it.ID]
		if run == nil || run.live() || run.Stopped != "" || !startedBefore(run, t.SentBack.At) {
			continue
		}
		agent := cfg.storyAgent(repo, it) // the default under it, ADR-0251, and the built-in, ADR-0261
		if cfg.refuseHarness(repo, it.ID, agent) != nil {
			continue
		}
		s := readyStory{ID: it.ID, Agent: agent, SentBack: &harness.SentBack{Thread: t.SentBack.Thread, What: t.SentBack.Reason, Kluster: true}}
		if run.Session != "" {
			s.Resume, s.SentBack.Resumed = run, true
		}
		if l.start(ctx, cfg, s) {
			l.log("agent started for a send back", "story", it.ID, "thread", t.SentBack.Thread, "resumed", s.SentBack.Resumed)
		}
	}
}

// startQueueSentBack starts the agent of each story the merge queue sent back
// to in-progress (ADR-0176), as startSentBack does a forge's: one whose last
// queue outcome is OutcomeFailing, not blocked by hand (blockedByHand), whose
// last run ended before the send back, with the thread flai serve opened on it
// still open, told of that thread and what failed.
func (l *launcher) startQueueSentBack(ctx context.Context, cfg AgentConfig, repo *workitem.Repo, st AgentState) {
	qs, err := mergequeue.ReadState(repo.CacheDir())
	if err != nil {
		return
	}
	for _, o := range qs.Outcomes {
		if o.Outcome != mergequeue.OutcomeFailing {
			continue
		}
		it, err := repo.Get(o.Story)
		if err != nil || it.Type != workitem.Story || !isActive(repo.Flow(), it.Status) || blockedByHand(it) {
			continue
		}
		run := st.Stories[it.ID]
		if run == nil || run.live() || run.Stopped != "" || !startedBefore(run, o.At) {
			continue
		}
		thread, ok := queueSendBackThread(repo, it.ID)
		if !ok {
			continue
		}
		agent := cfg.storyAgent(repo, it) // the default under it, ADR-0251, and the built-in, ADR-0261
		if cfg.refuseHarness(repo, it.ID, agent) != nil {
			continue
		}
		s := readyStory{ID: it.ID, Agent: agent, SentBack: &harness.SentBack{Thread: thread, What: strings.TrimPrefix(o.Detail, "sent back to in-progress: "), Queue: true}}
		if run.Session != "" {
			s.Resume, s.SentBack.Resumed = run, true
		}
		if l.start(ctx, cfg, s) {
			l.log("agent started for a send back", "story", it.ID, "thread", thread, "resumed", s.SentBack.Resumed)
		}
	}
}

// queueSendBackThread is the open thread the merge queue's send back opened
// on story, by flai serve, and false when there is none.
func queueSendBackThread(repo *workitem.Repo, story string) (string, bool) {
	all, err := threads.For(repo, story)
	if err != nil {
		return "", false
	}
	for _, th := range all {
		if th.Open() && th.Opener() == forgeAuthor && sendback.IsQueueTitle(th.Title) {
			return th.ID, true
		}
	}
	return "", false
}

// startAcceptSentBack starts the agent of each story an acceptance, whoever
// made it, sent back to in-progress over a rebase it could not settle
// (ADR-0248), as startQueueSentBack does the queue's: one not blocked by
// hand (blockedByHand), with
// the thread flai accept opened on it still open, whose last run ended
// before that thread was opened, told of the thread and the paths it
// stopped on, in its last run's session where it has one. A send back by
// hand (I-0397), whose thread flai move opens with the same prefix, starts
// its agent the same way, told who sent it back rather than of a rebase, and
// so does a state job's (ADR-0312 §4), told the state and what stopped it.
// A send back that repeats an earlier one (sendback.IsRepeat, S-0922) starts
// its agent too, told that the thread awaits the operator.
func (l *launcher) startAcceptSentBack(ctx context.Context, cfg AgentConfig, repo *workitem.Repo, st AgentState) {
	for _, th := range acceptSentBackThreads(repo) {
		it, err := repo.Get(th.Anchor.Item)
		if err != nil || it.Type != workitem.Story || !isActive(repo.Flow(), it.Status) || blockedByHand(it) {
			continue
		}
		at, err := time.Parse(time.RFC3339, th.Created)
		if err != nil {
			continue
		}
		run := st.Stories[it.ID]
		if run == nil || run.live() || run.Stopped != "" || !startedBefore(run, at) {
			continue
		}
		agent := cfg.storyAgent(repo, it) // the default under it, ADR-0251, and the built-in, ADR-0261
		if cfg.refuseHarness(repo, it.ID, agent) != nil {
			continue
		}
		b := &harness.SentBack{Thread: th.ID}
		if by, ok := sendback.ByHandMover(th.Title); ok {
			b.ByHand = by // a send back by hand (I-0397): the thread holds why
		} else if state, what, ok := sendback.StateJobOf(th.Title); ok {
			b.Acceptance, b.State = true, state
			b.What = fmt.Sprintf("flai serve's job on entering %s found that %s, and sent the story back; the thread says what failed and how to fix it in its worktree; the move of %s back to review resolves it, and the job runs again once %s is in %s again",
				state, what, it.ID, it.ID, state)
		} else {
			b.Acceptance = true
			b.What = fmt.Sprintf("the acceptance of %s found that %s, which it cannot settle, and sent the story back; the thread says how to settle it in its worktree and sync it with flai stream sync %s",
				it.ID, strings.TrimPrefix(th.Title, storygit.SentBackPrefix), it.ID)
		}
		if sendback.IsRepeat(th) {
			b.Repeat = true
			b.What += "; it repeats an earlier send back over the same paths with only flai's commits on the main branch between, so flai asked the operator on the thread, which the move back to review does not resolve: the story stays in progress until the operator resolves it, so leave the thread to the operator and do what they answer there"
		}
		s := readyStory{ID: it.ID, Agent: agent, SentBack: b}
		if run.Session != "" {
			s.Resume, s.SentBack.Resumed = run, true
		}
		if l.start(ctx, cfg, s) {
			l.log("agent started for a send back", "story", it.ID, "thread", th.ID, "resumed", s.SentBack.Resumed)
		}
	}
}

// startReplySentBack starts the agent of each story flai serve sent back to
// in-progress on the operator's reply on a thread on it or on one of its tasks
// (sendBackOnReplies, S-1061), as startSentBack does a forge's: one not blocked
// by hand (blockedByHand), with that thread still open, or resolved once the
// act a decision left the operator was done (replySentBacks), told
// of the thread, whose reply it is, and the state the story waited in, in its
// last run's session where it has one, and in a new one, told to take the story
// up, otherwise, a story flai serve never ran an agent for included, as
// startRebaseStopped allows, since the operator, not the agent, sent it on its
// way. It starts once per send back: only when the story's newest run started
// before it and has ended. Like startSentBack, it spends no automatic restart,
// and it leaves alone a run the operator stopped, a story that nothing can
// start, and one whose agent runs elsewhere or the manifest turns off
// (refuseHarness); noteReplySentBackOff logs the agent's being off.
func (l *launcher) startReplySentBack(ctx context.Context, cfg AgentConfig, repo *workitem.Repo, st AgentState) {
	for _, b := range replySentBacks(repo, st) {
		agent := cfg.storyAgent(repo, b.it) // the default under it, ADR-0251, and the built-in, ADR-0261
		if cfg.refuseHarness(repo, b.it.ID, agent) != nil {
			continue
		}
		replier, decided := b.replier(repo)
		theirs := openedBy(repo, b.thread, replier)
		if decided {
			theirs = openedByOperator(repo, b.it.ID, b.thread)
		}
		s := readyStory{ID: b.it.ID, Agent: agent, SentBack: &harness.SentBack{Thread: b.thread, RepliedIn: b.from, Reply: replier, Decided: decided, Theirs: theirs}}
		if b.resolved {
			// nothing is left to answer or resolve on it: the decision is done as on a story in progress
			s.SentBack = &harness.SentBack{Thread: b.thread, Replied: true, Reply: threads.Delegate, Decided: true}
		}
		if b.run != nil && b.run.Session != "" {
			s.Resume, s.SentBack.Resumed = b.run, true
		}
		if l.start(ctx, cfg, s) {
			l.log("agent started for a send back", "story", b.it.ID, "thread", b.thread, "resumed", s.SentBack.Resumed)
		}
	}
}

// noteReplySentBackOff logs, once for each send back, that flai serve starts
// no agent for a story sent back on the operator's reply that
// startReplySentBack would start (replySentBacks, S-1061), and why: the
// agent host action is off for the project, cfg.Enabled false, or the
// manifest's agent block turns the story's agent off (ADR-0372 § 4). said
// is what the last look logged, by story and the send back's time, and the
// answer what this one holds, for the next look: nil while the agent is on,
// so that a send back still held once the agent is turned off again is
// logged again. It logs the same, once for each reply, of each story whose
// agent startOnReplies would start on a reply on a thread on it
// (replyStarts, ADR-0407 § 4), and why: the agent host action off, or what
// refuses its start (refuseHarness), the manifest's turning it off, its
// harness that does not resolve or is turned off, or its running elsewhere.
// The budget state's hold on its start is logged by sayHeld, as every start
// it holds is.
func (l *launcher) noteReplySentBackOff(repo *workitem.Repo, cfg AgentConfig, said map[string]bool) map[string]bool {
	st := l.dir.AgentStates()[l.entry.Root]
	held := map[string]bool{}
	if !cfg.Enabled || agentOff("the story", "agent", repo.Manifest.Agent) != nil {
		for _, b := range replySentBacks(repo, st) {
			key := b.it.ID + " " + b.at.Format(time.RFC3339)
			held[key] = true
			if said[key] {
				continue
			}
			why := "the agent host action is off for this project"
			if err := agentOff(b.it.ID, "agent", repo.Manifest.Agent); cfg.Enabled && err != nil {
				why = err.Error()
			}
			l.log("agent not started for a send back", "story", b.it.ID, "thread", b.thread, "why", why)
		}
	}
	for _, r := range replyStarts(repo, st) {
		why := "the agent host action is off for this project"
		if cfg.Enabled {
			err := cfg.refuseHarness(repo, r.it.ID, cfg.storyAgent(repo, r.it))
			if err == nil {
				continue
			}
			why = err.Error()
		}
		key := "reply " + r.it.ID + " " + r.reply.Thread + " " + r.reply.Entry.At
		held[key] = true
		if said[key] {
			continue
		}
		l.log("agent not started for a reply", "story", r.it.ID, "thread", r.reply.Thread, "by", r.reply.Entry.Author, "why", why)
	}
	if len(held) == 0 {
		return nil
	}
	return held
}

// replySentBack is a story flai serve sent back to in-progress on the
// operator's reply on a thread (S-1061) whose agent waits to be started for
// it: the story, its newest run, nil when it has none, the thread, when the
// send back was made, the state the story waited in, and since when it
// waited: the start of its stretch of waiting states (waitingSince). resolved
// is set when the thread's resolve, ending the wait for the act of a decision,
// sent it back (ADR-0436).
type replySentBack struct {
	it       *workitem.Item
	run      *AgentRun
	thread   string
	at       time.Time
	from     string
	waited   time.Time
	resolved bool
}

// replySentBacks are the stories in a state of the active kind, not blocked by
// hand (blockedByHand), whose newest transition is flai's send back on the
// operator's reply on a thread (replySentBackOf) still open, or resolved while
// the act of a decision waited (threads.ActResolved), and whose newest
// run, if it has one, started before the send back and has ended, not stopped
// by the operator; none when the stories cannot be read, which, as resume does
// with what it cannot read, starts nothing.
func replySentBacks(repo *workitem.Repo, st AgentState) []replySentBack {
	items, err := repo.List(false)
	if err != nil {
		return nil
	}
	var out []replySentBack
	for _, it := range items {
		if it.Type != workitem.Story || !isActive(repo.Flow(), it.Status) || blockedByHand(it) {
			continue
		}
		b, ok := replySentBackOf(repo.Flow(), it)
		if !ok {
			continue
		}
		b.run = st.Stories[it.ID]
		if b.run != nil && (b.run.live() || b.run.Stopped != "" || !startedBefore(b.run, b.at)) {
			continue
		}
		th, err := threads.Get(repo, b.thread)
		if err != nil {
			continue
		}
		if b.resolved = !th.Open(); b.resolved && th.ActResolved(repo) == nil {
			continue
		}
		out = append(out, b)
	}
	return out
}

// replySentBackOf is it's send back on the operator's reply on a thread, when
// its newest transition, into the state it is in, is one: made by
// storygit.SentBackAuthor, with the move note it wrote in the same second
// into the same state giving a reason sendback.ReplyThreadOf reads the
// thread from. The state before it is the one the story waited in, and the
// stretch of waiting states it ended began when waitingSince says of the
// story before the send back, so that a reply written in review is still
// found for a story sent back from the validating lane.
func replySentBackOf(w workflow.Workflow, it *workitem.Item) (replySentBack, bool) {
	n := len(it.Transitions)
	if n < 2 {
		return replySentBack{}, false
	}
	last, before := it.Transitions[n-1], it.Transitions[n-2]
	if last.By != storygit.SentBackAuthor || last.To != it.Status {
		return replySentBack{}, false
	}
	at, err := time.Parse(workitem.TimeFormat, last.At)
	if err != nil {
		return replySentBack{}, false
	}
	prior := *it
	prior.Transitions = it.Transitions[:n-1]
	waited := waitingSince(w, &prior)
	thread, _ := sendback.ReplyThreadOf(moveReason(it, last))
	if thread == "" {
		return replySentBack{}, false
	}
	return replySentBack{it: it, thread: thread, at: at, from: before.To, waited: waited}, true
}

// openedBy reports whether who, not empty, opened thread: the operator's
// own thread on a story, which is theirs to resolve (ADR-0410 §2).
func openedBy(repo *workitem.Repo, thread, who string) bool {
	if who == "" {
		return false
	}
	th, err := threads.Get(repo, thread)
	return err == nil && th.Opener() == who
}

// openedByOperator reports whether the operator opened thread, on story: a
// thread the delegate decided is still theirs to resolve then.
func openedByOperator(repo *workitem.Repo, story, thread string) bool {
	th, err := threads.Get(repo, thread)
	return err == nil && threads.OperatorName(repo, story, th.Opener())
}

// replier is the author of b's thread's newest reply since the story came to
// wait (waitingSince), as threads.OperatorReplies finds it, and whether it is
// a decision of the delegate's rather than the operator's own; empty when
// none is found, which the agent is told as the operator.
func (b replySentBack) replier(repo *workitem.Repo) (name string, decided bool) {
	replies, err := threads.OperatorReplies(repo, b.it.ID, b.waited)
	if err != nil {
		return "", false
	}
	for _, r := range replies {
		if r.Thread == b.thread {
			return r.Entry.Author, r.Entry.Decision != nil
		}
	}
	return "", false
}

// resolveAcceptSentBack resolves, as flai serve, each open thread flai
// accept opened on a story it sent back (ADR-0248), and each a state job
// opened (ADR-0312 §4), once the story is back in review or a later state of
// the waiting kind, or in the state the job ran for, moved there after the
// thread was opened, so that the thread holds the story no longer. The
// story's move back to review resolves them first (ADR-0410 §2); this
// settles one that move missed, as a move flai serve made. A thread whose
// send back repeated an earlier one over the same conflict
// (sendback.IsRepeat, S-0922) awaits the operator and is left open, for
// them to resolve (ADR-0410 §4). One that cannot be resolved is warned of
// and tried again at the next look.
func (l *launcher) resolveAcceptSentBack(repo *workitem.Repo) {
	for _, th := range acceptSentBackThreads(repo) {
		it, err := repo.Get(th.Anchor.Item)
		if err != nil || sendback.IsRepeat(th) {
			continue
		}
		state, _, ofState := sendback.StateJobOf(th.Title)
		inState := ofState && it.Status == state
		if !inState && !isWaiting(repo.Flow(), it.Status) {
			continue
		}
		at, err := time.Parse(time.RFC3339, th.Created)
		back := it.EnteredAt()
		if err != nil || back.Before(at) {
			continue
		}
		since := back.UTC().Format(time.RFC3339)
		why := fmt.Sprintf("%s is back in %s since %s, after the send back; its next acceptance takes it up again", it.ID, it.Status, since)
		switch {
		case inState:
			why = fmt.Sprintf("%s is back in %s since %s, after the send back; the state's job runs again", it.ID, state, since)
		case ofState:
			why = fmt.Sprintf("%s is back in %s since %s, after the send back; the state's job runs again once it is in %s", it.ID, it.Status, since, state)
		}
		if _, err := threads.Resolve(repo, th.ID, forgeAuthor, why, l.now()); err != nil {
			l.warn("send back thread not resolved", "story", it.ID, "thread", th.ID, "err", err.Error())
			continue
		}
		l.log("send back thread resolved", "story", it.ID, "thread", th.ID)
	}
	l.resolveRebaseStopped(repo)
}

// acceptSentBackThreads are the open threads flai accept opened on the
// stories an acceptance sent back (ADR-0248); none when the threads cannot
// be read, which, as resume does with what it cannot read,
// starts and resolves nothing.
func acceptSentBackThreads(repo *workitem.Repo) []*threads.Thread {
	all, err := threads.List(repo)
	if err != nil {
		return nil
	}
	var out []*threads.Thread
	for _, th := range all {
		if th.Open() && th.Anchor.Item != "" && th.Opener() == storygit.SentBackAuthor && strings.HasPrefix(th.Title, storygit.SentBackPrefix) {
			out = append(out, th)
		}
	}
	return out
}

// sentBackFor is story's latest send back whose thread is open, and what
// failed, as the move's reason names each failure the thread is for; false
// when there is none, or the kept status cannot be read, which, as resume
// does with what it cannot read, starts nothing.
func sentBackFor(repo *workitem.Repo, story string) (forge.SendBack, string, bool) {
	b, ok, err := OpenSendBack(repo, story)
	if err != nil || !ok {
		return forge.SendBack{}, "", false
	}
	st, _, err := forge.ReadStatus(repo.CacheDir(), story)
	if err != nil {
		return forge.SendBack{}, "", false
	}
	var backs []forge.SendBack
	for _, s := range st.SentBack {
		if s.Thread == b.Thread {
			backs = append(backs, s)
		}
	}
	return b, sendBackReason(st.PullRequest, backs), true
}

// restartEnded starts again, as flai serve agent restart does, the agent of
// each story in a state of the active kind (ADR-0108) and not blocked, but by
// flai serve's own awaiting block (blockedByHand), whose newest run started and
// ended failed, neither asking nor stopped by the operator: in a new session,
// told how the last one ended and that flai serve started it on its own. It
// does so up to cfg.AutoRestarts times in a row; a run that ends at the limit
// gets one thread to the operator instead (S-0294, ADR-0108). A story that
// nothing can start, or whose agent runs elsewhere (ADR-0242), which flai serve
// agent restart refuses, is left alone, with no thread at the limit. One whose
// run ended on the harness's usage limit (afterLimit) is no such failure: it is
// started again once its provider's budget state no longer holds it, which the
// start's gate says, as the probe when the hold has just passed, spending no
// restart, its count as it was (S-0534). Every start here goes through that
// gate, so a story on a held provider waits where it is, and is counted
// nothing.
func (l *launcher) restartEnded(ctx context.Context, cfg AgentConfig, repo *workitem.Repo) {
	st := l.dir.AgentStates()[l.entry.Root]
	for _, id := range slices.Sorted(maps.Keys(st.Stories)) {
		run := st.Stories[id]
		again := afterLimit(run)
		if !again && !endedEarly(run) {
			continue
		}
		it, err := repo.Get(id)
		if err != nil || blockedByHand(it) {
			continue
		}
		// a story waiting before the lane is restarted only while its agent
		// still has its rebase's stop to settle, on that thread (ADR-0401 §3)
		var stop *harness.SentBack
		if !isActive(repo.Flow(), it.Status) {
			th := openRebaseStoppedOn(repo, id)
			if th == nil || !isWaitingBeforeLane(repo.Flow(), it.Status) {
				continue
			}
			stop = &harness.SentBack{Thread: th.ID, Stays: it.Status, Resumed: run.Session != ""}
		}
		agent := cfg.storyAgent(repo, it) // the default under it, ADR-0251, and the built-in, ADR-0261
		if cfg.refuseHarness(repo, it.ID, agent) != nil {
			continue
		}
		if again {
			l.start(ctx, cfg, restartOf(readyStory{ID: id, Agent: agent, AutoRestarts: run.AutoRestarts, AfterLimit: true, Restart: restartWhy(run)}, run, stop))
			continue
		}
		if run.AutoRestarts >= cfg.AutoRestarts {
			l.stopRestarting(repo, cfg, run)
			continue
		}
		n := run.AutoRestarts + 1
		if l.start(ctx, cfg, restartOf(readyStory{ID: id, Agent: agent, AutoRestarts: n, Restart: restartWhy(run)}, run, stop)) {
			l.log("agent restarted on its own", "story", id, "restart", n, "limit", cfg.AutoRestarts)
		}
	}
}

// restartOf is s, the restart of run's story, told its rebase's stop again
// and resuming run's session when stop is not nil, for a story waiting before
// the lane whose agent ended before it settled the stop (ADR-0401 §3).
func restartOf(s readyStory, run *AgentRun, stop *harness.SentBack) readyStory {
	if stop != nil {
		s.SentBack = stop
		if run.Session != "" {
			s.Resume = run
		}
	}
	return s
}

// afterLimit says whether run is one whose story's agent flai serve starts
// again once its provider's budget state no longer holds it (S-0534): it
// started, and ended failed on the harness's usage limit, not asking,
// stopped by the operator, or queued for their retry.
func afterLimit(run *AgentRun) bool {
	return run != nil && run.Started != "" && !run.live() && run.Error == "" && run.Outcome == OutcomeFailed && run.Stopped == "" && run.Queued == "" && run.UsageLimited
}

// autoRestart is which automatic restart n is of limit, as the agent's
// prompt says it, such as "1 of 2"; empty for a start that is not one.
func autoRestart(n, limit int) string {
	if n == 0 {
		return ""
	}
	return fmt.Sprintf("%d of %d", n, limit)
}

// endedEarly says whether run is one flai serve restarts on its own: it
// started, ended failed rather than asking or stopped by the operator, not
// on the harness's usage limit, which its provider's budget state holds
// rather than a restart spent on it (S-0534), and has had no thread opened
// for it at the limit.
func endedEarly(run *AgentRun) bool {
	return run != nil && run.Started != "" && !run.live() && run.Error == "" && run.Outcome == OutcomeFailed && run.Stopped == "" && !run.UsageLimited && run.LimitThread == ""
}

// limitAuthor is who the thread flai serve opens at the limit of automatic
// restarts is by.
const limitAuthor = sendback.ServeAuthor

// stopRestarting opens a thread to the operator on run's story, which ended
// once more than flai serve restarts it on its own, and records it on run so
// that it is opened once. The story's move to review resolves the thread, as
// it shows that an agent went on (ADR-0410 §2), and its text says so. When the thread cannot be opened, it warns once
// and tries again at the next look of a flai serve started since.
func (l *launcher) stopRestarting(repo *workitem.Repo, cfg AgentConfig, run *AgentRun) {
	key := run.Story + " " + run.Started
	if l.untold[key] {
		return
	}
	ends := run.AutoRestarts + 1
	times := fmt.Sprintf("%d times", ends)
	if ends == 1 {
		times = "once"
	}
	limit := restartLimitSaid(cfg.AutoRestarts, cfg.AutoRestartsFrom)
	acts := limitActions(run.Story, cfg.AutoRestarts)
	text := fmt.Sprintf("%[1]s's agent has ended %[2]s in a row with %[1]s in progress, and %[3]s: the story has no agent now. Its last run %[4]s.\n\n"+
		"%[5]s%[6]s\n\n%[7]s",
		run.Story, times, limit, restartWhy(run), countedRuns(repo, run.Story, ends), limitAdviceSaid(acts, cfg.AutoRestarts+1), limitResolvedSaid(run.Story))
	at := l.now().UTC()
	entry := hostapi.Entry{At: at.Format(time.RFC3339), Action: hostapi.ActionAgent, Method: "serve.agent", Project: l.entry.Key, Root: l.entry.Root, By: limitAuthor}
	th, err := threads.NewByFlai(repo, threads.NewOptions{Title: sendback.RestartLimitTitle(run.Story, times), On: run.Story, Author: limitAuthor, Text: text, Now: at, Actions: acts})
	if err != nil {
		if l.untold == nil {
			l.untold = map[string]bool{}
		}
		l.untold[key] = true
		entry.Outcome, entry.Detail = "failed", fmt.Sprintf("could not open a thread on %s, whose agent ended %s in progress: %v", run.Story, times, err)
		if l.record != nil {
			l.record(entry)
		}
		l.warn("thread on the restart limit not opened", "story", run.Story, "err", err.Error())
		return
	}
	l.dir.updateAgent(l.entry.Root, func(s *AgentState) {
		for _, r := range []*AgentRun{s.Stories[run.Story], s.Last} {
			if r.same(run) {
				r.LimitThread = th.ID
			}
		}
	})
	entry.Outcome, entry.Detail = "done", fmt.Sprintf("opened %s: %s's agent ended %s in progress, and flai serve restarts it no more", th.ID, run.Story, times)
	if l.record != nil {
		l.record(entry)
	}
	l.log("agent not restarted: at the limit", "story", run.Story, "ended", ends, "thread", th.ID)
}

// limitActions are the steps the thread at the limit of automatic restarts
// carries for the operator (ADR-0402 § 2, S-1056): a new agent for story,
// and this project's agent.auto_restarts set to one more than limit, the
// limit its agent reached, whether that came from the manifest, the host, or
// flai serve's default, since the project's setting is over the host's
// (ADR-0368).
func limitActions(story string, limit int) []actions.Action {
	return []actions.Action{actions.RestartAgent(story), actions.RaiseAutoRestarts(limit + 1)}
}

// limitAdviceSaid is the last paragraph of the thread at the limit, what
// each of acts, limitActions's, does, by its label, with n the limit the
// second sets (ADR-0402 § 3): it names no command. The host's limit has no
// action (I-0489), so it stays words.
func limitAdviceSaid(acts []actions.Action, n int) string {
	return fmt.Sprintf("**%s** starts it again, as Retry on the story's page does, and its count again from 0. "+
		"**%s** sets this project's agent.auto_restarts to %d, one more than the limit it reached, so that flai serve restarts a story's agent of this project on its own once more before it stops; it starts no agent itself. "+
		"The host's agent.auto_restarts, which applies where a project sets none, has no button here (I-0489) and is changed on the host in a shell.",
		acts[0].Label, acts[1].Label, n)
}

// limitResolvedSaid is the thread at the limit's last paragraph, which says
// that the move of story to review resolves it, since an agent went on to
// make it (ADR-0410 §2).
func limitResolvedSaid(story string) string {
	return fmt.Sprintf("The move of %s to review resolves this thread, since an agent went on to make it.", story)
}

// restartLimitSaid is what the thread at the limit says of the limit on automatic
// restarts, n, and where it came from (ADR-0368): the project's manifest,
// the host's configuration, or flai serve's default with neither set; an
// empty source is the host's, as before a project could set one.
func restartLimitSaid(n int, source string) string {
	from := "the host's agent.auto_restarts"
	switch source {
	case manifest.RestartsFromProject:
		from = "this project's agent.auto_restarts"
	case manifest.RestartsFromDefault:
		if n > 0 {
			return fmt.Sprintf("flai serve has restarted it on its own %d %s, as many as it does by default with agent.auto_restarts set neither in this project's manifest nor on the host, and restarts it no more", n, oneOrMany(n, "time", "times"))
		}
		from = "agent.auto_restarts"
	}
	if n > 0 {
		return fmt.Sprintf("flai serve has restarted it on its own %d %s, as many as %s allows, and restarts it no more", n, oneOrMany(n, "time", "times"), from)
	}
	return fmt.Sprintf("flai serve does not restart a story's agent on its own here (%s is 0)", from)
}

// withProjectRestarts is c with the project's manifest's agent.auto_restarts
// over the host's limit when the manifest names one (ADR-0368): each look
// opens the main checkout's manifest again, so a change applies at the next
// look without a restart of flai serve.
func (c AgentConfig) withProjectRestarts(m manifest.Manifest) AgentConfig {
	if n := m.AutoRestarts(); n != nil {
		c.AutoRestarts, c.AutoRestartsFrom = *n, manifest.RestartsFromProject
	}
	return c
}

// countedRuns is the paragraph of the thread at the limit of automatic
// restarts that lists the agent events of story's last ends runs, the runs
// the thread counts, oldest first, from the ends-th last started event on,
// one list line each with its time, what the run came to, and why in a code
// span (S-0532): a started event and its end make two lines, so the operator
// reads each restart and how it ended. Fewer started events than ends, as a
// log that lost some has, list what there is; none leave the paragraph out,
// as an empty string, and the thread reads as it did before the event log.
func countedRuns(repo *workitem.Repo, story string, ends int) string {
	events := inbox.AgentEventsOf(repo, story, time.Time{})
	from, seen := -1, 0
	for i := len(events) - 1; i >= 0 && seen < ends; i-- {
		if events[i].To == inbox.AgentStarted {
			from, seen = i, seen+1
		}
	}
	if from < 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("Its agent events since the first of those runs, oldest first:\n\n")
	for _, e := range events[from:] {
		b.WriteString("- " + e.At + " " + e.To)
		if why := strings.Join(strings.Fields(e.Fields[inbox.FieldWhy]), " "); why != "" {
			b.WriteString(": " + codeSpan(why))
		}
		b.WriteString("\n")
	}
	b.WriteString("\n")
	return b.String()
}

// asked says whether run ended asking: a question on a thread, or on a
// conversation with another story's agent (S-0335).
func asked(run *AgentRun) bool {
	return run != nil && run.Outcome == OutcomeAsked && (run.Thread != "" || len(run.Conversations) > 0)
}

// awaits is what a run that ended asking waits for, as the reason its story
// is not started says it: an answer to its question to the operator, the
// reply of the agent of each story it waits on, or both.
func (r *AgentRun) awaits() string {
	var on []string
	if r.Thread != "" {
		on = append(on, "an answer to "+r.Thread)
	}
	if len(r.Conversations) > 0 {
		who := "the other story's agent"
		switch {
		case len(r.WaitsOn) == 1:
			who = r.WaitsOn[0] + "'s agent"
		case len(r.WaitsOn) > 1:
			who = "the agents of " + strings.Join(r.WaitsOn, ", ")
		}
		on = append(on, who+" to reply on "+strings.Join(r.Conversations, ", "))
	}
	return "waiting for " + strings.Join(on, " and for ")
}

func oneOrMany(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
