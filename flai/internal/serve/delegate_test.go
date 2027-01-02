package serve

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/ledger"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/preferences"
	"github.com/bytepunx/system-flow/flai/internal/roles"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// delegateLab is an agentLab with the delegate host action on, the
// delegate's launcher on a clock the test moves, and a story for its threads.
// Its command is a stub that writes its role and its FLAI_REASONS to
// reasons-<pid>, prints the file stream when there is one, waits
// while held, and exits with the code in the file exit when there is one.
type delegateLab struct {
	*agentLab
	clock *labClock
	d     *delegate
	story string
}

func newDelegateLab(t *testing.T) *delegateLab {
	t.Helper()
	return delegateOn(t, newAgentLab(t))
}

func delegateOn(t *testing.T, on *agentLab) *delegateLab {
	t.Helper()
	lab := &delegateLab{agentLab: on, clock: &labClock{at: time.Date(2026, 11, 2, 10, 5, 0, 0, time.UTC)}}
	stub, d := filepath.Join(lab.outDir, "delegate-agent"), lab.outDir
	script := "#!/bin/sh\n" +
		"printf '%s\\n%s\\n' \"$FLAI_ROLE as $FLAI_AGENT\" \"$FLAI_REASONS\" > \"" + d + "/writing-$$\"\n" +
		"mv \"" + d + "/writing-$$\" \"" + d + "/reasons-$$\"\n" +
		"[ -f \"" + d + "/stream\" ] && cat \"" + d + "/stream\"\n" +
		"while [ -f \"" + d + "/hold\" ]; do sleep 0.05; done\n" +
		"code=0\n[ -f \"" + d + "/exit\" ] && code=$(cat \"" + d + "/exit\")\n" +
		"touch \"" + d + "/ended-$$\"\n" +
		"exit \"$code\"\n"
	if err := os.WriteFile(stub, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	lab.cfg.Command, lab.cfg.Enabled, lab.cfg.Delegate = []string{stub}, false, true
	lab.o.Now = lab.clock.now
	lab.story = lab.backlog("Asked about", nil)
	lab.serveAgain()
	return lab
}

// serveAgain is flai serve starting on the project, again after the first.
func (lab *delegateLab) serveAgain() {
	was := lab.l
	lab.others = append(lab.others, was)
	lab.l = newLauncher(lab.o, was.entry)
	lab.l.mcpBound, lab.l.mcpPoll = was.mcpBound, was.mcpPoll
	lab.d = newDelegate(lab.o, was.entry, lab.l)
}

// after moves the clock on by d and looks.
func (lab *delegateLab) after(d time.Duration) {
	lab.clock.add(d)
	lab.d.look(context.Background())
}

// due looks now, and again once coalesce has passed.
func (lab *delegateLab) due() {
	lab.after(0)
	lab.after(manifest.DefaultCoalesce)
}

// hour moves the clock to the next time of the delegate's default schedule,
// and looks then and once coalesce has passed.
func (lab *delegateLab) hour() {
	now := lab.clock.now()
	lab.after(now.Truncate(time.Hour).Add(time.Hour).Sub(now))
	lab.after(manifest.DefaultCoalesce)
}

// asks opens a thread by author on the lab's story, awaiting the operator.
func (lab *delegateLab) asks(author, title string) string {
	lab.t.Helper()
	return lab.opens(threads.NewOptions{Title: title, On: lab.story, Author: author, Text: "Operator: which way?"})
}

func (lab *delegateLab) opens(opt threads.NewOptions) string {
	lab.t.Helper()
	opt.Now = lab.clock.now()
	th, err := threads.New(lab.repo, opt)
	if err != nil {
		lab.t.Fatal(err)
	}
	return th.ID
}

// says has author write on thread.
func (lab *delegateLab) says(thread, author string, marks threads.Marks) {
	lab.t.Helper()
	if _, err := threads.ReplyWith(lab.repo, thread, author, "This way.", lab.clock.now(), marks); err != nil {
		lab.t.Fatal(err)
	}
}

// starts is how many runs of the delegate were started.
func (lab *delegateLab) starts() int {
	n := 0
	for _, e := range lab.entries() {
		if e.Action == hostapi.ActionDelegate && e.Method == MethodRole && strings.HasPrefix(e.Detail, "started ") {
			n++
		}
	}
	return n
}

// wants fails the test unless n runs were started so far.
func (lab *delegateLab) wants(when string, n int) {
	lab.t.Helper()
	if got := lab.starts(); got != n {
		lab.t.Fatalf("%s: %d runs started, want %d; kept %+v; logged:\n%s", when, got, n, lab.queue(), lab.logText())
	}
}

// last is the delegate's newest run.
func (lab *delegateLab) last() *AgentRun { return lab.state().Roles[roles.Delegate][""] }

// told fails the test unless the newest run was told the threads, and no
// other, each as its reason's line, in role decide. An ID that ends in
// asOverrule is told as an overrule.
func (lab *delegateLab) told(when string, ids ...string) {
	lab.t.Helper()
	path := filepath.Join(lab.outDir, "reasons-"+strconv.Itoa(lab.last().PID))
	waitFor(lab.t, when+": the delegate stub ran", func() bool { _, err := os.Stat(path); return err == nil })
	data, _ := os.ReadFile(path)
	want := []string{"decide as delegate"}
	for _, id := range ids {
		if on, ok := strings.CutSuffix(id, asOverrule); ok {
			want = append(want, "overrule on "+on+", where nothing is to be decided: the operator reversed your decision and gave no preference, so write the one their answer shows with flai preference add, or none when no rule holds beyond that thread: "+lab.threadNow(on).Title)
			continue
		}
		want = append(want, "thread "+id+" awaits the operator: "+lab.threadNow(id).Title)
	}
	if got := strings.Split(strings.TrimRight(string(data), "\n"), "\n"); !slices.Equal(got, want) {
		lab.t.Errorf("%s: the run was told\n%q, want\n%q", when, got, want)
	}
}

// ends lets the stubs go, waits until flai serve has recorded their ends, and
// fails the test unless the newest run ended as outcome.
func (lab *delegateLab) ends(outcome string) *AgentRun {
	lab.t.Helper()
	lab.settle()
	run := lab.last()
	if run == nil || run.Ended == "" || run.Outcome != outcome {
		lab.t.Fatalf("the run ended as %+v, want %s", run, outcome)
	}
	return run
}

// fails has the stubs started from now on exit 1.
func (lab *delegateLab) fails() { lab.put("exit", "1") }

func (lab *delegateLab) put(name, data string) {
	lab.t.Helper()
	if err := os.WriteFile(filepath.Join(lab.outDir, name), []byte(data), 0o644); err != nil {
		lab.t.Fatal(err)
	}
}

// works has the stubs started from now on end well.
func (lab *delegateLab) works() {
	_ = os.Remove(filepath.Join(lab.outDir, "exit"))
	_ = os.Remove(filepath.Join(lab.outDir, "stream"))
}

// queue is the state of each thread the delegate's queue holds.
func (lab *delegateLab) queue() map[string]string {
	all, _ := lab.o.Dir.delegateQueues()
	out := map[string]string{}
	for id, t := range all[lab.root].Threads {
		out[id] = t.State
	}
	return out
}

// holds fails the test unless the delegate's queue holds thread in state, ""
// for not at all.
func (lab *delegateLab) holds(when, thread, state string) {
	lab.t.Helper()
	if got := lab.queue()[thread]; got != state {
		lab.t.Errorf("%s: %s is %q in the queue, want %q", when, thread, got, state)
	}
}

// unwritten returns a check that thread's file is as it is now, and that the
// thread awaits the operator.
func (lab *delegateLab) unwritten(thread string) func(when string) {
	lab.t.Helper()
	before, err := os.ReadFile(lab.threadNow(thread).Path)
	if err != nil {
		lab.t.Fatal(err)
	}
	return func(when string) {
		lab.t.Helper()
		th := lab.threadNow(thread)
		now, err := os.ReadFile(th.Path)
		if err != nil || string(now) != string(before) {
			lab.t.Errorf("%s: %s was written (%v):\n%s", when, thread, err, now)
		}
		if _, _, ok := awaitsOperator(lab.repo, th); !ok {
			lab.t.Errorf("%s: %s no longer awaits the operator", when, thread)
		}
	}
}

// answering is the manifest's settings that let the orchestrator answer
// threads as mode.
func answering(mode string) string {
	return "orchestration:\n  permissions:\n    answer_threads: " + mode + "\n"
}

// roleFile writes the project's delegate.md: the baseline's with old replaced
// by new.
func (lab *delegateLab) roleFile(old, new string) {
	lab.t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "roles", "baseline", roles.Delegate+".md"))
	if err != nil {
		lab.t.Fatal(err)
	}
	if !strings.Contains(string(data), old) {
		lab.t.Fatalf("the baseline's role file holds no %q", old)
	}
	dir := filepath.Join(lab.root, "design", "workflows", "roles")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		lab.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, roles.Delegate+".md"), []byte(strings.Replace(string(data), old, new, 1)), 0o644); err != nil {
		lab.t.Fatal(err)
	}
}

