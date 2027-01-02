package serve

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/ask"
	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/sendback"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/verify"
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

// laterStopGit answers as git what flai serve reads of one story's worktree,
// dir: its head, and where a waiting rebase keeps its state. A rebase waits
// while the folder rebase-merge is in state. While broken is set git cannot
// read the worktree. Any other call goes to the system's git.
type laterStopGit struct {
	execx.System
	dir, state, head string
	broken           atomic.Bool
}

func (g *laterStopGit) Run(dir, name string, args ...string) (string, error) {
	if dir != g.dir || name != "git" || len(args) == 0 || args[0] != "rev-parse" {
		return g.System.Run(dir, name, args...)
	}
	if g.broken.Load() {
		return "", errors.New("fatal: not a git repository")
	}
	if len(args) == 3 && args[1] == "--git-path" {
		return filepath.Join(g.state, args[2]), nil
	}
	return g.head, nil
}

// laterStopLab is an agent lab with one story in review, whose agent's run
// ended worked, with a session, an hour ago, and git as laterStopGit answers
// for its worktree.
type laterStopLab struct {
	*agentLab
	id  string
	git *laterStopGit
}

func newLaterStopLab(t *testing.T) *laterStopLab {
	t.Helper()
	lab := &laterStopLab{agentLab: newAgentLab(t)}
	lab.cfg.Command = nil
	lab.cfg.Harnesses = map[string]harness.Host{harness.ClaudeCode: {Program: lab.stub}}
	lab.hold()
	lab.id = lab.putEnded("Its rebase stops twice", AgentRun{Outcome: OutcomeWorked})
	lab.setAgent(lab.id, &manifest.Agent{Harness: harness.ClaudeCode})
	lab.move(lab.id, workitem.Review)
	lab.endedAgo(lab.id, time.Hour)
	lab.git = &laterStopGit{dir: lab.repo.WorktreePath(lab.id), state: t.TempDir(), head: strings.Repeat("a1", 20)}
	lab.l.git = lab.git
	return lab
}

// rebaseWaits leaves a rebase waiting in the story's worktree, or none.
func (lab *laterStopLab) rebaseWaits(waits bool) {
	lab.t.Helper()
	dir := filepath.Join(lab.git.state, "rebase-merge")
	err := os.RemoveAll(dir)
	if waits {
		err = os.MkdirAll(dir, 0o755)
	}
	if err != nil {
		lab.t.Fatal(err)
	}
}

// stops writes a stop of the story's rebase at at, as flai serve's jobs do.
func (lab *laterStopLab) stops(at time.Time) *threads.Thread {
	lab.t.Helper()
	th, err := OpenRebaseStopped(lab.repo, lab.id, "The rebase stopped on conflicts in `src/app.go`.", at)
	if err != nil {
		lab.t.Fatal(err)
	}
	return th
}

// writes adds an entry by author on the thread at at.
func (lab *laterStopLab) writes(thread, author, text string, at time.Time) {
	lab.t.Helper()
	if _, err := threads.Reply(lab.repo, thread, author, text, at); err != nil {
		lab.t.Fatal(err)
	}
}

// started looks once and waits until the story's agent runs on the thread.
func (lab *laterStopLab) started(thread, when string) *AgentRun {
	lab.t.Helper()
	lab.l.look(context.Background(), false)
	waitFor(lab.t, "its agent runs "+when, func() bool { r := lab.run(lab.id); return r.live() && r.SentBack == thread })
	return lab.run(lab.id)
}

// startsNothing looks once and fails the test when that starts the agent.
func (lab *laterStopLab) startsNothing(when string) {
	lab.t.Helper()
	was := *lab.run(lab.id)
	lab.l.look(context.Background(), false)
	if r := lab.run(lab.id); r.PID != was.PID || r.Started != was.Started || r.live() != was.live() {
		lab.t.Errorf("the look %s started the agent: %+v, was %+v", when, r, was)
	}
}

// ends lets the running agent end, and the next one be held again.
func (lab *laterStopLab) ends() {
	lab.t.Helper()
	lab.release(lab.id)
	waitFor(lab.t, "its agent ends", func() bool { return !lab.run(lab.id).live() })
	if r := lab.run(lab.id); r.Outcome != OutcomeWorked {
		lab.t.Fatalf("its agent ended %+v, want worked", r)
	}
	if err := os.Remove(filepath.Join(lab.outDir, "release-"+lab.id)); err != nil {
		lab.t.Fatal(err)
	}
}

// closesOut keeps a close-out that passed at the worktree's head at at.
func (lab *laterStopLab) closesOut(at time.Time) {
	lab.t.Helper()
	if err := verify.KeepAt(lab.repo, lab.git.head, verify.Report{Story: lab.id, Commit: lab.git.head, Passed: true, RanAt: at}); err != nil {
		lab.t.Fatal(err)
	}
}

// I-0520, ADR-0428 §3: the agent started on its rebase's stop, whose run
// ended worked, is started once more, in its session and spending no
// automatic restart, for a second stop on the same thread while the rebase
// waits. A look after each run ends starts nothing.
func TestLaterStopOnTheOpenThreadStartsTheAgentOnceMore(t *testing.T) {
	lab := newLaterStopLab(t)
	now := time.Now()
	lab.rebaseWaits(true)
	th := lab.stops(now.Add(-30 * time.Minute))
	first := lab.started(th.ID, "for the first stop")
	lab.ends()
	lab.endedAgo(lab.id, 20*time.Minute)
	lab.startsNothing("after the run on the first stop")

	if again := lab.stops(now.Add(-10 * time.Minute)); again.ID != th.ID || len(again.Entries()) != 2 {
		t.Fatalf("the second stop is not a reply on %s: %s %+v", th.ID, again.ID, again.Entries())
	}
	second := lab.started(th.ID, "for the second stop")
	if second.PID == first.PID || second.Agent != first.Agent || second.Session != first.Session || second.AutoRestarts != 0 {
		t.Errorf("the same agent, in its session, spending no restart: %+v, first %+v", second, first)
	}
	if st := lab.storyNow(lab.id); st.Status != workitem.Review {
		t.Errorf("the story is %s; want it kept in review", st.Status)
	}
	lab.ends()
	lab.startsNothing("after the run on the second stop")
}

// ADR-0428 §3: nothing is started beside a run live as the second stop is
// written. Once that run has ended the agent is started for the stop while
// the rebase still waits, and not when the run settled it.
func TestLaterStopWrittenUnderALiveRunWaitsForItsEnd(t *testing.T) {
	for _, c := range []struct {
		name    string
		settled bool
	}{{"the rebase still waits", false}, {"the run settled the stop", true}} {
		t.Run(c.name, func(t *testing.T) {
			lab := newLaterStopLab(t)
			lab.rebaseWaits(true)
			th := lab.stops(time.Now().Add(-30 * time.Minute))
			lab.started(th.ID, "for the first stop")
			// entries and runs carry their second only: the stop comes in a
			// later one than the run's start
			at := time.Now().Add(time.Second)
			lab.stops(at)
			time.Sleep(time.Until(at))
			lab.startsNothing("while the run is live")
			if c.settled {
				lab.rebaseWaits(false)
			}
			lab.ends()
			if c.settled {
				lab.startsNothing("after the run that settled the stop")
				return
			}
			lab.started(th.ID, "for the second stop")
			lab.ends()
		})
	}
}

