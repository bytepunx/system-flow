package serve

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/kluster"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// klAgent is the story's agent that asks in these tests.
const klAgent = "agent-S-0002"

// inProgress makes a story with a worktree folder, its branch at head, a
// criterion and a task, and moves it to in-progress.
func (lab *klusterLab) inProgress(title, head string) string {
	lab.t.Helper()
	epic, err := lab.repo.Create(workitem.NewOptions{Type: workitem.Epic, Title: "Epic " + title, Owner: "alex", Now: time.Now()})
	if err != nil {
		lab.t.Fatal(err)
	}
	st, err := lab.repo.Create(workitem.NewOptions{Type: workitem.Story, Title: title, Parent: epic.ID, Owner: "alex", Now: time.Now()})
	if err != nil {
		lab.t.Fatal(err)
	}
	data, _ := os.ReadFile(st.Path)
	if err := os.WriteFile(st.Path, []byte(strings.Replace(string(data), "## Acceptance criteria\n", "## Acceptance criteria\n- [x] deploys\n", 1)), 0o644); err != nil {
		lab.t.Fatal(err)
	}
	lab.move(st.ID, workitem.Ready)
	lab.move(st.ID, workitem.InProgress)
	if _, err := lab.repo.Create(workitem.NewOptions{Type: workitem.Task, Title: "Work", Parent: st.ID, Owner: "builder", Now: time.Now()}); err != nil {
		lab.t.Fatal(err)
	}
	if err := os.MkdirAll(lab.repo.WorktreePath(st.ID), 0o755); err != nil {
		lab.t.Fatal(err)
	}
	lab.git.set(st.ID, head)
	return st.ID
}

// tick moves the lab's clock a second on, so that two jobs asked for one
// after the other have ids of their own.
func (lab *klusterLab) tick() {
	lab.mu.Lock()
	defer lab.mu.Unlock()
	lab.clock = lab.clock.Add(time.Second)
}

// ask writes by's request for story's job of kind, has the pass take it as
// its every second does, and answers its answer.
func (lab *klusterLab) ask(story, kind, by string) kluster.Answer {
	lab.t.Helper()
	return lab.askIn(kluster.HostRequests(lab.root), story, kind, by)
}

// askIn writes by's request for story's job of kind in the folder in, has
// the pass take it as its every second does, and answers its answer there.
func (lab *klusterLab) askIn(in kluster.Requests, story, kind, by string) kluster.Answer {
	lab.t.Helper()
	lab.tick()
	data, err := json.Marshal(kluster.Request{Story: story, Kind: kind, By: by, At: lab.opts.Now()})
	if err != nil {
		lab.t.Fatal(err)
	}
	if err := os.MkdirAll(in.Dir, 0o755); err != nil {
		lab.t.Fatal(err)
	}
	if err := os.WriteFile(in.File(story, kind, kluster.RequestSuffix), data, 0o644); err != nil {
		lab.t.Fatal(err)
	}
	lab.pass.takeRequests(context.Background())
	path := in.File(story, kind, kluster.AnswerSuffix)
	data, err = os.ReadFile(path)
	if err != nil {
		lab.t.Fatalf("no answer to %s's %s request in %s: %v", story, kind, in.Dir, err)
	}
	var a kluster.Answer
	if err := json.Unmarshal(data, &a); err != nil {
		lab.t.Fatal(err)
	}
	_ = os.Remove(path)
	_ = os.Remove(in.File(story, kind, kluster.TakenSuffix))
	return a
}

// drain runs the jobs queued, in this goroutine.
func (lab *klusterLab) drain() { lab.pass.drain(context.Background()) }

// asked is story's job state, failing the test when it has none.
func (lab *klusterLab) asked(story string) kluster.AskedJob {
	lab.t.Helper()
	j, ok, err := kluster.ReadAskedJob(lab.root, story)
	if err != nil || !ok {
		lab.t.Fatalf("%s has no kluster job state: %v", story, err)
	}
	return j
}

// klusterEvents are the kluster events in the project's event log.
func (lab *klusterLab) klusterEvents() []inbox.LoggedEvent {
	var out []inbox.LoggedEvent
	for _, e := range inbox.LoggedEvents(lab.repo) {
		if e.Kind == inbox.KindKluster {
			out = append(out, e)
		}
	}
	return out
}

// queued is the number of jobs waiting in the pass's queue.
func (lab *klusterLab) queued() int {
	lab.pass.mu.Lock()
	defer lab.pass.mu.Unlock()
	return len(lab.pass.queue)
}

// ADR-0292 §1, §3, §6: a story in progress is deployed on its agent's
// request at its branch's head, the cluster brought up first, its record and
// the journal naming who asked; its job state is kept at queue and at end, a
// kluster event tells its end, and its namespace stays while it is in
// progress.
func TestAStoryInProgressIsDeployedOnRequestAtItsHead(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	lab.kluster.absent = true
	story := lab.inProgress("Asked", klHeadA)

	a := lab.ask(story, kluster.KindDeploy, klAgent)
	if a.Refused() || !a.Started || a.Job == "" || a.Ahead != 0 || a.Story != story || a.Kind != kluster.KindDeploy {
		t.Fatalf("answer = %+v, want a job started with none ahead", a)
	}
	if j := lab.asked(story); j.ID != a.Job || !j.Waiting() || j.By != klAgent || j.Kind != kluster.KindDeploy {
		t.Fatalf("the job's state at queue = %+v, want job %s waiting, asked by %s", j, a.Job, klAgent)
	}

	lab.drain()
	want := "absent;up;deploy " + story + " " + klHeadA
	if got := strings.Join(lab.kluster.all(), ";"); got != want {
		t.Fatalf("calls = %s, want %s", got, want)
	}
	ns, _ := kluster.StoryNamespace(story)
	if r, ok, _ := kluster.ReadRecord(lab.root, ns); !ok || r.AskedBy != klAgent || r.Commit != klHeadA {
		t.Fatalf("the namespace's record = %+v, want it deployed at %s asked by %s", r, short(klHeadA), klAgent)
	}
	j := lab.asked(story)
	if !j.Ended() || j.StartedAt.IsZero() || j.Outcome != kluster.OutcomePassed || j.Commit != klHeadA || j.ID != a.Job {
		t.Fatalf("the job's state at its end = %+v, want it passed at %s", j, short(klHeadA))
	}
	evs := lab.klusterEvents()
	if len(evs) != 1 || evs[0].ID != story || evs[0].Fields[inbox.FieldJob] != a.Job || evs[0].Fields[inbox.FieldOutcome] != kluster.OutcomePassed ||
		evs[0].Fields[inbox.FieldKind] != kluster.KindDeploy || evs[0].Fields[inbox.FieldCommit] != klHeadA {
		t.Fatalf("kluster events = %+v, want one telling the deploy passed", evs)
	}
	for _, e := range lab.entries() {
		if e.By != klAgent || !strings.Contains(e.Detail, "asked by "+klAgent) {
			t.Errorf("journal entry %+v does not name %s as who asked", e, klAgent)
		}
	}

	n := len(lab.kluster.all())
	lab.round()
	lab.round()
	if got := lab.kluster.since(n); len(got) != 0 {
		t.Fatalf("looks at the story in progress ran %v, want its namespace kept and no deploy", got)
	}
}

// klusterRefActTurnOn is the operator's Turn on of hostAction, whatever the
// story, for a table of refusals' actions.
func klusterRefActTurnOn(hostAction string) func(string) []actions.Action {
	return func(string) []actions.Action { return []actions.Action{actions.TurnOn(hostAction)} }
}

// klusterRefActOf is what wants gives the case name for story: the actions
// its refusal carries, none when wants names no such case.
func klusterRefActOf(wants map[string]func(string) []actions.Action, name, story string) []actions.Action {
	if f := wants[name]; f != nil {
		return f(story)
	}
	return nil
}

// ADR-0292 §1, §4: each request flai serve cannot run is refused at once,
// saying why and what to do, and queues nothing. S-1033: the kluster host
// action off, or no kluster: block, carries the operator's Turn on kluster
// in the answer, named beside the agent's command; S-1043 (row B73): no
// worktree carries Open the narrative beside flai stream open; the rest
// carry none.
func TestAKlusterRequestIsRefusedSayingWhy(t *testing.T) {
	wants := map[string]func(string) []actions.Action{
		"action off":  klusterRefActTurnOn("kluster"),
		"no block":    klusterRefActTurnOn("kluster"),
		"no worktree": func(story string) []actions.Action { return []actions.Action{actions.OpenNarrative(story)} },
	}
	for _, c := range []struct {
		name, block, kind string
		set               func(lab *klusterLab, story string) string // the story to ask for
		want              []string
	}{
		{"action off", klusterBlock, kluster.KindDeploy, func(lab *klusterLab, s string) string { lab.setOn(false); return s },
			[]string{"host action is off", "flai serve enable kluster", "operator's", "**Turn on kluster**"}},
		{"no block", "", kluster.KindDeploy, nil, []string{"no kluster: block", "flai serve enable kluster", "operator's", "**Turn on kluster**", "which writes one"}},
		{"no deploy", klusterNoDeploy, kluster.KindDeploy, nil, []string{"not set up yet"}},
		{"deploys before review off", klusterBlock + "  agent_namespaces: 0\n", kluster.KindDeploy, nil, []string{"deploys before review are off", "agent_namespaces is 0"}},
		{"not in progress", klusterBlock, kluster.KindDeploy, func(lab *klusterLab, s string) string { lab.move(s, workitem.Ready); return s },
			[]string{"is ready", "only while the story is in progress"}},
		{"not found", klusterBlock, kluster.KindDeploy, func(*klusterLab, string) string { return "S-0999" }, []string{"S-0999 is not a story"}},
		{"no worktree", klusterBlock, kluster.KindDeploy, func(lab *klusterLab, s string) string {
			_ = os.RemoveAll(lab.repo.WorktreePath(s))
			return s
		}, []string{"has no worktree", "flai stream open"}},
		{"uncommitted changes", klusterBlock, kluster.KindDeploy, func(lab *klusterLab, s string) string {
			lab.git.setDirty(lab.repo.WorktreePath(s), " M flai/cmd/x.go\nM  docs/y.md\n")
			return s
		}, []string{"uncommitted changes", "flai/cmd/x.go", "docs/y.md", "Commit them"}},
		{"teardown with no record", klusterBlock, kluster.KindTeardown, nil, []string{"has no record", "nothing to tear down"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab := newKlusterLab(t, c.block)
			story := lab.inProgress("Refused", klHeadA)
			if c.set != nil {
				story = c.set(lab, story)
			}
			a := lab.ask(story, c.kind, klAgent)
			if !a.Refused() || a.Job != "" || a.Started {
				t.Fatalf("answer = %+v, want a refusal", a)
			}
			for _, w := range c.want {
				if !strings.Contains(a.Reason, w) {
					t.Errorf("the refusal does not say %q:\n%s", w, a.Reason)
				}
			}
			klusterActSame(t, "the answer to "+c.name, a.Actions, klusterRefActOf(wants, c.name, story))
			if n := lab.queued(); n != 0 {
				t.Errorf("a refused request queued %d jobs", n)
			}
			if _, ok, _ := kluster.ReadAskedJob(lab.root, story); ok {
				t.Errorf("a refused request wrote a job state")
			}
			lab.drain()
			if got := lab.kluster.all(); len(got) != 0 {
				t.Errorf("a refused request ran %v", got)
			}
		})
	}
}

