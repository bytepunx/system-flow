// Model Context Protocol (ADR-0020). Files stay the record: every tool reads
// and writes the same files, through the same code, as the flai CLI. The
// server is for agents, so it never accepts a story; that is the operator's.
package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bytepunx/system-flow/flai/internal/agreement"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/config"
	ctxpack "github.com/bytepunx/system-flow/flai/internal/context"
	"github.com/bytepunx/system-flow/flai/internal/conventions"
	"github.com/bytepunx/system-flow/flai/internal/digest"
	"github.com/bytepunx/system-flow/flai/internal/docedit"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/forge"
	"github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/itemedit"
	"github.com/bytepunx/system-flow/flai/internal/kluster"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/messages"
	"github.com/bytepunx/system-flow/flai/internal/perf"
	"github.com/bytepunx/system-flow/flai/internal/search"
	"github.com/bytepunx/system-flow/flai/internal/sendback"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Options configure the server.
type Options struct {
	// Repo is the project served. Leave it nil and set Folder to serve every
	// system-flow project in a folder and below it instead (S-0101).
	Repo    *workitem.Repo
	Folder  string
	Agent   string           // the caller's identity on thread entries and transitions
	Version string           // flai version, reported to clients
	Now     func() time.Time // default time.Now
	Poll    time.Duration    // wait_for_events polling interval, default 250ms
	MaxWait time.Duration    // upper bound for one wait_for_events or wait_for_work call, default LongestWait
	// After arms the deadline of a held wait_for_events or wait_for_work
	// call; default time.After.
	After func(time.Duration) <-chan time.Time
	// Heartbeat is how often a held wait sends a progress notification to a
	// call that carries a progress token; default a minute.
	Heartbeat time.Duration
	// Runner runs git to ask what is accepted and not yet published
	// (ADR-0067), and whether a story's worktree is committed before it goes
	// to review (S-0140). Without one the server says nothing about the
	// first and skips the second.
	Runner execx.Runner
	// Closing, when closed, ends every held wait_for_events as if its time had
	// passed, so a server over HTTP can stop without cutting agents off
	// (S-0076). The SDK does not tie a session's call to its HTTP request.
	Closing <-chan struct{}
	// Rescan is how often a folder is looked through again for projects;
	// 5 seconds when zero.
	Rescan time.Duration
	// Logger receives one "request answered" event per request, at info
	// when it took Slow or longer (perf.Slow() when zero), at debug
	// otherwise (S-0152); nil logs nothing.
	Logger *slog.Logger
	Slow   time.Duration
	// Agents starts or restarts a story's agent on the host for the tools
	// agent_start and agent_restart (S-0177); without it they say how to on
	// the host.
	Agents AgentStart
	// Plans starts the planner for an epic or a story on the host for the
	// tool plan (S-0208); without it the tool says how to on the host.
	Plans PlanStart
	// Analyses starts the analyzer for the project on the host for the tool
	// analyze (S-0223); without it the tool says how to on the host.
	Analyses AnalyzeStart
	// Curations starts the curator for the project on the host for the tool
	// curate (S-0431); without it the tool says how to on the host.
	Curations CurateStart
	// Roles starts a role the project defines on the host for the tool
	// role_run (S-0417); without it the tool says how to on the host.
	Roles RoleStart
	// Activities logs a strategic agent's activity for the tool activity_log
	// (S-0206); without it the tool says it cannot.
	Activities ActivityLog
	// AutoApprove, called at every permission_prompt request with the
	// project's root, lets it allow a write under .claude/ in an in-progress
	// story's worktree without asking the operator on a thread when it
	// returns true (S-0257); nil asks every time.
	AutoApprove AutoApprove
	// HostAction reads whether a host action is on for a project, for
	// item_move's warning of what a story's kluster namespace shows at its
	// head as the story goes to review (ADR-0292 §6); nil reads every action
	// as off, and item_move then says nothing of the namespace.
	HostAction HostAction
	// ServedAgent, when set, narrows AutoApprove to the callers it returns
	// true for, given the project's root, the caller's name, and the story
	// whose worktree the write is in: the server over HTTP sets it, which
	// every holder of its token shares and where a name is only a claim
	// (ADR-0243); nil, as over stdio, leaves AutoApprove as it is.
	ServedAgent ServedAgent
	// Publish publishes as publish.run does, under the push host action, for
	// the orchestrator's tool release_publish (S-0222), which the operator's
	// assistant calls too (S-0974); without it the tool
	// says it cannot.
	Publish *hostapi.Publisher
	// Accept runs flai accept --by orchestrator on the host, with the host's
	// configuration, for the orchestrator's tool accept (ADR-0278); without
	// it the tool says it cannot.
	Accept *hostapi.Accepter
	// RelativePaths reports whether story_start links a new worktree with
	// relative paths, as flai stream open does (S-0274); nil links an
	// ordinary one.
	RelativePaths func() bool
	// Installed is the path of the flai binary this server was started from,
	// which task_done runs to close a task when this server's flai is
	// outdated and that one has caught up (ADR-0160); empty when none is
	// known.
	Installed string
	// PermissionHold is the longest permission_prompt holds a write for the
	// operator's answer (ADR-0215): StdioPermissionHold when zero, as flai mcp
	// serves over stdio, and HTTPPermissionHold over HTTP; below zero it
	// refuses at once, naming the thread.
	PermissionHold time.Duration
	// Budgets reads the host's budget state, beside its configuration, at
	// every inbox (S-0534); nil, as a test or a server with no host has it,
	// reads none.
	Budgets BudgetRead
	// MergerCan says whether the merger can run for the project whose main
	// checkout is root, and why not: while it can, task_done's sync hands a
	// stop on conflicts it cannot settle to the merger (ADR-0400). nil, as a
	// test or a server with no host has it, leaves every stop to the agent.
	MergerCan func(root string) (bool, string)
	// HostConfig reads the host's configuration, by which item_new and
	// item_edit judge a story's agent before they write it (ADR-0417 § 2),
	// and whether it could be read. nil, as a test or a server with no host
	// has it, judges none.
	HostConfig func() (config.Config, bool)
	// PermissionPoll is how often a held permission_prompt reads its thread
	// for the operator's answer; a second when zero.
	PermissionPoll time.Duration
	// FlaiExecutable is the flai binary subproject_edit runs; the running
	// flai when empty.
	FlaiExecutable string
	// SubprojectEnv is added, as KEY=value entries after the process's own,
	// to the environment of the flai subproject_edit runs, such as
	// FLAI_CONFIG; nil adds none.
	SubprojectEnv []string
	// Releases is where the tool versions reads the published releases; nil
	// reads FLAI_RELEASES_API and the token from GITHUB_TOKEN, GH_TOKEN, or gh.
	Releases *Releases
	// CloseOutWait is how long the tool verify waits for flai serve to take
	// and answer its request; zero is closeout's defaults.
	CloseOutWait closeout.Wait
	// Serves says whether flai serve runs on this host for the project whose
	// main checkout is root, and its PID, which the tool verify asks when
	// flai serve did not take its request in time. nil, as a test or a server
	// with no host has it, cannot tell, and the tool says it is not running.
	Serves func(root string) (pid int, ok bool)
	// KlusterWait is how long the tools kluster_deploy, kluster_checks, and
	// kluster_teardown wait for flai serve to take and answer their request,
	// and how often they read the job's state while wait_seconds runs; zero
	// is kluster's defaults.
	KlusterWait kluster.Wait
	// Story is the story a story's agent's session works, as flai serve sets
	// FLAI_STORY; "" outside one (S-0272).
	Story string
	// Role is the caller's role, such as guard.RoleOrchestrate, as flai serve
	// sets FLAI_ROLE (S-0219); the server over HTTP, a child of flai host, is
	// given it for the orchestrator's run flai serve records (ADR-0278).
	Role string
	// Judge, when set, decides on each tool call before the tool runs
	// (ADR-0413): the server over HTTP sets it for a caller a run's credential
	// names. nil, as over stdio, for the project token's caller, and for a
	// folder, judges none.
	Judge Judge
	// Session is the caller's session, as FLAI_SESSION says it.
	Session string
	// Reasons are the reasons flai serve started the caller's run for, as
	// FLAI_REASONS says them (ADR-0209 §4); "" for none.
	Reasons string
	// StartedBy is who started the caller's session, as FLAI_STARTED_BY says
	// it: guard.StartedByServe when flai serve did.
	StartedBy string
	// noSchemaCache builds the server without schemaCache, for the tests that
	// compare its tools' schemas with a cached server's.
	noSchemaCache bool
}

// schemaCache is shared by every MCP server this process builds: a tool's
// input and output schemas come from its Go types alone, so each is
// reflected and resolved once per process, not once per server (S-0721).
var schemaCache = mcp.NewSchemaCache()

// schemas is the schema cache opt builds its server with: schemaCache, or
// none for a test that asks for none.
func (opt Options) schemas() *mcp.SchemaCache {
	if opt.noSchemaCache {
		return nil
	}
	return schemaCache
}

// SessionEnv is the session flai serve sets in an agent's environment, which
// flai mcp gives the server through Options (I-0234).
type SessionEnv struct {
	Story, Role, Session, Reasons, StartedBy string
}

// SessionFromEnv reads the session from the process environment: FLAI_STORY,
// FLAI_ROLE, FLAI_SESSION, FLAI_REASONS, and FLAI_STARTED_BY.
func SessionFromEnv() SessionEnv {
	return SessionEnv{
		Story:     strings.TrimSpace(os.Getenv("FLAI_STORY")),
		Role:      os.Getenv("FLAI_ROLE"),
		Session:   os.Getenv("FLAI_SESSION"),
		Reasons:   os.Getenv(harness.ReasonsEnv),
		StartedBy: os.Getenv(guard.StartedByEnv),
	}
}

// WithSession is opt with the session's fields set from e.
func (opt Options) WithSession(e SessionEnv) Options {
	opt.Story, opt.Role, opt.Session, opt.Reasons, opt.StartedBy = e.Story, e.Role, e.Session, e.Reasons, e.StartedBy
	return opt
}

// BudgetRead is the host's budget state, one entry per provider whose state
// is set (S-0534, ADR-0209 §5), sorted by provider: none when the host has
// none, or its state cannot be read. It only reads.
type BudgetRead func() []inbox.Budget

// budgetInstructions tells an agent what the inbox's budget asks of it
// (S-0534, ADR-0209 §5).
const budgetInstructions = "When inbox carries budget for your provider, the host is out of budget on it until its until, the reset time: do not retry, or start work that calls the model in a loop; write your narrative's Current state and Next steps with stream_state, if you work a story, and end the session, and flai serve starts you again once the limit resets."