// ADR-0428 §3: only a stop starts the agent again. A reply by anyone but
// flai is none, nor is what flai writes on the thread that tells of no stop:
// why it could not send the story back on the operator's reply, and the note
// that resolved the thread before a reply opened it again. None of them
// keeps a close-out that passed since the stop from resolving the thread.
func TestLaterStopIsNoOtherEntryOnTheThread(t *testing.T) {
	now := time.Now()
	replied := now.Add(-10 * time.Minute)
	for name, write := range map[string]func(lab *laterStopLab, thread string){
		"the operator's reply": func(lab *laterStopLab, thread string) {
			lab.writes(thread, "alex", "Keep both sides.", replied)
		},
		"its agent's reply": func(lab *laterStopLab, thread string) {
			lab.writes(thread, "builder-"+lab.id, "Settled.", replied)
		},
		"flai serve's reply": func(lab *laterStopLab, thread string) {
			lab.writes(thread, sendback.ServeAuthor, "Noted.", replied)
		},
		"flai's refused send back": func(lab *laterStopLab, thread string) {
			lab.writes(thread, "alex", "Keep both sides.", replied)
			lab.writes(thread, storygit.SentBackAuthor, refusedText(lab.id, workitem.Review, workitem.InProgress, "alex's reply", lab.id+" is blocked (the CI runner)"), replied.Add(time.Minute))
		},
		"flai's resolve, opened again": func(lab *laterStopLab, thread string) {
			if _, err := threads.Resolve(lab.repo, thread, storygit.SentBackAuthor, "its close-out passed", replied); err != nil {
				lab.t.Fatal(err)
			}
			lab.writes(thread, "alex", "Is this settled?", replied.Add(time.Minute))
		},
	} {
		t.Run(name, func(t *testing.T) {
			lab := newLaterStopLab(t)
			stop := now.Add(-30 * time.Minute).UTC().Truncate(time.Second)
			th := lab.stops(stop)
			lab.endedAgo(lab.id, -40*time.Minute) // its run ended 20 minutes ago, since the stop
			write(lab, th.ID)
			got := lab.threadNow(th.ID)
			if at, later, ok := newestStop(got); !ok || later || !at.Equal(stop) {
				t.Errorf("the newest stop is at %s, later %v, read %v; want the first, at %s: %+v", at, later, ok, stop, got.Entries())
			}
			lab.rebaseWaits(true)
			// not a look, which sends the story back on the operator's reply
			// first (S-1061)
			lab.l.startRebaseStopped(context.Background(), lab.cfg, lab.repo, lab.state())
			if r := lab.run(lab.id); r.live() || r.SentBack != "" {
				t.Errorf("the agent was started: %+v", r)
			}
			lab.rebaseWaits(false)
			lab.closesOut(now.Add(-15 * time.Minute))
			lab.l.resolveRebaseStopped(lab.repo)
			if lab.threadNow(th.ID).Open() {
				t.Errorf("a close-out that passed after the stop did not resolve the thread: %+v", got.Entries())
			}
		})
	}
}

// ADR-0428 §3: an agent whose close-outs never continue the rebase is
// started once more for the first that did not, and not for the next.
func TestLaterStopIsNotEachCloseOutThatDidNotContinue(t *testing.T) {
	lab := newLaterStopLab(t)
	now := time.Now()
	lab.rebaseWaits(true)
	th := lab.stops(now.Add(-50 * time.Minute))
	lab.started(th.ID, "for the stop")
	lab.ends()
	lab.endedAgo(lab.id, 40*time.Minute)
	r := branchRebase{story: lab.id, worktree: lab.git.dir, uncontinued: &uncontinued{detail: "It staged nothing."}}
	undone := r.uncontinuedText("rebase and resolve job 1", workitem.Review, "/log")
	lab.stops(now.Add(-30 * time.Minute)) // a later stop, which the agent is started for
	lab.started(th.ID, "for the later stop")
	lab.ends()
	lab.endedAgo(lab.id, 25*time.Minute)
	lab.writes(th.ID, storygit.SentBackAuthor, undone, now.Add(-20*time.Minute))
	lab.started(th.ID, "for the close-out that did not continue")
	lab.ends()
	lab.endedAgo(lab.id, 15*time.Minute)
	lab.writes(th.ID, storygit.SentBackAuthor, undone, now.Add(-10*time.Minute))
	lab.startsNothing("for the second close-out that did not continue")
}

// ADR-0428 §3: a refusal that a stop joins, both written by flai in one
// second, is a stop, and a thread with no stop whose time can be read has
// none.
func TestLaterStopIsReadFromTheThreadsEntries(t *testing.T) {
	t.Parallel()
	refused := refusedText("S-0001", workitem.Review, workitem.InProgress, "alex's reply", "it is blocked")
	entry := func(at, author, text string) string { return "### " + at + " " + author + "\n" + text + "\n\n" }
	first := entry("2026-12-20T09:00:00Z", storygit.SentBackAuthor, "The rebase stopped.")
	undone := func(hour string) string {
		r := branchRebase{story: "S-0001", worktree: "/w", uncontinued: &uncontinued{detail: "It staged nothing."}}
		return entry("2026-12-20T"+hour+":00:00Z", storygit.SentBackAuthor, r.uncontinuedText("rebase and resolve job S-0001-1", workitem.Review, "/log"))
	}
	for name, c := range map[string]struct {
		body      string
		at        string
		later, ok bool
	}{
		"one stop":                          {first, "2026-12-20T09:00:00Z", false, true},
		"two stops":                         {first + entry("2026-12-20T10:00:00Z", storygit.SentBackAuthor, "It stopped again."), "2026-12-20T10:00:00Z", true, true},
		"a refusal":                         {first + entry("2026-12-20T10:00:00Z", storygit.SentBackAuthor, refused), "2026-12-20T09:00:00Z", false, true},
		"a stop on a refusal":               {first + entry("2026-12-20T10:00:00Z", storygit.SentBackAuthor, refused+"\n\nIt stopped again."), "2026-12-20T10:00:00Z", true, true},
		"a close-out that did not continue": {first + undone("10"), "2026-12-20T10:00:00Z", true, true},
		"two that did not":                  {first + undone("10") + undone("11"), "2026-12-20T10:00:00Z", true, true},
		"two that did not, about a reply":   {first + undone("10") + entry("2026-12-20T10:30:00Z", "alex", "Go on.") + undone("11"), "2026-12-20T10:00:00Z", true, true},
		"a stop between two that did not":   {first + undone("10") + entry("2026-12-20T11:00:00Z", storygit.SentBackAuthor, "It stopped again.") + undone("12"), "2026-12-20T12:00:00Z", true, true},
		"no entry of flai's":                {entry("2026-12-20T09:00:00Z", "alex", "Hello."), "", false, false},
		"a time that is no day":             {entry("2026-13-40T09:00:00Z", storygit.SentBackAuthor, "The rebase stopped."), "", false, false},
	} {
		at, later, ok := newestStop(&threads.Thread{Body: c.body})
		if ok != c.ok || later != c.later || (ok && at.Format(time.RFC3339) != c.at) {
			t.Errorf("%s: at %s, later %v, read %v; want %+v", name, at, later, ok, c)
		}
	}
}

