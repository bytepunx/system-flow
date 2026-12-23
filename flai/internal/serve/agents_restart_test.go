package serve

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/harness"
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
		"once " + id + " is back in review the job runs again",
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

// ADR-0312 §4: a state job's send back's thread is resolved once the story
// is back in the state the job ran for, entered after the thread, and not
// when it is in another state of the waiting kind, as review, which resolves
// an acceptance's.
func TestAStateJobsSendBackIsResolvedOnceTheStoryIsBackInItsState(t *testing.T) {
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
	open := func() bool {
		t.Helper()
		got, err := threads.Get(lab.repo, th.ID)
		if err != nil {
			t.Fatal(err)
		}
		return got.Open()
	}
	moveAt(workitem.Review, 5)
	lab.l.resolveAcceptSentBack(lab.repo)
	if !open() {
		t.Fatal("the state job's thread was resolved with the story in review, not back in integration")
	}
	moveAt(integration, 6)
	lab.l.resolveAcceptSentBack(lab.repo)
	got, err := threads.Get(lab.repo, th.ID)
	if err != nil {
		t.Fatal(err)
	}
	entries := got.Entries()
	if got.Open() || entries[len(entries)-1].Author != forgeAuthor || !strings.Contains(entries[len(entries)-1].Text, id+" is back in "+integration+" since") {
		t.Errorf("the thread once the story is back in %s: %s %+v", integration, got.Status, entries)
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
// last run; each refusal names what turns it on.
func TestAgentFallbackStoryAgentCanRunNamesWhatStopsIt(t *testing.T) {
	t.Parallel()
	lab := newAgentLab(t)
	id := lab.backlog("Its agent may settle a rebase", nil)
	o := lab.l.dir
	opts := Options{Dir: o, Now: time.Now, Agent: func(string) AgentConfig { return lab.cfg }}
	if ok, why := StoryAgentCanRun(opts, lab.root, id); ok || !strings.Contains(why, "flai serve is not running on this host") {
		t.Errorf("with no flai serve: %v, %q", ok, why)
	}
	st := Status{PID: os.Getpid(), Updated: time.Now().UTC().Format(time.RFC3339), Connections: map[string]channel.State{lab.root: {}}}
	if err := o.write(o.status(), st); err != nil {
		t.Fatal(err)
	}
	if ok, why := StoryAgentCanRun(opts, lab.root, id); !ok || why != "" {
		t.Errorf("with flai serve serving the project and the agent on: %v, %q", ok, why)
	}
	lab.cfg.Enabled = false
	if ok, why := StoryAgentCanRun(opts, lab.root, id); ok || why != "the agent host action is off for this project: flai serve enable agent" {
		t.Errorf("with the agent host action off: %v, %q", ok, why)
	}
	lab.cfg.Enabled = true
	o.updateAgent(lab.root, func(s *AgentState) {
		s.put(&AgentRun{Story: id, Agent: "builder-" + id, Started: time.Now().UTC().Format(time.RFC3339), Ended: time.Now().UTC().Format(time.RFC3339), Stopped: "alex"})
	})
	if ok, why := StoryAgentCanRun(opts, lab.root, id); ok || !strings.Contains(why, "the operator stopped "+id+"'s agent") {
		t.Errorf("with its run stopped by the operator: %v, %q", ok, why)
	}
	o.updateAgent(lab.root, func(s *AgentState) { delete(s.Stories, id) })
	data, err := os.ReadFile(filepath.Join(lab.root, "system-flow.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lab.root, "system-flow.yaml"), append(data, []byte("agent:\n  enabled: false\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	if ok, why := StoryAgentCanRun(opts, lab.root, id); ok || !strings.Contains(why, "agent.enabled is false") {
		t.Errorf("with the manifest's agent off: %v, %q", ok, why)
	}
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
