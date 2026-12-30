package serve

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/sendback"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// ADR-0312 §4: a story a state job sent back gets its agent started once, in
// its last session, on the send back's thread, told the state and what
// stopped the job, with no words of an acceptance's rebase.
func TestAStoryAStateJobSentBackGetsItsAgentToldTheState(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.cfg.Command = nil
	lab.cfg.Harnesses = map[string]harness.Host{harness.ClaudeCode: {Program: lab.stub}}
	lab.hold()
	id := lab.readyWith("Sent back by its state job", &manifest.Agent{Harness: harness.ClaudeCode})
	lab.l.look(ctx, false)
	waitFor(t, "it runs", func() bool { return lab.run(id).live() })
	first := lab.run(id)
	lab.move(id, workitem.InProgress)
	lab.move(id, workitem.Review)
	lab.release(id)
	waitFor(t, "it ends in review", func() bool { r := lab.run(id); return !r.live() && r.Outcome == OutcomeWorked })
	lab.endedAgo(id, 3*time.Minute)
	_ = os.Remove(filepath.Join(lab.outDir, "release-"+id))

	st, _ := lab.repo.Get(id)
	if _, err := lab.repo.Transition(st, workitem.InProgress, storygit.SentBackAuthor, "state job: suite smoke failed", lab.now); err != nil {
		t.Fatal(err)
	}
	th, err := sendback.Thread(lab.repo, id, sendback.StateJobTitle(id, workitem.Review, "suite smoke failed"), "The suite smoke failed.", time.Now().Add(-2*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	lab.l.look(ctx, false)
	waitFor(t, "it runs for the send back", func() bool { r := lab.run(id); return r.live() && r.SentBack == th.ID })
	if again := lab.run(id); again.Agent != first.Agent || again.Session != first.Session || again.AutoRestarts != 0 {
		t.Errorf("the same agent, in its session, spending no restart: %+v, first %+v", again, first)
	}
	out := filepath.Join(lab.outDir, id+".txt")
	waitFor(t, "the stub was told the thread", func() bool { got, _ := os.ReadFile(out); return strings.Contains(string(got), th.ID) })
	got, _ := os.ReadFile(out)
	for _, want := range []string{
		"on thread " + th.ID + ": flai serve's job on entering review found that suite smoke failed, and sent the story back",
		"the move of " + id + " back to review resolves it, and the job runs again once " + id + " is in review again",
		"--resume " + first.Session,
	} {
		if !strings.Contains(string(got), want) {
			t.Errorf("the agent was given\n%s\nwithout %q", got, want)
		}
	}
	if strings.Contains(string(got), "the acceptance of") {
		t.Errorf("the agent of a story its state job sent back was told of an acceptance:\n%s", got)
	}
	lab.release(id)
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
}

// ADR-0410 §2: a state job's send back's thread that the move back to review
// missed is resolved once the story is back in review, a state of the
// waiting kind entered after the thread, not only once it is back in the
// state the job ran for, and not while it is in progress.
func TestAStateJobsSendBackIsResolvedOnceTheStoryIsBackInReview(t *testing.T) {
	lab := newAgentLab(t)
	w, problem := workflow.Parse("design/workflows/board.md", statesFlow)
	if problem != nil {
		t.Fatalf("the board: %v", problem)
	}
	lab.repo.Workflow = &w
	id := lab.backlog("Sent back from integration", nil)
	at := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	moveAt := func(to string, n int) {
		t.Helper()
		st, err := lab.repo.Get(id)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := lab.repo.Transition(st, to, "builder-"+id, "the test moves it", at.Add(time.Duration(n)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	for n, to := range []string{workitem.Ready, workitem.InProgress, workitem.Review, integration, workitem.InProgress} {
		moveAt(to, n)
	}
	th, err := sendback.Thread(lab.repo, id, sendback.StateJobTitle(id, integration, "suite smoke failed"), "The suite smoke failed.", at.Add(4*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	get := func() *threads.Thread {
		t.Helper()
		got, err := threads.Get(lab.repo, th.ID)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	lab.l.resolveAcceptSentBack(lab.repo)
	if !get().Open() {
		t.Fatal("the state job's thread was resolved with the story still in progress")
	}
	moveAt(workitem.Review, 5)
	lab.l.resolveAcceptSentBack(lab.repo)
	got := get()
	entries := got.Entries()
	last := entries[len(entries)-1]
	if got.Open() || last.Author != forgeAuthor || !strings.Contains(last.Text, id+" is back in "+workitem.Review+" since") || !strings.Contains(last.Text, "runs again once it is in "+integration) {
		t.Errorf("the thread once the story is back in review: %s %+v", got.Status, entries)
	}
}

// S-0922 criterion 3: once the story is back in review, an acceptance's send
// back thread is resolved, but one whose send back repeated an earlier one
// over the same conflict, which flai asked the operator on, is left open,
// awaiting them.
func TestARepeatedSendBacksThreadStaysOpenOnceTheStoryIsBackInReview(t *testing.T) {
	lab := newAgentLab(t)
	at := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	sentBack := func(title string, repeat bool) (string, string) {
		t.Helper()
		id := lab.backlog(title, nil)
		moveAt := func(to string, n int) {
			t.Helper()
			st, err := lab.repo.Get(id)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := lab.repo.Transition(st, to, "builder-"+id, "the test moves it", at.Add(time.Duration(n)*time.Minute)); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := lab.repo.Create(workitem.NewOptions{Type: workitem.Task, Title: "Work", Parent: id, Owner: "builder-" + id, Now: at}); err != nil {
			t.Fatal(err)
		}
		for n, to := range []string{workitem.Ready, workitem.InProgress, workitem.Review, workitem.InProgress} {
			moveAt(to, n)
		}
		th, err := sendback.Thread(lab.repo, id, storygit.SentBackTitle(storygit.Branch(id), "main", []string{"src/app.go"}), "The rebase stopped.", at.Add(3*time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		if repeat {
			if _, err := threads.Reply(lab.repo, th.ID, storygit.SentBackAuthor, sendback.RepeatLine+"\n\nOperator: settle it.", at.Add(3*time.Minute)); err != nil {
				t.Fatal(err)
			}
		}
		moveAt(workitem.Review, 4)
		return id, th.ID
	}
	once, onceThread := sentBack("Sent back once", false)
	again, againThread := sentBack("Sent back again", true)
	lab.l.resolveAcceptSentBack(lab.repo)
	got, err := threads.Get(lab.repo, onceThread)
	if err != nil {
		t.Fatal(err)
	}
	if got.Open() {
		t.Errorf("the thread of %s, sent back once and back in review, is %s", once, got.Status)
	}
	got, err = threads.Get(lab.repo, againThread)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Open() {
		t.Errorf("the thread of %s's repeated send back was resolved with the story back in review: %+v", again, got.Entries())
	}
	if last := got.Entries()[len(got.Entries())-1]; last.Author != storygit.SentBackAuthor || !strings.Contains(last.Text, sendback.RepeatLine) {
		t.Errorf("the repeated send back's thread ends %+v, not the words for the operator", last)
	}
}

// ADR-0401 §3, §5: the story's agent can be started only while a flai serve
// that serves the project runs, the agent host action is on, the manifest
// does not turn the story's agent off, and the operator has not stopped its
// last run. Each refusal names what turns it on: Turn on agent and Restart
// the agent as the actions it carries, with no command to type, and the
// steps that stay in a shell, or in the manifest, with none (I-0564).
func TestAgentFallbackStoryAgentCanRunNamesWhatStopsIt(t *testing.T) {
	t.Parallel()
	lab := newAgentLab(t)
	id := lab.backlog("Its agent may settle a rebase", nil)
	o := lab.l.dir
	opts := Options{Dir: o, Now: time.Now, Agent: func(string) AgentConfig { return lab.cfg }}
	noStep := func(what, says string) {
		t.Helper()
		err := StoryAgentCanRun(opts, lab.root, id)
		if err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("%s: %v, want it to say %q", what, err, says)
		}
		if acts := carriedActions(err); len(acts) != 0 {
			t.Errorf("%s carries %+v, want no action", what, acts)
		}
	}
	serving := func(root string) {
		t.Helper()
		st := Status{PID: os.Getpid(), Updated: time.Now().UTC().Format(time.RFC3339), Connections: map[string]channel.State{root: {}}}
		if err := o.write(o.status(), st); err != nil {
			t.Fatal(err)
		}
	}
	noStep("with no flai serve", "flai serve is not running on this host")
	serving(t.TempDir())
	noStep("with a flai serve that does not serve the project", "does not serve the project at "+lab.root)
	serving(lab.root)
	if err := StoryAgentCanRun(opts, lab.root, id); err != nil {
		t.Errorf("with flai serve serving the project and the agent on: %v", err)
	}
	lab.cfg.Enabled = false
	refusedAgentOffWant(t, "with the agent host action off, it", StoryAgentCanRun(opts, lab.root, id))
	lab.cfg.Enabled = true
	o.updateAgent(lab.root, func(s *AgentState) {
		s.put(&AgentRun{Story: id, Agent: "builder-" + id, Started: time.Now().UTC().Format(time.RFC3339), Ended: time.Now().UTC().Format(time.RFC3339), Stopped: "alex"})
	})
	err := StoryAgentCanRun(opts, lab.root, id)
	refusedAgentStepWant(t, "with its run stopped by the operator, it", err, "agent.restart", id, "flai serve agent")
	if !strings.Contains(err.Error(), "the operator stopped "+id+"'s agent") {
		t.Errorf("with its run stopped by the operator: %v", err)
	}
	o.updateAgent(lab.root, func(s *AgentState) { delete(s.Stories, id) })
	data, err := os.ReadFile(filepath.Join(lab.root, "system-flow.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lab.root, "system-flow.yaml"), append(data, []byte("agent:\n  enabled: false\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	noStep("with the manifest's agent off", "agent.enabled is false")
}

// ADR-0401 §3: a story in review whose rebase's stop flai serve left for its
// agent, with the story's own thread Rebase stopped: S-nnnn open, gets its
// agent started once, in its last session, on that thread, told the story
// stays in review and how it settles the stop, with no words of a send back;
// the story stays in review. The same story in review without the thread
// gets no agent, and a second look after the run ends starts none again.
func TestAgentFallbackStartsTheAgentOfAStoryInReviewOnItsRebaseStoppedThread(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.cfg.Command = nil
	lab.cfg.Harnesses = map[string]harness.Host{harness.ClaudeCode: {Program: lab.stub}}
	lab.hold()
	id := lab.readyWith("Its rebase stopped in review", &manifest.Agent{Harness: harness.ClaudeCode})
	lab.l.look(ctx, false)
	waitFor(t, "it runs", func() bool { return lab.run(id).live() })
	first := lab.run(id)
	lab.move(id, workitem.InProgress)
	lab.move(id, workitem.Review)
	lab.release(id)
	waitFor(t, "it ends in review", func() bool { r := lab.run(id); return !r.live() && r.Outcome == OutcomeWorked })
	lab.endedAgo(id, 3*time.Minute)
	_ = os.Remove(filepath.Join(lab.outDir, "release-"+id))
	ended := lab.run(id).Started

	lab.l.look(ctx, false)
	if r := lab.run(id); r.live() || r.Started != ended {
		t.Fatalf("a story in review with no thread for its rebase's stop got its agent started: %+v", r)
	}

	th, err := threads.NewByFlai(lab.repo, threads.NewOptions{Title: rebaseStoppedTitle(id), On: id, Author: storygit.SentBackAuthor,
		Text: "The rebase stopped on conflicts in `src/app.go`.", Now: time.Now().Add(-2 * time.Minute)})
	if err != nil {
		t.Fatal(err)
	}
	if len(acceptSentBackThreads(lab.repo)) != 0 {
		t.Error("the thread for the rebase's stop is taken for an acceptance's send back")
	}
	lab.l.look(ctx, false)
	waitFor(t, "it runs for the rebase's stop", func() bool { r := lab.run(id); return r.live() && r.SentBack == th.ID })
	if again := lab.run(id); again.Agent != first.Agent || again.Session != first.Session || again.AutoRestarts != 0 {
		t.Errorf("the same agent, in its session, spending no restart: %+v, first %+v", again, first)
	}
	out := filepath.Join(lab.outDir, id+".txt")
	waitFor(t, "the stub was told the thread", func() bool { got, _ := os.ReadFile(out); return strings.Contains(string(got), th.ID) })
	got, _ := os.ReadFile(out)
	for _, want := range []string{
		"for " + id + ", which is in review: work only its rebase's conflicts",
		"flai did not send " + id + " back: it stays in review",
		"Thread " + th.ID + " names the conflicting paths",
		"run flai stream sync " + id + ", which continues the rebase",
		"flai verify " + id + " --job",
		"Do not move " + id + " to in-progress for the conflict alone",
		"flai move " + id + " in-progress --reason",
		"--resume " + first.Session,
	} {
		if !strings.Contains(string(got), want) {
			t.Errorf("the agent was given\n%s\nwithout %q", got, want)
		}
	}
	if strings.Contains(string(got), "sent "+id+" back from") {
		t.Errorf("the agent of a story kept in review was told of a send back:\n%s", got)
	}
	if st, _ := lab.repo.Get(id); st.Status != workitem.Review {
		t.Errorf("the story is %s; want it kept in review", st.Status)
	}
	lab.release(id)
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
	started := lab.run(id).Started
	lab.l.look(ctx, false)
	if r := lab.run(id); r.live() || r.Started != started {
		t.Errorf("a second look started the agent again on the same thread: %+v", r)
	}
}

// ADR-0401 §3: the agent of a story kept in review, started on its rebase's
// stop, that ends failed before it settles it is restarted on its own, told
// the same thread and kept in review, so that the story is not held from the
// lane for good; one whose story has no such thread open is not.
func TestAgentFallbackRestartsAnAgentThatEndedBeforeItSettledTheStop(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.cfg.AutoRestarts = 2
	lab.hold()
	th0 := time.Now().Add(-3 * time.Hour)
	id := lab.putEnded("Its agent ended before the stop was settled", AgentRun{Outcome: OutcomeFailed})
	lab.move(id, workitem.Review)
	lab.endedAgo(id, time.Hour)
	lab.l.look(ctx, false)
	if r := lab.run(id); r.live() || r.AutoRestarts != 0 {
		t.Fatalf("a story in review with no thread for its rebase's stop got its agent restarted: %+v", r)
	}

	th, err := threads.NewByFlai(lab.repo, threads.NewOptions{Title: rebaseStoppedTitle(id), On: id, Author: storygit.SentBackAuthor,
		Text: "The rebase stopped on conflicts in `ci.yml`.", Now: th0})
	if err != nil {
		t.Fatal(err)
	}
	lab.l.look(ctx, false)
	waitFor(t, "it is restarted for the rebase's stop", func() bool { r := lab.run(id); return r.live() && r.SentBack == th.ID })
	if again := lab.run(id); again.AutoRestarts != 1 {
		t.Errorf("restart 1 of 2 on the thread: %+v", again)
	}
	if st, _ := lab.repo.Get(id); st.Status != workitem.Review {
		t.Errorf("the story is %s; want it kept in review", st.Status)
	}
	lab.release(id)
}

// replyOnFinding opens the orchestrator's finding on the story id now and
// writes the operator's reply on it a second later, after the story entered
// review, for the next look to send the story back on; it answers the thread.
// It returns once that second has come: a run that ended before the reply's
// time would be started again on it, as on a reply written after its end.
func (lab *agentLab) replyOnFinding(id string) *threads.Thread {
	lab.t.Helper()
	th := lab.openFinding(id, time.Now())
	at := time.Now().Add(time.Second)
	lab.operatorReplies(th.ID, at)
	time.Sleep(time.Until(at))
	return th
}

// S-1061 criteria 2 and 5: a story flai serve sent back on the operator's
// reply on a thread, whose last run ended in review with a session, gets its
// agent started once, in that session, told who replied on which thread in
// which state, to reply there with what it changed and the commit, and that
// flai serve does not resolve the thread, spending no automatic restart; the
// journal names the reply, and a second look starts nothing more.
func TestAStorySentBackOnTheOperatorsReplyGetsItsAgentInItsSessionOnce(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.cfg.Command = nil
	lab.cfg.Harnesses = map[string]harness.Host{harness.ClaudeCode: {Program: lab.stub}}
	lab.cfg.AutoRestarts = 0 // the run that ends in progress is not restarted on its own either
	lab.hold()
	id := lab.readyWith("Sent back on the operator's reply", &manifest.Agent{Harness: harness.ClaudeCode})
	lab.l.look(ctx, false)
	waitFor(t, "it runs", func() bool { return lab.run(id).live() })
	first := lab.run(id)
	lab.move(id, workitem.InProgress)
	lab.move(id, workitem.Review)
	lab.release(id)
	waitFor(t, "it ends in review", func() bool { r := lab.run(id); return !r.live() && r.Outcome == OutcomeWorked })
	lab.endedAgo(id, 3*time.Minute)
	_ = os.Remove(filepath.Join(lab.outDir, "release-"+id))

	th := lab.replyOnFinding(id)
	lab.l.look(ctx, false)
	lab.sentBackOnReply(id, th.ID)
	waitFor(t, "it runs for the send back", func() bool { r := lab.run(id); return r.live() && r.SentBack == th.ID })
	if again := lab.run(id); again.Agent != first.Agent || again.Session != first.Session || again.AutoRestarts != 0 {
		t.Errorf("the same agent, in its session, spending no restart: %+v, first %+v", again, first)
	}
	out := filepath.Join(lab.outDir, id+".txt")
	waitFor(t, "the stub was told the thread", func() bool { got, _ := os.ReadFile(out); return strings.Contains(string(got), th.ID) })
	got, _ := os.ReadFile(out)
	for _, want := range []string{
		"While " + id + " waited in review, the operator alex replied on thread " + th.ID + " on it, and flai sent " + id + " back to in-progress for that reply.",
		"flai thread show " + th.ID,
		"reply on " + th.ID + " with thread_reply, saying what you changed and the commit that holds it.",
		"move " + id + " to review again: the move refuses while " + th.ID + " is open",
		"--resume " + first.Session,
	} {
		if !strings.Contains(string(got), want) {
			t.Errorf("the agent was given\n%s\nwithout %q", got, want)
		}
	}
	journaled := false
	for _, e := range lab.entries() {
		journaled = journaled || strings.Contains(e.Detail, "flai having sent it back from review on the operator alex's reply on "+th.ID)
	}
	if !journaled {
		t.Errorf("no journal entry names the reply: %+v", lab.entries())
	}
	lab.release(id)
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
	started := lab.run(id).Started
	lab.l.look(ctx, false)
	if r := lab.run(id); r.live() || r.Started != started {
		t.Errorf("a second look started the agent again for the same send back: %+v", r)
	}
	if n := lab.logged("agent started for a send back"); n != 1 {
		t.Errorf("the start for the send back was logged %d times, want once:\n%s", n, lab.logText())
	}
}

// S-1061 criteria 2 and 5: on a board with the validating lane, a story in
// the lane whose last run ended with a session, sent back on the operator's
// reply on a thread on it, gets its agent started once, in that session,
// told that it waited in the lane; the journal names the lane, and a second
// look starts nothing more.
func TestAStorySentBackFromTheLaneOnTheOperatorsReplyGetsItsAgentOnce(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.cfg.Command = nil
	lab.cfg.Harnesses = map[string]harness.Host{harness.ClaudeCode: {Program: lab.stub}}
	lab.cfg.AutoRestarts = 0
	lab.hold()
	lab.onTheLane()
	at := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	id, task := lab.inReviewSince("Sent back from the lane on the operator's reply", at)
	lab.setAgent(id, &manifest.Agent{Harness: harness.ClaudeCode})
	ended := at.Add(2 * time.Minute).Format(time.RFC3339)
	lab.l.dir.updateAgent(lab.root, func(s *AgentState) {
		s.put(&AgentRun{Story: id, Agent: "builder-" + id, Started: at.Format(time.RFC3339), Ended: ended, Session: "earlier", Outcome: OutcomeWorked})
	})
	lab.intoTheLane(id, task, at.Add(3*time.Minute))
	th := lab.replyOnFinding(id)

	lab.l.look(ctx, false)
	lab.sentBackOnReply(id, th.ID)
	waitFor(t, "it runs for the send back", func() bool { r := lab.run(id); return r.live() && r.SentBack == th.ID })
	if r := lab.run(id); r.Agent != "builder-"+id || r.Session != "earlier" || r.AutoRestarts != 0 {
		t.Errorf("the same agent, in its session, spending no restart: %+v", r)
	}
	out := filepath.Join(lab.outDir, id+".txt")
	waitFor(t, "the stub was told the thread", func() bool { got, _ := os.ReadFile(out); return strings.Contains(string(got), th.ID) })
	got, _ := os.ReadFile(out)
	for _, want := range []string{
		"While " + id + " waited in " + validatingLane + ", the operator alex replied on thread " + th.ID + " on it, and flai sent " + id + " back to in-progress for that reply.",
		"--resume earlier",
	} {
		if !strings.Contains(string(got), want) {
			t.Errorf("the agent was given\n%s\nwithout %q", got, want)
		}
	}
	journaled := false
	for _, e := range lab.entries() {
		journaled = journaled || strings.Contains(e.Detail, "flai having sent it back from "+validatingLane+" on the operator alex's reply on "+th.ID)
	}
	if !journaled {
		t.Errorf("no journal entry names the lane: %+v", lab.entries())
	}
	lab.release(id)
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
	started := lab.run(id).Started
	lab.l.look(ctx, false)
	if r := lab.run(id); r.live() || r.Started != started {
		t.Errorf("a second look started the agent again for the same send back: %+v", r)
	}
	if n := lab.logged("agent started for a send back"); n != 1 {
		t.Errorf("the start for the send back was logged %d times, want once:\n%s", n, lab.logText())
	}
}

// S-1061 criterion 2: a story whose last run ended failed, with a restart
// left, and that the operator's reply then sent back, gets its agent started
// for the send back before restartEnded would restart it: the run counts no
// automatic restart, and none is logged.
func TestAReplySendBackSpendsNoAutomaticRestart(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.cfg.AutoRestarts = 2
	lab.hold()
	id := lab.putEnded("Its agent ended failed before review", AgentRun{Outcome: OutcomeFailed, AutoRestarts: 1})
	lab.move(id, workitem.Review)
	lab.endedAgo(id, time.Hour)
	th := lab.replyOnFinding(id)
	lab.l.look(ctx, false)
	waitFor(t, "it runs for the send back", func() bool { r := lab.run(id); return r.live() && r.SentBack == th.ID })
	if r := lab.run(id); r.AutoRestarts != 0 || r.Session != "earlier" {
		t.Errorf("the start for the send back, in the last session, spending no restart: %+v", r)
	}
	if n := lab.logged("agent restarted on its own"); n != 0 {
		t.Errorf("the send back's start was logged as an automatic restart:\n%s", lab.logText())
	}
	lab.release(id)
}

// S-1061 criteria 2 and 5: a story sent back on the operator's reply whose
// last run kept no session, and one flai serve never ran an agent for, each
// get their agent in a new session, told to take the story up and the
// thread, not resumed.
func TestAReplySendBackWithNoSessionStartsANewOne(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.cfg.Command = nil
	lab.cfg.Harnesses = map[string]harness.Host{harness.ClaudeCode: {Program: lab.stub}}
	lab.hold()
	never, _ := lab.inReviewSince("Never run on this host", time.Now().Add(-time.Hour).UTC().Truncate(time.Second))
	lab.setAgent(never, &manifest.Agent{Harness: harness.ClaudeCode})
	kept := lab.putEnded("Its run kept no session", AgentRun{Outcome: OutcomeWorked})
	lab.setAgent(kept, &manifest.Agent{Harness: harness.ClaudeCode})
	lab.move(kept, workitem.Review)
	lab.endedAgo(kept, time.Hour)
	lab.l.dir.updateAgent(lab.root, func(s *AgentState) {
		r := *s.Stories[kept]
		r.Session = ""
		s.put(&r)
	})
	ths := map[string]*threads.Thread{never: lab.replyOnFinding(never), kept: lab.replyOnFinding(kept)}
	lab.l.look(ctx, false)
	for id, th := range ths {
		waitFor(t, id+" runs for the send back", func() bool { r := lab.run(id); return r != nil && r.live() && r.SentBack == th.ID })
		if r := lab.run(id); r.Session == "" || r.Session == "earlier" {
			t.Errorf("%s: want a new session: %+v", id, r)
		}
		out := filepath.Join(lab.outDir, id+".txt")
		waitFor(t, id+"'s stub was told the thread", func() bool { got, _ := os.ReadFile(out); return strings.Contains(string(got), th.ID) })
		got, _ := os.ReadFile(out)
		for _, want := range []string{
			"because, while it waited in review, the operator alex replied on thread " + th.ID + " on it, and flai sent it back to in-progress for that reply.",
			"This host has no session of its last agent to go on in.",
			"reply on " + th.ID + " with thread_reply",
		} {
			if !strings.Contains(string(got), want) {
				t.Errorf("%s's agent was given\n%s\nwithout %q", id, got, want)
			}
		}
		if strings.Contains(string(got), "--resume") {
			t.Errorf("%s's agent was resumed with no session to go on in:\n%s", id, got)
		}
		lab.release(id)
	}
}

// S-1061 criteria 2 and 5: while the agent host action is off, or the
// manifest turns the story's agent off, a story sent back on the operator's
// reply gets no agent, and flai serve logs why once for the send back: two
// looks with the agent host action off log it once; once the agent is on
// again, the next look starts it.
func TestAReplySendBackStartsNothingWhileTheAgentIsOffAndLogsIt(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.cfg.Enabled = false
	at := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	id, _ := lab.inReviewSince("Sent back with the agent off", at)
	th := lab.openFinding(id, at.Add(3*time.Minute))
	lab.operatorReplies(th.ID, at.Add(4*time.Minute))
	const msg = "agent not started for a send back"
	if n := lab.logged(msg); n != 0 {
		t.Fatalf("logged %d times before the send back:\n%s", n, lab.logText())
	}
	lab.l.look(ctx, false)
	lab.sentBackOnReply(id, th.ID)
	lab.l.look(ctx, false)
	if r := lab.run(id); r != nil {
		t.Fatalf("an agent was started with the agent host action off: %+v", r)
	}
	line := `msg="` + msg + `" component=serve project=t story=` + id + ` thread=` + th.ID + ` why="the agent host action is off for this project"`
	if n, all := strings.Count(lab.logText(), line), lab.logged(msg); n != 1 || all != 1 {
		t.Errorf("two looks with the agent host action off logged %q %d times, and the message %d times; want each once:\n%s", line, n, all, lab.logText())
	}

	path := filepath.Join(lab.root, manifest.File)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lab.manifestAdds("agent:\n  enabled: false\n")
	lab.cfg.Enabled = true
	lab.l.look(ctx, false)
	if r := lab.run(id); r != nil {
		t.Fatalf("an agent was started with the manifest's agent off: %+v", r)
	}
	repo, err := workitem.Open(lab.root)
	if err != nil {
		t.Fatal(err)
	}
	before := lab.logged(msg)
	said := lab.l.noteReplySentBackOff(repo, lab.cfg, nil)
	if lab.logged(msg)-before != 1 || !strings.Contains(lab.logText(), "agent.enabled is false") || len(said) != 1 {
		t.Errorf("with the manifest's agent off, held %v:\n%s", said, lab.logText())
	}

	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if repo, err = workitem.Open(lab.root); err != nil {
		t.Fatal(err)
	}
	if said = lab.l.noteReplySentBackOff(repo, lab.cfg, said); said != nil {
		t.Errorf("with the agent on, held %v", said)
	}
	lab.l.look(ctx, false)
	waitFor(t, "it runs for the send back once the agent is on", func() bool { r := lab.run(id); return r != nil && r.SentBack == th.ID })
}

// S-1061 criterion 5: a story sent back on the operator's reply that is then
// blocked, and one whose thread is then resolved, get no agent for the send
// back.
func TestAReplySendBackStartsNothingForABlockedStoryOrAResolvedThread(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.cfg.Enabled = false
	at := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	blocked, _ := lab.inReviewSince("Blocked once sent back", at)
	resolved, _ := lab.inReviewSince("Its thread resolved once sent back", at)
	ths := map[string]*threads.Thread{}
	for _, id := range []string{blocked, resolved} {
		ths[id] = lab.openFinding(id, at.Add(3*time.Minute))
		lab.operatorReplies(ths[id].ID, at.Add(4*time.Minute))
	}
	lab.l.look(ctx, false)
	for id, th := range ths {
		lab.sentBackOnReply(id, th.ID)
	}
	it := lab.storyNow(blocked)
	if err := workitem.BlockItem(it, "the CI runner", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := lab.repo.Save(it); err != nil {
		t.Fatal(err)
	}
	if _, err := threads.Resolve(lab.repo, ths[resolved].ID, "alex", "settled after all", time.Now()); err != nil {
		t.Fatal(err)
	}
	lab.cfg.Enabled = true
	lab.l.look(ctx, false)
	for _, id := range []string{blocked, resolved} {
		if r := lab.run(id); r != nil {
			t.Errorf("%s got its agent: %+v", id, r)
		}
	}
	if got := replySentBacks(lab.repo, lab.state()); len(got) != 0 {
		t.Errorf("%d send backs wait for their agent, want none", len(got))
	}
}

// S-1056, ADR-0402 § 2: the thread at the limit of automatic restarts carries
// Restart the agent and the project's agent.auto_restarts set to one more
// than the limit the agent reached, wherever that limit came from, and its
// words say what each does by its label and name no command to type.
func TestTheThreadAtTheLimitCarriesRestartAndOneMoreRestart(t *testing.T) {
	for _, c := range []struct {
		name    string
		host    int
		project string // the manifest's agent block, if any
		limit   int    // the limit the agent reaches
	}{
		{name: "the host's 0", host: 0, limit: 0},
		{name: "the host's 2", host: 2, limit: 2},
		{name: "the project's 1 over the host's 5", host: 5, project: "agent:\n  auto_restarts: 1\n", limit: 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab := newAgentLab(t)
			ctx := context.Background()
			lab.cfg.AutoRestarts, lab.cfg.AutoRestartsFrom = c.host, manifest.RestartsFromHost
			if c.project != "" {
				file := filepath.Join(lab.root, manifest.File)
				data, err := os.ReadFile(file)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(file, append(data, c.project...), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			id := lab.putEnded("Ends at its limit", AgentRun{Outcome: OutcomeFailed, AutoRestarts: c.limit})
			lab.l.look(ctx, false)
			ths := lab.limitThreads(id)
			if r := lab.run(id); r.Session != "earlier" || len(ths) != 1 || r.LimitThread != ths[0].ID {
				t.Fatalf("run %+v, threads %d", r, len(ths))
			}
			opening := ths[0].Entries()[0]
			want := []map[string]any{
				{"method": "agent.restart", "params": map[string]any{"id": id}},
				{"method": "settings.manifest", "params": map[string]any{"set": map[string]any{"agent.auto_restarts": c.limit + 1}}},
			}
			if len(opening.Actions) != len(want) {
				t.Fatalf("the thread carries %d actions %+v, want %d", len(opening.Actions), opening.Actions, len(want))
			}
			for i, w := range want {
				a := opening.Actions[i]
				got, _ := json.Marshal(map[string]any{"method": a.Method, "params": a.Params})
				exp, _ := json.Marshal(w)
				if string(got) != string(exp) {
					t.Errorf("action %d is %s, want %s", i, got, exp)
				}
			}
			if a := opening.Actions[0]; a.Label != "Restart the agent" || a.Follow.Kind != actions.FollowAgent || a.Follow.Story != id {
				t.Errorf("Restart the agent: %+v", a)
			}
			if a := opening.Actions[1]; a.Confirm == "" || a.Follow.Kind != actions.FollowAnswer {
				t.Errorf("the raised limit is asked first and followed by its answer: %+v", a)
			}
			text := opening.Text
			for _, cmd := range []string{"flai serve agent restart", "flai manifest set agent.auto_restarts", "flai serve agent set --auto-restarts", "--auto-restarts", "```"} {
				if strings.Contains(text, cmd) {
					t.Errorf("the thread names %q:\n%s", cmd, text)
				}
			}
			for _, say := range []string{"**Restart the agent** starts it again", "**" + opening.Actions[1].Label + "** sets this project's agent.auto_restarts to " + strconv.Itoa(c.limit+1), "one more than the limit it reached", "The host's agent.auto_restarts", "I-0489",
				// ADR-0410 §2: the move to review resolves it
				"The move of " + id + " to review resolves this thread, since an agent went on to make it."} {
				if !strings.Contains(text, say) {
					t.Errorf("the thread says\n%s\nwithout %q", text, say)
				}
			}
			if k := sendback.KindOf(ths[0]); k != sendback.KindRestartLimit || !sendback.ResolvesAtReview(ths[0]) || sendback.AsksAgent(ths[0]) {
				t.Errorf("the thread %q is of kind %d to the move to review, want the restart limit's, resolved at the move and asking the operator", ths[0].Title, k)
			}
		})
	}
}

// replyStartEnded makes a story in progress whose agent's run ended as run
// says an hour ago, with the session "earlier" unless session says
// otherwise, on claude-code run as the stub, so that its prompt is read back.
func (lab *agentLab) replyStartEnded(title string, run AgentRun, session string) string {
	lab.t.Helper()
	id := lab.putEnded(title, run)
	lab.setAgent(id, &manifest.Agent{Harness: harness.ClaudeCode})
	lab.endedAgo(id, time.Hour)
	if session != "earlier" {
		lab.l.dir.updateAgent(lab.root, func(s *AgentState) {
			r := *s.Stories[id]
			r.Session = session
			s.put(&r)
		})
	}
	return id
}

// replyStartOpens opens a thread on story by author at at, its first entry
// the words of author's question.
func (lab *agentLab) replyStartOpens(story, author string, at time.Time) *threads.Thread {
	lab.t.Helper()
	th, err := threads.New(lab.repo, threads.NewOptions{Title: "Which port does " + story + " take?", On: story, Author: author, Text: "Eight or nine?", Now: at})
	if err != nil {
		lab.t.Fatal(err)
	}
	return th
}

// replyStartGiven is what the stub of story was last given, once it names
// thread.
func (lab *agentLab) replyStartGiven(story, thread string) string {
	lab.t.Helper()
	out := filepath.Join(lab.outDir, story+".txt")
	waitFor(lab.t, "the stub of "+story+" was told "+thread, func() bool { got, _ := os.ReadFile(out); return strings.Contains(string(got), thread) })
	got, _ := os.ReadFile(out)
	return string(got)
}

// S-1063 criteria 1 and 3, ADR-0407 § 3: a story in progress whose agent's
// last run ended worked, not asking, gets its agent started on a reply on a
// thread on it written after that end: the operator's question on a thread
// the operator opened, and the orchestrator's on a thread it opened. Each is
// started once, in its last session, told the thread and who replied, with
// no words of an answered question or a send back, spending no automatic
// restart; the journal and the agent event name the reply, and a second look
// once the run has ended starts nothing more.
func TestAReplyOnAThreadOnAStoryInProgressStartsItsAgentInItsSession(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.claudeStub()
	lab.cfg.AutoRestarts = 0 // the started run that ends in progress is not restarted on its own either
	lab.hold()
	operator := lab.replyStartEnded("Its operator asks", AgentRun{Outcome: OutcomeWorked}, "earlier")
	orchestrator := lab.replyStartEnded("Its orchestrator asks", AgentRun{Outcome: OutcomeWorked}, "earlier")
	ths := map[string]*threads.Thread{
		operator:     lab.replyStartOpens(operator, "alex", time.Now().Add(-time.Minute)),
		orchestrator: lab.openFinding(orchestrator, time.Now().Add(-time.Minute)),
	}
	by := map[string]string{operator: "alex", orchestrator: "orchestrator"}
	lab.l.look(ctx, false)
	for id, th := range ths {
		waitFor(t, id+" runs for the reply", func() bool { r := lab.run(id); return r.live() && r.SentBack == th.ID })
		if r := lab.run(id); r.Agent != "builder-"+id || r.Session != "earlier" || r.AutoRestarts != 0 || r.Answered != "" {
			t.Errorf("%s: the same agent, in its session, spending no restart: %+v", id, r)
		}
		got := lab.replyStartGiven(id, th.ID)
		for _, want := range []string{
			by[id] + " replied on thread " + th.ID + " on " + id + ", and your last run ended without having read the reply. flai did not send " + id + " back: it is in progress.",
			"flai thread show " + th.ID,
			"Do what the reply asks in " + id + "'s worktree.",
			"reply on " + th.ID + " with the flai MCP tool thread_reply. Then go on working " + id + " to review as before.",
			"--resume earlier",
		} {
			if !strings.Contains(got, want) {
				t.Errorf("%s's agent was given\n%s\nwithout %q", id, got, want)
			}
		}
		for _, not := range []string{"has answered your question", "sent " + id + " back from"} {
			if strings.Contains(got, not) {
				t.Errorf("%s's agent was told %q:\n%s", id, not, got)
			}
		}
		journaled := false
		for _, e := range lab.entries() {
			journaled = journaled || strings.Contains(e.Detail, "again for "+id+" as builder-"+id+" in its session, for "+by[id]+"'s reply on "+th.ID+" (pid ")
		}
		if !journaled {
			t.Errorf("no journal entry names %s's reply: %+v", id, lab.entries())
		}
		events := lab.storyEvents(id)
		if len(events) == 0 || events[len(events)-1].To != inbox.AgentStarted || events[len(events)-1].Fields[inbox.FieldWhy] != "started again in its session, for "+by[id]+"'s reply on "+th.ID {
			t.Errorf("%s's agent events: %+v", id, events)
		}
	}
	started := map[string]string{}
	for id := range ths {
		lab.release(id)
		waitFor(t, id+" ends", func() bool { return !lab.run(id).live() })
		started[id] = lab.run(id).Started
	}
	lab.l.look(ctx, false)
	for id := range ths {
		if r := lab.run(id); r.live() || r.Started != started[id] {
			t.Errorf("a second look started %s's agent again for the same reply: %+v", id, r)
		}
	}
	if n := lab.logged("agent started for a reply"); n != 2 {
		t.Errorf("the starts for a reply were logged %d times, want once each:\n%s", n, lab.logText())
	}
}

// S-1063 criterion 4: a story in progress whose last run kept no session
// gets its agent in a new session on a reply, told to take the story up and
// the thread, not resumed.
func TestAReplyStartsANewSessionWhenTheLastRunHasNone(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.claudeStub()
	lab.hold()
	id := lab.replyStartEnded("Its run kept no session", AgentRun{Outcome: OutcomeWorked}, "")
	th := lab.replyStartOpens(id, "alex", time.Now().Add(-time.Minute))
	lab.l.look(ctx, false)
	waitFor(t, "it runs for the reply", func() bool { r := lab.run(id); return r.live() && r.SentBack == th.ID })
	if r := lab.run(id); r.Session == "" || r.Session == "earlier" || r.AutoRestarts != 0 {
		t.Errorf("want a new session, spending no restart: %+v", r)
	}
	got := lab.replyStartGiven(id, th.ID)
	for _, want := range []string{
		"because alex replied on thread " + th.ID + " on it, and its last agent ended without having read the reply.",
		"This host has no session of its last agent to go on in.",
		"flai prime --story " + id,
		"Do what the reply asks in the worktree.",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the agent was given\n%s\nwithout %q", got, want)
		}
	}
	if strings.Contains(got, "--resume") {
		t.Errorf("the agent was resumed with no session to go on in:\n%s", got)
	}
	lab.release(id)
}

// S-1063 criteria 3 and 4: two replies before the agent is started, on two
// threads on its story, start it once, told the newest; once that run ends,
// the next look starts nothing for either.
func TestTwoRepliesBeforeTheStartStartTheAgentOnce(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.claudeStub()
	lab.cfg.AutoRestarts = 0
	lab.hold()
	id := lab.replyStartEnded("Two replies wait for it", AgentRun{Outcome: OutcomeWorked}, "earlier")
	older := lab.replyStartOpens(id, "alex", time.Now().Add(-2*time.Minute))
	newer := lab.openFinding(id, time.Now().Add(-time.Minute))
	lab.l.look(ctx, false)
	lab.l.look(ctx, false)
	waitFor(t, "it runs for the newest reply", func() bool { r := lab.run(id); return r.live() && r.SentBack == newer.ID })
	if got := lab.replyStartGiven(id, newer.ID); strings.Contains(got, older.ID) {
		t.Errorf("the agent was told the older thread too:\n%s", got)
	}
	lab.release(id)
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
	started := lab.run(id).Started
	lab.l.look(ctx, false)
	if r := lab.run(id); r.live() || r.Started != started {
		t.Errorf("a look after the run started the agent again: %+v", r)
	}
	if n := lab.logged("agent started for a reply"); n != 1 {
		t.Errorf("the start for the replies was logged %d times, want once:\n%s", n, lab.logText())
	}
}

// S-1063 criteria 3 and 4: what starts nothing on a thread on a story in
// progress: the agent's own question, an entry of its own after the
// operator's, an entry of a sub-agent of its story's, the operator's reply
// written before its last run ended, a resolved thread, a recommendation
// that awaits the operator, a story blocked by hand, and a run the operator
// stopped; and a story in review, whose reply S-1061 sends back first.
func TestWhatStartsNoAgentOnAThreadOnItsStory(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		name string
		set  func(lab *agentLab, id string)
	}{
		{"its own question", func(lab *agentLab, id string) {
			lab.replyStartOpens(id, "builder-"+id, time.Now().Add(-time.Minute))
		}},
		{"its own entry after the operator's", func(lab *agentLab, id string) {
			th := lab.replyStartOpens(id, "alex", time.Now().Add(-2*time.Minute))
			if _, err := threads.Reply(lab.repo, th.ID, "builder-"+id, "Nine.", time.Now().Add(-time.Minute)); err != nil {
				lab.t.Fatal(err)
			}
		}},
		{"its sub-agent's entry", func(lab *agentLab, id string) {
			th := lab.replyStartOpens(id, "alex", time.Now().Add(-2*time.Minute))
			if _, err := threads.Reply(lab.repo, th.ID, "builder-"+id+"-T-0001", "Nine.", time.Now().Add(-time.Minute)); err != nil {
				lab.t.Fatal(err)
			}
		}},
		{"a reply before its run started", func(lab *agentLab, id string) {
			lab.replyStartOpens(id, "alex", time.Now().Add(-2*time.Hour))
		}},
		{"a resolved thread", func(lab *agentLab, id string) {
			th := lab.replyStartOpens(id, "alex", time.Now().Add(-time.Minute))
			if _, err := threads.Resolve(lab.repo, th.ID, "alex", "settled", time.Now()); err != nil {
				lab.t.Fatal(err)
			}
		}},
		{"a recommendation awaiting the operator", func(lab *agentLab, id string) {
			th := lab.replyStartOpens(id, "builder-"+id, time.Now().Add(-2*time.Minute))
			if _, err := threads.ReplyWith(lab.repo, th.ID, "orchestrator", "Nine.", time.Now().Add(-time.Minute), threads.Marks{Recommendation: true}); err != nil {
				lab.t.Fatal(err)
			}
		}},
		{"a story blocked by hand", func(lab *agentLab, id string) {
			lab.replyStartOpens(id, "alex", time.Now().Add(-time.Minute))
			it := lab.storyNow(id)
			if err := workitem.BlockItem(it, "the CI runner", time.Now()); err != nil {
				lab.t.Fatal(err)
			}
			if err := lab.repo.Save(it); err != nil {
				lab.t.Fatal(err)
			}
		}},
		{"a run the operator stopped", func(lab *agentLab, id string) {
			lab.replyStartOpens(id, "alex", time.Now().Add(-time.Minute))
			lab.l.dir.updateAgent(lab.root, func(s *AgentState) {
				r := *s.Stories[id]
				r.Outcome, r.Stopped = OutcomeStopped, "alex"
				s.put(&r)
			})
		}},
		{"a story in review", func(lab *agentLab, id string) {
			lab.move(id, workitem.Review)
			lab.openFinding(id, time.Now().Add(-time.Minute))
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab := newAgentLab(t)
			lab.cfg.AutoRestarts = 0
			id := lab.replyStartEnded("Nothing starts it", AgentRun{Outcome: OutcomeWorked}, "earlier")
			c.set(lab, id)
			lab.l.look(ctx, false)
			if r := lab.run(id); r.live() || r.SentBack != "" || r.Session != "earlier" {
				t.Errorf("started: %+v", r)
			}
			if got := replyStarts(lab.repo, lab.state()); len(got) != 0 {
				t.Errorf("%d replies wait for the agent, want none", len(got))
			}
			if n := lab.logged("agent not started for a reply"); n != 0 {
				t.Errorf("logged as held:\n%s", lab.logText())
			}
		})
	}
}

// S-1063 criteria 3 and 4: a story in progress whose last run ended failed,
// with a restart left, and that then gained a reply, gets its agent started
// for the reply before restartEnded would restart it: the run counts no
// automatic restart, and none is logged.
func TestAReplyStartSpendsNoAutomaticRestart(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.cfg.AutoRestarts = 2
	lab.hold()
	id := lab.putEnded("Its agent ended failed in progress", AgentRun{Outcome: OutcomeFailed, AutoRestarts: 1})
	lab.endedAgo(id, time.Hour)
	th := lab.openFinding(id, time.Now().Add(-time.Minute))
	lab.l.look(ctx, false)
	waitFor(t, "it runs for the reply", func() bool { r := lab.run(id); return r.live() && r.SentBack == th.ID })
	if r := lab.run(id); r.AutoRestarts != 0 || r.Session != "earlier" {
		t.Errorf("the start for the reply, in the last session, spending no restart: %+v", r)
	}
	if n := lab.logged("agent restarted on its own"); n != 0 {
		t.Errorf("the reply's start was logged as an automatic restart:\n%s", lab.logText())
	}
	lab.release(id)
}

// S-1063 criteria 3 and 4: while the agent host action is off, or the
// manifest turns the story's agent off, a reply on a thread on its story
// starts nothing, and flai serve logs why once for the reply: two looks with
// the action off log it once. Once the agent is on again, the next look
// starts it for the reply.
func TestAReplyStartsNothingWhileTheAgentIsOffAndLogsIt(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.cfg.Enabled = false
	lab.hold()
	id := lab.putEnded("Replied to with the agent off", AgentRun{Outcome: OutcomeWorked})
	lab.endedAgo(id, time.Hour)
	th := lab.replyStartOpens(id, "alex", time.Now().Add(-time.Minute))
	const msg = "agent not started for a reply"
	lab.l.look(ctx, false)
	lab.l.look(ctx, false)
	if r := lab.run(id); r.live() || r.SentBack != "" {
		t.Fatalf("an agent was started with the agent host action off: %+v", r)
	}
	if n := lab.logged(msg); n != 1 || !strings.Contains(lab.logText(), `story=`+id+` thread=`+th.ID+` by=alex why="the agent host action is off for this project"`) {
		t.Errorf("two looks with the agent host action off logged %q %d times; want once with the story, the thread, who replied, and why:\n%s", msg, n, lab.logText())
	}

	path := filepath.Join(lab.root, manifest.File)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lab.manifestAdds("agent:\n  enabled: false\n")
	lab.cfg.Enabled = true
	lab.l.look(ctx, false)
	if r := lab.run(id); r.live() || r.SentBack != "" {
		t.Fatalf("an agent was started with the manifest's agent off: %+v", r)
	}
	repo, err := workitem.Open(lab.root)
	if err != nil {
		t.Fatal(err)
	}
	before := lab.logged(msg)
	said := lab.l.noteReplySentBackOff(repo, lab.cfg, nil)
	if lab.logged(msg)-before != 1 || !strings.Contains(lab.logText(), "agent.enabled is false") || len(said) != 1 {
		t.Errorf("with the manifest's agent off, held %v:\n%s", said, lab.logText())
	}

	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	lab.l.look(ctx, false)
	waitFor(t, "it runs for the reply once the agent is on", func() bool { r := lab.run(id); return r.live() && r.SentBack == th.ID })
	lab.release(id)
}

// S-1063 criterion 4: a story whose agent cannot be started, its harness
// named nowhere, gets no agent on a reply, records no run, and the reply
// keeps awaiting it, with why logged once; once its agent names a harness
// that starts, the next look starts it.
func TestAReplyToAnAgentWhoseHarnessIsMissingStartsNothingAndLogsIt(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.hold()
	id := lab.putEnded("Its harness is missing", AgentRun{Outcome: OutcomeWorked})
	lab.setAgent(id, &manifest.Agent{Harness: "nowhere"})
	lab.endedAgo(id, time.Hour)
	th := lab.replyStartOpens(id, "alex", time.Now().Add(-time.Minute))
	lab.l.look(ctx, false)
	lab.l.look(ctx, false)
	if r := lab.run(id); r.live() || r.SentBack != "" || r.Error != "" || r.Session != "earlier" {
		t.Fatalf("a run was recorded for an agent that cannot be started: %+v", r)
	}
	if f := lab.failedStarts(); len(f) != 0 {
		t.Errorf("failed starts journalled: %+v", f)
	}
	if got := replyStarts(lab.repo, lab.state()); len(got) != 1 || got[0].reply.Thread != th.ID {
		t.Errorf("the reply awaiting the agent: %+v", got)
	}
	if n := lab.logged("agent not started for a reply"); n != 1 || !strings.Contains(lab.logText(), `thread=`+th.ID) || !strings.Contains(lab.logText(), "nowhere") {
		t.Errorf("two looks logged the reply held %d times; want once, naming the thread and the harness:\n%s", n, lab.logText())
	}
	lab.setAgent(id, nil)
	lab.l.look(ctx, false)
	waitFor(t, "it runs for the reply once its harness starts", func() bool { r := lab.run(id); return r.live() && r.SentBack == th.ID })
	lab.release(id)
}

// S-1063 criterion 4: while the budget state holds the story's provider, a
// reply on a thread on its story starts nothing and records nothing, the
// reply keeps awaiting the agent, and the hold is logged; once the hold
// clears, the next look starts the agent for the reply, once.
func TestAReplyWaitsForAHeldProviderAndStartsOnceItClears(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.claudeStub()
	lab.cfg.AutoRestarts = 0
	lab.hold()
	lab.holdBudget(time.Now().Add(time.Hour))
	id := lab.replyStartEnded("Replied to on a held provider", AgentRun{Outcome: OutcomeWorked}, "earlier")
	th := lab.replyStartOpens(id, "alex", time.Now().Add(-time.Minute))
	lab.l.look(ctx, false)
	lab.l.look(ctx, false)
	if r := lab.run(id); r.live() || r.SentBack != "" || r.Session != "earlier" || r.Error != "" {
		t.Fatalf("the held story's run = %+v; want it left as it ended", r)
	}
	if f := lab.failedStarts(); len(f) != 0 {
		t.Errorf("failed starts journalled: %+v", f)
	}
	if got := replyStarts(lab.repo, lab.state()); len(got) != 1 || got[0].reply.Thread != th.ID {
		t.Errorf("the reply awaiting the agent: %+v", got)
	}
	if n := lab.logged("agents not started: the budget state holds them"); n != 1 || !strings.Contains(lab.logText(), "stories="+id) {
		t.Errorf("the held start was logged %d times over two looks, want once naming %s:\n%s", n, id, lab.logText())
	}

	lab.clearBudget()
	lab.l.look(ctx, false)
	waitFor(t, "it runs for the reply once the hold clears", func() bool { r := lab.run(id); return r.live() && r.SentBack == th.ID })
	if r := lab.run(id); r.Session != "earlier" || r.AutoRestarts != 0 {
		t.Errorf("the start for the reply, in its session, spending no restart: %+v", r)
	}
	lab.release(id)
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
	lab.l.look(ctx, false)
	if n := lab.logged("agent started for a reply"); n != 1 {
		t.Errorf("the start for the reply was logged %d times, want once:\n%s", n, lab.logText())
	}
}

// S-1067 criterion 2, ADR-0410 § 3: flai serve's own awaiting block stops
// no start a story gets without it. An agent that failed while a thread on
// its story awaits the operator is restarted on its own, the story still
// blocked on the thread; one whose story the operator blocked is not. An
// agent that asked is started on its answer while another thread on its
// story still awaits the operator, which the block then names.
func TestTheAwaitingBlockStopsNoStart(t *testing.T) {
	ctx := context.Background()
	t.Run("a failed agent awaiting the operator is restarted", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.cfg.AutoRestarts = 2
		lab.hold()
		id := lab.putEnded("Failed while it awaits the operator", AgentRun{Outcome: OutcomeFailed})
		lab.endedAgo(id, time.Hour)
		th := lab.replyStartOpens(id, "builder-"+id, time.Now().Add(-2*time.Hour))
		lab.l.look(ctx, false)
		waitFor(t, "it is restarted on its own", func() bool { r := lab.run(id); return r.live() && r.AutoRestarts == 1 })
		if reason, open := lab.openBlock(id); !open || reason != workitem.AwaitingOperatorReason(th.ID) {
			t.Errorf("blocked %q (open %v), want on %s", reason, open, th.ID)
		}
		lab.release(id)
		waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
	})
	t.Run("a failed agent whose story the operator blocked is not", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.cfg.AutoRestarts = 2
		lab.hold()
		id := lab.putEnded("Failed while the operator holds it", AgentRun{Outcome: OutcomeFailed})
		lab.endedAgo(id, time.Hour)
		lab.replyStartOpens(id, "builder-"+id, time.Now().Add(-2*time.Hour))
		it := lab.storyNow(id)
		if err := workitem.BlockItem(it, "the CI runner", time.Now()); err != nil {
			t.Fatal(err)
		}
		if err := lab.repo.Save(it); err != nil {
			t.Fatal(err)
		}
		lab.l.look(ctx, false)
		if r := lab.run(id); r.live() || r.AutoRestarts != 0 {
			t.Errorf("restarted: %+v", r)
		}
		if b := lab.blocks(id); len(b) != 1 || b[0].Reason != "the CI runner" || b[0].Until != "" {
			t.Errorf("the operator's block was not kept as it was: %+v", b)
		}
	})
	t.Run("an agent that asked is started on its answer", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.hold()
		id := lab.putEnded("Asked twice", AgentRun{Outcome: OutcomeAsked})
		asked := lab.asksOn(id, time.Now().Add(-2*time.Minute))
		other := lab.opensToTheOperator(id, "orchestrator", "Ship "+id+" behind a flag?")
		lab.l.look(ctx, false)
		if reason, _ := lab.openBlock(id); reason != workitem.AwaitingOperatorReason(asked.ID) {
			t.Fatalf("blocked %q, want on %s", reason, asked.ID)
		}
		lab.answers(asked.ID)
		lab.l.look(ctx, false)
		waitFor(t, "it runs for the answer", func() bool { r := lab.run(id); return r.live() && r.Answered == asked.ID })
		if reason, open := lab.openBlock(id); !open || reason != workitem.AwaitingOperatorReason(other.ID) {
			t.Errorf("blocked %q (open %v), want on %s", reason, open, other.ID)
		}
		lab.release(id)
		waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
	})
}

// S-1067, ADR-0410 §2: the title of flai serve's thread for a rebase's stop
// begins as sendback reads it, so that the move back to review resolves it
// and the awaiting block passes over it.
func TestTheRebaseStoppedTitleIsTheOneSendbackKnows(t *testing.T) {
	t.Parallel()
	if rebaseStoppedPrefix != sendback.RebaseStoppedPrefix {
		t.Fatalf("serve titles the thread %q, sendback reads %q", rebaseStoppedPrefix, sendback.RebaseStoppedPrefix)
	}
	th := &threads.Thread{ID: "TH-0001", Title: rebaseStoppedTitle("S-0001"), Status: "open", Body: "### 2026-12-20T09:00:00Z " + storygit.SentBackAuthor + "\n\nText.\n"}
	if k := sendback.KindOf(th); k != sendback.KindRebaseStopped || !sendback.AsksAgent(th) {
		t.Errorf("KindOf(%q) = %d, asks the agent %v", th.Title, k, sendback.AsksAgent(th))
	}
}

// S-1067, ADR-0410 §2: the agent sent back on the operator's reply on a
// thread the operator opened is told it is theirs, and not on one another
// opened, on a name not known, or on a thread that cannot be read.
func TestASendBackOnTheOperatorsOwnThreadKnowsItIsTheirs(t *testing.T) {
	lab := newAgentLab(t)
	id := lab.inProgress("Asked by the operator")
	own := lab.opensToTheOperator(id, "alex", "Cover the empty case too")
	other := lab.opensToTheOperator(id, "orchestrator", "Criterion 2 is not met")
	for _, c := range []struct {
		thread, who string
		want        bool
	}{
		{own.ID, "alex", true},
		{other.ID, "alex", false},
		{own.ID, "", false},
		{"TH-9999", "alex", false},
	} {
		if got := openedBy(lab.repo, c.thread, c.who); got != c.want {
			t.Errorf("openedBy(%s, %q) = %v, want %v", c.thread, c.who, got, c.want)
		}
	}
}
