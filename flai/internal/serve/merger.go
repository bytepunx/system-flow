package serve

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/roles"
	"github.com/bytepunx/system-flow/flai/internal/upgrade"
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
		return run, errors.New(run.Why)
	}
	return run, nil
}

// mergerRun is the newest merger run st records, nil before the first.
func mergerRun(st AgentState) *AgentRun { return st.Roles[roles.Merger][""] }

// mergerStart is what the merger is started with once the checks pass: the
// operator's say, its role file, the session it merges, and its agent.
type mergerStart struct {
	cfg     AgentConfig
	file    roles.Role
	session *upgrade.Session
	agent   *manifest.Agent
}

// mergerCheck makes the checks before the merger is started in project e,
// and returns what it is started with. It is refused, as a *Refused, while
// the template-upgrade host action is off, while no template upgrade session
// is open, while a merger runs for the project, naming it, while its manifest
// turns roles.merger.agent off, and when nothing can start it; a session, a
// project, or a role file that cannot be read is an error.
func mergerCheck(o Options, e Entry) (mergerStart, error) {
	var cfg AgentConfig
	if o.Agent != nil {
		cfg = o.Agent(e.Root)
	}
	if !cfg.TemplateUpgrade {
		return mergerStart{}, refused("the template-upgrade host action is off for this project: flai serve enable template-upgrade")
	}
	s, err := upgrade.Load(e.Root)
	if errors.Is(err, upgrade.ErrNoSession) {
		return mergerStart{}, refused("no template upgrade session is open in this project, and the merger merges one: start one with flai upgrade start")
	}
	if err != nil {
		return mergerStart{}, err
	}
	if run := mergerRun(o.Dir.AgentStates()[e.Root]); run.running() {
		return mergerStart{}, refused("the merger is already running for this project (%s, pid %d, started %s; log %s); one merger runs per project at a time", startedBy(run), run.PID, run.Started, run.Log)
	}
	repo, err := openRepo(o, e.Root)
	if err != nil {
		return mergerStart{}, err
	}
	f, _, err := roles.Builtin(repo.Root, repo.Manifest.Layout["design"], roles.Merger)
	if err != nil {
		return mergerStart{}, err
	}
	if err := agentOff("the merger", "roles."+roles.Merger+".agent", repo.Manifest.Roles[roles.Merger].Agent); err != nil {
		return mergerStart{}, err
	}
	// flai's built-in default when nothing names a harness and no command is
	// set (ADR-0261)
	agent := cfg.startAgent(repo.Manifest.RoleAgent(roles.Merger))
	if err := cfg.refuseUnstartable("the merger", agent); err != nil {
		return mergerStart{}, err
	}
	return mergerStart{cfg: cfg, file: f, session: s, agent: agent}, nil
}

// merge starts the merger as ms says, records the run with trigger, journals
// it under the template-upgrade action, and says whether it started, as a
// defined role's start does (roleRun). A start the budget state of its
// provider holds is not made and nothing is recorded: held is that state.
func (l *launcher) merge(ctx context.Context, ms mergerStart, trigger string) (started bool, held *Budget) {
	return l.roleRun(ctx, ms.cfg, ms.file, "", ms.agent, nil, trigger, true)
}

// sessionKey tells one template upgrade session from another: its branch
// and when it started.
func sessionKey(s *upgrade.Session) string { return s.Branch + " " + s.StartedAt }

// mergedFor reports whether run, the newest merger run, was started for
// session s: in the second s started or after.
func mergedFor(run *AgentRun, s *upgrade.Session) bool {
	if run == nil {
		return false
	}
	started, err1 := time.Parse(time.RFC3339, run.Started)
	opened, err2 := time.Parse(time.RFC3339, s.StartedAt)
	if err1 != nil || err2 != nil {
		return run.Started >= s.StartedAt
	}
	return !started.Before(opened.Truncate(time.Second))
}

// mergerWatch starts the merger once for each template upgrade session of
// one served project, and again for the messages on its blocks'
// conversations that await it, while the template-upgrade host action is
// on.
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
	// said are the refusals and holds logged, so that each is logged once.
	said map[string]bool
	// asked is how many messages each block's conversation held when the
	// watch last started the merger for it, by blockKey.
	asked map[string]int
}

