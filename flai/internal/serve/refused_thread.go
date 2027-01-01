package serve

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/check"
	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/roles"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// The operator's thread on the agents flai serve cannot start (ADR-0417 § 5,
// I-0586). While a strategic agent's newest run could not be started, or an
// open story's own agent block holds an option its harness refuses, flai serve
// keeps one thread of its own open on system-flow.yaml in the project, naming
// each once with the reason. The launcher reconciles it at its look: it opens
// the thread, adds an entry when what it names changes, and resolves it once
// nothing is left. The record is refused-threads.json in the serve folder, by
// project root, with the thread's ID and what its newest entry names, so that
// neither another failed start for the same reason nor a restart writes
// anything, and a thread the operator resolved is followed by another only
// once there is something new to name.

// refusedThreadTitle is the title of the thread on the agents that cannot be
// started, fixed, so that a thread opened but not recorded is found by it
// rather than opened again.
var refusedThreadTitle = workitem.CleanTitle("flai serve cannot start some of this project's agents as they are set")

// refusedThreads is what refused-threads.json keeps: by project root, the
// thread flai serve opened in that project.
type refusedThreads map[string]refusedThread

// refusedThread is the thread flai serve opened, by ID, and what its newest
// entry names, or, once the operator resolved it, what was left of that.
type refusedThread struct {
	Thread string        `json:"thread"`
	Named  []refusedName `json:"named"`
}

// refusedName is one agent the thread names: a strategic agent, such as "the
// planner", or a story's ID; and why it is named, without what differs from
// one failed start to the next, so that two starts refused alike are one.
type refusedName struct {
	Name string `json:"name"`
	Why  string `json:"why"`
}

// refusedAgent is a refusedName as an entry says it: its line of the list, and
// the operator's steps its reason names.
type refusedAgent struct {
	refusedName
	line string
	acts []actions.Action
}

func (d Dir) refusedThreadsFile() string { return filepath.Join(string(d), "refused-threads.json") }

// refusedThreadsMu orders the read-modify-write of refused-threads.json by the
// launchers of one flai serve; an OS lock on the file orders it against
// another process.
var refusedThreadsMu sync.Mutex

// refusedThreads reads refused-threads.json; none kept is none recorded.
func (d Dir) refusedThreads() (refusedThreads, error) {
	out := refusedThreads{}
	data, err := os.ReadFile(d.refusedThreadsFile())
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("%s: %w; delete it, and flai serve keeps it afresh, finding its open threads by their title", d.refusedThreadsFile(), err)
	}
	return out, nil
}

// keepRefusedThread records rec as the thread of the project at root, and none
// when rec names no thread, leaving every other project's as the file holds
// it; a file that does not parse is replaced.
func (d Dir) keepRefusedThread(root string, rec refusedThread) error {
	refusedThreadsMu.Lock()
	defer refusedThreadsMu.Unlock()
	defer lockFile(d.refusedThreadsFile() + ".lock")()
	all, err := d.refusedThreads()
	if err != nil {
		all = refusedThreads{}
	}
	if rec.Thread == "" {
		delete(all, root)
	} else {
		all[root] = rec
	}
	return d.write(d.refusedThreadsFile(), all)
}

