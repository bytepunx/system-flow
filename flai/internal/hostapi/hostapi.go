// Package hostapi is what a dashboard can ask flai serve for (ADR-0029):
// the table of named methods, each answered from the same code the CLI
// prints with. Arguments are data to be validated; no method takes a
// command line or a path outside the manifest's folders, and a method that
// is not in this table does not exist for the dashboard.
package hostapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/agreement"
	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/conventions"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/messages"
	"github.com/bytepunx/system-flow/flai/internal/metrics"
	"github.com/bytepunx/system-flow/flai/internal/perf"
	"github.com/bytepunx/system-flow/flai/internal/release"
	"github.com/bytepunx/system-flow/flai/internal/roles"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// ProjectInfo is what project.info answers: the project as its manifest
// names it, the settings the dashboard's server acts on, and the flai that
// serves it.
type ProjectInfo struct {
	Version     int                `json:"version"`
	Name        string             `json:"name"`
	Key         string             `json:"key"`
	Description string             `json:"description,omitempty"`
	Owner       string             `json:"owner,omitempty"`
	Repo        string             `json:"repo,omitempty"`
	Template    ProjectTemplate    `json:"template"`
	Layout      map[string]string  `json:"layout"`
	Projects    []manifest.Project `json:"projects"`
	Dashboard   ProjectDashboard   `json:"dashboard"`
	Flai        string             `json:"flai"`
	// FlaiOutdated is set while that flai is older than the newest flai
	// release in the project's history (S-0181): the host badge says so.
	FlaiOutdated *release.Outdated `json:"flai_outdated,omitempty"`
	// HostActions are the host actions a dashboard sees, and whether the
	// operator enabled each for this project (S-0078). Read-only to the
	// dashboard.
	HostActions map[string]bool `json:"host_actions"`
	// Agent is the project's default agent, which a story created now gets (S-0103).
	Agent *manifest.Agent `json:"agent,omitempty"`
	// AgentRestarts is how many times in a row flai serve restarts a story's
	// agent here on its own, and where that comes from: the project's
	// manifest, the host's configuration, or the default (ADR-0368).
	AgentRestarts manifest.RestartLimit `json:"agent_restarts"`
}

// restartLimit is the limit on automatic restarts in effect for the project
// whose manifest is m: its own agent.auto_restarts, else the host's, else
// config.DefaultAutoRestarts (ADR-0368).
func (h Host) restartLimit(m manifest.Manifest) manifest.RestartLimit {
	var hostLimit *int
	if h.AutoRestarts != nil {
		hostLimit = h.AutoRestarts()
	}
	return manifest.ResolveRestartLimit(m.AutoRestarts(), hostLimit, config.DefaultAutoRestarts)
}

// ProjectTemplate is which template the project was made from, which the
// overview page shows. The repository address is left out: a local template
// path would name a folder on the host.
type ProjectTemplate struct {
	Ref     string `json:"ref,omitempty"`
	Version string `json:"version,omitempty"`
	Applied string `json:"applied,omitempty"`
}

// ProjectDashboard is the part of the manifest's dashboard section that the
// dashboard's server reads.
type ProjectDashboard struct {
	NotifyURL  string `json:"notify_url,omitempty"`
	Autocommit bool   `json:"autocommit"`
}

// ItemWithChildren is what item.get answers: a story with tasks has its
// task plan too (S-0176), and an item with a forecast or an estimate its
// expected cost (ADR-0083).
type ItemWithChildren struct {
	Item         *workitem.Item        `json:"item"`
	Children     []*workitem.Item      `json:"children"`
	Plan         *workitem.Plan        `json:"plan,omitempty"`
	ExpectedCost *metrics.ExpectedCost `json:"expected_cost,omitempty"`
}

// ItemCount is what items.count answers.
type ItemCount struct {
	Active   int `json:"active"`
	Archived int `json:"archived"`
}

