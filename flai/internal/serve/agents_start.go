package serve

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/host"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/mcphttp"
	"github.com/bytepunx/system-flow/flai/internal/messages"
	"github.com/bytepunx/system-flow/flai/internal/roles"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// agentEnv is flai serve's environment without the host's address and token
// and the config it was started with (S-0183, I-0044): a flai the agent runs
// finds its own config, and a flai serve it runs does not reach the
// operator's host. Nor does it carry what marks the session of whoever
// started it, such as an agent that ran flai plan (S-0208): each run sets
// FLAI_STORY, or FLAI_ROLE with FLAI_ITEM, FLAI_FOCUS (S-0223), or
// FLAI_SINCE (ADR-0196), for itself, and has the others unset. Nor the HTTP
// MCP server's URL and token flai serve may have been handed itself: a run
// gets them only when its adapter asks (mcpEnv, S-0506).
func agentEnv(env []string) []string {
	return slices.DeleteFunc(slices.Clone(env), func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		return name == host.URLEnv || name == host.TokenEnv || name == config.EnvVar || name == MCPURLEnv || name == MCPTokenEnv || slices.Contains(runMarks, name)
	})
}

// The project's HTTP MCP server as flai serve hands it to a run whose
// adapter asks for it (S-0506): MCPURLEnv and MCPTokenEnv are the run's
// variables that carry its URL and bearer token, MCPStateFile and
// MCPTokenFile the files under the project's .flai-cache where flai mcp http
// says where it listens and keeps its token, and MCPStaleAfter how long its
// state, rewritten every few seconds while it runs, stays true.
const (
	MCPURLEnv     = "FLAI_MCP_URL"
	MCPTokenEnv   = "FLAI_MCP_TOKEN"
	MCPStateFile  = "mcp-http.json"
	MCPTokenFile  = "mcp.token"
	MCPStaleAfter = 10 * time.Second
)

// MCPAsker is an adapter whose agent reaches flai's MCP server over HTTP
// rather than starting flai mcp on stdio, such as one that runs it in a
// container: flai serve hands each of its runs the project's server's URL
// and a credential of the run's own as MCPURLEnv and MCPTokenEnv, in the
// run's environment alone, never its argv, a start request, or a log line
// (S-0506, ADR-0348). An adapter that
// does not implement it, claude-code on the host among them, gets neither.
type MCPAsker interface {
	// MCPOverHTTP says whether the adapter's agent reaches the server over HTTP.
	MCPOverHTTP() bool
}

// mcpEnv is what run, a run of adapter, the harness name, is handed of the
// HTTP MCP server of the project at root: its URL, as MCPURLEnv, and a
// credential of its own that binds it to run, made afresh for this start, as
// MCPTokenEnv in place of the project's token, when the adapter asks for
// them (MCPAsker), or the start does, asked, as an assistant's turn does on
// any harness (ADR-0373 § 5), and nothing otherwise, with the addresses the
// server listens on, host:port, which the run is not handed and the
// container harness checks (containerReachable). It records the credential's
// hash on run, never the credential (ADR-0348). A start that asks while the
// server is not running at now is an *mcpWait, which says what to run: a
// start that holds on it waits for the server (holdFor, I-0476), and any
// other is refused with its words; now is read, and run changed, only for a
// start that asks.
func mcpEnv(adapter harness.Adapter, name, root string, run *AgentRun, now func() time.Time, asked bool) (env, addrs []string, err error) {
	if asker, ok := adapter.(MCPAsker); !asked && (!ok || !asker.MCPOverHTTP()) {
		return nil, nil, nil
	}
	repo, err := workitem.Open(root)
	if err != nil {
		return nil, nil, fmt.Errorf("open the project at %s for its HTTP MCP server, which harness %s reaches flai through: %w", root, name, err)
	}
	server, ok := mcpServerAt(repo.CacheDir(), now())
	if !ok {
		return nil, nil, &mcpWait{harness: name, story: run.Story, cache: repo.CacheDir(), now: now, done: make(chan struct{})}
	}
	credential, err := mcphttp.NewCredential()
	if err != nil {
		return nil, nil, fmt.Errorf("harness %s reaches flai's MCP server over HTTP: %w; start the agent again", name, err)
	}
	run.MCPCredentialHash = mcphttp.CredentialHash(credential)
	return []string{MCPURLEnv + "=" + server.URL, MCPTokenEnv + "=" + credential}, server.Addrs, nil
}

// How long a start held for the project's HTTP MCP server waits for it to
// come up, and how often it looks (I-0476): flai host starts the server a
// few seconds after it restarts flai serve, 12 to 16 seconds in the
// instances I-0476 records, so two minutes covers a slow start and still
// fails a server that does not come.
const (
	DefaultMCPWait     = 2 * time.Minute
	DefaultMCPWaitPoll = time.Second
)

// mcpWait is a start that waits for the project's HTTP MCP server, which the
// harness it names reaches flai through, to come up (I-0476): the project's
// cache folder the server's state is read from, the clock it is read at, and
// done, closed once the server runs, the wait's bound has passed, or flai
// serve has stopped (watch), and the story whose agent it starts, empty for
// a strategic agent's or an assistant's turn. Its error is the refusal of a
// start that does not wait, as before I-0476, and carries its steps as
// actions (Actions, ADR-0402).
type mcpWait struct {
	harness string
	story   string
	cache   string
	now     func() time.Time
	done    chan struct{}
}

// Error says that the server is not running, and which of the operator's
// buttons start it and the agent, naming no command (ADR-0402 § 3).
func (w *mcpWait) Error() string {
	return fmt.Sprintf("harness %s reaches flai's MCP server over HTTP, and the project's is not running: flai host starts it for every project flai serve serves, and **Start the MCP server** starts it now; start the agent again once it runs", w.harness)
}

// Actions are the operator's steps (B41): Start the MCP server, then, for a
// story's agent, Start its agent, which the operator's restart and commit
// put right for the story's state (nextActs).
func (w *mcpWait) Actions() []actions.Action {
	acts := []actions.Action{actions.StartMCP()}
	if w.story != "" {
		acts = append(acts, actions.StartAgent(w.story))
	}
	return acts
}

// refusal is w's words as a start that does not wait refuses it, carrying
// its actions but not the wait itself, so that no caller holds on it.
func (w *mcpWait) refusal() error {
	return actions.WithActions(errors.New(w.Error()), w.Actions()...)
}

// watch closes w's done once the server runs, looking every every, or once
// bound has passed or ctx has ended, whichever comes first.
func (w *mcpWait) watch(ctx context.Context, every, bound time.Duration) {
	go func() {
		defer close(w.done)
		tick := time.NewTicker(every)
		defer tick.Stop()
		limit := time.NewTimer(bound)
		defer limit.Stop()
		for !w.passed() {
			select {
			case <-ctx.Done():
				return
			case <-limit.C:
				return
			case <-tick.C:
			}
		}
	}()
}

// mcpServer is what the HTTP MCP server's state says of where it listens:
// the URL it is reached at, on its loopback listener when it has one, and
// every address it listens on, host:port.
type mcpServer struct {
	URL   string
	Addrs []string
}