// ADR-0292 §1: one job per story: a deploy request while its asked deploy
// waits at the same head is answered with that job, and a deploy at a newer
// head takes the waiting one's place; the answer counts the jobs ahead. A
// teardown request is not answered with the waiting deploy (I-0481), and is
// refused while nothing is deployed.
func TestARequestWhileAJobOfTheStoryWaitsIsAnsweredWithIt(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	first := lab.inProgress("First", klHeadA)
	story := lab.inProgress("Second", klHeadB)

	if a := lab.ask(first, kluster.KindDeploy, "agent-"+first); !a.Started || a.Ahead != 0 {
		t.Fatalf("first answer = %+v", a)
	}
	a := lab.ask(story, kluster.KindDeploy, klAgent)
	if !a.Started || a.Ahead != 1 {
		t.Fatalf("answer behind another story's job = %+v, want started with 1 ahead", a)
	}
	again := lab.ask(story, kluster.KindDeploy, klAgent)
	if again.Started || again.Job != a.Job || again.Ahead != 1 || again.Refused() {
		t.Fatalf("answer while the job waits = %+v, want job %s found, not started", again, a.Job)
	}
	if td := lab.ask(story, kluster.KindTeardown, klAgent); !td.Refused() || !strings.Contains(td.Reason, "nothing to tear down") {
		t.Fatalf("a teardown request while the first deploy waits = %+v, want it refused, nothing deployed to tear down", td)
	}
	if j, ahead, running, found := lab.pass.jobOf(story); !found || running || j.id != a.Job || ahead != 1 {
		t.Fatalf("after the refused teardown the story's job is %+v (found %t, running %t, %d ahead), want deploy %s still waiting", j, found, running, ahead, a.Job)
	}

	lab.git.set(story, klHeadC)
	newer := lab.ask(story, kluster.KindDeploy, klAgent)
	if !newer.Started || newer.Job == a.Job || newer.Ahead != 1 {
		t.Fatalf("answer at a newer head = %+v, want a new job in the waiting one's place", newer)
	}
	if n := lab.queued(); n != 2 {
		t.Fatalf("queue holds %d jobs, want one for each story", n)
	}
	lab.drain()
	want := "deploy " + first + " " + klHeadA + ";deploy " + story + " " + klHeadC
	if got := strings.Join(lab.kluster.deploys(), ";"); got != want {
		t.Fatalf("deploys = %s, want %s", got, want)
	}
	if j := lab.asked(story); j.ID != newer.Job || j.Commit != klHeadC {
		t.Fatalf("the story's job state = %+v, want job %s at %s", j, newer.Job, short(klHeadC))
	}
}

// behindAnother makes a story in progress deployed at klHeadA, and another
// story in progress whose agent's deploy waits first in the queue, so that a
// job of the story queued next waits behind it; it answers the story.
func (lab *klusterLab) behindAnother() string {
	lab.t.Helper()
	story := lab.deployed("Sent back")
	other := lab.inProgress("Other", klHeadB)
	if a := lab.ask(other, kluster.KindDeploy, "agent-"+other); !a.Started || a.Ahead != 0 {
		lab.t.Fatalf("the other story's deploy = %+v, want it started with none ahead", a)
	}
	return story
}

// lookQueues queues story's job of kind at head as a look does, with no agent
// asking, and answers it as it waits.
func (lab *klusterLab) lookQueues(story, kind, head string) klusterJob {
	lab.t.Helper()
	if !lab.pass.enqueue(klusterJob{kind: kind, story: story, head: head}) {
		lab.t.Fatalf("the look's %s of %s was not queued", kind, story)
	}
	j, _, running, found := lab.pass.jobOf(story)
	if !found || running || j.asked() || j.kind != kind {
		lab.t.Fatalf("the job of %s = %+v (found %t, running %t), want the look's %s waiting", story, j, found, running, kind)
	}
	return j
}

// waitingOf are the jobs of story that wait in the pass's queue.
func (lab *klusterLab) waitingOf(story string) []klusterJob {
	lab.pass.mu.Lock()
	defer lab.pass.mu.Unlock()
	var out []klusterJob
	for _, q := range lab.pass.queue {
		if q.story == story {
			out = append(out, q)
		}
	}
	return out
}

// I-0481: a look's job of a story in progress, such as the checks a look
// queued while it was in review, waiting behind another story's job, does not
// answer its agent's request: the teardown or deploy asked for takes its
// place in the queue, the look's job gone, and runs.
func TestAnAskedJobTakesThePlaceOfALooksJobOfItsStory(t *testing.T) {
	for _, kind := range []string{kluster.KindTeardown, kluster.KindDeploy} {
		t.Run(kind, func(t *testing.T) {
			lab := newKlusterLab(t, klusterBlock)
			story := lab.behindAnother()
			look := lab.lookQueues(story, klusterChecks, klHeadA)
			lab.git.set(story, klHeadC)

			a := lab.ask(story, kind, "agent-"+story)
			if a.Refused() || !a.Started || a.JobKind != kind || a.Job == look.id || a.Ahead != 1 {
				t.Fatalf("the %s request while the look's checks wait = %+v, want a %s job started with 1 ahead, not the look's %s", kind, a, kind, look.id)
			}
			if w := lab.waitingOf(story); len(w) != 1 || w[0].id != a.Job || w[0].kind != kind {
				t.Fatalf("the story's waiting jobs = %+v, want the asked %s %s alone, the look's checks gone", w, kind, a.Job)
			}
			n := len(lab.kluster.all())
			lab.drain()
			if got := strings.Join(lab.kluster.since(n), ";"); !strings.Contains(got, kind+" "+story) {
				t.Fatalf("calls = %s, want the %s of %s", got, kind, story)
			}
			if j := lab.asked(story); j.ID != a.Job || j.Outcome != kluster.OutcomePassed {
				t.Fatalf("the story's job state = %+v, want job %s passed", j, a.Job)
			}
		})
	}
}

// ADR-0292 §1: a teardown request while a job of its story runs is answered
// with that job, of whatever kind, and queues nothing.
func TestATeardownRequestWhileAJobOfItsStoryRunsIsAnsweredWithIt(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	story := lab.deployed("Running")
	lab.git.set(story, klHeadB)
	d := lab.ask(story, kluster.KindDeploy, "agent-"+story)
	if !d.Started {
		t.Fatalf("the deploy at a new head = %+v, want it started", d)
	}
	lab.pass.mu.Lock()
	lab.pass.take(0)
	lab.pass.mu.Unlock()

	a := lab.ask(story, kluster.KindTeardown, "agent-"+story)
	if a.Refused() || a.Started || a.Job != d.Job || a.JobKind != kluster.KindDeploy || a.Ahead != 0 {
		t.Fatalf("a teardown request while the deploy runs = %+v, want the deploy's job %s", a, d.Job)
	}
	if n := lab.queued(); n != 0 {
		t.Fatalf("queue holds %d jobs, want none", n)
	}
}

// ADR-0292 §1: a teardown request while a teardown its story's agent asked
// for waits is answered with it; one a look queued, which runs nothing for a
// story in progress, gives its place to the teardown asked for (I-0481).
func TestATeardownRequestWhileATeardownOfItsStoryWaits(t *testing.T) {
	for _, c := range []struct {
		name  string
		asked bool
	}{{"asked", true}, {"a look's", false}} {
		t.Run(c.name, func(t *testing.T) {
			lab := newKlusterLab(t, klusterBlock)
			story := lab.behindAnother()
			by := "agent-" + story
			var waiting klusterJob
			if c.asked {
				first := lab.ask(story, kluster.KindTeardown, by)
				if !first.Started {
					t.Fatalf("the first teardown request = %+v, want it started", first)
				}
				waiting, _, _, _ = lab.pass.jobOf(story)
			} else {
				waiting = lab.lookQueues(story, klusterTeardown, "")
			}

			a := lab.ask(story, kluster.KindTeardown, by)
			if a.Refused() || a.JobKind != kluster.KindTeardown || a.Ahead != 1 || a.Started == c.asked || (a.Job == waiting.id) != c.asked {
				t.Fatalf("a teardown request while %s teardown %s waits = %+v, want it answered with that one %t", c.name, waiting.id, a, c.asked)
			}
			if w := lab.waitingOf(story); len(w) != 1 || w[0].id != a.Job || !w[0].asked() {
				t.Fatalf("the story's waiting jobs = %+v, want the asked teardown %s alone", w, a.Job)
			}
		})
	}
}

// ADR-0292 §4: kluster.agent_namespaces stories in progress hold a namespace
// at most: a third story's request is refused naming the limit and each
// holder, never a request of a story holding one, and stories in review do
// not count.
func TestTheLimitRefusesAThirdStoryAndNeverOneHoldingANamespace(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	one := lab.inProgress("One", klHeadA)
	two := lab.inProgress("Two", klHeadB)
	three := lab.inProgress("Three", klHeadC)
	lab.ask(one, kluster.KindDeploy, "agent-"+one)
	lab.ask(two, kluster.KindDeploy, "agent-"+two)
	lab.drain()

	a := lab.ask(three, kluster.KindDeploy, "agent-"+three)
	if !a.Refused() || a.Job != "" {
		t.Fatalf("a third story's answer = %+v, want a refusal", a)
	}
	for _, w := range []string{"kluster.agent_namespaces allows (2)", one, two, short(klHeadA), short(klHeadB), "ask again later"} {
		if !strings.Contains(a.Reason, w) {
			t.Errorf("the refusal does not name %q:\n%s", w, a.Reason)
		}
	}

	lab.git.set(one, klHeadC)
	if again := lab.ask(one, kluster.KindDeploy, "agent-"+one); !again.Started {
		t.Fatalf("a story holding a namespace was refused for the limit: %+v", again)
	}
	lab.drain()

	lab.move(two, workitem.Review)
	if b := lab.ask(three, kluster.KindDeploy, "agent-"+three); !b.Started {
		t.Fatalf("a story in review counted against the limit: %+v", b)
	}
}