// newMergerWatch is the merger's watch for project e, starting it with
// starter, the project's launcher.
func newMergerWatch(o Options, e Entry, starter *launcher, wg *sync.WaitGroup) *mergerWatch {
	return &mergerWatch{o: o, e: e, starter: starter, wg: wg, every: mergerWatchEvery, said: map[string]bool{}, asked: map[string]int{}}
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

// look starts the merger for the project's open template upgrade session
// when the template-upgrade host action is on and the merger has not been
// started for that session, or, once it has, when a block's conversation
// awaits it and no merger runs (awaited), unless the checks refuse it, which
// is logged once and tried again at the next look. A start the budget state
// holds is logged once and made again at a later look.
func (w *mergerWatch) look(ctx context.Context) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.o.Agent == nil || !w.o.Agent(w.e.Root).TemplateUpgrade {
		return
	}
	s, err := upgrade.Load(w.e.Root)
	if errors.Is(err, upgrade.ErrNoSession) {
		return
	}
	if err != nil {
		w.once("template upgrade session not read", "err", err)
		return
	}
	key := sessionKey(s)
	run := mergerRun(w.o.Dir.AgentStates()[w.e.Root])
	if key != w.merged && mergedFor(run, s) {
		w.merged = key
	}
	var wait []awaiting
	if key == w.merged {
		if wait = w.awaited(s, run); len(wait) == 0 {
			return
		}
	}
	ms, err := mergerCheck(w.o, w.e)
	var no *Refused
	switch {
	case errors.As(err, &no):
		w.once("merger not started", "session", key, "reason", no.Why)
		return
	case err != nil:
		w.once("merger not started", "session", key, "err", err)
		return
	}
	w.starter.mu.Lock()
	defer w.starter.mu.Unlock()
	if _, held := w.starter.merge(ctx, ms, TriggerAsked); held != nil {
		w.starter.heldOnce(w.said, "merger held", *held, "session", key)
		return
	}
	w.merged = key
	for _, b := range wait {
		w.asked[b.key(key)] = b.said
	}
	if len(wait) > 0 {
		w.starter.log("merger started for the blocks whose conversation awaits it", "session", key, "blocks", blocksSaid(wait))
	}
}

// awaited are the blocks of session s whose conversation awaits the merger
// and that the watch has not asked a run for since their last message, when
// run, the newest merger run, is not running; none while it runs, since the
// run may answer them, or when the conversations cannot be read, which is
// logged once.
func (w *mergerWatch) awaited(s *upgrade.Session, run *AgentRun) []awaiting {
	if run.running() {
		return nil
	}
	since := ""
	if run != nil {
		since = run.Started
	}
	all, err := awaitingBlocks(w.e.Root, s, since)
	if err != nil {
		w.once("template upgrade conversations not read", "session", sessionKey(s), "err", err)
		return nil
	}
	key := sessionKey(s)
	var out []awaiting
	for _, b := range all {
		if b.said > w.asked[b.key(key)] {
			out = append(out, b)
		}
	}
	return out
}

// awaiting is a block whose conversation awaits the merger: its file, its
// number as flai upgrade start left the file, and how many messages its
// conversation holds.
type awaiting struct {
	path  string
	block int
	said  int
}

// key is the block's key in session, by sessionKey, and its file and
// number.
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

// awaitingBlocks are the blocks of session s, in the main checkout at root,
// whose conversation's last message is not the merger's and was said in or
// after the second since, when the newest merger run started ("" for none),
// sorted by path and block. A conversation of a path the session does not
// hold, or whose file is not named <n>.jsonl, is passed over; one that
// cannot be read is an error.
func awaitingBlocks(root string, s *upgrade.Session, since string) ([]awaiting, error) {
	dir := filepath.Join(upgrade.StatePath(root), upgrade.ConversationsDir)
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
		if s.File(path) == nil {
			return nil
		}
		talk, err := upgrade.Conversation(root, path, n)
		if err != nil || len(talk) == 0 {
			return err
		}
		if last := talk[len(talk)-1]; last.Author != roles.Merger && !saidBefore(last.At, since) {
			out = append(out, awaiting{path: path, block: n, said: len(talk)})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read the template upgrade's block conversations under %s: %w", dir, err)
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