// Budget is one provider's budget state as agent.status's state and flai
// serve status carry it (S-0534, ADR-0209 §5): set when a run ended on the
// harness's usage limit, and kept until a probe clears it. While it is set,
// flai serve starts no agent on that provider on any project it serves, so
// every project's dashboard is told the same entries.
type Budget struct {
	// Provider is what the state is kept under: the provider the runs named,
	// or their harness, such as claude-code, when they named none.
	Provider string `json:"provider"`
	// Limit is the error the harness named, such as usage_limit_reached,
	// and Status its HTTP status, such as 429; each left out when it named
	// none.
	Limit  string `json:"limit,omitempty"`
	Status int    `json:"status,omitempty"`
	// Since is when the state was set, and Until when the hold ends and the
	// next start goes through as the probe: the reset the API reported, or
	// else the end of the backoff. Both are RFC 3339 in UTC.
	Since string `json:"since"`
	Until string `json:"until"`
	// Probing is set while a start that went through as the probe runs.
	Probing bool `json:"probing,omitempty"`
}

// RoleState is one role as agent.status's state carries it under roles, by
// its name (S-0420): every role the project runs, the built-in ones
// included, with what its file says of how it is started, its host action's
// state, and its runs, each an R, the run flai serve records.
type RoleState[R any] struct {
	// Name is the role's name, Role its verb, and Path its file, relative to
	// the project's root: the baseline's path for a built-in role whose file
	// the project lacks.
	Name string `json:"name"`
	Role string `json:"role"`
	Path string `json:"path"`
	// Item are the item kinds its run takes, empty for a role that runs on
	// none, and Trigger the kinds of its triggers (asked, event, schedule),
	// each once, in its file's order.
	Item    []string `json:"item"`
	Trigger []string `json:"trigger"`
	// Action is the host action its file names, and whether the operator has
	// it on for the project.
	Action RoleAction `json:"action"`
	// Indicator is how the dashboard shows a run of it under way on an item,
	// its file's hue, icon, and label, null when its file names none
	// (S-0874).
	Indicator *roles.Indicator `json:"indicator"`
	// Run is its newest run under way, null when none is; Running is every
	// run of it under way, newest first, more than Run for a role that runs
	// one at a time per item, as the planner does.
	Run     *R   `json:"run"`
	Running []*R `json:"running"`
	// Runs are its runs that have ended, newest first, at most twenty.
	Runs []*R `json:"runs"`
	// Held is set while the operator holds the role stopped, so that flai
	// serve does not start it again: the orchestrator's hold (S-0228). No
	// other role has one.
	Held bool `json:"held"`
}

// RoleAction is a role's host action by name, and whether the operator has
// it on for the project.
type RoleAction struct {
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
}

var (
	itemID   = regexp.MustCompile(`(?i)^[EST]-?\d{1,6}$`)
	itemType = map[string]bool{"": true, workitem.Epic: true, workitem.Story: true, workitem.Task: true}
	storyID  = regexp.MustCompile(`^S-\d{3,}$`)
	planID   = regexp.MustCompile(`^[ES]-\d{3,}$`)
)

// conversationID is a conversation's ID once messages.CanonicalID has padded
// it; anything else would reach the messages folder's glob as a pattern.
var conversationID = regexp.MustCompile(`^MS-\d{4,}$`)

// ErrNoAgent is what Host.AgentStream returns for a story flai serve has
// started no agent for, Host.PlanStream, wrapped, for an item it has started
// no planner for, and Host.RoleStream, wrapped, for a strategic role it has
// started no run of.
var ErrNoAgent = errors.New("flai serve has started no agent for this story")

func bad(format string, a ...any) *channel.Error {
	return &channel.Error{Code: channel.CodeInvalidParams, Message: fmt.Sprintf(format, a...)}
}

func failed(err error) *channel.Error {
	return &channel.Error{Code: channel.CodeInternal, Message: err.Error()}
}

// Commands runs the flai commands behind the write methods; nil is this
// executable. Tests replace it before building the table.
var Commands Runner

// NotFound is the code for an item or thread that does not exist.
const NotFound = -32004

func params(raw json.RawMessage, into any) *channel.Error {
	if len(raw) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, into); err != nil {
		return bad("params: %s", err.Error())
	}
	return nil
}

// relative rewrites item paths to be relative to the repository, which is
// how the dashboard links to them and all it needs to know of the host.
func relative(root string, items []*workitem.Item, bodies bool) []*workitem.Item {
	out := make([]*workitem.Item, 0, len(items))
	for _, it := range items {
		c := *it
		if rel, err := filepath.Rel(root, it.Path); err == nil {
			c.Path = filepath.ToSlash(rel)
		}
		if !bodies {
			c.Body = ""
		}
		out = append(out, &c)
	}
	return out
}

