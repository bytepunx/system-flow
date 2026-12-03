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
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/conventions"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/messages"
	"github.com/bytepunx/system-flow/flai/internal/metrics"
	"github.com/bytepunx/system-flow/flai/internal/perf"
	"github.com/bytepunx/system-flow/flai/internal/release"
	"github.com/bytepunx/system-flow/flai/internal/roles"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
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
// task plan too (S-0176), an item with a forecast or an estimate its
// expected cost (ADR-0083), and a story whose record lists any the paths its
// branch still undoes of the main branch's change (S-0388).
type ItemWithChildren struct {
	Item         *workitem.Item        `json:"item"`
	Children     []*workitem.Item      `json:"children"`
	Plan         *workitem.Plan        `json:"plan,omitempty"`
	ExpectedCost *metrics.ExpectedCost `json:"expected_cost,omitempty"`
	UndoesMain   []string              `json:"undoes_main,omitempty"`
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

// undoesMain is the paths story's record says its branch still undoes of
// the main branch's change (ADR-0155), sorted; none when it has no record,
// so that a read with no records runs no git. A record that cannot be read,
// or checked against main, is logged and left out, and the read stands.
func undoesMain(r execx.Runner, repo *workitem.Repo, story string) []string {
	if _, err := os.Stat(storygit.UndoneRecordPath(repo.CacheDir(), story)); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	undone, err := storygit.RecordedUndone(r, repo, story)
	if err != nil {
		slog.Default().Warn("the paths the story's record says its branch undoes of the main branch not read; left out of the answer", "component", "git", "story", story, "err", err)
		return nil
	}
	paths := make([]string, 0, len(undone))
	for _, u := range undone {
		paths = append(paths, u.Path)
	}
	slices.Sort(paths)
	return paths
}

// undoneWorkers bounds how many stories boardUndone reads at once, each read
// being one git rev-parse, one git diff of the story's branch, and one per
// distinct old base its record names, whatever its number of paths (I-0349).
const undoneWorkers = 8

// mayUndo reports whether the undone paths of a story in the state status
// of wf are read: a state of kind active or waiting, or a queue state other
// than the one items are created in, so ready, in-progress, and review on
// the baseline (ADR-0301 §2). An accepted or cancelled story's branch may be
// gone, and it undoes nothing on main any more.
func mayUndo(wf workflow.Workflow, status string) bool {
	if activeOrWaiting(wf, status) {
		return true
	}
	s, ok := wf.State(status)
	return ok && s.Kind == workflow.KindQueue && !s.Initial
}

// activeOrWaiting reports whether status names a state of wf of kind active
// or waiting: in progress or awaiting review on the baseline (ADR-0301 §2).
func activeOrWaiting(wf workflow.Workflow, status string) bool {
	k := wf.Kind(status)
	return k == workflow.KindActive || k == workflow.KindWaiting
}

// boardUndone sets UndoesMain on each story card in a column mayUndo names,
// reading the stories at once on at most undoneWorkers goroutines (S-0604),
// each with the few git processes storygit.RecordedUndone runs (S-0828).
// Each story has its own record file and each card its own slot, so the
// reads share no write.
func boardUndone(r execx.Runner, repo *workitem.Repo, v *workitem.BoardView) {
	wf := repo.Flow()
	var cards []*workitem.BoardCard
	for st, col := range v.Columns {
		if !mayUndo(wf, st) {
			continue
		}
		for i := range col {
			if col[i].Type == workitem.Story {
				cards = append(cards, &col[i])
			}
		}
	}
	slots := make(chan struct{}, undoneWorkers)
	var wg sync.WaitGroup
	for _, c := range cards {
		wg.Add(1)
		slots <- struct{}{}
		go func() {
			defer func() { <-slots; wg.Done() }()
			c.UndoesMain = undoesMain(r, repo, c.ID)
		}()
	}
	wg.Wait()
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

// ProjectRoles are the roles the project at root runs (S-0420), sorted by
// name: each role file under the design folder's workflows/roles that loads,
// and the baseline flai carries of each built-in role whose file the project
// lacks or that does not load, as roles.Builtin runs it. A project whose
// manifest or role file folder cannot be read runs the baseline's alone.
func ProjectRoles(root string) []roles.Role {
	design := "design"
	if m, err := manifest.Load(filepath.Join(root, manifest.File)); err == nil && m.Layout["design"] != "" {
		design = m.Layout["design"]
	}
	files, _, _ := roles.Load(root, design)
	for _, b := range roles.Baseline(design) {
		if !slices.ContainsFunc(files, func(f roles.Role) bool { return f.Name == b.Name }) {
			files = append(files, b)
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
				HostActions: enabledActions(host, p.Root), Agent: m.Agent,
				FlaiOutdated: release.FlaiOutdated(execx.Timed(ctx, execx.System{}), p.Root, version)}, nil
		},

		// agent.status: whether flai serve starts an agent when a story becomes
		// ready here (S-0079), what it started, and why a ready story waits;
		// every role the project runs, the built-in ones included, under roles
		// by name, each with its host action's state, its run under way, its
		// past runs, and held (S-0420), beside plans, orchestrator, analyzer,
		// curator, past_orchestrators, and past_analyzers for a dashboard older
		// than it; and, in its state's budget, each provider
		// the host holds out of budget (S-0534), as Budget entries, left out
		// when none is. It is read-only, like everything about host actions: the dashboard shows
		// it, and cannot start, stop, or configure anything.
		// settings.get: the host's settings as they apply to this project, and
		// whether the dashboard may change them here and host-wide (S-0105).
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
		// command, budget, the newest orchestrator, analyzer, and curator run,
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
		// as rebase (S-0867). all adds epics and tasks.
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
			done = perf.Track(ctx, "undone.read")
			boardUndone(r, repo, &v)
			done()
			done = perf.Track(ctx, "rebase.read")
			boardRebase(repo, &v)
			done()
			return mergequeue.OnBoard(ctx, r, repo, v, slog.Default()), nil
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
			if it.Type == workitem.Story && !it.Archived && mayUndo(repo.Flow(), it.Status) {
				done = perf.Track(ctx, "undone.read")
				out.UndoesMain = undoesMain(execx.Timed(ctx, execx.System{}), repo, it.ID)
				done()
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
			out := []map[string]any{}
			for _, th := range list {
				if in.All || th.Open() {
					out = append(out, threads.View(repo, th))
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
	for _, more := range []map[string]channel.Method{docMethods(), designMethods(), peopleMethods(now), searchMethods(), readMethods(now, host), componentMethods(host), writeMethods(Commands, now, host)} {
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