type server struct {
	repo   *workitem.Repo
	key    string // the manifest's key, else the folder's name
	agent  string
	role   string // the caller's role, as Options.Role says it (S-0219)
	served bool   // flai serve started the caller's session, which never changes the shared paths (ADR-0096)
	// who started the caller's session, as Options.StartedBy says, which
	// thread_decide asks for beside the role (ADR-0433 §5)
	startedBy string
	// flai serve started the caller's run for reasons, as Options.Reasons says,
	// which are done once it holds wait_for_events (ADR-0209 §4)
	reasons bool
	// the story a story's agent's session works, as Options.Story says it; ""
	// outside one, and then wait_for_events never tells the agent to end (S-0272)
	story string
	// the caller's session, as Options.Session says it, which task_done's log
	// entry carries as flai task done's does
	session string
	now     func() time.Time
	poll    time.Duration
	maxWait time.Duration
	after   func(time.Duration) <-chan time.Time
	beat    time.Duration
	runner  execx.Runner
	closing <-chan struct{}
	agents  AgentStart
	plans   PlanStart // starts the planner (S-0208)
	// analyses starts the analyzer (S-0223)
	analyses AnalyzeStart
	// curations starts the curator (S-0431)
	curations CurateStart
	// roles starts a role the project defines (S-0417)
	roles RoleStart
	// activities logs a strategic agent's activity (S-0206)
	activities ActivityLog
	version    string // the running flai's, compared with the project's newest flai tag (S-0181)
	// autoApprove lets permission_prompt allow without asking (S-0257)
	autoApprove AutoApprove
	// hostAction reads the host actions item_move's kluster warning needs
	// (ADR-0292 §6); nil reads them as off
	hostAction HostAction
	// servedAgent narrows autoApprove to the agents flai serve started
	// (ADR-0243); nil narrows nothing
	servedAgent ServedAgent
	publish     *hostapi.Publisher // publishes for release_publish (S-0222)
	accepter    *hostapi.Accepter  // accepts for the orchestrator's accept (ADR-0278)
	// relativePaths says whether story_start links a new worktree with
	// relative paths (S-0274)
	relativePaths func() bool
	logger        *slog.Logger // nil logs nothing
	// installed is the flai binary this server was started from, which
	// task_done closes with while this one is outdated (ADR-0160)
	installed string
	// permissionHold bounds permission_prompt's wait for an answer (ADR-0215)
	permissionHold time.Duration
	// budgets reads the host's budget state for the inbox (S-0534)
	budgets BudgetRead
	// mergerCan is Options' MergerCan
	mergerCan func(root string) (bool, string)
	// hostConfig is Options' HostConfig
	hostConfig func() (config.Config, bool)
	// permPoll, flaiExe, subprojectEnv, releases, closeOutWait, and
	// klusterWait are Options' PermissionPoll, FlaiExecutable,
	// SubprojectEnv, Releases, CloseOutWait, and KlusterWait
	permPoll      time.Duration
	flaiExe       string
	subprojectEnv []string
	releases      *Releases
	closeOutWait  closeout.Wait
	klusterWait   kluster.Wait
	// serves is Options' Serves
	serves func(root string) (pid int, ok bool)

	// when wait_for_work last answered: a thread written to since then wakes it
	workMu    sync.Mutex
	workSince time.Time
}

// newServer is the server for one project, with the defaults filled in.
func newServer(opt Options, repo *workitem.Repo) *server {
	s := &server{repo: repo, agent: opt.Agent, now: opt.Now, poll: opt.Poll, maxWait: opt.MaxWait, after: opt.After, beat: opt.Heartbeat, runner: opt.Runner, closing: opt.Closing, agents: opt.Agents, plans: opt.Plans, analyses: opt.Analyses, curations: opt.Curations, roles: opt.Roles, activities: opt.Activities, version: opt.Version, autoApprove: opt.AutoApprove, hostAction: opt.HostAction, servedAgent: opt.ServedAgent, publish: opt.Publish, accepter: opt.Accept, relativePaths: opt.RelativePaths, logger: opt.Logger, installed: opt.Installed, permissionHold: permissionHoldOf(opt), budgets: opt.Budgets, permPoll: opt.PermissionPoll, flaiExe: opt.FlaiExecutable, subprojectEnv: opt.SubprojectEnv, releases: opt.Releases, closeOutWait: opt.CloseOutWait, serves: opt.Serves, klusterWait: opt.KlusterWait, mergerCan: opt.MergerCan, hostConfig: opt.HostConfig}
	if repo.Git == nil {
		repo.Git = opt.Runner // item_move asks git whether a story's worktree is committed (S-0140)
	}
	if repo.Trial == nil {
		repo.Trial = trialJudge(repo, opt.Runner) // an overlap holds only when a trial merge conflicts (ADR-0230)
	}
	if s.agent == "" {
		s.agent = "agent"
	}
	// flai serve sets the orchestrator's role in its session, which flai mcp
	// passes on: the orchestrator's writes are held to its criteria (S-0219).
	// Over HTTP the server is told it for the orchestrator's run (ADR-0278).
	s.role = opt.Role
	// flai serve starts a story's agent with FLAI_STORY, and starts it again
	// when the question it ended on is answered (S-0272)
	s.story = strings.TrimSpace(opt.Story)
	s.startedBy = opt.StartedBy
	s.served = servedSession(s.role, s.story, s.startedBy)
	s.reasons = strings.TrimSpace(opt.Reasons) != ""
	s.session = opt.Session
	if s.now == nil {
		s.now = time.Now
	}
	if s.poll <= 0 {
		s.poll = 250 * time.Millisecond
	}
	if s.maxWait <= 0 {
		s.maxWait = LongestWait
	}
	if s.after == nil {
		s.after = time.After
	}
	if s.beat <= 0 {
		s.beat = heartbeat
	}
	s.key = repo.Manifest.Key
	if s.key == "" {
		s.key = filepath.Base(projectRoot(repo))
	}
	return s
}

// projectRoot is the main checkout's root, where wip lives.
func projectRoot(repo *workitem.Repo) string {
	if repo.MainRoot != "" {
		return repo.MainRoot
	}
	return repo.Root
}

// eventKindsDescription names, in the server's instructions and in inbox's
// and wait_for_events's descriptions, the kinds flai serve and flai accept
// log and the thread kind the inbox derives from the thread files, with their
// fields, and the trigger conditions a role file puts on them (ADR-0211,
// ADR-0304).
const eventKindsDescription = "A change of kind planned means a planner's run on id wrote the items to names; of kind ready-empty, that the count of ready stories not held on after, to, fell below the in-progress room, with fields room (the in-progress limit less the stories in progress) and limit; of kind release-due, that accepting the story id changed what flai release --evaluate answers, with fields before and after; of kind agent, that the run of an agent flai serve runs came to to: started, ended (on its own, its work done or waiting for an answer), failed (it could not be started, or ended without its work done), or stopped (by the operator), id and title being the item the run is on, a story for a story's agent and the item planned for a planner, or, for a run on no item (the orchestrator's, the analyzer's, the curator's, or a project role's), the role's name with type role, by the agent, and fields role (the run's kind: story, plan, orchestrate, analyze, curate, or a project role's name) and why (in the serve journal's words: the exit, the usage-limit refusal and its reset time, the operator's stop, or the auto-restart count); it lets you see an agent start, fail, stop, or restart without reading the serve journal, nothing is owed on it, and you are not told of your own runs. flai serve and flai accept log these four, and a story's agent may let them pass. A change of kind thread means a thread now awaits you, or, in the orchestrator's role, the operator: id and title are the thread's, to says whom (you or operator), by wrote its newest entry, cause is its story or path, and fields hold awaits (your agent name, or operator) and on (the item or path it is anchored to); read it with thread_get and answer it with thread_reply. A role file's trigger names these but agent, and moved, as events; the condition to, written {to: <state>}, qualifies moved with the state the item moved to, any state the workflow has, and to-review and to-backlog are its aliases (ADR-0304); draft-changed qualifies edited, and awaits-orchestrator and awaits-delegate thread (ADR-0211, ADR-0433). A change of kind verified means the close-out of story id that its agent asked flai serve for ended as a job, or was answered from the verify record (ADR-0229): to is its verdict, and fields hold job (empty when answered from the record), commit, verdict (passed, stopped, failed, or interrupted), stopped_at, duration, and recorded (true when it came from the record and nothing ran); only the story's own agent and readers with no story of their own get it; read the result with flai verify S-nnnn --last."

