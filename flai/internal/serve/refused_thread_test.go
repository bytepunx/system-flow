//go:build !windows

package serve

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// The default agent the operator saved on 2026-12-24 (I-0586), whose option
// for the explorer claude-code refuses, and the one that puts it right.
const (
	refusedDefault = "agent:\n  harness: claude-code\n  roles:\n    explore:\n      config:\n        effort: medium\n"
	rightDefault   = "agent:\n  harness: claude-code\n"
	exploreRefusal = "claude-code takes no config for role explore; it takes a model"
)

// refusedLab is an agentLab on claude-code, run by the lab's stub, with the
// plan, orchestrate, and curate actions on and the agent action off, so that a
// look starts no story's agent. Its launcher's clock moves only when the test
// moves it.
type refusedLab struct {
	*agentLab
	clock atomic.Int64
	orch  *orchestrator
	base  string // system-flow.yaml with no agent
}

func newRefusedLab(t *testing.T, agents string) *refusedLab {
	t.Helper()
	return refusedOn(t, providerLab(t), agents)
}

// refusedOn is a refusedLab on lab, its manifest's agent blocks agents.
func refusedOn(t *testing.T, on *agentLab, agents string) *refusedLab {
	t.Helper()
	lab := &refusedLab{agentLab: on}
	data, err := os.ReadFile(filepath.Join(lab.root, manifest.File))
	if err != nil {
		t.Fatal(err)
	}
	lab.base = string(data)
	lab.cfg.Enabled, lab.cfg.Plan, lab.cfg.Orchestrate, lab.cfg.Curate = false, true, true, true
	lab.clock.Store(time.Now().Unix())
	lab.o.Now = func() time.Time { return time.Unix(lab.clock.Load(), 0) }
	lab.agents(agents)
	lab.serveAgain()
	return lab
}

// agents writes the manifest with the agent blocks given, straight to the
// file, past the check of every write (ADR-0417 § 2).
func (lab *refusedLab) agents(blocks string) {
	lab.t.Helper()
	if err := os.WriteFile(filepath.Join(lab.root, manifest.File), []byte(lab.base+blocks), 0o644); err != nil {
		lab.t.Fatal(err)
	}
}

// serveAgain is flai serve starting again on the same folder.
func (lab *refusedLab) serveAgain() {
	lab.others = append(lab.others, lab.l)
	lab.l = newLauncher(lab.o, lab.l.entry)
	lab.orch = newOrchestrator(lab.o, lab.l.entry, lab.l)
}

// later moves the clock on two minutes, past the orchestrator's retry.
func (lab *refusedLab) later() { lab.clock.Add(120) }

// looks looks n times, two minutes apart.
func (lab *refusedLab) looks(n int) {
	for range n {
		lab.later()
		lab.l.look(context.Background(), false)
	}
}

// orchestrates starts the orchestrator as flai serve does, for a reason.
func (lab *refusedLab) orchestrates() {
	lab.t.Helper()
	lab.later()
	if _, err := lab.o.Dir.updateReasonQueue(lab.root, func(q *reasonQueue) { q.add(lab.o.Now(), threadReason) }); err != nil {
		lab.t.Fatal(err)
	}
	lab.orch.look(context.Background())
}

// allRefused has the orchestrator, the planner, and the curator started, each
// refused for the explorer's option.
func (lab *refusedLab) allRefused() {
	lab.t.Helper()
	lab.orchestrates()
	_, planErr := lab.plan(lab.epic.ID)
	_, curateErr := lab.curate("")
	st := lab.state()
	for who, run := range map[string]*AgentRun{"orchestrator": st.Orchestrator, "planner": st.Plans[lab.epic.ID], "curator": st.Curator} {
		if run == nil || run.Error != exploreRefusal || !run.OptionRefused || run.PID != 0 {
			lab.t.Fatalf("the %s's start: %+v; want it refused for the explorer's option", who, run)
		}
	}
	if planErr == nil || curateErr == nil {
		lab.t.Fatalf("the refused starts gave %v and %v", planErr, curateErr)
	}
}

