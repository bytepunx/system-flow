//go:build !windows

package serve

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// S-0115: the operator starts a ready story's agent now, whatever the
// launcher's own rules say about when, and is told why when it will not.
func TestAReadyStorysAgentIsStartedOnTheOperatorsWord(t *testing.T) {
	ctx := context.Background()
	start := func(lab *agentLab, id string) (*AgentRun, error) {
		return Start(ctx, lab.o, Entry{Key: "t", Name: "t", Root: lab.root}, id)
	}
	refusedFor := func(t *testing.T, lab *agentLab, id, want string) {
		t.Helper()
		_, err := start(lab, id)
		var no *Refused
		if !errors.As(err, &no) || !strings.Contains(no.Why, want) {
			t.Errorf("start %s: %v, want refused for %q", id, err, want)
		}
	}
	t.Run("a story the launcher will not start again", func(t *testing.T) {
		lab := newAgentLab(t)
		id := lab.ready("A")
		lab.l.look(ctx, false)
		waitFor(t, "its agent ended", func() bool { r := lab.run(id); return r != nil && r.Ended != "" })
		first := lab.run(id)
		lab.l.look(ctx, false)
		if r := lab.run(id); r.Started != first.Started || r.Session != first.Session {
			t.Fatalf("the launcher started it again: %+v", r)
		}
		run, err := start(lab, id)
		if err != nil {
			t.Fatal(err)
		}
		if run.Session == first.Session || run.Agent != "builder-"+id || run.PID == 0 {
			t.Errorf("a new session for the same agent: %+v, was %+v", run, first)
		}
		waitFor(t, "it ran", func() bool {
			data, _ := os.ReadFile(filepath.Join(lab.outDir, id+".txt"))
			return strings.Contains(string(data), "agent: builder-"+id)
		})
		if j := lab.entries(); len(j) != 2 || !strings.Contains(j[1].Detail, "started stub-agent (command) for "+id) {
			t.Errorf("journal: %+v", j)
		}
	})
	t.Run("a story no launcher has looked at, with someone attending", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.attend()
		id := lab.ready("A") // no look: flai serve is not running, or has not seen it
		run, err := start(lab, id)
		if err != nil {
			t.Fatal(err)
		}
		if got := lab.run(id); got == nil || got.Started != run.Started || got.PID != run.PID {
			t.Errorf("the run is not recorded where flai serve tracks it: %+v", got)
		}
	})
	t.Run("past a full in-progress limit, with a warning", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.hold()
		lab.limit(1)
		busy := lab.ready("Busy")
		lab.move(busy, workitem.InProgress)
		id := lab.ready("Waits")
		lab.l.look(ctx, false)
		if r := lab.run(id); r != nil {
			t.Fatalf("the launcher started it with the limit full: %+v", r)
		}
		run, err := start(lab, id)
		if err != nil {
			t.Fatal(err)
		}
		if !run.live() {
			t.Errorf("not started: %+v", run)
		}
		lab.logs.mu.Lock()
		logged := lab.logs.buf.String()
		lab.logs.mu.Unlock()
		if !strings.Contains(logged, `level=WARN msg="agent started past the in-progress limit"`) || !strings.Contains(logged, "story="+id) {
			t.Errorf("no warning: %s", logged)
		}
		if j := lab.entries(); len(j) == 0 || !strings.Contains(j[len(j)-1].Detail, "for "+id+" as builder-"+id+" on the operator's word, past the in-progress limit was full (pid ") {
			t.Errorf("journal: %+v", j)
		}
		lab.release(id)
	})
	// S-0243: the operator's word goes past a full review as past a full
	// in-progress limit, and says so.
	t.Run("past a full review, with a warning", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.hold()
		lab.limits(3, 1)
		reviewed := lab.ready("Reviewed")
		lab.move(reviewed, workitem.InProgress)
		lab.move(reviewed, workitem.Review)
		id := lab.ready("Waits")
		lab.l.look(ctx, false)
		if r := lab.run(id); r != nil {
			t.Fatalf("the launcher started it with review full: %+v", r)
		}
		run, err := start(lab, id)
		if err != nil {
			t.Fatal(err)
		}
		if !run.live() {
			t.Errorf("not started: %+v", run)
		}
		lab.logs.mu.Lock()
		logged := lab.logs.buf.String()
		lab.logs.mu.Unlock()
		if !strings.Contains(logged, `level=WARN msg="agent started past a full review"`) || !strings.Contains(logged, "story="+id) {
			t.Errorf("no warning: %s", logged)
		}
		if j := lab.entries(); len(j) == 0 || !strings.Contains(j[len(j)-1].Detail, "for "+id+" as builder-"+id+" on the operator's word, past review was full (1 of 1) (pid ") {
			t.Errorf("journal: %+v", j)
		}
		lab.release(id)
	})
	// S-0182, I-0050: an agent started past a hold is told so, and so is the
	// journal, so that neither takes it for flai serve's own start.
	t.Run("past a hold, the agent and the journal say so", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.hold()
		lab.cfg.Harnesses = map[string]harness.Host{harness.ClaudeCode: {Program: lab.stub}}
		open := lab.readyTouching("Open", "flai/cmd/prime.go")
		lab.l.look(ctx, false)
		waitFor(t, "the open story's agent runs", func() bool { return lab.run(open).live() })
		lab.move(open, workitem.InProgress)
		id := lab.backlog("Held", &manifest.Agent{Harness: harness.ClaudeCode, Model: "claude-opus-5-5"}, "flai/cmd")
		lab.toReady(id)
		lab.l.look(ctx, false)
		if r := lab.run(id); r != nil {
			t.Fatalf("the launcher started a held story: %+v", r)
		}
		if _, err := start(lab, id); err != nil {
			t.Fatal(err)
		}
		hold := "held (overlap): touches flai/cmd, which holds flai/cmd/prime.go that " + open + " (in progress) touches; starts when " + open + " moves to review, is cancelled, or is sent back"
		waitFor(t, "it ran", func() bool {
			data, _ := os.ReadFile(filepath.Join(lab.outDir, id+".txt"))
			return strings.Contains(string(data), "agent: builder-"+id)
		})
		data, _ := os.ReadFile(filepath.Join(lab.outDir, id+".txt"))
		if !strings.Contains(string(data), "because the operator started it now, from the story's page or with flai serve agent start, past what kept flai serve from starting it: "+hold+".") || strings.Contains(string(data), "because it entered ready") {
			t.Errorf("the prompt does not say what the start went past:\n%s", data)
		}
		if j := lab.entries(); len(j) != 2 || !strings.Contains(j[1].Detail, "for "+id+" as builder-"+id+" on the operator's word, past "+hold+" (pid ") {
			t.Errorf("journal: %+v", j)
		}
		lab.release(open)
		lab.release(id)
	})
	t.Run("the serving flai settles it and starts it again on an answer", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.hold()
		id := lab.ready("Asks")
		run, err := start(lab, id)
		if err != nil {
			t.Fatal(err)
		}
		if lab.l.waiting[run.PID] {
			t.Fatal("the serving launcher waits for a process it did not start")
		}
		lab.move(id, workitem.InProgress) // the agent pulled it
		th, err := threads.New(lab.repo, threads.NewOptions{Title: "Which port?", On: id, Author: run.Agent, Text: "Eight or nine?", Now: time.Now()})
		if err != nil {
			t.Fatal(err)
		}
		lab.release(id)
		// The command that started it has exited, and the process is gone:
		// in this test the process stays this test's unreaped child, so a
		// reaped one stands in for it.
		gone := exec.Command("true")
		_ = gone.Run()
		lab.l.dir.updateAgent(lab.root, func(s *AgentState) {
			r := *s.Stories[id]
			r.PID = gone.Process.Pid
			s.put(&r)
		})
		_ = os.Remove(filepath.Join(lab.outDir, "release-"+id))
		lab.l.look(ctx, false)
		if r := lab.run(id); r.Ended == "" || r.Outcome != OutcomeAsked || r.Thread != th.ID {
			t.Fatalf("not settled as asking: %+v", r)
		}
		if _, err := threads.Reply(lab.repo, th.ID, "alex", "Nine.", time.Now()); err != nil {
			t.Fatal(err)
		}
		lab.l.look(ctx, false)
		waitFor(t, "it runs again", func() bool { return lab.run(id).live() })
		if again := lab.run(id); again.Agent != run.Agent || again.Session != run.Session || again.Answered != th.ID {
			t.Errorf("the same agent, in its session, for the answer: %+v, first %+v", again, run)
		}
		lab.release(id)
	})
	t.Run("refusals", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.hold()
		backlog := lab.backlog("Backlog", nil)
		refusedFor(t, lab, backlog, "is in backlog; only a story in ready is started")
		// in progress: restart is the way
		busy := lab.ready("Busy")
		lab.move(busy, workitem.InProgress)
		refusedFor(t, lab, busy, "the operator's **Restart the agent** starts a new agent for one in progress")
		_, err := start(lab, busy)
		refusedAgentStepWant(t, "the start of a story in progress", err, "agent.restart", busy, "flai serve agent restart")
		var carried interface{ Actions() []actions.Action }
		if _, err := start(lab, backlog); errors.As(err, &carried) {
			t.Errorf("the start of a story in backlog carries %+v, want no action", carried.Actions())
		}
		// running
		running := lab.ready("Running")
		lab.l.look(ctx, false)
		waitFor(t, "it runs", func() bool { return lab.run(running).live() })
		refusedFor(t, lab, running, "agent is running")
		other := lab.ready("Other")
		lab.release(running)
		waitFor(t, "it ends", func() bool { return !lab.run(running).live() })
		// asked
		lab.limit(5)
		lab.l.dir.updateAgent(lab.root, func(s *AgentState) {
			r := *s.Stories[running]
			r.Outcome, r.Thread = OutcomeAsked, "TH-0001"
			s.put(&r)
		})
		refusedFor(t, lab, running, "waiting for an answer to TH-0001")
		// a harness that is the command, with none set: the refusal names the
		// page and the command that set it (ADR-0261)
		lab.cfg.Command = nil
		command := lab.readyWith("Command", &manifest.Agent{Harness: harness.Command})
		refusedFor(t, lab, command, command+"'s harness is the host's command, and none is set for this project: set it on the dashboard's Harnesses page, /settings/harnesses, or with flai serve agent set -- <program> [args...]")
		refusedFor(t, lab, "T-0001", "is not a story's ID")
		// the action off
		lab.cfg.Enabled = false
		refusedFor(t, lab, other, "agent host action is off")
		_, err = start(lab, other)
		refusedAgentOffWant(t, "the start while the agent action is off", err)
		if r := lab.run(other); r != nil {
			t.Errorf("a refused start left a run: %+v", r)
		}
	})
	// I-0214, ADR-0242: a story whose agent runs elsewhere is refused with a
	// command set on the host, as it is without one, and nothing is started.
	t.Run("a story whose agent runs elsewhere", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.hold()
		id := lab.readyWith("By hand", &manifest.Agent{Harness: harness.None})
		before := len(lab.entries())
		refusedFor(t, lab, id, "runs elsewhere (harness none)")
		refusedFor(t, lab, id, "flai story start "+id)
		lab.cfg.Command = nil
		refusedFor(t, lab, id, "runs elsewhere (harness none)")
		if r := lab.run(id); r != nil {
			t.Errorf("a refused start left a run: %+v", r)
		}
		if j := lab.entries(); len(j) != before {
			t.Errorf("a refused start journalled a start: %+v", j[before:])
		}
	})
}

