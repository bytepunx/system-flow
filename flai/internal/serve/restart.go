package serve

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/filelock"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Starting a story's agent on the operator's word (S-0116, ADR-0043).
//
// The launcher starts an agent when a story enters ready. The operator can
// also have one started from a shell or the story's page: flai serve agent
// restart, for a story whose agent dropped or failed, and flai serve agent
// start, for a story in ready whatever the launcher's rules say (S-0115,
// start.go). Each runs in a process
// of its own, not in flai serve. It starts the agent the way the launcher
// does and records the run in serve/agents.json. The serving flai then
// tracks the run as one of its own: the dot on the card, the outcome once
// settleOrphans sees the process gone, and the resume on an answer.

// Refused is a start the operator asked for that is not allowed now; its
// message says why, and what would allow it.
type Refused struct{ Why string }

func (r *Refused) Error() string { return r.Why }

func refused(format string, args ...any) error { return &Refused{Why: fmt.Sprintf(format, args...)} }

// StartNow starts story's agent in project e as its files name it, records
// the run in serve/agents.json, and journals it, as the launcher does.
// Whether it should be started is the caller's to judge; restart says in the
// agent's prompt why it was started again, empty when it entered ready. It
// does not wait for the agent: the serving flai settles the run once the
// process is gone.
func StartNow(ctx context.Context, o Options, e Entry, story, restart string) (*AgentRun, error) {
	return startNow(ctx, o, e, readyStory{ID: story, Restart: restart})
}

// startNow is StartNow for what want says, its agent read from the story,
// the project's default when it names no harness (ADR-0251), and flai's
// built-in default under both when no command is set (ADR-0261). A
// start the host's budget state holds is refused, with nothing recorded
// (S-0534).
func startNow(ctx context.Context, o Options, e Entry, want readyStory) (*AgentRun, error) {
	if !StoryID.MatchString(want.ID) {
		return nil, refused("%q is not a story's ID", want.ID)
	}
	repo, err := openRepo(o, e.Root)
	if err != nil {
		return nil, err
	}
	it, err := repo.Get(want.ID)
	if err != nil {
		return nil, err
	}
	cfg := o.Agent(e.Root)
	// the default under it (ADR-0251), and the built-in under both (ADR-0261)
	want.ID, want.Agent = it.ID, cfg.storyAgent(repo, it)
	l := newLauncher(o, e)
	l.handOver = true
	if !l.start(ctx, cfg, want) {
		if b, held := l.holding[it.ID]; held {
			return nil, heldRefusal(it.ID, b, l.now())
		}
	}
	run := o.Dir.AgentStates()[e.Root].Stories[it.ID]
	if run == nil {
		return nil, fmt.Errorf("the run for %s was not recorded in %s", it.ID, o.Dir.agents())
	}
	if run.Error != "" {
		err := errors.New(run.Why)
		if acts := nextActs(repo.Flow(), it, want, errorActs(l.failedStarts[it.ID])); len(acts) > 0 {
			err = withActions(err, acts...)
		}
		return run, actions.WithShellStep(err, actions.ShellStepOf(l.failedStarts[it.ID]))
	}
	return run, nil
}

// nextActs are acts, the actions the failed start of want's agent carried,
// as the operator's next step for the story it (TH-1653): Start its agent,
// which agent.start takes only for a story in a state the pull takes from,
// becomes Restart the agent for a story in any other, and is left out of a
// commit's, which the operator asks for again with the commit's own button.
func nextActs(wf workflow.Workflow, it *workitem.Item, want readyStory, acts []actions.Action) []actions.Action {
	start := actions.StartAgent(it.ID).Method
	out := make([]actions.Action, 0, len(acts))
	for _, a := range acts {
		if a.Method == start {
			switch {
			case want.Commit != "":
				continue
			case !isPullable(wf, it.Status):
				a = actions.RestartAgent(it.ID)
			}
		}
		out = append(out, a)
	}
	return out
}