// mcpServerAt is where the HTTP MCP server whose state is in cache says it
// listens, at the addresses flai host gave it, and whether it is running: its
// state was rewritten within MCPStaleAfter of now and its process is alive.
// A state with no addrs, an older server's, listens at its URL's host alone.
func mcpServerAt(cache string, now time.Time) (mcpServer, bool) {
	var st struct {
		PID     int      `json:"pid"`
		URL     string   `json:"url"`
		Addrs   []string `json:"addrs"`
		Updated string   `json:"updated"`
	}
	data, err := os.ReadFile(filepath.Join(cache, MCPStateFile))
	if err != nil || json.Unmarshal(data, &st) != nil || st.URL == "" {
		return mcpServer{}, false
	}
	updated, err := time.Parse(time.RFC3339, st.Updated)
	if err != nil || now.Sub(updated) > MCPStaleAfter {
		return mcpServer{}, false
	}
	addrs := st.Addrs
	if len(addrs) == 0 {
		if u, err := url.Parse(st.URL); err == nil && u.Host != "" {
			addrs = []string{u.Host}
		}
	}
	return mcpServer{URL: st.URL, Addrs: addrs}, Alive(st.PID)
}

// withoutForgeTokens is env without the variables each forge's token is
// read from: the forge's default, such as GITHUB_TOKEN, and any the host
// names with flai serve forge (ADR-0165). No agent flai serve starts gets
// one, whatever the project's acceptance mode: a story reaches its forge
// only through flai serve's forge host action, on the host (S-0393).
func (l *launcher) withoutForgeTokens(env []string) []string {
	drop := map[string]bool{}
	for _, f := range config.KnownForges() {
		drop[config.DefaultForgeTokenEnv(f)] = true
	}
	if l.config != nil {
		for _, name := range l.config(l.entry.Root).ForgeTokenEnvs {
			drop[name] = true
		}
	}
	return slices.DeleteFunc(env, func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		return drop[name]
	})
}

// runMarks are the variables that say what a run is for, what the operator
// allowed it for one message (S-0970), and the host's import folders (S-0973).
var runMarks = []string{"FLAI_STORY", "FLAI_ROLE", "FLAI_ITEM", "FLAI_FOCUS", "FLAI_SINCE", "FLAI_ALLOW", "FLAI_IMPORT_ROOTS"}

// start starts an agent for story, or starts again the one that ended asking
// in story.Asked, for story.Answer, or the one of story.Resume, for
// story.SentBack, and says whether it did. What its
// harness cannot do refuses it as startAllowed says (ADR-0131), as any
// failed start is refused. Every start of a story's agent comes here, and
// passes the host's budget state's gate once its harness and provider are
// known (S-0534): a start the gate holds records nothing, no run and no
// failure, and is kept in holding for its caller to say; one it lets through
// as the probe has its process recorded on the probe once spawned, and frees
// the probe when it cannot be made. A container start that finds its agent
// images missing or stale is held for the image job that makes them
// (holdFor, S-0751), and counts as started: its run is recorded as
// waiting for its image, and goes on, or fails, when the job ends. So is a
// start whose harness reaches flai's MCP server over HTTP while the
// project's server is not running yet, as in the seconds after flai host
// restarts flai serve (I-0476): it goes on once the server runs, or fails
// past the wait's bound with why it is not running.
func (l *launcher) start(ctx context.Context, cfg AgentConfig, story readyStory) bool {
	now := l.now().UTC()
	name := cfg.Name
	if name == "" {
		name = "agent"
	}
	run := &AgentRun{Story: story.ID, Agent: name + "-" + story.ID, Started: now.Format(time.RFC3339), Session: newSession(), AutoRestarts: story.AutoRestarts}
	if story.Asked != nil {
		run.Agent, run.Answered = story.Asked.Agent, story.Answer
		if story.Asked.Session != "" {
			run.Session = story.Asked.Session
		}
	}
	if story.SentBack != nil {
		run.SentBack = story.SentBack.Thread
		if story.Resume != nil {
			run.Agent, run.Session = story.Resume.Agent, story.Resume.Session
		}
	}
	run.StoryAgent = &manifest.Agent{}
	if story.Agent != nil {
		run.Model = story.Agent.Model
		run.StoryAgent = story.Agent
	}
	run.Retry = story.AfterLimit
	entry := hostapi.Entry{At: run.Started, Action: hostapi.ActionAgent, Method: "serve.agent", Project: l.entry.Key, Root: l.entry.Root, By: "flai serve"}
	probe := false // the budget state's gate let this start through as its probe
	fail := func(err error) bool {
		if probe {
			l.budgetRelease(run)
		}
		l.startFailed(run, err, run.Started, story.Commit != "")
		return false
	}
	if !StoryID.MatchString(story.ID) {
		return fail(fmt.Errorf("%q is not a story's ID", story.ID))
	}
	// the harness its name resolves to, on that harness's settings (ADR-0372)
	on, err := cfg.harnessFor(story.ID, story.Agent)
	name, adapter, scfg := on.name, on.adapter, on.cfg
	run.Harness = name
	if err != nil {
		return fail(err)
	}
	// The budget state holds a start on its harness's provider, or its
	// harness, before anything is recorded (S-0534): a held start is no
	// failed run, and its story waits where it is. provide records the same
	// provider once the gate is passed.
	run.BudgetKey = budgetKeyOf(scfg, name)
	gate := l.budgetStart(run)
	if !gate.Go {
		l.holdStart(story.ID, gate.State)
		return false
	}
	probe = gate.Probe
	unguarded, err := startAllowed(name, adapter.Capabilities(), on.agent, scfg)
	if err != nil {
		return fail(err)
	}
	var shares []harness.Share
	if story.Asked == nil && story.Resume == nil && story.Commit == "" {
		shares = sharedWith(l.entry.Root, story.ID) // a resumed session knows them; a commit needs none
	}
	auto := autoRestart(story.AutoRestarts, cfg.AutoRestarts)
	if story.AfterLimit {
		auto = "" // the count it carries is its last run's, and this start is none of them
	}
	spec, keys, err := l.startOf(scfg, run, adapter, name, harness.Request{Story: story.ID, Root: l.entry.Root, Project: l.entry.Key, Agent: on.agent, Name: run.Agent, Flai: cfg.Flai,
		Session: run.Session, Answered: run.Answered, SentBack: story.SentBack, Restart: story.Restart, AutoRestart: auto, AfterLimit: story.AfterLimit, Commit: story.Commit, Started: story.Started, Past: story.Past, Begun: story.Begun,
		Shares: shares, Formula: formulaOf(l.entry.Root, story), DisabledRoles: l.disabledRoles()})
	if wait := startWait(nil); errors.As(err, &wait) {
		if probe {
			l.budgetRelease(run) // the start that goes on passes the gate again
		}
		l.holdFor(ctx, run, wait, l.storyAgain(cfg, story, run, wait))
		return true
	}
	if err != nil {
		return fail(err)
	}
	spend := l.spendAtStart(ctx, run) // before its first call is charged
	cmd, out, err := l.spawnWith(ctx, run, spec.Argv, story.ID, now, slices.Concat([]string{"FLAI_STORY=" + story.ID}, spec.Env, keys), spec.Stdin)
	if err != nil {
		return fail(err)
	}
	if probe {
		l.budgetSpawned(run)
	}
	l.keepSpend(run, spend)
	l.told(run)
	entry.Outcome, entry.Detail = "done", fmt.Sprintf("started %s for %s as %s (pid %d); log %s", run.startedSaid(), story.ID, run.Agent, run.PID, run.Log)
	if run.Answered != "" {
		what := run.Answered + " answered"
		if strings.HasPrefix(run.Answered, "MS-") {
			what = "a message on " + run.Answered
		}
		entry.Detail = fmt.Sprintf("started %s again for %s as %s, %s (pid %d); log %s", run.startedSaid(), story.ID, run.Agent, what, run.PID, run.Log)
	}
	if run.SentBack != "" || story.SentBack != nil {
		how := "in a new session"
		if story.Resume != nil {
			how = "in its session"
		}
		entry.Detail = fmt.Sprintf("started %s again for %s as %s %s, %s on %s (pid %d); log %s", run.startedSaid(), story.ID, run.Agent, how, sentBackSaid(story.SentBack), sentBackOn(run, story.SentBack), run.PID, run.Log)
	}
	if story.Commit != "" {
		entry.Detail = fmt.Sprintf("started %s for %s as %s to commit what its worktree holds (pid %d); log %s", run.startedSaid(), story.ID, run.Agent, run.PID, run.Log)
	}
	if story.Started && len(story.Past) > 0 {
		entry.Detail = fmt.Sprintf("started %s for %s as %s on the operator's word, past %s (pid %d); log %s", run.startedSaid(), story.ID, run.Agent, strings.Join(story.Past, "; "), run.PID, run.Log)
	}
	if story.Begun != nil {
		entry.Detail = fmt.Sprintf("started %s for %s as %s on the operator's word, begun %s (pid %d); log %s", run.startedSaid(), story.ID, run.Agent, story.Begun.Said(), run.PID, run.Log)
	}
	switch {
	case story.AfterLimit:
		entry.Detail = fmt.Sprintf("started %s again for %s as %s on its own, its last agent having ended on the usage limit, which no longer holds %s; no automatic restart spent (pid %d); log %s", run.startedSaid(), story.ID, run.Agent, runBudgetKey(run), run.PID, run.Log)
	case story.AutoRestarts > 0:
		entry.Detail = fmt.Sprintf("started %s again for %s as %s on its own, automatic restart %d of %d, its last agent having ended in progress (pid %d); log %s", run.startedSaid(), story.ID, run.Agent, story.AutoRestarts, cfg.AutoRestarts, run.PID, run.Log)
	}
	if probe {
		entry.Detail += "; the probe of the budget state of " + gate.State.Provider
	}
	said := []any{"story", story.ID, "harness", run.Harness, "command", run.Command, "pid", run.PID}
	if unguarded != "" {
		entry.Detail += "; " + unguarded
		said = append(said, "roles", unguarded)
	}
	if l.record != nil {
		l.record(entry)
	}
	l.log("agent started", said...)
	appendAgentEvent(l.entry.Root, run, inbox.AgentStarted, startWhy(story, run, cfg.AutoRestarts), l.warn)
	l.await(cmd, out, run.PID, func(code int) {
		ended := *run
		ended.Ended, ended.Exit = l.now().UTC().Format(time.RFC3339), &code
		l.endRun(&ended, &code)
		l.log("agent ended", "story", story.ID, "pid", run.PID, "exit", code, "outcome", ended.Outcome)
		l.measure(story.ID)
	})
	return true
}