// ADR-0428 §3: while git cannot read the worktree a later stop starts no
// agent and its thread is not resolved, though a close-out passed since; once
// git reads it, with the rebase waiting, the agent is started.
func TestLaterStopInAWorktreeGitCannotReadStartsAndResolvesNothing(t *testing.T) {
	lab := newLaterStopLab(t)
	now := time.Now()
	th := lab.stops(now.Add(-2 * time.Hour))
	lab.stops(now.Add(-30 * time.Minute))
	lab.rebaseWaits(true)
	lab.closesOut(now.Add(-10 * time.Minute))
	lab.git.broken.Store(true)
	lab.startsNothing("with the worktree unreadable")
	if got := lab.threadNow(th.ID); !got.Open() {
		t.Errorf("the thread was resolved with the worktree unreadable: %+v", got.Entries())
	}
	lab.git.broken.Store(false)
	lab.started(th.ID, "once git reads the worktree")
	lab.ends()
}

// ADR-0428 §3: a later stop starts no agent the operator stopped, none of a
// story blocked by hand, and none that runs elsewhere.
func TestLaterStopLeavesAnAgentThatMayNotStart(t *testing.T) {
	for name, hold := range map[string]func(lab *laterStopLab){
		"stopped by the operator": func(lab *laterStopLab) {
			lab.l.dir.updateAgent(lab.root, func(s *AgentState) {
				r := *s.Stories[lab.id]
				r.Stopped = "alex"
				s.put(&r)
			})
		},
		"blocked by hand": func(lab *laterStopLab) {
			it := lab.storyNow(lab.id)
			if err := workitem.BlockItem(it, "the CI runner", time.Now()); err != nil {
				lab.t.Fatal(err)
			}
			if err := lab.repo.Save(it); err != nil {
				lab.t.Fatal(err)
			}
		},
		"runs elsewhere": func(lab *laterStopLab) { lab.setAgent(lab.id, &manifest.Agent{Harness: harness.None}) },
	} {
		t.Run(name, func(t *testing.T) {
			lab := newLaterStopLab(t)
			lab.stops(time.Now().Add(-2 * time.Hour))
			lab.stops(time.Now().Add(-30 * time.Minute))
			lab.rebaseWaits(true)
			hold(lab)
			lab.startsNothing("for a later stop")
		})
	}
}