// sentBack makes a story with a worktree folder and its branch at head that
// was pulled at base, moved to review a minute on, deployed there two
// minutes on, and moved back to in-progress three minutes on, the
// namespace's record kept; when again, a teardown and a new deploy four
// minutes on made its namespace again after that move.
func (lab *klusterLab) sentBack(title, head string, base time.Time, again bool) string {
	lab.t.Helper()
	epic, err := lab.repo.Create(workitem.NewOptions{Type: workitem.Epic, Title: "Epic " + title, Owner: "alex", Now: base})
	if err != nil {
		lab.t.Fatal(err)
	}
	st, err := lab.repo.Create(workitem.NewOptions{Type: workitem.Story, Title: title, Parent: epic.ID, Owner: "alex", Now: base})
	if err != nil {
		lab.t.Fatal(err)
	}
	data, _ := os.ReadFile(st.Path)
	if err := os.WriteFile(st.Path, []byte(strings.Replace(string(data), "## Acceptance criteria\n", "## Acceptance criteria\n- [x] deploys\n", 1)), 0o644); err != nil {
		lab.t.Fatal(err)
	}
	for i, to := range []string{workitem.Ready, workitem.InProgress, workitem.Review} {
		if to == workitem.Review {
			if _, err := lab.repo.Create(workitem.NewOptions{Type: workitem.Task, Title: "Work", Parent: st.ID, Owner: "builder", Now: base}); err != nil {
				lab.t.Fatal(err)
			}
		}
		it, err := lab.repo.Get(st.ID)
		if err != nil {
			lab.t.Fatal(err)
		}
		if _, err := lab.repo.Transition(it, to, "alex", "the test moves it", base.Add(time.Duration(max(i-1, 0))*time.Minute)); err != nil {
			lab.t.Fatal(err)
		}
	}
	writeFakeRecord(lab.root, kluster.Record{Story: st.ID, Commit: head, Outcome: kluster.OutcomePassed, StartedAt: base.Add(2 * time.Minute).UTC()})
	it, err := lab.repo.Get(st.ID)
	if err != nil {
		lab.t.Fatal(err)
	}
	if _, err := lab.repo.Transition(it, workitem.InProgress, sendBackBy, "the review's deploy failed", base.Add(3*time.Minute)); err != nil {
		lab.t.Fatal(err)
	}
	if again {
		writeFakeRecord(lab.root, kluster.Record{Story: st.ID, Commit: head, Outcome: kluster.OutcomePassed, StartedAt: base.Add(4 * time.Minute).UTC()})
	}
	if err := os.MkdirAll(lab.repo.WorktreePath(st.ID), 0o755); err != nil {
		lab.t.Fatal(err)
	}
	lab.git.set(st.ID, head)
	return st.ID
}

// unavailable is namespaceUnavailable for story in the lab's project as it
// stands.
func (lab *klusterLab) unavailable(story string) string {
	lab.t.Helper()
	items, err := lab.repo.List(false)
	if err != nil {
		lab.t.Fatal(err)
	}
	it, err := lab.repo.Get(story)
	if err != nil {
		lab.t.Fatal(err)
	}
	return namespaceUnavailable(lab.repo.Manifest, items, lab.repo.Flow(), lab.root, it)
}

// I-0453, ADR-0349 §1 and §3: two stories sent back from review to
// in-progress, each holding the namespace its review deploy made, do not
// count against kluster.agent_namespaces, so a story pulled into progress
// with no namespace is queued, not refused, and its state job's cluster step
// finds a namespace available.
func TestStoriesSentBackFromReviewDoNotCountAgainstTheLimit(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock+"  agent_namespaces: 2\n")
	base := time.Now().Add(-time.Hour).Truncate(time.Second)
	kept := []string{lab.sentBack("Sent back one", klHeadA, base, false), lab.sentBack("Sent back two", klHeadB, base, false)}
	pulled := lab.inProgress("Pulled", klHeadC)

	if why := lab.unavailable(pulled); why != "" {
		t.Errorf("no namespace available for %s beside %v kept from review: %s", pulled, kept, why)
	}
	a := lab.ask(pulled, kluster.KindDeploy, "agent-"+pulled)
	if a.Refused() || !a.Started || a.Job == "" {
		t.Fatalf("%s's deploy beside %v kept from review = %+v, want it queued", pulled, kept, a)
	}
	for _, s := range kept {
		if why := lab.unavailable(s); why != "" {
			t.Errorf("%s, which holds a namespace kept from review, has none available: %s", s, why)
		}
	}
}

// ADR-0349 §1: a namespace made again after the story was sent back counts,
// as does one of a story pulled into progress; the refusal over the limit
// names those two and not a story whose namespace is kept from review.
func TestTheLimitCountsANamespaceMadeAgainAfterTheSendBack(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock+"  agent_namespaces: 2\n")
	base := time.Now().Add(-time.Hour).Truncate(time.Second)
	kept := lab.sentBack("Kept", klHeadA, base, false)
	again := lab.sentBack("Made again", klHeadB, base, true)
	pulled := lab.inProgress("Pulled", klHeadA)
	lab.ask(pulled, kluster.KindDeploy, "agent-"+pulled)
	lab.drain()
	third := lab.inProgress("Third", klHeadC)

	a := lab.ask(third, kluster.KindDeploy, "agent-"+third)
	if !a.Refused() || a.Job != "" {
		t.Fatalf("%s's deploy = %+v, want a refusal for the limit", third, a)
	}
	for _, w := range []string{"2 stories in progress hold one already", again, pulled} {
		if !strings.Contains(a.Reason, w) {
			t.Errorf("the refusal does not name %q:\n%s", w, a.Reason)
		}
	}
	if strings.Contains(a.Reason, kept) {
		t.Errorf("the refusal names %s, whose namespace is kept from review:\n%s", kept, a.Reason)
	}
	why := lab.unavailable(third)
	if !strings.Contains(why, again) || !strings.Contains(why, pulled) || strings.Contains(why, kept) {
		t.Errorf("why no namespace is available for %s = %q, want %s and %s named and not %s", third, why, again, pulled, kept)
	}
}

// ADR-0292 §3: a namespace stays while its story is in progress, and is torn
// down on a move to ready, on cancellation, and on a teardown its agent asks
// for.
func TestANamespaceIsKeptWhileInProgressAndTornDownWhenItLeaves(t *testing.T) {
	for _, how := range []string{"ready", "cancelled", "asked"} {
		t.Run(how, func(t *testing.T) {
			lab := newKlusterLab(t, klusterBlock)
			story := lab.inProgress("Kept", klHeadA)
			lab.ask(story, kluster.KindDeploy, klAgent)
			lab.drain()
			n := len(lab.kluster.all())
			lab.round()
			lab.round()
			if got := lab.kluster.since(n); len(got) != 0 {
				t.Fatalf("looks at the story in progress ran %v, want its namespace kept", got)
			}
			switch how {
			case "ready":
				lab.move(story, workitem.Ready)
				lab.round()
			case "cancelled":
				lab.move(story, workitem.Cancelled)
				lab.round()
			case "asked":
				a := lab.ask(story, kluster.KindTeardown, klAgent)
				if !a.Started || a.Kind != kluster.KindTeardown {
					t.Fatalf("teardown answer = %+v, want a job started", a)
				}
				lab.drain()
				if j := lab.asked(story); j.Kind != kluster.KindTeardown || j.Outcome != kluster.OutcomePassed || j.ID != a.Job {
					t.Fatalf("the teardown's state = %+v, want it passed", j)
				}
				if evs := lab.klusterEvents(); len(evs) != 2 || evs[1].Fields[inbox.FieldKind] != kluster.KindTeardown {
					t.Fatalf("kluster events = %+v, want the deploy's and the teardown's", evs)
				}
				if lab.kluster.by[len(lab.kluster.by)-1] != klAgent {
					t.Errorf("the teardown was for %v, want %s", lab.kluster.by, klAgent)
				}
			}
			if got := lab.kluster.since(n); strings.Join(got, ";") != "teardown "+story {
				t.Fatalf("calls once %s = %v, want one teardown", how, got)
			}
			ns, _ := kluster.StoryNamespace(story)
			if _, ok, _ := kluster.ReadRecord(lab.root, ns); ok {
				t.Fatalf("the namespace's record is kept after its teardown")
			}
			n = len(lab.kluster.all())
			lab.round()
			if got := lab.kluster.since(n); len(got) != 0 {
				t.Fatalf("a look after the teardown ran %v", got)
			}
		})
	}
}

// ADR-0292 §1, §3: a story deployed on request that enters review at that
// head is not deployed again, its request answered from the record; at a new
// head it is deployed in place; accepted, it is torn down and main promoted.
func TestAStoryInReviewAtItsDeployedHeadIsNotDeployedAgain(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	story := lab.inProgress("Review", klHeadA)
	lab.ask(story, kluster.KindDeploy, klAgent)
	lab.drain()
	lab.move(story, workitem.Review)
	n := len(lab.kluster.all())
	lab.round()
	if got := lab.kluster.since(n); len(got) != 0 {
		t.Fatalf("a look at the story in review at its deployed head ran %v, want nothing", got)
	}
	a := lab.ask(story, kluster.KindDeploy, klAgent)
	if !a.Recorded || a.Commit != klHeadA || a.Outcome != kluster.OutcomePassed || a.Job != "" || a.Refused() {
		t.Fatalf("answer in review at the deployed head = %+v, want the record's", a)
	}
	if n := lab.queued(); n != 0 {
		t.Fatalf("a request in review queued %d jobs", n)
	}

	lab.git.set(story, klHeadB)
	lab.round()
	if got := strings.Join(lab.kluster.since(n), ";"); got != "absent;deploy "+story+" "+klHeadB {
		t.Fatalf("calls at a new head in review = %s, want one deploy in place", got)
	}
	ns, _ := kluster.StoryNamespace(story)
	if r, _, _ := kluster.ReadRecord(lab.root, ns); r.AskedBy != forgeAuthor {
		t.Errorf("the review's deploy is recorded as asked by %q, want %q", r.AskedBy, forgeAuthor)
	}

	n = len(lab.kluster.all())
	lab.accept(story)
	lab.round()
	if got := strings.Join(lab.kluster.since(n), ";"); got != "teardown "+story+";promote main" {
		t.Fatalf("calls after the acceptance = %s, want its teardown and a promotion", got)
	}
}

// ADR-0292 §1: a request for a story in review is answered with the review's
// job while it waits, and otherwise says the review deploys it.
func TestARequestForAStoryInReviewIsAnsweredWithTheReviewsJob(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	story := lab.inReview("Waiting", klHeadA)
	lab.pass.look(context.Background())
	a := lab.ask(story, kluster.KindDeploy, klAgent)
	if a.Job == "" || a.Started || a.Refused() {
		t.Fatalf("answer while the review's deploy waits = %+v, want its job", a)
	}
	if n := lab.queued(); n != 1 {
		t.Fatalf("the request queued another job: %d waiting", n)
	}

	other := lab.inReview("Other", klHeadB) // not looked at yet
	b := lab.ask(other, kluster.KindDeploy, klAgent)
	if !b.Refused() || !strings.Contains(b.Reason, "deploys it itself") {
		t.Fatalf("answer for a story in review with nothing queued = %+v, want it told the review deploys it", b)
	}
	if td := lab.ask(other, kluster.KindTeardown, klAgent); !td.Refused() || !strings.Contains(td.Reason, "in review") {
		t.Fatalf("a teardown for a story in review = %+v, want a refusal", td)
	}
}