// recordedActs are acts, the steps the error of a failed start of story's
// agent carries, as its run records them. The run is read long after, when
// the story may have moved from ready to in progress, so Start its agent,
// which agent.start takes only before that, is recorded as Restart the
// agent, which takes a story whose start failed in both. A commit's, asked
// for in review where neither is taken, is left out: the operator asks for
// it again with the commit's own button (nextActs).
func recordedActs(story string, acts []actions.Action, commit bool) []actions.Action {
	start := actions.StartAgent(story).Method
	var out []actions.Action
	for _, a := range acts {
		if a.Method == start {
			if commit {
				continue
			}
			a = actions.RestartAgent(story)
		}
		out = append(out, a)
	}
	return out
}

// startFailed records run, a story's agent's, as a start that failed with
// err, ended at ended, journals and logs it, and appends its failed agent
// event: as start refuses one, and as a start held for its image job fails
// (S-0751). It records the operator's steps err carries on the run, as
// recordedActs puts them (S-1072), commit being whether the start was to
// commit what the worktree holds, and keeps err for StartNow's refusal
// (keepFailure).
func (l *launcher) startFailed(run *AgentRun, err error, ended string, commit bool) {
	run.Error, run.Ended, run.Outcome, run.Why = err.Error(), ended, OutcomeFailed, "could not be started: "+err.Error()
	run.Actions = nil
	if acts := errorActs(err); len(acts) > 0 {
		run.Actions = recordedActs(run.Story, acts, commit)
	}
	l.keepFailure(run, err)
	l.told(run)
	what := run.Command
	if what == "" {
		what = "an agent"
	}
	if l.record != nil {
		l.record(hostapi.Entry{At: ended, Action: hostapi.ActionAgent, Method: "serve.agent", Project: l.entry.Key, Root: l.entry.Root, By: "flai serve",
			Outcome: "failed", Detail: fmt.Sprintf("%s for %s could not be started: %s", what, run.Story, run.Error)})
	}
	l.log("agent could not be started", "story", run.Story, "harness", run.Harness, "err", run.Error)
	appendAgentEvent(l.entry.Root, run, inbox.AgentFailed, run.Why, l.warn)
}

// failedKey is what failedStarts keeps the error of run's start by: its
// story, or, for a strategic agent's run, its agent's name.
func failedKey(run *AgentRun) string {
	if run.Story != "" {
		return run.Story
	}
	return run.Agent
}

// keepFailure keeps err, why run could not be started, for the refusal of
// whoever asked for the start.
func (l *launcher) keepFailure(run *AgentRun, err error) {
	if l.failedStarts == nil {
		l.failedStarts = map[string]error{}
	}
	l.failedStarts[failedKey(run)] = err
}

// notStarted is the refusal of a strategic agent's start that failed, run
// being what it recorded: run's words, with the operator's steps the start's
// error carried, its actions and its step kept to a shell (I-0562).
func (l *launcher) notStarted(run *AgentRun) error {
	failed, err := l.failedStarts[failedKey(run)], errors.New(run.Why)
	if acts := errorActs(failed); len(acts) > 0 {
		err = withActions(err, acts...)
	}
	return actions.WithShellStep(err, actions.ShellStepOf(failed))
}

// errorActs are the actions of the first error in err's chain that has them.
func errorActs(err error) []actions.Action {
	var carried interface{ Actions() []actions.Action }
	if errors.As(err, &carried) {
		return carried.Actions()
	}
	return nil
}