// New builds the MCP server with its tools and resources: for one project,
// or, with Options.Folder and no Repo, for every project in a folder (S-0101).
func New(opt Options) *mcp.Server {
	if opt.Repo == nil {
		return newFolderServer(opt)
	}
	s := newServer(opt, opt.Repo)
	one := single{s}
	srv := mcp.NewServer(&mcp.Implementation{Name: "flai", Title: "system-flow repository", Version: opt.Version}, &mcp.ServerOptions{
		SchemaCache:  opt.schemas(),
		Instructions: "This server is the agent's view of a system-flow repository. Call inbox at the start of every turn or session and before moving a story to review: it lists threads awaiting you, those you take part in or on your own story (ADR-0181), and in the orchestrator's role those awaiting the operator too, the stories ready to pull in pull order, and what others changed since you last looked (at most 50 changes, the newest; changes_omitted counts older ones that are not reported again; your first look covers the last 24 hours of stories and epics only, so use board and item_get for how things stand). Stories are yours to pull without being told. Whenever you have no story of your own in progress, call wait_for_work and do what it answers: pull the story it names with story_start, which moves it to in-progress, opens its narrative, branch, and worktree, primes it, and answers your inbox in one call (if story_start says the story is in progress already, another agent pulled it first: call wait_for_work again), answer the threads it names, or go back to your own story. It answers as soon as a story is ready, the in-progress limit leaves room, and review is under its limit, and waits otherwise; when it times out, call it again, so that an idle agent is always waiting for the next story rather than stopping. An agent that ends its turn instead calls inbox when it starts again, and nothing in between is lost; wait_for_events reports every change, for an agent that wants the changes themselves. A story's agent that flai serve started, whose story has a question of its own open to the designer or a conversation awaiting another story's reply, no message it owes a reply, and no task in progress, gets end and why from wait_for_events at once instead of a wait: write the narrative's Current state and Next steps with stream_state and end the session, and flai serve starts it again when the question is answered, the reply comes, or a new message to its story comes. The orchestrator flai serve starts for reasons gets end with why reasons done at once: end the session. Reply to threads with thread_reply and ask the designer questions with thread_open. " + primeInstructions + " " + taskDoneInstructions + " Commit everything in a story's worktree before you move it to review: item_move refuses a story whose worktree has uncommitted changes, because the operator cannot accept it. Stories are accepted by the operator only: item_move refuses to move a story or epic to done. A change of kind edited means someone changed an item's own words with flai edit or from the dashboard, and to names what (title, nature, tags, topics, touches, after, agent, parent, draft, cost_of_delay, forecast, waivers, evidence, goal, criteria, notes, body): if it is your story, read it again with item_get before you go on, because its criteria or its title may no longer be what you are working to. A change that says an epic moved following a story means that story's move took its epic along: nothing to do. A change that says an item was cancelled with a parent means the parent was cancelled and took it along: if it is your story or one of its tasks, stop work on it, log that in the narrative, and leave its branch and worktree alone. A change of kind overlapped means a story was accepted (cause) and changed paths (to) that an open story claims: if it is your story, run flai stream sync on it and the tests before you go on. " + overlapInstructions + " " + eventKindsDescription + " Publishing is the operator's: accepted work reaches the remote only when it is published (git fetch, then flai release --pending, or the board's Publish), and you publish only when the operator asks (ADR-0067); inbox's unpublished lists what is accepted and not yet published, for that. When inbox reports flai_outdated, the flai serving you is older than the newest flai release in the project's history and may lack rules the project relies on: tell the designer, who upgrades the host with the command it names, and go on. " + budgetInstructions,
	})
	srv.AddReceivingMiddleware(timing(opt.Logger, nil, opt.Slow), followFlow(one), judged(opt.Judge))
	mcp.AddTool(srv, &mcp.Tool{Name: "inbox", Description: inboxDescription}, route(one, (*server).inbox))
	addProjectTools(srv, one)
	mcp.AddTool(srv, &mcp.Tool{Name: "wait_for_events", Description: "Return what others changed since this agent last looked, at once when there is something already, otherwise block until a thread, work item, narrative, or conversation changes or the timeout passes: " + waitBound(eventsWait, s.maxWait) + ". Hold it when idle, as an orchestrator run by hand does between decisions, or to react within a second to the designer's answer on a thread awaiting them. " + messageEventDescription + " " + eventKindsDescription + " For a story's agent that flai serve started, it answers at once with end true and why, after any events already behind the cursor, when the story has a question of the agent's own open to the designer or a conversation awaiting the other story's reply, no conversation awaiting its own reply, and no task in progress: the agent then writes its narrative's Current state and Next steps with stream_state and ends, and flai serve starts it again when the question is answered, the reply comes, or a new message to its story comes. For the orchestrator flai serve started for reasons, it answers at once with end true and why reasons done, after any events already behind the cursor, and the orchestrator ends the session; otherwise it holds as above. It does not see a sub-agent finish: a story's agent waits for one by launching it with the Agent tool's run_in_background set to false, which returns the sub-agent's result as the tool's result, and flai guard refuses a story's agent this call while a sub-agent of its session runs and no thread on its story is open. At most 50 events, newest kept; events_omitted counts the rest."}, s.waitForEvents)
	mcp.AddTool(srv, &mcp.Tool{Name: "wait_for_work", Description: "What to do when you have nothing to work on (S-0097). Answers at once when there is something: reason resume with your own story still in progress; thread with threads awaiting you, awaiting 'you' as inbox says, never one awaiting the operator or another, written to since it last answered; pull with the first ready story that is neither held nor blocked when the in-progress limit leaves room for it and review is under its limit (a story whose touches overlap a story in progress where a trial merge of that story's branch at its base conflicts or cannot run, or that names in after a story not yet done, is held (ADR-0230): it keeps its place and is offered once clear, as a blocked one is once unblocked) (pull it with story_start, which moves it to in-progress, opens its narrative, branch, and worktree, primes it, and answers your inbox in one call; if story_start says it is in progress already, another agent pulled it first: call wait_for_work again). Otherwise it waits until one of those is true, however long it takes, up to " + waitBound(workWait, s.maxWait) + "; timed_out then says whether it is waiting for room (a story is ready, the in-progress limit is full), for review (a story is ready, review is full: no story is pulled until the operator accepts or sends one back), for a held or blocked story to be clear (held: every ready story is held or blocked, and ready says which), or for a story to be ready: call it again. Move your story to review first: while one of yours is in progress, it answers resume."}, s.waitForWork)
	for _, key := range []string{"design", "docs"} {
		srv.AddResourceTemplate(&mcp.ResourceTemplate{
			Name:        key,
			Description: "Markdown documents under the repository's " + key + " folder",
			MIMEType:    "text/markdown",
			URITemplate: "flai://" + key + "/{+path}",
		}, s.readResource)
	}
	return srv
}

// followFlow reads, before each tool call, the workflow file of the project
// the call names again when it changed since it was last read, and refuses
// the call with the file's finding while flai cannot run it (ADR-0307 §3).
// A call that names no project one of p's can be picked for, one that spans
// every project in a folder, has each project's file read again and is
// refused by none: each project's own calls are.
func followFlow(p projects) mcp.Middleware {
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			params, ok := req.GetParams().(*mcp.CallToolParamsRaw)
			if !ok || params == nil {
				return next(ctx, method, req)
			}
			var named struct {
				Project string `json:"project"`
			}
			// arguments that are not an object name no project; the tool refuses them itself
			_ = json.Unmarshal(params.Arguments, &named)
			s, err := p.pick(named.Project)
			if err != nil {
				for _, each := range p.all() {
					_ = each.repo.ReloadFlow() // kept as FlowErr, which the project's own calls are refused with
				}
				return next(ctx, method, req)
			}
			if err := s.repo.ReloadFlow(); err != nil {
				return flowRefused(s, params.Name, err), nil
			}
			return next(ctx, method, req)
		}
	}
}

// flowRefused is the tool error that refuses tool on s's project while its
// workflow file cannot be run: the finding, its path, line, and code, and
// what to do.
func flowRefused(s *server, tool string, err error) *mcp.CallToolResult {
	text := fmt.Sprintf("%s is refused: flai cannot run the workflow file of the project %s (%s), and runs no tool on it until the file is fixed (ADR-0307): %v. The next call reads the file again; flai check lists every finding", tool, s.key, projectRoot(s.repo), err)
	return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: text}}}
}

// ---- threads ----

// ThreadSummary is a thread without its entries.
type ThreadSummary = inbox.ThreadSummary

// ThreadDetail is a thread with its entries. An entry of flai's own carries
// its actions, the steps it offers the operator (ADR-0402 § 2), beside its
// text, which a story's agent acts on and which holds no flai-actions block.
type ThreadDetail struct {
	ThreadSummary
	Participants []string        `json:"participants"`
	EntryList    []threads.Entry `json:"entry_list"`
	// WaiverAsk is what the thread asks the operator to waive (ADR-0408).
	WaiverAsk *threads.WaiverAsk `json:"waiver_ask,omitempty" jsonschema:"the acceptance criteria the thread asks the operator to waive, as its story has them now: each one's number (0 when reworded or removed since), words, whether it is ticked, and its waiver under waived; unsettled numbers those neither ticked nor waived, and needs_reason is whether resolving the thread needs a reason for them; absent on a thread that asks for no waiver"`
	// NeedsCredential is whether the thread is marked as one whose question
	// needs a credential, by its opener or the delegate (ADR-0433 § 6).
	NeedsCredential bool `json:"needs_credential,omitempty" jsonschema:"whether the thread is marked, by its opener or by the delegate, as one whose question needs a credential, which only the operator answers (ADR-0433)"`
	// Left is the delegate's leave that stands on the thread (ADR-0433 § 6).
	Left *threads.Entry `json:"left,omitempty" jsonschema:"the entry by which the delegate left the thread to the operator, its reason under leave: a credential, the delegate itself, or a class that is off; absent when it did not, or once that no longer stands (ADR-0433)"`
	// WaitingAct is the decision whose act waits for the operator
	// (ADR-0433 § 7).
	WaitingAct *threads.Entry `json:"waiting_act,omitempty" jsonschema:"the delegate's decision that names an act only the operator can carry out, under decision.act, while it waits for them: the thread answers nobody until they write on it or resolve it (ADR-0433)"`
	// AcceptanceAsk is the request for an acceptance it makes (ADR-0433 §7).
	AcceptanceAsk *agreement.AcceptanceAsk `json:"acceptance_ask,omitempty" jsonschema:"the orchestrator's request for the acceptance of a story that changes a protected path, and what became of it, in state: undecided; declined; stands, an agreement that holds for the head of the story's branch; fell, one that no longer does; off, when the delegate or its class is turned off; ended, when the story is done or cancelled; or unknown, with why in error. by, at, commit, and files are the agreement's, why says why none stands, and over names the files it fell over. Absent on a thread that makes no such request"`
}

// summary is th as r sees it, as inbox.Summarize says; r is s.reader(),
// resolved once for a list of threads, since it may ask git for the branch.
func (s *server) summary(r inbox.Reader, th *threads.Thread) ThreadSummary {
	return inbox.Summarize(s.repo, r, th)
}

// reader is this agent as a thread's reader: its name and its own story, as
// the message tools resolve it (ADR-0181).
func (s *server) reader() inbox.Reader {
	return inbox.Reader{Agent: s.agent, Own: s.recordingStory("")}
}

func (s *server) detail(th *threads.Thread) ThreadDetail {
	return ThreadDetail{ThreadSummary: s.summary(s.reader(), th), Participants: th.Participants, EntryList: th.Entries(), WaiverAsk: th.WaiverAsk(s.repo), NeedsCredential: th.NeedsCredential(s.repo), Left: th.Left(s.repo), WaitingAct: th.WaitingAct(s.repo), AcceptanceAsk: s.acceptanceAsk(th)}
}

// InboxIn filters the inbox.
type InboxIn struct {
	Project string `json:"project,omitempty" jsonschema:"the project, by key or folder: needed only when the server serves more than one"`
	Story   string `json:"story,omitempty" jsonschema:"only threads on this story and its tasks"`
	All     bool   `json:"all,omitempty" jsonschema:"include the threads awaiting the operator or another too, 'operator' and 'other'; the orchestrator's role lists the 'operator' ones without it"`
}

// InboxOut is the agent's inbox.
type InboxOut = inbox.Inbox

func (s *server) inbox(ctx context.Context, _ *mcp.CallToolRequest, in InboxIn) (*mcp.CallToolResult, InboxOut, error) {
	out, err := s.readInbox(ctx, in, s.budgets)
	if err != nil {
		return nil, InboxOut{}, err
	}
	return nil, out, nil
}

// readInbox is the agent's inbox in this project, with the host's budget
// state that budgets reads; a nil budgets leaves it out, as a folder's
// server, which answers it once for every project, has it (S-0534).
func (s *server) readInbox(ctx context.Context, in InboxIn, budgets BudgetRead) (InboxOut, error) {
	// messages are the open conversations of this session's own story, as
	// the message tools resolve it (S-0331), and its threads await the agent;
	// the orchestrator's role lists those awaiting the operator (ADR-0181)
	return inbox.Read(ctx, inbox.Options{Repo: s.repo, Agent: s.agent, Story: in.Story, All: in.All, Operator: s.orchestrator(), Own: s.recordingStory(""), Now: s.now, Runner: s.runner, Version: s.version, Budget: budgets})
}

func (s *server) boardView(ctx context.Context, all bool) (workitem.BoardView, error) {
	items, err := s.listItems(ctx)
	if err != nil {
		return workitem.BoardView{}, err
	}
	return s.boardViewOf(ctx, items, all)
}

// listItems lists every item, archive included: a done story stays visible
// until it is published (S-0087), which NewBoardView decides from
// PendingIDs, not from the list.
func (s *server) listItems(ctx context.Context) ([]*workitem.Item, error) {
	defer perf.Track(ctx, "repo.list")()
	return s.repo.List(true)
}

// boardViewOf is the board of items listed with listItems.
func (s *server) boardViewOf(ctx context.Context, items []*workitem.Item, all bool) (workitem.BoardView, error) {
	return inbox.Board(ctx, s.repo, s.runner, s.now, items, all)
}