// refusedThreads are the threads on lab's system-flow.yaml, oldest first.
func (lab *refusedLab) refusedThreads() []*threads.Thread {
	lab.t.Helper()
	all, err := threads.For(lab.repo, manifest.File)
	if err != nil {
		lab.t.Fatal(err)
	}
	slices.SortFunc(all, func(a, b *threads.Thread) int { return strings.Compare(a.ID, b.ID) })
	return all
}

// thread is the one thread on lab's system-flow.yaml, flai serve's on the
// agents it cannot start, open or not, with that many entries.
func (lab *refusedLab) thread(when string, open bool, entries int) *threads.Thread {
	lab.t.Helper()
	all := lab.refusedThreads()
	if len(all) != 1 {
		lab.t.Fatalf("%s: %d threads on system-flow.yaml, want 1; logged:\n%s", when, len(all), lab.logged())
	}
	th := all[0]
	if th.Title != refusedThreadTitle || th.Opener() != "flai serve" || th.Open() != open || len(th.Entries()) != entries {
		lab.t.Fatalf("%s: the thread, open %v, with %d entries, want open %v with %d:\n%s", when, th.Open(), len(th.Entries()), open, entries, th.Body)
	}
	return th
}

// noThread fails the test if lab has a thread, or a record of one.
func (lab *refusedLab) noThread(when string) {
	lab.t.Helper()
	if all := lab.refusedThreads(); len(all) != 0 {
		lab.t.Fatalf("%s: %d threads, want none:\n%s", when, len(all), all[0].Body)
	}
	if _, err := os.Stat(lab.o.Dir.refusedThreadsFile()); !os.IsNotExist(err) {
		lab.t.Errorf("%s: refused-threads.json: %v, want none written", when, err)
	}
}

func (lab *refusedLab) logged() string {
	lab.logs.mu.Lock()
	defer lab.logs.mu.Unlock()
	return lab.logs.buf.String()
}

// recorded is what refused-threads.json holds for the lab's project.
func (lab *refusedLab) recorded() refusedThread {
	lab.t.Helper()
	all, err := lab.o.Dir.refusedThreads()
	if err != nil {
		lab.t.Fatal(err)
	}
	return all[lab.root]
}

// refusedNewest is th's newest entry.
func refusedNewest(th *threads.Thread) string {
	es := th.Entries()
	return es[len(es)-1].Text
}

// refusedListed is an entry's list with the lines given.
func refusedListed(lines ...string) string {
	return "What cannot be started now, each with the reason given:\n\n- " + strings.Join(lines, "\n- ")
}

// refusedLine is a strategic agent's line, refused for the explorer's option.
func refusedLine(who string) string { return who + ": `" + exploreRefusal + "`" }

// refusedStoryLine is a story's line, its block refused for the explorer's option.
func refusedStoryLine(id string) string {
	return "[" + id + "](/items/" + id + "), role explore config effort: `" + exploreRefusal + "`"
}

// refusedOption is a story's agent that holds the explorer's option.
func refusedOption() *manifest.Agent {
	return &manifest.Agent{Harness: harness.ClaudeCode, Roles: map[string]manifest.Role{"explore": {Config: map[string]string{"effort": "medium"}}}}
}

