package serve

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/roles"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/upgrade"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// The template upgrade's merger (ADR-0398 §4): a built-in role behind the
// template-upgrade host action.
//
// flai upgrade start opens a session, whose state is
// .flai-cache/upgrade/session.json in the project's main checkout. The
// merger's watch, one per served project, looks every few seconds for an
// open session, a file read and nothing more while none is open, and starts
// the merger once for each session it finds while the host action is on: in
// the project's main checkout, with the merger's agent (roles.merger.agent
// over agent), its role file's definition and start prompt, the project's or
// the baseline flai carries (roles.Builtin), FLAI_ROLE=merge and
// FLAI_AGENT=merger, and the trigger asked, since the session's start is
// what asks for it. A session is told from another by its branch and when it
// started, and the merger has been started for it once a merger run is
// recorded that started in the session's second or after, whichever flai
// started it, so that a restart of flai serve does not start it again; a
// start the budget state holds records nothing and is made again at a later
// look. While the action is off the watch starts nothing, and a session
// still open when it is turned on is merged then. Merge starts one when the
// operator asks, through the same checks.
//
// Once the merger has been started for the session, each message on a
// block's conversation that is not the merger's own asks for a run, as
// ADR-0398 §4, §6 have it: the watch starts the merger again, once no run is
// running, when the last message on a block's conversation is someone
// else's and was said in or after the second the newest merger run started,
// so that a message the last run saw and left unanswered asks for nothing,
// and a restart of flai serve asks nothing again for it. The watch also
// keeps, per block, how many messages it held when it last asked, so that
// each message asks for one run at most. One run answers every block
// awaiting it. The run starts a new harness session, as every defined role's
// run does: roleRun resumes none.
//
// Its run is recorded, judged, journalled under the template-upgrade action,
// and settled as a defined role's run is (roleRun), in serve/agents.json
// under roles, by its name, merger, on no item; its log is beside the
// others' under that name, and its activity is logged in
// wip/agents/merger.md, which charges nothing. One merger runs per project
// at a time. It is no story's agent: the in-progress limit does not count
// it, and it holds no story back.
//
// The same watch starts the merger on a story's rebase merge (ADR-0400 §3),
// behind the rebase-merge host action: a story's rebase that stopped on
// conflicts flai could not settle, recorded under .flai-cache/merge/S-nnnn/
// in the main checkout. It starts the merger once for each round of each
// open merge, a round told from another by its story, when the merge
// started, and its number, and again for the blocks of the round whose
// conversation awaits it, by the template upgrade's rules: once per message,
// and never while a merger runs. Its run is the same role in the same main
// checkout, given the story's merge as its inputs, the story, its worktree,
// the round, and the round's conflicting paths, which its start prompt
// names, and FLAI_MERGE_STORY, by which flai guard holds it to those paths
// of that story's worktree. It records the story as Merge and is journalled
// under the rebase-merge action. A merger run recorded for the story that
// started in the round's stop's second or after, the newest or one of its
// role's past runs, holds off a second start for the round, so that a
// restart of flai serve does not start it again. One merger runs per
// project at a time, for the session or for one story's merge: the watch
// looks at the session first, and starts one run at most per look.
//
// Once every file of a round is approved, the watch asks, as flai, a rebase
// and resolve of a story that waits before the validating lane, once per
// round and whatever thread holds the story, while its rebase waits in its
// worktree: the job's flai stream sync continues the rebase and its
// close-out runs over the result, with the story kept where it waits
// (ADR-0401 §3, lookContinuations). It asks the same, once per round and
// while the rebase-merge action is off too, for a merge of such a story that
// the merger can no longer settle: the job hands its rebase to the story's
// agent (ADR-0428 §1, §2, lookStalled).
//
// MergerCanRun is what the places that rebase a story ask before they record
// a rebase merge (ADR-0400 §1, §6): whether flai serve serves the project,
// the rebase-merge action is on, and the merger's agent can be started.

// mergerWatchEvery is how often the merger's watch looks for a new session.
const mergerWatchEvery = 2 * time.Second