// noteRefusedThread reconciles, at a look, the project's thread on the agents
// that cannot be started with the runs recorded and with items, the open items
// the look read. A look that finds what the record says, nothing among it,
// reads no thread. A host configuration that cannot be read, which cfg cannot
// say, leaves the thread as it is. Every failure is warned of and the look
// goes on: what was not written is not recorded, so the next look tries again.
func (l *launcher) noteRefusedThread(repo *workitem.Repo, cfg AgentConfig, items map[string]*workitem.Item) {
	now := append(l.unstartable(repo, cfg), refusedStories(repo, cfg, items)...)
	names := namesOf(now)
	all, err := l.dir.refusedThreads()
	lost := err != nil
	if lost {
		l.warn("refused thread: the record of the threads on agents that cannot be started could not be read; they are found by their title", "path", l.dir.refusedThreadsFile(), "err", err)
	}
	was := all[l.entry.Root]
	if !lost && slices.Equal(names, was.Named) {
		return
	}
	if l.checks != nil {
		// cfg is empty, every host action off, when the configuration cannot be
		// read; the checks setting is read from the same file and says so
		if _, err := l.checks(repo); err != nil {
			l.warn("refused thread: the host configuration could not be read, so the thread on agents that cannot be started is left as it is", "err", err)
			return
		}
	}
	open, err := openRefusedThreads(repo)
	if err != nil {
		l.warn("refused thread: the threads on system-flow.yaml could not be read, so the one on agents that cannot be started is left as it is; the next look tries again", "err", err)
		return
	}
	th := open[was.Thread]
	if th == nil {
		th = openTitled(open, refusedThreadTitle)
	}
	keep, ok := l.writeRefusedThread(repo, th, was, now)
	if !ok {
		return
	}
	if err := l.dir.keepRefusedThread(l.entry.Root, keep); err != nil {
		l.warn("refused thread: the record of the threads on agents that cannot be started could not be kept; the next look finds the thread by its title", "path", l.dir.refusedThreadsFile(), "err", err)
	}
}

// writeRefusedThread has th, the project's open thread, nil when there is
// none, say what now names in place of was, and gives what to record: it
// resolves th once now is empty, adds an entry unless th's newest says the
// same list, and opens a thread when none is open and now names what was does
// not. ok is false when a thread could not be written, which is warned of.
func (l *launcher) writeRefusedThread(repo *workitem.Repo, th *threads.Thread, was refusedThread, now []refusedAgent) (keep refusedThread, ok bool) {
	names, at := namesOf(now), l.now()
	fresh := slices.ContainsFunc(names, func(n refusedName) bool { return !slices.Contains(was.Named, n) })
	keep = refusedThread{Thread: was.Thread, Named: names}
	switch {
	case len(now) == 0:
		if th != nil {
			if _, err := threads.Resolve(repo, th.ID, readyEmptyAuthor, refusedSettledText(was.Named), at); err != nil {
				l.warn("refused thread: the thread on agents that cannot be started could not be resolved; the next look tries again", "thread", th.ID, "err", err)
				return refusedThread{}, false
			}
			l.log("refused thread resolved", "thread", th.ID)
		}
		return refusedThread{}, true
	case th != nil:
		keep.Thread = th.ID
		if lastWrote(th, refusedList(now)) {
			return keep, true
		}
		if _, err := threads.ReplyWith(repo, th.ID, readyEmptyAuthor, refusedChangedText(was.Named, now), at, threads.Marks{Actions: actsOf(now)}); err != nil {
			l.warn("refused thread: the thread on agents that cannot be started could not be given its changed list; the next look tries again", "thread", th.ID, "err", err)
			return refusedThread{}, false
		}
		l.log("refused thread's list changed", "thread", th.ID, "named", strings.Join(whoOf(names), ", "))
	case fresh:
		th, err := threads.New(repo, threads.NewOptions{Title: refusedThreadTitle, On: manifest.File, Author: readyEmptyAuthor, Text: refusedThreadText(now), Now: at, Actions: actsOf(now)})
		if err != nil {
			l.warn("refused thread: the thread on agents that cannot be started could not be opened, so the operator is not told here; the next look tries again", "err", err)
			return refusedThread{}, false
		}
		keep.Thread = th.ID
		if l.record != nil {
			l.record(hostapi.Entry{At: at.UTC().Format(time.RFC3339), Action: hostapi.ActionAgent, Method: "serve.look", Project: l.entry.Key, Root: l.entry.Root, By: readyEmptyAuthor,
				Outcome: "refused", Detail: fmt.Sprintf("opened %s on the agents that cannot be started as they are set: %s", th.ID, strings.Join(whoOf(names), ", "))})
		}
		l.warn("agents cannot be started as they are set; a thread to the operator is opened", "thread", th.ID, "named", strings.Join(whoOf(names), ", "))
	}
	return keep, true
}

