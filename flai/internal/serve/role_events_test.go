//go:build !windows

package serve

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/itemedit"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/roles"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// watcherRole is a role a project defines that runs on no item, behind the
// watch host action, started for a story moved to review, a draft's edit, a
// planner's run that wrote items, and a reply to a thread it opened. It names the
// state as a role file writes it now, {to: review}.
const watcherRole = `---
title: Watcher
updated: 2026-10-29
status: active
name: watcher
role: watch
definition:
  description: Watches the project, for flai serve.
  tools: [Read, Grep]
  model: inherit
action: watch
trigger:
  - asked
  - {event: moved, when: {to: review}}
  - {event: edited, when: draft-changed}
  - {event: planned}
  - {event: thread}
item: none
topics: [planning]
works_story: false
charge: none
tools: []
commands: []
files: []
permissions: []
---

You are the watcher: read what changed and say what it means.
`

// checkerRole is a role a project defines that runs on a story, behind the
// check host action, started for a story moved to review and a reply to a
// thread its run on a story opened. It names the state by the old name,
// to-review, which flai reads as {to: review} (ADR-0304 §5).
const checkerRole = `---
title: Checker
updated: 2026-10-29
status: active
name: checker
role: check
definition:
  description: Checks a story, for flai serve.
  tools: [Read, Grep]
  model: inherit
action: check
trigger:
  - {event: moved, when: to-review}
  - {event: thread}
item: [story]
topics: [planning]
works_story: false
charge: none
tools: []
commands: []
files: []
permissions: []
---

You are the checker: check the story and say what it lacks.
`

// roleEventsLab is a roleLab whose project defines watcher and checker too,
// with every role's action on, and whose role starter reads the clock at.
type roleEventsLab struct {
	*agentLab
	ev *roleEvents
	at time.Time
}

// newRoleEventsLab is a roleEventsLab whose items made from here on are an
// hour old, history to the first look.
func newRoleEventsLab(t *testing.T) *roleEventsLab {
	t.Helper()
	lab := &roleEventsLab{agentLab: roleLab(t)}
	dir := filepath.Join(lab.root, "design", "workflows", "roles")
	for name, body := range map[string]string{"watcher.md": watcherRole, "checker.md": checkerRole} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	lab.cfg.RoleActions = map[string]bool{"review": true, "audit": true, "watch": true, "check": true}
	o := lab.o
	o.Now = func() time.Time { return lab.at }
	lab.ev = newRoleEvents(o, Entry{Key: "t", Name: "t", Root: lab.root}, lab.l)
	lab.now = time.Now().Add(-time.Hour)
	return lab
}

// lookAt has the role starter look at at.
func (lab *roleEventsLab) lookAt(at time.Time) {
	lab.at = at
	lab.ev.look(context.Background())
}

// queued is the role name's queue as kept in the serve folder.
func (lab *roleEventsLab) queued(name string) roleQueue {
	return lab.o.Dir.roleQueues()[lab.root][name]
}

// moveAt moves item id to state to at, as its agent would.
func (lab *roleEventsLab) moveAt(id, to string, at time.Time) {
	lab.t.Helper()
	it, err := lab.repo.Get(id)
	if err != nil {
		lab.t.Fatal(err)
	}
	if _, err := lab.repo.Transition(it, to, "builder", "", at); err != nil {
		lab.t.Fatal(err)
	}
}

// working makes a story with a task, in progress, as history.
func (lab *roleEventsLab) working(title string) string {
	lab.t.Helper()
	story := lab.backlog(title, nil)
	lab.toReady(story)
	lab.moveAt(story, workitem.InProgress, lab.now)
	if _, err := lab.repo.Create(workitem.NewOptions{Type: workitem.Task, Title: "Work", Parent: story, Owner: "builder-" + story, Now: lab.now}); err != nil {
		lab.t.Fatal(err)
	}
	return story
}

// asks opens a thread on item by author, as history, which awaits the
// operator, and returns its ID. Opened by a role's run on an item not
// started, it is that run's (ADR-0407 § 1).
func (lab *roleEventsLab) asks(item, author string) string {
	lab.t.Helper()
	th, err := threads.New(lab.repo, threads.NewOptions{Title: "Which way", On: item, Author: author, Text: "Which way?", Now: lab.now})
	if err != nil {
		lab.t.Fatal(err)
	}
	return th.ID
}