// Merge starts the merger in project e for its open template upgrade
// session, with trigger as what started it, TriggerAsked for the operator's
// asking, and returns its run as recorded. It is refused, as a *Refused,
// while mergerCheck refuses it, and while the budget state of the merger's
// provider holds its start, with nothing recorded. It does not wait for the
// merger: the serving flai settles the run once its process is gone.
func Merge(ctx context.Context, o Options, e Entry, trigger string) (*AgentRun, error) {
	ms, err := mergerCheck(o, e)
	if err != nil {
		return nil, err
	}
	l := newLauncher(o, e)
	l.handOver = true
	if err := l.budgetRefusal(ms.cfg, ms.agent); err != nil {
		return nil, err
	}
	if _, held := l.merge(ctx, ms, trigger); held != nil {
		return nil, l.budgetRefused(*held)
	}
	run := mergerRun(o.Dir.AgentStates()[e.Root])
	if run == nil {
		return nil, fmt.Errorf("the merger's run was not recorded in %s", o.Dir.agents())
	}
	if run.Error != "" {
		return run, l.notStarted(run)
	}
	return run, nil
}

// mergerRun is the newest merger run st records, nil before the first.
func mergerRun(st AgentState) *AgentRun { return st.Roles[roles.Merger][""] }

// mergerRunFor is the newest merger run st records for story's rebase merge,
// or, for story "", for a template upgrade session: the newest run, else the
// newest of the merger's past runs that names it as Merge; nil when none
// does.
func mergerRunFor(st AgentState, story string) *AgentRun {
	if run := mergerRun(st); run != nil && run.Merge == story {
		return run
	}
	for _, run := range st.PastRoles[roles.Merger] {
		if run != nil && run.Merge == story {
			return run
		}
	}
	return nil
}

// mergerStart is what the merger is started with once the checks pass: the
// operator's say, its role file, the session it merges or the story's
// rebase merge it settles, and its agent.
type mergerStart struct {
	cfg     AgentConfig
	file    roles.Role
	session *upgrade.Session     // the template upgrade session; nil for a story's merge
	rebase  *upgrade.RebaseMerge // the story's rebase merge; nil for the session
	agent   *manifest.Agent
}

// mergerCheck makes the checks before the merger is started in project e for
// its template upgrade session, and returns what it is started with. It is
// refused, as a *Refused, while the template-upgrade host action is off,
// while no template upgrade session is open, while a merger runs for the
// project, naming it, while its manifest turns roles.merger.agent off, and
// when nothing can start it; a session, a project, or a role file that
// cannot be read is an error.
func mergerCheck(o Options, e Entry) (mergerStart, error) { return mergerCheckFor(o, e, "") }

// mergerCheckFor is mergerCheck for story's rebase merge, or, for story "",
// for the template upgrade session (ADR-0400 §3): for a story it is refused
// while the rebase-merge host action is off and while no rebase merge is
// open for the story, and otherwise for the same reasons, and the role file
// it answers names the rebase-merge action, under which its run is
// journalled. A refusal for a host action that is off carries the
// operator's Turn on for it, and one for no session open the operator's
// Start the template upgrade (ADR-0402).
func mergerCheckFor(o Options, e Entry, story string) (mergerStart, error) {
	var cfg AgentConfig
	if o.Agent != nil {
		cfg = o.Agent(e.Root)
	}
	var ms mergerStart
	switch {
	case story == "" && !cfg.TemplateUpgrade:
		return mergerStart{}, actionOffRefusal(hostapi.ActionTemplateUpgrade, "the merger merges no template upgrade session")
	case story == "":
		s, err := upgrade.Load(e.Root)
		if errors.Is(err, upgrade.ErrNoSession) {
			start := actions.StartTemplateUpgrade()
			return mergerStart{}, withActions(refused("no template upgrade session is open in this project, and the merger merges one: **%s** opens one", start.Label), start)
		}
		if err != nil {
			return mergerStart{}, err
		}
		ms.session = s
	case !cfg.RebaseMerge:
		return mergerStart{}, actionOffRefusal(hostapi.ActionRebaseMerge, "the merger settles no rebase merge")
	default:
		m, err := upgrade.LoadRebase(e.Root, story)
		if errors.Is(err, upgrade.ErrNoRebaseMerge) {
			return mergerStart{}, refused("no rebase merge is open for %s in this project, and the merger settles one: a rebase of %s that stops on conflicts flai cannot settle records one", story, story)
		}
		if err != nil {
			return mergerStart{}, err
		}
		ms.rebase = m
	}
	if run := mergerRun(o.Dir.AgentStates()[e.Root]); run.running() {
		return mergerStart{}, refused("the merger is already running for this project (%s, pid %d, started %s; log %s); one merger runs per project at a time", startedBy(run), run.PID, run.Started, run.Log)
	}
	f, agent, err := mergerAgent(o, e.Root, cfg)
	if err != nil {
		return mergerStart{}, err
	}
	if ms.rebase != nil {
		f.Action = hostapi.ActionRebaseMerge
	}
	ms.cfg, ms.file, ms.agent = cfg, f, agent
	return ms, nil
}