// ADR-0433 §2: a run starts for each row of the condition's table, at once or
// once roles.delegate.after has passed, and for no other thread.
func TestTheDelegateIsStartedForEachThreadOfItsCondition(t *testing.T) {
	t.Parallel()
	const at, later, never = "at once", "after the wait", "never"
	plain := func(lab *delegateLab) string { return lab.asks("planner-"+lab.story, "Which way") }
	recommended := func(by string) func(*delegateLab) string {
		return func(lab *delegateLab) string {
			id := plain(lab)
			lab.says(id, by, threads.Marks{Recommendation: true})
			return id
		}
	}
	answered := func(lab *delegateLab) string {
		id := plain(lab)
		lab.says(id, "alex", threads.Marks{})
		return id
	}
	cancelled := func(lab *delegateLab) string {
		id := plain(lab)
		if _, err := lab.repo.Transition(lab.storyNow(lab.story), workitem.Cancelled, "alex", "Not wanted.", lab.clock.now()); err != nil {
			lab.t.Fatal(err)
		}
		return id
	}
	for name, c := range map[string]struct {
		mode  string // answer_threads, "" for not set
		off   bool   // the orchestrator's host action
		opens func(lab *delegateLab) string
		want  string
	}{
		"another's recommendation": {mode: "recommend", opens: recommended("orchestrator"), want: at},
		"its own recommendation":   {mode: "recommend", opens: recommended("delegate"), want: later},
		"a permission prompt": {mode: "recommend", want: at, opens: func(lab *delegateLab) string {
			by := "planner-" + lab.story
			return lab.opens(threads.NewOptions{Title: "Allow Write .mcp.json?", On: lab.story, Author: by, Text: by + " asks to Write `.mcp.json`."})
		}},
		"a waiver": {mode: "recommend", want: at, opens: func(lab *delegateLab) string {
			return lab.opens(threads.NewOptions{Title: "Waive it", On: lab.story, Author: "agent-" + lab.story, Text: "Please.", AskWaiver: []int{1}})
		}},
		"the orchestrator's own": {mode: "recommend", want: at, opens: func(lab *delegateLab) string {
			return lab.asks("orchestrator", "May I")
		}},
		"any other":                         {mode: "recommend", opens: plain, want: later},
		"any other, answers autonomous":     {mode: "autonomous", opens: plain, want: later},
		"any other, the orchestrator off":   {mode: "recommend", off: true, opens: plain, want: at},
		"any other, answer_threads off":     {mode: "off", opens: plain, want: at},
		"any other, answer_threads not set": {opens: plain, want: at},
		"one that awaits another":           {opens: answered, want: never},
		"one on a cancelled story":          {opens: cancelled, want: never},
		"one resolved, the orchestrator its opener": {mode: "recommend", want: never, opens: func(lab *delegateLab) string {
			id := lab.asks("orchestrator", "May I")
			if _, err := threads.Resolve(lab.repo, id, "alex", "Yes.", lab.clock.now()); err != nil {
				lab.t.Fatal(err)
			}
			return id
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			lab := newDelegateLab(t)
			lab.cfg.Orchestrate = !c.off
			if c.mode != "" {
				lab.manifestAdds(answering(c.mode))
			}
			it := lab.storyNow(lab.story)
			data, _ := os.ReadFile(it.Path)
			if err := os.WriteFile(it.Path, []byte(strings.Replace(string(data), "- [x] works", "- [ ] works", 1)), 0o644); err != nil {
				t.Fatal(err)
			}
			id := c.opens(lab)
			lab.due()
			if c.want == at {
				lab.wants("coalesce after it was asked", 1)
				lab.told("the run", id)
				if run := lab.ends(OutcomeWorked); run.Trigger != "thread "+id || run.Action != hostapi.ActionDelegate {
					t.Errorf("the run %+v, want it started by the thread, under the delegate action", run)
				}
				return
			}
			lab.wants("coalesce after it was asked", 0)
			lab.after(manifest.DefaultDelegateAfter - manifest.DefaultCoalesce - time.Second) // before the next hour
			lab.after(0)
			lab.wants("a second before the wait ends", 0)
			lab.after(time.Second)
			lab.after(manifest.DefaultCoalesce)
			if c.want == later {
				lab.wants("once the wait has ended", 1)
				lab.told("the run", id)
				return
			}
			lab.hour()
			lab.wants("once the schedule came round", 0)
			if len(lab.queue()) != 0 {
				t.Errorf("the queue holds %v, want nothing", lab.queue())
			}
		})
	}
}

// ADR-0433 §3: one run takes every thread queued, and those queued while it
// goes wait for the next, each run told its own.
func TestTheDelegatesThreadsGoToOneRunAtATime(t *testing.T) {
	t.Parallel()
	lab := newDelegateLab(t)
	lab.hold()
	one := lab.asks("planner-"+lab.story, "First")
	lab.after(0)
	lab.clock.add(10 * time.Second)
	two := lab.asks("curator", "Second")
	lab.after(0)
	lab.wants("before coalesce has passed since the first", 0)
	lab.after(20 * time.Second)
	lab.wants("coalesce after the first", 1)
	lab.told("the first run", one, two)
	first := lab.last()

	three := lab.asks("analyzer", "Third")
	lab.due()
	lab.after(time.Minute)
	lab.wants("while the run goes", 1)
	lab.holds("while the run goes", one, delegateTaken)
	lab.holds("while the run goes", three, delegateQueued)
	lab.ends(OutcomeWorked)
	lab.after(0)
	lab.wants("once it ended", 2)
	lab.told("the second run", three)
	if run := lab.ends(OutcomeWorked); run.Session == first.Session || run.Trigger != "thread "+three {
		t.Errorf("the second run %+v", run)
	}
	lab.due()
	lab.hour()
	lab.wants("with nothing new", 2)
}

// ADR-0433 §3: a thread asked while flai serve was down is taken once: after
// a run that ends well the schedule starts nothing for it, over another
// restart too, until it has a new entry.
func TestAThreadMissedWhileServeWasDownIsTakenOnce(t *testing.T) {
	t.Parallel()
	for name, trigger := range map[string]string{"the baseline's triggers": "", "the schedule alone": "  - {event: thread, when: awaits-delegate}\n"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			lab := newDelegateLab(t)
			if trigger != "" {
				lab.roleFile(trigger, "")
			}
			lab.after(0) // it served the project before it stopped
			id := lab.asks("planner-"+lab.story, "Missed")
			lab.clock.add(3 * time.Hour)
			lab.serveAgain()
			lab.due()
			if trigger != "" {
				// a role file whose trigger names no thread event starts
				// nothing for one until the schedule comes round
				lab.wants("before the schedule came round", 0)
				lab.hour()
			}
			lab.wants("once served again", 1)
			lab.told("the run", id)
			if run := lab.ends(OutcomeWorked); trigger != "" && run.Trigger != "schedule 0 * * * *" {
				t.Errorf("the run's trigger %q, want the schedule", run.Trigger)
			}
			lab.hour()
			lab.serveAgain()
			lab.hour()
			lab.wants("at the next rounds", 1)
			lab.holds("taken by a run that ended well", id, delegateDone)

			lab.says(id, "planner-"+lab.story, threads.Marks{})
			lab.hour()
			lab.wants("once it has a new entry", 2)
			lab.told("the second run", id)
		})
	}
}