// openRefusedThreads are the open threads flai serve opened on the project's
// system-flow.yaml on agents that cannot be started, by ID.
func openRefusedThreads(repo *workitem.Repo) (map[string]*threads.Thread, error) {
	all, err := threads.For(repo, manifest.File)
	if err != nil {
		return nil, fmt.Errorf("read the threads on %s: %w; fix the thread file it names", manifest.File, err)
	}
	out := map[string]*threads.Thread{}
	for _, th := range all {
		if th.Open() && th.Opener() == readyEmptyAuthor && th.Title == refusedThreadTitle {
			out[th.ID] = th
		}
	}
	return out, nil
}

// strategicStart is one strategic agent as its starts read it: who it is, its
// newest run on each item, its past runs, whether its host action is on, its
// own block in the manifest, and the agent it starts with.
type strategicStart struct {
	who   string
	runs  []*AgentRun
	past  []*AgentRun
	on    func(run *AgentRun) bool
	block *manifest.Agent
	agent *manifest.Agent
}

// strategicStarts are the project's strategic agents: the planner, the
// orchestrator, the analyzer, the curator, and, by name, each role with a run
// under its own name, those the project defines, the merger, and the
// delegate. The operator's assistant is none: whoever asks it is told of a
// turn that could not start.
func strategicStarts(repo *workitem.Repo, cfg AgentConfig, st AgentState) []strategicStart {
	m := repo.Manifest
	action := func(on bool) func(*AgentRun) bool { return func(*AgentRun) bool { return on } }
	out := []strategicStart{
		{"the planner", slices.Collect(maps.Values(st.Plans)), st.PastPlans, action(cfg.Plan), m.Planning.Agent, m.PlanningAgent()},
		{"the orchestrator", []*AgentRun{st.Orchestrator}, st.PastOrchestrators, action(cfg.Orchestrate), m.Orchestration.Agent, m.OrchestrationAgent()},
		{"the analyzer", []*AgentRun{st.Analyzer}, st.PastAnalyzers, action(cfg.Analyze), m.Analysis.Agent, m.AnalysisAgent()},
		{"the curator", []*AgentRun{st.Curator}, st.PastCurators, action(cfg.Curate), m.Digest.Agent, m.DigestAgent()},
	}
	for _, name := range slices.Sorted(maps.Keys(st.Roles)) {
		s := strategicStart{"the role " + name, slices.Collect(maps.Values(st.Roles[name])), st.PastRoles[name], func(*AgentRun) bool {
			// a role whose file is gone, or does not load, is started by nothing
			f, err := definedRole(repo, name)
			return err == nil && cfg.RoleActions[f.Action]
		}, m.Roles[name].Agent, m.RoleAgent(name)}
		switch name {
		case roles.Merger:
			s.who, s.on = "the merger", func(run *AgentRun) bool {
				if run.Action == hostapi.ActionRebaseMerge {
					return cfg.RebaseMerge
				}
				return cfg.TemplateUpgrade
			}
		case roles.Delegate:
			s.who, s.on = "the delegate", action(cfg.Delegate)
		}
		out = append(out, s)
	}
	return out
}