// I-0586, ADR-0417 § 5: with an option in the default agent that claude-code
// refuses, the orchestrator, the planner, and the curator fail to start, and
// one thread names all three with the adapter's reason. Later looks, a hundred
// more failed planner starts, and a restart of flai serve add nothing.
func TestOneThreadNamesEveryStrategicAgentRefusedForAnOption(t *testing.T) {
	lab := newRefusedLab(t, refusedDefault)
	lab.allRefused()
	journal := len(lab.entries())
	lab.looks(1)
	th := lab.thread("the first look", true, 1)
	want := "flai serve cannot start the agents listed below: strategic agents whose last start failed, and open stories whose agent holds an option its harness refuses.\n\n" +
		"- **A strategic agent** is put right on [Configuration › Agents](/settings/agents), in its own settings or in the project's default agent, which it falls back to. A harness that is disabled or not set up is put right on [Configuration › Harnesses](/settings/harnesses).\n" +
		"- **A story** is put right in the editor on its own page, by removing the option, or the sub-agent, its line names. A story keeps the agent it was made with, so a change of the default agent does not reach it.\n\n" +
		"flai serve adds an entry here when the list changes, and resolves this thread once nothing is left on it. An agent refused for an option leaves the list as soon as its harness takes its settings, and any other once it has started again.\n\n" +
		refusedListed(refusedLine("the planner"), refusedLine("the orchestrator"), refusedLine("the curator"))
	if got := refusedNewest(th); got != want {
		t.Errorf("the thread says:\n%s\nwant:\n%s", got, want)
	}
	rec := refusedThread{Thread: th.ID, Named: []refusedName{{"the planner", exploreRefusal}, {"the orchestrator", exploreRefusal}, {"the curator", exploreRefusal}}}
	if got := lab.recorded(); got.Thread != rec.Thread || !slices.Equal(got.Named, rec.Named) {
		t.Errorf("recorded %+v, want %+v", got, rec)
	}
	if es := lab.entries()[journal:]; len(es) != 1 || es[0].Method != "serve.look" || es[0].Outcome != "refused" || es[0].By != "flai serve" ||
		es[0].Detail != "opened "+th.ID+" on the agents that cannot be started as they are set: the planner, the orchestrator, the curator" {
		t.Errorf("journalled %+v, want the opening alone", es)
	}
	lab.looks(1)
	lab.thread("a second look", true, 1)

	story := lab.backlog("Planned", nil)
	for range 50 {
		lab.later()
		for _, item := range []string{lab.epic.ID, story} {
			if run, err := lab.plan(item); err == nil || run == nil || run.Error == "" {
				t.Fatalf("the planner for %s: %+v, %v; want its start refused", item, run, err)
			}
		}
	}
	lab.looks(1)
	lab.serveAgain()
	lab.looks(2)
	if again := lab.thread("a hundred more failed starts and a restart", true, 1); again.ID != th.ID {
		t.Errorf("the thread is %s, want %s", again.ID, th.ID)
	}
}

// ADR-0417 § 5: a story made with the refused default joins the list. The
// default put right takes the strategic agents off it with no start of theirs,
// and the thread, on another flai serve, names the story alone; once the
// story's option is removed the thread is resolved and forgotten.
func TestTheThreadNamesTheStoryLeftWithTheOptionThenIsResolved(t *testing.T) {
	lab := newRefusedLab(t, refusedDefault)
	lab.allRefused()
	lab.looks(1)
	id := lab.readyOn("Made meanwhile", refusedOption())
	lab.looks(2)
	want := "The list changed. New on it: " + id + ".\n\n" + refusedListed(refusedLine("the planner"), refusedLine("the orchestrator"), refusedLine("the curator"), refusedStoryLine(id))
	if got := refusedNewest(lab.thread("a story made with the option", true, 2)); got != want {
		t.Errorf("the entry says:\n%s\nwant:\n%s", got, want)
	}

	lab.agents(rightDefault)
	lab.serveAgain()
	lab.looks(2)
	want = "The list changed. No longer on it: the planner, the orchestrator, the curator.\n\n" + refusedListed(refusedStoryLine(id))
	if got := refusedNewest(lab.thread("the default put right", true, 3)); got != want {
		t.Errorf("the entry says:\n%s\nwant:\n%s", got, want)
	}

	lab.setAgent(id, &manifest.Agent{Harness: harness.ClaudeCode})
	lab.looks(2)
	want = "Resolved: Nothing is left on the list. Each strategic agent on it has started since, has settings its harness takes, or is turned off, and no open story's agent holds an option its harness refuses. Last on it: " + id + "."
	if got := refusedNewest(lab.thread("the story put right", false, 4)); got != want {
		t.Errorf("the entry says:\n%s\nwant:\n%s", got, want)
	}
	if got := lab.recorded(); got.Thread != "" {
		t.Errorf("recorded %+v once the thread was resolved, want nothing", got)
	}
}