// rebaseMergeOff is why the merger cannot run on a story's rebase merge while
// the rebase-merge host action is off, as MergerCanRun says it to the story's
// agent and to the place that rebases: it names no command, since turning the
// action on is the operator's step, which the merger's refusal carries.
var rebaseMergeOff = "the rebase-merge host action is off for this project"

// mergerAgent is the merger's role file in the project at root, the
// project's or the baseline flai carries, and the agent it is started with,
// cfg's say over roles.merger.agent; refused, as a *Refused, while the
// manifest turns roles.merger.agent off and when nothing can start it. A
// project or a role file that cannot be read is an error.
func mergerAgent(o Options, root string, cfg AgentConfig) (roles.Role, *manifest.Agent, error) {
	repo, err := openRepo(o, root)
	if err != nil {
		return roles.Role{}, nil, err
	}
	f, _, err := roles.Builtin(repo.Root, repo.Manifest.Layout["design"], roles.Merger)
	if err != nil {
		return roles.Role{}, nil, err
	}
	if err := agentOff("the merger", "roles."+roles.Merger+".agent", repo.Manifest.Roles[roles.Merger].Agent); err != nil {
		return roles.Role{}, nil, err
	}
	// flai's built-in default when nothing names a harness and no command is
	// set (ADR-0261)
	agent := cfg.startAgent(repo.Manifest.RoleAgent(roles.Merger))
	if err := cfg.refuseUnstartable("the merger", agent); err != nil {
		return roles.Role{}, nil, err
	}
	return f, agent, nil
}

// MergerCanRun says whether the merger can run now for a story's rebase
// merge in the project whose main checkout is root, and, when it cannot,
// why, in words that end with what turns it on (ADR-0400 §1, §6). It cannot
// while no flai serve runs on this host under o.Dir, or the one that runs
// does not serve the project, read from the state flai serve writes there
// every few seconds; while the rebase-merge host action is off for the
// project, as o.Agent says; while the project's manifest turns
// roles.merger.agent off; and while nothing can start the merger's agent,
// such as the command harness with no command set; a project or a role file
// that cannot be read says so. A merger running now does not keep it from
// running: the merge waits for its turn. A place that rebases a story
// records a rebase merge only while it can, and keeps today's behaviour
// otherwise. Inside flai serve the first check passes, since flai serve
// writes its own state.
func MergerCanRun(o Options, root string) (bool, string) {
	now := time.Now
	if o.Now != nil {
		now = o.Now
	}
	st, alive := o.Dir.ReadStatus(now())
	switch {
	case !alive:
		return false, "flai serve is not running on this host, and it starts the merger: flai serve start, or flai host start"
	case !servesRoot(st, root):
		return false, fmt.Sprintf("the flai serve running on this host (pid %d) does not serve the project at %s, and it starts the merger: flai serve project add %s", st.PID, root, root)
	}
	var cfg AgentConfig
	if o.Agent != nil {
		cfg = o.Agent(root)
	}
	why := mergerOut(o, root, cfg)
	return why == "", why
}