// startWait is what a held start waits for (holdFor): its image job
// (*imageWait, S-0751) or the project's HTTP MCP server (*mcpWait, I-0476).
// A start's caller matches one with errors.As on a startWait, and holds the
// start on it.
type startWait interface {
	error
	// Done is closed once the wait is over, whether or not what it waits
	// for came.
	Done() <-chan struct{}
	// passed reports whether what it waits for came: the image job passed,
	// or the server runs.
	passed() bool
	// begin starts, as the hold begins, what closes Done besides flai
	// serve's own work: nothing for an image job, which its runner ends.
	begin(ctx context.Context, l *launcher)
	// mark records run, held by l, as waiting for it, with why.
	mark(run *AgentRun, l *launcher)
	// waitedOn names what it waits for, as a sentence says it.
	waitedOn() string
	// heldSaid is the line logged as the hold begins.
	heldSaid() string
	// said is the fields a line logged of the hold names it by.
	said() []any
	// after has l's start, made again once the wait is over, go on from its
	// end, asking for no second wait, until undo.
	after(l *launcher) (undo func())
}

// Done is closed once the image job has ended.
func (w *imageWait) Done() <-chan struct{} { return w.job.Done() }

// passed reports whether the image job passed.
func (w *imageWait) passed() bool { return imageJobEnded(w.job) == nil }

// begin starts nothing: the image job's runner ends the job.
func (w *imageWait) begin(context.Context, *launcher) {}

// mark records run as waiting for its agent image, with the job's id.
func (w *imageWait) mark(run *AgentRun, _ *launcher) {
	run.ImageJob, run.ImageHeld, run.Why = w.job.ID(), true, "waiting for its agent image: "+w.Error()
}

// waitedOn is the image job, by its id.
func (w *imageWait) waitedOn() string { return "the image job " + w.job.ID() }

// heldSaid is the line logged as a start's hold for its image job begins.
func (w *imageWait) heldSaid() string { return "agent start waits for its image job" }

// said is the job's id, the image, and the job's log.
func (w *imageWait) said() []any {
	return []any{"job_id", w.job.ID(), "image", w.image, "log", w.job.Log()}
}

// after has the start made again go on from the job's end (containerAllowed).
func (w *imageWait) after(l *launcher) func() {
	l.imageAfter = w.job
	return func() { l.imageAfter = nil }
}

// Done is closed once the server runs, the wait's bound has passed, or flai
// serve has stopped.
func (w *mcpWait) Done() <-chan struct{} { return w.done }

// passed reports whether the server runs now.
func (w *mcpWait) passed() bool {
	_, up := mcpServerAt(w.cache, w.now())
	return up
}

// begin looks for the server every l.mcpPoll until it runs, l.mcpBound has
// passed, or ctx has ended.
func (w *mcpWait) begin(ctx context.Context, l *launcher) { w.watch(ctx, l.mcpPoll, l.mcpBound) }

// mark records run as waiting for the server, saying how long it waits.
func (w *mcpWait) mark(run *AgentRun, l *launcher) {
	run.MCPHeld = true
	run.Why = fmt.Sprintf("waiting for the project's HTTP MCP server, which harness %s reaches flai through, to come up, as flai host starts it after it starts flai serve: the start goes on once it runs, and fails if it is not running within %s", w.harness, l.mcpBound)
}

// waitedOn is the project's HTTP MCP server.
func (w *mcpWait) waitedOn() string { return "the project's HTTP MCP server" }

// heldSaid is the line logged as a start's hold for the server begins.
func (w *mcpWait) heldSaid() string { return "agent start waits for the project's HTTP MCP server" }

// said is the harness that reaches flai through the server.
func (w *mcpWait) said() []any { return []any{"harness", w.harness, "waits_for", "mcp"} }

// after has the start made again ask for no second wait: mcpEnv refuses it
// with the wait's words when the server is still not running.
func (w *mcpWait) after(l *launcher) func() {
	l.mcpAfter = true
	return func() { l.mcpAfter = false }
}

// startHold is a start held for its wait (holdFor), a story's or a strategic
// agent's: its run as recorded while held, the wait, again, which makes the
// same start again once the wait is over, with the wait's end for it to go on
// from (startWait.after), and reports whether the budget state held it then,
// and whether that hold has been logged.
type startHold struct {
	run        AgentRun
	wait       startWait
	again      func(ctx context.Context) (budgetHeld bool)
	budgetSaid bool
}

// heldRuns are the runs held for their waits in this process, by heldKey:
// the runs settleOrphans leaves alone.
var heldRuns sync.Map

// heldKey is the key of run, of the project at root, in heldRuns.
func heldKey(root string, run *AgentRun) string {
	return root + "\x00" + run.slot() + "\x00" + run.Started
}

// heldHere reports whether run, of the project at root, is held for its wait
// by a start in this process.
func heldHere(root string, run *AgentRun) bool {
	_, ok := heldRuns.Load(heldKey(root, run))
	return ok
}

// slot is what r is the newest run of, as AgentState.of finds it: a defined
// role's on its item, its conversation's assistant's turn, the curator's, the
// orchestrator's, the analyzer's, its item's planner's, or its story's
// agent's.
func (r *AgentRun) slot() string {
	switch {
	case r.defined():
		return "role " + r.RoleName + " " + r.Item
	case r.assists():
		return "assistant " + r.Conversation
	case r.curates():
		return "curator"
	case r.orchestrates():
		return "orchestrator"
	case r.analyzes():
		return "analyzer"
	case r.Item != "":
		return "planner " + r.Item
	}
	return "story " + r.Story
}

// holdFor holds the start of run, which w says waits for its image job
// (ADR-0295 §5, S-0751) or for the project's HTTP MCP server (I-0476), a
// story's agent's or a strategic agent's: it records run where its kind's
// runs are recorded as waiting, ImageHeld with the job's id or MCPHeld, and
// when the wait is over makes the start again with again, off the look or
// the schedule that made it, so that neither it nor any other project waits
// for it (goOnHeld). A start for what a start this launcher holds is for
// already, and still waits for, such as the orchestrator's or a planner's
// asked again while it waits, records nothing: the held start goes on for
// both.
func (l *launcher) holdFor(ctx context.Context, run *AgentRun, w startWait, again func(context.Context) bool) {
	l.holdsMu.Lock()
	for _, h := range l.holds {
		if h.run.slot() == run.slot() && !waitOver(h.wait) {
			l.holdsMu.Unlock()
			return
		}
	}
	w.mark(run, l)
	heldRuns.Store(heldKey(l.entry.Root, run), true)
	l.holds = append(l.holds, &startHold{run: *run, wait: w, again: again})
	l.holdsMu.Unlock()
	l.told(run)
	l.log(w.heldSaid(), append(run.containerSaid(), w.said()...)...)
	w.begin(ctx, l)
	go func() {
		select {
		case <-w.Done():
		case <-ctx.Done():
		}
		l.goOnHeld(ctx)
	}()
}

// waitOver reports whether w is over: its start, made again, may wait anew,
// as one held for its image job may then wait for the server.
func waitOver(w startWait) bool {
	select {
	case <-w.Done():
		return true
	default:
		return false
	}
}