// BoardIn selects what the board shows.
type BoardIn struct {
	Project string `json:"project,omitempty" jsonschema:"the project, by key or folder: needed only when the server serves more than one"`
	All     bool   `json:"all,omitempty" jsonschema:"include epics and tasks"`
}

// board is the board with the merge queue beside it, as flai board --json
// gives it (S-0398).
func (s *server) board(ctx context.Context, _ *mcp.CallToolRequest, in BoardIn) (*mcp.CallToolResult, mergequeue.Board, error) {
	view, err := s.boardView(ctx, in.All)
	if err != nil {
		return nil, mergequeue.Board{}, err
	}
	if view.Breaches == nil {
		view.Breaches = []string{}
	}
	if view.Order == nil {
		view.Order = []string{}
	}
	return nil, mergequeue.OnBoard(ctx, execx.Timed(ctx, s.gitRunner()), s.repo, view, s.logger), nil
}

// ThreadIDIn names a thread.
type ThreadIDIn struct {
	Project string `json:"project,omitempty" jsonschema:"the project, by key or folder: needed only when the server serves more than one"`
	ID      string `json:"id" jsonschema:"thread ID such as TH-0001"`
}

func (s *server) threadGet(_ context.Context, _ *mcp.CallToolRequest, in ThreadIDIn) (*mcp.CallToolResult, ThreadDetail, error) {
	th, err := threads.Get(s.repo, in.ID)
	if err != nil {
		return nil, ThreadDetail{}, err
	}
	return nil, s.detail(th), nil
}

// ThreadOpenIn opens a thread.
type ThreadOpenIn struct {
	Project         string `json:"project,omitempty" jsonschema:"the project, by key or folder: needed only when the server serves more than one"`
	On              string `json:"on" jsonschema:"repository path or work item ID the thread is about"`
	Heading         string `json:"heading,omitempty" jsonschema:"a heading in the document; it must exist"`
	Title           string `json:"title"`
	Text            string `json:"text" jsonschema:"the first entry"`
	OperatorOnly    bool   `json:"operator_only,omitempty" jsonschema:"marks the thread for the operator alone (ADR-0345): its answer is an act only the operator can carry out, such as an operator's setting in system-flow.yaml, a settings page, or anything outside the repository, so flai serve never confirms a recommendation on it after orchestration.permissions.confirm_after; written as the paragraph For the operator alone: at the end of the first entry; leave it off for a question that asks for a decision an agent then carries out"`
	NeedsCredential bool   `json:"needs_credential,omitempty" jsonschema:"marks the thread as one whose question needs a credential (ADR-0433): a question needs a credential when answering it means giving, creating, renewing, revoking, or widening a key, a token, a password, or a login, and using one the project already has is no such question; only the operator answers it, and neither the delegate nor flai serve's timeout does; written as the paragraph Needs a credential: at the end of the first entry; say what is needed and where it is to be kept, never the credential itself; refused with ask_waiver"`
	AskWaiver       []int  `json:"ask_waiver,omitempty" jsonschema:"the numbers of the acceptance criteria, of the story on names, that the thread asks the operator to waive, as item_get's boxes count them from 1 (ADR-0408); marks the thread for the operator alone, so operator_only need not be given too; refused, opening nothing, when on is not a story or a number names no criterion, a ticked one, or one already waived"`

	AskAcceptance bool `json:"ask_acceptance,omitempty" jsonschema:"the orchestrator's alone: asks the delegate to agree to the acceptance of the story on names, which is in review and whose branch changes a protected path (ADR-0433); refused, opening nothing, while the delegate's host action, roles.delegate.permissions.protected_paths, or orchestration.permissions.accept_reviews is off"`
}

func (s *server) threadOpen(_ context.Context, _ *mcp.CallToolRequest, in ThreadOpenIn) (*mcp.CallToolResult, ThreadDetail, error) {
	open := func(opt threads.NewOptions) (*threads.Thread, error) { return threads.New(s.repo, opt) }
	if in.AskAcceptance {
		open = s.requestAcceptance
	}
	th, err := open(threads.NewOptions{Title: in.Title, On: in.On, Heading: in.Heading, Author: s.agent, Text: in.Text, Now: s.now(), OperatorOnly: in.OperatorOnly, NeedsCredential: in.NeedsCredential, AskWaiver: in.AskWaiver})
	if err != nil {
		return nil, ThreadDetail{}, err
	}
	return nil, s.detail(th), s.mirror(th)
}

// ThreadReplyIn replies to a thread.
type ThreadReplyIn struct {
	Project        string `json:"project,omitempty" jsonschema:"the project, by key or folder: needed only when the server serves more than one"`
	ID             string `json:"id"`
	Text           string `json:"text"`
	Recommendation bool   `json:"recommendation,omitempty" jsonschema:"the reply is a recommendation: the thread keeps its status and awaits the operator, who confirms it to make it the answer; refused on a resolved thread, on a thread you opened, and on a permission thread (Allow <tool> <path>?) unless it begins with allow or refuse"`
	OperatorOnly   bool   `json:"operator_only,omitempty" jsonschema:"marks a recommendation on money, a host change, or an act only the operator can carry out as the operator's alone, so flai serve never confirms it after orchestration.permissions.confirm_after (ADR-0206, ADR-0345); written as the paragraph For the operator alone: above the source line; needs recommendation"`
	Source         string `json:"source,omitempty" jsonschema:"what the reply rests on: a repository path, such as an ADR, a design document, a convention, or a digest entry (design/digest/D-nnnn-<slug>.md, the answer the operator gave last time), or <path>#<heading> for a heading in it; both must exist. Written as the entry's last line, Source: <path> § <heading>"`
}

// ThreadReplyOut is the thread a reply was added to, with the digest entry
// an operator's answer became (S-0433).
type ThreadReplyOut struct {
	ThreadDetail
	Digest *digest.AnswerEntry `json:"digest,omitempty" jsonschema:"the digest entry the operator's answer on a thread someone else opened was written to or updated in at once (S-0433): its id, its path, and action written or updated; or, when none could be, the warning saying why, the answer saved all the same; absent when the reply is no operator's answer"`
}

func (s *server) threadReply(ctx context.Context, _ *mcp.CallToolRequest, in ThreadReplyIn) (*mcp.CallToolResult, ThreadReplyOut, error) {
	source, err := threads.ParseSource(in.Source)
	if err != nil {
		return nil, ThreadReplyOut{}, err
	}
	marks := threads.Marks{Recommendation: in.Recommendation, OperatorOnly: in.OperatorOnly, Source: source}
	th, err := threads.ReplyWith(s.repo, in.ID, s.agent, in.Text, s.now(), marks)
	if err != nil {
		return nil, ThreadReplyOut{}, err
	}
	// the answer is saved: its digest entry is written before anything else
	// can fail the call, and its failure only warns (S-0433)
	entry := s.digestAnswer(th)
	if err := s.mirror(th); err != nil {
		return nil, ThreadReplyOut{}, err
	}
	if err := s.logReply(ctx, th, marks.Recommendation); err != nil {
		return nil, ThreadReplyOut{}, fmt.Errorf("the reply on %s is posted, but the orchestrator's decision log did not take it: %w; log it with activity_log", th.ID, err)
	}
	return nil, ThreadReplyOut{ThreadDetail: s.detail(th), Digest: entry}, nil
}

// digestAnswer writes the digest entry for th's newest entry when it is the
// operator's answer, as digest.OnAnswer says, and logs its warning when it
// wrote none; nil when the reply is no operator's answer.
func (s *server) digestAnswer(th *threads.Thread) *digest.AnswerEntry {
	entry := digest.OnAnswer(s.repo, s.runner, th)
	if entry != nil && entry.Warning != "" && s.logger != nil {
		s.logger.Warn("digest entry not written", "component", "mcp", "agent", s.agent, "thread", th.ID, "warning", entry.Warning)
	}
	return entry
}

// logReply records the orchestrator's reply in its decision log, its activity
// document (S-0218): the thread, whether the reply recommends or answers, and
// the source it cites, with the thread's story as its item, so that the log
// never depends on the orchestrator calling activity_log. Any other caller's
// reply, or a server that cannot log activities, logs nothing.
func (s *server) logReply(ctx context.Context, th *threads.Thread, recommendation bool) error {
	if !s.orchestrator() || s.activities == nil {
		return nil
	}
	summary := "Answered " + th.ID
	if recommendation {
		summary = "Recommended an answer on " + th.ID
	}
	entries := th.Entries()
	if src := entries[len(entries)-1].Source; src != nil {
		summary += ", citing " + src.Path
		if src.Heading != "" {
			summary += " § " + src.Heading
		}
	} else {
		summary += ", citing no source"
	}
	items := []string{}
	if story := threads.StoryOf(s.repo, th); story != "" {
		items = append(items, story)
	}
	_, err := s.activities(ctx, projectRoot(s.repo), workitem.ActivityOrchestrator, summary, items, s.agent)
	return err
}

// ThreadResolveIn resolves a thread.
type ThreadResolveIn struct {
	Project string `json:"project,omitempty" jsonschema:"the project, by key or folder: needed only when the server serves more than one"`
	ID      string `json:"id"`
	Reason  string `json:"reason,omitempty" jsonschema:"what settled it; needed on a thread that asks for a waiver while a criterion it names is neither ticked nor waived and nobody has answered since its opener last wrote"`
}

func (s *server) threadResolve(_ context.Context, _ *mcp.CallToolRequest, in ThreadResolveIn) (*mcp.CallToolResult, ThreadDetail, error) {
	th, err := threads.Resolve(s.repo, in.ID, s.agent, in.Reason, s.now())
	if err != nil {
		return nil, ThreadDetail{}, err
	}
	return nil, s.detail(th), s.mirror(th)
}

func (s *server) mirror(th *threads.Thread) error {
	if story := threads.StoryOf(s.repo, th); story != "" {
		return threads.MirrorNarrative(s.repo, story)
	}
	return nil
}

// ---- items ----

// ItemIDIn names a work item.
type ItemIDIn struct {
	Project string `json:"project,omitempty" jsonschema:"the project, by key or folder: needed only when the server serves more than one"`
	ID      string `json:"id" jsonschema:"work item ID in any zero padding, such as S-39 or S-0039"`
}

// ItemBrief is a child or owner listing.
type ItemBrief struct {
	ID      string   `json:"id"`
	Type    string   `json:"type"`
	Title   string   `json:"title"`
	Status  string   `json:"status"`
	Touches []string `json:"touches,omitempty"`
}