// activeOrWaiting reports whether status names a state of wf of kind active
// or waiting: in progress or awaiting review on the baseline (ADR-0301 §2).
func activeOrWaiting(wf workflow.Workflow, status string) bool {
	k := wf.Kind(status)
	return k == workflow.KindActive || k == workflow.KindWaiting
}

// enabledActions says which host actions the operator enabled for a project,
// of those a dashboard sees, those the roles the project defines name among
// them (S-0417). It is told to the dashboard so that it can say what will
// happen; nothing the dashboard can ask for changes it.
func enabledActions(host Host, root string) map[string]bool {
	out := map[string]bool{}
	for name := range Actions {
		if DashboardSees(name) {
			out[name] = host.enabled(name, root)
		}
	}
	for name := range DefinedActions(root) {
		out[name] = host.enabled(name, root)
	}
	return out
}

// ServedAction is an action a thread entry, a refusal, a waiting reason, or a
// failed start's run carries as the host API serves it
// (ADR-0402 § 1): the action as flai wrote it, with the host action its
// method needs, "" for one no host action gates, and whether the operator has
// that on for the project, so that the dashboard can say why a button is off.
// Neither is written where the action is kept: both are read when it is served.
type ServedAction struct {
	actions.Action
	HostAction string `json:"host_action"`
	Enabled    bool   `json:"enabled"`
}

// ServedEntry is a thread entry as threads.list serves it: the entry, with its
// actions as ServedAction.
type ServedEntry struct {
	threads.Entry
	Actions []ServedAction `json:"actions,omitempty"`
}

// servedEntries are entries with each action served for the project at root:
// its host action as its method's spec names it, and whether host has it on.
// An action whose method is not a write the dashboard may call is served
// disabled, with no host action.
func servedEntries(host Host, root string, entries []threads.Entry) []ServedEntry {
	out := make([]ServedEntry, 0, len(entries))
	for _, e := range entries {
		se := ServedEntry{Entry: e}
		if len(e.Actions) > 0 {
			se.Actions = serveActions(host, root, e.Actions)
		}
		out = append(out, se)
	}
	return out
}

// ServedAsk is what a thread asks the operator to waive, with the action that
// waives what is neither ticked nor waived, as the host API serves it
// (ADR-0408).
type ServedAsk struct {
	*threads.WaiverAsk
	Actions []ServedAction `json:"actions,omitempty"`
}

// serveAsk is th's ask served for the project at root. A resolved thread's
// carries no action: nobody is asked any more.
func serveAsk(host Host, root string, th *threads.Thread, ask *threads.WaiverAsk) ServedAsk {
	out := ServedAsk{WaiverAsk: ask}
	if acts := ask.Actions(); th.Open() && len(acts) > 0 {
		out.Actions = serveActions(host, root, acts)
	}
	return out
}

// ProjectRoles are the roles the project at root runs (S-0420), sorted by
// name: each role file under the design folder's workflows/roles that loads,
// and the baseline flai carries of each built-in role whose file the project
// lacks or that does not load, as roles.Builtin runs it. A project whose
// manifest or role file folder cannot be read runs the baseline's alone. A
// built-in role whose file names no indicator takes the baseline's, as the
// next flai upgrade would write it there (S-0875): a role file made from a
// template before the key existed names none, and its runs would show no
// dot. A role the project defines keeps what its file names.
func ProjectRoles(root string) []roles.Role {
	design := "design"
	if m, err := manifest.Load(filepath.Join(root, manifest.File)); err == nil && m.Layout["design"] != "" {
		design = m.Layout["design"]
	}
	files, _, _ := roles.Load(root, design)
	for _, b := range roles.Baseline(design) {
		i := slices.IndexFunc(files, func(f roles.Role) bool { return f.Name == b.Name })
		switch {
		case i < 0:
			files = append(files, b)
		case files[i].Indicator == nil && b.Indicator != nil:
			in := *b.Indicator
			files[i].Indicator = &in
		}
	}
	slices.SortFunc(files, func(a, b roles.Role) int { return strings.Compare(a.Name, b.Name) })
	return files
}

// streamRoles are the roles agent.stream reads by role at root (S-0420):
// conventions.RoleOrchestrate and conventions.RoleAnalyze, as before it, then
// the name of every role the project runs.
func streamRoles(root string) []string {
	out := []string{conventions.RoleOrchestrate, conventions.RoleAnalyze}
	for _, f := range ProjectRoles(root) {
		out = append(out, f.Name)
	}
	return out
}