// heldStart refuses the operator's start of story's agent, agent its
// story's, that the host's budget state holds now (S-0534), naming the
// provider and until when, before anything is recorded or queued; nil when
// nothing holds it. The start's own gate (launcher.start) refuses one the
// state comes to hold after this, as a probe claimed meanwhile does.
func heldStart(o Options, e Entry, cfg AgentConfig, story string, agent *manifest.Agent) error {
	l := newLauncher(o, e)
	b, held := l.budgetHolds(budgetKeyFor(cfg, agent))
	if !held {
		return nil
	}
	return heldRefusal(story, b, l.now())
}

// heldRefusal is the refusal of a start of story's agent the budget state b
// holds at now.
func heldRefusal(story string, b Budget, now time.Time) error {
	return refused("%s's agent is not started: %s", story, budgetHeldWhy(b, now))
}

// Restart starts a new agent, in a new session, for a story in ready or in
// progress, a state the pull takes from or one of the active kind
// (ADR-0108), whose last agent flai serve started has ended or dropped, or
// that this host has had no agent for (S-0177, ADR-0064): a story in progress
// that was begun elsewhere gets an agent told where, when, and by whom. For
// a story in ready while the in-progress limit is full, review is full
// (S-0243), or a claim holds it (S-0128), it queues one instead
// and returns the run with Queued set: flai serve starts it when there is
// room, as it starts a story that enters ready (S-0118). It is refused while
// the agent action is off for the project, carrying the operator's Turn on
// agent, when the story is in another state, while its agent runs, waits
// for an answer, or its start waits for its image job (S-0751) or the HTTP
// MCP server, carrying Stop the agent (ADR-0402), when one is already
// queued, when its agent runs elsewhere (harness none, ADR-0242), when
// nothing can start it, and while the host's budget state holds
// its provider (S-0534), with nothing queued.
func Restart(ctx context.Context, o Options, e Entry, story string) (*AgentRun, error) {
	cfg := o.Agent(e.Root)
	if !cfg.Enabled {
		return nil, hostActionOff("the agent host action", hostapi.ActionAgent)
	}
	if !StoryID.MatchString(story) {
		return nil, refused("%q is not a story's ID", story)
	}
	repo, err := openRepo(o, e.Root)
	if err != nil {
		return nil, err
	}
	withTrial(repo, gitOf(o))
	wf := repo.Flow()
	it, err := repo.Get(story)
	if err != nil {
		return nil, err
	}
	if it.Type != workitem.Story {
		return nil, refused("%s is %s; only a story has an agent", it.ID, it.Type)
	}
	pullable, active := isPullable(wf, it.Status), isActive(wf, it.Status)
	if !pullable && !active {
		return nil, refused("%s is in %s; only a story in %s is restarted", it.ID, it.Status, orStates(restartStates(wf)))
	}
	st := o.Dir.AgentStates()[e.Root]
	run := st.Stories[it.ID]
	switch {
	case run == nil:
	case run.running():
		return nil, refused("%s's agent is running (pid %d, started %s)", it.ID, run.PID, run.Started)
	case run.Outcome == OutcomeAsked:
		return nil, refused("%s's agent is %s; flai serve starts it again when that comes", it.ID, run.awaits())
	case run.mcpHeld():
		stop := actions.StopAgent(it.ID)
		return nil, withActions(refused("%s's agent's start waits for the project's HTTP MCP server, which its harness reaches flai through: flai serve starts the agent once the server runs; the operator's **%s** ends the wait, to start it otherwise", it.ID, stop.Label), stop)
	case run.imageHeld():
		stop := actions.StopAgent(it.ID)
		return nil, withActions(refused("%s's agent's start waits for the image job %s, which makes its agent images, its log %s: flai serve starts the agent once the job passes; the operator's **%s** ends the wait, to start it otherwise", it.ID, run.ImageJob, filepath.Join(o.Dir.imageJobsDir(), run.ImageJob+imageJobLogSuffix), stop.Label), stop)
	case run.Queued != "" && pullable:
		return nil, refused("another agent for %s is already queued (since %s); flai serve starts it when there is room", it.ID, run.Queued)
	}
	// the project's default when the story's agent names no harness
	// (ADR-0251), and flai's built-in default under both (ADR-0261)
	agent := cfg.storyAgent(repo, it)
	if err := cfg.refuseHarness(repo, it.ID, agent); err != nil {
		return nil, err
	}
	if err := heldStart(o, e, cfg, it.ID, agent); err != nil {
		return nil, err
	}
	if pullable {
		// held, like no room, queues it: flai serve starts it once it is clear (S-0128)
		if ok, hold, err := roomFor(repo, st, it.ID); err != nil {
			return nil, err
		} else if !ok || hold != nil {
			if run == nil {
				run = &AgentRun{Story: it.ID} // nothing ran here: a stand-in to queue
			}
			return queue(o, e, run), nil
		}
	}
	switch {
	case run != nil && run.Started != "":
		return StartNow(ctx, o, e, it.ID, restartWhy(run))
	case active:
		return startNow(ctx, o, e, readyStory{ID: it.ID, Begun: begun(repo, it)})
	}
	return startNow(ctx, o, e, readyStory{ID: it.ID, Started: true})
}

