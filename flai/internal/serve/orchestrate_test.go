//go:build !windows

package serve

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/conventions"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/roles"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/usage"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// orchestrateLab is an agentLab whose command is an orchestrator stub, with
// the project's orchestrator on the lab's launcher and a clock of its own,
// later than the launcher's by shift, or pinned to at when at is set. The stub prints stream-orchestrator as
// its output when there is one, then writes what it was given to
// orchestrator-<pid>.txt, so that once given has read it, the run's usage is
// in its log and a stop cannot come before it (I-0090). It then waits while
// held until released, marks its exit, as it would have ended, when asked to
// stop, and exits with the code in exit-orchestrator when there is one. The
// orchestrate action is off.
type orchestrateLab struct {
	*agentLab
	orch  *orchestrator
	shift time.Duration
	at    time.Time
}

func newOrchestrateLab(t *testing.T) *orchestrateLab {
	t.Helper()
	lab := &orchestrateLab{agentLab: newAgentLab(t)}
	d := lab.outDir
	stub := filepath.Join(d, "orch-agent")
	script := "#!/bin/sh\n" +
		"trap 'touch \"" + d + "/ended-$$\"; exit 143' TERM\n" +
		"[ -f \"" + d + "/stream-orchestrator\" ] && cat \"" + d + "/stream-orchestrator\"\n" +
		"{ echo \"args: $*\"; echo \"dir: $(pwd)\"; echo \"agent: $FLAI_AGENT\"; echo \"story: ${FLAI_STORY-unset}\"; echo \"role: $FLAI_ROLE\"; echo \"item: ${FLAI_ITEM-unset}\"; echo \"session: $FLAI_SESSION\"; echo \"reasons: ${FLAI_REASONS-unset}\"; echo \"by: $FLAI_STARTED_BY\"; } > \"" + d + "/orchestrator-$$.txt\"\n" +
		"while [ -f \"" + d + "/hold\" ] && [ ! -f \"" + d + "/release-orchestrator\" ]; do sleep 0.05; done\n" +
		"touch \"" + d + "/ended-$$\"\n" +
		"[ -f \"" + d + "/exit-orchestrator\" ] && exit \"$(cat \"" + d + "/exit-orchestrator\")\"\n" +
		"exit 0\n"
	if err := os.WriteFile(stub, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	lab.cfg.Command = []string{stub, "story={story}"}
	o := lab.o
	o.Now = func() time.Time {
		if !lab.at.IsZero() {
			return lab.at
		}
		return time.Now().Add(lab.shift)
	}
	lab.orch = newOrchestrator(o, Entry{Key: "t", Name: "t", Root: lab.root}, lab.l)
	return lab
}

func (lab *orchestrateLab) look() { lab.orch.look(context.Background()) }

func (lab *orchestrateLab) orchestrator() *AgentRun { return lab.state().Orchestrator }

// given is what the stub was given in the run with pid, once it has written
// it.
func (lab *orchestrateLab) given(pid int) string {
	lab.t.Helper()
	out := filepath.Join(lab.outDir, "orchestrator-"+strconv.Itoa(pid)+".txt")
	waitFor(lab.t, "the orchestrator stub ran", func() bool {
		data, _ := os.ReadFile(out)
		return strings.Contains(string(data), "by: ")
	})
	data, _ := os.ReadFile(out)
	return string(data)
}

// ended waits until the orchestrator run with session has ended, and
// returns it.
func (lab *orchestrateLab) ended(session string) *AgentRun {
	lab.t.Helper()
	waitFor(lab.t, "the orchestrator run ended", func() bool {
		r := lab.orchestrator()
		return r != nil && r.Session == session && r.Ended != ""
	})
	return lab.orchestrator()
}

// orchestrateEntries are the journal's entries for the orchestrate action.
func (lab *orchestrateLab) orchestrateEntries() []hostapi.Entry {
	var out []hostapi.Entry
	for _, e := range lab.entries() {
		if e.Action == hostapi.ActionOrchestrate {
			out = append(out, e)
		}
	}
	return out
}

// S-0218: with orchestrate off nothing starts; turned on, one orchestrator
// run starts for the project, in its main checkout, as the orchestrator and
// for no story or item, logged as the orchestrator's and recorded under
// orchestrator, apart from the stories' runs; while it runs, no other is
// started, and it holds no story's agent back.
func TestTheOrchestratorRunsWhileTheActionIsOn(t *testing.T) {
	t.Setenv("FLAI_STORY", "S-0999") // the session flai serve was started from
	lab := newOrchestrateLab(t)
	lab.hold()
	lab.look()
	if st := lab.state(); st.Orchestrator != nil || len(lab.orchestrateEntries()) != 0 {
		t.Fatalf("started while orchestrate is off: %+v", st.Orchestrator)
	}
	lab.cfg.Orchestrate = true
	lab.look()
	run := lab.orchestrator()
	if run == nil || !run.live() || run.Story != "" || run.Item != "" || run.Agent != "orchestrator" || run.Harness != "command" || run.Command != "orch-agent" || run.Session == "" {
		t.Fatalf("run = %+v", run)
	}
	logs, err := lab.o.Dir.ActivityLogs("t", workitem.ActivityOrchestrator)
	if err != nil || len(logs) != 1 || logs[0] != run.Log || !strings.HasPrefix(filepath.Base(run.Log), "t-orchestrator-") {
		t.Errorf("orchestrator logs = %v (%v), want the run's %s", logs, err, run.Log)
	}
	got := lab.given(run.PID)
	real, _ := filepath.EvalSymlinks(lab.root)
	for _, want := range []string{"args: story=\n", "dir: " + real + "\n", "agent: orchestrator\n", "story: unset\n", "role: orchestrate\n", "item: unset\n", "session: 2", "reasons: asked: orchestrate turned on\n", "by: flai-serve\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("the orchestrator was given\n%s\nwithout %q", got, want)
		}
	}
	if data, err := os.ReadFile(lab.o.Dir.agents()); err != nil || !strings.Contains(string(data), `"orchestrator": {`) {
		t.Errorf("serve/agents.json does not record the run under orchestrator (%v):\n%s", err, data)
	}
	if st := lab.state(); st.Running != nil || st.Last != nil || len(st.Stories) != 0 || len(st.Plans) != 0 {
		t.Errorf("state = %+v, want the run under orchestrator alone", st)
	}
	j := lab.orchestrateEntries()
	if len(j) != 1 || j[0].Method != "serve.orchestrate" || j[0].Outcome != "done" || !strings.Contains(j[0].Detail, "started orch-agent (command) as orchestrator (pid ") ||
		!strings.Contains(j[0].Detail, ") for 1 reason: asked: orchestrate turned on; log ") {
		t.Errorf("journal: %+v", j)
	}
	lab.look()
	if again := lab.orchestrator(); !again.same(run) || len(lab.orchestrateEntries()) != 1 {
		t.Errorf("a second run was started beside the first: %+v", again)
	}
	// the in-progress limit does not count it
	lab.limit(1)
	story := lab.ready("Beside")
	lab.l.look(context.Background(), false)
	waitFor(t, "the story's agent started beside the orchestrator", func() bool { return lab.run(story).live() })
	lab.release(story)
	lab.release("orchestrator")
}