// servesRoot says whether the flai serve whose state is st serves the
// project whose main checkout is root: whether it keeps a connection for
// it, by root as given or with its links resolved.
func servesRoot(st Status, root string) bool {
	if _, ok := st.Connections[root]; ok {
		return true
	}
	real, err := filepath.EvalSymlinks(root)
	if err != nil {
		return false
	}
	for served := range st.Connections {
		if other, err := filepath.EvalSymlinks(served); err == nil && other == real {
			return true
		}
	}
	return false
}

// merge starts the merger as ms says, records the run with trigger, journals
// it under its file's action, template-upgrade, or rebase-merge for a
// story's merge, and says whether it started, as a defined role's start does
// (roleRun). Its run on a story's merge is given the merge as its inputs and
// records the story. A start the budget state of its provider holds is not
// made and nothing is recorded: held is that state.
func (l *launcher) merge(ctx context.Context, ms mergerStart, trigger string) (started bool, held *Budget) {
	if m := ms.rebase; m != nil {
		return l.roleRun(ctx, ms.cfg, ms.file, "", ms.agent, mergeInputs(l.entry.Root, m), trigger, true, m.Story)
	}
	return l.roleRun(ctx, ms.cfg, ms.file, "", ms.agent, nil, trigger, true, "")
}

// mergeInputs are the inputs of the merger's run on the rebase merge m in
// the main checkout at root, which its start prompt names (ADR-0400 §3): the
// story; its worktree, from root when it lies below it; the round; and the
// round's conflicting paths, joined by commas, each marked pending until it
// is approved.
func mergeInputs(root string, m *upgrade.RebaseMerge) []harness.Input {
	worktree := m.Worktree
	if rel, err := filepath.Rel(root, worktree); err == nil && filepath.IsLocal(rel) {
		worktree = filepath.ToSlash(rel)
	}
	paths := make([]string, len(m.Files))
	for i, f := range m.Files {
		paths[i] = f.Path
		if f.Status != upgrade.StatusApproved {
			paths[i] += " (pending)"
		}
	}
	return []harness.Input{
		{Name: "story", Value: m.Story},
		{Name: "worktree", Value: worktree},
		{Name: "round", Value: strconv.Itoa(m.Round)},
		{Name: "paths", Value: strings.Join(paths, ", ")},
	}
}

// sessionKey tells one template upgrade session from another: its branch
// and when it started.
func sessionKey(s *upgrade.Session) string { return s.Branch + " " + s.StartedAt }

// roundKey tells one round of a story's rebase merge from another: the
// story, when its merge started, and the round's number.
func roundKey(m *upgrade.RebaseMerge) string {
	return m.Story + " " + m.StartedAt + " round " + strconv.Itoa(m.Round)
}

// mergedFor reports whether run, the newest merger run for the template
// upgrade session, was started for session s: in the second s started or
// after.
func mergedFor(run *AgentRun, s *upgrade.Session) bool { return startedSince(run, s.StartedAt) }

// startedSince reports whether run was started in the second at, RFC3339,
// or after; never for no run. Times that do not parse are compared as text.
func startedSince(run *AgentRun, at string) bool {
	if run == nil {
		return false
	}
	started, err1 := time.Parse(time.RFC3339, run.Started)
	opened, err2 := time.Parse(time.RFC3339, at)
	if err1 != nil || err2 != nil {
		return run.Started >= at
	}
	return !started.Before(opened.Truncate(time.Second))
}