// ADR-0433 §3: a run that started and failed, on its exit or on the usage
// limit, gives its threads back. They start no run by themselves; the
// schedule takes them again, a run a new thread starts takes them too, and
// one the operator answered meanwhile is let go. Nothing is written on them.
func TestARunThatFailedGivesItsThreadsBack(t *testing.T) {
	t.Parallel()
	failings := map[string]func(lab *delegateLab){
		"on its exit": func(lab *delegateLab) { lab.fails() },
		"on the usage limit": func(lab *delegateLab) {
			lab.fails()
			lab.put("stream", strings.Join(limitStream, "\n")+"\n")
		},
	}
	nexts := map[string]func(lab *delegateLab, one, two string) (want []string){
		"the schedule takes them": func(lab *delegateLab, one, two string) []string {
			lab.hour()
			return []string{one, two}
		},
		"the schedule of another flai serve takes them": func(lab *delegateLab, one, two string) []string {
			lab.serveAgain()
			lab.due()
			lab.wants("served again before the schedule", 1)
			lab.hour()
			return []string{one, two}
		},
		"a new thread's run takes them": func(lab *delegateLab, one, two string) []string {
			three := lab.asks("analyzer", "Third")
			lab.due()
			return []string{one, two, three}
		},
		"an answered one is let go": func(lab *delegateLab, one, two string) []string {
			lab.says(one, "alex", threads.Marks{})
			lab.hour()
			lab.holds("answered", one, "")
			return []string{two}
		},
	}
	for how, failing := range failings {
		for name, next := range nexts {
			t.Run(how+", "+name, func(t *testing.T) {
				t.Parallel()
				lab := newDelegateLab(t)
				one, two := lab.asks("planner-"+lab.story, "First"), lab.asks("curator", "Second")
				same := []func(string){lab.unwritten(one), lab.unwritten(two)}
				failing(lab)
				lab.due()
				lab.wants("the run that fails", 1)
				run := lab.ends(OutcomeFailed)
				if run.UsageLimited != (how == "on the usage limit") {
					t.Fatalf("the failed run %+v", run)
				}
				lab.works()
				_ = os.Remove(lab.o.Dir.budgetFile()) // as its limit reset
				lab.due()
				lab.after(time.Minute)
				lab.wants("with no new entry, before the schedule", 1)
				lab.holds("after the failure", one, delegateGiven)
				for _, check := range same {
					check("after the failure")
				}
				want := next(lab, one, two)
				lab.wants("the next run", 2)
				lab.told("the next run", want...)
				lab.ends(OutcomeWorked)
				lab.hour()
				lab.wants("after a run that ended well", 2)
			})
		}
	}
}

// A thread given back that has a new entry is a thread like any other: it
// starts a run again by itself.
func TestAThreadGivenBackStartsARunOnceItHasANewEntry(t *testing.T) {
	t.Parallel()
	lab := newDelegateLab(t)
	id := lab.asks("planner-"+lab.story, "First")
	lab.fails()
	lab.due()
	lab.ends(OutcomeFailed)
	lab.works()
	lab.says(id, "planner-"+lab.story, threads.Marks{})
	lab.due()
	lab.wants("once it has a new entry", 2)
	lab.told("the second run", id)
}

// ADR-0433 §3: a thread the operator answers between its queueing and the
// start is let go, and so is one answered after the look read it: each is
// read again just before the start, and none left starts nothing.
func TestAThreadAnsweredBeforeTheStartIsLetGo(t *testing.T) {
	t.Parallel()
	lab := newDelegateLab(t)
	one, two := lab.asks("planner-"+lab.story, "First"), lab.asks("curator", "Second")
	lab.after(0)
	lab.holds("once asked", one, delegateQueued)
	lab.says(one, "alex", threads.Marks{})
	lab.after(manifest.DefaultCoalesce)
	lab.wants("with one answered", 1)
	lab.told("the run", two)
	lab.holds("answered", one, "")
	lab.ends(OutcomeWorked)

	// answered after the look read the threads, as the start is made
	three := lab.asks("analyzer", "Third")
	lab.after(0)
	lab.says(three, "alex", threads.Marks{})
	repo, f, err := lab.d.project()
	if err != nil {
		t.Fatal(err)
	}
	before := len(lab.entries())
	lab.d.start(context.Background(), lab.cfg, repo, f)
	if lab.wants("with the only one answered", 1); len(lab.entries()) != before {
		t.Errorf("a start for no thread was journalled: %+v", lab.entries()[before:])
	}
	lab.holds("answered as the start is made", three, "")
	lab.due()
	if got := lab.queue(); len(got) != 1 || got[two] != delegateDone {
		t.Errorf("the queue keeps %v, want the one thread that awaits the operator", got)
	}
}

// ADR-0433 §1: while the host action is off nothing is queued; turning it off
// empties the queue, and turning it on takes the threads that await the
// operator then, those a run took before among them.
func TestTheDelegatesHostActionOffStartsNothing(t *testing.T) {
	t.Parallel()
	lab := newDelegateLab(t)
	lab.cfg.Delegate = false
	id := lab.asks("planner-"+lab.story, "First")
	lab.due()
	lab.hour()
	lab.wants("off", 0)
	if _, err := os.Stat(lab.o.Dir.delegateQueuesFile()); !os.IsNotExist(err) {
		t.Errorf("a queue was written while the action was off: %v", err)
	}
	lab.cfg.Delegate = true
	lab.after(0)
	lab.holds("turned on", id, delegateQueued)
	lab.cfg.Delegate = false
	lab.due()
	lab.hour()
	if lab.wants("turned off with a thread queued", 0); len(lab.queue()) != 0 {
		t.Errorf("turned off, the queue holds %v", lab.queue())
	}
	lab.cfg.Delegate = true
	lab.due()
	lab.wants("turned on again", 1)
	lab.ends(OutcomeWorked)
	lab.cfg.Delegate = false
	lab.after(0)
	lab.cfg.Delegate = true
	lab.due()
	lab.wants("turned off and on after it was taken", 2)
	lab.told("the second run", id)

	// turned off while a run goes, which ends and settles nothing
	lab.ends(OutcomeWorked)
	lab.hold()
	two := lab.asks("curator", "Second")
	lab.due()
	lab.wants("a second thread", 3)
	lab.cfg.Delegate = false
	lab.after(0)
	lab.ends(OutcomeWorked)
	if got := lab.queue(); len(got) != 0 {
		t.Errorf("off, a run's end left %v in the queue, %s among them", got, two)
	}
}

// ADR-0433 §3: a start that is refused, by the agent turned off or a harness
// that does not resolve, or that fails, writes nothing on a thread; it is
// logged, and the threads start no run by themselves until the schedule
// takes them again. Of an agent that cannot start the operator is told on
// flai serve's thread, as for every role, and not of one they turned off.
func TestADelegateThatCannotStartLeavesItsThreadsToTheSchedule(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		breaks func(lab *delegateLab)
		logged string
		told   bool
	}{
		"its agent off in the manifest": {
			breaks: func(lab *delegateLab) {
				lab.manifestAdds("roles:\n  delegate:\n    agent:\n      enabled: false\n")
			},
			logged: "delegate not started"},
		"a harness that does not resolve": {
			breaks: func(lab *delegateLab) {
				lab.manifestAdds("roles:\n  delegate:\n    agent:\n      harness: nowhere\n")
			},
			logged: "role could not be started", told: true},
		"a start that fails": {
			breaks: func(lab *delegateLab) { lab.cfg.Command = []string{filepath.Join(lab.outDir, "gone")} },
			logged: "role could not be started", told: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			lab := newDelegateLab(t)
			command := lab.cfg.Command
			was, err := os.ReadFile(filepath.Join(lab.root, manifest.File))
			if err != nil {
				t.Fatal(err)
			}
			c.breaks(lab)
			id := lab.asks("planner-"+lab.story, "First")
			unchanged := lab.unwritten(id)
			lab.due()
			lab.due()
			lab.after(5 * time.Minute)
			lab.wants("refused", 0)
			if n := lab.logged(c.logged); n != 1 {
				t.Errorf("%q logged %d times, want once:\n%s", c.logged, n, lab.logText())
			}
			unchanged("after the refusal")
			lab.holds("after the refusal", id, delegateGiven)

			lab.l.look(context.Background(), false)
			ons, err := threads.For(lab.repo, manifest.File)
			if err != nil || (len(ons) == 1) != c.told {
				t.Fatalf("%d threads to the operator on %s (%v), want one: %t", len(ons), manifest.File, err, c.told)
			}
			if c.told && !strings.Contains(ons[0].Body, "the delegate: ") {
				t.Errorf("the thread to the operator does not name the delegate:\n%s", ons[0].Body)
			}

			lab.cfg.Command = command
			if err := os.WriteFile(filepath.Join(lab.root, manifest.File), was, 0o644); err != nil {
				t.Fatal(err)
			}
			if c.told {
				if _, err := threads.Resolve(lab.repo, ons[0].ID, "alex", "Mended.", lab.clock.now()); err != nil {
					t.Fatal(err)
				}
			}
			lab.due()
			lab.wants("mended, before the schedule", 0)
			lab.hour()
			lab.wants("at the schedule", 1)
			lab.told("the run", id)
		})
	}
}