// turnedOn is why the orchestrator's first run is started: the action
// turned on (ADR-0209).
const turnedOn = "started for 1 reason: asked: orchestrate turned on"

// queueReason queues r for the lab's orchestrator at, as a look that saw it
// would.
func (lab *orchestrateLab) queueReason(r orchestrateReason, at time.Time) {
	lab.t.Helper()
	if _, err := lab.o.Dir.updateReasonQueue(lab.root, func(q *reasonQueue) { q.add(at, r) }); err != nil {
		lab.t.Fatal(err)
	}
}

// reviewReason and threadReason are reasons as a look queues them.
var (
	reviewReason = orchestrateReason{Kind: workitem.Moved, ID: "S-0001", Type: workitem.Story, Title: "Reviewed", To: workitem.Review, Summary: "S-0001 Reviewed moved to review by builder"}
	threadReason = orchestrateReason{Kind: inbox.Thread, ID: "TH-0001", Type: inbox.Thread, Title: "Which way", To: "operator", Summary: "TH-0001 Which way awaits the operator"}
)

// S-0218, ADR-0209: a run that ends while the action is on is not started
// again with nothing queued; a reason queued starts the next, and, after a
// run that failed, no sooner than a minute after it ended; each end is
// journalled.
func TestAnEndedOrchestratorIsStartedAgainOnlyForAReason(t *testing.T) {
	lab := newOrchestrateLab(t)
	lab.hold()
	lab.cfg.Orchestrate = true
	lab.look()
	first := lab.orchestrator()
	lab.release("orchestrator")
	if r := lab.ended(first.Session); r.Outcome != OutcomeWorked || r.Exit == nil || *r.Exit != 0 {
		t.Fatalf("first = %+v, want worked with exit 0", r)
	}
	lab.look()
	if r := lab.orchestrator(); r.Session != first.Session {
		t.Fatalf("started again with nothing queued: %+v", r)
	}
	if err := os.WriteFile(filepath.Join(lab.outDir, "exit-orchestrator"), []byte("3"), 0o644); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	lab.queueReason(reviewReason, now)
	lab.at = now.Add(manifest.DefaultCoalesce)
	lab.look()
	second := lab.orchestrator()
	if second.Session == first.Session || second.Started == "" {
		t.Fatalf("not started for the reason queued: %+v", second)
	}
	failed := lab.ended(second.Session)
	if failed.Outcome != OutcomeFailed || failed.Exit == nil || *failed.Exit != 3 || failed.Why != "ended (exit 3)" {
		t.Fatalf("second = %+v, want failed with exit 3", failed)
	}
	// the failed run gives its reason back, to wait for the next (ADR-0209 §5);
	// the end is recorded before the reasons are settled, so the give-back
	// is waited for as the end was
	var q reasonQueue
	waitFor(t, "the failed run gave its reason back", func() bool {
		q = lab.o.Dir.reasonQueue(lab.root)
		return len(q.Reasons) == 1 && q.Reasons[0].ID == "S-0001" && len(q.Taken) == 0
	})
	// the looks around the retry take their time from the recorded end, which
	// is to the second, not from the host's clock, so neither depends on how
	// long the host took to get there (I-0106)
	ended, err := time.Parse(time.RFC3339, failed.Ended)
	if err != nil {
		t.Fatalf("the failed run's end %q: %v", failed.Ended, err)
	}
	lab.queueReason(threadReason, ended)
	lab.at = ended
	lab.look()
	lab.at = ended.Add(orchestrateRetry - time.Second)
	lab.look()
	if r := lab.orchestrator(); r.Session != second.Session {
		t.Fatalf("started again within a minute of a failure: %+v", r)
	}
	lab.at = ended.Add(orchestrateRetry)
	lab.look()
	third := lab.orchestrator()
	if third.Session == second.Session {
		t.Fatalf("not started again a minute after a failure: %+v", third)
	}
	if got := lab.reasonsGiven(third.PID); len(got) < 2 || got[0] != "moved S-0001 to review: Reviewed" || got[1] != "thread TH-0001 awaits the operator: Which way" {
		t.Errorf("the third run's reasons = %q, want the move the failed run gave back first, then the thread's", got)
	}
	lab.ended(third.Session)
	// the run is recorded as ended before its end is journalled
	// (orchestrateEnded), so the journal is waited for
	var ends []hostapi.Entry
	waitFor(t, "the third end journalled", func() bool {
		ends = ends[:0]
		for _, e := range lab.orchestrateEntries() {
			if strings.Contains(e.Detail, ") ended, ") {
				ends = append(ends, e)
			}
		}
		return len(ends) == 3
	})
	if len(ends) != 3 || ends[0].Outcome != "done" || !strings.HasSuffix(ends[0].Detail, "ended, worked") ||
		ends[1].Outcome != "failed" || !strings.HasSuffix(ends[1].Detail, "ended, failed: ended (exit 3)") {
		t.Errorf("ends journalled: %+v", ends)
	}
}