// ADR-0292 §5: an asked-for deploy that fails opens no thread, moves nothing,
// and tells its step, exit code, and log in its state and its kluster event.
func TestAFailedAskedDeployOpensNoThreadAndTellsItsEvent(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	story := lab.inProgress("Broken", klHeadA)
	ns, _ := kluster.StoryNamespace(story)
	log := filepath.Join(kluster.LogDir(lab.root, ns), "deploy.log")
	lab.kluster.fail = func(string, string) error {
		return &kluster.StepError{Namespace: ns, Step: kluster.StepDeploy, ExitCode: 3, Log: log, Err: errors.New("exit status 3")}
	}
	a := lab.ask(story, kluster.KindDeploy, klAgent)
	lab.drain()
	if ths := lab.threadsOn(story); len(ths) != 0 {
		t.Fatalf("a failed asked-for deploy opened %d threads", len(ths))
	}
	if got := lab.status(story); got != workitem.InProgress {
		t.Fatalf("the story is %s after its asked-for deploy failed, want it left in progress", got)
	}
	j := lab.asked(story)
	if j.Outcome != kluster.OutcomeFailed || j.FailedStep != kluster.StepDeploy || j.ExitCode == nil || *j.ExitCode != 3 || j.Log != log || j.Commit != klHeadA {
		t.Fatalf("the job's state = %+v, want it failed at the deploy step with exit code 3 and its log", j)
	}
	evs := lab.klusterEvents()
	if len(evs) != 1 {
		t.Fatalf("kluster events = %+v, want one", evs)
	}
	f := evs[0].Fields
	if f[inbox.FieldJob] != a.Job || f[inbox.FieldOutcome] != kluster.OutcomeFailed || f[inbox.FieldFailedStep] != kluster.StepDeploy || f[inbox.FieldExitCode] != "3" || f[inbox.FieldLog] != log {
		t.Fatalf("the event's fields = %v, want the failure's step, exit code, and log", f)
	}
	n := len(lab.kluster.all())
	lab.round()
	if got := lab.kluster.since(n); len(got) != 0 {
		t.Fatalf("a look after the failed asked-for deploy ran %v, want nothing: the agent asks again", got)
	}
}

// ADR-0292 §5, §3: with checks on, an asked-for deploy runs its checks; a
// run that fails ends the job failed at checks with no thread, and the story
// entering review at that head is deployed and checked again.
func TestAnAskedDeploysFailingChecksOpenNoThreadAndReviewRunsTheChecksAlone(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	failing, _ := nsCheck(t, 2)
	lab.withChecks(failing)
	story := lab.inProgress("Checked", klHeadA)
	lab.ask(story, kluster.KindDeploy, klAgent)
	lab.drain()
	if ths := lab.titled(story, checksFailureTitle(story)); len(ths) != 0 {
		t.Fatalf("failing checks of an asked-for deploy opened %d threads", len(ths))
	}
	if j := lab.asked(story); j.Outcome != kluster.OutcomeFailed || j.FailedStep != "checks" || j.ExitCode == nil || *j.ExitCode != 2 {
		t.Fatalf("the job's state = %+v, want it failed at checks with exit code 2", j)
	}
	if got := lab.status(story); got != workitem.InProgress {
		t.Fatalf("the story is %s, want it left in progress", got)
	}
	passing, out := nsCheck(t, 0)
	lab.withChecks(passing)
	lab.move(story, workitem.Review)
	n := len(lab.kluster.all())
	lab.round()
	// I-0362: the deploy passed at the head, so the review runs the checks
	// alone against the namespace as deployed, and deploys nothing
	if got := lab.kluster.since(n); len(got) != 0 {
		t.Fatalf("calls once in review at a head whose deploy passed and checks failed = %v, want none: the checks run alone", got)
	}
	reviewChecked(t, lab, story, klHeadA, out)
	n = len(lab.kluster.all())
	lab.round()
	if got := lab.kluster.since(n); len(got) != 0 {
		t.Fatalf("a look once deploy and checks passed at the head ran %v", got)
	}
}

// reviewChecked fails the test unless the review pass's checks run, not the
// agent's, passed against story's namespace at commit, the check seeing the
// namespace in out.
func reviewChecked(t *testing.T, lab *klusterLab, story, commit, out string) {
	t.Helper()
	if data, _ := os.ReadFile(out); string(data) != strings.ToLower(story) {
		t.Fatalf("the checks saw the namespace %q, want %q: they did not run", data, strings.ToLower(story))
	}
	ns, _ := kluster.StoryNamespace(story)
	r, _, _ := kluster.ReadRecord(lab.root, ns)
	if r.Commit != commit || r.ChecksCommit != commit || r.ChecksOutcome != kluster.OutcomePassed || r.ChecksAskedBy != forgeAuthor {
		t.Fatalf("the record = %+v, want the deploy at %s kept and the review's checks passed there", r, short(commit))
	}
}

// I-0362, ADR-0292 §3: a story whose agent's deploy passed at its head with
// the checks off enters review once they are on and gets the checks alone,
// once, and no deploy.
func TestAStoryEnteringReviewWhoseChecksNeverRanGetsTheChecksAlone(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	lab.withConfig()
	story := lab.inProgress("Unchecked", klHeadA)
	lab.ask(story, kluster.KindDeploy, klAgent)
	lab.drain()
	if j := lab.asked(story); j.Outcome != kluster.OutcomePassed {
		t.Fatalf("the asked deploy = %+v, want it passed", j)
	}
	passing, out := nsCheck(t, 0)
	lab.withChecks(passing)
	lab.move(story, workitem.Review)
	deploys := len(lab.kluster.deploys())
	lab.round()
	if got := lab.kluster.deploys(); len(got) != deploys {
		t.Fatalf("a story whose deploy passed at its head and whose checks never ran was deployed again: %v", got[deploys:])
	}
	reviewChecked(t, lab, story, klHeadA, out)
	_ = os.Remove(out)
	lab.round()
	if data, err := os.ReadFile(out); err == nil {
		t.Fatalf("a look once the checks passed at the head ran them again, seeing %q", data)
	}
}

// ADR-0292 §5, ADR-0335 §3: a job an earlier flai serve left waiting or
// running, of any kind its agent asks for, ends interrupted when the pass
// starts again, with its event and a journal entry saying flai serve asked
// for it again; the request asked again, marked again, is taken in the same
// look and queues the same kind for the same asker, whose state carries again
// from its queuing to its end, and whose own event follows.
func TestAnAskedJobLeftByAnEarlierServeEndsInterruptedAndIsAskedAgainOnce(t *testing.T) {
	for _, c := range []struct {
		name, kind string
		started    bool
	}{
		{"deploy waiting", kluster.KindDeploy, false},
		{"deploy running", kluster.KindDeploy, true},
		{"teardown waiting", kluster.KindTeardown, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab := newKlusterLab(t, klusterBlock)
			var story string
			if c.kind == kluster.KindTeardown {
				story = lab.deployed("Interrupted")
			} else {
				story = lab.inProgress("Interrupted", klHeadA)
			}
			before := len(lab.klusterEvents())
			a := lab.ask(story, c.kind, klAgent)
			if !a.Started {
				t.Fatalf("answer = %+v, want a job started", a)
			}
			if c.started {
				j := lab.asked(story)
				j.StartedAt = lab.opts.Now().UTC()
				if err := kluster.WriteAskedJob(lab.root, j); err != nil {
					t.Fatal(err)
				}
			}
			lab.restart()
			lab.pass.takeRequests(context.Background())
			evs := lab.klusterEvents()[before:]
			if len(evs) != 1 || evs[0].Fields[inbox.FieldOutcome] != kluster.OutcomeInterrupted || evs[0].Fields[inbox.FieldJob] != a.Job {
				t.Fatalf("kluster events = %+v, want one telling the job was interrupted", evs)
			}
			if !againJournaled(lab, a.Job, "flai serve asked for it again") {
				t.Errorf("no journal entry for %s says flai serve asked for it again: %+v", a.Job, lab.entries())
			}
			again := lab.asked(story)
			if again.ID == a.Job || !again.Again || !again.Waiting() || again.Kind != c.kind || again.By != klAgent {
				t.Fatalf("the job's state after a restart = %+v, want a new %s job asked again for %s, waiting", again, c.kind, klAgent)
			}
			if exists(kluster.RequestFile(lab.root, story, c.kind, kluster.RequestSuffix)) {
				t.Errorf("the request asked again was not taken")
			}
			if n := lab.queued(); n != 1 {
				t.Fatalf("queue holds %d jobs, want the one asked again", n)
			}
			lab.pass.takeRequests(context.Background())
			if evs := lab.klusterEvents()[before:]; len(evs) != 1 || lab.queued() != 1 {
				t.Fatalf("a second look told the interruption again or asked again twice: events %+v, %d queued", evs, lab.queued())
			}

			lab.drain()
			j := lab.asked(story)
			if j.ID != again.ID || !j.Ended() || j.StartedAt.IsZero() || j.Outcome != kluster.OutcomePassed || !j.Again {
				t.Fatalf("the job asked again at its end = %+v, want job %s passed, still marked again", j, again.ID)
			}
			evs = lab.klusterEvents()[before:]
			if len(evs) != 2 || evs[1].Fields[inbox.FieldJob] != again.ID || evs[1].Fields[inbox.FieldOutcome] != kluster.OutcomePassed {
				t.Fatalf("kluster events = %+v, want the interruption followed by the new job's pass", evs)
			}
		})
	}
}

// againJournaled reports whether a journal entry of lab's names job and says
// want.
func againJournaled(lab *klusterLab, job, want string) bool {
	for _, e := range lab.entries() {
		if strings.Contains(e.Detail, job) && strings.Contains(e.Detail, want) {
			return true
		}
	}
	return false
}

// againInterrupted asks for story's deploy as klAgent, restarts the pass, and
// takes the requests, the first look of the new serve, answering the job
// interrupted.
func againInterrupted(lab *klusterLab, story string) kluster.Answer {
	lab.t.Helper()
	a := lab.ask(story, kluster.KindDeploy, klAgent)
	if !a.Started {
		lab.t.Fatalf("answer = %+v, want a job started", a)
	}
	lab.restart()
	lab.pass.takeRequests(context.Background())
	return a
}