// unstartable are the project's strategic agents whose newest run could not be
// started (newest), each once, over all its items, with the reason its start
// gave. One the operator turned off, by its block or its host action, is left
// out, and so is one refused for an option once its harness refuses nothing of
// the agent it starts with now.
func (l *launcher) unstartable(repo *workitem.Repo, cfg AgentConfig) []refusedAgent {
	var out []refusedAgent
	for _, s := range strategicStarts(repo, cfg, l.dir.AgentStates()[l.entry.Root]) {
		run := s.newest()
		if run == nil || run.Error == "" || !s.block.IsEnabled() || !s.on(run) {
			continue
		}
		if run.OptionRefused && len(harness.Refused(cfg.startAgent(s.agent), cfg.adapterType)) == 0 {
			continue
		}
		a := refusedAgent{refusedName: refusedName{Name: s.who, Why: stableError(run)}, line: s.who + ": " + quotedReason(run.Error)}
		if err := l.failedStarts[failedKey(run)]; err != nil && err.Error() == run.Error {
			a.acts = errorActs(err)
		}
		out = append(out, a)
	}
	return out
}

// newest is the newest run of s that started or could not be: a start held, for
// the budget, an image job, or the MCP server, is neither, so the run before it
// still says how s stands. Of two that began in one second on two items, the
// one that failed is told; a past run counts only when it is the newer.
func (s strategicStart) newest() *AgentRun {
	made := func(r *AgentRun) bool { return r != nil && (r.Error != "" || r.PID != 0) }
	var last *AgentRun
	for _, r := range s.runs {
		if made(r) && (last == nil || cmp.Or(cmp.Compare(r.Started, last.Started), boolCompare(r.Error != "", last.Error != ""), cmp.Compare(last.Item, r.Item)) > 0) {
			last = r
		}
	}
	for _, r := range s.past {
		if made(r) && (last == nil || r.Started > last.Started) {
			last = r
		}
	}
	return last
}

// boolCompare orders false before true.
func boolCompare(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return 1
	}
	return -1
}

// stableError is why run could not be started without its own item, session,
// and image job, which differ from one start refused for a reason to the next.
func stableError(run *AgentRun) string {
	why := run.Error
	for _, own := range []string{run.ImageJob, run.Session, run.Item} {
		if own != "" {
			why = strings.ReplaceAll(why, own, "...")
		}
	}
	return why
}

// adapterType is how a start under c resolves an agent's harness name to its
// adapter type (resolveHarness), a harness.Resolver: no name is the project's
// command when one is set, and claude-code otherwise (startAgent).
func (c AgentConfig) adapterType(name string) (string, bool) {
	if name == "" {
		name = config.DefaultHarnessType
		if c.commandSet() {
			name = harness.Command
		}
	}
	h, ok := c.resolveHarness(name)
	return h.kind, ok
}

// refusedStories are the options that the open stories among items hold in
// their own agent blocks and their harnesses refuse, as flai check lists them
// (check.RefusedStories), by story. A story is named whether or not the
// project's story agents are on: the option is refused either way.
func refusedStories(repo *workitem.Repo, cfg AgentConfig, items map[string]*workitem.Item) []refusedAgent {
	var own []*workitem.Item
	for _, id := range slices.Sorted(maps.Keys(items)) {
		if it := items[id]; it.Type == workitem.Story && it.Agent != nil {
			own = append(own, it)
		}
	}
	var out []refusedAgent
	for _, s := range check.RefusedStories(repo, own, cfg.adapterType) {
		for _, r := range s.Refusals {
			out = append(out, refusedAgent{
				refusedName: refusedName{Name: s.Item.ID, Why: r.Path() + ": " + r.Reason},
				line:        fmt.Sprintf("[%[1]s](/items/%[1]s), %[2]s: %[3]s", s.Item.ID, r.Path(), quotedReason(r.Reason)),
			})
		}
	}
	return out
}

// quotedReason is why, a reason a start gave, quoted in its own words on one
// line. In a code span it passes the project's lint whatever it holds, and a
// command in it, such as a disabled harness's refusal names, reads as what the
// start said, not as a step this thread gives.
func quotedReason(why string) string { return codeSpan(strings.Join(strings.Fields(why), " ")) }