// answer answers thread id as the operator at, so that it awaits its
// opener.
func (lab *roleEventsLab) answer(id string, at time.Time) {
	lab.t.Helper()
	if _, err := threads.Reply(lab.repo, id, "alex", "This way.", at); err != nil {
		lab.t.Fatal(err)
	}
}

// ended waits until the role name's run on item has ended.
func (lab *roleEventsLab) ended(name, item string) {
	lab.t.Helper()
	waitFor(lab.t, "the run of "+name+" "+onItem(item)+" ended", func() bool {
		r := lab.roleRun(name, item)
		return r != nil && r.Ended != ""
	})
}

// logged counts the lines logged with msg for the role name.
func (lab *roleEventsLab) logged(msg, name string) int {
	lab.logs.mu.Lock()
	defer lab.logs.mu.Unlock()
	n := 0
	for line := range strings.Lines(lab.logs.buf.String()) {
		if strings.Contains(line, `msg="`+msg+`"`) && strings.Contains(line, "role="+name+" ") {
			n++
		}
	}
	return n
}

// S-0418 criteria 1 and 3: a role that takes no item is queued for each
// event its trigger names, a move to review, a planner's run, a draft's
// edit, and a reply to a thread it opened, coalesced into one run once the window
// has passed since the first was queued and not before, whose trigger names
// each, joined by semicolons; the start takes them out of the queue.
func TestARoleIsQueuedForTheEventsItsTriggerNames(t *testing.T) {
	lab := newRoleEventsLab(t)
	story := lab.working("Reviewed")
	draft, err := lab.repo.Create(workitem.NewOptions{Type: workitem.Story, Title: "Drafted", Parent: lab.epic.ID, Owner: "alex", Draft: true, Now: lab.now})
	if err != nil {
		t.Fatal(err)
	}
	thread := lab.asks(draft.ID, "watcher")
	base := time.Now().UTC().Truncate(time.Second)
	lab.lookAt(base)
	if q := lab.queued("watcher"); !q.On || len(q.Items) != 0 {
		t.Fatalf("the first look queued %+v, want the role on with nothing queued", q)
	}
	lab.moveAt(story, workitem.Review, base.Add(time.Second))
	planned := inbox.PlannedEvent(lab.epic.ID, workitem.Epic, "Epic", "planner", []string{draft.ID})
	planned.At = base.Add(2 * time.Second).Format(workitem.TimeFormat)
	if err := inbox.AppendEvent(lab.repo, planned); err != nil {
		t.Fatal(err)
	}
	touches := []string{"docs/drafted"}
	if _, err := itemedit.Apply(lab.repo, gitOf(lab.o), draft.ID, itemedit.Change{Touches: &touches}, itemedit.Options{By: "planner", NoCommit: true, Now: base.Add(3 * time.Second)}); err != nil {
		t.Fatal(err)
	}
	lab.answer(thread, base.Add(4*time.Second))
	queued := base.Add(5 * time.Second)
	for _, at := range []time.Time{queued, queued.Add(manifest.DefaultCoalesce - time.Second)} {
		lab.lookAt(at)
		if r := lab.roleRun("watcher", ""); r != nil {
			t.Fatalf("started at %s, inside the window from %s: %+v", at, queued, r)
		}
	}
	if q := lab.queued("watcher").Items[""]; len(q.Reasons) != 4 || q.First != queued.Format(time.RFC3339) {
		t.Fatalf("queue = %+v, want four reasons first queued at %s", q, queued)
	}
	lab.lookAt(queued.Add(manifest.DefaultCoalesce))
	run := lab.roleRun("watcher", "")
	if run == nil {
		t.Fatal("not started once the window passed")
	}
	want := "moved " + story + "; planned " + lab.epic.ID + "; edited " + draft.ID + "; thread " + thread
	if run.Trigger != want || run.Agent != "watcher" {
		t.Errorf("run's trigger %q as %s, want %q as watcher", run.Trigger, run.Agent, want)
	}
	if q := lab.queued("watcher"); len(q.Items) != 0 {
		t.Errorf("the start left %+v queued", q.Items)
	}
	lab.ended("watcher", "")
	lab.lookAt(queued.Add(time.Hour))
	if r := lab.roleRun("watcher", ""); r.Session != run.Session {
		t.Errorf("started again with nothing queued: %+v", r)
	}
}