// A run that ends well having logged nothing itself has taken its threads: flai
// serve logs its activity itself, in a project that has neither a role file
// of the delegate's nor an activity document of its before, and only the
// project the delegate ran in lists it.
func TestADelegateRunThatLogsNothingHasTakenItsThreads(t *testing.T) {
	t.Parallel()
	lab := newDelegateLab(t)
	now := lab.clock.now()
	lab.put("stream", streamCall("s", "s-m1", now, 999)+"\n"+streamCall("s", "s-m2", now.Add(time.Minute), 999)+"\n"+streamFinal("Read one thread.", 2000, 0.5)+"\n")
	id := lab.asks("planner-"+lab.story, "First")
	if kinds, err := lab.repo.ActivityKinds(); err != nil || slices.Contains(kinds, roles.Delegate) {
		t.Fatalf("before its first run the project lists %v, %v", kinds, err)
	}
	lab.due()
	lab.ends(OutcomeWorked)
	lab.hour()
	lab.wants("at the next round", 1)
	lab.holds("after the run", id, delegateDone)
	a, err := lab.repo.Activity(roles.Delegate)
	if err != nil || len(a.Entries) != 1 || a.Entries[0].Trigger != "thread "+id {
		t.Errorf("the delegate's activity %+v, %v; want its run's, by what started it", a, err)
	}
	if kinds, err := lab.repo.ActivityKinds(); err != nil || !slices.Contains(kinds, roles.Delegate) {
		t.Errorf("after its first run the project lists %v, %v", kinds, err)
	}
	if n := lab.logged("role activity not logged"); n != 0 {
		t.Errorf("its activity was not logged:\n%s", lab.logText())
	}
}

// ADR-0433 §3: a start the budget state holds records nothing, is logged
// once, and keeps the threads queued, over a restart too; the first look once
// the state cleared starts one run for them and those queued since.
func TestABudgetHoldKeepsTheDelegatesThreads(t *testing.T) {
	t.Parallel()
	lab := newDelegateLab(t)
	lab.budgetHeldOn(harness.Command, lab.clock.now().Add(3*time.Hour))
	one := lab.asks("planner-"+lab.story, "First")
	unchanged := lab.unwritten(one)
	lab.due()
	lab.after(time.Minute)
	if n := lab.logged("delegate start held"); n != 1 || lab.last() != nil {
		t.Errorf("the hold logged %d times and recorded %+v, want once and nothing:\n%s", n, lab.last(), lab.logText())
	}
	lab.serveAgain()
	two := lab.asks("curator", "Second")
	lab.due()
	lab.wants("held", 0)
	lab.holds("held", one, delegateQueued)
	unchanged("held")
	lab.budgetCleared()
	lab.after(0)
	lab.wants("cleared", 1)
	lab.told("the run", one, two)
}

// A queue file that does not read is warned of once and replaced, as if the
// action had just been turned on: one run takes the threads that wait, and no
// more. While it cannot be written nothing starts.
func TestADelegateQueueThatDoesNotReadStartsOneRun(t *testing.T) {
	t.Parallel()
	lab := newDelegateLab(t)
	id := lab.asks("planner-"+lab.story, "First")
	lab.due()
	lab.ends(OutcomeWorked)
	file := lab.o.Dir.delegateQueuesFile()
	if err := os.WriteFile(file, []byte(`{"cut`), 0o600); err != nil {
		t.Fatal(err)
	}
	lab.due()
	lab.wants("the file replaced", 2)
	lab.told("the second run", id)
	lab.ends(OutcomeWorked)
	lab.hour()
	lab.wants("after it", 2)
	if n := strings.Count(lab.logText(), "delegate threads file not read"); n != 1 {
		t.Errorf("warned %d times, want once:\n%s", n, lab.logText())
	}

	// a folder in the file's place neither reads nor is written over
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(file, "in-the-way"), 0o700); err != nil {
		t.Fatal(err)
	}
	lab.due()
	lab.hour()
	lab.wants("while it cannot be written", 2)
	if n := lab.logged("delegate not started, since its threads cannot be kept"); n != 1 {
		t.Errorf("warned %d times, want once:\n%s", n, lab.logText())
	}
	if err := os.RemoveAll(file); err != nil {
		t.Fatal(err)
	}
	lab.due()
	lab.wants("once it can", 3)
}