// againNotAsked fails the test unless story's job state is job, ended
// interrupted and saying to ask for it again, no request of story waits in
// the main checkout's folder, nothing is queued, and its journal entry does
// not say flai serve asked for it again.
func againNotAsked(lab *klusterLab, story, job string) {
	lab.t.Helper()
	j := lab.asked(story)
	if j.ID != job || j.Outcome != kluster.OutcomeInterrupted || !strings.Contains(j.Error, "ask for it again") {
		lab.t.Errorf("the job's state = %+v, want job %s ended interrupted, saying to ask for it again", j, job)
	}
	if exists(kluster.RequestFile(lab.root, story, kluster.KindDeploy, kluster.RequestSuffix)) {
		lab.t.Errorf("flai serve asked for %s's job again", story)
	}
	if n := lab.queued(); n != 0 {
		lab.t.Errorf("queue holds %d jobs, want none asked again", n)
	}
	if againJournaled(lab, job, "flai serve asked for it again") {
		lab.t.Errorf("the journal says flai serve asked for %s again: %+v", job, lab.entries())
	}
}

// ADR-0335 §3: a job that was itself asked again, cut by a restart once more,
// ends interrupted and is not asked again: at most once.
func TestAJobAskedAgainAndInterruptedAgainIsNotAskedAgain(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	story := lab.inProgress("Twice", klHeadA)
	againInterrupted(lab, story)
	again := lab.asked(story)
	if !again.Again || !again.Waiting() {
		t.Fatalf("the job's state after the first restart = %+v, want one asked again, waiting", again)
	}
	lab.restart()
	lab.pass.takeRequests(context.Background())
	againNotAsked(lab, story, again.ID)
	if j := lab.asked(story); !j.Again {
		t.Errorf("the job asked again lost its mark at its interrupted end: %+v", j)
	}
	evs := lab.klusterEvents()
	if len(evs) != 2 || evs[1].Fields[inbox.FieldJob] != again.ID || evs[1].Fields[inbox.FieldOutcome] != kluster.OutcomeInterrupted {
		t.Fatalf("kluster events = %+v, want both jobs told interrupted", evs)
	}
}

// ADR-0335 §3: no job is asked again while a request or a held request of
// its story waits, which wins.
func TestAnInterruptedJobIsNotAskedAgainWhileARequestOfItsStoryWaits(t *testing.T) {
	for _, c := range []struct{ name, suffix, kind string }{
		{"a request", kluster.RequestSuffix, kluster.KindDeploy},
		{"a request of another kind", kluster.RequestSuffix, kluster.KindTeardown},
		{"a held request", kluster.HeldSuffix, kluster.KindDeploy},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab := newKlusterLab(t, klusterBlock)
			story := lab.inProgress("Waiting", klHeadA)
			a := lab.ask(story, kluster.KindDeploy, klAgent)
			lab.restart()
			data, err := json.Marshal(kluster.Request{Story: story, Kind: c.kind, By: klAgent, At: lab.opts.Now()})
			if err != nil {
				t.Fatal(err)
			}
			waiting := kluster.RequestFile(lab.root, story, c.kind, c.suffix)
			if err := os.WriteFile(waiting, data, 0o644); err != nil {
				t.Fatal(err)
			}
			// the sweep sees the request before the look takes it
			if !lab.pass.sweepAsked() {
				t.Fatal("the sweep did not end the job left")
			}
			if !exists(waiting) {
				t.Fatalf("the sweep took the request at %s", waiting)
			}
			if err := os.Remove(waiting); err != nil {
				t.Fatal(err)
			}
			againNotAsked(lab, story, a.Job)
		})
	}
}

// ADR-0335 §3: no job is asked again for a story no longer in a state of the
// active kind, in-progress in the baseline, where asked jobs run.
func TestAnInterruptedJobIsNotAskedAgainForAStoryNoLongerInProgress(t *testing.T) {
	for _, to := range []string{workitem.Ready, workitem.Review} {
		t.Run(to, func(t *testing.T) {
			lab := newKlusterLab(t, klusterBlock)
			story := lab.inProgress("Moved", klHeadA)
			a := lab.ask(story, kluster.KindDeploy, klAgent)
			lab.move(story, to)
			lab.restart()
			lab.pass.takeRequests(context.Background())
			againNotAsked(lab, story, a.Job)
		})
	}
}

// ADR-0335 §3: a request asked again that the pass refuses, as the kluster
// host action turned off across the restart, keeps the refusal and its
// reason as the story's job state and tells it in a kluster event, refused,
// since no asker reads its answer.
func TestARefusedRequestAskedAgainTellsItsRefusalInAnEvent(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	story := lab.inProgress("Refused", klHeadA)
	a := lab.ask(story, kluster.KindDeploy, klAgent)
	lab.mu.Lock()
	lab.on = false
	lab.mu.Unlock()
	lab.restart()
	lab.pass.takeRequests(context.Background())
	evs := lab.klusterEvents()
	if len(evs) != 2 || evs[0].Fields[inbox.FieldJob] != a.Job || evs[0].Fields[inbox.FieldOutcome] != kluster.OutcomeInterrupted ||
		evs[1].Fields[inbox.FieldOutcome] != kluster.OutcomeRefused || evs[1].Fields[inbox.FieldKind] != kluster.KindDeploy {
		t.Fatalf("kluster events = %+v, want the interruption followed by the refusal of the request asked again", evs)
	}
	j := lab.asked(story)
	if j.ID != evs[1].Fields[inbox.FieldJob] || j.Outcome != kluster.OutcomeRefused || !j.Again || !j.Ended() || !strings.Contains(j.Error, "kluster host action is off") {
		t.Fatalf("the job's state = %+v, want the request asked again ended refused, saying why", j)
	}
	if evs[1].Fields[inbox.FieldReason] != j.Error || evs[0].Fields[inbox.FieldReason] != "" {
		t.Errorf("kluster events = %+v, want the refusal's to carry its reason, %q, and the interruption's none", evs, j.Error)
	}
	if !againJournaled(lab, j.ID, "asked for it again after its restart and ran nothing") {
		t.Errorf("no journal entry tells the refusal of %s: %+v", j.ID, lab.entries())
	}
	if n := lab.queued(); n != 0 {
		t.Errorf("a refused request asked again queued %d jobs", n)
	}
}

// deployed makes a story in progress at klHeadA whose agent asked for a
// deploy that passed, its checks with it while the lab's checks are on.
func (lab *klusterLab) deployed(title string) string {
	lab.t.Helper()
	story := lab.inProgress(title, klHeadA)
	if a := lab.ask(story, kluster.KindDeploy, "agent-"+story); !a.Started {
		lab.t.Fatalf("the deploy of %s was not queued: %+v", story, a)
	}
	lab.drain()
	if j := lab.asked(story); j.Outcome != kluster.OutcomePassed {
		lab.t.Fatalf("the deploy of %s = %+v, want it passed", story, j)
	}
	return story
}

// ADR-0292 §1, §2, §6: a checks run a story's agent asks for runs against its
// namespace as deployed, with its variables, and is recorded with its commit,
// outcome, log, and who asked, in the namespace's record, the story's checks
// status, its job state, its kluster event, and the journal; a pass resolves
// the story's open checks thread, and nothing is deployed again.
func TestAnAskedChecksRunIsRecordedWithItsCommitOutcomeLogAndAsker(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	cfg, out := nsCheck(t, 0)
	lab.withChecks(cfg)
	story := lab.deployed("Checked")
	agent := "agent-" + story
	ns, _ := kluster.StoryNamespace(story)
	lab.pass.report(lab.repo, story, checksFailureTitle(story), "an earlier review's checks failed")
	_ = os.Remove(out)
	calls := len(lab.kluster.all())
	journal := len(lab.entries())

	a := lab.ask(story, kluster.KindChecks, agent)
	if a.Refused() || !a.Started || a.Job == "" || a.Kind != kluster.KindChecks || a.Ahead != 0 {
		t.Fatalf("answer = %+v, want a checks job started with none ahead", a)
	}
	if j := lab.asked(story); j.ID != a.Job || j.Kind != kluster.KindChecks || !j.Waiting() || j.Namespace != ns {
		t.Fatalf("the job's state at queue = %+v, want checks job %s waiting against %s", j, a.Job, ns)
	}
	lab.drain()
	if data, _ := os.ReadFile(out); string(data) != ns {
		t.Fatalf("the checks saw the namespace %q, want %q", data, ns)
	}
	if got := lab.kluster.since(calls); len(got) != 0 {
		t.Errorf("an asked checks run called the kluster: %v", got)
	}
	run, ok := lab.checks().State(story)
	if !ok || run.Outcome != kluster.OutcomePassed || run.AskedBy != agent || run.Commit != klHeadA || run.Namespace != ns || run.Log == "" {
		t.Fatalf("checks status = %+v, want a passed run at %s against %s asked by %s", run, short(klHeadA), ns, agent)
	}
	r, _, _ := kluster.ReadRecord(lab.root, ns)
	if r.ChecksCommit != klHeadA || r.ChecksOutcome != kluster.OutcomePassed || r.ChecksLog != run.Log {
		t.Errorf("the namespace's record = %+v, want the checks passed at %s with log %s", r, short(klHeadA), run.Log)
	}
	j := lab.asked(story)
	if !j.Ended() || j.StartedAt.IsZero() || j.Outcome != kluster.OutcomePassed || j.Commit != klHeadA || j.Log != run.Log || j.ExitCode != nil || j.Checks == nil {
		t.Fatalf("the job's state at its end = %+v, want it passed at %s with the run's log", j, short(klHeadA))
	}
	if c := j.Checks; c.Outcome != kluster.OutcomePassed || c.Commit != klHeadA || c.Log != run.Log || len(c.Checks) != 1 ||
		c.Checks[0].Name != "golden" || c.Checks[0].Outcome != kluster.OutcomePassed || c.Checks[0].ExitCode == nil || *c.Checks[0].ExitCode != 0 || c.Checks[0].Log != run.Log {
		t.Errorf("the job's checks = %+v, want golden passed with exit code 0 and the run's log", c)
	}
	evs := lab.klusterEvents()
	last := evs[len(evs)-1].Fields
	if last[inbox.FieldJob] != a.Job || last[inbox.FieldKind] != kluster.KindChecks || last[inbox.FieldOutcome] != kluster.OutcomePassed || last[inbox.FieldCommit] != klHeadA || last[inbox.FieldLog] != run.Log {
		t.Errorf("the checks job's event = %v, want it passed at %s with the run's log", last, short(klHeadA))
	}
	entries := lab.entries()[journal:]
	if len(entries) == 0 {
		t.Fatal("the checks run kept nothing in the journal")
	}
	for _, e := range entries {
		if e.By != agent || !strings.Contains(e.Detail, "checks of "+story) || !strings.Contains(e.Detail, "asked by "+agent) {
			t.Errorf("journal entry %+v does not name the checks and who asked", e)
		}
	}
	if ths := lab.titled(story, checksFailureTitle(story)); len(ths) != 1 || ths[0].Open() {
		t.Errorf("the passing run did not resolve the story's checks thread")
	}
}