// storyAgain is how a story's start, held for w with its run, is made again
// (holdFor): as start makes it, unless what it waited for came and the story
// moved meanwhile, when the run fails, since the start was for the story as
// it stood; it reports whether the budget state held the start.
func (l *launcher) storyAgain(cfg AgentConfig, story readyStory, run *AgentRun, w startWait) func(context.Context) bool {
	status := storyStatus(l.entry.Root, story.ID)
	return func(ctx context.Context) bool {
		if now := storyStatus(l.entry.Root, story.ID); now != status && w.passed() {
			failed := *run
			failed.ImageHeld, failed.MCPHeld = false, false
			l.startFailed(&failed, fmt.Errorf("%s moved from %s to %s while its start waited for %s, so flai serve did not start its agent once the wait was over: it starts one as it would for any story in %s", story.ID, status, now, w.waitedOn(), now), l.now().UTC().Format(time.RFC3339), false)
			return false
		}
		l.start(ctx, cfg, story)
		_, held := l.holding[story.ID]
		delete(l.holding, story.ID)
		return held
	}
}

// goOnHeld goes on, under the launcher's lock, as a look starts agents,
// with the held starts whose waits are over (goOnDue).
func (l *launcher) goOnHeld(ctx context.Context) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.goOnDue(ctx)
}

// goOnDue goes on with each held start whose wait is over, in the order they
// were held, or with every one once ctx, flai serve's, has ended; one the
// budget state then holds stays held, and is made again at the next look.
// The launcher's lock is held.
func (l *launcher) goOnDue(ctx context.Context) {
	l.holdsMu.Lock()
	held := l.holds
	l.holdsMu.Unlock()
	var kept []*startHold
	for _, h := range held {
		due := ctx.Err() != nil || waitOver(h.wait)
		if !due || l.goOn(ctx, h) {
			kept = append(kept, h)
		}
	}
	l.holdsMu.Lock()
	l.holds = append(kept, l.holds[len(held):]...)
	l.holdsMu.Unlock()
}

// goOn makes h, a held start, again once its wait is over or ctx has ended,
// going on from the wait's end (startWait.after): a start held for its image
// job goes on when the job passed, its gate and checks made again, and fails
// with the job's cause, its failing step, and its log when the job failed,
// or with why when flai serve stopped first; one held for the project's HTTP
// MCP server goes on when it runs, and fails with why it is not running
// otherwise. It reports whether the budget state held it, so that it stays
// held. A run that another start or the operator's stop has replaced since is
// left as it is. The held run, once the start made again has replaced it, is
// kept among no past runs, since it never ran: put leaves it out in the write
// that records the start (keep, S-0795); a start that recorded nothing fails
// it, so that no run stays held with no start to go on.
func (l *launcher) goOn(ctx context.Context, h *startHold) (budgetHeld bool) {
	said := append(h.run.containerSaid(), h.wait.said()...)
	st := l.dir.AgentStates()[l.entry.Root]
	if cur := st.of(&h.run); !cur.same(&h.run) || !cur.startHeld() {
		heldRuns.Delete(heldKey(l.entry.Root, &h.run))
		l.log("held agent start dropped: its run was replaced or stopped", said...)
		return false
	}
	undo := h.wait.after(l)
	budgetHeld = h.again(ctx)
	undo()
	if budgetHeld {
		if !h.budgetSaid {
			h.budgetSaid = true
			l.log("held agent start waits for the budget state", said...)
		}
		return true
	}
	heldRuns.Delete(heldKey(l.entry.Root, &h.run))
	l.dir.updateAgent(l.entry.Root, func(s *AgentState) {
		if cur := s.of(&h.run); cur.same(&h.run) && cur.startHeld() {
			failed := *cur
			failed.ImageHeld, failed.MCPHeld, failed.Ended, failed.Outcome = false, false, l.now().UTC().Format(time.RFC3339), OutcomeFailed
			failed.Error = fmt.Sprintf("flai serve did not make the start once its wait for %s ended", h.wait.waitedOn())
			failed.Why = "could not be started: " + failed.Error
			s.put(&failed)
		}
	})
	return false
}

// heldOrphan fails run, a run recorded as waiting for its image job or for
// the project's HTTP MCP server that no start in this process holds, as
// after flai serve was restarted while it waited (S-0751, I-0476): a story's
// as a start that failed, journalled, with Restart the agent as the operator's
// step (S-1072); a strategic agent's recorded so, with none, so that its role
// starts again at its next reason.
func (l *launcher) heldOrphan(run *AgentRun) {
	failed := *run
	failed.ImageHeld, failed.MCPHeld = false, false
	err := fmt.Errorf("its start waited for the image job %s, and the flai serve that held it stopped before it went on: start the agent again, which asks for another job if the images are still missing or stale", run.ImageJob)
	said := append(run.containerSaid(), "job_id", run.ImageJob)
	if run.mcpHeld() {
		err = errors.New("its start waited for the project's HTTP MCP server, which its harness reaches flai through, and the flai serve that held it stopped before it went on: start the agent again")
		said = append(run.containerSaid(), "waits_for", "mcp")
	}
	if run.Story != "" {
		err = actions.WithActions(fmt.Errorf("%w (Retry on %s's page restarts it)", err, run.Story), actions.RestartAgent(run.Story))
		l.startFailed(&failed, err, l.now().UTC().Format(time.RFC3339), false)
		return
	}
	failed.Error, failed.Ended, failed.Outcome, failed.Why = err.Error(), l.now().UTC().Format(time.RFC3339), OutcomeFailed, "could not be started: "+err.Error()
	l.told(&failed)
	l.warn("held agent start failed: the flai serve that held it stopped", said...)
}

// storyStatus is the status of story in the project at root, "" when it
// cannot be read.
func storyStatus(root, story string) string {
	repo, err := workitem.Open(root)
	if err != nil {
		return ""
	}
	it, err := repo.Get(story)
	if err != nil {
		return ""
	}
	return it.Status
}

// holdStart keeps story, whose agent's start the budget state b held, in
// holding (S-0534).
func (l *launcher) holdStart(story string, b Budget) {
	if l.holding == nil {
		l.holding = map[string]Budget{}
	}
	l.holding[story] = b
}

// sayHeld logs, in one line, the stories whose agent's start the budget
// state held at this look outside the ready column, resumed, sent back, or
// started again, and why, when they are not those the last look logged; the
// ready column's are said with its other waits (say).
func (l *launcher) sayHeld() {
	stories := slices.Sorted(maps.Keys(l.holding))
	var whys []string
	for _, id := range stories {
		if why := budgetHeldWhy(l.holding[id], l.now()); !slices.Contains(whys, why) {
			whys = append(whys, why)
		}
	}
	said := strings.Join(stories, ", ")
	if said != "" && said != l.heldSaid {
		l.log("agents not started: the budget state holds them", "stories", said, "why", strings.Join(whys, "; "))
	}
	l.heldSaid = said
}