// I-0562: a start that failed is read back from the run, which records only
// its words; the error still carries the step its refusal kept to a shell,
// alone for a provider's key and beside the button for auto-approve.
func TestAFailedStartKeepsItsStepKeptToAShell(t *testing.T) {
	ctx := context.Background()
	lab := newAgentLab(t)
	entry := Entry{Key: "t", Name: "t", Root: lab.root}
	id := lab.ready("Keyless")
	command := lab.cfg.host(harness.Command)
	keyless := command
	keyless.Provider = &manifest.Provider{API: manifest.APIOpenAIChat, BaseURL: "https://gateway.example.com", KeyEnv: "S1071_UNSET_KEY"}
	lab.cfg.Harnesses = map[string]harness.Host{harness.Command: keyless}
	failed := func(what string, err error, step actions.ShellStep, labels ...string) {
		t.Helper()
		var no *Refused
		if err == nil || errors.As(err, &no) || !strings.HasPrefix(err.Error(), "could not be started: ") {
			t.Fatalf("%s: %v, want a start that failed", what, err)
		}
		if got := actions.ShellStepOf(err); got != step {
			t.Errorf("%s: carries %+v, want %+v", what, got, step)
		}
		var got []string
		var carried interface{ Actions() []actions.Action }
		if errors.As(err, &carried) {
			for _, a := range carried.Actions() {
				got = append(got, a.Method)
			}
		}
		if !slices.Equal(got, labels) {
			t.Errorf("%s: carries the actions %q, want %q", what, got, labels)
		}
	}
	_, err := StartNow(ctx, lab.o, entry, id, "")
	failed("an unset key", err, actions.ShellKey)

	lab.cfg.Harnesses = map[string]harness.Host{harness.Command: command}
	lab.cfg.Lifts = nil
	_, err = StartNow(ctx, lab.o, entry, id, "")
	failed("a harness that cannot ask", err, actions.ShellAutoApprove, "settings.harness")
}