// ADR-0292 §5: a checks run its agent asked for that fails opens no thread,
// sends nothing back, and its state and event name the check, its exit code,
// and the log; its outcome goes in the namespace's record.
func TestAFailedAskedChecksRunOpensNoThreadAndItsEventNamesTheCheck(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	passing, _ := nsCheck(t, 0)
	lab.withChecks(passing)
	story := lab.deployed("Failing")
	failing, _ := nsCheck(t, 3)
	lab.withChecks(failing)

	a := lab.ask(story, kluster.KindChecks, klAgent)
	lab.drain()
	if ths := lab.titled(story, checksFailureTitle(story)); len(ths) != 0 {
		t.Fatalf("a failed asked checks run opened %d threads", len(ths))
	}
	if got := lab.status(story); got != workitem.InProgress {
		t.Fatalf("the story is %s after its asked checks run failed, want it left in progress", got)
	}
	run, _ := lab.checks().State(story)
	j := lab.asked(story)
	if j.ID != a.Job || j.Outcome != kluster.OutcomeFailed || j.FailedStep != "golden" || j.ExitCode == nil || *j.ExitCode != 3 || j.Log != run.Log || !strings.Contains(j.Error, "the check golden") {
		t.Fatalf("the job's state = %+v, want it failed at the check golden with exit code 3 and the run's log", j)
	}
	if c := j.Checks; c == nil || c.Outcome != kluster.OutcomeFailed || len(c.Checks) != 1 || c.Checks[0].Outcome != kluster.OutcomeFailed || *c.Checks[0].ExitCode != 3 {
		t.Errorf("the job's checks = %+v, want golden failed with exit code 3", c)
	}
	evs := lab.klusterEvents()
	f := evs[len(evs)-1].Fields
	if f[inbox.FieldJob] != a.Job || f[inbox.FieldKind] != kluster.KindChecks || f[inbox.FieldOutcome] != kluster.OutcomeFailed || f[inbox.FieldFailedStep] != "golden" || f[inbox.FieldExitCode] != "3" || f[inbox.FieldLog] != run.Log {
		t.Fatalf("the event's fields = %v, want the failed check, its exit code, and the log", f)
	}
	ns, _ := kluster.StoryNamespace(story)
	if r, _, _ := kluster.ReadRecord(lab.root, ns); r.ChecksCommit != klHeadA || r.ChecksOutcome != kluster.OutcomeFailed || r.ChecksLog != run.Log {
		t.Errorf("the namespace's record = %+v, want the failed checks run kept", r)
	}
}

// S-1043 criterion 3 (row B64): an asked checks run whose story's worktree
// is gone by the time it runs ends refused, its words keeping flai stream
// open for the agent, and its state carries the operator's Open the
// narrative.
func TestKlusterRequestsAskedChecksWithNoWorktreeCarryOpenTheNarrative(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	passing, _ := nsCheck(t, 0)
	lab.withChecks(passing)
	story := lab.deployed("Gone")

	a := lab.ask(story, kluster.KindChecks, klAgent)
	if a.Refused() || !a.Started {
		t.Fatalf("answer = %+v, want a checks job queued", a)
	}
	if err := os.RemoveAll(lab.repo.WorktreePath(story)); err != nil {
		t.Fatal(err)
	}
	lab.drain()
	j := lab.asked(story)
	if j.ID != a.Job || j.Outcome != kluster.OutcomeRefused || !strings.Contains(j.Error, "has no worktree") || !strings.Contains(j.Error, "flai stream open "+story) {
		t.Fatalf("the job's state = %+v, want it refused naming flai stream open", j)
	}
	klusterActSame(t, "the checks job's state", j.Actions, []actions.Action{actions.OpenNarrative(story)})
}

// ADR-0292 §1: a checks request flai serve cannot run is refused at once,
// saying why and what to do, and queues nothing. S-1033: a namespace not
// deployed at the head carries the operator's Deploy then Run the checks,
// the checks or the kluster host action off its Turn on, each named beside
// the agent's command, and no checks named none, its words naming the
// Features page.
func TestAChecksRequestIsRefusedSayingWhy(t *testing.T) {
	deployFirst := func(story string) []actions.Action {
		return []actions.Action{actions.Deploy(story), actions.RunChecks(story)}
	}
	wants := map[string]func(string) []actions.Action{
		"never deployed":           deployFirst,
		"its deploy failed":        deployFirst,
		"deployed at another head": deployFirst,
		"checks action off":        klusterRefActTurnOn("checks"),
		"kluster action off":       klusterRefActTurnOn("kluster"),
	}
	failingDeploy := func(lab *klusterLab, story string) {
		ns, _ := kluster.StoryNamespace(story)
		lab.kluster.fail = func(string, string) error {
			return &kluster.StepError{Namespace: ns, Step: kluster.StepDeploy, ExitCode: 2, Err: errors.New("exit status 2")}
		}
		lab.ask(story, kluster.KindDeploy, klAgent)
		lab.drain()
	}
	passingDeploy := func(lab *klusterLab, story string) {
		lab.ask(story, kluster.KindDeploy, klAgent)
		lab.drain()
	}
	checks, _ := nsCheck(t, 0)
	off, none := checks, checks
	off.Enabled, none.Commands = false, nil
	for _, c := range []struct {
		name, block string
		cfg         ChecksConfig
		set         func(lab *klusterLab, story string)
		want        []string
	}{
		{"never deployed", klusterBlock, checks, nil, []string{"was never deployed", "deploy it first with flai kluster deploy", "--job", "kluster_deploy", "**Run the checks**"}},
		{"its deploy failed", klusterBlock, checks, failingDeploy, []string{"ended failed, not passed", "deploy it first", "kluster_deploy"}},
		{"deployed at another head", klusterBlock, checks, func(lab *klusterLab, s string) {
			passingDeploy(lab, s)
			lab.git.set(s, klHeadB)
		}, []string{"deployed at " + short(klHeadA), "not at the story branch's head " + short(klHeadB), "deploy it first"}},
		{"checks action off", klusterBlock, off, nil, []string{"checks host action is off", "flai serve enable checks", "operator's", "**Turn on checks**"}},
		{"no checks named", klusterBlock, none, nil, []string{"no checks are named", "flai serve checks set", "operator's", "the Checks section of the Features page", "checks: in the manifest"}},
		{"kluster action off", klusterBlock, checks, func(lab *klusterLab, _ string) { lab.setOn(false) }, []string{"kluster host action is off", "flai serve enable kluster", "**Turn on kluster**"}},
		{"no deploy", klusterNoDeploy, checks, nil, []string{"not set up yet", "runs no checks"}},
		{"another column", klusterBlock, checks, func(lab *klusterLab, s string) {
			passingDeploy(lab, s)
			lab.move(s, workitem.Ready)
		}, []string{"is ready", "only while the story is in progress"}},
		{"uncommitted changes", klusterBlock, checks, func(lab *klusterLab, s string) {
			passingDeploy(lab, s)
			lab.git.setDirty(lab.repo.WorktreePath(s), " M flai/cmd/x.go\n")
		}, []string{"uncommitted changes", "flai/cmd/x.go", "Commit them"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab := newKlusterLab(t, c.block)
			lab.withChecks(c.cfg)
			story := lab.inProgress("Refused", klHeadA)
			if c.set != nil {
				c.set(lab, story)
			}
			calls := len(lab.kluster.all())
			a := lab.ask(story, kluster.KindChecks, klAgent)
			if !a.Refused() || a.Job != "" || a.Started {
				t.Fatalf("answer = %+v, want a refusal", a)
			}
			for _, w := range c.want {
				if !strings.Contains(a.Reason, w) {
					t.Errorf("the refusal does not say %q:\n%s", w, a.Reason)
				}
			}
			klusterActSame(t, "the answer to "+c.name, a.Actions, klusterRefActOf(wants, c.name, story))
			if n := lab.queued(); n != 0 {
				t.Errorf("a refused request queued %d jobs", n)
			}
			if j, ok, _ := kluster.ReadAskedJob(lab.root, story); ok && j.Kind == kluster.KindChecks {
				t.Errorf("a refused request wrote a checks job's state: %+v", j)
			}
			lab.drain()
			if got := lab.kluster.since(calls); len(got) != 0 {
				t.Errorf("a refused request ran %v", got)
			}
		})
	}
}

// ADR-0292 §1, §3: a checks request waits in the one queue behind the jobs
// ahead of it, and runs after them, one at a time.
func TestAChecksRequestQueuedBehindADeployRunsAfterIt(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	cfg, _ := nsCheck(t, 0)
	lab.withChecks(cfg)
	story := lab.deployed("Checked")
	other := lab.inProgress("Deployed", klHeadB)
	journal := len(lab.entries())

	if d := lab.ask(other, kluster.KindDeploy, "agent-"+other); !d.Started || d.Ahead != 0 {
		t.Fatalf("the other story's deploy = %+v, want it started with none ahead", d)
	}
	a := lab.ask(story, kluster.KindChecks, klAgent)
	if !a.Started || a.Ahead != 1 {
		t.Fatalf("the checks request behind a deploy = %+v, want it started with 1 ahead", a)
	}
	lab.drain()
	var order []string
	for _, e := range lab.entries()[journal:] {
		if e.Outcome == "started" {
			order = append(order, strings.SplitN(e.Detail, " at ", 2)[0])
		}
	}
	ns, _ := kluster.StoryNamespace(story)
	otherNS, _ := kluster.StoryNamespace(other)
	want := []string{"deploy of " + other + " into " + otherNS, "checks of " + other + " against " + otherNS, "checks of " + story + " against " + ns}
	if strings.Join(order, ";") != strings.Join(want, ";") {
		t.Fatalf("jobs started in the order %v, want %v", order, want)
	}
	if j := lab.asked(story); j.ID != a.Job || j.Outcome != kluster.OutcomePassed {
		t.Errorf("the checks job's state = %+v, want it passed", j)
	}
}

// ADR-0292 §1: one job per story: a checks request while a job of the story
// waits is answered with that job, a deploy's or a checks run's, and queues
// nothing; a deploy request while its checks run waits is answered with it.
func TestAChecksRequestWhileAJobOfTheStoryWaitsIsAnsweredWithIt(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	cfg, _ := nsCheck(t, 0)
	lab.withChecks(cfg)
	story := lab.deployed("Checked")

	a := lab.ask(story, kluster.KindChecks, klAgent)
	if !a.Started {
		t.Fatalf("answer = %+v, want a checks job started", a)
	}
	if again := lab.ask(story, kluster.KindChecks, klAgent); again.Started || again.Job != a.Job || again.Refused() {
		t.Fatalf("a checks request while the checks job waits = %+v, want job %s found", again, a.Job)
	}
	if d := lab.ask(story, kluster.KindDeploy, klAgent); d.Started || d.Job != a.Job || d.Refused() {
		t.Fatalf("a deploy request while the checks job waits = %+v, want job %s found", d, a.Job)
	}
	if n := lab.queued(); n != 1 {
		t.Fatalf("queue holds %d jobs, want the one checks job", n)
	}
	lab.drain()

	lab.git.set(story, klHeadB)
	d := lab.ask(story, kluster.KindDeploy, klAgent)
	if c := lab.ask(story, kluster.KindChecks, klAgent); c.Started || c.Job != d.Job || c.Refused() {
		t.Fatalf("a checks request while the deploy waits = %+v, want the deploy's job %s", c, d.Job)
	}
	if n := lab.queued(); n != 1 {
		t.Fatalf("queue holds %d jobs, want the one deploy", n)
	}
}