// ADR-0428 §3: a close-out that passed at the head before the second stop
// does not resolve the thread, though no rebase waits, as when the second
// was aborted; one that passes after it does.
func TestLaterStopIsResolvedOnlyByACloseOutSinceIt(t *testing.T) {
	lab := newLaterStopLab(t)
	now := time.Now()
	th := lab.stops(now.Add(-30 * time.Minute))
	lab.closesOut(now.Add(-20 * time.Minute))
	lab.stops(now.Add(-10 * time.Minute))
	lab.l.resolveRebaseStopped(lab.repo)
	if !lab.threadNow(th.ID).Open() {
		t.Fatal("a close-out from before the second stop resolved the thread")
	}
	lab.closesOut(now.Add(-5 * time.Minute))
	lab.l.resolveRebaseStopped(lab.repo)
	if got := lab.threadNow(th.ID); got.Open() {
		t.Errorf("a close-out since the second stop did not resolve the thread: %+v", got.Entries())
	}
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
		for _, not := range []string{"has been answered", "sent " + id + " back from"} {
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

// decidedAsks makes a story in progress whose agent's run ended asking an hour
// ago, on claude-code run as the stub, and answers it and the thread it asked
// on, whose awaiting block a look has written.
func (lab *agentLab) decidedAsks(title string) (string, *threads.Thread) {
	lab.t.Helper()
	id := lab.replyStartEnded(title, AgentRun{Outcome: OutcomeAsked}, "earlier")
	th := lab.asksOn(id, time.Now().Add(-time.Hour))
	lab.l.look(context.Background(), false)
	if reason, _ := lab.openBlock(id); reason != workitem.AwaitingOperatorReason(th.ID) {
		lab.t.Fatalf("blocked %q before the decision, want on %s", reason, th.ID)
	}
	return id, th
}

// S-1136 criterion 3, ADR-0433 §5: the delegate's decision on the question a
// story's agent ended on, one it answered or a recommendation it confirmed,
// starts that agent once, in its session, told the thread and that the
// delegate decided it in place of the operator, and closes the story's awaiting
// block; a look once that run has ended starts nobody again.
func TestADecisionStartsTheAgentThatAskedOnce(t *testing.T) {
	for _, c := range []struct {
		name   string
		decide func(lab *agentLab, thread string)
	}{
		{"an answer", func(lab *agentLab, thread string) {
			delegateDecides(lab.t, lab.repo, thread, time.Now().Add(-time.Minute))
		}},
		{"a recommendation confirmed", func(lab *agentLab, thread string) {
			ownerReasonRecommend(lab.t, lab.repo, thread, workitem.ActivityOrchestrator, time.Now().Add(-2*time.Minute))
			if _, err := threads.Decide(lab.repo, thread, threads.DecideOptions{Confirm: true, Verdict: verdictText, Classes: []string{"design"}, Reason: "It is the easiest to reverse."}, time.Now().Add(-time.Minute)); err != nil {
				lab.t.Fatal(err)
			}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab := newAgentLab(t)
			ctx := context.Background()
			lab.claudeStub()
			lab.cfg.AutoRestarts = 0
			lab.hold()
			id, th := lab.decidedAsks("Asks and is decided")
			c.decide(lab, th.ID)
			lab.l.look(ctx, false)
			waitFor(t, "it runs for the decision", func() bool { r := lab.run(id); return r.live() && r.Answered == th.ID })
			if r := lab.run(id); r.Agent != "builder-"+id || r.Session != "earlier" || r.AutoRestarts != 0 {
				t.Errorf("the same agent, in its session, spending no restart: %+v", r)
			}
			if reason, open := lab.openBlock(id); open {
				t.Errorf("still blocked after the decision: %q", reason)
			}
			got := lab.replyStartGiven(id, th.ID)
			for _, want := range []string{
				"The delegate has decided your question " + th.ID + " on " + id + ", in place of the operator. Its decision stands as the operator's answer does",
				"flai thread show " + th.ID,
				"--resume earlier",
			} {
				if !strings.Contains(got, want) {
					t.Errorf("the agent was given\n%s\nwithout %q", got, want)
				}
			}
			lab.release(id)
			waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
			started := lab.run(id).Started
			lab.l.look(ctx, false)
			if r := lab.run(id); r.live() || r.Started != started {
				t.Errorf("a look after the run started the agent again: %+v", r)
			}
		})
	}
}

// S-1136 criterion 3: an entry by an author named delegate that flai did not
// write as a decision starts nobody: not the story's agent that asked, whose
// awaiting block stays and whose end is judged as asking still, nor a planner,
// the orchestrator, or a project's role on a thread it opened.
func TestAnUnmarkedDelegateEntryStartsNobody(t *testing.T) {
	t.Run("the story's agent", func(t *testing.T) {
		lab := newAgentLab(t)
		id, th := lab.decidedAsks("Asks and is not decided")
		delegateWrites(t, lab.repo, th.ID, time.Now().Add(-time.Minute))
		lab.l.look(context.Background(), false)
		r := lab.run(id)
		if r.live() || r.Answered != "" || r.SentBack != "" {
			t.Errorf("started: %+v", r)
		}
		if reason, open := lab.openBlock(id); !open || reason != workitem.AwaitingOperatorReason(th.ID) {
			t.Errorf("blocked %q (open %v), want on %s still", reason, open, th.ID)
		}
		if got := asking(lab.repo, id, r.Agent); got == nil || got.ID != th.ID {
			t.Errorf("the agent is asking on %+v, want %s", got, th.ID)
		}
		if got := askedAnswered(lab.repo, &AgentRun{Story: id, Agent: r.Agent, Started: time.Now().Add(-2 * time.Hour).UTC().Format(time.RFC3339)}); got != nil {
			t.Errorf("its question reads as answered on %s", got.ID)
		}
	})
	t.Run("a planner", func(t *testing.T) {
		lab, base := planReplyLab(t, "")
		epic := lab.epic.ID
		th := lab.planReplyAsked(epic, "Plan of "+epic, base.Add(-2*time.Hour))
		delegateWrites(t, lab.repo, th, base)
		lab.planReplyLook(base.Add(time.Minute))
		if got := lab.planReplySession(epic); got != "asked-"+epic || len(lab.r.queue) != 0 {
			t.Errorf("started: session %q, queue %v", got, lab.queued())
		}
		if outcome, _, on := judgePlan(lab.root, epic, "planner-"+epic, new(int)); outcome != OutcomeAsked || on != th {
			t.Errorf("a planner that ends now is judged %s on %q, want asked on %s", outcome, on, th)
		}
		if got := plannerAsked(lab.repo, &AgentRun{Agent: "planner-" + epic, Outcome: OutcomeAsked, Thread: th}); !strings.Contains(got, th) {
			t.Errorf("the epic reads as free to plan again: %q", got)
		}
	})
	t.Run("the orchestrator", func(t *testing.T) {
		lab := newOrchestrateLab(t)
		lab.history()
		base := time.Now().UTC().Truncate(time.Second)
		on := lab.backlog("Asked", nil)
		first := lab.firstRun(base)
		th := ownerReasonOpen(t, lab.repo, on, workitem.ActivityOrchestrator, base.Add(time.Second))
		delegateWrites(t, lab.repo, th, base.Add(2*time.Second))
		for _, lab.at = range []time.Time{base.Add(3 * time.Second), base.Add(3*time.Second + manifest.DefaultCoalesce)} {
			lab.look()
		}
		if r := lab.orchestrator(); r.Session != first.Session {
			t.Errorf("started: %+v", r)
		}
	})
	t.Run("a project's role", func(t *testing.T) {
		lab := newRoleEventsLab(t)
		th := lab.asks(lab.backlog("Asked", nil), "watcher")
		base := time.Now().UTC().Truncate(time.Second)
		lab.lookAt(base)
		delegateWrites(t, lab.repo, th, base.Add(time.Second))
		for _, at := range []time.Time{base.Add(2 * time.Second), base.Add(2*time.Second + manifest.DefaultCoalesce)} {
			lab.lookAt(at)
		}
		if r := lab.roleRun("watcher", ""); r != nil {
			t.Errorf("started: %+v", r)
		}
	})
}

// S-1136 criterion 3: a decision on a thread a planner, the orchestrator, or a
// project's role opened starts that agent once, told the thread, whose newest
// entry says that the delegate decided it; a look after the run starts nobody
// again.
func TestADecisionStartsTheStrategicAgentThatAskedOnce(t *testing.T) {
	t.Run("a planner", func(t *testing.T) {
		lab, base := planReplyLab(t, "")
		epic := lab.epic.ID
		th := lab.planReplyAsked(epic, "Plan of "+epic, base.Add(-2*time.Hour))
		delegateDecides(t, lab.repo, th, base)
		lab.planReplyLook(base.Add(time.Minute))
		waitFor(t, "the planner started", func() bool { return lab.planReplySession(epic) != "asked-"+epic })
		if run := lab.planRun(epic); run.Trigger != "reply "+th || run.Agent != "planner-"+epic {
			t.Errorf("run = %+v, want the trigger reply %s", run, th)
		}
		if given := lab.given(epic); !strings.Contains(given, th+" has had a reply since") {
			t.Errorf("the planner was not told the thread:\n%s", given)
		}
		session := lab.planReplySession(epic)
		lab.release(epic)
		lab.planEnds(epic)
		lab.planReplyLook(base.Add(time.Hour))
		if got := lab.planReplySession(epic); got != session || len(lab.r.queue) != 0 {
			t.Errorf("the decision started a second run: session %q, queue %v", got, lab.queued())
		}
	})
	t.Run("the orchestrator", func(t *testing.T) {
		lab := newOrchestrateLab(t)
		lab.history()
		base := time.Now().UTC().Truncate(time.Second)
		on := lab.backlog("Asked", nil)
		first := lab.firstRun(base)
		th := ownerReasonOpen(t, lab.repo, on, workitem.ActivityOrchestrator, base.Add(time.Second))
		queued := base.Add(2 * time.Second)
		delegateDecides(t, lab.repo, th, queued)
		for _, lab.at = range []time.Time{queued, queued.Add(manifest.DefaultCoalesce)} {
			lab.look()
		}
		run := lab.orchestrator()
		if run.Session == first.Session {
			t.Fatalf("not started for the decision: %+v", run)
		}
		if got := strings.Join(lab.reasonsGiven(run.PID), "\n"); !strings.Contains(got, "thread "+th+" awaits the orchestrator") {
			t.Errorf("FLAI_REASONS = %q, want %s in it", got, th)
		}
		lab.ended(run.Session)
		for _, lab.at = range []time.Time{queued.Add(time.Hour), queued.Add(time.Hour + manifest.DefaultCoalesce)} {
			lab.look()
		}
		if r := lab.orchestrator(); r.Session != run.Session {
			t.Errorf("the decision started a second run: %+v", r)
		}
	})
	t.Run("a project's role", func(t *testing.T) {
		lab := newRoleEventsLab(t)
		th := lab.asks(lab.backlog("Asked", nil), "watcher")
		base := time.Now().UTC().Truncate(time.Second)
		lab.lookAt(base)
		queued := base.Add(time.Second)
		delegateDecides(t, lab.repo, th, queued)
		for _, at := range []time.Time{queued, queued.Add(manifest.DefaultCoalesce)} {
			lab.lookAt(at)
		}
		run := lab.roleRun("watcher", "")
		if run == nil || run.Trigger != "thread "+th {
			t.Fatalf("the role's run is %+v, want one for thread %s", run, th)
		}
		lab.ended("watcher", "")
		for _, at := range []time.Time{queued.Add(time.Hour), queued.Add(time.Hour + manifest.DefaultCoalesce)} {
			lab.lookAt(at)
		}
		if r := lab.roleRun("watcher", ""); r.Started != run.Started {
			t.Errorf("the decision started a second run: %+v", r)
		}
	})
}

// S-1136 criterion 3: a decision made while the agent that asked still runs
// starts no second agent; once that run ends without having gone on, its
// question reads as answered and it is started again on it, told that the
// delegate decided.
func TestADecisionWhileTheAgentRunsStartsItOnceItEnds(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.claudeStub()
	lab.cfg.AutoRestarts = 0
	lab.hold()
	id := lab.readyWith("Decided while it runs", &manifest.Agent{Harness: harness.ClaudeCode})
	lab.l.look(ctx, false)
	waitFor(t, "it runs", func() bool { return lab.run(id).live() })
	first := lab.run(id)
	lab.move(id, workitem.InProgress)
	asked := time.Now().Add(time.Second) // after the second the run started
	th := lab.replyStartOpens(id, first.Agent, asked)
	delegateDecides(t, lab.repo, th.ID, asked.Add(time.Second))
	lab.l.look(ctx, false)
	if r := lab.run(id); !r.live() || r.Started != first.Started || r.Answered != "" {
		t.Fatalf("another agent was started beside the one that runs: %+v, first %+v", r, first)
	}
	lab.release(id)
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
	if r := lab.run(id); r.Outcome != OutcomeAsked || r.Thread != th.ID {
		t.Fatalf("judged %+v, want asked on %s, answered since", r, th.ID)
	}
	_ = os.Remove(filepath.Join(lab.outDir, "release-"+id))
	lab.l.look(ctx, false)
	waitFor(t, "it runs for the decision", func() bool { r := lab.run(id); return r.live() && r.Answered == th.ID })
	if got := lab.replyStartGiven(id, th.ID); !strings.Contains(got, "The delegate has decided your question "+th.ID) {
		t.Errorf("the agent was not told the delegate decided:\n%s", got)
	}
	lab.release(id)
}

// S-1136 criterion 3: on a story blocked by hand, a decision on the question
// its agent ended on starts the agent, as the operator's answer does, and one
// on another thread starts nobody; the block stays either way.
func TestADecisionOnAStoryBlockedByHandStartsOnlyTheAgentThatAsked(t *testing.T) {
	for _, asked := range []bool{true, false} {
		t.Run("asked "+strconv.FormatBool(asked), func(t *testing.T) {
			lab := newAgentLab(t)
			lab.claudeStub()
			lab.cfg.AutoRestarts = 0
			lab.hold()
			outcome := OutcomeWorked
			if asked {
				outcome = OutcomeAsked
			}
			id := lab.replyStartEnded("Blocked by hand", AgentRun{Outcome: outcome}, "earlier")
			at := time.Now().Add(-2 * time.Minute)
			var th *threads.Thread
			if asked {
				th = lab.asksOn(id, at)
			} else {
				th = lab.openFinding(id, at)
			}
			it := lab.storyNow(id)
			if err := workitem.BlockItem(it, "the CI runner", at); err != nil {
				t.Fatal(err)
			}
			if err := lab.repo.Save(it); err != nil {
				t.Fatal(err)
			}
			delegateDecides(t, lab.repo, th.ID, at.Add(time.Minute))
			lab.l.look(context.Background(), false)
			if r := lab.run(id); r.live() != asked || (r.Answered == th.ID) != asked {
				t.Errorf("the run after the decision: %+v", r)
			}
			if reason, open := lab.openBlock(id); !open || reason != "the CI runner" {
				t.Errorf("blocked %q (open %v), want the block by hand kept", reason, open)
			}
			lab.release(id)
		})
	}
}

// S-1136 criterion 3: a decision on a thread on a story in progress whose last
// run ended without asking starts its agent, told that the delegate decided.
func TestADecisionOnAThreadOnAStoryInProgressStartsItsAgent(t *testing.T) {
	lab := newAgentLab(t)
	lab.claudeStub()
	lab.cfg.AutoRestarts = 0
	lab.hold()
	id := lab.replyStartEnded("The orchestrator asked", AgentRun{Outcome: OutcomeWorked}, "earlier")
	th := lab.openFinding(id, time.Now().Add(-2*time.Minute))
	delegateDecides(t, lab.repo, th.ID, time.Now().Add(-time.Minute))
	lab.l.look(context.Background(), false)
	waitFor(t, "it runs for the decision", func() bool { r := lab.run(id); return r.live() && r.SentBack == th.ID })
	if got := lab.replyStartGiven(id, th.ID); !strings.Contains(got, "The delegate decided thread "+th.ID+" on "+id+", in place of the operator, and your last run ended without having read the decision.") {
		t.Errorf("the agent was not told the delegate decided:\n%s", got)
	}
	lab.release(id)
}

// S-1136 criterion 3: a story sent back on a decision gets its agent started
// once, told that the delegate decided which thread, by its prompt and in the
// journal; on a thread the operator opened, it is told to leave the thread to
// them.
func TestAStorySentBackOnADecisionGetsItsAgentToldTheDelegate(t *testing.T) {
	for _, c := range []struct {
		name, opener, want string
	}{
		{"the orchestrator's thread", workitem.ActivityOrchestrator, "Then resolve "},
		{"the operator's thread", "alex", "is the thread of the operator, so leave it to them to resolve"},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab := newAgentLab(t)
			ctx := context.Background()
			lab.claudeStub()
			lab.cfg.AutoRestarts = 0
			lab.hold()
			at := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
			id, _ := lab.inReviewSince("Sent back on a decision", at)
			lab.setAgent(id, &manifest.Agent{Harness: harness.ClaudeCode})
			th := lab.replyStartOpens(id, c.opener, at.Add(3*time.Minute))
			if c.opener == "alex" {
				// decided only once the story's agent has asked on it since
				if _, err := threads.Reply(lab.repo, th.ID, "agent-"+id, "Which do you mean?", at.Add(4*time.Minute)); err != nil {
					t.Fatal(err)
				}
			}
			delegateDecides(t, lab.repo, th.ID, at.Add(5*time.Minute))
			lab.l.look(ctx, false)
			lab.sentBackOnDecision(id, th.ID)
			waitFor(t, "it runs for the send back", func() bool { r := lab.run(id); return r != nil && r.live() && r.SentBack == th.ID })
			got := lab.replyStartGiven(id, th.ID)
			for _, want := range []string{"while it waited in review, the delegate decided thread " + th.ID + " on it, in place of the operator, and flai sent it back to in-progress for that decision.", c.want} {
				if !strings.Contains(got, want) {
					t.Errorf("the agent was given\n%s\nwithout %q", got, want)
				}
			}
			journaled := false
			for _, e := range lab.entries() {
				journaled = journaled || strings.Contains(e.Detail, "flai having sent it back from review on the delegate's reply on "+th.ID)
			}
			if !journaled {
				t.Errorf("no journal entry names the delegate: %+v", lab.entries())
			}
			lab.release(id)
			waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
			started := lab.run(id).Started
			lab.l.look(ctx, false)
			if r := lab.run(id); r.live() || r.Started != started {
				t.Errorf("a second look started the agent again: %+v", r)
			}
		})
	}
}