// ItemOut is a work item with its body and children.
type ItemOut struct {
	ItemBrief
	Nature      string                `json:"nature"`
	Parent      string                `json:"parent,omitempty"`
	Owner       string                `json:"owner,omitempty"`
	Tags        []string              `json:"tags"`
	Topics      []string              `json:"topics,omitempty" jsonschema:"a story's or epic's own: what it is about beyond the components it reaches"`
	After       []string              `json:"after,omitempty" jsonschema:"what it waits for until they are done: a story's, stories; a task's, tasks of its story"`
	Created     string                `json:"created"`
	Updated     string                `json:"updated"`
	Archived    bool                  `json:"archived"`
	Blocked     bool                  `json:"blocked"`
	Transitions []workitem.Transition `json:"transitions"`
	Path        string                `json:"path"`
	Body        string                `json:"body"`
	Children    []ItemBrief           `json:"children"`
	// Plan is a story's task plan, when it has tasks (S-0176).
	Plan *workitem.Plan `json:"plan,omitempty" jsonschema:"a story's tasks, when it has any: each task's state (ready, waiting, in-progress, done, cancelled), its after, and the tasks it waits for; and layers, the task IDs that can run at once, in the order they can run"`
	// Agent is a story's agent, and DefaultAgent the project's (S-0103).
	Agent        *manifest.Agent `json:"agent,omitempty"`
	DefaultAgent *manifest.Agent `json:"default_agent,omitempty"`
	// Draft, CostOfDelay, and Forecast are the item's planning data, and
	// Currency what its amounts are in (S-0199).
	Draft       bool                  `json:"draft,omitempty" jsonschema:"a story an agent wrote that the operator has not finalized: it cannot go to ready"`
	CostOfDelay *workitem.CostOfDelay `json:"cost_of_delay,omitempty" jsonschema:"what each week of waiting for the item costs: the inputs it is worked out from with who set them and when, and the value per week with who set it and when (ADR-0080)"`
	Forecast    *workitem.Forecast    `json:"forecast,omitempty" jsonschema:"a story's expected duration and delivery, what they rest on, and who set it and when"`
	Currency    string                `json:"currency,omitempty" jsonschema:"the currency of the cost of delay's amounts"`
	// Waivers and Evidence are why a story may go to review and be accepted
	// with criteria unticked, and what showed its ticked ones met (S-0969,
	// S-1064, ADR-0406). A waiver whose criterion was reworded no longer holds
	// and is left out (S-1074).
	Waivers  []workitem.Waiver   `json:"waivers,omitempty" jsonschema:"a story's criteria the operator waived, so that it goes to review and is accepted with them unticked: each one's criterion, by its words, the reason, and who waived it and when; the story's agent need not tick one, and one ticked since keeps its waiver here"`
	Evidence []workitem.Evidence `json:"evidence,omitempty" jsonschema:"what showed each of a story's ticked criteria met: each one's criterion, by its words, the commit, the files, and the test, or for a formula's instance the task, and who ticked it and when; a criterion the operator ticked has none"`
	// PullRequest is a story's pull request as flai serve last read it, and
	// PullRequestError why its kept state could not be read (ADR-0167).
	PullRequest      *forge.Status `json:"pull_request,omitempty" jsonschema:"a story's pull request under pull-request acceptance, as flai serve last read it from the forge: its number, url, head_sha, and read_at; checks, each required check's name, state (pending, passed, failed), url (its log), summary, and since; reviews, each review's author, state (approved, changes-requested, commented, dismissed, pending), url, body, and submitted_at; and sent_back, the failures flai sent the story back to in-progress for, each with its thread"`
	PullRequestError string        `json:"pull_request_error,omitempty" jsonschema:"why the story's kept pull request state could not be read, and what clears it"`
	// Kluster is what a story's kluster namespace shows at its branch's
	// head, read live, and KlusterError why it could not be read (ADR-0292
	// §3, §6).
	Kluster      *kluster.Evidence `json:"kluster,omitempty" jsonschema:"what a story's kluster namespace shows at its branch's head, while the kluster host action is on and the manifest's kluster: block names a deploy: its namespace and head; deploy, the last deploy, with its commit, outcome, failed_step, asked_by, started_at, ended_at, steps (each with its log), and head, how its commit stands to the head (at_head, why not), and passed_at_head; checks, the last checks run against it, with its commit, outcome, log, head, and passed_at_head; checks_on, whether the checks must pass too; passed, whether all that must pass at the head did; and commands, the CLI commands and MCP tools that deploy and check it"`
	KlusterError string            `json:"kluster_error,omitempty" jsonschema:"why what the story's kluster namespace shows could not be read"`
	// Hash is what item_edit takes to refuse a change made meanwhile.
	Hash string `json:"hash"`
}

func brief(it *workitem.Item) ItemBrief {
	return ItemBrief{ID: it.ID, Type: it.Type, Title: it.Title, Status: it.Status, Touches: it.Touches}
}

func (s *server) itemOut(ctx context.Context, it *workitem.Item) (ItemOut, error) {
	items, err := s.listItems(ctx)
	if err != nil {
		return ItemOut{}, err
	}
	data, err := os.ReadFile(it.Path)
	if err != nil {
		return ItemOut{}, err
	}
	out := ItemOut{Agent: it.Agent, DefaultAgent: s.repo.Manifest.Agent, Hash: docedit.Hash(string(data)), ItemBrief: brief(it), Nature: it.Nature, Parent: it.Parent, Owner: it.Owner, Tags: it.Tags, Topics: it.Topics, After: it.After, Created: it.Created, Updated: it.Updated, Archived: it.Archived, Transitions: it.Transitions, Path: s.rel(it.Path), Body: it.Body, Children: []ItemBrief{},
		Draft: it.Draft, CostOfDelay: it.CostOfDelay, Forecast: it.Forecast, Waivers: workitem.LiveWaivers(it.Waivers, it.Body), Evidence: it.Evidence}
	if it.CostOfDelay != nil {
		out.Currency = s.repo.Manifest.Planning.CurrencyCode()
	}
	for _, b := range it.Blocked {
		if b.Until == "" {
			out.Blocked = true
		}
	}
	if out.Tags == nil {
		out.Tags = []string{}
	}
	if out.Transitions == nil {
		out.Transitions = []workitem.Transition{}
	}
	children := workitem.Children(items, it.ID)
	for _, c := range children {
		out.Children = append(out.Children, brief(c))
	}
	if it.Type == workitem.Story {
		out.Plan = workitem.PlanOfIn(s.repo.Flow(), children, it.ID)
		out.PullRequest, out.PullRequestError = s.keptPullRequest(it.ID)
		out.Kluster, out.KlusterError = s.klusterEvidence(it.ID)
	}
	return out, nil
}

// klusterEvidence is what story's kluster namespace shows at its branch's
// head, read live as the move to review reads it, or nil while that does not
// apply, the project has no kluster: block, or the server has no git;
// evidence that cannot be read is why, so that the item is still served.
func (s *server) klusterEvidence(story string) (*kluster.Evidence, string) {
	if s.repo.Manifest.Kluster == nil || s.runner == nil {
		return nil, ""
	}
	e, err := reviewEvidence(s.runner, s.repo, story, s.hostAction)
	if err != nil {
		if s.logger != nil {
			s.logger.Warn("kluster evidence not read", "component", "mcp", "agent", s.agent, "item", story, "err", err.Error())
		}
		return nil, err.Error()
	}
	if !e.Applies {
		return nil, ""
	}
	return &e, ""
}

// keptPullRequest is story's pull request as flai serve last read it, without
// its events, or nil when it has not read one; a kept state that cannot be
// read is why, so that the item is still served. It never calls the forge.
func (s *server) keptPullRequest(story string) (*forge.Status, string) {
	st, ok, err := forge.ReadStatus(s.repo.CacheDir(), story)
	if err != nil {
		if s.logger != nil {
			s.logger.Warn("pull request status not read", "component", "mcp", "agent", s.agent, "item", story, "err", err.Error())
		}
		return nil, err.Error()
	}
	if !ok {
		return nil, ""
	}
	st.Events = nil
	return &st, ""
}

func (s *server) itemGet(ctx context.Context, _ *mcp.CallToolRequest, in ItemIDIn) (*mcp.CallToolResult, ItemOut, error) {
	done := perf.Track(ctx, "repo.get")
	it, err := s.repo.Get(in.ID)
	done()
	if err != nil {
		return nil, ItemOut{}, err
	}
	out, err := s.itemOut(ctx, it)
	return nil, out, err
}

// ItemMoveIn transitions an item.
type ItemMoveIn struct {
	Project string `json:"project,omitempty" jsonschema:"the project, by key or folder: needed only when the server serves more than one"`
	ID      string `json:"id"`
	To      string `json:"to" jsonschema:"one of backlog, ready, in-progress, review, done, cancelled"`
	Reason  string `json:"reason,omitempty" jsonschema:"required for cancelled and for review back to in-progress"`
}

// ItemMoveOut is the result of a transition.
type ItemMoveOut struct {
	ID       string   `json:"id"`
	Status   string   `json:"status"`
	Warnings []string `json:"warnings"`
	// Cancelled is what a move to cancelled took with it: everything that was open under the item.
	Cancelled []workitem.Cascaded `json:"cancelled,omitempty" jsonschema:"items cancelled with this one, each with the state it was in"`
	// ResolvedThreads are the threads a move to cancelled or a story's move
	// to review resolved.
	ResolvedThreads []string `json:"resolved_threads,omitempty" jsonschema:"a move to cancelled's: the threads open or answered on what it cancelled, resolved with it; a story's move to review's: the threads its agent opened on it that were answered, resolved with it (ADR-0403)"`
	// Followed is the epic that moved with this story (S-0200).
	Followed *workitem.Followed `json:"followed,omitempty" jsonschema:"the epic that moved with this story: the state it was in (from) and the state it reached (to)"`
}