// ADR-0292 §1: a checks request for a story in review whose deploy and checks
// passed at its head is answered from the record, its checks run's commit,
// outcome, and log, and queues nothing.
func TestAChecksRequestForAStoryInReviewIsAnsweredFromTheRecord(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	cfg, _ := nsCheck(t, 0)
	lab.withChecks(cfg)
	story := lab.inReview("Review", klHeadA)
	lab.round()
	ns, _ := kluster.StoryNamespace(story)
	r, _, _ := kluster.ReadRecord(lab.root, ns)
	if r.ChecksLog == "" || r.AskedBy != forgeAuthor {
		t.Fatalf("the review's record = %+v, want its checks log kept and asked by %s", r, forgeAuthor)
	}
	if run, _ := lab.checks().State(story); run.AskedBy != forgeAuthor || run.Commit != klHeadA || run.Namespace != ns {
		t.Errorf("the review's checks status = %+v, want it asked by %s at %s against %s", run, forgeAuthor, short(klHeadA), ns)
	}
	a := lab.ask(story, kluster.KindChecks, klAgent)
	if !a.Recorded || a.Commit != klHeadA || a.Outcome != kluster.OutcomePassed || a.Log != r.ChecksLog || a.Job != "" || a.Refused() {
		t.Fatalf("answer in review = %+v, want the record's checks run", a)
	}
	if n := lab.queued(); n != 0 {
		t.Fatalf("a checks request in review queued %d jobs", n)
	}
}

// I-0448: a checks request for a story in review while the review's deploy
// runs is answered with that deploy, whose checks run as its tail: it names
// the job's kind, queues nothing, and gives the checks runs' log folder, not
// the namespace's deploy logs.
func TestAChecksRequestWhileTheReviewsDeployRunsIsAnsweredWithItsKindAndTheChecksLog(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	cfg, _ := nsCheck(t, 0)
	lab.withChecks(cfg)
	story := lab.inReview("Review", klHeadA)
	lab.kluster.gate = make(chan struct{})
	lab.kluster.started = make(chan string, 1)
	lab.pass.look(context.Background())
	drained := make(chan struct{})
	go func() {
		defer close(drained)
		lab.drain()
	}()
	if got := <-lab.kluster.started; got != story {
		t.Fatalf("the deploy that runs is %s's, want %s's", got, story)
	}

	a := lab.ask(story, kluster.KindChecks, klAgent)
	queued := lab.queued()
	lab.kluster.gate <- struct{}{}
	<-drained
	if !strings.HasPrefix(a.Job, story+"-deploy-") || a.JobKind != kluster.KindDeploy || a.Kind != kluster.KindChecks || a.Started || a.Refused() || a.Recorded {
		t.Fatalf("answer = %+v, want the review's running deploy found, its kind named", a)
	}
	if want := lab.checks().Dir(); a.Log != want {
		t.Errorf("answer's log = %s, want the checks runs' log folder %s", a.Log, want)
	}
	if queued != 0 {
		t.Errorf("the checks request queued %d jobs, want none", queued)
	}
}

// S-0743: under a workflow with in-progress and review renamed and a state
// of the active kind between them, an agent's request is taken in either
// active state and counted against kluster.agent_namespaces, refused in a
// queue state naming the active state to move to, and answered as the
// review's in the state the acceptance leaves from.
func TestAKlusterRequestFollowsTheWorkflowsKinds(t *testing.T) {
	lab := klRenamedLab(t)
	doing := lab.klStory("Doing", klHeadA, "ready", "doing")
	inTesting := lab.klStory("Testing", klHeadB, "ready", "doing", "testing")
	for _, s := range []string{doing, inTesting} {
		if a := lab.ask(s, kluster.KindDeploy, "agent-"+s); !a.Started {
			t.Fatalf("a request for %s in an active state = %+v, want it started", s, a)
		}
	}
	lab.drain()

	third := lab.klStory("Third", klHeadC, "ready", "doing")
	a := lab.ask(third, kluster.KindDeploy, "agent-"+third)
	if !a.Refused() || !strings.Contains(a.Reason, doing) || !strings.Contains(a.Reason, inTesting) {
		t.Fatalf("a third story's answer = %+v, want a refusal for the limit naming %s and %s", a, doing, inTesting)
	}

	queued := lab.klStory("Queued", klHeadC, "ready")
	if q := lab.ask(queued, kluster.KindDeploy, "agent-"+queued); !q.Refused() || !strings.Contains(q.Reason, "is ready") || !strings.Contains(q.Reason, "move it to doing first") {
		t.Fatalf("a request for a ready story = %+v, want a refusal naming doing", q)
	}

	lab.move(inTesting, "awaiting")
	if b := lab.ask(third, kluster.KindDeploy, "agent-"+third); !b.Started {
		t.Fatalf("a story awaiting its acceptance counted against the limit: %+v", b)
	}
	if td := lab.ask(inTesting, kluster.KindTeardown, "agent-"+inTesting); !td.Refused() || !strings.Contains(td.Reason, "is in awaiting") {
		t.Fatalf("a teardown for a story awaiting its acceptance = %+v, want the review's refusal", td)
	}
}

// agentAsked is story's job state in its agent folder, failing the test when
// it has none.
func (lab *klusterLab) agentAsked(story string) kluster.AskedJob {
	lab.t.Helper()
	j, ok, err := kluster.AgentRequests(lab.root, story).ReadAskedJob(story)
	if err != nil || !ok {
		lab.t.Fatalf("%s has no kluster job state in its agent folder: %v", story, err)
	}
	return j
}

// noHostFiles fails the test when the main checkout's requests folder holds
// a request, a taken request, or an answer for story's kind.
func (lab *klusterLab) noHostFiles(story, kind string) {
	lab.t.Helper()
	for _, suffix := range []string{kluster.RequestSuffix, kluster.TakenSuffix, kluster.AnswerSuffix} {
		if path := kluster.RequestFile(lab.root, story, kind, suffix); exists(path) {
			lab.t.Errorf("%s is in the main checkout's requests folder, want the request kept in its story's agent folder", path)
		}
	}
}

// ADR-0327 §2, I-0405: a request a story's container writes in its story's
// agent folder is taken, answered there, not in the main checkout's folder,
// and queues the job, whose state reaches the agent folder when it is
// queued, when it starts, and when it ends, and the main checkout's folder
// too; a story with no agent folder gets none made.
func TestARequestInAStorysAgentFolderIsTakenAndAnsweredThere(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	story := lab.inProgress("Contained", klHeadA)
	host := lab.inProgress("On the host", klHeadB)

	a := lab.askIn(kluster.AgentRequests(lab.root, story), story, kluster.KindDeploy, klAgent)
	if a.Refused() || !a.Started || a.Job == "" || a.Story != story {
		t.Fatalf("answer = %+v, want a job started", a)
	}
	lab.noHostFiles(story, kluster.KindDeploy)
	if n := lab.queued(); n != 1 {
		t.Fatalf("queue holds %d jobs, want the one asked for", n)
	}
	if j := lab.agentAsked(story); j.ID != a.Job || !j.Waiting() || j.By != klAgent {
		t.Fatalf("the job's state at queue in the agent folder = %+v, want job %s waiting", j, a.Job)
	}
	if j := lab.asked(story); j.ID != a.Job || !j.Waiting() {
		t.Fatalf("the job's state at queue in the main checkout's folder = %+v, want job %s waiting", j, a.Job)
	}

	lab.pass.mu.Lock()
	queued := lab.pass.queue[0]
	lab.pass.mu.Unlock()
	lab.pass.startAsked(queued)
	if j := lab.agentAsked(story); j.ID != a.Job || !j.Running() {
		t.Fatalf("the job's state at its start in the agent folder = %+v, want job %s running", j, a.Job)
	}

	if b := lab.ask(host, kluster.KindDeploy, "agent-"+host); !b.Started {
		t.Fatalf("answer on the host = %+v, want a job started", b)
	}
	lab.drain()
	for where, j := range map[string]kluster.AskedJob{"agent": lab.agentAsked(story), "main": lab.asked(story)} {
		if j.ID != a.Job || !j.Ended() || j.Outcome != kluster.OutcomePassed || j.Commit != klHeadA {
			t.Errorf("the job's state at its end in the %s folder = %+v, want job %s passed at %s", where, j, a.Job, short(klHeadA))
		}
	}
	if j := lab.asked(host); !j.Ended() {
		t.Errorf("the host story's job state = %+v, want it ended", j)
	}
	if dir := kluster.AgentRequestsDir(lab.root, host); exists(dir) {
		t.Errorf("%s was made for a story that has no agent folder", dir)
	}
	if evs := lab.klusterEvents(); len(evs) != 2 {
		t.Errorf("kluster events = %+v, want one for each job", evs)
	}
}

// ADR-0327 §2, ADR-0292 §1: a request in a story's agent folder for another
// story is refused there, saying whose the folder is, and queues nothing.
func TestARequestInAStorysAgentFolderForAnotherStoryIsRefused(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	story := lab.inProgress("Asker", klHeadA)
	other := lab.inProgress("Other", klHeadB)

	a := lab.askIn(kluster.AgentRequests(lab.root, story), other, kluster.KindDeploy, klAgent)
	if !a.Refused() || a.Job != "" || a.Started || a.Story != other {
		t.Fatalf("answer = %+v, want a refusal", a)
	}
	for _, w := range []string{"is " + story + "'s", "its own story's kluster jobs alone", "nothing is queued"} {
		if !strings.Contains(a.Reason, w) {
			t.Errorf("the refusal does not say %q:\n%s", w, a.Reason)
		}
	}
	lab.noHostFiles(other, kluster.KindDeploy)
	if n := lab.queued(); n != 0 {
		t.Errorf("a refused request queued %d jobs", n)
	}
	for _, s := range []string{story, other} {
		if _, ok, _ := kluster.ReadAskedJob(lab.root, s); ok {
			t.Errorf("a refused request wrote %s's job state", s)
		}
	}
	lab.drain()
	if got := lab.kluster.all(); len(got) != 0 {
		t.Errorf("a refused request ran %v", got)
	}
}