// anActToDo is what the decisions of these tests leave the operator.
const anActToDo = "Order the host in the provider's shop."

// decidesWithAnAct decides the thread id as the delegate at at, and leaves the
// operator anActToDo.
func decidesWithAnAct(t *testing.T, repo *workitem.Repo, id string, at time.Time) {
	t.Helper()
	th, err := threads.Decide(repo, id, threads.DecideOptions{Answer: "Buy it.", Act: anActToDo, Verdict: verdictText, Classes: []string{"spend"}, Reason: "One host is full."}, at)
	if err != nil {
		t.Fatal(err)
	}
	if th.WaitingAct(repo) == nil {
		t.Fatalf("no act waits on %s: %+v", id, th.Entries())
	}
}

// leavesForACredential leaves the thread id as the delegate at at.
func leavesForACredential(t *testing.T, repo *workitem.Repo, id string, at time.Time) {
	t.Helper()
	if _, err := threads.LeaveToOperator(repo, id, threads.LeaveOptions{Credential: "A token that may push images."}, at); err != nil {
		t.Fatal(err)
	}
}

// S-1138 criterion 4, ADR-0433 §§ 6, 7: a question the delegate left, and one
// whose decision left the operator an act, have no answer yet: the story's
// agent, the planner, or the orchestrator that asked is not started, and a
// story stays blocked on the thread. The operator's entry then starts it once,
// and so does their resolve without a word, save for a planner or the
// orchestrator on a question only left, which nobody decided (ADR-0407,
// ADR-0436).
func TestAnAgentWaitsForTheOperatorOnALeaveOrAnAct(t *testing.T) {
	writes := func(t *testing.T, repo *workitem.Repo, id string, at time.Time) {
		if _, err := threads.Reply(repo, id, "alex", "Done: it is ordered.", at); err != nil {
			t.Fatal(err)
		}
	}
	resolves := func(t *testing.T, repo *workitem.Repo, id string, at time.Time) {
		if _, err := threads.Resolve(repo, id, "alex", "", at); err != nil {
			t.Fatal(err)
		}
	}
	type step = func(t *testing.T, repo *workitem.Repo, id string, at time.Time)
	for _, waits := range []struct {
		name string
		do   step
	}{{"an act", decidesWithAnAct}, {"a leave", leavesForACredential}} {
		for _, ends := range []struct {
			name string
			do   step
		}{{"written on", writes}, {"resolved", resolves}} {
			name := waits.name + ", then " + ends.name + " by the operator"
			overUnanswered := waits.name == "a leave" && ends.name == "resolved"
			t.Run("the story's agent, "+name, func(t *testing.T) {
				lab := newAgentLab(t)
				ctx := context.Background()
				lab.claudeStub()
				lab.cfg.AutoRestarts = 0
				lab.hold()
				id, th := lab.decidedAsks("Asks and waits")
				waits.do(t, lab.repo, th.ID, time.Now().Add(-2*time.Minute))
				for range 2 {
					lab.l.look(ctx, false)
					if r := lab.run(id); r.live() || r.Answered != "" || r.SentBack != "" {
						t.Fatalf("started: %+v", r)
					}
					if reason, open := lab.openBlock(id); !open || reason != workitem.AwaitingOperatorReason(th.ID) {
						t.Fatalf("blocked %q (open %v), want on %s still", reason, open, th.ID)
					}
				}
				ends.do(t, lab.repo, th.ID, time.Now().Add(-time.Minute))
				lab.l.look(ctx, false)
				waitFor(t, "it runs once the operator is done", func() bool { r := lab.run(id); return r.live() && r.Answered == th.ID })
				if reason, open := lab.openBlock(id); open {
					t.Errorf("still blocked: %q", reason)
				}
				got := lab.replyStartGiven(id, th.ID)
				if !strings.Contains(got, "flai thread show "+th.ID) {
					t.Errorf("the agent was given\n%s\nwithout the thread to read", got)
				}
				// only a resolved act is the delegate's decision answering
				if told, want := strings.Contains(got, "The delegate has decided your question "+th.ID), waits.name == "an act" && ends.name == "resolved"; told != want {
					t.Errorf("told that the delegate decided: %v, want %v:\n%s", told, want, got)
				}
				lab.release(id)
				waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
				started := lab.run(id).Started
				lab.l.look(ctx, false)
				if r := lab.run(id); r.live() || r.Started != started {
					t.Errorf("a look after the run started the agent again: %+v", r)
				}
			})
			t.Run("a planner, "+name, func(t *testing.T) {
				lab, base := planReplyLab(t, "")
				lab.manifestAdds("owner: alex\n") // an epic's thread has no story whose owner is the operator
				epic := lab.epic.ID
				th := lab.planReplyAsked(epic, "Plan of "+epic, base.Add(-2*time.Hour))
				waits.do(t, lab.repo, th, base)
				lab.planReplyLook(base.Add(time.Minute))
				if got := lab.planReplySession(epic); got != "asked-"+epic || len(lab.r.queue) != 0 {
					t.Fatalf("started: session %q, queue %v", got, lab.queued())
				}
				ends.do(t, lab.repo, th, base.Add(2*time.Minute))
				lab.planReplyLook(base.Add(3 * time.Minute))
				if overUnanswered {
					if got := lab.planReplySession(epic); got != "asked-"+epic || len(lab.r.queue) != 0 {
						t.Errorf("a resolve with nothing decided started it: session %q, queue %v", got, lab.queued())
					}
					return
				}
				waitFor(t, "the planner runs once the operator is done", func() bool { return lab.planReplySession(epic) != "asked-"+epic })
				session := lab.planReplySession(epic)
				lab.planReplyLook(base.Add(4 * time.Minute))
				if got := lab.planReplySession(epic); got != session {
					t.Errorf("started again: session %q after %q", got, session)
				}
			})
			t.Run("the orchestrator, "+name, func(t *testing.T) {
				lab := newOrchestrateLab(t)
				lab.history()
				base := time.Now().UTC().Truncate(time.Second)
				on := lab.backlog("Asked", nil)
				first := lab.firstRun(base)
				th := ownerReasonOpen(t, lab.repo, on, workitem.ActivityOrchestrator, base.Add(time.Second))
				waits.do(t, lab.repo, th, base.Add(2*time.Second))
				look := func(from time.Time) {
					for _, lab.at = range []time.Time{from, from.Add(manifest.DefaultCoalesce)} {
						lab.look()
					}
				}
				look(base.Add(3 * time.Second))
				if r := lab.orchestrator(); r.Session != first.Session {
					t.Fatalf("started: %+v", r)
				}
				answered := base.Add(4*time.Second + manifest.DefaultCoalesce)
				ends.do(t, lab.repo, th, answered)
				look(answered.Add(time.Second))
				if overUnanswered {
					if r := lab.orchestrator(); r.Session != first.Session {
						t.Errorf("a resolve with nothing decided started it: %+v", r)
					}
					return
				}
				waitFor(t, "the orchestrator runs once the operator is done", func() bool { return lab.orchestrator().Session != first.Session })
				next := lab.ended(lab.orchestrator().Session)
				look(answered.Add(2*time.Second + manifest.DefaultCoalesce))
				if r := lab.orchestrator(); r.Session != next.Session {
					t.Errorf("started again: %+v", r)
				}
			})
		}
	}
}