// namesOf are what named names, as the record keeps them.
func namesOf(named []refusedAgent) []refusedName {
	var out []refusedName
	for _, a := range named {
		out = append(out, a.refusedName)
	}
	return out
}

// whoOf are the agents and stories names name, each once.
func whoOf(names []refusedName) []string {
	var out []string
	for _, n := range names {
		if !slices.Contains(out, n.Name) {
			out = append(out, n.Name)
		}
	}
	return out
}

// actsOf are the operator's steps that the reasons of named carry, each once.
func actsOf(named []refusedAgent) []actions.Action {
	var out []actions.Action
	for _, a := range named {
		for _, act := range a.acts {
			if !slices.ContainsFunc(out, func(o actions.Action) bool { return reflect.DeepEqual(o, act) }) {
				out = append(out, act)
			}
		}
	}
	return out
}

// refusedList is the list an entry ends with, so that lastWrote finds it: each
// agent and story named, with its reason.
func refusedList(named []refusedAgent) string {
	var b strings.Builder
	b.WriteString("What cannot be started now, each with the reason given:\n\n")
	for _, a := range named {
		b.WriteString("- " + a.line + "\n")
	}
	return b.String()
}

// refusedThreadText is the text of the thread on the agents named: what it
// lists, where the operator puts each right, when flai serve writes here again,
// and the list. It names no command: the pages carry the steps.
func refusedThreadText(named []refusedAgent) string {
	return "flai serve cannot start the agents listed below: strategic agents whose last start failed, and open stories whose agent holds an option its harness refuses.\n\n" +
		"- **A strategic agent** is put right on [Configuration › Agents](" + harness.AgentsPage + "), in its own settings or in the project's default agent, which it falls back to. A harness that is disabled or not set up is put right on [Configuration › Harnesses](" + harness.HarnessesPage + ").\n" +
		"- **A story** is put right in the editor on its own page, by removing the option, or the sub-agent, its line names. A story keeps the agent it was made with, so a change of the default agent does not reach it.\n\n" +
		"flai serve adds an entry here when the list changes, and resolves this thread once nothing is left on it. An agent refused for an option leaves the list as soon as its harness takes its settings, and any other once it has started again.\n\n" +
		refusedList(named)
}

// refusedChangedText is the entry on a changed list: who left it, who is new
// on it, and whose reason is another than was said, was being what the thread
// named before, none when that is not known; and the list as it is now.
func refusedChangedText(was []refusedName, named []refusedAgent) string {
	names := namesOf(named)
	before, after := whoOf(was), whoOf(names)
	var left, fresh, other []string
	for _, who := range before {
		if !slices.Contains(after, who) {
			left = append(left, who)
		}
	}
	reasons := func(names []refusedName, who string) []refusedName {
		return slices.DeleteFunc(slices.Clone(names), func(n refusedName) bool { return n.Name != who })
	}
	for _, who := range after {
		switch {
		case !slices.Contains(before, who):
			fresh = append(fresh, who)
		case !slices.Equal(reasons(was, who), reasons(names, who)):
			other = append(other, who)
		}
	}
	text := "The list changed."
	if len(was) > 0 {
		for _, part := range []struct {
			says string
			who  []string
		}{{"No longer on it", left}, {"New on it", fresh}, {"On it for another reason", other}} {
			if len(part.who) > 0 {
				text += " " + part.says + ": " + strings.Join(part.who, ", ") + "."
			}
		}
	}
	return text + "\n\n" + refusedList(named)
}

// refusedSettledText is the resolving entry of the thread, once nothing is
// left to name: what that means, and who was last on the list, was, none when
// that is not known.
func refusedSettledText(was []refusedName) string {
	text := "Nothing is left on the list. Each strategic agent on it has started since, has settings its harness takes, or is turned off, and no open story's agent holds an option its harness refuses."
	if who := whoOf(was); len(who) > 0 {
		text += " Last on it: " + strings.Join(who, ", ") + "."
	}
	return text
}