// S-0218: turning the action off stops the run going, as the operator's stop
// of a story's agent does, whoever waits for it, journals the stop, and logs
// the run's activity in orchestrator.md as stopped for the action.
func TestTheOrchestratorIsStoppedWhenTheActionIsTurnedOff(t *testing.T) {
	for name, handOver := range map[string]bool{"a run this flai serve waits for": false, "a run an earlier flai serve started": true} {
		t.Run(name, func(t *testing.T) {
			lab := newOrchestrateLab(t)
			lab.hold()
			stream := strings.Join([]string{streamCall("s", "m1", runStart, 999), streamCall("s", "m2", runStart.Add(time.Minute), 999)}, "\n") + "\n"
			if err := os.WriteFile(filepath.Join(lab.outDir, "stream-orchestrator"), []byte(stream), 0o644); err != nil {
				t.Fatal(err)
			}
			lab.l.handOver = handOver
			lab.cfg.Orchestrate = true
			lab.look()
			run := lab.orchestrator()
			if handOver {
				// the process an earlier flai serve left is reaped by the
				// system once it ends, not by this one
				go func() {
					if p, err := os.FindProcess(run.PID); err == nil {
						_, _ = p.Wait()
					}
				}()
			}
			lab.given(run.PID) // it runs, has set its trap, and has printed its usage
			lab.cfg.Orchestrate = false
			lab.look()
			if Alive(run.PID) {
				t.Errorf("pid %d still runs", run.PID)
			}
			stopped := lab.ended(run.Session)
			if stopped.Outcome != OutcomeStopped || stopped.Stopped == "" || stopped.live() {
				t.Errorf("not recorded as stopped: %+v", stopped)
			}
			// S-0532: and its stop is one stopped agent event
			lab.orchestratorEventsAre([2]string{inbox.AgentStarted, turnedOn}, [2]string{inbox.AgentStopped, stopped.Why})
			waitFor(t, "its activity logged", func() bool {
				doc, err := lab.repo.Activity(workitem.ActivityOrchestrator)
				return err == nil && len(doc.Entries) == 1
			})
			doc, _ := lab.repo.Activity(workitem.ActivityOrchestrator)
			if e := doc.Entries[0]; e.Summary != orchestrateOff || len(e.Items) != 0 || e.Seconds != 61 {
				t.Errorf("activity = %+v, want %q over the run's 61 s and no items", e, orchestrateOff)
			}
			j := lab.orchestrateEntries()
			if last := j[len(j)-1]; last.Outcome != "done" || !strings.Contains(last.Detail, "stopped the orchestrator orchestrator, since orchestrate was turned off: ended its process group (pid "+strconv.Itoa(run.PID)+")") {
				t.Errorf("journal: %+v", j)
			}
			// off, it is not started again
			lab.look()
			if r := lab.orchestrator(); r.Session != run.Session {
				t.Errorf("started while off: %+v", r)
			}
		})
	}
}