// mergerWatch starts the merger once for each template upgrade session of
// one served project, and again for the messages on its blocks'
// conversations that await it, while the template-upgrade host action is
// on; and once for each round of each story's rebase merge, and again for
// the messages that await it on that round's blocks, while the rebase-merge
// host action is on.
type mergerWatch struct {
	o       Options
	e       Entry
	starter *launcher
	wg      *sync.WaitGroup
	every   time.Duration

	mu sync.Mutex
	// merged is the session, by sessionKey, the merger was last started
	// for, or seen started for; "" before the first.
	merged string
	// rounds are the rounds of stories' rebase merges, by roundKey, the
	// merger was started for, or seen started for.
	rounds map[string]bool
	// said are the refusals and holds logged, so that each is logged once.
	said map[string]bool
	// asked is how many messages each block's conversation held when the
	// watch last started the merger for it, by blockKey.
	asked map[string]int
	// continued are the rounds of stories' rebase merges, by roundKey, whose
	// continuation the watch asked for (ADR-0401 §3).
	continued map[string]bool
	// stalled are the rounds of stories' rebase merges, by roundKey, whose
	// rebase and resolve the watch asked for because the merge stalled
	// (ADR-0428 §2).
	stalled map[string]bool
}

// newMergerWatch is the merger's watch for project e, starting it with
// starter, the project's launcher.
func newMergerWatch(o Options, e Entry, starter *launcher, wg *sync.WaitGroup) *mergerWatch {
	return &mergerWatch{o: o, e: e, starter: starter, wg: wg, every: mergerWatchEvery, rounds: map[string]bool{}, said: map[string]bool{}, asked: map[string]int{},
		continued: map[string]bool{}, stalled: map[string]bool{}}
}

// start looks now and then every few seconds in the background until ctx
// ends.
func (w *mergerWatch) start(ctx context.Context) {
	w.wg.Add(1)
	go func() {
		defer w.wg.Done()
		for {
			w.look(ctx)
			select {
			case <-ctx.Done():
				return
			case <-time.After(w.every):
			}
		}
	}()
}

// look asks for the continuation of each story's rebase whose merge's round
// is approved (lookContinuations) and for the hand-over of each that has
// stalled (lookStalled), then starts the merger at most once: for
// the project's open template upgrade session while the template-upgrade
// host action is on (lookSession), else for a round of a story's rebase
// merge while the rebase-merge host action is on (lookRebases).
func (w *mergerWatch) look(ctx context.Context) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.lookContinuations()
	if w.o.Agent == nil {
		return
	}
	w.lookStalled()
	cfg := w.o.Agent(w.e.Root)
	if cfg.TemplateUpgrade && w.lookSession(ctx) {
		return
	}
	if cfg.RebaseMerge {
		w.lookRebases(ctx)
	}
}

// lookSession starts the merger for the project's open template upgrade
// session when the merger has not been started for that session, or, once
// it has, when a block's conversation awaits it and no merger runs
// (awaited), unless the checks refuse it, which is logged once and tried
// again at the next look, and says whether it started it. A start the
// budget state holds is logged once and made again at a later look.
func (w *mergerWatch) lookSession(ctx context.Context) bool {
	s, err := upgrade.Load(w.e.Root)
	if errors.Is(err, upgrade.ErrNoSession) {
		return false
	}
	if err != nil {
		w.once("template upgrade session not read", "err", err)
		return false
	}
	key := sessionKey(s)
	st := w.o.Dir.AgentStates()[w.e.Root]
	own := mergerRunFor(st, "")
	if key != w.merged && mergedFor(own, s) {
		w.merged = key
	}
	var wait []awaiting
	if key == w.merged {
		dir := filepath.Join(upgrade.StatePath(w.e.Root), upgrade.ConversationsDir)
		holds := func(path string) bool { return s.File(path) != nil }
		talk := func(path string, n int) ([]upgrade.Message, error) { return upgrade.Conversation(w.e.Root, path, n) }
		if wait = w.awaited(key, mergerRun(st), own, dir, holds, talk); len(wait) == 0 {
			return false
		}
	}
	ms, err := mergerCheck(w.o, w.e)
	if !w.checked(err, "session", key) {
		return false
	}
	if !w.started(ctx, ms, key, wait, "session", key) {
		return false
	}
	w.merged = key
	return true
}