// I-0562: so does the start of every other agent the operator asks for: each
// reads its failed run back, and the error still carries why a provider's key
// stays in a shell.
func TestEveryAgentsFailedStartKeepsItsStepKeptToAShell(t *testing.T) {
	ctx := context.Background()
	entryOf := func(lab *agentLab) Entry { return Entry{Key: "t", Name: "t", Root: lab.root} }
	starts := map[string]func(t *testing.T) (*agentLab, func() (*AgentRun, error)){
		"planner": func(t *testing.T) (*agentLab, func() (*AgentRun, error)) {
			lab := planLab(t)
			return lab, func() (*AgentRun, error) { return lab.plan(lab.epic.ID) }
		},
		"analyzer": func(t *testing.T) (*agentLab, func() (*AgentRun, error)) {
			lab := analyzeLab(t)
			return lab, func() (*AgentRun, error) { return lab.analyze("risk", TriggerAsked) }
		},
		"curator": func(t *testing.T) (*agentLab, func() (*AgentRun, error)) {
			lab := curateLab(t)
			return lab, func() (*AgentRun, error) { return lab.curate("") }
		},
		"orchestrator": func(t *testing.T) (*agentLab, func() (*AgentRun, error)) {
			lab := newOrchestrateLab(t)
			lab.cfg.Orchestrate = true
			return lab.agentLab, func() (*AgentRun, error) { return OrchestratorStart(ctx, lab.o, lab.entry()) }
		},
		"merger": func(t *testing.T) (*agentLab, func() (*AgentRun, error)) {
			lab := mergerLab(t)
			lab.openSession("2.0.0", time.Now())
			return lab, func() (*AgentRun, error) { return Merge(ctx, lab.o, entryOf(lab), TriggerAsked) }
		},
		"a project's role": func(t *testing.T) (*agentLab, func() (*AgentRun, error)) {
			lab := roleLab(t)
			return lab, func() (*AgentRun, error) { return lab.runRole("reviewer", lab.ready("Reviewed")) }
		},
	}
	for name, of := range starts {
		t.Run(name, func(t *testing.T) {
			lab, start := of(t)
			keyless := lab.cfg.host(harness.Command)
			keyless.Provider = &manifest.Provider{API: manifest.APIOpenAIChat, BaseURL: "https://gateway.example.com", KeyEnv: "S1071_UNSET_KEY"}
			lab.cfg.Harnesses = map[string]harness.Host{harness.Command: keyless}
			run, err := start()
			if err == nil || run == nil || !strings.HasPrefix(err.Error(), "could not be started: ") || !strings.Contains(err.Error(), "S1071_UNSET_KEY") {
				t.Fatalf("%+v, %v, want a start that failed for its key", run, err)
			}
			if got := actions.ShellStepOf(err); got != actions.ShellKey {
				t.Errorf("carries %+v, want %+v", got, actions.ShellKey)
			}
			if acts := errorActs(err); len(acts) != 0 {
				t.Errorf("carries the actions %+v, want none", acts)
			}
		})
	}
}