// ADR-0327 §2: a role's agent folder, such as the orchestrator's, is passed
// over: a request in it is not taken and not answered.
func TestARequestInARolesAgentFolderIsLeft(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	story := lab.inProgress("Role", klHeadA)
	in := kluster.Requests{Dir: filepath.Join(lab.root, ".flai-cache", "agents", "orchestrator", "kluster-requests")}
	if err := os.MkdirAll(in.Dir, 0o755); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(kluster.Request{Story: story, Kind: kluster.KindDeploy, By: "orchestrator", At: lab.opts.Now()})
	if err != nil {
		t.Fatal(err)
	}
	request := in.File(story, kluster.KindDeploy, kluster.RequestSuffix)
	if err := os.WriteFile(request, data, 0o644); err != nil {
		t.Fatal(err)
	}
	lab.pass.takeRequests(context.Background())
	if !exists(request) {
		t.Errorf("the request in the orchestrator's folder was taken")
	}
	for _, suffix := range []string{kluster.TakenSuffix, kluster.AnswerSuffix} {
		if path := in.File(story, kluster.KindDeploy, suffix); exists(path) {
			t.Errorf("%s was written for a request in a role's folder", path)
		}
	}
	lab.noHostFiles(story, kluster.KindDeploy)
	if n := lab.queued(); n != 0 {
		t.Errorf("a request in a role's folder queued %d jobs", n)
	}
}

// ADR-0327 §2, ADR-0335 §3: a job an earlier flai serve left unended, for a
// story with an agent folder, ends interrupted with one event, and the job
// asked again in its place reaches the main checkout's folder and the
// story's.
func TestAnAskedJobLeftByAnEarlierServeEndsInterruptedInTheAgentFolderToo(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	story := lab.inProgress("Interrupted", klHeadA)
	if err := os.MkdirAll(kluster.AgentRequestsDir(lab.root, story), 0o700); err != nil {
		t.Fatal(err)
	}
	a := lab.ask(story, kluster.KindDeploy, klAgent)
	if j := lab.agentAsked(story); j.ID != a.Job || !j.Waiting() {
		t.Fatalf("the job's state at queue in the agent folder = %+v, want job %s waiting", j, a.Job)
	}
	lab.restart()
	lab.pass.takeRequests(context.Background())
	again := lab.asked(story)
	for where, j := range map[string]kluster.AskedJob{"agent": lab.agentAsked(story), "main": again} {
		if j.ID == a.Job || j.ID != again.ID || !j.Again || !j.Waiting() {
			t.Errorf("the job's state after a restart in the %s folder = %+v, want the job asked again in place of %s, waiting", where, j, a.Job)
		}
	}
	lab.pass.takeRequests(context.Background())
	if evs := lab.klusterEvents(); len(evs) != 1 || evs[0].Fields[inbox.FieldOutcome] != kluster.OutcomeInterrupted || evs[0].Fields[inbox.FieldJob] != a.Job {
		t.Fatalf("kluster events = %+v, want one telling the job was interrupted", evs)
	}
}

// drained is the lab's pass sharing a drain with flai serve's upgrader, as
// serve.go gives it (ADR-0335 §4).
func (lab *klusterLab) drained() *jobDrain {
	d := &jobDrain{}
	lab.pass.upgrade = d
	return d
}

// counted is how many jobs d counts, and the kluster passes' share.
func counted(d *jobDrain) (jobs, klusterJobs int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.jobs, d.klusterJobs
}

// woken reports whether the pass's worker was woken, and takes the wake.
func (lab *klusterLab) woken() bool {
	select {
	case <-lab.pass.wake:
		return true
	default:
		return false
	}
}

// I-0431, ADR-0335 §4: the worker counts each kluster job in the upgrade's
// drain from its start to its end; while an upgrade waits on the drain it
// starts no job, the jobs queued wait, and a look may still queue; once the
// drain lifts, the next look for requests wakes the worker, which runs them.
func TestNoKlusterJobStartsWhileTheDrainHolds(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	d := lab.drained()
	lab.kluster.gate = make(chan struct{})
	lab.kluster.started = make(chan string, 1)
	lab.inReview("First", klHeadA)
	lab.inReview("Second", klHeadB)
	ctx := context.Background()
	lab.pass.look(ctx)
	if n := lab.queued(); n != 2 {
		t.Fatalf("queue holds %d jobs, want the two review deploys", n)
	}
	worked := make(chan struct{})
	go func() {
		defer close(worked)
		lab.pass.drain(ctx)
	}()
	<-lab.kluster.started
	if jobs, kl, _ := d.hold("1.116.0"); jobs != 1 || kl != 1 {
		t.Fatalf("the drain counts %d jobs, %d of them kluster jobs, while a deploy runs; want 1 and 1", jobs, kl)
	}
	lab.kluster.gate <- struct{}{}
	<-worked
	if jobs, kl := counted(d); jobs != 0 || kl != 0 {
		t.Fatalf("the drain counts %d jobs, %d kluster jobs, once the deploy ended; want none", jobs, kl)
	}
	if got := lab.kluster.deploys(); len(got) != 1 {
		t.Fatalf("deploys = %v, want only the one that ran when the drain began to hold", got)
	}
	if n := lab.queued(); n != 1 {
		t.Fatalf("queue holds %d jobs, want the second deploy waiting", n)
	}

	lab.inReview("Third", klHeadC)
	lab.round()
	if n := lab.queued(); n != 2 {
		t.Fatalf("queue holds %d jobs while the drain holds, want the look to queue the third deploy beside the second", n)
	}
	if got := lab.kluster.deploys(); len(got) != 1 {
		t.Fatalf("deploys = %v while the drain holds, want no job started", got)
	}
	lab.woken()
	lab.pass.takeRequests(ctx)
	if lab.woken() {
		t.Fatal("the worker was woken while the drain holds")
	}

	lab.kluster.mu.Lock()
	lab.kluster.gate, lab.kluster.started = nil, nil
	lab.kluster.mu.Unlock()
	d.lift()
	lab.pass.takeRequests(ctx)
	if !lab.woken() {
		t.Fatal("the worker was not woken for the jobs queued once the drain lifted")
	}
	lab.drain()
	if got := lab.kluster.deploys(); len(got) != 3 {
		t.Fatalf("deploys = %v once the drain lifted, want all three", got)
	}
	if jobs, kl := counted(d); jobs != 0 || kl != 0 || lab.queued() != 0 {
		t.Errorf("the drain counts %d jobs, %d kluster jobs, with %d queued, once all ended; want none", jobs, kl, lab.queued())
	}
}

// ADR-0335 §4: while an upgrade waits on the drain, a request the pass would
// queue a job for is held beside it, in the main checkout's folder or the
// story's agent folder, answered held with a reason naming the release and
// the kluster event, not refused, and queues nothing; a request answered with
// a refusal is refused as before. At the first look for requests once the
// drain lifts, each held request is put back and taken, and its job runs.
func TestAKlusterRequestIsHeldWhileTheDrainHoldsAndPutBackOnceItLifts(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	d := lab.drained()
	story := lab.inProgress("Held", klHeadA)
	contained := lab.inProgress("Contained", klHeadB)
	d.hold("1.116.0")
	host, agent := kluster.HostRequests(lab.root), kluster.AgentRequests(lab.root, contained)

	a := lab.ask(story, kluster.KindDeploy, klAgent)
	b := lab.askIn(agent, contained, kluster.KindDeploy, "agent-"+contained)
	for _, c := range []struct {
		a     kluster.Answer
		story string
		held  string
	}{{a, story, host.File(story, kluster.KindDeploy, kluster.HeldSuffix)}, {b, contained, agent.File(contained, kluster.KindDeploy, kluster.HeldSuffix)}} {
		if !c.a.Held || c.a.Refused() || c.a.Started || c.a.Job != "" || c.a.Story != c.story || c.a.Kind != kluster.KindDeploy {
			t.Errorf("answer = %+v, want %s's deploy held", c.a, c.story)
		}
		for _, want := range []string{"flai 1.116.0", "at most 45 minutes", "queues it once it has restarted", "kluster event", "wait_for_events"} {
			if !strings.Contains(c.a.Reason, want) {
				t.Errorf("the held answer's reason does not say %q: %s", want, c.a.Reason)
			}
		}
		if !exists(c.held) {
			t.Errorf("%s's request is not kept held at %s", c.story, c.held)
		}
		if _, ok, _ := kluster.ReadAskedJob(lab.root, c.story); ok {
			t.Errorf("%s has a job state for a request held", c.story)
		}
	}
	if !host.Waits(story) {
		t.Errorf("%s's held request does not wait, so a sweep would ask again beside it", story)
	}
	if n := lab.queued(); n != 0 {
		t.Fatalf("queue holds %d jobs, want none while the drain holds", n)
	}
	if r := lab.ask(story, kluster.KindTeardown, klAgent); !r.Refused() || r.Held {
		t.Errorf("a teardown with no record = %+v, want it refused as before, not held", r)
	}
	lab.pass.takeRequests(context.Background())
	if !exists(host.File(story, kluster.KindDeploy, kluster.HeldSuffix)) || lab.queued() != 0 {
		t.Fatal("a look while the drain holds put a held request back")
	}

	d.lift()
	lab.pass.takeRequests(context.Background())
	if exists(host.File(story, kluster.KindDeploy, kluster.HeldSuffix)) || exists(agent.File(contained, kluster.KindDeploy, kluster.HeldSuffix)) {
		t.Fatal("a held request is left once the drain lifted")
	}
	if n := lab.queued(); n != 2 {
		t.Fatalf("queue holds %d jobs once the drain lifted, want both held requests queued", n)
	}
	lab.drain()
	for _, s := range []string{story, contained} {
		if j := lab.asked(s); !j.Ended() || j.Outcome != kluster.OutcomePassed {
			t.Errorf("%s's job = %+v, want the held request's deploy passed", s, j)
		}
	}
	if j := lab.agentAsked(contained); j.By != "agent-"+contained || !j.Ended() {
		t.Errorf("the contained story's job in its agent folder = %+v, want its held deploy ended", j)
	}
	if evs := lab.klusterEvents(); len(evs) != 2 {
		t.Errorf("kluster events = %+v, want one for each held request's job", evs)
	}
}

// ADR-0335 §4, ADR-0320 §3: a request of the same story and kind that waits
// when the drain lifts is newer and wins over the held one, which is dropped.
func TestANewerKlusterRequestWinsOverAHeldOne(t *testing.T) {
	lab := newKlusterLab(t, klusterBlock)
	d := lab.drained()
	story := lab.inProgress("Newer", klHeadA)
	d.hold("1.116.0")
	if a := lab.ask(story, kluster.KindDeploy, "agent-older"); !a.Held {
		t.Fatalf("answer = %+v, want it held", a)
	}
	d.lift()
	a := lab.ask(story, kluster.KindDeploy, klAgent)
	if !a.Started || a.Job == "" {
		t.Fatalf("answer = %+v, want the newer request's job queued", a)
	}
	if held := kluster.HostRequests(lab.root).File(story, kluster.KindDeploy, kluster.HeldSuffix); exists(held) {
		t.Errorf("the held request is left at %s", held)
	}
	if n := lab.queued(); n != 1 {
		t.Fatalf("queue holds %d jobs, want the newer request's alone", n)
	}
	if j := lab.asked(story); j.ID != a.Job || j.By != klAgent {
		t.Errorf("the job = %+v, want the newer request's, asked by %s", j, klAgent)
	}
}