// lookRebases starts the merger for the first round of a story's rebase
// merge, in the order of the stories' folders, that it has not been started
// for, or, once it has, whose blocks' conversations await it while no
// merger runs, as lookSession does for the session: a refusal is logged
// once and the round tried again at the next look, and a start the budget
// state holds is logged once and made again at a later look. One start at
// most is made per look.
func (w *mergerWatch) lookRebases(ctx context.Context) {
	merges, err := upgrade.RebaseMerges(w.e.Root)
	if err != nil {
		w.once("rebase merges not read", "err", err)
		return
	}
	st := w.o.Dir.AgentStates()[w.e.Root]
	for _, m := range merges {
		key := roundKey(m)
		own := mergerRunFor(st, m.Story)
		if !w.rounds[key] && startedSince(own, m.StoppedAt) {
			w.rounds[key] = true
		}
		var wait []awaiting
		if w.rounds[key] {
			store := upgrade.RebaseStore(w.e.Root, m.Story)
			dir := filepath.Join(upgrade.RebasePath(w.e.Root, m.Story), upgrade.ConversationsDir)
			holds := func(path string) bool { return m.File(path) != nil }
			talk := func(path string, n int) ([]upgrade.Message, error) { return upgrade.ConversationIn(store, path, n) }
			if wait = w.awaited(key, mergerRun(st), own, dir, holds, talk); len(wait) == 0 {
				continue
			}
		}
		ms, err := mergerCheckFor(w.o, w.e, m.Story)
		if !w.checked(err, "story", m.Story, "round", m.Round) {
			continue
		}
		if !w.started(ctx, ms, key, wait, "story", m.Story, "round", m.Round) {
			return
		}
		w.rounds[key] = true
		return
	}
}

// lookContinuations asks, as flai, a rebase and resolve of each story
// waiting before the validating lane whose rebase merge's round has every
// file approved, once per round (ADR-0401 §3), through
// askRebaseContinuation, which asks nothing while no rebase waits in the
// story's worktree or a job of the story runs or is asked for: such a round
// is looked at again at the next look. A thread on the story holds nothing
// here, since the job finishes a rebase already begun. A story in progress
// is its agent's to continue (ADR-0400 §4), and one in the lane the lane's.
// Merges or a project that cannot be read are logged once.
func (w *mergerWatch) lookContinuations() {
	merges, err := upgrade.RebaseMerges(w.e.Root)
	if err != nil {
		w.once("rebase merges not read for their continuation", "err", err)
		return
	}
	var repo *workitem.Repo
	for _, m := range merges {
		key := roundKey(m)
		if w.continued[key] || len(m.Files) == 0 || len(m.Pending()) > 0 {
			continue
		}
		if repo == nil {
			if repo, err = openRepo(w.o, w.e.Root); err != nil {
				w.once("project not read for the rebase merges' continuation", "err", err)
				return
			}
		}
		it, err := repo.Get(m.Story)
		if err != nil || !repo.Flow().WaitsBeforeLane(it.Type, it.Status) {
			continue
		}
		asked, why, err := askRebaseContinuation(w.o, w.e, m, fmt.Sprintf("every file of %s is approved, so flai serve asked for its rebase and resolve, which continues the rebase waiting in %s and closes %s out (ADR-0401 §3)",
			m.Waits(), m.Worktree, m.Story))
		switch {
		case err != nil:
			w.once("rebase continuation not asked", "story", m.Story, "round", m.Round, "err", err)
		case asked:
			w.continued[key] = true
		default:
			w.once("rebase continuation not asked yet", "story", m.Story, "round", m.Round, "reason", why)
		}
	}
}