func (s *server) itemMove(_ context.Context, _ *mcp.CallToolRequest, in ItemMoveIn) (*mcp.CallToolResult, ItemMoveOut, error) {
	it, err := s.repo.Get(in.ID)
	if err != nil {
		return nil, ItemMoveOut{}, err
	}
	wf := s.repo.Flow()
	accepts := acceptance(wf, it, in.To)
	if accepts && it.Type == workitem.Story && s.orchestrator() {
		// the orchestrator accepts through flai on the host, which checks what
		// an acceptance needs and records its evidence (ADR-0093, ADR-0278)
		return nil, ItemMoveOut{}, fmt.Errorf("%s is a story: moving it to done is acceptance, which item_move never makes; the orchestrator accepts a story with flai accept %s --by orchestrator --verified <commit> --evidence <file>, while orchestration.permissions.accept_reviews is on (ADR-0093), run on the host by the MCP tool accept with story, verified, and evidence (ADR-0278)", it.ID, it.ID)
	}
	if accepts {
		return nil, ItemMoveOut{}, fmt.Errorf("%s is %s: moving it to done is acceptance, which only the operator does (flai accept, or the dashboard); move it to review and say what is ready", it.ID, articled(it.Type))
	}
	if t, ok := wf.Find(it.Type, it.Status, in.To); ok && !cascadeOnly(t) {
		// the workflow's by says who makes the move (ADR-0301 §3); a move
		// only a cascade makes is workitem.Move's to refuse, in its words
		if err := t.Permits(workflow.Mover{Who: s.mover()}); err != nil {
			return nil, ItemMoveOut{}, fmt.Errorf("%s: %w", it.ID, err)
		}
	}
	commits := committedTo(wf, it.Type, in.To)
	if commits && s.orchestrator() {
		// the orchestrator promotes a candidate alone, while ready has room,
		// as flai move holds it (S-0219)
		if err := s.repo.Promotable(it); err != nil {
			return nil, ItemMoveOut{}, err
		}
	}
	if commits && it.Type == workitem.Story && it.Draft {
		return nil, ItemMoveOut{}, fmt.Errorf("%s is a draft: finalizing it, which lets it go to ready, is the operator's; say in a thread or your narrative that it is ready to be finalized", it.ID)
	}
	// finalize is false: a move finalizes no draft; the orchestrator
	// finalizes a complete one with item_edit (S-0219)
	// the kluster-verified rule reads the namespace, and the rebased rule
	// the story's branch, and the criteria-ticked rule the evidence of each
	// ticked criterion against its head, where the transition names them
	// (ADR-0312, S-1027, ADR-0404)
	k := NewReviewKluster(s.runner, s.repo, s.hostAction)
	// and the no-open-question rule the threads on the story, and a story's
	// move to review resolves the answered threads its agent opened and
	// flai's send backs (ADR-0403 §3, ADR-0410)
	now := s.now()
	checks := workitem.MoveChecks{Kluster: k.Check, Rebase: verify.RebaseCheck(s.runner, s.repo), Evidence: verify.EvidenceCheck(s.runner, s.repo), ResolveAnswered: ResolveAnsweredAtReview(s.repo, s.agent, now), OpenThreads: OpenThreadsAtReview(s.repo)}
	res, err := s.repo.TransitionChecked(it, in.To, s.agent, in.Reason, now, false, checks)
	if err != nil {
		return nil, ItemMoveOut{}, err
	}
	warnings := res.Warnings
	if warnings == nil {
		warnings = []string{}
	}
	resolved := res.ResolvedThreads
	if workitem.IsKind(wf, it.Status, workflow.KindCancelled) {
		cancelled, err := threads.ResolveCancelled(s.repo, it.ID, res.Cancelled, s.agent, now)
		if err != nil {
			return nil, ItemMoveOut{}, fmt.Errorf("%s is %s, but not every thread on what it cancelled is resolved: %w", it.ID, it.Status, err)
		}
		resolved = append(resolved, cancelled...)
	}
	return nil, ItemMoveOut{ID: it.ID, Status: it.Status, Warnings: warnings, Cancelled: res.Cancelled, ResolvedThreads: resolved, Followed: res.Followed}, nil
}

// ResolveAnsweredAtReview is the AnswerResolver flai move and item_move pass
// with a move: it resolves, by who makes the move, each thread
// sendback.AtReview lists, those the story's agent opened on it that are
// answered and flai's send backs' that do not await the operator, all or
// none, with a reason naming the answer or the send back and the move
// (ADR-0403 §3, ADR-0410 §2). A mirror of the narrative that fails after
// leaves the threads resolved and warns.
func ResolveAnsweredAtReview(repo *workitem.Repo, by string, now time.Time) workitem.AnswerResolver {
	return func(story *workitem.Item) (workitem.Resolution, error) {
		list, err := sendback.AtReview(repo, story)
		if err != nil {
			return workitem.Resolution{}, fmt.Errorf("list the answered threads its agent opened and flai's send backs on it, to resolve them with its move to review: %w; fix what it names and move it again", err)
		}
		if len(list) == 0 {
			return workitem.Resolution{}, nil
		}
		ids, undo, err := threads.ResolveAnswered(repo, list, by, fmt.Sprintf("resolved at %s's move to review", story.ID), now)
		if err != nil && undo == nil {
			return workitem.Resolution{}, err
		}
		done := workitem.Resolution{Threads: ids, Undo: undo}
		if err != nil {
			done.Warning = fmt.Sprintf("%s goes to %s with %s resolved, but %v; its narrative's ## Open questions lists them until a thread on %s is written again", story.ID, story.Status, strings.Join(ids, ", "), err, story.ID)
		}
		return done, nil
	}
}

// OpenThreadsAtReview is the ThreadCheck flai move and item_move pass with a
// move, for the no-open-question rule (ADR-0410 §1): each thread not resolved
// on the story, on one of its tasks, or on its narrative (threads.Unresolved),
// with whom it awaits as the story's agent's inbox says it (inbox.Summarize,
// ADR-0181, ADR-0407 §1), each marked AtReview that the move to review
// resolves itself, exactly sendback.AtReview's selection. A thread file that
// cannot be read is an error naming it.
func OpenThreadsAtReview(repo *workitem.Repo) workitem.ThreadCheck {
	return func(story *workitem.Item) ([]workitem.OpenThread, error) {
		list, err := threads.Unresolved(repo, story.ID)
		if err != nil || len(list) == 0 {
			return nil, err
		}
		at, err := sendback.AtReview(repo, story)
		if err != nil {
			return nil, err
		}
		resolves := map[string]bool{}
		for _, a := range at {
			resolves[a.Thread.ID] = true
		}
		agents := threads.StoryAgents(repo, story)
		out := make([]workitem.OpenThread, 0, len(list))
		for _, th := range list {
			out = append(out, workitem.OpenThread{ID: th.ID, Title: th.Title, Awaits: awaitsAtReview(repo, story, agents, th), AtReview: resolves[th.ID]})
		}
		return out, nil
	}
}

// awaitsAtReview is whom th, a thread on story, awaits, as the inbox of
// story's agent says it (inbox.Summarize), in the words the no-open-question
// rule says after "awaits", naming the agent agent-<ID> as flai serve names
// it. The inbox is read as whichever of agents, the names StoryAgents gives,
// or a sub-agent of the story's, wrote th's newest entry, so that an entry of
// the agent's own leaves th awaiting someone else. A thread its opener marked
// for the operator alone (ADR-0345), such as flai serve's job wait, and a send
// back that repeats an earlier one (sendback.IsRepeat, ADR-0410 §4), await
// the operator whoever wrote last, as their words say, though the agent's
// inbox lists them as its own.
func awaitsAtReview(repo *workitem.Repo, story *workitem.Item, agents []string, th *threads.Thread) string {
	name := "agent-" + story.ID
	reader := name
	if es := th.Entries(); len(es) > 0 {
		last := es[len(es)-1].Author
		if slices.Contains(agents, last) || slices.ContainsFunc(agents, func(a string) bool { return strings.HasPrefix(last, a+"-") }) {
			reader = last
		}
	}
	awaiting := inbox.Summarize(repo, inbox.Reader{Agent: reader, Own: story.ID}, th).Awaiting
	if awaiting == "you" && (th.OpenedForOperatorAlone() || sendback.IsRepeat(th)) {
		awaiting = "operator"
	}
	switch awaiting {
	case "you":
		return fmt.Sprintf("%s's agent (%s)", story.ID, name)
	case "operator":
		return "the operator"
	}
	return fmt.Sprintf("neither %s's agent nor the operator", story.ID)
}

// acceptance reports whether moving it to the state to names, or an alias
// of it names, is an acceptance in wf (ADR-0301 §3): the transition from its
// state gives the accept effect, or, when wf has none from its state there,
// a transition of its type into that state does. On the baseline, an epic's
// or a story's move to done.
func acceptance(wf workflow.Workflow, it *workitem.Item, to string) bool {
	if t, ok := wf.Find(it.Type, it.Status, to); ok {
		return t.HasEffect(workflow.EffectAccept)
	}
	st, ok := wf.State(to)
	if !ok {
		return false
	}
	for _, t := range wf.Transitions {
		if t.To == st.Name && t.Takes(it.Type) && t.HasEffect(workflow.EffectAccept) {
			return true
		}
	}
	return false
}

// committedTo reports whether the state to names, or an alias of it names, is
// the one an item of type typ commits to in wf, where its transition with the
// commit effect goes (ADR-0301 §3): ready on the baseline.
func committedTo(wf workflow.Workflow, typ, to string) bool {
	t, ok := wf.WithEffect(typ, workflow.EffectCommit)
	st, known := wf.State(to)
	return ok && known && st.Name == t.To
}

// cascadeOnly reports whether only a parent's cancellation makes t.
func cascadeOnly(t workflow.Transition) bool {
	return len(t.By) == 1 && t.By[0] == workflow.ByCascade
}

// mover is who the caller is to a transition's by (ADR-0301 §3): a strategic
// role when flai serve gave its session one, else a story's agent.
func (s *server) mover() string {
	if s.role != "" {
		return workflow.MoverRole
	}
	return workflow.MoverAgent
}

// HostAction reports whether a host action, such as hostapi.ActionKluster,
// is on for the project whose main checkout is root, in the host's
// configuration; an error says the configuration could not be read.
type HostAction func(action, root string) (bool, error)

// ReviewKluster answers the kluster-verified rule of one move flai move or
// item_move makes, where its transition names the rule (ADR-0312), from what
// the story's kluster namespace shows at its branch's head (ADR-0292 §6), in
// the words both say. The rule has nothing to judge, and says nothing, while
// the manifest has no kluster: block or no deploy in it, the kluster host
// action is off, kluster.agent_namespaces is 0, as no story's agent deploys
// before review then, or there is no git (ADR-0312 §5).
type ReviewKluster struct {
	git  execx.Runner
	repo *workitem.Repo
	on   HostAction
}

// NewReviewKluster is the ReviewKluster of a move in repo, reading the
// namespace's record with git and the host actions with on; a nil on reads
// them off. Use one per move.
func NewReviewKluster(git execx.Runner, repo *workitem.Repo, on HostAction) *ReviewKluster {
	return &ReviewKluster{git: git, repo: repo, on: on}
}

// Check is the move's workitem.KlusterCheck: a namespace that did not pass
// at the head is a finding that says what stands and names the commands that
// deploy and check it, and the summary is also what the criteria-ticked rule
// adds to what it says of an unticked criterion; a host action or a record it
// cannot read is an error, which the move warns of.
func (k *ReviewKluster) Check(story string) (workitem.KlusterVerdict, error) {
	if k.repo.Manifest.Kluster == nil || k.git == nil {
		return workitem.KlusterVerdict{}, nil
	}
	if k.repo.Manifest.KlusterAgentNamespaces() == 0 {
		// deploys before review are off (ADR-0292 §4): the review deploys it
		return workitem.KlusterVerdict{}, nil
	}
	e, err := reviewEvidence(k.git, k.repo, story, k.on)
	if err != nil {
		return workitem.KlusterVerdict{}, err
	}
	if !e.Applies {
		return workitem.KlusterVerdict{}, nil
	}
	run := klusterRun(e)
	return workitem.KlusterVerdict{
		Applies: true,
		Passed:  e.Passed,
		Summary: e.Summary(),
		Refusal: fmt.Sprintf("%s; %s, then move it again (ADR-0312)", e.Summary(), run),
		Warning: fmt.Sprintf("%s; %s. The move is made all the same: the review deploys what has not passed at the head (ADR-0292)", e.Summary(), run),
	}, nil
}

// reviewEvidence is story's kluster evidence in repo's main checkout, with
// the kluster and checks host actions as on reads them; nil reads them off.
func reviewEvidence(git execx.Runner, repo *workitem.Repo, story string, on HostAction) (kluster.Evidence, error) {
	root := projectRoot(repo)
	var klusterOn, checksOn bool
	if on != nil {
		var err error
		if klusterOn, err = on(hostapi.ActionKluster, root); err == nil && klusterOn {
			checksOn, err = on(hostapi.ActionChecks, root)
		}
		if err != nil {
			return kluster.Evidence{}, fmt.Errorf("cannot tell whether the kluster and checks host actions are on: %w", err)
		}
	}
	return kluster.ReadEvidence(git, root, repo.Manifest, story, klusterOn, checksOn)
}