// startWhy is why story's agent, run, was started, for its started agent
// event (S-0532): the start's reason in a short form of the words its
// journal entry, or the agent's prompt, gives it, the one that wins in the
// journal winning here; limit is how many automatic restarts in a row the
// project allows.
func startWhy(story readyStory, run *AgentRun, limit int) string {
	last := func(why string) string {
		if story.Restart == "" {
			return why
		}
		return why + ": its last agent " + story.Restart
	}
	switch {
	case story.AfterLimit:
		return last("flai serve started it again on its own once the usage limit no longer held it, spending no automatic restart")
	case story.AutoRestarts > 0:
		return last(fmt.Sprintf("flai serve started it again on its own, automatic restart %d of %d", story.AutoRestarts, limit))
	case story.Begun != nil:
		return "the operator started it here, begun " + story.Begun.Said()
	case story.Started && len(story.Past) > 0:
		return "the operator started it, past " + strings.Join(story.Past, "; ")
	case story.Commit != "":
		return "the operator started it to commit what its worktree holds"
	case run.SentBack != "" || story.SentBack != nil:
		how := "in a new session"
		if story.Resume != nil {
			how = "in its session"
		}
		return fmt.Sprintf("started again %s, %s on %s", how, sentBackSaid(story.SentBack), sentBackOn(run, story.SentBack))
	case strings.HasPrefix(run.Answered, "MS-"):
		return "started again in its session, for a message on " + run.Answered
	case run.Answered != "":
		return "started again in its session, " + run.Answered + " answered"
	case story.Restart != "":
		return last("the operator restarted it")
	case story.Started:
		return "the operator started it"
	}
	return "it entered ready"
}

// startedSaid is what a run's journal start entry says it started: its
// program and harness, such as claude (claude-code), and on the container
// harness the image and the container it recorded too, such as docker
// (container, image flai-agent-sf-claude-code:local, container
// flai-agent-S-0001-<session>), so the journal names the image a run used
// once --rm has removed its container (I-0274). The mounts stay in
// agents.json alone.
func (r *AgentRun) startedSaid() string {
	if r.Image == "" && r.Container == "" {
		return fmt.Sprintf("%s (%s)", r.Command, r.Harness)
	}
	return fmt.Sprintf("%s (%s, image %s, container %s)", r.Command, r.Harness, r.Image, r.Container)
}

// startOf is what adapter starts for req, the run of the harness name, with
// the provider the harness carries put in req and recorded on run (provide),
// and the variables that carry the provider's key into the child (ADR-0369
// § 2), an agent that names a retired provider refused before anything else
// (refuseRetiredProvider), with the
// project's HTTP MCP server's URL and the run's credential when the adapter
// asks for them, the credential's hash recorded on run (mcpEnv, S-0506,
// ADR-0348), an *mcpWait while that server is not running yet in flai
// serve's run, which the start holds on (holdFor, I-0476), and its refusal
// outside that run or once the start's wait for it is over, the URL's host
// the container's own name for the host
// when the container harness's network is not the host's (S-0508), and the
// container's image the project's layer when its manifest names one
// (containerImageHost, S-0510), but for a strategic agent, which runs on the
// harness image (ADR-0295 §6), the host's deny_protected for the
// harness given to the adapter, which writes its deny rules (ADR-0260), and
// the harness's outside folders put in req (ADR-0289): every
// start, a story's agent's and a strategic agent's, builds its command here.
// On the container harness it readies the host for the start too, a story's
// and a strategic agent's alike (S-0508, S-0509): containerAllowed before
// the adapter is asked, which asks for the image job a missing or stale image
// needs (S-0751), containerReachable once the MCP server's URL and
// addresses are known, refusing a server that listens on no address a native
// engine's bridge reaches (S-0619, I-0254, S-0732), and containerReady once
// the adapter has taken the start.
// The keys and the credential go to spawnWith's env and nowhere else, not run, a log
// line, the journal, or an error, so that a secret flai serve holds reaches
// the child alone. A refusal is the start's
// failure, as an adapter's refusal is.
func (l *launcher) startOf(cfg AgentConfig, run *AgentRun, adapter harness.Adapter, name string, req harness.Request) (harness.Start, []string, error) {
	// A strategic agent's container runs the harness image alone, never the
	// project's layer (ADR-0295 §6).
	strategic := req.Story == ""
	if err := l.refuseRetiredProvider(cfg, name, req.Story, req.Agent); err != nil {
		return harness.Start{}, nil, err
	}
	if name == harness.Container {
		if err := l.containerAllowed(cfg, run, req.Agent, strategic); err != nil {
			return harness.Start{}, nil, err
		}
		// The adapter reads a story's worktree's git to mount it (ADR-0246),
		// so the worktree is opened before it is asked.
		if req.Story != "" {
			if err := l.containerWorktree(req.Story); err != nil {
				return harness.Start{}, nil, err
			}
		}
	}
	provide(cfg, run, name, &req)
	// The key the budget gate holds the start by: a story's agent's start has
	// passed its gate already, a strategic role's passes it after this
	// (spawnGatedWith).
	run.BudgetKey = budgetKeyOf(cfg, name)
	if err := l.builtinFile(&req); err != nil {
		return harness.Start{}, nil, err
	}
	host := cfg.host(name)
	host.DenyProtected = cfg.Lifts[name].DenyProtected
	if name == harness.Container {
		h, _, err := containerImageHost(l.entry.Root, cfg, innerOf(req.Agent), strategic)
		if err != nil {
			return harness.Start{}, nil, err
		}
		host = h
	}
	// The operator's outside folders for the harness the agent runs on go in
	// the request, which pilot hands the inner harness in a container too
	// (ADR-0289): on the container harness, its own entry's, the folders it
	// mounts.
	req.Outside = slices.Clone(host.Outside)
	spec, err := adapter.Start(req, host)
	if err != nil {
		run.OptionRefused = slices.ContainsFunc(adapter.Refuses(req.Agent, req.DisabledRoles), func(r harness.Refusal) bool { return r.Reason == err.Error() })
		return harness.Start{}, nil, err
	}
	if c := spec.Container; c != nil {
		// Recorded so that agents.json says what the run ran once --rm has
		// removed its container (I-0274).
		run.Image, run.Container, run.Mounts = c.Image, c.Name, c.Mounts
	}
	keys, err := providerKeys(req, spec, os.LookupEnv)
	if err != nil {
		return harness.Start{}, nil, err
	}
	// A start request that names the MCP URL's variable, an assistant's
	// turn's, reaches the HTTP server whatever its adapter (ADR-0373 § 5).
	mcp, listens, err := mcpEnv(adapter, name, l.entry.Root, run, l.now, req.MCPURLEnv != "")
	if w := (*mcpWait)(nil); errors.As(err, &w) && (l.mcpBound <= 0 || l.mcpAfter) {
		// outside flai serve's run, or made again once its wait for the
		// server was over: refused, as before I-0476, asking for no wait
		err = w.refusal()
	}
	if err != nil {
		return harness.Start{}, nil, err
	}
	if name == harness.Container {
		if len(mcp) > 0 {
			if err := l.containerReachable(cfg, mcp, listens, host.Network); err != nil {
				return harness.Start{}, nil, err
			}
		}
		mcp = containerMCP(mcp, host.Network)
		if err := l.containerReady(cfg, run, req); err != nil {
			return harness.Start{}, nil, err
		}
	}
	return spec, append(keys, mcp...), nil
}

// disabledRoles are the roles of the project's agent block that its
// manifest, read at the start, turns off with
// agent.roles.<role>.enabled false (ADR-0372 § 4), which a story's agent's
// session is denied; a story's own agent carries no enabled, so the
// project's block alone says. A manifest that cannot be read is warned of
// and turns none off: the look that came here read it a moment before.
func (l *launcher) disabledRoles() []string {
	m, err := manifest.Load(filepath.Join(l.entry.Root, manifest.File))
	if err != nil {
		l.warn("the project's manifest was not read for the roles it turns off; the agent starts with every role on", "err", err.Error())
		return nil
	}
	return disabledRoles(m.Agent)
}