// begun says where a story that this host has had no agent for was begun
// (ADR-0064): who last moved it to in-progress and when, the agent and host
// its narrative names, and the threads on it or its tasks with an entry by
// someone other than those two since then.
func begun(repo *workitem.Repo, it *workitem.Item) *harness.Begun {
	b := begunBy(repo, it)
	since, _ := time.Parse(time.RFC3339, b.At)
	all, err := threads.List(repo)
	if err != nil {
		return b
	}
	for _, th := range all {
		if threads.StoryOf(repo, th) != it.ID {
			continue
		}
		for _, en := range th.Entries() {
			at, err := time.Parse(time.RFC3339, en.At)
			if err == nil && !at.Before(since) && en.Author != b.By && en.Author != b.Agent {
				b.Threads = append(b.Threads, th.ID)
				break
			}
		}
	}
	return b
}

// begunBy is begun without the threads: who last moved it to in-progress,
// the state the pull moves a story into, and when, and the agent and host its
// narrative names.
func begunBy(repo *workitem.Repo, it *workitem.Item) *harness.Begun {
	b := &harness.Begun{}
	wf := repo.Flow()
	for _, t := range it.Transitions {
		if isPulledInto(wf, t.To) {
			b.By, b.At = t.By, t.At
		}
	}
	if n, err := workitem.ReadNarrative(repo.NarrativePath(it.ID)); err == nil {
		b.Agent, b.Host = n.Agent, n.Host
	}
	return b
}

// restartWhy says how run ended, for the prompt of the agent started after
// it; empty for a stand-in that never ran, queued for a story in ready that
// had no agent here.
func restartWhy(run *AgentRun) string {
	switch {
	case run.Started == "":
		return ""
	case run.Why != "":
		return run.Why
	case run.live():
		return "dropped: its process is gone"
	}
	return "ended"
}

// queue marks run's story for another agent once the in-progress limit and
// review have room and nothing holds it (S-0243), and journals it. The serving flai's next look with room starts it.
func queue(o Options, e Entry, run *AgentRun) *AgentRun {
	now := time.Now
	if o.Now != nil {
		now = o.Now
	}
	queued := *run
	queued.Queued = now().UTC().Format(time.RFC3339)
	queued.Actions = nil // the operator took the failed start's step: this restart is it (S-1072)
	o.Dir.updateAgent(e.Root, func(s *AgentState) { s.put(&queued) })
	if o.Host.Record != nil {
		o.Host.Record(hostapi.Entry{At: queued.Queued, Action: hostapi.ActionAgent, Method: "serve.agent", Project: e.Key, Root: e.Root, By: "flai serve",
			Outcome: "done", Detail: fmt.Sprintf("queued another agent for %s: the in-progress limit, a full review, or a hold leaves no room, and flai serve starts it when there is", run.Story)})
	}
	if o.Logger != nil {
		o.Logger.Info("agent queued", "component", "serve", "project", e.Key, "story", run.Story)
	}
	return &queued
}

// lockFile holds the lock at path, an OS file lock, until the returned
// func is called: processes that write the same state take turns. A holder
// that dies frees it, so it is never broken for its age (I-0140).
func lockFile(path string) (unlock func()) {
	unlock, err := filelock.Lock(path, 5*time.Second)
	if err != nil {
		// Write without it rather than not at all: the state is advice to
		// the dashboard, and a lost race costs one run's record.
		return func() {}
	}
	return unlock
}