// Methods is the table flai serve offers, with no host action enabled.
func Methods(version string, now func() time.Time) map[string]channel.Method {
	return MethodsFor(version, now, Host{})
}

// MethodsFor is the table with the host's say over host actions.
func MethodsFor(version string, now func() time.Time, host Host) map[string]channel.Method {
	if now == nil {
		now = time.Now
	}
	open := func(ctx context.Context, p channel.Project) (*workitem.Repo, *channel.Error) {
		defer perf.Track(ctx, "repo.open")()
		repo, err := openRepo(p.Root)
		if err != nil {
			return nil, failed(err)
		}
		return repo, nil
	}
	table := map[string]channel.Method{
		"project.info": func(ctx context.Context, p channel.Project, _ json.RawMessage) (any, *channel.Error) {
			done := perf.Track(ctx, "manifest.load")
			m, err := manifest.Load(filepath.Join(p.Root, manifest.File))
			done()
			if err != nil {
				return nil, failed(err)
			}
			projects := m.Projects
			if projects == nil {
				projects = []manifest.Project{}
			}
			return ProjectInfo{Version: m.Version, Name: m.Name, Key: m.Key, Description: m.Description, Owner: m.Owner, Repo: m.Repo,
				Template: ProjectTemplate{Ref: m.Template.Ref, Version: m.Template.Version, Applied: m.Template.Applied},
				Layout:   m.Layout, Projects: projects, Dashboard: ProjectDashboard{NotifyURL: m.Dashboard.NotifyURL, Autocommit: m.Autocommit()}, Flai: version,
				HostActions: enabledActions(host, p.Root), Agent: m.Agent, AgentRestarts: host.restartLimit(m),
				FlaiOutdated: release.FlaiOutdated(execx.Timed(ctx, execx.System{}), p.Root, version)}, nil
		},

		// agent.status: whether flai serve starts an agent when a story becomes
		// ready here (S-0079), what it started, and why a ready story waits;
		// every role the project runs, the built-in ones included, under roles
		// by name, each with its host action's state, its run under way, its
		// past runs, and held (S-0420), beside plans, orchestrator, analyzer,
		// curator, past_orchestrators, and past_analyzers for a dashboard older
		// than it; in its state's waits, beside waiting, whose words they
		// split, each reason ready stories wait, as why, the stories it is
		// about, and the actions it names, left out when no story waits, and on
		// a story's run whose start failed, in running, last, and stories, the
		// actions its error names, each action of either as ServedAction, with
		// host_action and enabled (S-1072); and, in its state's budget, each provider
		// the host holds out of budget (S-0534), as Budget entries, left out
		// when none is. It is read-only, like everything about host actions: the dashboard shows
		// it, and cannot start, stop, or configure anything.
		// settings.get: the host's settings as they apply to this project, and
		// whether the dashboard may change them here and host-wide (S-0105).
		// Its agent lists the project's harnesses by name, each with used_by,
		// the keys of the project's agents whose harness resolves to it, and
		// the project's agents, each with its key, harness, resolved harness,
		// model, and enabled, with agents_count (ADR-0372 § 5).
		// Tokens are never in it: a rotation answers with the new one once.
		"settings.get": func(ctx context.Context, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
			if e := params(raw, &struct{}{}); e != nil {
				return nil, e
			}
			out := map[string]any{
				"here": host.enabled(ActionSettings, p.Root), "everywhere": host.enabledEverywhere(ActionSettings),
				"enable": EnableCommand(ActionSettings), "enable_everywhere": EnableEverywhere(ActionSettings),
			}
			if host.Settings != nil {
				out["host"] = host.Settings(ctx, p.Root)
			}
			return out, nil
		},

		// finished (S-0611): with it true, the state holds every run flai
		// serve recorded, as before, for the pages that list past runs: the
		// planner's, the orchestrator's, the analyzer's, and a role's pages,
		// and an item's plan. Without it the state keeps the same keys with
		// fewer entries: in stories, each story whose run is live or whose
		// agent works or waits, and the newest run of each other story not
		// done, cancelled, or archived; in plans, the newest planner run of
		// each item that is live or whose item is open; past_orchestrators,
		// past_analyzers, and each role's runs empty. running, last, waiting,
		// waits, command, budget, the newest orchestrator, analyzer, and curator run,
		// and each role's run under way and held are as with it.
		"agent.status": func(ctx context.Context, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
			var in struct {
				Finished bool `json:"finished"`
			}
			if e := params(raw, &in); e != nil {
				return nil, e
			}
			out := map[string]any{"enabled": host.enabled(ActionAgent, p.Root)}
			if host.Agent != nil {
				done := perf.Track(ctx, "agent.state")
				out["state"] = host.Agent(ctx, p.Root, in.Finished)
				done()
			}
			return out, nil
		},

		// agent.stream: what the newest agent flai serve started for a story
		// said and did, read from its log from the byte offset after, or its
		// tail when after is absent (S-0142); with plan in place of story, the
		// newest planner flai serve started for that epic or story (S-0259);
		// with role, orchestrate or analyze, the project's newest run of that
		// strategic role (S-0228), or the name of a role the project runs, the
		// newest run of that role, on whatever item (S-0420); and with
		// orchestrator true, as before it, the newest orchestrator's (S-0218).
		// A role neither names is refused, naming those that are. Read-only,
		// like agent.status.
		"agent.stream": func(ctx context.Context, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
			var in struct {
				Story        string `json:"story"`
				Plan         string `json:"plan"`
				Role         string `json:"role"`
				Orchestrator bool   `json:"orchestrator"`
				After        *int64 `json:"after"`
			}
			if e := params(raw, &in); e != nil {
				return nil, e
			}
			given := 0
			for _, g := range []bool{in.Story != "", in.Plan != "", in.Role != "", in.Orchestrator} {
				if g {
					given++
				}
			}
			if given != 1 {
				return nil, bad("give one of story, for a story's agent, plan, for the planner of an epic or a story, and role, %s or %s, for the project's orchestrator or analyzer, or a role's name, for its newest run", conventions.RoleOrchestrate, conventions.RoleAnalyze)
			}
			if in.Orchestrator {
				in.Role = conventions.RoleOrchestrate
			}
			id, read := in.Story, host.AgentStream
			switch {
			case in.Role != "":
				if known := streamRoles(p.Root); !slices.Contains(known, in.Role) {
					return nil, bad("role must be %s, for the orchestrator, %s, for the analyzer, or the name of a role the project runs, one of %s; not %q", conventions.RoleOrchestrate, conventions.RoleAnalyze, strings.Join(known[2:], ", "), in.Role)
				}
				id, read = in.Role, host.RoleStream
			case in.Plan != "":
				if !planID.MatchString(in.Plan) {
					return nil, bad("%q is not an epic's or a story's ID", in.Plan)
				}
				id, read = in.Plan, host.PlanStream
			case !storyID.MatchString(in.Story):
				return nil, bad("%q is not a story's ID", in.Story)
			}
			after := int64(-1)
			if in.After != nil {
				if *in.After < 0 {
					return nil, bad("after must be an offset, 0 or more, not %d", *in.After)
				}
				after = *in.After
			}
			if read == nil {
				return nil, &channel.Error{Code: NotFound, Message: "flai serve starts no agents here, so there is no stream to read"}
			}
			done := perf.Track(ctx, "agent.stream")
			out, err := read(p.Root, id, after)
			done()
			if errors.Is(err, ErrNoAgent) {
				return nil, &channel.Error{Code: NotFound, Message: err.Error()}
			}
			if err != nil {
				return nil, failed(err)
			}
			return out, nil
		},

		// board.get: the board as flai board --json gives it, the merge queue
		// as queue included (S-0398), with the workflow's columns as lanes and
		// its moves as transitions, from which the dashboard draws the board
		// (ADR-0301 §2, §3, S-0753), each lane with what its state runs, each
		// move with the suites its verify needs, and verify_at's points with
		// theirs (ADR-0312 §2, §4, §6, S-0814), and each story card in
		// progress or in review with the step of rebase and resolve it is on
		// as rebase (S-0867) and its open rebase merge's round, files pending,
		// and blocks open as merge (ADR-0400, S-1028, board_merge.go), and,
		// where the workflow has the validating lane,
		// the lane as lane: its line of approved stories, its holds, and its
		// send-backs (S-1013, lane.go). all adds epics and tasks.
		"board.get": func(ctx context.Context, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
			var in struct {
				All bool `json:"all"`
			}
			if e := params(raw, &in); e != nil {
				return nil, e
			}
			repo, e := open(ctx, p)
			if e != nil {
				return nil, e
			}
			done := perf.Track(ctx, "repo.list")
			items, err := repo.List(true)
			done()
			if err != nil {
				return nil, failed(err)
			}
			done = perf.Track(ctx, "board.load")
			board, err := repo.LoadBoard()
			done()
			if err != nil {
				return nil, failed(err)
			}
			r := execx.Timed(ctx, execx.System{})
			done = perf.Track(ctx, "release.pending")
			pending := release.PendingIDs(r, repo.Root, repo.Manifest, repo)
			done()
			done = perf.Track(ctx, "board.view")
			v := workitem.NewBoardView(items, board, now(), in.All, pending, repo.Holds(items))
			done()
			done = perf.Track(ctx, "rebase.read")
			boardRebase(repo, &v)
			done()
			done = perf.Track(ctx, "merge.read")
			boardMerge(repo, &v)
			done()
			b := mergequeue.OnBoard(ctx, r, repo, v, slog.Default())
			return laneOnBoard(ctx, host, p, repo, items, b, slog.Default()), nil
		},

		// items.list: by type and state; the archive and the bodies on request.
		"items.list": func(ctx context.Context, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
			var in struct {
				Type     string `json:"type"`
				Status   string `json:"status"`
				Archived bool   `json:"archived"`
				Bodies   bool   `json:"bodies"`
			}
			if e := params(raw, &in); e != nil {
				return nil, e
			}
			if !itemType[in.Type] {
				return nil, bad("type must be epic, story, or task, not %q", in.Type)
			}
			repo, e := open(ctx, p)
			if e != nil {
				return nil, e
			}
			if in.Status != "" && !isState(repo.Flow(), in.Status) {
				return nil, bad("%q is not a state", in.Status)
			}
			done := perf.Track(ctx, "repo.list")
			items, err := repo.List(in.Archived)
			done()
			if err != nil {
				return nil, failed(err)
			}
			keep := items[:0:0]
			for _, it := range items {
				if (in.Type == "" || it.Type == in.Type) && (in.Status == "" || it.Status == in.Status) {
					keep = append(keep, it)
				}
			}
			return relative(repo.MainRoot, keep, in.Bodies), nil
		},

		// items.count: how many items are active and how many archived, for a
		// page that shows the archive's size and not the archive (S-0162).
		"items.count": func(ctx context.Context, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
			if e := params(raw, &struct{}{}); e != nil {
				return nil, e
			}
			repo, e := open(ctx, p)
			if e != nil {
				return nil, e
			}
			defer perf.Track(ctx, "repo.list")()
			items, err := repo.List(true)
			if err != nil {
				return nil, failed(err)
			}
			var n ItemCount
			for _, it := range items {
				if it.Archived {
					n.Archived++
				} else {
					n.Active++
				}
			}
			return n, nil
		},

		// item.get: one item in any padding, with its children, archive included.
		"item.get": func(ctx context.Context, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
			var in struct {
				ID string `json:"id"`
			}
			if e := params(raw, &in); e != nil {
				return nil, e
			}
			if !itemID.MatchString(in.ID) {
				return nil, bad("%q is not a work item ID", in.ID)
			}
			repo, e := open(ctx, p)
			if e != nil {
				return nil, e
			}
			// with flai serve's item snapshot on, the get and the list both
			// answer from it, with no glob and no stat; only the item and its
			// children are copied, and the stories' usage is read in place
			// (S-0606)
			done := perf.Track(ctx, "repo.get")
			it, err := repo.Get(in.ID)
			done()
			if err != nil {
				return nil, &channel.Error{Code: NotFound, Message: err.Error()}
			}
			done = perf.Track(ctx, "repo.list")
			children, err := repo.ChildrenOf(it.ID, true)
			var stories []*workitem.Item // shared with the store: read, never changed or kept
			if err == nil {
				err = repo.Visit(true, func(s *workitem.Item, _ bool) {
					if s.Type == workitem.Story && s.Usage != nil {
						stories = append(stories, s)
					}
				})
			}
			done()
			if err != nil {
				return nil, failed(err)
			}
			// summed in List's order, so the rate is the same to the last bit
			slices.SortStableFunc(stories, func(a, b *workitem.Item) int {
				switch {
				case workitem.LessID(a.ID, b.ID):
					return -1
				case workitem.LessID(b.ID, a.ID):
					return 1
				}
				return 0
			})
			one := relative(repo.MainRoot, []*workitem.Item{it}, true)[0]
			out := ItemWithChildren{Item: one, Children: relative(repo.MainRoot, children, true)}
			if it.Type == workitem.Story {
				out.Plan = workitem.PlanOfIn(repo.Flow(), children, it.ID)
			}
			out.ExpectedCost = metrics.ExpectedCostOf(it, metrics.CostPerAgentHour(stories))
			return out, nil
		},

		// threads.list: as flai thread list --json; on is a path or an item, all adds the resolved.
		"threads.list": func(ctx context.Context, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
			var in struct {
				On  string `json:"on"`
				All bool   `json:"all"`
			}
			if e := params(raw, &in); e != nil {
				return nil, e
			}
			repo, e := open(ctx, p)
			if e != nil {
				return nil, e
			}
			var list []*threads.Thread
			var err error
			done := perf.Track(ctx, "threads.read")
			if in.On != "" {
				list, err = threads.For(repo, in.On)
			} else {
				list, err = threads.List(repo)
			}
			done()
			if err != nil {
				return nil, failed(err)
			}
			defer perf.Track(ctx, "threads.view")()
			git := execx.Timed(ctx, execx.System{})
			delegateOn := func() (bool, error) { return host.enabled(ActionDelegate, p.Root), nil }
			out := []map[string]any{}
			for _, th := range list {
				if in.All || th.Open() {
					v := threads.View(repo, th)
					v["entries"] = servedEntries(host, p.Root, th.Entries())
					if ask, ok := v["waiver_ask"].(*threads.WaiverAsk); ok {
						v["waiver_ask"] = serveAsk(host, p.Root, th, ask)
					}
					if ask := agreement.AskOn(git, repo, th, delegateOn); ask != nil {
						v["acceptance_ask"] = ask
					}
					out = append(out, v)
				}
			}
			return out, nil
		},

		// messages.list: as flai message list --json; story is one story's, in any padding, all adds the closed.
		"messages.list": func(ctx context.Context, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
			var in struct {
				Story string `json:"story"`
				All   bool   `json:"all"`
			}
			if e := params(raw, &in); e != nil {
				return nil, e
			}
			story := workitem.CanonicalID(in.Story)
			if in.Story != "" && !storyID.MatchString(story) {
				return nil, bad("%q is not a story's ID", in.Story)
			}
			repo, e := open(ctx, p)
			if e != nil {
				return nil, e
			}
			var list []*messages.Conversation
			var err error
			done := perf.Track(ctx, "messages.read")
			if story != "" {
				list, err = messages.For(repo, story)
			} else {
				list, err = messages.List(repo)
			}
			done()
			if err != nil {
				return nil, failed(err)
			}
			defer perf.Track(ctx, "messages.view")()
			out := []map[string]any{}
			for _, c := range list {
				if closed, _ := c.Closed(repo); in.All || !closed {
					out = append(out, messages.View(repo, c))
				}
			}
			return out, nil
		},

		// messages.get: as flai message show --json; one conversation in any padding, with its entries.
		"messages.get": func(ctx context.Context, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
			var in struct {
				ID string `json:"id"`
			}
			if e := params(raw, &in); e != nil {
				return nil, e
			}
			id := messages.CanonicalID(in.ID)
			if !conversationID.MatchString(id) {
				return nil, bad("%q is not a conversation's ID, such as MS-0001", in.ID)
			}
			repo, e := open(ctx, p)
			if e != nil {
				return nil, e
			}
			done := perf.Track(ctx, "messages.read")
			c, err := messages.Get(repo, id)
			done()
			if err != nil {
				return nil, &channel.Error{Code: NotFound, Message: err.Error()}
			}
			defer perf.Track(ctx, "messages.view")()
			return messages.View(repo, c), nil
		},
	}
	for _, more := range []map[string]channel.Method{docMethods(), pathMethods(), designMethods(), peopleMethods(now), searchMethods(), readMethods(now, host), usageMethods(), componentMethods(host), formulaMethods(), writeMethods(Commands, now, host)} {
		for name, m := range more {
			table[name] = m
		}
	}
	return table
}

// isState reports whether s is a state of wf, or an alias of one.
func isState(wf workflow.Workflow, s string) bool {
	_, ok := wf.State(s)
	return ok
}