// builtinFile gives the start of a built-in role, the planner, the
// orchestrator, the analyzer, the curator, or the merger, the role file it
// runs from:
// the project's under its design folder, else the baseline flai carries
// (roles.Builtin), so that its definition's prompt is the file's body with
// the project's additions below the marker (S-0419, ADR-0207 §4). Nothing for
// a story's agent or a role the project defines, which carries its own file.
// A manifest or a role file that cannot be read refuses the start.
func (l *launcher) builtinFile(req *harness.Request) error {
	if req.Story != "" || req.RoleFile != nil || req.Role == "" {
		return nil
	}
	m, err := manifest.Load(filepath.Join(l.entry.Root, manifest.File))
	if err != nil {
		return fmt.Errorf("read the project's %s for the design folder its role files are under: %w; mend it (flai check says what is wrong) and start the agent again", manifest.File, err)
	}
	design := m.Layout["design"]
	if design == "" {
		design = "design"
	}
	b, ok := roles.BaselineFor(design, req.Role)
	if !ok {
		return nil
	}
	f, _, err := roles.Builtin(l.entry.Root, design, b.Name)
	if err != nil {
		return err
	}
	req.Builtin = &f
	return nil
}

// provide puts the provider of the harness name's entry, as cfg holds it, in
// req, named by the harness's name, and records that name and the provider's
// non-secret values on run, which price the run as it started (ADR-0369 § 2,
// § 3). Nothing when the harness carries none: its adapter's own default
// stands.
func provide(cfg AgentConfig, run *AgentRun, name string, req *harness.Request) {
	p := cfg.host(name).Provider
	if p == nil {
		return
	}
	req.ProviderName, req.Provider = name, p
	run.Provider, run.KeyEnv, run.ProviderAPI, run.ProviderBaseURL, run.SpendKeyEnv = name, p.KeyEnv, p.API, p.BaseURL, p.SpendKeyEnv
}

// refuseRetiredProvider refuses the start of agent on the harness name, the
// agent of story, or a strategic agent's when story is empty, when agent
// names a provider, which ADR-0369 retires, so that nothing starts without
// the gateway it named (§ 4). The refusal names the command that sets the
// retired provider's values on the harness (manifest.HarnessAdvice), the
// host's entry for it with the project's manifest's api, base_url, and
// models laid over, as ADR-0129 resolved it, and how to remove the key: flai
// edit for a story's, with the manifest's default agent's where it names
// one too, and the manifest's agent keys that name it for a strategic
// agent's. A manifest that cannot be read leaves its values and keys out.
// Nil when agent names none, and the manifest is not read.
func (l *launcher) refuseRetiredProvider(cfg AgentConfig, name, story string, agent *manifest.Agent) error {
	if agent == nil || agent.Provider == "" {
		return nil
	}
	retired := cfg.RetiredProviders[agent.Provider]
	var keys []string
	if m, err := manifest.Load(filepath.Join(l.entry.Root, manifest.File)); err == nil {
		over := m.Providers[agent.Provider]
		if over.API != "" {
			retired.API = over.API
		}
		if over.BaseURL != "" {
			retired.BaseURL = over.BaseURL
		}
		if len(over.Models) > 0 {
			retired.Models = over.Models
		}
		for _, a := range m.AgentProviders() {
			if a.Provider == agent.Provider {
				keys = append(keys, a.Key)
			}
		}
	}
	remove := "remove provider from the agent that names it"
	switch {
	case story != "" && slices.Contains(keys, "agent"):
		remove = fmt.Sprintf("remove the key with flai edit %s --provider \"\" and provider from agent in %s", story, manifest.File)
	case story != "":
		remove = fmt.Sprintf("remove the key with flai edit %s --provider \"\"", story)
	case len(keys) > 0:
		remove = fmt.Sprintf("remove provider from %s in %s", strings.Join(keys, ", "), manifest.File)
	}
	return fmt.Errorf("the agent names provider %s, which ADR-0369 retires, so it is not started without the gateway it named: a harness carries its own provider now; set the gateway's values on the harness it runs on with %s, %s, and start the agent again", agent.Provider, manifest.HarnessAdvice(name, retired), remove)
}

// providerKeys are the variables that carry the key of req's provider, its
// harness's (ADR-0369), into
// the child: each of spec.EnvFrom, child=value, its value that of the
// variable of flai serve's own environment it names, as lookup reads it, in
// the order of the child's variables. It refuses a start whose provider's
// key_env, or a variable EnvFrom names, is unset or empty, naming the
// variable and the fix, never a value; setting the variable stays in a
// shell, so it carries the guide's reason and no action (B43, I-0562). A
// command adapter's child reads the key from the variable key_env names
// itself, so the variable is checked whatever the harness.
func providerKeys(req harness.Request, spec harness.Start, lookup func(string) (string, bool)) ([]string, error) {
	var vars []string
	if req.Provider != nil && req.Provider.KeyEnv != "" {
		vars = append(vars, req.Provider.KeyEnv)
	}
	children := slices.Sorted(maps.Keys(spec.EnvFrom))
	for _, child := range children {
		if v := spec.EnvFrom[child]; !slices.Contains(vars, v) {
			vars = append(vars, v)
		}
	}
	for _, v := range vars {
		if value, ok := lookup(v); !ok || value == "" {
			return nil, actions.WithShellStep(fmt.Errorf("the provider of harness %[1]s reads its key from %[2]s, which is unset or empty in flai serve's environment: set %[2]s in the environment flai host or flai serve runs in and start the agent again, or name the variable that holds the key in key_env on harness %[1]s's page under Harnesses", req.ProviderName, v), actions.ShellKey)
		}
	}
	keys := make([]string, 0, len(children))
	for _, child := range children {
		value, _ := lookup(spec.EnvFrom[child])
		keys = append(keys, child+"="+value)
	}
	return keys, nil
}

// sharedWith are the shares in force on which story is the held side, each
// with the conversation it was made on, for its agent's prompt (ADR-0134):
// kept in a conversation that reads as open, and in force as
// workitem.Holds.WithShares judges one. None when they cannot be read: the
// prompt then names no share, and the agent's first inbox still lists the
// conversation.
func sharedWith(root, story string) []harness.Share {
	repo, err := workitem.Open(root)
	if err != nil {
		return nil
	}
	cs, err := messages.For(repo, story)
	if err != nil {
		return nil
	}
	holds := repo.Holds(nil)
	var out []harness.Share
	for _, c := range cs {
		if closed, _ := c.Closed(repo); closed {
			continue
		}
		for _, s := range c.Shares {
			if workitem.CanonicalID(s.Held) == story && holds.InForce(s) {
				out = append(out, harness.Share{Conversation: c.ID, Holder: workitem.CanonicalID(s.Holder), Paths: s.Paths, Split: s.Split})
			}
		}
	}
	return out
}