// S-0418: an event the trigger names under a condition that does not hold,
// a move elsewhere than review or an edit of a story that is no draft, and
// a thread that awaits the operator rather than the role, queue nothing; nor
// does what the role's own agent changed.
func TestAConditionThatDoesNotHoldQueuesNothing(t *testing.T) {
	lab := newRoleEventsLab(t)
	story := lab.working("Worked")
	other := lab.backlog("Other", nil)
	base := time.Now().UTC().Truncate(time.Second)
	lab.lookAt(base)
	lab.moveAt(other, workitem.Ready, base.Add(time.Second))
	touches := []string{"docs/other"}
	if _, err := itemedit.Apply(lab.repo, gitOf(lab.o), other, itemedit.Change{Touches: &touches}, itemedit.Options{By: "planner", NoCommit: true, Now: base.Add(time.Second)}); err != nil {
		t.Fatal(err)
	}
	if _, err := threads.New(lab.repo, threads.NewOptions{Title: "Ask", On: story, Author: "agent-" + story, Text: "Which way?", Now: base.Add(time.Second)}); err != nil {
		t.Fatal(err)
	}
	it, err := lab.repo.Get(story)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lab.repo.Transition(it, workitem.Review, "watcher", "", base.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	lab.lookAt(base.Add(2 * time.Second))
	if q := lab.queued("watcher"); len(q.Items) != 0 {
		t.Fatalf("queued %+v, want nothing", q.Items)
	}
	lab.lookAt(base.Add(time.Hour))
	if r := lab.roleRun("watcher", ""); r != nil {
		t.Errorf("started for nothing: %+v", r)
	}
}

// S-0418 criterion 1: a role that takes items gets one run per item, on the
// story moved and on the story whose run opened a thread replied to;
// a reason that comes while the item's run goes waits for it to end, and
// starts the next.
func TestARoleThatTakesItemsRunsOncePerItem(t *testing.T) {
	lab := newRoleEventsLab(t)
	reviewed, asked := lab.working("Reviewed"), lab.backlog("Asked", nil)
	thread := lab.asks(asked, "checker-"+asked)
	lab.hold()
	base := time.Now().UTC().Truncate(time.Second)
	lab.lookAt(base)
	lab.moveAt(reviewed, workitem.Review, base.Add(time.Second))
	lab.answer(thread, base.Add(time.Second))
	lab.lookAt(base.Add(2 * time.Second))
	q := lab.queued("checker")
	if len(q.Items) != 2 || len(q.Items[reviewed].Reasons) != 1 || len(q.Items[asked].Reasons) != 1 {
		t.Fatalf("queue = %+v, want one reason on each story", q.Items)
	}
	started := base.Add(2*time.Second + manifest.DefaultCoalesce)
	lab.lookAt(started)
	first := lab.roleRun("checker", reviewed)
	if first == nil || first.Trigger != "moved "+reviewed || first.Agent != "checker-"+reviewed {
		t.Fatalf("the run on %s: %+v", reviewed, first)
	}
	if r := lab.roleRun("checker", asked); r == nil || r.Trigger != "thread "+thread || r.Agent != "checker-"+asked {
		t.Fatalf("the run on %s: %+v", asked, r)
	}
	it, err := lab.repo.Get(reviewed)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lab.repo.Transition(it, workitem.InProgress, "builder", "sent back", started.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	lab.moveAt(reviewed, workitem.Review, started.Add(2*time.Second))
	again := started.Add(3*time.Second + manifest.DefaultCoalesce)
	lab.lookAt(started.Add(3 * time.Second))
	lab.lookAt(again)
	if r := lab.roleRun("checker", reviewed); r.Session != first.Session {
		t.Fatalf("started while the run on %s goes: %+v", reviewed, r)
	}
	if q := lab.queued("checker").Items[reviewed]; len(q.Reasons) != 1 {
		t.Fatalf("queue on %s = %+v, want the move waiting", reviewed, q)
	}
	lab.release("checker-" + reviewed)
	lab.ended("checker", reviewed)
	lab.lookAt(again)
	if r := lab.roleRun("checker", reviewed); r.Session == first.Session || r.Trigger != "moved "+reviewed {
		t.Errorf("once the run ended: %+v, want the next for the move", r)
	}
	lab.release("checker-" + asked)
}

// S-0418 criterion 1: a start the role's checks refuse drops its reasons and
// logs why, once.
func TestARefusedStartDropsItsReasons(t *testing.T) {
	lab := newRoleEventsLab(t)
	story := lab.working("Reviewed")
	// its harness is the host's command, and none is set: role.run refuses
	// (ADR-0261)
	lab.cfg.Command = nil
	lab.onTheHostsCommand()
	base := time.Now().UTC().Truncate(time.Second)
	lab.lookAt(base)
	lab.moveAt(story, workitem.Review, base.Add(time.Second))
	lab.lookAt(base.Add(2 * time.Second))
	lab.lookAt(base.Add(2*time.Second + manifest.DefaultCoalesce))
	if r := lab.roleRun("watcher", ""); r != nil {
		t.Fatalf("started: %+v", r)
	}
	if q := lab.queued("watcher"); len(q.Items) != 0 {
		t.Errorf("the refusal kept %+v", q.Items)
	}
	lab.lookAt(base.Add(time.Hour))
	if n := lab.logged("role start refused", "watcher"); n != 1 {
		t.Errorf("the refusal was logged %d times, want once", n)
	}
}

// S-0418, S-0534: a start the budget state holds keeps its reasons queued,
// logged once, and the first look once it no longer holds starts the run.
func TestAHeldStartKeepsItsReasons(t *testing.T) {
	lab := newRoleEventsLab(t)
	story := lab.working("Reviewed")
	lab.budgetHeldOn(harness.Command, anHour())
	base := time.Now().UTC().Truncate(time.Second)
	lab.lookAt(base)
	lab.moveAt(story, workitem.Review, base.Add(time.Second))
	lab.lookAt(base.Add(2 * time.Second))
	due := base.Add(2*time.Second + manifest.DefaultCoalesce)
	for range 2 {
		lab.lookAt(due)
	}
	if r := lab.roleRun("watcher", ""); r != nil {
		t.Fatalf("started while held: %+v", r)
	}
	if q := lab.queued("watcher").Items[""]; len(q.Reasons) != 1 {
		t.Fatalf("queue = %+v, want the move kept", q)
	}
	if n := lab.logged("role start held", "watcher"); n != 1 {
		t.Errorf("the hold was logged %d times, want once", n)
	}
	lab.budgetCleared()
	lab.lookAt(due.Add(time.Minute))
	if r := lab.roleRun("watcher", ""); r == nil || r.Trigger != "moved "+story {
		t.Fatalf("once cleared: %+v, want the run for the move", r)
	}
	if q := lab.queued("watcher"); len(q.Items) != 0 {
		t.Errorf("the start left %+v queued", q.Items)
	}
}

// S-0418: while a role's action is off nothing is queued for it and its
// queue is emptied; the look that finds it turned on takes what happened
// meanwhile as history, and what happens after is queued.
func TestARoleWhoseActionIsOffQueuesNothing(t *testing.T) {
	lab := newRoleEventsLab(t)
	first, second, third := lab.working("First"), lab.working("Second"), lab.working("Third")
	base := time.Now().UTC().Truncate(time.Second)
	lab.lookAt(base)
	lab.moveAt(first, workitem.Review, base.Add(time.Second))
	lab.lookAt(base.Add(2 * time.Second))
	if q := lab.queued("watcher").Items[""]; len(q.Reasons) != 1 {
		t.Fatalf("queue = %+v, want the move", q)
	}
	lab.cfg.RoleActions = map[string]bool{"check": true}
	lab.lookAt(base.Add(3 * time.Second))
	if q, ok := lab.o.Dir.roleQueues()[lab.root]["watcher"]; ok {
		t.Fatalf("turned off, the queue kept %+v", q)
	}
	lab.moveAt(second, workitem.Review, base.Add(4*time.Second))
	lab.lookAt(base.Add(5 * time.Second))
	lab.cfg.RoleActions = map[string]bool{"check": true, "watch": true}
	lab.lookAt(base.Add(6 * time.Second))
	if q := lab.queued("watcher"); !q.On || len(q.Items) != 0 {
		t.Fatalf("turned on, queued %+v, want what happened while off as history", q)
	}
	lab.moveAt(third, workitem.Review, base.Add(7*time.Second))
	lab.lookAt(base.Add(8 * time.Second))
	q := lab.queued("watcher").Items[""]
	if len(q.Reasons) != 1 || q.Reasons[0].ID != third {
		t.Fatalf("queue = %+v, want the move after it was turned on", q)
	}
	if r := lab.roleRun("watcher", ""); r != nil {
		t.Errorf("started: %+v", r)
	}
}

// A role's agents are its name and, for a role that takes items, its run's
// agent on one; a reason's item is the event's, or a thread's, of a kind the
// role takes; and a trigger names each reason once.
func TestARolesAgentsItemsAndTrigger(t *testing.T) {
	watcher := roles.Role{Name: "watcher"}
	checker := roles.Role{Name: "checker", Item: roles.Kinds{workitem.Story}}
	for _, c := range []struct {
		role  roles.Role
		agent string
		want  bool
	}{
		{watcher, "watcher", true},
		{watcher, "watcher-S-0001", false},
		{checker, "checker", true},
		{checker, "checker-S-0001", true},
		{checker, "checker-E-0001", false},
		{checker, "checkers", false},
	} {
		if got := roleAgentOf(c.role, c.agent); got != c.want {
			t.Errorf("roleAgentOf(%s, %s) = %t, want %t", c.role.Name, c.agent, got, c.want)
		}
	}
	thread := inbox.Event{Change: workitem.Change{Kind: inbox.Thread, ID: "TH-0001"}, Fields: map[string]string{inbox.FieldOn: "S-0002"}}
	onPath := inbox.Event{Change: workitem.Change{Kind: inbox.Thread, ID: "TH-0002"}, Fields: map[string]string{inbox.FieldOn: "docs/x.md"}}
	moved := inbox.Event{Change: workitem.Change{Kind: workitem.Moved, ID: "S-0001"}}
	planned := inbox.Event{Change: workitem.Change{Kind: inbox.Planned, ID: "E-0001"}}
	for _, c := range []struct {
		role roles.Role
		e    inbox.Event
		item string
		ok   bool
	}{
		{watcher, planned, "", true},
		{checker, moved, "S-0001", true},
		{checker, thread, "S-0002", true},
		{checker, onPath, "", false},
		{checker, planned, "", false},
	} {
		if item, ok := reasonItem(c.role, c.e); ok != c.ok || (ok && item != c.item) {
			t.Errorf("reasonItem(%s, %s %s) = %q, %t; want %q, %t", c.role.Name, c.e.Kind, c.e.ID, item, ok, c.item, c.ok)
		}
	}
	rs := []orchestrateReason{{Kind: workitem.Moved, ID: "S-0001", To: workitem.Review}, {Kind: workitem.Moved, ID: "S-0001", To: workitem.Backlog}, {Kind: inbox.Thread, ID: "TH-0002"}, {Kind: inbox.ReadyEmpty}}
	if got := roleTrigger(rs); got != "moved S-0001; thread TH-0002; ready-empty" {
		t.Errorf("trigger = %q", got)
	}
}

// ownerReasonRecommend writes a recommendation on thread id by author at.
func ownerReasonRecommend(t *testing.T, repo *workitem.Repo, id, author string, at time.Time) {
	t.Helper()
	if _, err := threads.ReplyWith(repo, id, author, "Take this way.", at, threads.Marks{Recommendation: true}); err != nil {
		t.Fatal(err)
	}
}

// S-1063 criteria 1, 3, and 4, ADR-0407: a role that takes items is started
// on a story for a reply to a thread its run on that story opened, once for
// two replies, and not again for flai's notice after them. Its own entry
// after a reply, a pending recommendation, a thread its run only takes part
// in, and a thread its run opened on a story since started, which is that
// story's agent's, queue nothing.
func TestARoleIsStartedForAReplyToAThreadItsRunOwnsAlone(t *testing.T) {
	lab := newRoleEventsLab(t)
	owned, takenPart, own, recommended := lab.backlog("Owned", nil), lab.backlog("Taken part in", nil), lab.backlog("Own entry", nil), lab.backlog("Recommended", nil)
	started := lab.working("Started")
	ownedTh := lab.asks(owned, "checker-"+owned)
	takenPartTh := lab.asks(takenPart, "alex")
	if _, err := threads.Reply(lab.repo, takenPartTh, "checker-"+takenPart, "Which way do you mean?", lab.now); err != nil {
		t.Fatal(err)
	}
	ownTh := lab.asks(own, "checker-"+own)
	recommendedTh := lab.asks(recommended, "checker-"+recommended)
	startedTh := lab.asks(started, "checker-"+started)
	base := time.Now().UTC().Truncate(time.Second)
	lab.lookAt(base)
	for _, th := range []string{ownedTh, takenPartTh, ownTh, startedTh} {
		lab.answer(th, base.Add(time.Second))
	}
	if _, err := threads.Reply(lab.repo, ownTh, "checker-"+own, "Done that way.", base.Add(2*time.Second)); err != nil {
		t.Fatal(err)
	}
	ownerReasonRecommend(t, lab.repo, recommendedTh, workitem.ActivityOrchestrator, base.Add(time.Second))
	queued := base.Add(3 * time.Second)
	lab.lookAt(queued)
	lab.answer(ownedTh, queued.Add(time.Second))
	lab.lookAt(queued.Add(2 * time.Second))
	q := lab.queued("checker")
	if len(q.Items) != 1 || len(q.Items[owned].Reasons) != 1 || q.Items[owned].Reasons[0].ID != ownedTh {
		t.Fatalf("queue = %+v, want one reason on %s, for %s", q.Items, owned, ownedTh)
	}
	lab.lookAt(queued.Add(manifest.DefaultCoalesce))
	run := lab.roleRun("checker", owned)
	if run == nil || run.Trigger != "thread "+ownedTh || run.Agent != "checker-"+owned {
		t.Fatalf("the run on %s: %+v, want one for thread %s", owned, run, ownedTh)
	}
	for _, item := range []string{takenPart, own, recommended, started} {
		if r := lab.roleRun("checker", item); r != nil {
			t.Errorf("started on %s: %+v", item, r)
		}
	}
	if n := lab.logged("role not started for replies", "checker"); n != 0 {
		t.Errorf("with its action on, a reply was logged as starting nothing %d times", n)
	}
	lab.ended("checker", owned)
	if _, err := threads.Reply(lab.repo, ownedTh, readyEmptyAuthor, "A notice.", queued.Add(manifest.DefaultCoalesce+time.Second)); err != nil {
		t.Fatal(err)
	}
	lab.lookAt(queued.Add(manifest.DefaultCoalesce + 2*time.Second))
	if q := lab.queued("checker"); len(q.Items) != 0 {
		t.Errorf("flai's notice after the reply queued %+v", q.Items)
	}
}

// S-1063 criterion 3, ADR-0407 §4: while a role's host action is off, a reply
// to a thread it opened starts nothing and queues nothing, and is logged with
// the reason once, however many looks see it; a second reply is logged once
// more.
func TestAReplyToARolesThreadWhileItsActionIsOffIsLoggedOnce(t *testing.T) {
	lab := newRoleEventsLab(t)
	draft := lab.backlog("Asked", nil)
	th := lab.asks(draft, "watcher")
	lab.cfg.RoleActions = map[string]bool{"check": true}
	base := time.Now().UTC().Truncate(time.Second)
	lab.lookAt(base)
	lab.answer(th, base.Add(time.Second))
	for _, at := range []time.Time{base.Add(2 * time.Second), base.Add(2*time.Second + manifest.DefaultCoalesce)} {
		lab.lookAt(at)
	}
	if r := lab.roleRun("watcher", ""); r != nil {
		t.Fatalf("started while its action is off: %+v", r)
	}
	if q, ok := lab.o.Dir.roleQueues()[lab.root]["watcher"]; ok {
		t.Errorf("queued while its action is off: %+v", q)
	}
	if n := lab.logged("role not started for replies", "watcher"); n != 1 {
		t.Errorf("the reply was logged %d times, want once", n)
	}
	if n := ownerReasonLogged(lab.agentLab, "role not started for replies", `reason="host action watch is off" threads=`+th); n != 1 {
		t.Errorf("the reply was logged %d times with the reason and %s, want once", n, th)
	}
	lab.answer(th, base.Add(time.Minute))
	lab.lookAt(base.Add(time.Minute + time.Second))
	if n := lab.logged("role not started for replies", "watcher"); n != 2 {
		t.Errorf("the second reply was logged %d times in all, want twice", n)
	}
}

// noStartManifest adds yaml to the lab's system-flow.yaml, as the
// operator's flai manifest set would, and returns what puts it back as it
// was.
func noStartManifest(lab *agentLab, yaml string) (restore func()) {
	lab.t.Helper()
	path := filepath.Join(lab.root, manifest.File)
	data, err := os.ReadFile(path)
	if err != nil {
		lab.t.Fatal(err)
	}
	lab.manifestAdds(yaml)
	return func() {
		lab.t.Helper()
		if err := os.WriteFile(path, data, 0o644); err != nil {
			lab.t.Fatal(err)
		}
	}
}

// noStartReasonsStub has the lab's role runs write their FLAI_REASONS to
// reasons-<FLAI_AGENT>.txt, or unset when they have none, and end at once.
func noStartReasonsStub(lab *agentLab) {
	lab.t.Helper()
	stub := filepath.Join(lab.outDir, "reasons-agent")
	script := "#!/bin/sh\nprintf '%s\\n' \"${FLAI_REASONS-unset}\" > \"" + lab.outDir + "/reasons-$FLAI_AGENT.txt\"\nexit 0\n"
	if err := os.WriteFile(stub, []byte(script), 0o755); err != nil {
		lab.t.Fatal(err)
	}
	lab.cfg.Command = []string{stub}
}

// noStartReasonsOf is what the run of agent was given in FLAI_REASONS, once
// noStartReasonsStub has written it.
func noStartReasonsOf(lab *agentLab, agent string) string {
	lab.t.Helper()
	out := filepath.Join(lab.outDir, "reasons-"+agent+".txt")
	waitFor(lab.t, "the role ran as "+agent, func() bool { _, err := os.Stat(out); return err == nil })
	waitFor(lab.t, "the role wrote its reasons", func() bool { data, _ := os.ReadFile(out); return strings.HasSuffix(string(data), "\n") })
	data, _ := os.ReadFile(out)
	return strings.TrimSuffix(string(data), "\n")
}

// noStartReply has the lab's watcher open a thread on a draft, as history,
// takes the look that turns the role on at base, and has the operator reply
// a second later; it returns the thread and when its reasons are due.
func noStartReply(lab *roleEventsLab, base time.Time) (thread string, due time.Time) {
	lab.t.Helper()
	thread = lab.asks(lab.backlog("Asked", nil), "watcher")
	lab.lookAt(base)
	lab.answer(thread, base.Add(time.Second))
	lab.lookAt(base.Add(2 * time.Second))
	if q := lab.queued("watcher").Items[""]; len(q.Reasons) != 1 || q.Reasons[0].ID != thread {
		lab.t.Fatalf("queue = %+v, want the reply on %s", q, thread)
	}
	return thread, base.Add(2*time.Second + manifest.DefaultCoalesce)
}

// noStartAwaiting are the threads awaitingRole lists for the role name at
// now: those with a reply to its run.
func noStartAwaiting(lab *roleEventsLab, name string, now time.Time) []string {
	lab.t.Helper()
	f, err := definedRole(lab.repo, name)
	if err != nil {
		lab.t.Fatal(err)
	}
	ths, err := threads.List(lab.repo)
	if err != nil {
		lab.t.Fatal(err)
	}
	var out []string
	for _, e := range awaitingRole(lab.repo, f, ths, now) {
		out = append(out, e.ID)
	}
	return out
}

// S-1063 criterion 4, ADR-0407 §3: a role started for a reply on a thread
// its run opened is told the thread, in FLAI_REASONS, as the reply to it,
// with the thread's title; a run started for a move is told the move.
func TestARoleStartedForAReplyIsToldTheThread(t *testing.T) {
	lab := newRoleEventsLab(t)
	noStartReasonsStub(lab.agentLab)
	base := time.Now().UTC().Truncate(time.Second)
	th, due := noStartReply(lab, base)
	lab.lookAt(due)
	if r := lab.roleRun("watcher", ""); r == nil || r.Trigger != "thread "+th {
		t.Fatalf("the run for the reply: %+v", r)
	}
	if got, want := noStartReasonsOf(lab.agentLab, "watcher"), "thread "+th+" has a reply to watcher: Which way"; got != want {
		t.Errorf("FLAI_REASONS = %q, want %q", got, want)
	}
	lab.ended("watcher", "")
	if got := roleReasonLines("checker-S-0001", []orchestrateReason{{Kind: inbox.Thread, ID: "TH-0001", Title: "Which way", To: "you"}, {Kind: workitem.Moved, ID: "S-0001", To: workitem.Review, Title: "Reviewed"}}); strings.Join(got, "\n") != "thread TH-0001 has a reply to checker-S-0001: Which way\nmoved S-0001 to review: Reviewed" {
		t.Errorf("lines = %q", got)
	}
}

// S-1063 criterion 4, ADR-0407 §4: a role whose harness is named nowhere is
// not started for a reply on its thread, and records no run: the reply stays
// queued and awaiting it, and why is logged once over two looks, naming the
// thread and the harness. Once its harness resolves, the next look starts it
// for the reply.
func TestAReplyToARoleWhoseHarnessIsMissingStaysQueuedAndLogsIt(t *testing.T) {
	lab := newRoleEventsLab(t)
	restore := noStartManifest(lab.agentLab, "roles:\n  watcher:\n    agent:\n      harness: nowhere\n")
	base := time.Now().UTC().Truncate(time.Second)
	th, due := noStartReply(lab, base)
	lab.lookAt(due)
	lab.lookAt(due.Add(time.Minute))
	if r := lab.roleRun("watcher", ""); r != nil {
		t.Fatalf("a run was recorded for a role that cannot be started: %+v", r)
	}
	if f := lab.failedStarts(); len(f) != 0 {
		t.Errorf("failed starts journalled: %+v", f)
	}
	if q := lab.queued("watcher").Items[""]; len(q.Reasons) != 1 || q.Reasons[0].ID != th {
		t.Errorf("queue = %+v, want the reply kept", q)
	}
	if got := noStartAwaiting(lab, "watcher", due.Add(time.Minute)); len(got) != 1 || got[0] != th {
		t.Errorf("threads awaiting the role: %v, want %s", got, th)
	}
	if n := lab.logged("role not started for replies", "watcher"); n != 1 || !strings.Contains(lab.logText(), "threads="+th) || !strings.Contains(lab.logText(), "nowhere") {
		t.Errorf("two looks logged the reply %d times; want once, naming the thread and the harness:\n%s", n, lab.logText())
	}
	if n := lab.logged("role start refused", "watcher"); n != 0 {
		t.Errorf("the reply's refusal was logged as a dropped start:\n%s", lab.logText())
	}
	restore()
	lab.lookAt(due.Add(2 * time.Minute))
	if r := lab.roleRun("watcher", ""); r == nil || r.Trigger != "thread "+th {
		t.Fatalf("once its harness resolves: %+v, want the run for the reply", r)
	}
	if q := lab.queued("watcher"); len(q.Items) != 0 {
		t.Errorf("the start left %+v queued", q.Items)
	}
}

// S-1063 criterion 4, ADR-0407 §4: while the budget state holds the role's
// provider, a reply on its thread starts nothing and records nothing, stays
// queued, and the hold is logged once; once the hold clears, the next look
// starts the role for it, once.
func TestAReplyToARoleWaitsForAHeldProviderAndStartsOnceItClears(t *testing.T) {
	lab := newRoleEventsLab(t)
	lab.budgetHeldOn(harness.Command, anHour())
	base := time.Now().UTC().Truncate(time.Second)
	th, due := noStartReply(lab, base)
	lab.lookAt(due)
	lab.lookAt(due.Add(time.Minute))
	if r := lab.roleRun("watcher", ""); r != nil {
		t.Fatalf("started while held: %+v", r)
	}
	if q := lab.queued("watcher").Items[""]; len(q.Reasons) != 1 || q.Reasons[0].ID != th {
		t.Errorf("queue = %+v, want the reply kept", q)
	}
	if n := lab.logged("role start held", "watcher"); n != 1 {
		t.Errorf("the hold was logged %d times, want once:\n%s", n, lab.logText())
	}
	lab.budgetCleared()
	lab.lookAt(due.Add(2 * time.Minute))
	run := lab.roleRun("watcher", "")
	if run == nil || run.Trigger != "thread "+th {
		t.Fatalf("once cleared: %+v, want the run for the reply", run)
	}
	lab.ended("watcher", "")
	lab.lookAt(due.Add(time.Hour))
	if r := lab.roleRun("watcher", ""); r.Session != run.Session {
		t.Errorf("the reply started a second run: %+v", r)
	}
}

// S-1063, ADR-0407 §4: a reply kept while the role cannot be started is let
// go once its thread is resolved: the role started again later is not
// started for it.
func TestAReplyKeptForARoleIsLetGoOnceItsThreadIsResolved(t *testing.T) {
	lab := newRoleEventsLab(t)
	restore := noStartManifest(lab.agentLab, "roles:\n  watcher:\n    agent:\n      harness: nowhere\n")
	base := time.Now().UTC().Truncate(time.Second)
	th, due := noStartReply(lab, base)
	lab.lookAt(due)
	if _, err := threads.Resolve(lab.repo, th, "alex", "settled elsewhere", due.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	restore()
	lab.lookAt(due.Add(time.Minute))
	if r := lab.roleRun("watcher", ""); r != nil {
		t.Errorf("started for a resolved thread: %+v", r)
	}
	if q := lab.queued("watcher"); len(q.Items) != 0 {
		t.Errorf("the resolved thread's reply was kept: %+v", q.Items)
	}
}