// askRebaseContinuation asks, as flai, a rebase and resolve of the story of
// m, its rebase merge in project e, for the reason detail gives: its round
// has every file approved, so that the job's flai stream sync continues the
// rebase waiting in its worktree and its close-out runs over the result
// (ADR-0401 §3), or it has stalled, so that the job hands the rebase to the
// story's agent (ADR-0428 §2). It writes the story's request of kind
// closeout.KindResolve in the project's jobs folder, as lookBehind's
// askBehind writes one, and journals detail, that it asked and why.
// It answers whether it asked, and, when it did not, why: no rebase waits in
// the story's worktree, a job of the story runs, or a request of it waits or
// is held, which the caller asks again for later. A request it cannot write
// is an error. It does not judge the story's state or the merge's files: the
// caller does.
func askRebaseContinuation(o Options, e Entry, m *upgrade.RebaseMerge, detail string) (bool, string, error) {
	story := m.Story
	if !storygit.RebaseInProgress(gitOf(o), m.Worktree) {
		return false, fmt.Sprintf("no rebase waits in %s", m.Worktree), nil
	}
	cache := filepath.Join(e.Root, ".flai-cache")
	for _, read := range []func(string, string) (closeout.Job, bool, error){closeout.ReadJob, closeout.ReadStateJob} {
		if j, ok, err := read(cache, story); err != nil {
			return false, "", err
		} else if ok && j.Running() {
			return false, fmt.Sprintf("job %s of %s runs", j.ID, story), nil
		}
	}
	dir := closeout.Dir(cache)
	if requestWaits(dir, story) {
		return false, fmt.Sprintf("a request of %s waits", story), nil
	}
	now := time.Now
	if o.Now != nil {
		now = o.Now
	}
	at := now().UTC()
	req := closeout.Request{Story: story, Kind: closeout.KindResolve, By: autoResolveBy, At: at}
	err := os.MkdirAll(dir, 0o755)
	if err == nil {
		err = writeNewRequest(dir, req)
	}
	switch {
	case errors.Is(err, fs.ErrExist):
		return false, fmt.Sprintf("a request of %s waits", story), nil
	case err != nil:
		return false, "", fmt.Errorf("write %s's rebase and resolve request in %s: %w", story, dir, err)
	}
	if o.Host.Record != nil {
		o.Host.Record(hostapi.Entry{At: at.Format(time.RFC3339), Action: closeOutAction, Method: resolveMethod, Project: e.Key, Root: e.Root, By: autoResolveBy, Outcome: autoResolveAsked,
			Detail: detail})
	}
	if o.Logger != nil {
		o.Logger.Info("rebase continuation asked", "component", "serve", "root", e.Root, "story", story, "round", m.Round, "reason", detail)
	}
	return true, "", nil
}

// checked says whether err, what the checks before a start answered, lets
// the merger start, logging a refusal or an error once with args.
func (w *mergerWatch) checked(err error, args ...any) bool {
	var no *Refused
	switch {
	case errors.As(err, &no):
		w.once("merger not started", append(args, "reason", no.Why)...)
		return false
	case err != nil:
		w.once("merger not started", append(args, "err", err)...)
		return false
	}
	return true
}

// started starts the merger as ms says for the session or round key, and
// says whether it started: a start the budget state holds is logged once
// with args. Once started, it notes how many messages each block of wait
// held, and logs the blocks it was started for when there are any.
func (w *mergerWatch) started(ctx context.Context, ms mergerStart, key string, wait []awaiting, args ...any) bool {
	w.starter.mu.Lock()
	defer w.starter.mu.Unlock()
	if _, held := w.starter.merge(ctx, ms, TriggerAsked); held != nil {
		w.starter.heldOnce(w.said, "merger held", *held, args...)
		return false
	}
	for _, b := range wait {
		w.asked[b.key(key)] = b.said
	}
	if len(wait) > 0 {
		w.starter.log("merger started for the blocks whose conversation awaits it", append(args, "blocks", blocksSaid(wait))...)
	}
	return true
}