// ADR-0436: an agent whose run ended with no question of its own is started on
// the resolve of another's thread on its story whose act waited, and told that
// the delegate decided it.
func TestAResolvedActStartsTheAgentForTheDecision(t *testing.T) {
	for _, session := range []string{"", "earlier"} {
		t.Run("with the session "+strconv.Quote(session), func(t *testing.T) { resolvedActStarts(t, session) })
	}
}

// resolvedActStarts is that test for a story whose last run has session, or
// none when it is empty.
func resolvedActStarts(t *testing.T, session string) {
	t.Helper()
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.claudeStub()
	lab.cfg.AutoRestarts = 0
	lab.hold()
	id := lab.replyStartEnded("Decided by another's question", AgentRun{Outcome: OutcomeWorked}, session)
	th := lab.replyStartOpens(id, "orchestrator", time.Now().Add(-10*time.Minute))
	decidesWithAnAct(t, lab.repo, th.ID, time.Now().Add(-5*time.Minute))
	lab.l.look(ctx, false)
	if r := lab.run(id); r.live() {
		t.Fatalf("started while the act waits: %+v", r)
	}
	if _, err := threads.Resolve(lab.repo, th.ID, "alex", "", time.Now().Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	lab.l.look(ctx, false)
	waitFor(t, "it runs for the decision", func() bool { r := lab.run(id); return r.live() && r.SentBack == th.ID })
	got := lab.replyStartGiven(id, th.ID)
	for _, want := range []string{"he delegate decided thread " + th.ID, "without having read the decision.", "it is resolved, which says that the act the decision left the operator is done", th.ID + " is resolved, so write nothing on it", "Then go on working " + id + " to review as before."} {
		if !strings.Contains(got, want) {
			t.Errorf("the agent was given\n%s\nwithout %q", got, want)
		}
	}
	lab.release(id)
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
}

// S-1137 criterion 2, ADR-0433 §5: an agent that ended on a permission prompt
// flai still held is started once the delegate has allowed or denied the write,
// in its session and told the thread, and the same write made again is then
// answered by the decision.
func TestADecisionOnAPermissionPromptStartsTheAgentThatEndedOnIt(t *testing.T) {
	for permission, refusal := range map[string]string{threads.PermissionAllow: "", threads.PermissionDeny: "the delegate refused: It is what the story asks for."} {
		t.Run(permission, func(t *testing.T) {
			lab := newAgentLab(t)
			ctx := context.Background()
			lab.claudeStub()
			lab.cfg.AutoRestarts = 0
			lab.hold()
			id := lab.replyStartEnded("Ends on a prompt", AgentRun{Outcome: OutcomeAsked}, "earlier")
			at := time.Now().Add(-time.Hour)
			asker := ask.Asker{Repo: lab.repo, Now: func() time.Time { return at }}
			write := ask.Request{Story: id, Owner: "alex", Agent: "builder-" + id, Tool: "Write", Path: ".claude/settings.json", Why: "The path is protected.", Change: "```text\n{}\n```\n"}
			if ok, why := asker.Hold(ctx, write, 0); ok {
				t.Fatalf("an unanswered write is let through: %q", why)
			}
			ths, err := threads.For(lab.repo, id)
			if err != nil || len(ths) != 1 || !ths[0].AsksPermission() {
				t.Fatalf("no permission prompt alone on %s: %+v, %v", id, ths, err)
			}
			th := ths[0]
			lab.l.dir.updateAgent(lab.root, func(s *AgentState) { s.Stories[id].Thread = th.ID })
			lab.l.look(ctx, false)
			if reason, _ := lab.openBlock(id); reason != workitem.AwaitingOperatorReason(th.ID) || lab.run(id).live() {
				t.Fatalf("before the decision: blocked %q, run %+v; want it waiting on %s", reason, lab.run(id), th.ID)
			}
			if _, err := threads.Decide(lab.repo, th.ID, threads.DecideOptions{Permission: permission, Verdict: verdictText, Reason: "It is what the story asks for."}, time.Now().Add(-time.Minute)); err != nil {
				t.Fatal(err)
			}
			lab.l.look(ctx, false)
			waitFor(t, "it runs for the decision", func() bool { r := lab.run(id); return r.live() && r.Answered == th.ID })
			if reason, open := lab.openBlock(id); open {
				t.Errorf("still blocked after the decision: %q", reason)
			}
			if got := lab.replyStartGiven(id, th.ID); !strings.Contains(got, "The delegate has decided your question "+th.ID) || !strings.Contains(got, "--resume earlier") {
				t.Errorf("the agent was not told the delegate decided, in its session:\n%s", got)
			}
			at = time.Now()
			if ok, why := asker.Hold(ctx, write, 0); ok != (refusal == "") || why != refusal {
				t.Errorf("the same write made again: %v %q, want %s", ok, why, permission)
			}
			lab.release(id)
			waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
			started := lab.run(id).Started
			lab.l.look(ctx, false)
			if r := lab.run(id); r.live() || r.Started != started {
				t.Errorf("a look after the run started the agent again: %+v", r)
			}
		})
	}
}

// endedOnce releases the run of the story id, waits for its end, and fails the
// test when a look then starts the agent again.
func (lab *agentLab) endedOnce(id string) {
	lab.t.Helper()
	lab.release(id)
	waitFor(lab.t, id+"'s run ends", func() bool { return !lab.run(id).live() })
	started := lab.run(id).Started
	lab.l.look(context.Background(), false)
	if r := lab.run(id); r.live() || r.Started != started {
		lab.t.Errorf("a look after the run started the agent again: %+v", r)
	}
	_ = os.Remove(filepath.Join(lab.outDir, "release-"+id))
}

// S-1140 criterion 4, ADR-0433 § 10: the operator's overrule of a decision on a
// thread that was resolved sends a story in review, or in the validating lane,
// back once, and starts its agent once, in its session, told the operator and
// the thread. A second look does nothing more, and neither does one once the
// story waits again.
func TestAStorySentBackOnAnOverruleGetsItsAgentOnce(t *testing.T) {
	for _, state := range []string{workitem.Review, validatingLane} {
		t.Run(state, func(t *testing.T) {
			lab := newAgentLab(t)
			ctx := context.Background()
			lab.claudeStub()
			lab.cfg.AutoRestarts = 0
			lab.hold()
			lab.onTheLane()
			at := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
			id, task := lab.inReviewSince("Sent back on an overrule", at)
			lab.setAgent(id, &manifest.Agent{Harness: harness.ClaudeCode})
			lab.l.dir.updateAgent(lab.root, func(s *AgentState) {
				s.put(&AgentRun{Story: id, Agent: "builder-" + id, Session: "earlier", Started: at.Format(time.RFC3339), Ended: at.Add(2 * time.Minute).Format(time.RFC3339), Outcome: OutcomeWorked})
			})
			on := decidedAndResolved(t, lab.repo, id, at.Add(time.Minute))
			if state == validatingLane {
				lab.intoTheLane(id, task, at.Add(3*time.Minute))
			}
			lab.l.look(ctx, false)
			if got := lab.storyNow(id); got.Status != state || lab.run(id).live() {
				t.Fatalf("before the overrule %s is %s, with the run %+v", id, got.Status, lab.run(id))
			}

			if _, err := mergequeue.Update(lab.repo.CacheDir(), func(s *mergequeue.State) error {
				s.Enqueue(id, "alex", at.Add(4*time.Minute))
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			operatorOverrules(t, lab.repo, on, at.Add(10*time.Minute))
			lab.l.look(ctx, false)
			lab.sentBackOnOverrule(id, on)
			if st, err := mergequeue.ReadState(lab.repo.CacheDir()); err != nil {
				t.Error(err)
			} else if en, ok := st.EnqueuedAs(id); ok {
				t.Errorf("the send back left %s approved, as %+v", id, en)
			}
			waitFor(t, "it runs for the overrule", func() bool { r := lab.run(id); return r.live() && r.SentBack == on })
			if r := lab.run(id); r.Agent != "builder-"+id || r.Session != "earlier" || r.AutoRestarts != 0 {
				t.Errorf("the same agent, in its session, spending no restart: %+v", r)
			}
			got := lab.replyStartGiven(id, on)
			for _, want := range []string{"While " + id + " waited in " + state + ", the operator alex replied on thread " + on, "flai thread show " + on, "--resume earlier"} {
				if !strings.Contains(got, want) {
					t.Errorf("the agent was given\n%s\nwithout %q", got, want)
				}
			}
			moves := len(lab.storyNow(id).Transitions)
			lab.endedOnce(id)
			if got := lab.storyNow(id); got.Status != workitem.InProgress || len(got.Transitions) != moves {
				t.Errorf("a second look moved %s again: %s, %+v", id, got.Status, got.Transitions)
			}
			if es := lab.threadNow(on).Entries(); len(es) != 4 {
				t.Errorf("flai wrote on the thread of a send back it made: %+v", es[4:])
			}
			if n := lab.logged("story sent back on the operator's overrule"); n != 1 {
				t.Errorf("the send back was logged %d times, want once:\n%s", n, lab.logText())
			}
			lab.moveAt(id, workitem.Review, time.Now().Add(time.Second))
			lab.l.look(ctx, false)
			if got := lab.storyNow(id); got.Status != workitem.Review {
				t.Errorf("%s, in review again after the overrule, was sent back on it again: %s", id, got.Status)
			}
		})
	}
}

// S-1140 criterion 4, ADR-0433 § 10: an overrule on a story in progress whose
// agent had its answer, resolved the thread, and ended starts that agent again,
// once for each overrule, in its session.
func TestEachOverruleOnAStoryInProgressStartsItsAgentOnce(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.claudeStub()
	lab.cfg.AutoRestarts = 0
	lab.hold()
	id, th := lab.decidedAsks("Answered and then overruled")
	delegateDecides(t, lab.repo, th.ID, time.Now().Add(-time.Minute))
	lab.l.look(ctx, false)
	waitFor(t, "it runs for the decision", func() bool { r := lab.run(id); return r.live() && r.Answered == th.ID })
	if _, err := threads.Resolve(lab.repo, th.ID, "builder-"+id, "done as decided", time.Now()); err != nil {
		t.Fatal(err)
	}
	lab.endedOnce(id)
	other := decidedAndResolved(t, lab.repo, id, time.Now().Add(-30*time.Minute)) // before every run, so that none reads as having asked on it

	for _, on := range []string{th.ID, other} {
		lab.endedAgo(id, 2*time.Minute)
		operatorOverrules(t, lab.repo, on, time.Now().Add(-time.Minute))
		lab.l.look(ctx, false)
		waitFor(t, "it runs for the overrule on "+on, func() bool { r := lab.run(id); return r.live() && r.SentBack == on })
		if r := lab.run(id); r.Agent != "builder-"+id || r.Session != "earlier" || r.AutoRestarts != 0 {
			t.Errorf("the same agent, in its session, spending no restart: %+v", r)
		}
		if got := lab.replyStartGiven(id, on); !strings.Contains(got, "alex replied on thread "+on+" on "+id) {
			t.Errorf("the agent was not told the operator wrote on %s:\n%s", on, got)
		}
		lab.endedOnce(id)
	}
	if n := lab.logged("agent started for a reply"); n != 2 {
		t.Errorf("the starts were logged %d times, want once for each overrule:\n%s", n, lab.logText())
	}
	if got := lab.storyNow(id); got.Status != workitem.InProgress || got.Transitions[len(got.Transitions)-1].By == storygit.SentBackAuthor {
		t.Errorf("%s, in progress, was moved: %s %+v", id, got.Status, got.Transitions)
	}
}

// ADR-0433 § 10: an overrule while the story's agent runs starts no second
// agent: the one that runs finds the thread awaiting it in its inbox. Once it
// has ended without having read the overrule, it is started on it once.
func TestAnOverruleWhileTheAgentRunsStartsNobodyUntilItEnds(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.claudeStub()
	lab.cfg.AutoRestarts = 0
	lab.hold()
	id := lab.readyWith("Overruled while it runs", &manifest.Agent{Harness: harness.ClaudeCode})
	lab.l.look(ctx, false)
	waitFor(t, "it runs", func() bool { return lab.run(id).live() })
	first := lab.run(id)
	lab.move(id, workitem.InProgress)
	on := decidedAndResolved(t, lab.repo, id, time.Now().Add(-time.Minute))
	at := time.Now().Add(time.Second) // after the second the run started
	operatorOverrules(t, lab.repo, on, at)
	time.Sleep(time.Until(at))
	lab.l.look(ctx, false)
	if r := lab.run(id); !r.live() || r.Started != first.Started || r.SentBack != "" {
		t.Fatalf("another agent was started beside the one that runs: %+v, first %+v", r, first)
	}
	if got := inbox.Summarize(lab.repo, inbox.Reader{Agent: first.Agent, Own: id}, lab.threadNow(on)); got.Awaiting != "you" {
		t.Errorf("the agent's inbox says %s awaits %q, want it to await the agent", on, got.Awaiting)
	}
	lab.release(id)
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
	_ = os.Remove(filepath.Join(lab.outDir, "release-"+id))
	lab.l.look(ctx, false)
	waitFor(t, "it runs for the overrule", func() bool { r := lab.run(id); return r.live() && r.SentBack == on })
	lab.endedOnce(id)
}

// ADR-0433 § 10: an overrule on a story blocked by hand starts nobody, and
// keeps the block; the agent is started once it is lifted.
func TestAnOverruleOnAStoryBlockedByHandStartsItsAgentOnceUnblocked(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.claudeStub()
	lab.cfg.AutoRestarts = 0
	lab.hold()
	id := lab.replyStartEnded("Blocked by hand and overruled", AgentRun{Outcome: OutcomeWorked}, "earlier")
	on := decidedAndResolved(t, lab.repo, id, time.Now().Add(-30*time.Minute))
	it := lab.storyNow(id)
	if err := workitem.BlockItem(it, "the CI runner", time.Now().Add(-20*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := lab.repo.Save(it); err != nil {
		t.Fatal(err)
	}
	operatorOverrules(t, lab.repo, on, time.Now().Add(-time.Minute))
	lab.l.look(ctx, false)
	if r := lab.run(id); r.live() || r.SentBack != "" {
		t.Errorf("started while its story is blocked: %+v", r)
	}
	if reason, open := lab.openBlock(id); !open || reason != "the CI runner" {
		t.Errorf("blocked %q (open %v), want the block by hand kept", reason, open)
	}
	it = lab.storyNow(id)
	if err := workitem.UnblockItem(it, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := lab.repo.Save(it); err != nil {
		t.Fatal(err)
	}
	lab.l.look(ctx, false)
	waitFor(t, "it runs for the overrule", func() bool { r := lab.run(id); return r.live() && r.SentBack == on })
	lab.endedOnce(id)
}

// ADR-0433 § 10: an overrule on a story that is done or cancelled moves nothing
// and starts nobody, and the thread stays resolved.
func TestAnOverruleOnAFinishedStoryStartsNothing(t *testing.T) {
	for _, state := range []string{workitem.Done, workitem.Cancelled} {
		t.Run(state, func(t *testing.T) {
			lab := newAgentLab(t)
			lab.claudeStub()
			lab.cfg.AutoRestarts = 0
			id := lab.replyStartEnded("Finished and overruled", AgentRun{Outcome: OutcomeWorked}, "earlier")
			on := decidedAndResolved(t, lab.repo, id, time.Now().Add(-30*time.Minute))
			it := lab.storyNow(id)
			it.Status = state
			it.Transitions = append(it.Transitions, workitem.Transition{To: state, At: time.Now().Add(-10 * time.Minute).UTC().Format(workitem.TimeFormat), By: "alex"})
			if err := lab.repo.Save(it); err != nil {
				t.Fatal(err)
			}
			if _, err := threads.OverruleDecision(lab.repo, on, threads.OverruleOptions{By: "alex", Answer: overruleAnswer}, time.Now().Add(-time.Minute)); err != nil {
				t.Fatal(err)
			}
			before := lab.run(id)
			for range 2 {
				lab.l.look(context.Background(), false)
			}
			if r := lab.run(id); r.live() || r.Started != before.Started {
				t.Errorf("an agent was started for a story that is %s: %+v", state, r)
			}
			if got := lab.storyNow(id); got.Status != state || len(got.Transitions) != len(it.Transitions) {
				t.Errorf("%s, %s, was moved to %s", id, state, got.Status)
			}
			th := lab.threadNow(on)
			if es := th.Entries(); th.Open() || len(es) != 4 || es[3].Overrule == nil {
				t.Errorf("the thread is %s with %+v; want it resolved, the overrule last", th.Status, es)
			}
		})
	}
}