// openLog opens the log of a run for subject, a story or a strategic
// agent's kind, a built-in's or a defined role's, started at: beside the
// others in serve/agents, named for the project's key, the subject, and the
// time, which Dir.AgentLogs and Dir.ActivityLogs read by. A story's runs
// append to the log of the second they started in. A strategic agent's runs,
// whose logs only the time tells apart, each get a log of their own
// (S-0208): named for the first second from their start that no other run's
// log is, within a minute.
func (l *launcher) openLog(subject string, at time.Time) (*os.File, error) {
	dir := filepath.Join(string(l.dir), "agents")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	name := func(t time.Time) string {
		return filepath.Join(dir, fmt.Sprintf("%s-%s-%s.log", l.entry.Key, subject, t.Format("20060102T150405Z")))
	}
	if workitem.TypeOfID(subject) == workitem.Story {
		return os.OpenFile(name(at), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	}
	for i := 0; ; i++ {
		f, err := os.OpenFile(name(at.Add(time.Duration(i)*time.Second)), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if !errors.Is(err, os.ErrExist) || i == 59 {
			return f, err
		}
	}
}

// spawnWith starts argv as run's process, in the project's directory, its
// output in the log openLog opens for subject, and its environment flai
// serve's without the host's address, token, and config, the providers'
// spend keys, and the forges' tokens, with FLAI_AGENT,
// the session started at, FLAI_STARTED_BY, and env. It sets run's command,
// log, PID, and process start, and has the launcher wait for it unless it
// hands its agents over. It records nothing: the caller does, as started or
// as failed with the error. env may carry a provider's key (startOf), so it
// goes into the child's environment and nowhere else: not the log, run, or
// an error. stdin is written to the child's standard input, then closed: the
// container harness's start request for pilot (S-0508). With no stdin the
// child's standard input is the null device.
func (l *launcher) spawnWith(ctx context.Context, run *AgentRun, argv []string, subject string, at time.Time, env []string, stdin []byte) (*exec.Cmd, *os.File, error) {
	run.Command = filepath.Base(argv[0])
	out, err := l.openLog(subject, at)
	if err != nil {
		return nil, nil, err
	}
	run.Log = out.Name()
	// It outlives the look that started it and flai serve itself: a session
	// at work is not ended because its starter is restarted.
	cmd := exec.CommandContext(context.WithoutCancel(ctx), argv[0], argv[1:]...)
	cmd.Dir = l.entry.Root
	cmd.Stdout, cmd.Stderr = out, out
	cmd.Env = append(l.withoutForgeTokens(l.withoutSpendKeys(agentEnv(os.Environ()))), "FLAI_AGENT="+run.Agent, "FLAI_SESSION="+at.Format("20060102T150405"), "FLAI_STARTED_BY=flai-serve")
	cmd.Env = append(cmd.Env, env...)
	Detach(cmd)
	var feed *os.File
	if len(stdin) > 0 {
		r, w, err := os.Pipe()
		if err != nil {
			_ = out.Close()
			return nil, nil, fmt.Errorf("a pipe for the start request on the agent's standard input: %w", err)
		}
		cmd.Stdin, feed = r, w
		defer func() { _ = r.Close() }() // the child holds its own copy once started
	}
	if err := cmd.Start(); err != nil {
		_ = out.Close()
		if feed != nil {
			_ = feed.Close()
		}
		var ee *exec.Error
		if errors.As(err, &ee) {
			err = fmt.Errorf("%s: %w", ee.Name, ee.Err)
		}
		return nil, nil, err
	}
	if feed != nil {
		if err := writeStdin(feed, stdin); err != nil {
			// a child without its whole request cannot start the agent
			_ = KillGroup(cmd.Process.Pid)
			_ = cmd.Wait()
			_ = out.Close()
			return nil, nil, fmt.Errorf("write the start request to %s's standard input: %w", run.Command, err)
		}
	}
	run.PID = cmd.Process.Pid
	run.Start = Started(run.PID)
	if !l.handOver {
		l.waiting[run.PID] = true
	}
	return cmd, out, nil
}

// stdinWait bounds the write of a start request to a child's standard
// input: a request fits the pipe's buffer, so only a child that never reads
// a larger one would hold the write.
const stdinWait = 10 * time.Second

// writeStdin writes data to w, the write end of a child's standard input,
// within stdinWait, and closes it, so that the child reads to its end. A
// look, and a start on the operator's word that exits once the agent runs,
// never wait on the child longer than that.
func writeStdin(w *os.File, data []byte) error {
	defer func() { _ = w.Close() }()
	// a pipe that takes no deadline, as on Windows, is written without one
	_ = w.SetWriteDeadline(time.Now().Add(stdinWait))
	_, err := w.Write(data)
	return err
}

// await waits in the background for the process spawnWith started, has end
// record how it ended from its exit code, and has the launcher look again;
// a launcher that hands its agents over records nothing and leaves the run
// for the serving flai to settle once it is gone, but still reaps the
// process in the background, so that a parent that outlives it, as flai mcp
// over stdio does, keeps no zombie the serving flai would count as running
// (I-0299).
func (l *launcher) await(cmd *exec.Cmd, out *os.File, pid int, end func(code int)) {
	if l.handOver {
		_ = out.Close()
		go func() { _ = cmd.Wait() }()
		return
	}
	go func() {
		err := cmd.Wait()
		_ = out.Close()
		code := 0
		var xe *exec.ExitError
		if errors.As(err, &xe) {
			code = xe.ExitCode()
		} else if err != nil {
			code = -1
		}
		end(code)
		l.mu.Lock()
		delete(l.waiting, pid)
		l.mu.Unlock()
		select {
		case l.again <- struct{}{}:
		default:
		}
	}()
}

// sentBackOn is what run, the agent of a story sent back, is started on, as
// its journal entry and its started agent event say it: the thread, or the
// record of the job that could not open one (SentBack.Job, ADR-0432).
func sentBackOn(run *AgentRun, b *harness.SentBack) string {
	if b != nil && b.Job != "" {
		return "the record of job " + b.Job + ", which could not open its thread"
	}
	return run.SentBack
}

// sentBackSaid is who sent a story back from review, as its journal entry and
// its started agent event say it: flai, or whoever sent it back by hand
// (I-0397); for a story flai kept where it waits, with its rebase's stop
// left for its agent (SentBack.Stays), that instead (ADR-0401 §3); for one
// flai sent back on the operator's reply on a thread, the state it waited in
// and whose reply (SentBack.RepliedIn, S-1061); for one in progress flai
// did not send back, started on a reply on a thread on it, whose reply
// (SentBack.Replied, ADR-0407 § 3).
func sentBackSaid(b *harness.SentBack) string {
	if b != nil && b.Replied {
		if b.Reply == "" {
			return "for a reply"
		}
		if b.Reply == threads.Delegate {
			return "for the delegate's decision"
		}
		return "for " + b.Reply + "'s reply"
	}
	if b != nil && b.ByHand != "" {
		return b.ByHand + " having sent it back from review by hand"
	}
	if b != nil && b.Stays != "" {
		return "its rebase having stopped on conflicts it settles with the story kept in " + b.Stays + " (ADR-0401 §3)"
	}
	if b != nil && b.RepliedIn != "" {
		return "flai having sent it back from " + b.RepliedIn + " on " + b.Replier() + "'s reply"
	}
	if b != nil && b.State != "" {
		return "flai having sent it back from " + b.State
	}
	return "flai having sent it back from review"
}