// awaited are the blocks of the session or round key whose conversation,
// under dir, awaits the merger and that the watch has not asked a run for
// since their last message, when latest, the newest merger run, is not
// running; none while it runs, since the run may answer them, or when the
// conversations cannot be read, which is logged once. A message awaits the
// merger when it was said in or after the second own, the newest merger run
// for the same session or story, started. holds says whether the session or
// round holds a path, and talk reads a block's conversation.
func (w *mergerWatch) awaited(key string, latest, own *AgentRun, dir string, holds func(string) bool, talk func(string, int) ([]upgrade.Message, error)) []awaiting {
	if latest.running() {
		return nil
	}
	since := ""
	if own != nil {
		since = own.Started
	}
	all, err := awaitingBlocks(dir, since, holds, talk)
	if err != nil {
		w.once("block conversations not read", "merge", key, "err", err)
		return nil
	}
	var out []awaiting
	for _, b := range all {
		if b.said > w.asked[b.key(key)] {
			out = append(out, b)
		}
	}
	return out
}

// awaiting is a block whose conversation awaits the merger: its file, its
// number as flai upgrade start, or the rebase's stop, left the file, and how
// many messages its conversation holds.
type awaiting struct {
	path  string
	block int
	said  int
}

// key is the block's key in the session or round, by sessionKey or
// roundKey, and its file and number.
func (b awaiting) key(session string) string {
	return fmt.Sprintf("%s\x00%s\x00%d", session, b.path, b.block)
}

// blocksSaid are the blocks as a log names them, <path> block <n>, joined
// by commas.
func blocksSaid(bs []awaiting) string {
	out := make([]string, len(bs))
	for i, b := range bs {
		out[i] = fmt.Sprintf("%s block %d", b.path, b.block)
	}
	return strings.Join(out, ", ")
}

// awaitingBlocks are the blocks whose conversations lie under dir, one
// <path>/<n>.jsonl each, whose last message is not the merger's and was
// said in or after the second since, when the newest merger run for the
// same session or story started ("" for none), sorted by path and block. A
// conversation of a path holds says the session or round does not hold, or
// whose file is not named <n>.jsonl, is passed over; one that talk cannot
// read is an error.
func awaitingBlocks(dir, since string, holds func(string) bool, talk func(string, int) ([]upgrade.Message, error)) ([]awaiting, error) {
	var out []awaiting
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) && p == dir {
			return filepath.SkipDir
		}
		if err != nil || d.IsDir() {
			return err
		}
		n, ok := conversationBlock(d.Name())
		if !ok {
			return nil
		}
		rel, err := filepath.Rel(dir, filepath.Dir(p))
		if err != nil {
			return err
		}
		path := filepath.ToSlash(rel)
		if !holds(path) {
			return nil
		}
		msgs, err := talk(path, n)
		if err != nil || len(msgs) == 0 {
			return err
		}
		if last := msgs[len(msgs)-1]; last.Author != roles.Merger && !saidBefore(last.At, since) {
			out = append(out, awaiting{path: path, block: n, said: len(msgs)})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read the block conversations under %s: %w", dir, err)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].path != out[j].path {
			return out[i].path < out[j].path
		}
		return out[i].block < out[j].block
	})
	return out, nil
}

// conversationBlock is the block number a conversation's file name,
// <n>.jsonl, gives, and whether it is one.
func conversationBlock(name string) (int, bool) {
	stem, ok := strings.CutSuffix(name, ".jsonl")
	n, err := strconv.Atoi(stem)
	return n, ok && err == nil && n > 0
}

// saidBefore reports whether a message said at at, RFC3339, was said before
// the second since started; never when since is "". Times that do not parse
// are compared as text.
func saidBefore(at, since string) bool {
	if since == "" {
		return false
	}
	said, err1 := time.Parse(time.RFC3339, at)
	started, err2 := time.Parse(time.RFC3339, since)
	if err1 != nil || err2 != nil {
		return at < since
	}
	return said.Before(started.Truncate(time.Second))
}

// once logs msg with args the first time they are seen: as a warning for an
// error, else as information.
func (w *mergerWatch) once(msg string, args ...any) {
	key := fmt.Sprint(append([]any{msg}, args...)...)
	if w.said[key] {
		return
	}
	w.said[key] = true
	for i := 0; i+1 < len(args); i += 2 {
		if args[i] == "err" {
			w.starter.warn(msg, args...)
			return
		}
	}
	w.starter.log(msg, args...)
}