// klusterRun names the commands that deploy and check the namespace e did
// not pass at the head: its checks alone when it was deployed there.
func klusterRun(e kluster.Evidence) string {
	c := e.Commands
	run := fmt.Sprintf("deploy it at the head with %s, or the MCP tool %s", c.Deploy, c.DeployTool)
	switch {
	case e.ChecksOn && e.Deploy != nil && e.Deploy.PassedAtHead:
		run = fmt.Sprintf("run its checks at the head with %s, or the MCP tool %s; %s, or the MCP tool %s, deploys it again and runs them after", c.Checks, c.ChecksTool, c.Deploy, c.DeployTool)
	case e.ChecksOn:
		run += fmt.Sprintf(", which runs its checks once the deploy passes; %s, or the MCP tool %s, runs the checks alone", c.Checks, c.ChecksTool)
	}
	return run
}

// orchestrator says whether the caller is the orchestrator (S-0219).
func (s *server) orchestrator() bool { return s.role == guard.RoleOrchestrate }

// assistant says whether the caller is the operator's assistant (S-0974).
func (s *server) assistant() bool { return s.role == guard.RoleAssist }

func articled(typ string) string {
	if typ == workitem.Epic {
		return "an epic"
	}
	return "a " + typ
}

// WhoTouchesIn asks who is working on a path.
type WhoTouchesIn struct {
	Project string `json:"project,omitempty" jsonschema:"the project, by key or folder: needed only when the server serves more than one"`
	Path    string `json:"path" jsonschema:"repository path or component name"`
}

// WhoTouchesOut lists the owners of a path.
type WhoTouchesOut struct {
	Path  string      `json:"path"`
	Items []ItemBrief `json:"items"`
}

func (s *server) whoTouches(_ context.Context, _ *mcp.CallToolRequest, in WhoTouchesIn) (*mcp.CallToolResult, WhoTouchesOut, error) {
	items, err := s.repo.List(false)
	if err != nil {
		return nil, WhoTouchesOut{}, err
	}
	want := strings.TrimSuffix(filepath.ToSlash(in.Path), "/")
	out := WhoTouchesOut{Path: want, Items: []ItemBrief{}}
	wf := s.repo.Flow()
	for _, it := range items {
		// in progress or awaiting review: a state of kind active or waiting
		if k := wf.Kind(it.Status); k != workflow.KindActive && k != workflow.KindWaiting {
			continue
		}
		for _, t := range it.Touches {
			t = strings.TrimSuffix(t, "/")
			if t == want || strings.HasPrefix(want, t+"/") || strings.HasPrefix(t, want+"/") {
				out.Items = append(out.Items, brief(it))
				break
			}
		}
	}
	return nil, out, nil
}

// ---- documents ----

// DocIn names a document.
type DocIn struct {
	Project string `json:"project,omitempty" jsonschema:"the project, by key or folder: needed only when the server serves more than one"`
	Path    string `json:"path" jsonschema:"repository path of a markdown file under design, docs, or wip"`
	Heading string `json:"heading,omitempty" jsonschema:"a heading in the document, by its text, a heading path such as Commands › flai prime, or its anchor slug: only that section and the sections below it are returned"`
}

// DocOut is a document split at its front matter, or one section of it.
type DocOut struct {
	Path        string `json:"path"`
	FrontMatter string `json:"front_matter" jsonschema:"the YAML front matter, without the --- fences"`
	Heading     string `json:"heading,omitempty" jsonschema:"with a heading asked for, the heading path of the section found; body is then that section and the sections below it"`
	Line        int    `json:"line,omitempty" jsonschema:"with a heading asked for, the line of the section's heading in the file"`
	Body        string `json:"body"`
}

// docPath resolves a repository path inside the layout folders, preferring
// the tree flai runs in (a story worktree) and falling back to the main
// checkout, where wip always lives.
func (s *server) docPath(rel string) (string, error) {
	abs, _, err := docedit.Resolve(s.repo, rel)
	return abs, err
}

func (s *server) docGet(_ context.Context, _ *mcp.CallToolRequest, in DocIn) (*mcp.CallToolResult, DocOut, error) {
	p, err := s.docPath(in.Path)
	if err != nil {
		return nil, DocOut{}, err
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, DocOut{}, err
	}
	out := DocOut{Path: filepath.ToSlash(filepath.Clean(in.Path)), Body: string(data)}
	if fm, body, err := workitem.SplitFrontMatter(string(data)); err == nil {
		out.FrontMatter, out.Body = fm, body
	}
	if in.Heading != "" {
		part, err := ctxpack.Section(out.Path, string(data), in.Heading)
		if err != nil {
			return nil, DocOut{}, err
		}
		out.Heading, out.Line, out.Body = part.Heading, part.Line, part.Text
	}
	return nil, out, nil
}

// DocSearchIn is a search of the design and docs folders.
type DocSearchIn struct {
	Project string `json:"project,omitempty" jsonschema:"the project, by key or folder: needed only when the server serves more than one"`
	Query   string `json:"query" jsonschema:"words to rank sections by; stopwords and single letters are left out"`
	Limit   int    `json:"limit,omitempty" jsonschema:"at most this many sections; default and cap 20"`
}

// DocSearchOut is the sections a search ranked highest.
type DocSearchOut struct {
	Query string              `json:"query"`
	Hits  []search.SectionHit `json:"hits"`
}

func (s *server) docSearch(_ context.Context, _ *mcp.CallToolRequest, in DocSearchIn) (*mcp.CallToolResult, DocSearchOut, error) {
	hits, err := ctxpack.SearchSections(s.repo, in.Query, in.Limit)
	if err != nil {
		return nil, DocSearchOut{}, err
	}
	return nil, DocSearchOut{Query: in.Query, Hits: hits}, nil
}

// ---- context pack ----

// PrimeIn names the story, or the role, to prime for, and the
// orchestrator's reasons.
type PrimeIn struct {
	Project string   `json:"project,omitempty" jsonschema:"the project, by key or folder: needed only when the server serves more than one"`
	Story   string   `json:"story,omitempty" jsonschema:"story ID such as S-0138 (any zero padding); an archived story gets the pack it would get today. Needed but for role orchestrate, analyze, curate, or decide, and for role plan given an epic"`
	Epic    string   `json:"epic,omitempty" jsonschema:"with role plan, or a role whose role file takes an epic, the epic it is primed for, such as E-0016, instead of a story"`
	Budget  string   `json:"budget,omitempty" jsonschema:"the size the pack fits, such as 80KB; default the project's prime.budget, else 80KB, and half that with role explore or verify"`
	Role    string   `json:"role,omitempty" jsonschema:"explore or verify: the smaller pack for a sub-agent of the story's agent in that role (ADR-0059); plan, orchestrate, analyze, curate, or decide: the pack for a strategic agent, the planner for an epic or a story, or the orchestrator, the analyzer, the curator, or the delegate for the whole project; or any role a role file under design/workflows/roles defines (ADR-0207), primed for the item kind its file takes; empty for the story's agent's own pack"`
	Part    int      `json:"part,omitempty" jsonschema:"which part of the pack to return, from 1; default 1. Read every part, up to the parts the result gives (ADR-0104)"`
	Reasons []string `json:"reasons,omitempty" jsonschema:"with role orchestrate, the reasons the run was started for, as its start prompt names them, each thread:TH-nnnn, review:S-nnnn, planned:E-nnnn or planned:S-nnnn, draft:S-nnnn, release, or ready. The pack then holds the role's conventions once, with the sections those reasons do not need left out, and per reason what it needs, in place of the general pack (ADR-0209 §3, ADR-0217). Refused with any other role and with story or epic"`
}

// prime returns one part of the pack (ADR-0104), part 1 unless in names
// another, so that no result is over ctxpack.PartLimit bytes of JSON.
func (s *server) prime(_ context.Context, _ *mcp.CallToolRequest, in PrimeIn) (*mcp.CallToolResult, *ctxpack.Pack, error) {
	pack, err := s.pack(in)
	if err != nil {
		return nil, nil, err
	}
	part := in.Part
	if part == 0 {
		part = 1
	}
	pack, err = pack.Part(part, ctxpack.PartLimit)
	return nil, pack, err
}

// pack is the whole pack in names: the orchestrator's primed for reasons
// (ADR-0217), a strategic agent's, a sub-agent's, or the story's agent's.
// A strategic role is any the project defines (ADR-0207); a role file that
// does not parse takes every role but a sub-agent's as strategic, so that
// ctxpack.ForStrategic refuses it with the file's finding.
func (s *server) pack(in PrimeIn) (*ctxpack.Pack, error) {
	strategicRoles, err := ctxpack.StrategicRoles(s.repo)
	strategic := in.Role != "" && !slices.Contains(conventions.SubAgentRoles, in.Role) && (err != nil || slices.Contains(strategicRoles, in.Role))
	if err != nil {
		strategicRoles = conventions.StrategicRoles
	}
	switch {
	case len(in.Reasons) > 0 && in.Role != conventions.RoleOrchestrate:
		return nil, fmt.Errorf("prime: reasons prime the orchestrator (ADR-0217); give role %s with them, or no reasons", conventions.RoleOrchestrate)
	case len(in.Reasons) > 0 && (in.Story != "" || in.Epic != ""):
		return nil, fmt.Errorf("prime: the orchestrator's reasons name their own items (ADR-0217); give no story or epic with them")
	case len(in.Reasons) > 0:
		return ctxpack.ForReasons(s.repo, in.Reasons, in.Budget)
	case in.Epic != "" && !strategic:
		return nil, fmt.Errorf("prime: epic primes the planner for an epic; give role plan too")
	case strategic:
		return ctxpack.ForStrategic(s.repo, in.Role, in.Epic, in.Story, in.Budget)
	case in.Story == "":
		return nil, fmt.Errorf("prime: give story, or role %s", strings.Join(strategicRoles, ", "))
	case in.Role != "":
		return ctxpack.ForRole(s.repo, in.Story, in.Role, in.Budget)
	}
	return ctxpack.ForStory(s.repo, in.Story, in.Budget)
}

func (s *server) readResource(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	uri := req.Params.URI
	rest, ok := strings.CutPrefix(uri, "flai://")
	if !ok {
		return nil, mcp.ResourceNotFoundError(uri)
	}
	key, path, ok := strings.Cut(rest, "/")
	dir := s.repo.Manifest.Layout[key]
	if !ok || dir == "" || (key != "design" && key != "docs") {
		return nil, mcp.ResourceNotFoundError(uri)
	}
	p, err := s.docPath(strings.TrimSuffix(dir, "/") + "/" + path)
	if err != nil {
		return nil, mcp.ResourceNotFoundError(uri)
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, mcp.ResourceNotFoundError(uri)
	}
	return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{URI: uri, MIMEType: "text/markdown", Text: string(data)}}}, nil
}

// ---- events ----