// ADR-0402 § 2, I-0562: the refusal of a strategic agent's failed start has
// the run's words and every step its error carried, its actions and its step
// kept to a shell; another agent's failure gives it nothing.
func TestAStrategicAgentsRefusalCarriesEveryStepOfItsFailure(t *testing.T) {
	l := &launcher{}
	run := &AgentRun{Agent: "curator", Why: "could not be started: no server"}
	l.keepFailure(run, actions.WithShellStep(actions.WithActions(errors.New("no server"), actions.StartMCP()), actions.ShellKey))
	err := l.notStarted(run)
	if err.Error() != run.Why || actions.ShellStepOf(err) != actions.ShellKey {
		t.Errorf("%v carries %+v, want the run's words and the step", err, actions.ShellStepOf(err))
	}
	if acts := errorActs(err); len(acts) != 1 || acts[0].Method != actions.StartMCP().Method {
		t.Errorf("carries the actions %+v, want Start the MCP server", acts)
	}
	other := l.notStarted(&AgentRun{Agent: "analyzer", Why: "could not be started: gone"})
	if other.Error() != "could not be started: gone" || actions.ShellStepOf(other) != (actions.ShellStep{}) || errorActs(other) != nil {
		t.Errorf("the analyzer's refusal is %v with %+v and %+v, want its words alone", other, actions.ShellStepOf(other), errorActs(other))
	}
}