// ADR-0417 § 5: a thread the operator resolved is followed by no other while
// the same list stands, nor when it loses a name, and by a new one once the
// list gains a name, one it lost before among them.
func TestAThreadTheOperatorResolvedIsFollowedOnlyByANewName(t *testing.T) {
	lab := newRefusedLab(t, refusedDefault)
	lab.allRefused()
	lab.looks(1)
	th := lab.thread("the first look", true, 1)
	lab.later()
	if _, err := threads.Resolve(lab.repo, th.ID, "alex", "seen", lab.o.Now()); err != nil {
		t.Fatal(err)
	}
	lab.looks(2)
	lab.serveAgain()
	lab.looks(1)
	lab.thread("the same list", false, 2)

	lab.cfg.Curate = false
	lab.looks(2)
	lab.thread("a name lost", false, 2)

	lab.cfg.Curate = true
	lab.looks(2)
	all := lab.refusedThreads()
	if len(all) != 2 || !all[1].Open() || all[1].Title != refusedThreadTitle || len(all[1].Entries()) != 1 {
		t.Fatalf("a name gained: %d threads, want a second, open, with one entry", len(all))
	}
	if got, want := refusedNewest(all[1]), refusedListed(refusedLine("the planner"), refusedLine("the orchestrator"), refusedLine("the curator")); !strings.HasSuffix(got, want) {
		t.Errorf("the new thread says:\n%s\nwant it to end:\n%s", got, want)
	}
	if got := lab.recorded(); got.Thread != all[1].ID {
		t.Errorf("recorded %+v, want %s", got, all[1].ID)
	}
}

// ADR-0417 § 5: a record lost, or that does not parse, finds the open thread
// by its title: it is kept as it is while its list stands, given the list when
// that changed, and resolved when nothing is left.
func TestALostRecordFindsTheRefusedThreadByItsTitle(t *testing.T) {
	for name, lose := range map[string]func(file string) error{
		"gone":     os.Remove,
		"unparsed": func(file string) error { return os.WriteFile(file, []byte("{not json"), 0o600) },
	} {
		t.Run(name, func(t *testing.T) {
			lab := newRefusedLab(t, refusedDefault)
			lab.allRefused()
			lab.looks(1)
			th := lab.thread("the first look", true, 1)
			lost := func() {
				t.Helper()
				if err := lose(lab.o.Dir.refusedThreadsFile()); err != nil {
					t.Fatal(err)
				}
			}
			lost()
			lab.looks(2)
			lab.thread("the same list", true, 1)
			if got := lab.recorded(); got.Thread != th.ID || len(got.Named) != 3 {
				t.Errorf("recorded %+v, want %s with its three names", got, th.ID)
			}
			if warned := strings.Contains(lab.logged(), "the record of the threads on agents that cannot be started could not be read"); warned != (name == "unparsed") {
				t.Errorf("warned of the record: %v; logged:\n%s", warned, lab.logged())
			}

			lost()
			lab.cfg.Curate = false
			lab.looks(2)
			if got, want := refusedNewest(lab.thread("a shorter list", true, 2)), "The list changed.\n\n"+refusedListed(refusedLine("the planner"), refusedLine("the orchestrator")); got != want {
				t.Errorf("the entry says:\n%s\nwant:\n%s", got, want)
			}

			if name == "gone" {
				return // with nothing to name and nothing recorded, no thread is read
			}
			lost()
			lab.agents(rightDefault)
			lab.looks(2)
			lab.thread("nothing left", false, 3)
			if got := lab.recorded(); got.Thread != "" {
				t.Errorf("recorded %+v, want nothing", got)
			}
		})
	}
}