// A run still going when flai serve starts again keeps its threads until it
// has ended, and its end then settles them; a run that was recorded as ended
// and not settled is settled by its outcome, or, when nobody saw its exit, by
// whether its log has its closing line, and one that was never recorded gives
// its threads back.
func TestADelegateRunIsSettledAfterARestart(t *testing.T) {
	t.Parallel()
	lab := newDelegateLab(t)
	id := lab.asks("planner-"+lab.story, "First")
	lab.put("stream", streamFinal("Read one thread.", 2000, 0.5)+"\n")
	lab.hold()
	lab.due()
	lab.serveAgain()
	lab.hour()
	lab.wants("while the run goes on", 1)
	lab.holds("while the run goes on", id, delegateTaken)
	lab.ends(OutcomeWorked)
	lab.hour()
	lab.wants("after its end", 1)

	session, log := lab.last().Session, filepath.Join(t.TempDir(), "run.log")
	cut := streamCall("s", "s-m1", lab.clock.now(), 999) + "\n"
	const gone = "no log"
	closed := cut + streamFinal("Read one thread.", 2000, 0.5) + "\n"
	erred := cut + strings.Replace(streamFinal("API Error: 500", 2000, 0.5), `"result",`, `"result","is_error":true,`, 1) + "\n"
	for name, c := range map[string]struct {
		session, outcome string
		exit             *int
		log, want        string
	}{
		"ended well":                      {session, OutcomeWorked, new(0), "", delegateDone},
		"failed":                          {session, OutcomeFailed, new(1), "", delegateGiven},
		"failed unseen":                   {session, OutcomeFailed, nil, closed, delegateGiven},
		"unseen, its log closed":          {session, OutcomeWorked, nil, closed, delegateDone},
		"unseen, its log cut off":         {session, OutcomeWorked, nil, cut, delegateGiven},
		"unseen, its log closed in error": {session, OutcomeWorked, nil, erred, delegateGiven},
		"unseen, its log gone":            {session, OutcomeWorked, nil, gone, delegateGiven},
		"unseen, with nothing in its log": {session, OutcomeWorked, nil, "", delegateGiven},
		"never recorded":                  {"another", OutcomeWorked, new(0), "", delegateGiven},
	} {
		if err := os.WriteFile(log, []byte(c.log), 0o644); err != nil {
			t.Fatal(err)
		}
		if c.log == gone {
			if err := os.Remove(log); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := lab.l.updateDelegate(false, func(q *delegateQueue) { q.Session = c.session; q.turn(lab.queue()[id], delegateTaken, delegateEnd{}) }); err != nil {
			t.Fatal(err)
		}
		lab.o.Dir.updateAgent(lab.root, func(s *AgentState) {
			run := s.Roles[roles.Delegate][""]
			run.Outcome, run.Exit, run.Log = c.outcome, c.exit, log
		})
		lab.after(0)
		lab.holds(name, id, c.want)
	}
	lab.wants("settled at a look", 1)
}

// A start held for the project's MCP server starts no other run while it
// waits, and reads its threads again when it goes on: one answered since is
// let go, and with none left nothing starts and no run is recorded.
func TestADelegateStartHeldReadsItsThreadsAgain(t *testing.T) {
	lab := delegateOn(t, mcpWaitLab(t, 30*time.Second))
	stub := lab.cfg.Command[0]
	lab.cfg.Harnesses[mcpAskingHarness] = harness.Host{Program: stub}
	lab.manifestAdds("roles:\n  delegate:\n    agent:\n      harness: " + mcpAskingHarness + "\n")
	held := func() {
		t.Helper()
		if run := lab.last(); !run.startHeld() {
			t.Fatalf("the start is not held: %+v\n%s", run, lab.logText())
		}
	}
	id := lab.asks("planner-"+lab.story, "First")
	lab.due()
	held()
	lab.hour()
	held()
	if n := lab.logged("agent start waits for the project's HTTP MCP server"); n != 1 {
		t.Errorf("held %d times, want once", n)
	}
	lab.says(id, "alex", threads.Marks{})
	lab.mcpUp()
	waitFor(t, "the held start was dropped", func() bool { return lab.last() == nil })
	lab.wants("with its thread answered", 0)

	if err := os.Remove(filepath.Join(lab.root, ".flai-cache", MCPStateFile)); err != nil {
		t.Fatal(err)
	}
	one, two := lab.asks("planner-"+lab.story, "Second"), lab.asks("curator", "Third")
	lab.due()
	held()
	lab.says(one, "alex", threads.Marks{})
	lab.mcpUp()
	waitFor(t, "the held start went on", func() bool { return lab.starts() == 1 })
	lab.told("the run", two)
}

// A thread the condition holds for only after a wait has the loop woken when
// the wait ends, and threads queued when coalesce has passed.
func TestTheDelegateWakesTheLoopWhenAThreadComesDue(t *testing.T) {
	t.Parallel()
	lab := newDelegateLab(t)
	woken := func(what string) {
		t.Helper()
		select {
		case <-lab.d.wake:
		case <-time.After(30 * time.Second):
			t.Fatalf("the loop was not woken for %s", what)
		}
	}
	lab.cfg.Orchestrate = true
	lab.manifestAdds(answering("recommend"))
	lab.asks("planner-"+lab.story, "First")
	lab.after(manifest.DefaultDelegateAfter - 20*time.Millisecond)
	lab.wants("before the wait has ended", 0)
	woken("the end of the wait")
	lab.after(20 * time.Millisecond)
	lab.after(manifest.DefaultCoalesce - 20*time.Millisecond)
	lab.wants("before coalesce has passed", 0)
	woken("the threads queued")
	lab.after(20 * time.Millisecond)
	lab.wants("coalesce after it came due", 1)
}

// A wait or a coalesce that does not parse is warned of once and read as its
// default, and roles.delegate.after: 0 waits for nothing.
func TestTheDelegatesWaitAsTheManifestSetsIt(t *testing.T) {
	t.Parallel()
	for after, want := range map[string]int{"0": 1, "1m": 0, "soon": 0} {
		lab := newDelegateLab(t)
		lab.cfg.Orchestrate = true
		lab.manifestAdds(answering("recommend") + "roles:\n  delegate:\n    after: " + after + "\n")
		lab.asks("planner-"+lab.story, "First")
		lab.due()
		lab.wants("after: "+after, want)
		lab.after(time.Minute)
		lab.after(manifest.DefaultCoalesce)
		if after == "1m" {
			want = 1
		}
		lab.wants("a minute on, after: "+after, want)
	}
}

// ADR-0433 §1: nobody starts the delegate by hand: a run asked for is refused
// with words that name its host action, whether that is on or off.
func TestTheDelegateIsNotStartedByHand(t *testing.T) {
	t.Parallel()
	lab := newDelegateLab(t)
	for _, on := range []bool{true, false} {
		lab.cfg.Delegate = on
		_, err := lab.runRole(roles.Delegate, "")
		refusalCarries(t, err, "the delegate host action on, and never by hand", actions.TurnOn(hostapi.ActionDelegate).Method, turnOnParams(hostapi.ActionDelegate), "flai ")
	}
	lab.wants("asked for by hand", 0)
	if lab.last() != nil {
		t.Errorf("a refused run was recorded: %+v", lab.last())
	}
}

// classesOff writes the manifest's roles.delegate.permissions anew, with only
// the classes given off.
func (lab *delegateLab) classesOff(classes ...string) {
	lab.t.Helper()
	path := filepath.Join(lab.root, manifest.File)
	data, err := os.ReadFile(path)
	if err != nil {
		lab.t.Fatal(err)
	}
	kept, _, _ := strings.Cut(string(data), "\nroles:\n")
	out := strings.TrimRight(kept, "\n") + "\nroles:\n  delegate:\n    permissions:\n      design: true\n"
	for _, c := range classes {
		out += "      " + c + ": false\n"
	}
	if err := os.WriteFile(path, []byte(out), 0o644); err != nil {
		lab.t.Fatal(err)
	}
}

// leaves has the delegate leave thread to the operator, a second later.
func (lab *delegateLab) leaves(thread string, opt threads.LeaveOptions) {
	lab.t.Helper()
	lab.clock.add(time.Second)
	if _, err := threads.LeaveToOperator(lab.repo, thread, opt, lab.clock.now()); err != nil {
		lab.t.Fatal(err)
	}
}

// needsCredential is a leave of a thread that needs a credential, and ofHost
// one of a thread whose class host is off.
var (
	needsCredential = threads.LeaveOptions{Credential: "A token that may push images."}
	ofHost          = threads.LeaveOptions{Classes: []string{"host"}, Reason: "It installs a package."}
)

// ADR-0433 §§ 2, 6, 7: a thread that needs a credential, one the delegate
// left, and one whose decision left the operator an act start no run: not at
// once, not after the wait, not when the schedule comes round, not once flai
// serve starts again, and not when another agent recommends on it.
func TestTheDelegateIsStartedForNoThreadThatIsTheOperators(t *testing.T) {
	t.Parallel()
	by := func(lab *delegateLab) string { return "planner-" + lab.story }
	left := func(opt threads.LeaveOptions) func(*delegateLab) string {
		return func(lab *delegateLab) string {
			id := lab.asks(by(lab), "Which way")
			lab.leaves(id, opt)
			return id
		}
	}
	for name, opens := range map[string]func(lab *delegateLab) string{
		"its opener says it needs a credential": func(lab *delegateLab) string {
			return lab.opens(threads.NewOptions{Title: "Push images", On: lab.story, Author: by(lab), Text: "Which token?", NeedsCredential: true})
		},
		"the delegate says it needs a credential": left(needsCredential),
		"left, about the delegate":                left(threads.LeaveOptions{Reason: "It asks to widen my own role file."}),
		"left, its class off":                     left(ofHost),
		"a permission prompt left, its class off": func(lab *delegateLab) string {
			id := lab.opens(threads.NewOptions{Title: "Allow Write .mcp.json?", On: lab.story, Author: by(lab), Text: by(lab) + " asks to Write `.mcp.json`."})
			lab.leaves(id, threads.LeaveOptions{})
			return id
		},
		"its act waits": func(lab *delegateLab) string {
			id := lab.asks("orchestrator", "May I")
			lab.clock.add(time.Second)
			if _, err := threads.Decide(lab.repo, id, threads.DecideOptions{Answer: "Buy it.", Verdict: "Buy it.", Act: "Order the host.", Classes: []string{"spend"}, Reason: "One is full."}, lab.clock.now()); err != nil {
				lab.t.Fatal(err)
			}
			return id
		},
	} {
		for _, mode := range []string{"off", "recommend"} {
			t.Run(name+", answer_threads "+mode, func(t *testing.T) {
				t.Parallel()
				lab := newDelegateLab(t)
				lab.cfg.Orchestrate = true
				lab.manifestAdds(answering(mode))
				lab.classesOff("host", "protected_paths")
				id := opens(lab)
				none := func(when string) {
					t.Helper()
					same := lab.unwritten(id)
					lab.due()
					lab.wants(when+", at once", 0)
					lab.after(manifest.DefaultDelegateAfter)
					lab.after(manifest.DefaultCoalesce)
					lab.wants(when+", after the wait", 0)
					lab.hour()
					lab.wants(when+", once the schedule came round", 0)
					if q := lab.queue(); len(q) != 0 {
						t.Errorf("%s: the queue holds %v, want nothing", when, q)
					}
					same(when)
				}
				none("as it is")
				lab.serveAgain()
				none("served again")
				if _, err := threads.ReplyWith(lab.repo, id, "reviewer", "allow, and go on.", lab.clock.now(), threads.Marks{Recommendation: true}); err != nil {
					t.Fatal(err)
				}
				none("recommended on")
			})
		}
	}
}

// ADR-0433 §2: a thread the delegate left for its classes is taken again, once,
// when the operator has turned the last of them on: at the next look, or at
// the first of a flai serve started since, and not by each scheduled run
// before.
func TestAThreadLeftForItsClassIsTakenOnceTheClassIsOn(t *testing.T) {
	t.Parallel()
	// leftAfterARun is a lab whose first run left its thread for two classes.
	leftAfterARun := func(t *testing.T) (*delegateLab, string) {
		lab := newDelegateLab(t)
		lab.classesOff("host", "spend")
		lab.hold()
		id := lab.asks("planner-"+lab.story, "Install it")
		lab.due()
		lab.wants("asked", 1)
		lab.leaves(id, threads.LeaveOptions{Classes: []string{"host", "spend"}, Reason: "It buys and installs a host."})
		lab.ends(OutcomeWorked)
		lab.hour()
		lab.hour()
		lab.wants("left, both classes off", 1)
		return lab, id
	}
	t.Run("at the next look", func(t *testing.T) {
		t.Parallel()
		lab, id := leftAfterARun(t)
		lab.classesOff("spend")
		lab.due()
		lab.hour()
		lab.wants("one of two classes on", 1)
		lab.classesOff()
		lab.due()
		lab.wants("both on", 2)
		lab.told("the second run", id)
		if run := lab.ends(OutcomeWorked); run.Trigger != "thread "+id {
			t.Errorf("the second run's trigger %q, want the thread", run.Trigger)
		}
		lab.hour()
		lab.wants("taken once", 2)
		lab.classesOff("host")
		lab.hour()
		lab.classesOff()
		lab.hour()
		lab.wants("turned off and on again after it was taken", 2)
	})
	t.Run("at the first look of a flai serve started since", func(t *testing.T) {
		t.Parallel()
		lab, id := leftAfterARun(t)
		lab.classesOff()
		lab.clock.add(3 * time.Hour)
		lab.serveAgain()
		lab.due()
		lab.wants("served again", 2)
		lab.told("the second run", id)
		lab.ends(OutcomeWorked)
		lab.serveAgain()
		lab.hour()
		lab.wants("served once more", 2)
	})
	t.Run("turned off and on again with no run between", func(t *testing.T) {
		t.Parallel()
		lab, id := leftAfterARun(t)
		lab.classesOff()
		lab.after(0)
		lab.holds("turned on", id, delegateQueued)
		lab.classesOff("host")
		lab.due()
		lab.wants("turned off before the run", 1)
		lab.holds("turned off before the run", id, "")
		lab.classesOff()
		lab.due()
		lab.wants("turned on again", 2)
		lab.ends(OutcomeWorked)
		lab.hour()
		lab.wants("taken once", 2)
	})
}

// ADR-0433 §6: once the operator has answered a thread the delegate left and an
// agent asks again on it, that is a new question, which a run is started for.
func TestALeftThreadAskedOnAgainAfterTheOperatorsAnswerStartsARun(t *testing.T) {
	t.Parallel()
	lab := newDelegateLab(t)
	asker := "planner-" + lab.story
	id := lab.asks(asker, "Push images")
	lab.leaves(id, needsCredential)
	lab.clock.add(time.Second)
	lab.says(id, asker, threads.Marks{})
	lab.hour()
	lab.wants("asked again before the operator answered", 0)
	lab.says(id, "alex", threads.Marks{})
	lab.hour()
	lab.wants("answered by the operator", 0)
	lab.says(id, asker, threads.Marks{})
	lab.due()
	lab.wants("asked again after the answer", 1)
	lab.told("the run", id)
	lab.ends(OutcomeWorked)
}

// ADR-0433 §6: a thread left while a run goes for others starts none once it
// has ended, and a left thread waits for the operator with the host action
// off and on again.
func TestAThreadLeftDuringARunOrWithTheActionOffStartsNothing(t *testing.T) {
	t.Parallel()
	lab := newDelegateLab(t)
	lab.hold()
	asker := "planner-" + lab.story
	first := lab.asks(asker, "First")
	lab.due()
	lab.wants("the first thread", 1)
	lab.told("the first run", first)
	second := lab.asks(asker, "Second")
	lab.after(0)
	lab.holds("asked while the run goes", second, delegateQueued)
	lab.leaves(second, needsCredential)
	lab.ends(OutcomeWorked)
	lab.due()
	lab.hour()
	lab.wants("left while the run went", 1)
	lab.holds("left while the run went", second, "")

	lab.cfg.Delegate = false
	lab.hour()
	lab.says(first, "alex", threads.Marks{})
	lab.cfg.Delegate = true
	lab.due()
	lab.hour()
	lab.wants("the action turned off and on", 1)
}

// ADR-0433 §2: with a manifest that cannot be read, whose classes are then not
// known, nothing starts for a thread left for its class, and flai serve says
// why once.
func TestAManifestThatCannotBeReadStartsNothingForALeftThread(t *testing.T) {
	t.Parallel()
	lab := newDelegateLab(t)
	lab.classesOff("host")
	id := lab.asks("planner-"+lab.story, "Install it")
	lab.leaves(id, ofHost)
	path := filepath.Join(lab.root, manifest.File)
	if err := os.WriteFile(path, []byte("roles: [\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	lab.due()
	lab.hour()
	lab.wants("with a manifest that does not read", 0)
	if n := lab.logged("delegate could not read the project"); n != 1 {
		t.Errorf("logged %d times, want once:\n%s", n, lab.logText())
	}
}

// asOverrule ends the key of a thread's overrule in the delegate's queue.
const asOverrule = " overruled"

// decides has the delegate decide thread, a second later.
func (lab *delegateLab) decides(thread string) {
	lab.t.Helper()
	lab.clock.add(time.Second)
	if _, err := threads.Decide(lab.repo, thread, threads.DecideOptions{Answer: "The first.", Verdict: "Take the first way.", Classes: []string{"routine"}, Reason: "It is shorter."}, lab.clock.now()); err != nil {
		lab.t.Fatal(err)
	}
}

// overrules has the operator overrule the newest decision on thread, with the
// preference numbered preference, "" for none, a second later.
func (lab *delegateLab) overrules(thread, preference string) {
	lab.t.Helper()
	lab.clock.add(time.Second)
	if _, err := threads.OverruleDecision(lab.repo, thread, threads.OverruleOptions{By: "alex", Answer: "The second.", Preference: preference}, lab.clock.now()); err != nil {
		lab.t.Fatal(err)
	}
}

// overruled is a thread on the lab's story that the delegate decided and the
// operator overruled with no preference.
func (lab *delegateLab) overruled() string {
	lab.t.Helper()
	id := lab.asks("planner-"+lab.story, "First")
	lab.decides(id)
	lab.overrules(id, "")
	return id
}

// prefers adds a preference that came from thread.
func (lab *delegateLab) prefers(thread string) string {
	lab.t.Helper()
	e, err := preferences.Add(lab.repo, preferences.AddOptions{Rule: "Take the second way", Applies: "when there are two", Threads: []string{thread}, Kind: preferences.Inferred, Now: lab.clock.now()})
	if err != nil {
		lab.t.Fatal(err)
	}
	return e.ID
}

// overruledOnDone is a resolved thread on a story that is done, decided and
// overruled as overruled's is, and the story.
func (lab *delegateLab) overruledOnDone() (thread, story string) {
	lab.t.Helper()
	story = lab.backlog("Shipped", nil)
	thread = lab.opens(threads.NewOptions{Title: "Second", On: story, Author: "planner-" + story, Text: "Operator: which way?"})
	lab.decides(thread)
	it := lab.storyNow(story)
	data, err := os.ReadFile(it.Path)
	if err != nil {
		lab.t.Fatal(err)
	}
	if err := os.WriteFile(it.Path, []byte(strings.Replace(string(data), "status: "+it.Status, "status: done", 1)), 0o644); err != nil {
		lab.t.Fatal(err)
	}
	if _, err := threads.Resolve(lab.repo, thread, "alex", "Shipped.", lab.clock.now()); err != nil {
		lab.t.Fatal(err)
	}
	lab.overrules(thread, "")
	if th := lab.threadNow(thread); th.Status != "resolved" {
		lab.t.Fatalf("the thread on the done story is %s", th.Status)
	}
	return thread, story
}

// ADR-0433 §§ 2, 9: an overrule with no preference starts the delegate to work
// one out: one run for the one on an open story and the one on a done story,
// each told as an overrule. Neither is taken again, whatever is written on the
// thread after it, nor over a restart.
func TestAnOverruleWithNoPreferenceStartsTheDelegateOnce(t *testing.T) {
	t.Parallel()
	lab := newDelegateLab(t)
	open := lab.overruled()
	done, _ := lab.overruledOnDone()
	lab.due()
	lab.wants("both overruled", 1)
	lab.told("the run", open+asOverrule, done+asOverrule)
	if run := lab.ends(OutcomeWorked); run.Trigger != "overrule "+open+"; overrule "+done {
		t.Errorf("the run's trigger %q, want both overrules", run.Trigger)
	}
	lab.due()
	lab.hour()
	lab.wants("at the next look and the schedule", 1)
	lab.holds("taken", done+asOverrule, delegateDone)
	lab.says(open, "alex", threads.Marks{})
	lab.serveAgain()
	lab.hour()
	lab.wants("written on, and served again", 1)

	// the rule written, the queue lets go of it
	lab.prefers(open)
	lab.hour()
	lab.holds("with its rule written", open+asOverrule, "")
	lab.wants("with its rule written", 1)
}

// An overrule that is the operator's alone, or that nothing is left to work
// out from, starts nothing, and neither does their plain reply.
func TestNoOtherOverruleStartsTheDelegate(t *testing.T) {
	t.Parallel()
	for name, overruled := range map[string]func(lab *delegateLab){
		"with a preference": func(lab *delegateLab) {
			id := lab.asks("curator", "First")
			lab.decides(id)
			lab.overrules(id, "P-07")
		},
		"an entry names the thread": func(lab *delegateLab) { lab.prefers(lab.overruled()) },
		"a struck entry names the thread": func(lab *delegateLab) {
			entry := lab.prefers(lab.overruled())
			if _, err := preferences.Strike(lab.repo, preferences.StrikeOptions{ID: entry, By: "alex", Now: lab.clock.now()}); err != nil {
				lab.t.Fatal(err)
			}
		},
		"on a cancelled story": func(lab *delegateLab) {
			lab.overruled()
			if _, err := lab.repo.Transition(lab.storyNow(lab.story), workitem.Cancelled, "alex", "Not wanted.", lab.clock.now()); err != nil {
				lab.t.Fatal(err)
			}
		},
		"older than 30 days": func(lab *delegateLab) {
			lab.overruled()
			lab.clock.add(roles.OverruleWithin + time.Second)
		},
		"the operator's plain reply": func(lab *delegateLab) {
			id := lab.asks("curator", "First")
			lab.decides(id)
			lab.clock.add(time.Second)
			lab.says(id, "alex", threads.Marks{})
		},
		"decided again since": func(lab *delegateLab) {
			id := lab.overruled()
			lab.clock.add(time.Second)
			lab.says(id, "planner-"+lab.story, threads.Marks{})
			lab.decides(id)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			lab := newDelegateLab(t)
			overruled(lab)
			lab.due()
			lab.hour()
			if lab.wants("overruled", 0); len(lab.queue()) != 0 {
				t.Errorf("the queue holds %v, want nothing", lab.queue())
			}
		})
	}
}

// An overrule close to 30 days old is still taken, and one that is not queued
// by its event is by the schedule.
func TestAnOverruleIsTakenByTheScheduleAndUpTo30DaysOn(t *testing.T) {
	t.Parallel()
	lab := newDelegateLab(t)
	lab.roleFile("  - {event: thread, when: awaits-delegate}\n", "")
	id := lab.overruled()
	lab.clock.add(roles.OverruleWithin - 2*time.Hour)
	lab.serveAgain()
	lab.due()
	lab.wants("before the schedule came round", 0)
	lab.hour()
	lab.wants("at the schedule", 1)
	lab.told("the run", id+asOverrule)
	if run := lab.ends(OutcomeWorked); run.Trigger != "schedule 0 * * * *" {
		t.Errorf("the run's trigger %q, want the schedule", run.Trigger)
	}
}

// A thread an agent asks on again after its overrule gives two reasons, one to
// decide and one to work a preference out, which are taken and let go apart.
func TestAnOverruledThreadAskedOnAgainGivesTwoReasons(t *testing.T) {
	t.Parallel()
	lab := newDelegateLab(t)
	id := lab.overruled()
	lab.clock.add(time.Second)
	lab.says(id, "planner-"+lab.story, threads.Marks{})
	lab.hold()
	lab.due()
	lab.wants("asked on again", 1)
	lab.told("the run", id, id+asOverrule)
	lab.prefers(id)
	lab.ends(OutcomeWorked)
	lab.after(0)
	lab.holds("with its rule written", id+asOverrule, "")
	lab.holds("still undecided", id, delegateDone)
	lab.clock.add(time.Second)
	lab.says(id, "planner-"+lab.story, threads.Marks{})
	lab.due()
	lab.wants("asked once more", 2)
	lab.told("the second run", id)
}

// A run that fails gives an overrule back as any reason, and the schedule takes
// it. A flai serve started again between the overrule and the run neither loses
// it nor takes it twice, and the host action turned off lets it go.
func TestAnOverruleIsKeptForTheNextRun(t *testing.T) {
	t.Parallel()
	t.Run("after a run that failed", func(t *testing.T) {
		t.Parallel()
		lab := newDelegateLab(t)
		id := lab.overruled()
		lab.fails()
		lab.due()
		lab.ends(OutcomeFailed)
		lab.works()
		lab.due()
		lab.wants("before the schedule", 1)
		lab.holds("after the failure", id+asOverrule, delegateGiven)
		if got, err := lab.o.Dir.DelegateUndecided(lab.repo, true); err != nil || len(got) != 0 {
			t.Errorf("the overrule is read as a thread left undecided: %+v, %v", got, err)
		}
		lab.hour()
		lab.wants("at the schedule", 2)
		lab.told("the second run", id+asOverrule)
		lab.ends(OutcomeWorked)
		lab.hour()
		lab.wants("after a run that ended well", 2)
	})
	t.Run("over a restart", func(t *testing.T) {
		t.Parallel()
		lab := newDelegateLab(t)
		id := lab.overruled()
		lab.after(0)
		lab.holds("overruled", id+asOverrule, delegateQueued)
		lab.serveAgain()
		lab.after(manifest.DefaultCoalesce)
		lab.wants("served again", 1)
		lab.told("the run", id+asOverrule)
		lab.ends(OutcomeWorked)
		lab.serveAgain()
		lab.hour()
		lab.wants("served once more", 1)
	})
	t.Run("with the host action off", func(t *testing.T) {
		t.Parallel()
		lab := newDelegateLab(t)
		id := lab.overruled()
		lab.after(0)
		lab.holds("overruled", id+asOverrule, delegateQueued)
		lab.cfg.Delegate = false
		lab.due()
		lab.hour()
		if lab.wants("off", 0); len(lab.queue()) != 0 {
			t.Errorf("off, the queue holds %v", lab.queue())
		}
		lab.cfg.Delegate = true
		lab.due()
		lab.wants("on again", 1)
		lab.told("the run", id+asOverrule)
	})
}

// While the record of preferences, or the item, cannot be read, whether a rule
// is left to work out is not known: nothing starts for an overrule, which is
// logged once, other threads go on, and one a run has taken is not taken again
// once it can be read.
func TestAnOverruleWaitsWhileWhatItRestsOnCannotBeRead(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		logged string
		breaks func(lab *delegateLab, story string) (mend func())
	}{
		"the record": {"delegate not started for an overrule, since the operator's preferences could not be read", func(lab *delegateLab, story string) func() {
			// a folder in the record's place does not read
			path := filepath.Join(lab.root, filepath.FromSlash(preferences.Path(lab.repo.Manifest)))
			if err := os.MkdirAll(path, 0o755); err != nil {
				lab.t.Fatal(err)
			}
			return func() { _ = os.Remove(path) }
		}},
		"its item": {"delegate not started for an overrule, since its item could not be read", func(lab *delegateLab, story string) func() {
			path := lab.storyNow(story).Path
			was, err := os.ReadFile(path)
			if err == nil {
				err = os.WriteFile(path, []byte("---\nid: [cut\n---\n"), 0o644)
			}
			if err != nil {
				lab.t.Fatal(err)
			}
			return func() { _ = os.WriteFile(path, was, 0o644) }
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			lab := newDelegateLab(t)
			id, story := lab.overruledOnDone()
			mend := c.breaks(lab, story)
			lab.due()
			lab.hour()
			lab.wants("unread", 0)
			other := lab.opens(threads.NewOptions{Title: "Third", On: manifest.File, Author: "curator", Text: "Operator: which way?"})
			lab.due()
			lab.wants("another thread", 1)
			lab.told("its run", other)
			lab.ends(OutcomeWorked)
			if n := lab.logged(c.logged); n != 1 {
				t.Errorf("logged %d times, want once:\n%s", n, lab.logText())
			}
			mend()
			lab.due()
			lab.wants("read again", 2)
			lab.told("the run", id+asOverrule)
			lab.ends(OutcomeWorked)
			mend = c.breaks(lab, story)
			lab.hour()
			mend()
			lab.due()
			lab.hour()
			lab.wants("unread after it was taken", 2)
		})
	}
}

// undecided fails the test unless the reading holds thread alone, at at and
// with why, or nothing for at "".
func (lab *delegateLab) undecided(when, thread, at, why string) {
	lab.t.Helper()
	got, err := lab.o.Dir.DelegateUndecided(lab.repo, true)
	var want []UndecidedThread
	if at != "" {
		want = []UndecidedThread{{Thread: thread, At: at, Why: why}}
	}
	if err != nil || !slices.Equal(got, want) {
		lab.t.Errorf("%s: undecided are\n%+v (%v), want\n%+v", when, got, err, want)
	}
}

// ADR-0433 §8: a thread a run was told of and did not decide is read with when
// the run ended and why, and so is one the delegate could not be started for,
// until the delegate decides it, leaves it, or somebody writes there.
func TestTheThreadsARunLeftUndecidedAreReadWithWhy(t *testing.T) {
	t.Parallel()
	ways := map[string]struct {
		before  func(lab *delegateLab)
		outcome string // "" for a start refused
		why     string
	}{
		"ended without a decision": {before: func(*delegateLab) {}, outcome: OutcomeWorked,
			why: "ended with its work done, without deciding the thread"},
		"failed on its exit": {before: func(lab *delegateLab) { lab.fails() }, outcome: OutcomeFailed,
			why: "ended (exit 1) running the role delegate " + onItem("")},
		"stopped by the usage limit": {before: func(lab *delegateLab) {
			lab.fails()
			lab.put("stream", strings.Join(limitStream, "\n")+"\n")
		}, outcome: OutcomeFailed, why: "ended on the harness's usage limit (usage_limit_reached, 429); it resets at 2026-10-28T08:00:00Z (exit 1)"},
		"its agent off in the manifest": {before: func(lab *delegateLab) {
			lab.manifestAdds("roles:\n  delegate:\n    agent:\n      enabled: false\n")
		}, why: "could not be started: the delegate's agent is turned off: roles.delegate.agent.enabled is false in " + manifest.File},
		"a start that failed": {before: func(lab *delegateLab) {
			lab.manifestAdds("roles:\n  delegate:\n    agent:\n      harness: nowhere\n")
		}, why: "could not be started: "},
	}
	nexts := map[string]func(lab *delegateLab, id string){
		"decided": func(lab *delegateLab, id string) { lab.decides(id) },
		"left": func(lab *delegateLab, id string) {
			lab.leaves(id, threads.LeaveOptions{Reason: "It asks to widen my own role file."})
		},
		"asked on again": func(lab *delegateLab, id string) { lab.says(id, "planner-"+lab.story, threads.Marks{}) },
		"answered":       func(lab *delegateLab, id string) { lab.says(id, "alex", threads.Marks{}) },
	}
	for name, way := range ways {
		for then, next := range nexts {
			t.Run(name+", then "+then, func(t *testing.T) {
				t.Parallel()
				lab := newDelegateLab(t)
				way.before(lab)
				id := lab.asks("planner-"+lab.story, "First")
				lab.after(0)
				lab.undecided("before a run", id, "", "")
				lab.after(manifest.DefaultCoalesce)
				at, why := lab.clock.now().Format(time.RFC3339), way.why
				if way.outcome != "" {
					at = lab.ends(way.outcome).Ended
				} else if run := lab.last(); run != nil {
					if why = run.Why; !strings.HasPrefix(why, way.why) {
						t.Errorf("the start failed for %q", why)
					}
				}
				lab.undecided("after it", id, at, why)
				lab.after(0)
				lab.undecided("at the next look", id, at, why)
				lab.serveAgain()
				lab.after(0)
				lab.undecided("served again", id, at, why)
				next(lab, id)
				lab.undecided("once "+then, id, "", "")
				lab.after(0)
				lab.undecided("at the look after", id, "", "")
			})
		}
	}
}

// A thread queued again after a failure is still read as the failure left it,
// until the next run has ended.
func TestAThreadQueuedAgainKeepsWhyItWasLeftUndecided(t *testing.T) {
	t.Parallel()
	lab := newDelegateLab(t)
	id := lab.asks("planner-"+lab.story, "First")
	lab.fails()
	lab.due()
	first := lab.ends(OutcomeFailed)
	lab.works()
	lab.hold()
	lab.hour()
	lab.wants("the second run", 2)
	lab.undecided("while it goes", id, first.Ended, first.Why)
	second := lab.ends(OutcomeWorked)
	lab.undecided("once it ended", id, second.Ended, "ended with its work done, without deciding the thread")
}

// S-1140 criterion 10: the host API flai serve offers a dashboard has in its
// ledger.get what the delegate's runs left undecided, and serves the ledger
// with the problem said when that does not read.
func TestTheLedgerServedSaysWhatTheDelegatesRunsLeftUndecided(t *testing.T) {
	t.Parallel()
	lab := newDelegateLab(t)
	lab.o.Host.Enabled = func(action, _ string) bool { return action == hostapi.ActionDelegate }
	id := lab.asks("planner-"+lab.story, "First")
	read := func() *ledger.Ledger {
		t.Helper()
		c := defaultClient(lab.o, lab.l.entry, nil)
		res, e := c.Methods["ledger.get"](t.Context(), c.Project, json.RawMessage(`{}`))
		if e != nil {
			t.Fatalf("ledger.get: %+v", e)
		}
		var l ledger.Ledger
		if err := json.Unmarshal(res.(hostapi.Written).Data, &l); err != nil {
			t.Fatal(err)
		}
		return &l
	}
	if l := read(); l.Delegate != ledger.On || len(l.NeedsYou) != 0 || l.ToTake != 1 || len(l.Problems) != 0 {
		t.Errorf("before a run: %+v", l)
	}
	lab.fails()
	lab.due()
	run := lab.ends(OutcomeFailed)
	if l := read(); len(l.NeedsYou) != 1 || l.NeedsYou[0].Thread != id || l.NeedsYou[0].Why.Kind != ledger.WhyUndecided || !strings.Contains(l.NeedsYou[0].Why.Words+l.NeedsYou[0].Why.Said, run.Why) || len(l.Problems) != 0 {
		t.Errorf("after a run that failed with %q: %+v", run.Why, l)
	}
	if err := os.WriteFile(lab.o.Dir.delegateQueuesFile(), []byte(`{"cut`), 0o600); err != nil {
		t.Fatal(err)
	}
	if l := read(); l.Delegate != ledger.On || len(l.Problems) != 1 || !strings.Contains(l.Problems[0], "does not read") {
		t.Errorf("with a reading that fails: %+v", l)
	}
}

// With the host action off, or no such thread, the reading is empty. With no
// file, or one that does not read, it is empty and says so, and it writes
// nothing.
func TestTheReadingOfTheDelegatesRunsWithNothingToRead(t *testing.T) {
	t.Parallel()
	lab := newDelegateLab(t)
	dir, file := lab.o.Dir, lab.o.Dir.delegateQueuesFile()
	none := func(when string, on bool, want string) {
		t.Helper()
		got, err := dir.DelegateUndecided(lab.repo, on)
		if len(got) != 0 || (err != nil) != (want != "") || err != nil && !strings.Contains(err.Error(), want) {
			t.Errorf("%s: read %+v, %v; want nothing, and %q said", when, got, err, want)
		}
	}
	none("with no file", true, "has kept nothing of them on this host")
	if _, err := dir.DelegateUndecided(lab.repo, true); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("with no file the error is %v, want os.ErrNotExist in it", err)
	}
	none("with no file, the action off", false, "")
	lab.asks("planner-"+lab.story, "First")
	lab.due()
	lab.ends(OutcomeWorked)
	if got, err := dir.DelegateUndecided(lab.repo, true); err != nil || len(got) != 1 {
		t.Fatalf("after a run: %+v, %v", got, err)
	}
	none("the action off, flai serve not having looked since", false, "")
	if err := os.WriteFile(file, []byte(`{"cut`), 0o600); err != nil {
		t.Fatal(err)
	}
	none("with a file that is cut", true, "does not read")
	if data, err := os.ReadFile(file); err != nil || string(data) != `{"cut` {
		t.Errorf("the reading wrote the file: %s, %v", data, err)
	}
	if err := os.WriteFile(file, []byte(`{"/another": {"session": "s"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	none("with nothing of this project", true, "")
	lab.cfg.Delegate = false
	lab.after(0)
	none("off at a look", true, "")
}