// WaitIn bounds a wait.
type WaitIn struct {
	TimeoutSeconds int `json:"timeout_seconds,omitempty" jsonschema:"how long to wait in seconds; the tool's description gives the default and the most this server holds"`
}

// WaitOut reports what changed.
type WaitOut struct {
	Events   []Event  `json:"events" jsonschema:"what others changed to work items since this agent last looked, the messages to this session's story, each of kind message, the events flai serve and flai accept log, of kind planned, ready-empty, release-due, or agent, and the threads now awaiting this agent, or in the orchestrator's role the operator, of kind thread; newest kept, at most 50"`
	Omitted  int      `json:"events_omitted" jsonschema:"how many older events were left out because of the cap; they are not reported later"`
	Changed  []string `json:"changed" jsonschema:"repository paths that were added, modified, or removed while waiting"`
	TimedOut bool     `json:"timed_out"`
	End      bool     `json:"end" jsonschema:"true when this agent's story has a question of its own open to the designer or a conversation awaiting the other story's reply, no conversation awaiting its own reply, and no task in progress: write the narrative's Current state and Next steps with stream_state and end the session; flai serve starts it again when the question is answered, the reply comes, or a new message to its story comes. Only for a story's agent flai serve started; false otherwise"`
	Why      string   `json:"why,omitempty" jsonschema:"with end, the story, the threads whose answer and the conversations whose reply it waits on, and why it ends rather than waits"`
}

// watched returns the folders whose changes matter to an agent: threads,
// work items, narratives, and conversations between stories (S-0331), all
// in the main checkout.
func (s *server) watched() []string {
	return []string{threads.Dir(s.repo), s.repo.KanbanDir(), s.repo.AgentsDir(), messages.Dir(s.repo)}
}

// snapshot fingerprints every markdown file under the watched folders.
// Polling is deliberate: inotify is unreliable across bind mounts and WSL,
// and the tree is small.
func (s *server) snapshot() map[string]string {
	out := map[string]string{}
	for _, dir := range s.watched() {
		_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				// A watched folder that does not exist yet (no threads so
				// far) or cannot be read simply contributes no files.
				return filepath.SkipDir
			}
			if d.IsDir() || !strings.HasSuffix(p, ".md") {
				return nil
			}
			if info, err := d.Info(); err == nil {
				out[p] = fmt.Sprintf("%d/%d", info.ModTime().UnixNano(), info.Size())
			}
			return nil
		})
	}
	// an edit's notice is written after its files, and an overlap and a
	// logged event have no file of their own: a waiting agent wakes for them too
	for _, log := range noticeLogs(s.repo) {
		if info, err := os.Stat(log); err == nil {
			out[log] = fmt.Sprintf("%d/%d", info.ModTime().UnixNano(), info.Size())
		}
	}
	return out
}

// noticeLogs are the logs under .flai-cache whose lines arrive as events:
// edits (S-0085), overlaps at acceptance (S-0132), flai serve's syncs of
// stories in progress as main moved (ADR-0401 §4), and the events flai serve
// and flai accept log, planned, ready-empty, release-due, and agent (ADR-0211).
func noticeLogs(repo *workitem.Repo) []string {
	return []string{itemedit.NoticesPath(repo), itemedit.OverlapsPath(repo), itemedit.SyncNoticesPath(repo), inbox.EventsPath(repo)}
}

func diff(before, after map[string]string) []string {
	var changed []string
	for p, v := range after {
		if before[p] != v {
			changed = append(changed, p)
		}
	}
	for p := range before {
		if _, ok := after[p]; !ok {
			changed = append(changed, p)
		}
	}
	sort.Strings(changed)
	return changed
}

func (s *server) waitForEvents(ctx context.Context, req *mcp.CallToolRequest, in WaitIn) (*mcp.CallToolResult, WaitOut, error) {
	timeout := holdFor(in.TimeoutSeconds, eventsWait, s.maxWait)
	// Anything that happened between two calls is behind the cursor already:
	// report it now rather than wait for the next change.
	before := s.snapshot()
	events, omitted, err := s.catchUp(ctx)
	if err != nil {
		return nil, WaitOut{}, err
	}
	// A story's agent whose only pending work is its own question to the
	// designer, or another story's reply to its message, ends rather than
	// holds: flai serve starts it again on the answer or the reply (S-0272,
	// S-0335). An answer or a reply already here is among the events, and an
	// answered thread or a conversation awaiting the story's own reply keeps
	// the hold, so neither is swallowed. The orchestrator flai serve started
	// for reasons ends too, with the events already here (ADR-0209 §4).
	if why := s.endWhy(); why != "" {
		if events == nil {
			events = []Event{}
		}
		return nil, WaitOut{Events: events, Omitted: omitted, Changed: []string{}, End: true, Why: why}, nil
	}
	if len(events) > 0 {
		return nil, WaitOut{Events: events, Omitted: omitted, Changed: []string{}}, nil
	}
	deadline := s.after(timeout)
	defer keepAlive(ctx, req, s.beat)()
	tick := time.NewTicker(s.poll)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil, WaitOut{Events: []Event{}, Changed: []string{}}, ctx.Err()
		case <-deadline:
			return nil, WaitOut{Events: []Event{}, Changed: []string{}, TimedOut: true}, nil
		case <-s.closing: // nil, and so never ready, unless the server was given one
			return nil, WaitOut{Events: []Event{}, Changed: []string{}, TimedOut: true}, nil
		case <-tick.C:
			after := s.snapshot()
			if changed := diff(before, after); len(changed) > 0 {
				before = after
				// the notices wake a waiting agent and are not a path of the
				// repository to show it: what they say arrives as events
				shown := changed[:0]
				logs := map[string]bool{}
				for _, log := range noticeLogs(s.repo) {
					logs[log] = true
				}
				for _, p := range changed {
					if !logs[p] {
						shown = append(shown, s.rel(p))
					}
				}
				changed = shown
				// Paths say something changed (a thread, a narrative, this
				// agent's own write); events say what others did to work items.
				events, omitted, err := s.catchUp(ctx)
				if err != nil {
					return nil, WaitOut{}, err
				}
				// a notice log is created before its first line is written,
				// and a poll between the two sees a new empty file: a wake by
				// the logs alone that reads no event is not a change to answer
				// with, so the wait goes on for the line that follows
				if len(changed) == 0 && len(events) == 0 {
					continue
				}
				return nil, WaitOut{Events: events, Omitted: omitted, Changed: changed}, nil
			}
		}
	}
}

// endWhy says why this agent should end rather than hold wait_for_events,
// "" when it should hold: it is a story's agent flai serve started
// (FLAI_STORY, no role), a thread on its story or one of its tasks awaits an
// answer to its own question or a conversation of its story awaits the other
// story's reply (S-0335), no conversation of its story awaits its own reply,
// no task of the story is in progress, no close-out job of the story runs,
// whose verified event the agent waits for (ADR-0229 §4), and no kluster job
// of the story waits or runs, whose kluster event it waits for (ADR-0292
// §5). It is
// serve's rule for an agent it starts again on the answer or the reply
// (internal/serve/agents_restart.go), so an agent told to end is one serve restarts.
// Anything it cannot read keeps the hold. The orchestrator flai serve
// started for reasons (FLAI_REASONS) is told "reasons done": reasons that arrive during its run start the next run,
// so once it holds, its own are done (ADR-0209 §4); one with no reasons, as a
// hand-run one, holds.
func (s *server) endWhy() string {
	if s.orchestrator() && s.reasons {
		return "reasons done"
	}
	if s.story == "" || s.role != "" {
		return ""
	}
	all, err := threads.List(s.repo)
	if err != nil {
		return ""
	}
	var open []string
	for _, th := range all {
		if th.AwaitsAnswerTo(s.repo, s.agent) && threads.StoryOf(s.repo, th) == s.story {
			open = append(open, th.ID)
		}
	}
	waiting, ok := s.awaitingReplies()
	if !ok || len(open)+len(waiting) == 0 {
		return ""
	}
	items, err := s.repo.List(false)
	if err != nil {
		return ""
	}
	wf := s.repo.Flow()
	for _, it := range workitem.Children(items, s.story) {
		if wf.Kind(it.Status) == workflow.KindActive {
			return ""
		}
	}
	if job, ok, err := closeout.ReadJob(s.repo.CacheDir(), workitem.CanonicalID(s.story)); err != nil || ok && job.Running() {
		return ""
	}
	if job, ok, err := kluster.ReadAskedJob(projectRoot(s.repo), workitem.CanonicalID(s.story)); err != nil || ok && !job.Ended() {
		return ""
	}
	var pending []string
	if len(open) > 0 {
		sort.Strings(open)
		pending = append(pending, strings.Join(open, ", ")+" open to the designer")
	}
	if len(waiting) > 0 {
		pending = append(pending, strings.Join(waiting, ", "))
	}
	again := "when it is answered"
	if len(waiting) > 0 {
		again += " or a new message to " + s.story + " comes"
	}
	return fmt.Sprintf("%s has %s and no task in progress: write the narrative's Current state and Next steps with stream_state and end the session; flai serve starts you again %s", s.story, strings.Join(pending, " and "), again)
}

// awaitingReplies names the conversations of this agent's story that await
// the other story's reply, each as "MS-0002 awaiting S-0004's agent", in ID
// order. A settled one awaits neither story and is left out (ADR-0154), and
// so is one whose newest entry is the story's own notice, with no message of
// its own unanswered behind it (ADR-0347). ok is false, and the agent holds,
// when one awaits the story's own reply, a message it owes, or the
// conversations cannot be read.
func (s *server) awaitingReplies() (waiting []string, ok bool) {
	all, err := messages.For(s.repo, s.story)
	if err != nil {
		return nil, false
	}
	for _, c := range all {
		if closed, _ := c.Closed(s.repo); closed {
			continue
		}
		if a := c.Awaiting(); a != "" && workitem.CanonicalID(a) == workitem.CanonicalID(s.story) {
			return nil, false
		}
		if !c.AwaitsOtherFor(s.story) {
			continue
		}
		waiting = append(waiting, fmt.Sprintf("%s awaiting %s's agent", c.ID, c.Other(s.story)))
	}
	return waiting, true
}

func (s *server) rel(p string) string {
	root := s.repo.MainRoot
	if root == "" {
		root = s.repo.Root
	}
	if rel, err := filepath.Rel(root, p); err == nil && !strings.HasPrefix(rel, "..") {
		return filepath.ToSlash(rel)
	}
	return filepath.ToSlash(p)
}

// Each tool input names its project, when the server serves more than one.
func (in InboxIn) project() string         { return in.Project }
func (in BoardIn) project() string         { return in.Project }
func (in ThreadIDIn) project() string      { return in.Project }
func (in ThreadOpenIn) project() string    { return in.Project }
func (in ThreadReplyIn) project() string   { return in.Project }
func (in ThreadResolveIn) project() string { return in.Project }
func (in ItemIDIn) project() string        { return in.Project }
func (in ItemMoveIn) project() string      { return in.Project }
func (in WhoTouchesIn) project() string    { return in.Project }
func (in DocIn) project() string           { return in.Project }
func (in DocSearchIn) project() string     { return in.Project }
func (in PrimeIn) project() string         { return in.Project }