// ADR-0417 § 5: a thread that cannot be opened, given an entry, or resolved is
// warned of, nothing is recorded as said that was not, and the next look tries
// again.
func TestARefusedThreadNotWrittenIsTriedAgain(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root writes past a folder's mode")
	}
	lab := newRefusedLab(t, refusedDefault)
	dir := threads.Dir(lab.repo)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	// failing looks once with the threads read-only, then again with them back
	failing := func(warned string, then func()) {
		t.Helper()
		before := lab.recorded()
		if err := os.Chmod(dir, 0o555); err != nil {
			t.Fatal(err)
		}
		lab.looks(1)
		if err := os.Chmod(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(lab.logged(), warned) {
			t.Errorf("not warned that %q:\n%s", warned, lab.logged())
		}
		if got := lab.recorded(); got.Thread != before.Thread || !slices.Equal(got.Named, before.Named) {
			t.Errorf("recorded %+v by a look that wrote nothing, want %+v", got, before)
		}
		then()
	}
	lab.allRefused()
	failing("the thread on agents that cannot be started could not be opened", func() {
		if all := lab.refusedThreads(); len(all) != 0 {
			t.Fatalf("%d threads, want none", len(all))
		}
		lab.looks(1)
		lab.thread("opened at the next look", true, 1)
	})
	lab.cfg.Curate = false
	failing("the thread on agents that cannot be started could not be given its changed list", func() {
		lab.thread("the entry not written", true, 1)
		lab.looks(1)
		lab.thread("the entry at the next look", true, 2)
	})
	lab.agents(rightDefault)
	failing("the thread on agents that cannot be started could not be resolved", func() {
		lab.thread("not resolved", true, 2)
		lab.looks(1)
		lab.thread("resolved at the next look", false, 3)
	})
}

// ADR-0417 § 5: a start the budget state holds records no run, so there is
// nothing to name.
func TestAStartHeldForTheBudgetOpensNoRefusedThread(t *testing.T) {
	lab := newRefusedLab(t, rightDefault)
	lab.budgetHeldOn(harness.ClaudeCode, lab.o.Now().Add(24*time.Hour))
	lab.orchestrates()
	if _, err := lab.plan(lab.epic.ID); err == nil {
		t.Fatal("the planner started while the budget state holds")
	}
	if st := lab.state(); st.Orchestrator != nil || len(st.Plans) != 0 {
		t.Fatalf("held starts recorded: %+v, %+v", st.Orchestrator, st.Plans)
	}
	lab.looks(2)
	lab.noThread("starts held for the budget")
}