// S-0534, ADR-0209 §5: a start the operator asks for by hand, flai serve
// agent start or restart, from a shell, the host API, or the MCP tools, is
// refused while the budget state holds the story's provider, naming the
// provider and until when, with no run recorded and nothing queued, whether
// the state holds before the start is asked for or comes to hold before its
// gate; a story on another harness starts as before.
func TestAStartTheBudgetStateHoldsIsRefusedWithNothingRecorded(t *testing.T) {
	ctx := context.Background()
	lab := newAgentLab(t)
	lab.claudeStub()
	lab.hold()
	entry := Entry{Key: "t", Name: "t", Root: lab.root}
	claude := &manifest.Agent{Harness: harness.ClaudeCode}
	until := time.Now().Add(time.Hour).UTC()
	lab.holdBudget(until)
	want := "'s agent is not started: held: claude-code usage limit (usage_limit_reached) until " + until.Format(time.RFC3339) + "; flai serve starts it when the limit resets, or clear it with the dashboard's Clear the hold"
	refusedWith := func(what string, err error, id string) {
		t.Helper()
		var no *Refused
		if !errors.As(err, &no) || no.Why != id+want {
			t.Errorf("%s %s: %v, want refused with %q", what, id, err, id+want)
		}
	}
	ready := lab.readyWith("Ready", claude)
	_, err := Start(ctx, lab.o, entry, ready)
	refusedWith("start", err, ready)
	_, err = Restart(ctx, lab.o, entry, ready)
	refusedWith("restart", err, ready)
	_, err = startNow(ctx, lab.o, entry, readyStory{ID: ready, Started: true}) // past the check before it: the start's gate
	refusedWith("the start's gate on", err, ready)
	// with the in-progress limit full, a restart is refused, not queued
	lab.limit(1)
	busy := lab.ready("Busy")
	lab.move(busy, workitem.InProgress)
	_, err = Restart(ctx, lab.o, entry, ready)
	refusedWith("restart with the limit full", err, ready)
	if r := lab.run(ready); r != nil {
		t.Errorf("a refused start left a run: %+v", r)
	}
	ended := lab.putEnded("Ended", AgentRun{Outcome: OutcomeFailed, AutoRestarts: 1})
	lab.setAgent(ended, claude)
	_, err = Restart(ctx, lab.o, entry, ended)
	refusedWith("restart", err, ended)
	if r := lab.run(ended); r.Session != "earlier" || r.AutoRestarts != 1 || r.Error != "" {
		t.Errorf("a refused restart changed the run: %+v", r)
	}
	if len(lab.entries()) != 0 {
		t.Errorf("journal: %+v; want nothing", lab.entries())
	}
	lab.limit(5)
	other := lab.ready("On the command")
	if run, err := Start(ctx, lab.o, entry, other); err != nil || !run.live() {
		t.Errorf("a start on the command harness: %+v, %v", run, err)
	}
	lab.release(other)
}

// refusedAgentOffWant checks that err, what refused the agent while the agent host
// action is off, is a *Refused whose words say so, name no command to type,
// and name the operator's Turn on agent, which it carries alone (ADR-0402).
func refusedAgentOffWant(t *testing.T, what string, err error) {
	t.Helper()
	var no *Refused
	if !errors.As(err, &no) {
		t.Fatalf("%s: %v, want a *Refused", what, err)
	}
	if !strings.Contains(no.Why, "the agent host action is off for this project") || !strings.Contains(no.Why, "**Turn on agent**") || strings.Contains(no.Why, "flai serve enable") {
		t.Errorf("%s says %q, want the action off and Turn on agent named, with no command", what, no.Why)
	}
	acts := carriedActs(t, err)
	turnOnWant(t, what, acts, hostapi.ActionAgent)
	if len(acts) != 1 {
		t.Errorf("%s carries %+v, want Turn on agent alone", what, acts)
	}
}

// refusedAgentStepWant checks that err, what refused story's agent, is a *Refused
// that carries the one action method for story, followed through its agent,
// with its label named in the words, and whose words no longer say gone, the
// command they named before (ADR-0402).
func refusedAgentStepWant(t *testing.T, what string, err error, method, story, gone string) {
	t.Helper()
	var no *Refused
	if !errors.As(err, &no) {
		t.Fatalf("%s: %v, want a *Refused", what, err)
	}
	acts := carriedActs(t, err)
	if len(acts) != 1 {
		t.Fatalf("%s carries %+v, want %s alone", what, acts, method)
	}
	a := acts[0]
	if a.Method != method || a.Params["id"] != story || len(a.Params) != 1 || a.Follow.Kind != actions.FollowAgent || a.Follow.Story != story {
		t.Errorf("%s carries %+v, want %s for %s, followed through its agent", what, a, method, story)
	}
	if !strings.Contains(no.Why, "**"+a.Label+"**") || strings.Contains(no.Why, gone) {
		t.Errorf("%s says %q, want **%s** named and no %q", what, no.Why, a.Label, gone)
	}
}