// S-0218: the orchestrator is refused, saying why, when its harness is the
// host's command and none is set, naming the page and the command that set
// it (ADR-0261), and when the harness refuses it, as claude-code does
// without verifier.md; each refusal is recorded and journalled once, not at
// every look.
func TestTheOrchestratorIsRefusedOnce(t *testing.T) {
	lab := newOrchestrateLab(t)
	lab.cfg.Command, lab.cfg.Orchestrate = nil, true
	command := "version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\norchestration:\n  agent:\n    harness: command\n"
	if err := os.WriteFile(filepath.Join(lab.root, "system-flow.yaml"), []byte(command), 0o644); err != nil {
		t.Fatal(err)
	}
	lab.look()
	run := lab.orchestrator()
	if run == nil || run.Outcome != OutcomeFailed || !strings.Contains(run.Error, "harness is the host's command, and none is set for this project: set it on the dashboard's Harnesses page, /settings/harnesses, or with flai serve agent set -- <program> [args...]") {
		t.Fatalf("command harness with no command: %+v", run)
	}
	for _, shift := range []time.Duration{0, 2 * orchestrateRetry} {
		lab.shift = shift
		lab.look()
	}
	if j := lab.orchestrateEntries(); len(j) != 1 || j[0].Outcome != "failed" || !strings.Contains(j[0].Detail, "the orchestrator could not be started: the agent's harness is the host's command, and none is set") {
		t.Errorf("journal: %+v", j)
	}
	if r := lab.orchestrator(); r.Started != run.Started {
		t.Errorf("the refusal was recorded again: %+v", r)
	}
	manifest := "version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\norchestration:\n  agent:\n    harness: claude-code\n    roles:\n      verify:\n        model: sonnet\n"
	if err := os.WriteFile(filepath.Join(lab.root, "system-flow.yaml"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	lab.shift = 4 * orchestrateRetry
	lab.look()
	if r := lab.orchestrator(); r.Harness != "claude-code" || !strings.Contains(r.Error, "role verify runs the sub-agent verifier, and its definition could not be read") {
		t.Errorf("no verifier.md: %+v", r)
	}
	lab.shift = 6 * orchestrateRetry
	lab.look()
	if j := lab.orchestrateEntries(); len(j) != 2 {
		t.Errorf("journal: %+v", j)
	}
	lab.logs.mu.Lock()
	logged := lab.logs.buf.String()
	lab.logs.mu.Unlock()
	if n := strings.Count(logged, `msg="orchestrator could not be started"`); n != 2 {
		t.Errorf("the refusals were logged %d times, want once each:\n%s", n, logged)
	}
}

// The orchestrator is told the merge queue runs only while the merge-queue
// host action is on for its project, accept_reviews is on, and acceptance
// is local, so that its prompt says to enqueue then and to accept otherwise
// (S-0403).
func TestTheOrchestratorIsToldTheQueueRunsOnlyWhileItBatches(t *testing.T) {
	root := t.TempDir()
	e := Entry{Root: root}
	for _, tc := range []struct {
		name       string
		on, accept bool
		mode       string
		other      bool
		want       bool
	}{
		{name: "action, accept_reviews, local", on: true, accept: true, want: true},
		{name: "action off", accept: true},
		{name: "accept_reviews off", on: true},
		{name: "pull-request acceptance", on: true, accept: true, mode: manifest.AcceptPullRequest},
		{name: "action on for another project", on: true, accept: true, other: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			at := root
			if tc.other {
				at = filepath.Join(root, "other")
			}
			o := Options{Host: hostapi.Host{Enabled: func(action, r string) bool {
				return tc.on && action == hostapi.ActionMergeQueue && r == at
			}}}
			var m manifest.Manifest
			m.Orchestration.Permissions.AcceptReviews = tc.accept
			m.Acceptance.Mode = tc.mode
			if got := queueBatches(o, e, m, workflow.Baseline()); got != tc.want {
				t.Errorf("queueBatches = %v, want %v", got, tc.want)
			}
		})
	}
	if queueBatches(Options{}, e, manifest.Manifest{}, workflow.Baseline()) {
		t.Error("queueBatches with no host = true, want false")
	}
}

// S-1012, ADR-0394 §4: in a project whose workflow has the validating lane,
// the orchestrator's start prompt tells it to enqueue each story it has
// verified with queue_add, which is the story's approval, whatever the
// merge-queue host action, while queueBatches stays false there, so that
// flai verify leaves no tier to a queue that builds no batch. Without the
// lane, the prompt follows queueBatches as before.
func TestTheOrchestratorIsToldToApproveUnderTheLane(t *testing.T) {
	e := Entry{Root: t.TempDir()}
	lane := orchestratorApproveLane(t)
	var m manifest.Manifest
	m.Orchestration.Permissions.AcceptReviews = true
	for name, on := range map[string]bool{"action off": false, "action on": true} {
		o := Options{Host: hostapi.Host{Enabled: func(action, root string) bool { return on && action == hostapi.ActionMergeQueue && root == e.Root }}}
		if queueBatches(o, e, m, lane) {
			t.Errorf("%s: queueBatches under the lane = true, want false", name)
		}
		if !orchestratorEnqueues(o, e, m, lane) {
			t.Errorf("%s: orchestratorEnqueues under the lane = false, want true", name)
		}
		if got, want := orchestratorEnqueues(o, e, m, workflow.Baseline()), queueBatches(o, e, m, workflow.Baseline()); got != want {
			t.Errorf("%s: orchestratorEnqueues without the lane = %v, want queueBatches's %v", name, got, want)
		}
	}
	p, err := harness.Prompt(harness.Request{Role: "orchestrate", Root: "/p/flow", Project: "flow", Name: "orchestrator", Flai: "/usr/local/bin/flai",
		Queue: orchestratorEnqueues(Options{}, e, m, lane)})
	if err != nil {
		t.Fatal(err)
	}
	if want := "enqueue each story you have verified with the flai MCP tool queue_add, with the commit and the evidence, instead of calling accept"; !strings.Contains(p, want) {
		t.Errorf("the orchestrator's prompt under the lane lacks %q:\n%s", want, p)
	}
}

// orchestratorEventsAre says that the agent events on the orchestrator's
// role are one per change, to and why as want, in turn (S-0532).
func (lab *orchestrateLab) orchestratorEventsAre(want ...[2]string) {
	lab.t.Helper()
	lab.agentEventsAre(workitem.ActivityOrchestrator, inbox.RoleType, workitem.ActivityOrchestrator, workitem.ActivityOrchestrator, conventions.RoleOrchestrate, want...)
}

// S-0532: each orchestrator run appends one agent event on the orchestrator's
// role at its start, saying why it was started and for which reasons, and
// one at its end, ended for a run that worked and failed for one that did
// not, so that a run that fails and is started again for a reason a minute
// later writes one failed and one started per attempt.
func TestAnOrchestratorRunAppendsAnAgentEventAtEachStartAndEnd(t *testing.T) {
	lab := newOrchestrateLab(t)
	lab.hold()
	lab.cfg.Orchestrate = true
	lab.look()
	first := lab.orchestrator()
	lab.release("orchestrator")
	lab.ended(first.Session)
	started := [2]string{inbox.AgentStarted, turnedOn}
	worked := [2]string{inbox.AgentEnded, "ended with its work done"}
	lab.orchestratorEventsAre(started, worked)
	if err := os.WriteFile(filepath.Join(lab.outDir, "exit-orchestrator"), []byte("3"), 0o644); err != nil {
		t.Fatal(err)
	}
	review := "moved S-0001 to review: Reviewed"
	want := [][2]string{started, worked, {inbox.AgentStarted, "started for 1 reason: " + review}}
	failed := [2]string{inbox.AgentFailed, "ended (exit 3)"}
	retried := [2]string{inbox.AgentStarted, "started again after its last run failed (ended (exit 3)), for 1 reason: " + review}
	now := time.Now().UTC().Truncate(time.Second)
	lab.queueReason(reviewReason, now)
	lab.at = now.Add(manifest.DefaultCoalesce)
	lab.look()
	for attempt := range 3 {
		run := lab.ended(lab.orchestrator().Session)
		want = append(want, failed)
		lab.orchestratorEventsAre(want...)
		if attempt == 2 {
			break
		}
		ended, err := time.Parse(time.RFC3339, run.Ended)
		if err != nil {
			t.Fatalf("the failed run's end %q: %v", run.Ended, err)
		}
		lab.queueReason(reviewReason, ended)
		lab.at = ended.Add(orchestrateRetry - time.Second)
		lab.look()
		lab.orchestratorEventsAre(want...)
		lab.at = ended.Add(orchestrateRetry)
		lab.look()
		if r := lab.orchestrator(); r.Session == run.Session {
			t.Fatalf("attempt %d: not started again a minute after a failure: %+v", attempt+1, r)
		}
		want = append(want, retried)
	}
}

// S-0532: an orchestrator start that could not be made is one failed agent
// event, for its error, as it is journalled once and not at every look.
func TestAnOrchestratorStartThatCouldNotBeMadeIsOneFailedAgentEvent(t *testing.T) {
	lab := newOrchestrateLab(t)
	lab.cfg.Command, lab.cfg.Orchestrate = nil, true
	lab.onTheHostsCommand() // nothing can start it (ADR-0261)
	lab.look()
	run := lab.orchestrator()
	if run == nil || !strings.HasPrefix(run.Why, "could not be started: ") {
		t.Fatalf("not recorded as failed to start: %+v", run)
	}
	for _, shift := range []time.Duration{0, 2 * orchestrateRetry, 4 * orchestrateRetry} {
		lab.shift = shift
		lab.look()
	}
	lab.orchestratorEventsAre([2]string{inbox.AgentFailed, run.Why})
}

// S-0534: an orchestrator run whose log ends on the recorded usage-limit
// refusal is failed on the limit and sets the budget state until the reset
// the API reported; orchestrateRetry passing starts no other run while the
// state holds, and the first look once its hold has passed does.
func TestAnOrchestratorRunOnTheUsageLimitWaitsForTheBudgetStateNotOrchestrateRetry(t *testing.T) {
	lab := newOrchestrateLab(t)
	lab.at = limitReset.Add(-time.Hour)
	lab.budgetClock(&lab.at)
	lab.cfg.Orchestrate = true
	one := 1
	run := &AgentRun{Agent: "orchestrator", Harness: harness.ClaudeCode, Session: "limited", Started: lab.at.Format(time.RFC3339), Log: limitResult(t, true)}
	lab.l.orchestrateEnded(run, &one)
	lab.heldUntil(limitReset, true, "5m0s")
	if r := lab.orchestrator(); r.Outcome != OutcomeFailed || !r.UsageLimited || r.ResetsAt != limitResetsAt || r.Why != limitWhyText {
		t.Errorf("orchestrator run = %+v; want failed on the limit", r)
	}
	ended := false
	for _, e := range lab.entries() {
		ended = ended || (e.Action == hostapi.ActionOrchestrate && e.Outcome == "failed" && strings.HasSuffix(e.Detail, "ended, failed: "+limitWhyText))
	}
	if !ended {
		t.Errorf("journal: %+v; want the end failed on the limit", lab.entries())
	}

	lab.at = lab.at.Add(2 * orchestrateRetry)
	lab.look()
	lab.look()
	if r := lab.orchestrator(); r.Session != "limited" || r.live() || lab.startedCount() != 0 {
		t.Errorf("started while the budget state holds: %+v", r)
	}

	lab.at = limitReset
	lab.look()
	waitFor(t, "the orchestrator is started once the hold has passed", func() bool { return lab.orchestrator().Session != "limited" })
	lab.settle()
}

// loginBudget is the budget state of key at the launcher's clock, and
// whether it holds a start.
func (lab *agentLab) loginBudget(key string) (Budget, bool) {
	lab.t.Helper()
	b, held, err := lab.l.dir.budgetHeld(key, lab.l.now())
	if err != nil {
		lab.t.Fatal(err)
	}
	return b, held
}

// heldOnLogin fails the test unless the budget state of key holds on the
// harness's failed login (ADR-0332) until until, for backoff, with no reset
// and no probe.
func (lab *agentLab) heldOnLogin(key string, until time.Time, backoff string) {
	lab.t.Helper()
	b, held := lab.loginBudget(key)
	if !held || !b.Until.Equal(until) || !b.Reset.IsZero() || b.Backoff != backoff || b.Limit != usage.LoginFailed || b.Status != 0 || b.Probe != nil {
		lab.t.Errorf("budget state %+v, held %v; want held on the failed login until %s, for a backoff of %s", b, held, until, backoff)
	}
}

// orchestratorStarts counts the orchestrator runs the journal says were
// started.
func (lab *orchestrateLab) orchestratorStarts() int {
	n := 0
	for _, e := range lab.orchestrateEntries() {
		if strings.HasPrefix(e.Detail, "started ") {
			n++
		}
	}
	return n
}

// I-0412, ADR-0332: an orchestrator run whose log is the recorded failed
// login, the host's Claude Code login having expired, is failed and usage
// limited on it, with the login's why, and sets the budget state for the
// first backoff, since a failed login names no reset. orchestrateRetry
// passing, which before started a run that failed the same way every
// minute, starts nothing while the state holds. Once the backoff has passed
// one run starts, the probe; its end on the failed login again extends the
// state by the doubled backoff, and the looks within it start nothing.
func TestAnOrchestratorRunOnTheFailedLoginWaitsForTheBudgetStateNotOrchestrateRetry(t *testing.T) {
	lab := newOrchestrateLab(t)
	lab.at = limitReset.Add(-time.Hour)
	lab.budgetClock(&lab.at)
	lab.cfg.Orchestrate = true
	one := 1
	key := budgetKeyFor(lab.cfg, nil) // the stub's harness, command, which the lab's starts are gated by
	run := &AgentRun{Agent: "orchestrator", Harness: harness.Command, BudgetKey: key, Session: "login", Started: lab.at.Format(time.RFC3339), Log: authExpiredLog(t)}
	lab.l.orchestrateEnded(run, &one)
	until := lab.at.Add(budgetBackoffFirst)
	lab.heldOnLogin(key, until, "5m0s")
	if r := lab.orchestrator(); r.Outcome != OutcomeFailed || !r.UsageLimited || r.ResetsAt != "" || r.Why != loginWhyText {
		t.Errorf("orchestrator run = %+v; want failed on the login, with no reset", r)
	}

	for lab.at = lab.at.Add(orchestrateRetry); lab.at.Before(until); lab.at = lab.at.Add(orchestrateRetry) {
		lab.look()
	}
	if r := lab.orchestrator(); r.Session != "login" || r.live() || lab.orchestratorStarts() != 0 {
		t.Fatalf("started while the budget state holds on the failed login: %+v, %d started", r, lab.orchestratorStarts())
	}

	data, err := os.ReadFile(authExpiredResult)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lab.outDir, "stream-orchestrator"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	lab.at = until
	lab.look()
	waitFor(t, "the probe is started once the backoff has passed", func() bool { return lab.orchestrator().Session != "login" })
	probe := lab.ended(lab.orchestrator().Session)
	if probe.Outcome != OutcomeFailed || !probe.UsageLimited || probe.Why != loginWhyText || probe.BudgetKey != key {
		t.Errorf("the probe = %+v; want failed on the login again, under %q", probe, key)
	}
	waitFor(t, "the probe's end extends the budget state", func() bool { b, _ := lab.loginBudget(key); return b.Backoff == "10m0s" })
	lab.heldOnLogin(key, until.Add(2*budgetBackoffFirst), "10m0s")
	if got, want := lab.budgetChanges(), []string{"set the budget state", "started a probe of the budget state", "extended the budget state"}; !slices.Equal(got, want) {
		t.Errorf("budget changes %q, want %q", got, want)
	}

	for lab.at = lab.at.Add(orchestrateRetry); lab.at.Before(until.Add(2 * budgetBackoffFirst)); lab.at = lab.at.Add(orchestrateRetry) {
		lab.look()
	}
	if n := lab.orchestratorStarts(); n != 1 || lab.orchestrator().Session != probe.Session {
		t.Errorf("%d orchestrator runs started, the last %+v; want the probe alone", n, lab.orchestrator())
	}
	lab.settle()
}

// S-0534: while the budget state of the orchestrator's provider holds, as
// another role's run on the limit set it, no look starts the orchestrator,
// nothing is recorded or journalled, and the hold is logged once; a run
// that failed otherwise before it is not started again as orchestrateRetry
// passes, and the first look once the state clears starts it.
func TestTheOrchestratorWaitsWhileTheBudgetStateHoldsItsProvider(t *testing.T) {
	lab := newOrchestrateLab(t)
	lab.cfg.Orchestrate = true
	lab.budgetHeldOn(harness.Command, anHour())
	lab.look()
	lab.look()
	if r := lab.orchestrator(); r != nil || len(lab.orchestrateEntries()) != 0 {
		t.Fatalf("started while held: %+v, journalled %+v", r, lab.orchestrateEntries())
	}
	lab.o.Dir.updateAgent(lab.root, func(s *AgentState) {
		s.put(&AgentRun{Agent: workitem.ActivityOrchestrator, Session: "failed", Started: "2026-10-28T08:00:00Z", Ended: "2026-10-28T08:00:05Z", Outcome: OutcomeFailed, Why: "ended (exit 3)"})
	})
	lab.at = time.Date(2026, 10, 28, 8, 0, 5, 0, time.UTC).Add(2 * orchestrateRetry)
	lab.look()
	lab.at = lab.at.Add(orchestrateRetry)
	lab.look()
	if r := lab.orchestrator(); r.Session != "failed" || len(lab.orchestrateEntries()) != 0 {
		t.Fatalf("started again after orchestrateRetry while held: %+v", r)
	}
	if n := strings.Count(lab.logText(), `msg="orchestrator start held"`); n != 1 {
		t.Errorf("the hold was logged %d times, want once:\n%s", n, lab.logText())
	}
	lab.budgetCleared()
	lab.look()
	if r := lab.orchestrator(); r.Session == "failed" || r.Started == "" {
		t.Fatalf("not started at the first look once the state cleared: %+v", r)
	}
	lab.settle()
}

// S-0509, ADR-0247: an orchestrator whose agent names the container harness
// is started in a container of its role, mounting the main checkout, and
// pilot's start request carries its reasons.
func TestAnOrchestratorOnTheContainerHarnessIsStartedInAContainerOfItsRole(t *testing.T) {
	lab, _ := roleContainerLab(t)
	lab.l.mu.Lock()
	said, held := lab.l.orchestrate(context.Background(), lab.cfg, &manifest.Agent{Harness: harness.Container}, "", false, []orchestrateReason{reviewReason})
	lab.l.mu.Unlock()
	if said != "" || held != nil {
		t.Fatalf("not started: %s %+v", said, lab.state().Orchestrator)
	}
	req := lab.roleContainerStarted(conventions.RoleOrchestrate, lab.state().Orchestrator)
	if len(req.Reasons) != 1 || !strings.Contains(req.Reasons[0], "S-0001") {
		t.Errorf("the start request's reasons: %q", req.Reasons)
	}
}

// I-0476: an orchestrator start on a harness that reaches flai's MCP server
// over HTTP, made while the project's server is not running yet, as in the
// seconds after flai host restarts flai serve, is held for it rather than
// failed: its run is recorded mcp_held, a look meanwhile makes no other,
// and once the server's state says it runs the start is made, with no
// failed run recorded.
func TestAnOrchestratorStartWaitsForTheProjectsMCPServerToComeUp(t *testing.T) {
	harness.Adapters[mcpAskingHarness] = mcpAsking{harness.Adapters[harness.ClaudeCode]}
	t.Cleanup(func() { delete(harness.Adapters, mcpAskingHarness) })
	lab := newOrchestrateLab(t)
	lab.cfg.Command = nil
	lab.cfg.Harnesses = map[string]harness.Host{mcpAskingHarness: {Program: filepath.Join(lab.outDir, "orch-agent")}}
	m := filepath.Join(lab.root, manifest.File)
	data, err := os.ReadFile(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(m, append(data, "orchestration:\n  agent:\n    harness: "+mcpAskingHarness+"\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(lab.root, ".flai-cache"), 0o700); err != nil {
		t.Fatal(err)
	}
	lab.l.mcpBound, lab.l.mcpPoll = 30*time.Second, 10*time.Millisecond
	lab.hold()
	lab.cfg.Orchestrate = true
	lab.look()
	held := lab.orchestrator()
	if !held.mcpHeld() || !held.startHeld() || held.PID != 0 || held.Outcome != "" || held.Error != "" || !strings.Contains(held.Why, "HTTP MCP server") {
		t.Fatalf("the orchestrator's start is not held for the server: %+v", held)
	}
	if record, err := os.ReadFile(lab.o.Dir.agents()); err != nil || !strings.Contains(string(record), `"mcp_held": true`) {
		t.Errorf("serve/agents.json does not record the run as mcp_held (%v):\n%s", err, record)
	}
	lab.look()
	if again := lab.orchestrator(); again.Started != held.Started || again.Session != held.Session || !again.mcpHeld() {
		t.Fatalf("a look while it waits made the start again: %+v", again)
	}
	if n := lab.logged("agent start waits for the project's HTTP MCP server"); n != 1 {
		t.Errorf("the hold was logged %d times, want once:\n%s", n, lab.logText())
	}

	lab.mcpUp()
	waitFor(t, "the held start was made", func() bool { r := lab.orchestrator(); return r != nil && r.PID != 0 })
	run := lab.orchestrator()
	if run.Error != "" || run.MCPHeld || run.Outcome == OutcomeFailed || run.MCPCredentialHash == "" {
		t.Errorf("the start that was made: %+v", run)
	}
	for _, e := range lab.orchestrateEntries() {
		if e.Outcome == "failed" {
			t.Errorf("a failed start was journalled: %+v", e)
		}
	}
	if n := lab.logged("orchestrator could not be started"); n != 0 {
		t.Errorf("a failed start was logged:\n%s", lab.logText())
	}
	lab.release("orchestrator")
	lab.ended(run.Session)
}

// ownerReasonLogged counts the lines logged with msg that name thread.
func ownerReasonLogged(lab *agentLab, msg, thread string) int {
	lab.logs.mu.Lock()
	defer lab.logs.mu.Unlock()
	n := 0
	for line := range strings.Lines(lab.logs.buf.String()) {
		if strings.Contains(line, `msg="`+msg+`"`) && strings.Contains(line, thread) {
			n++
		}
	}
	return n
}

// S-1063 criterion 3, ADR-0407 §4: while the orchestrate action is off, a
// reply to a thread the orchestrator opened starts nothing and queues
// nothing, and is logged with the reason once, however many looks see it; a
// second reply is logged once more.
func TestAReplyToTheOrchestratorsThreadWhileTheActionIsOffIsLoggedOnce(t *testing.T) {
	lab := newOrchestrateLab(t)
	base := time.Now().UTC().Truncate(time.Second)
	th := ownerReasonOpen(t, lab.repo, lab.backlog("Asked", nil), workitem.ActivityOrchestrator, base)
	ownerReasonReply(t, lab.repo, th, "alex", base.Add(time.Second), false)
	for _, at := range []time.Time{base.Add(2 * time.Second), base.Add(2*time.Second + manifest.DefaultCoalesce)} {
		lab.at = at
		lab.look()
	}
	if r := lab.orchestrator(); r != nil {
		t.Fatalf("started while orchestrate is off: %+v", r)
	}
	if q := lab.o.Dir.reasonQueue(lab.root); len(q.Reasons) != 0 {
		t.Errorf("queued while orchestrate is off: %+v", q.Reasons)
	}
	if n := ownerReasonLogged(lab.agentLab, "orchestrator not started for replies", "threads="+th); n != 1 {
		t.Errorf("the reply was logged %d times, want once", n)
	}
	lab.logs.mu.Lock()
	logged := lab.logs.buf.String()
	lab.logs.mu.Unlock()
	if !strings.Contains(logged, `reason="orchestrate is off"`) {
		t.Errorf("the log does not say why:\n%s", logged)
	}
	ownerReasonReply(t, lab.repo, th, "alex", base.Add(time.Minute), false)
	lab.at = base.Add(time.Minute + time.Second)
	lab.look()
	if n := ownerReasonLogged(lab.agentLab, "orchestrator not started for replies", "threads="+th); n != 2 {
		t.Errorf("the second reply was logged %d times in all, want twice", n)
	}
}

// asksAcceptance has the orchestrator ask for the acceptance of story at at,
// and returns the thread's ID and its reason's line once it is answered.
func (lab *orchestrateLab) asksAcceptance(story string, at time.Time) (thread, line string) {
	lab.t.Helper()
	th, err := threads.New(lab.repo, threads.NewOptions{Title: "May " + story + " land?", On: story, Author: workitem.ActivityOrchestrator, Text: "It changes .claude/settings.json.", AskAcceptance: true, Now: at})
	if err != nil {
		lab.t.Fatal(err)
	}
	return th.ID, "thread " + th.ID + " awaits the orchestrator: " + th.Title
}

// looksPast looks at at and again once coalesce has passed since.
func (lab *orchestrateLab) looksPast(at time.Time) {
	for _, at := range []time.Time{at, at.Add(manifest.DefaultCoalesce)} {
		lab.at = at
		lab.look()
	}
}

// requestDecisions are the two ways the delegate decides a request for an
// acceptance: it agrees, or it answers with what is to change.
var requestDecisions = map[string]threads.DecideOptions{
	"an agreement": {Verdict: "It may land.", Reason: "It only adds a read.", Accept: &threads.Agreement{
		Commit: strings.Repeat("a", 40), Files: []threads.AgreedFile{{Path: ".claude/settings.json", Mode: "100644", Blob: strings.Repeat("b", 40)}}}},
	"an answer that agrees to nothing": {Verdict: "Not with this rule.", Reason: "It allows every command.", Answer: "Allow the one command alone."},
}

// S-1137 criterion 3, ADR-0433 §7: the delegate's decision on the
// orchestrator's request for an acceptance starts the orchestrator once, with
// the thread as its reason, whether it agrees or not. The request itself and
// the orchestrator's own resolve start nothing. An answer also sends the story
// back, and an agreement leaves it in review.
func TestTheDecisionOnItsRequestStartsTheOrchestratorOnce(t *testing.T) {
	for name, decision := range requestDecisions {
		t.Run(name, func(t *testing.T) {
			lab := newOrchestrateLab(t)
			lab.history()
			story, _ := lab.inReviewSince("Changes a setting", lab.now)
			base := time.Now().UTC().Truncate(time.Second)
			first := lab.firstRun(base)
			th, line := lab.asksAcceptance(story, base.Add(time.Second))
			lab.looksPast(base.Add(2 * time.Second))
			if r := lab.orchestrator(); r.Session != first.Session || len(lab.queuedLines()) != 0 {
				t.Fatalf("its own request gave it a reason: %+v, queued %q", r, lab.queuedLines())
			}

			decided := base.Add(time.Hour)
			if _, err := threads.Decide(lab.repo, th, decision, decided); err != nil {
				t.Fatal(err)
			}
			lab.l.sendBackOnReplies(lab.repo)
			want := workitem.Review
			if decision.Accept == nil {
				want = workitem.InProgress
			}
			if got := lab.storyNow(story).Status; got != want {
				t.Errorf("%s is %s after the decision, want %s", story, got, want)
			}
			lab.looksPast(decided.Add(time.Second))
			run := lab.orchestrator()
			if run.Session == first.Session {
				t.Fatalf("not started for the decision: %+v, queued %q", run, lab.queuedLines())
			}
			if got := lab.reasonsGiven(run.PID); !slices.Equal(got, []string{line}) {
				t.Errorf("FLAI_REASONS = %q, want %q alone", got, line)
			}
			lab.ended(run.Session)
			lab.looksPast(decided.Add(time.Hour))

			if _, err := threads.Resolve(lab.repo, th, workitem.ActivityOrchestrator, "The delegate decided it.", decided.Add(2*time.Hour)); err != nil {
				t.Fatal(err)
			}
			lab.looksPast(decided.Add(2*time.Hour + time.Second))
			if r := lab.orchestrator(); r.Session != run.Session || len(lab.queuedLines()) != 0 {
				t.Errorf("started again after the decision or its own resolve: %+v, queued %q", r, lab.queuedLines())
			}
			if n := len(lab.started()); n != 2 {
				t.Errorf("%d starts, want the first and the decision's: %q", n, lab.started())
			}
		})
	}
}

// S-1137, ADR-0433 §7: a request the delegate has not decided starts nobody:
// not while it says nothing, not when it leaves the thread to the operator,
// and not when an entry has its name and is no decision.
func TestARequestLeftUndecidedStartsNobody(t *testing.T) {
	for name, writes := range map[string]func(lab *orchestrateLab, thread string, at time.Time){
		"nothing written": func(*orchestrateLab, string, time.Time) {},
		"left to the operator": func(lab *orchestrateLab, thread string, at time.Time) {
			if _, err := threads.LeaveToOperator(lab.repo, thread, threads.LeaveOptions{Reason: "It changes my own role file."}, at); err != nil {
				lab.t.Fatal(err)
			}
		},
		"an entry that is no decision": func(lab *orchestrateLab, thread string, at time.Time) {
			delegateWrites(lab.t, lab.repo, thread, at)
		},
	} {
		t.Run(name, func(t *testing.T) {
			lab := newOrchestrateLab(t)
			lab.history()
			story, _ := lab.inReviewSince("Changes a setting", lab.now)
			base := time.Now().UTC().Truncate(time.Second)
			first := lab.firstRun(base)
			th, _ := lab.asksAcceptance(story, base.Add(time.Second))
			writes(lab, th, base.Add(time.Minute))
			lab.l.sendBackOnReplies(lab.repo)
			lab.looksPast(base.Add(time.Hour))
			if r := lab.orchestrator(); r.Session != first.Session || len(lab.queuedLines()) != 0 {
				t.Errorf("started for an undecided request: %+v, queued %q", r, lab.queuedLines())
			}
			if got := lab.storyNow(story).Status; got != workitem.Review {
				t.Errorf("%s was moved to %s", story, got)
			}
		})
	}
}

// olderRoleFile writes the project's own copy of the role file name at root:
// the baseline's without what S-1137 added, each part from the first of a pair
// up to the second.
func olderRoleFile(t *testing.T, root, name string, added ...[2]string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "roles", "baseline", name+".md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, part := range added {
		before, rest, found := strings.Cut(text, part[0])
		_, after, ends := strings.Cut(rest, part[1])
		if !found || !ends {
			t.Fatalf("%s.md has no %q up to %q", name, part[0], part[1])
		}
		text = before + part[1] + after
	}
	dir := filepath.Join(root, "design", "workflows", "roles")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name+".md"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// S-1137: a project whose own copies of the two role files are from before the
// request for an acceptance still starts both roles: the delegate for the
// request, and the orchestrator for the decision on it.
func TestRoleFilesFromBeforeTheRequestStillStartBothRoles(t *testing.T) {
	t.Run(roles.Orchestrator, func(t *testing.T) {
		lab := newOrchestrateLab(t)
		exception := [2]string{" The one exception is the request for the delegate's agreement", " A commit added after"}
		olderRoleFile(t, lab.root, roles.Orchestrator, exception, exception)
		lab.history()
		story, _ := lab.inReviewSince("Changes a setting", lab.now)
		base := time.Now().UTC().Truncate(time.Second)
		first := lab.firstRun(base)
		th, line := lab.asksAcceptance(story, base.Add(time.Second))
		if _, err := threads.Decide(lab.repo, th, requestDecisions["an agreement"], base.Add(time.Minute)); err != nil {
			t.Fatal(err)
		}
		lab.looksPast(base.Add(time.Hour))
		run := lab.orchestrator()
		if run.Session == first.Session {
			t.Fatalf("not started for the decision: %+v", run)
		}
		if got := lab.reasonsGiven(run.PID); !slices.Equal(got, []string{line}) {
			t.Errorf("FLAI_REASONS = %q, want %q alone", got, line)
		}
		lab.ended(run.Session)
	})
	t.Run(roles.Delegate, func(t *testing.T) {
		lab := newDelegateLab(t)
		olderRoleFile(t, lab.root, roles.Delegate,
			[2]string{"  Three kinds of thread take a form of their own", "  Money, a change to the host"},
			[2]string{"## Prompts, waivers, and acceptances\n", "## Acts only the operator can carry out\n"})
		story, _ := lab.inReviewSince("Changes a setting", lab.clock.now().Add(-time.Hour))
		lab.due()
		lab.wants("before the request", 0)
		th := lab.opens(threads.NewOptions{Title: "May it land?", On: story, Author: workitem.ActivityOrchestrator, Text: "It changes .claude/settings.json.", AskAcceptance: true})
		lab.due()
		lab.wants("for the request", 1)
		lab.told("for the request", th)
		lab.ends(OutcomeWorked)
	})
}