// ADR-0417 § 5: a start that waits for its image job is not named, and one
// whose job failed is, with the step its reason names as the thread's action.
// Another that fails with a job of its own, for the same cause, adds nothing,
// and one held leaves the failed one named; the planner started at last
// resolves the thread.
func TestAStartIsNamedOnceItsImageJobFailsNotWhileItWaits(t *testing.T) {
	on, _ := roleContainerLab(t)
	lab := refusedOn(t, on, "agent:\n  harness: container\n")
	if err := os.WriteFile(filepath.Join(lab.outDir, "no-image"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	epic := lab.epic.ID
	held := func() {
		t.Helper()
		lab.later()
		// the HTTP MCP server, which the container reaches, is still running
		state := fmt.Sprintf(`{"pid": %d, "url": "http://127.0.0.1:4299/mcp", "updated": %q}`, os.Getpid(), lab.o.Now().UTC().Format(time.RFC3339))
		if err := os.WriteFile(filepath.Join(lab.root, ".flai-cache", MCPStateFile), []byte(state), 0o600); err != nil {
			t.Fatal(err)
		}
		if !lab.planInContainer(epic) || !lab.planRun(epic).imageHeld() {
			t.Fatalf("the planner's start is not held for its image job: %+v", lab.planRun(epic))
		}
	}
	failed := func(e *containerEnsure) {
		t.Helper()
		e.failWith(errors.New("no space left on device"))
		e.open()
		waitFor(t, "the planner's start failed", func() bool { return lab.planRun(epic).Error != "" })
	}
	first := containerImageJobs(lab.agentLab, true)
	held()
	lab.looks(2)
	lab.noThread("a start held for its image job")
	failed(first)
	lab.looks(1)
	th := lab.thread("its image job failed", true, 1)
	if got := refusedNewest(th); !strings.Contains(got, "- the planner: `the image job ") || !strings.Contains(got, "no space left on device") {
		t.Errorf("the thread says:\n%s", got)
	}
	if acts := th.Entries()[0].Actions; len(acts) != 1 || acts[0].Method != actions.MakeImages().Method {
		t.Errorf("the thread carries %+v, want the reason's Make the image", acts)
	}

	second := containerImageJobs(lab.agentLab, true)
	held()
	lab.looks(1)
	lab.thread("another start held", true, 1)
	failed(second)
	lab.looks(1)
	lab.thread("another failed for the same cause", true, 1)

	last := containerImageJobs(lab.agentLab, true)
	held()
	last.open()
	waitFor(t, "the planner started", func() bool { return lab.planRun(epic).PID != 0 })
	lab.looks(1)
	lab.thread("the planner started", false, 2)
}

// ADR-0417 § 5: a start that failed for another cause than an option, here a
// harness that is disabled, is named with its reason quoted, and stays named
// once the cause is gone until a later run of that agent starts.
func TestADisabledHarnessIsNamedUntilALaterRunStarts(t *testing.T) {
	lab := newRefusedLab(t, rightDefault)
	list := func(enabled bool) {
		lab.cfg.Listed = []config.NamedHarness{{Name: config.DefaultHarness, Type: harness.ClaudeCode, Enabled: enabled, HarnessHost: config.HarnessHost{Program: lab.stub}}}
	}
	list(false)
	lab.orchestrates()
	run := lab.state().Orchestrator
	if run == nil || run.Error == "" || run.OptionRefused {
		t.Fatalf("the orchestrator on a disabled harness: %+v; want it refused, for no option", run)
	}
	lab.looks(2)
	if got, want := refusedNewest(lab.thread("a disabled harness", true, 1)), refusedListed("the orchestrator: `"+run.Error+"`"); !strings.HasSuffix(got, want) {
		t.Errorf("the thread says:\n%s\nwant it to end:\n%s", got, want)
	}
	list(true)
	lab.looks(2)
	lab.thread("the harness enabled and nothing started", true, 1)
	lab.orchestrates()
	if run := lab.state().Orchestrator; run == nil || run.PID == 0 {
		t.Fatalf("the orchestrator did not start: %+v", run)
	}
	lab.looks(1)
	lab.thread("the orchestrator started", false, 2)
}

// ADR-0417 § 5: an agent the operator turned off, by its block or its host
// action, is not named, and leaves a thread that names it.
func TestAnAgentTurnedOffIsNotNamed(t *testing.T) {
	lab := newRefusedLab(t, refusedDefault)
	lab.allRefused()
	lab.agents(refusedDefault + "planning:\n  agent:\n    enabled: false\ndigest:\n  agent:\n    enabled: false\n")
	lab.cfg.Orchestrate = false
	lab.looks(2)
	lab.noThread("each turned off")
	lab.cfg.Orchestrate = true
	lab.looks(1)
	if got, want := refusedNewest(lab.thread("the orchestrator on", true, 1)), refusedListed(refusedLine("the orchestrator")); !strings.HasSuffix(got, want) {
		t.Errorf("the thread says:\n%s\nwant it to end:\n%s", got, want)
	}
	lab.cfg.Orchestrate = false
	lab.looks(1)
	lab.thread("the orchestrator off", false, 2)
}

// ADR-0417 § 5: a role the project defines is named once over all its items,
// while its own host action is on and its file is there.
func TestADefinedRoleThatCannotStartIsNamed(t *testing.T) {
	lab := newRefusedLab(t, refusedDefault)
	dir := filepath.Join(lab.root, "design", "workflows", "roles")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "reviewer.md")
	if err := os.WriteFile(file, []byte(reviewerRole), 0o644); err != nil {
		t.Fatal(err)
	}
	lab.cfg.RoleActions = map[string]bool{"review": true}
	for _, title := range []string{"One", "Two"} {
		if run, err := lab.runRole("reviewer", lab.backlog(title, nil)); err == nil || run == nil || !run.OptionRefused {
			t.Fatalf("the role's start: %+v, %v; want it refused for the option", run, err)
		}
	}
	lab.cfg.RoleActions = nil
	lab.looks(1)
	lab.noThread("the role's action off")
	lab.cfg.RoleActions = map[string]bool{"review": true}
	lab.looks(1)
	if got, want := refusedNewest(lab.thread("the role's action on", true, 1)), refusedListed(refusedLine("the role reviewer")); !strings.HasSuffix(got, want) {
		t.Errorf("the thread says:\n%s\nwant it to end:\n%s", got, want)
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	lab.looks(1)
	lab.thread("the role's file gone", false, 2)
}

// ADR-0417 § 5: a host configuration that cannot be read, which reads as every
// host action off, is warned of and leaves the thread as it is.
func TestAnUnreadableHostConfigurationLeavesTheRefusedThread(t *testing.T) {
	lab := newRefusedLab(t, refusedDefault)
	lab.allRefused()
	lab.looks(1)
	th := lab.thread("the first look", true, 1)
	was := lab.cfg
	lab.cfg = AgentConfig{}
	lab.l.checks = func(*workitem.Repo) (ChecksConfig, error) {
		return ChecksConfig{}, errors.New("config.json: unexpected end of JSON input")
	}
	lab.looks(1)
	lab.thread("the configuration not read", true, 1)
	if n := strings.Count(lab.logged(), `msg="refused thread: the host configuration could not be read`); n != 1 {
		t.Errorf("warned %d times, want once:\n%s", n, lab.logged())
	}
	if got := lab.recorded(); got.Thread != th.ID || len(got.Named) != 3 {
		t.Errorf("recorded %+v, want %s unchanged", got, th.ID)
	}
	lab.cfg, lab.l.checks = was, nil
	lab.looks(1)
	lab.thread("the configuration read again", true, 1)
}

// ADR-0417 § 5: a look with nothing to name and nothing recorded reads no
// thread and writes no record: an open thread of the title is left as it is.
func TestNothingRefusedReadsAndWritesNoThread(t *testing.T) {
	lab := newRefusedLab(t, rightDefault)
	if _, err := threads.New(lab.repo, threads.NewOptions{Title: refusedThreadTitle, On: manifest.File, Author: readyEmptyAuthor, Text: "stray", Now: lab.o.Now()}); err != nil {
		t.Fatal(err)
	}
	lab.looks(2)
	lab.thread("looks with nothing refused", true, 1)
	if _, err := os.Stat(lab.o.Dir.refusedThreadsFile()); !os.IsNotExist(err) {
		t.Errorf("refused-threads.json: %v, want none written", err)
	}
}

// The newest run of an agent is the newest over its items that started or
// could not be: one held is passed over for the run before it, and of two in
// one second the one that failed is told.
func TestTheNewestStartOfAStrategicAgent(t *testing.T) {
	failed := func(item, at string) *AgentRun {
		return &AgentRun{Item: item, Started: "2026-12-30T10:00:" + at + "Z", Error: "no"}
	}
	started := func(item, at string) *AgentRun {
		return &AgentRun{Item: item, Started: "2026-12-30T10:00:" + at + "Z", PID: 7}
	}
	held := &AgentRun{Item: "E-0001", Started: "2026-12-30T10:00:59Z", ImageHeld: true}
	old, late, ran := failed("E-0001", "01"), failed("E-0002", "02"), started("E-0003", "02")
	for name, c := range map[string]struct {
		runs, past []*AgentRun
		want       *AgentRun
	}{
		"none":                       {[]*AgentRun{nil}, nil, nil},
		"the newest over the items":  {[]*AgentRun{old, late}, nil, late},
		"a failure in the second":    {[]*AgentRun{ran, late}, nil, late},
		"held, with a run before it": {[]*AgentRun{held}, []*AgentRun{ran, old}, ran},
		"held, and never started":    {[]*AgentRun{held}, nil, nil},
		"a past run in the second":   {[]*AgentRun{ran}, []*AgentRun{late}, ran},
	} {
		if got := (strategicStart{runs: c.runs, past: c.past}).newest(); got != c.want {
			t.Errorf("%s: %+v, want %+v", name, got, c.want)
		}
	}
}
