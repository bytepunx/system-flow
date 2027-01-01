package serve

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/roles"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// A role a project defines, started by flai serve for the events its
// trigger names (S-0418, ADR-0207 §3, ADR-0211).
//
// At each look, for every role a file under the design folder's
// workflows/roles defines, other than a built-in one, whose trigger names an
// event and whose host action is on, flai serve reads the inbox's events
// since the role's last look as the role, under a cursor of its own
// (roleCursor), and queues those its triggers match as reasons, by the
// orchestrator's matching (reasonIn). A thread event is the role's when a
// reply was written to a thread one of its runs owns (ADR-0407): one it
// opened, as the role's name for a role that takes no item, or as the role's
// name and the run's item (harness.RoleAgent) for a role that takes items,
// which is how its runs write, that is on no started story. What the role's
// own agents changed is no reason for it.
//
// A role that takes no item has one queue; a role that takes items has one
// for each item a reason is on, its ID, or, for a thread, the item of the run
// that owns it, when that is of a kind the role takes; a reason on no such
// item is not queued. A queue is due once orchestration.coalesce has passed
// since its first reason was queued, and with no run of the role on its item
// going, its reasons start one run whose trigger names them all
// (roleTrigger), and which it is told, its FLAI_REASONS and its start
// prompt's Reasons, a reply's as the reply to it on its thread
// (roleReasonLines, ADR-0407 §3); those that come while it runs wait for the
// next. The queues are kept per project and per role in
// serve/role-reasons.json, so that a flai serve started again loses none. A
// start the role's checks refuse drops its reasons and is logged, but for the
// replies among them, which stay queued, awaiting the role, logged once, and
// start it at the first look that does not refuse it (ADR-0407 §4); a start
// for a reply whose harness does not resolve is refused so, and records
// nothing. One the budget state holds keeps them all for the next look. A
// reply queued is let go once its thread no longer awaits the role, resolved
// or answered by its run.
//
// While a role's host action is off its queue is emptied and no event is
// read, and each reply to a thread its runs own is logged once as starting
// nothing (ADR-0407 §4); the look that finds it turned on takes the events
// since as history, so that turning it on does not act on the past. A role
// whose agent block turns it off is refused at its start, which is logged,
// and keeps a reply queued as any refusal does. A role file that does not
// load is skipped, and flai check reports it.

// roleCursorPrefix starts the name of the inbox cursor flai serve reads a
// defined role's events under, so that no agent's own cursor moves.
const roleCursorPrefix = "flai-serve-role-"

// roleCursor is the inbox cursor flai serve reads the role name's events
// under.
func roleCursor(name string) string { return roleCursorPrefix + name }

// roleQueue is what flai serve keeps of one role a project defines between
// looks, and between one flai serve and the next.
type roleQueue struct {
	// On is whether the role's host action was on at the last look; a look
	// that finds it on when this is false finds it turned on.
	On bool `json:"on,omitempty"`
	// Told are the threads with a reply to one of the role's runs at the
	// last look, each by its ID and the reply's time (threadKey), so that
	// each reply is a reason once.
	Told []string `json:"told,omitempty"`
	// Items are the reasons that wait for a run, by the item the run is on,
	// "" for a role that takes no item.
	Items map[string]reasonQueue `json:"items,omitempty"`
}

// empty says whether q keeps nothing worth writing.
func (q roleQueue) empty() bool { return !q.On && len(q.Told) == 0 && len(q.Items) == 0 }

// roleEvents starts the roles one project defines for the events their
// triggers name (S-0418).
type roleEvents struct {
	o       Options
	e       Entry
	starter *launcher

	mu sync.Mutex
	// said are the failures warned of, so that a look every minute does not
	// warn of them again.
	said map[string]bool
	// held are the holds logged (heldOnce), by role name and item, so that
	// each run held is logged once per budget state.
	held map[string]map[string]bool
	// offTold are the replies to a role's threads logged as not starting it
	// while its action is off, by role name, each by threadKey, so that each
	// is logged once (tellOff).
	offTold map[string]map[string]bool
	// wake is sent on when the reasons queued come due between looks, and
	// timer sends it.
	wake  chan struct{}
	timer *time.Timer
}

// newRoleEvents is the role starter for project e, starting the runs with
// starter, the project's launcher.
func newRoleEvents(o Options, e Entry, starter *launcher) *roleEvents {
	return &roleEvents{o: o, e: e, starter: starter, said: map[string]bool{}, held: map[string]map[string]bool{}, offTold: map[string]map[string]bool{}, wake: make(chan struct{}, 1)}
}

// look queues the reasons the events since the last look give each role
// whose action is on, empties the queue of each whose action is off, and
// starts a run for each queue that is due with no run of its role on its
// item going.
func (r *roleEvents) look(ctx context.Context) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var cfg AgentConfig
	if r.o.Agent != nil {
		cfg = r.o.Agent(r.e.Root)
	}
	now := r.o.Now().UTC()
	repo, err := openRepo(r.o, r.e.Root)
	if err != nil {
		r.warnOnce("role events could not read the project", err)
		return
	}
	all, problems, err := roles.Load(repo.Root, repo.Manifest.Layout["design"])
	if err != nil {
		r.warnOnce("role files not read", err)
		return
	}
	evented := eventRoles(all)
	qs := r.gather(repo, cfg, evented, problems, now)
	coalesce, err := repo.Manifest.Orchestration.CoalesceDuration()
	if err != nil {
		r.warnOnce("orchestration coalesce not valid", err)
		coalesce = manifest.DefaultCoalesce
	}
	r.startDue(ctx, cfg, evented, qs, coalesce, now)
}

// eventRoles are the roles among all that flai serve starts for events: not
// built-in, with a trigger that names an event. The built-in roles' own
// launchers start them, judging their event entries by the same matching,
// with the same roleAgentOf and takes (ADR-0250 §4): the planner's
// replanner, the curator's acceptances, and the orchestrator's reasons.
func eventRoles(all []roles.Role) []roles.Role {
	var out []roles.Role
	for _, f := range all {
		if _, builtin := builtinRoles[f.Name]; builtin {
			continue
		}
		if slices.ContainsFunc(f.Trigger, func(t roles.Trigger) bool { return t.Kind == roles.TriggerEvent }) {
			out = append(out, f)
		}
	}
	return out
}

// gather reads the events since the last look of each role among evented
// whose action is on, queues those its triggers match, empties the queue of
// each whose action is off and logs the replies to its threads it is not
// started for (tellOff), lets go of the queues of roles no file defines any
// more, and returns the project's queues as written. A role found
// turned on takes the events as history and queues nothing. When the
// project's items or threads cannot be read, nothing is read or queued, and
// the queues are returned as kept.
func (r *roleEvents) gather(repo *workitem.Repo, cfg AgentConfig, evented []roles.Role, problems []roles.Problem, now time.Time) map[string]roleQueue {
	var on, off []roles.Role
	for _, f := range evented {
		if cfg.RoleActions[f.Action] {
			on = append(on, f)
		} else {
			off = append(off, f)
		}
	}
	var items []*workitem.Item
	var ths []*threads.Thread
	if len(evented) > 0 {
		var err error
		if ths, err = threads.List(repo); err != nil {
			r.warnOnce("role events could not read the threads", err)
			return r.o.Dir.roleQueues()[r.e.Root]
		}
	}
	if len(on) > 0 {
		var err error
		if items, err = repo.List(true); err != nil {
			r.warnOnce("role events could not read the project", err)
			return r.o.Dir.roleQueues()[r.e.Root]
		}
	}
	for _, f := range off {
		r.tellOff(f, awaitingRole(repo, f, ths, now))
	}
	read := map[string][]inbox.Event{}
	awaiting := map[string][]inbox.Event{}
	for _, f := range on {
		read[f.Name] = r.catchUp(repo, f, items, now)
		awaiting[f.Name] = awaitingRole(repo, f, ths, now)
	}
	byID := itemsByID(items)
	queued := map[string]int{}
	qs, err := r.o.Dir.updateRoleQueues(r.e.Root, func(qs map[string]roleQueue) {
		for name := range qs {
			if !slices.ContainsFunc(evented, func(f roles.Role) bool { return f.Name == name }) && !unloaded(problems, name) {
				delete(qs, name)
			}
		}
		for _, f := range evented {
			if !cfg.RoleActions[f.Action] {
				delete(qs, f.Name)
				continue
			}
			q := qs[f.Name]
			events := slices.Clone(read[f.Name])
			told := make([]string, 0, len(awaiting[f.Name]))
			awaited := map[string]bool{}
			for _, e := range awaiting[f.Name] {
				if key := threadKey(e); !slices.Contains(q.Told, key) {
					events = append(events, e)
				}
				told = append(told, threadKey(e))
				awaited[e.ID] = true
			}
			q.Told = told
			q.Items = withoutStale(q.Items, awaited)
			if !q.On {
				q.On = true // turned on: what came before is history
				qs[f.Name] = q
				continue
			}
			slices.SortStableFunc(events, func(a, b inbox.Event) int { return strings.Compare(a.At, b.At) })
			queued[f.Name] = q.queue(repo.Flow(), f, events, byID, now)
			qs[f.Name] = q
		}
	})
	if err != nil {
		r.starter.warn("role reasons not kept", "err", err)
	}
	for _, f := range on {
		if n := queued[f.Name]; n > 0 {
			waiting := 0
			for _, iq := range qs[f.Name].Items {
				waiting += len(iq.Reasons)
			}
			r.starter.log("role reasons queued", "role", f.Name, "queued", n, "waiting", waiting)
		}
	}
	return qs
}

// queue queues, at now, each of events that f's triggers match as a reason
// on the item f's run would take for it, and returns how many it queued.
// What f's own agents changed is no reason, nor is an event on no item f
// takes. byID are the project's items, and wf the workflow whose kinds a
// move's state is read by.
func (q *roleQueue) queue(wf workflow.Workflow, f roles.Role, events []inbox.Event, byID map[string]*workitem.Item, now time.Time) int {
	n := 0
	for _, e := range events {
		if roleAgentOf(f, e.By) {
			continue
		}
		item, ok := reasonItem(f, e)
		if !ok {
			continue
		}
		reason, ok := reasonIn(wf, e, f.Trigger, byID, func(awaits string) bool { return roleAgentOf(f, awaits) })
		if !ok {
			continue
		}
		if q.Items == nil {
			q.Items = map[string]reasonQueue{}
		}
		iq := q.Items[item]
		n += iq.add(now, reason)
		q.Items[item] = iq
	}
	return n
}

// tellOff logs the replies among replies, f's thread events, that start
// nothing while f's host action is off (ADR-0407 §4), each once: one line
// for a look that finds any it has not logged, naming their threads.
func (r *roleEvents) tellOff(f roles.Role, replies []inbox.Event) {
	told := map[string]bool{}
	var fresh []string
	for _, e := range replies {
		key := threadKey(e)
		told[key] = true
		if !r.offTold[f.Name][key] {
			fresh = append(fresh, e.ID)
		}
	}
	r.offTold[f.Name] = told
	if len(fresh) > 0 {
		r.starter.log("role not started for replies", "role", f.Name, "reason", "host action "+f.Action+" is off", "threads", strings.Join(fresh, ","), "count", len(fresh))
	}
}

// catchUp is the events since f's cursor's last look as f reads them, its
// own changes left out, but for threads, which awaitingRole reads for each
// of f's agents. A failure is warned of once, and is no events.
func (r *roleEvents) catchUp(repo *workitem.Repo, f roles.Role, items []*workitem.Item, now time.Time) []inbox.Event {
	events, _, err := inbox.CatchUp(repo, inbox.Reader{Agent: harness.RoleAgent(f.Name, ""), Cursor: roleCursor(f.Name)}, "", false, now, items)
	if err != nil {
		r.warnOnce("role events could not read the project's events", err, "role", f.Name)
		return nil
	}
	return slices.DeleteFunc(events, func(e inbox.Event) bool { return e.Kind == inbox.Thread })
}

// awaitingRole are the threads among ths with a reply, not after now,
// to the run of f that owns them (threads.ReplyToOwner, ADR-0407), as thread
// events: a thread whose owner is f's run on no item, for a role that takes
// no item, or f's run on an item of a kind it takes, for one that takes
// items. A thread f's agent only takes part in, or opened on a story since
// started, which is that story's agent's, is none. Each event is by the
// reply's author at the reply's time, and its Fields name the run's agent
// and the item the run is on, or, for a role that takes no item, the item or
// path the thread is on.
func awaitingRole(repo *workitem.Repo, f roles.Role, ths []*threads.Thread, now time.Time) []inbox.Event {
	var out []inbox.Event
	flow := repo.Flow()
	for _, th := range ths {
		if !th.Open() && th.ActResolved(repo) == nil {
			continue // before its owner is read, since most are resolved
		}
		owner, reply := threads.ReplyToOwner(repo, th)
		if reply == nil || owner.Kind != threads.OwnerRole || owner.Role != f.Name {
			continue
		}
		item := workitem.CanonicalID(owner.Item)
		if (len(f.Item) == 0) != (item == "") || (item != "" && !takes(f, item)) {
			continue
		}
		if t, err := time.Parse(workitem.TimeFormat, reply.At); err == nil && t.After(now) {
			continue
		}
		on := item
		if on == "" {
			on = th.Anchor.Item
		}
		if on == "" {
			on = th.Anchor.Path
		}
		cause := threads.StoryOf(repo, th)
		if cause == "" {
			cause = th.Anchor.Path
		}
		c := workitem.Change{ID: th.ID, Type: inbox.Thread, Title: th.Title, Kind: inbox.Thread, To: "you", By: reply.Author, Cause: cause, At: reply.At}
		out = append(out, inbox.Event{Change: c, Summary: inbox.DescribeIn(flow, c), Fields: map[string]string{inbox.FieldAwaits: harness.RoleAgent(f.Name, item), inbox.FieldOn: on}})
	}
	return out
}

// threadKey is what a thread event is told by: the thread's ID and the time
// of its reply to its owner, so that each reply is told once.
func threadKey(e inbox.Event) string { return e.ID + "|" + e.At }

// roleAgentOf says whether name is one of f's agents: its name, or, for a
// role that takes items, its run's agent on an item of a kind it takes.
func roleAgentOf(f roles.Role, name string) bool {
	if name == harness.RoleAgent(f.Name, "") {
		return true
	}
	item, ok := strings.CutPrefix(name, f.Name+"-")
	return ok && takes(f, item) && harness.RoleAgent(f.Name, item) == name
}

// takes says whether f runs on an item of id's kind; a role that takes no
// item takes none.
func takes(f roles.Role, id string) bool {
	return len(f.Item) > 0 && slices.Contains(f.Item, workitem.TypeOfID(id))
}

// reasonItem is the item f's run for e is on, "" for a role that takes no
// item: e's own ID, or the item a thread is on, when it is of a kind f
// takes. ok is false when it is none, and e is no reason for f.
func reasonItem(f roles.Role, e inbox.Event) (item string, ok bool) {
	if len(f.Item) == 0 {
		return "", true
	}
	id := e.ID
	if e.Kind == inbox.Thread {
		id = e.Fields[inbox.FieldOn]
	}
	id = workitem.CanonicalID(id)
	return id, takes(f, id)
}

// unloaded says whether the role name's file is among those that did not
// load, whose queue is kept until it loads again.
func unloaded(problems []roles.Problem, name string) bool {
	return slices.ContainsFunc(problems, func(p roles.Problem) bool { return strings.TrimSuffix(path.Base(p.Path), ".md") == name })
}

// roleTrigger is what started a run for rs, as its run records it: each
// reason's kind and ID, "moved S-0001", once each, joined by semicolons.
func roleTrigger(rs []orchestrateReason) string {
	var said []string
	for _, r := range rs {
		s := r.Kind
		if r.ID != "" {
			s += " " + r.ID
		}
		if !slices.Contains(said, s) {
			said = append(said, s)
		}
	}
	return strings.Join(said, "; ")
}

// startDue starts a run for each queue in qs of a role among evented whose
// action is on that is due at now, by coalesce, with no run of its role on
// its item going, and has the serving loop look again when the first of the
// others comes due.
func (r *roleEvents) startDue(ctx context.Context, cfg AgentConfig, evented []roles.Role, qs map[string]roleQueue, coalesce time.Duration, now time.Time) {
	st := r.o.Dir.AgentStates()[r.e.Root]
	var next time.Time
	for _, f := range evented {
		if !cfg.RoleActions[f.Action] {
			continue
		}
		q := qs[f.Name]
		for _, item := range slices.Sorted(maps.Keys(q.Items)) {
			iq := q.Items[item]
			ready, at := iq.due(now, coalesce)
			if !ready {
				if !at.IsZero() && (next.IsZero() || at.Before(next)) {
					next = at
				}
				continue
			}
			if st.Roles[f.Name][item].running() {
				continue // its end has the loop look again
			}
			r.start(ctx, f.Name, item, iq.Reasons)
		}
	}
	if !next.IsZero() {
		r.wakeIn(next.Sub(now))
	}
}

// start starts the role name on item for rs, the reasons queued for it,
// holding the launcher's lock, its run told their lines (roleReasonLines).
// A start made, or one that failed and was recorded so, takes rs out of the
// queue; so does one the role's checks refuse, which is logged, but for the
// replies to a thread its run owns among rs (ADR-0407 §4): those stay
// queued, awaiting the role, and are logged once each, with why
// (notStartedForReplies), so that the start is made at the first look that
// no longer refuses it. A start for a reply is refused, and records nothing,
// when the role's harness does not resolve (startRoleFor). One the budget
// state holds keeps them all for the next look, logged once per state, and
// any other error keeps them and is warned of once.
func (r *roleEvents) start(ctx context.Context, name, item string, rs []orchestrateReason) {
	trigger := roleTrigger(rs)
	replies := slices.DeleteFunc(slices.Clone(rs), func(rr orchestrateReason) bool { return rr.Kind != inbox.Thread })
	r.starter.mu.Lock()
	_, held, err := startRoleFor(ctx, r.o, r.e, r.starter, name, item, trigger, roleReasonLines(harness.RoleAgent(name, item), rs), len(replies) > 0)
	r.starter.mu.Unlock()
	taken := rs
	var no *Refused
	switch {
	case errors.As(err, &no):
		taken = slices.DeleteFunc(slices.Clone(rs), func(rr orchestrateReason) bool { return rr.Kind == inbox.Thread })
		if len(taken) > 0 {
			r.starter.log("role start refused", "role", name, "item", item, "trigger", trigger, "reason", no.Why)
		}
		r.notStartedForReplies(name, item, replies, no.Why)
	case err != nil:
		r.warnOnce("role not started", err, "role", name, "item", item, "trigger", trigger)
		return
	case held != nil:
		key := name + "\x00" + item
		if r.held[key] == nil {
			r.held[key] = map[string]bool{}
		}
		r.starter.heldOnce(r.held[key], "role start held", *held, "role", name, "item", item, "trigger", trigger)
		return
	}
	if len(taken) == 0 {
		return
	}
	if _, err := r.o.Dir.updateRoleQueues(r.e.Root, func(qs map[string]roleQueue) {
		q := qs[name]
		iq, ok := q.Items[item]
		if !ok {
			return
		}
		iq.remove(taken)
		q.Items[item] = iq
		qs[name] = q
	}); err != nil {
		r.starter.warn("role reasons not kept", "role", name, "err", err)
	}
}

// notStartedForReplies logs the replies among replies, reasons on the role
// name's threads, that a start on item refused for why left awaiting the role
// (ADR-0407 §4), each once for why: one line for a start that holds any it
// has not logged, naming their threads.
func (r *roleEvents) notStartedForReplies(name, item string, replies []orchestrateReason, why string) {
	var fresh []string
	for _, rr := range replies {
		key := "reply\x00" + name + "\x00" + item + "\x00" + rr.ID + "|" + rr.At + "\x00" + why
		if r.said[key] {
			continue
		}
		r.said[key] = true
		fresh = append(fresh, rr.ID)
	}
	if len(fresh) > 0 {
		r.starter.log("role not started for replies", "role", name, "item", item, "reason", why, "threads", strings.Join(fresh, ","), "count", len(fresh))
	}
}

// roleReasonLines are the lines of rs, the reasons a run of agent, a role's,
// is started for, as its FLAI_REASONS and its start prompt's Reasons hold
// them: a thread's as the reply to agent it is (ADR-0407 §3), "thread
// TH-0001 has a reply to checker-S-0001: <title>", and any other as the
// orchestrator's line says it.
func roleReasonLines(agent string, rs []orchestrateReason) []string {
	out := make([]string, len(rs))
	for i, rr := range rs {
		if rr.Kind != inbox.Thread {
			out[i] = rr.line()
			continue
		}
		title := ""
		if rr.Title != "" {
			title = ": " + rr.Title
		}
		out[i] = oneLine("thread " + rr.ID + " has a reply to " + agent + title)
	}
	return out
}

// withoutStale is items with each reason on a thread taken off whose thread
// is not among awaited, the threads with a reply to the role at this look: a
// reply kept while the role's start was refused (notStartedForReplies) is let
// go once its thread is resolved or the role's run has answered it.
func withoutStale(items map[string]reasonQueue, awaited map[string]bool) map[string]reasonQueue {
	for item, iq := range items {
		kept := slices.DeleteFunc(slices.Clone(iq.Reasons), func(rr orchestrateReason) bool { return rr.Kind == inbox.Thread && !awaited[rr.ID] })
		if len(kept) == len(iq.Reasons) {
			continue
		}
		iq.Reasons = kept
		iq.first()
		items[item] = iq
	}
	return items
}

// wakeIn has the serving loop look again in d, when the reasons queued come
// due, in place of any earlier wake.
func (r *roleEvents) wakeIn(d time.Duration) {
	if r.timer != nil {
		r.timer.Stop()
	}
	r.timer = time.AfterFunc(max(d, 0), func() {
		select {
		case r.wake <- struct{}{}:
		default:
		}
	})
}

// warnOnce warns of err with msg and args the first time it is seen.
func (r *roleEvents) warnOnce(msg string, err error, args ...any) {
	if key := msg + "\x00" + fmt.Sprint(args...) + "\x00" + err.Error(); !r.said[key] {
		r.said[key] = true
		r.starter.warn(msg, append(args, "err", err)...)
	}
}

// roleQueuesFile is where the queues of the roles every project defines are
// kept, by project root and role name, beside orchestrate-reasons.json, so
// that a flai serve started again loses none.
func (d Dir) roleQueuesFile() string { return filepath.Join(string(d), "role-reasons.json") }

var roleQueuesMu sync.Mutex

// roleQueues reads the queues of the roles every project defines, by project
// root and role name; none when the file cannot be read.
func (d Dir) roleQueues() map[string]map[string]roleQueue {
	out := map[string]map[string]roleQueue{}
	if data, err := os.ReadFile(d.roleQueuesFile()); err == nil {
		_ = json.Unmarshal(data, &out)
	}
	return out
}

// updateRoleQueues changes the queues of the roles the project at root
// defines with change, drops an item's queue with no reasons and a role's
// that keeps nothing, writes them when they changed, and returns them as
// written.
func (d Dir) updateRoleQueues(root string, change func(map[string]roleQueue)) (map[string]roleQueue, error) {
	roleQueuesMu.Lock()
	defer roleQueuesMu.Unlock()
	defer lockFile(d.roleQueuesFile() + ".lock")()
	all := d.roleQueues()
	before, _ := json.Marshal(all[root])
	qs := all[root]
	if qs == nil {
		qs = map[string]roleQueue{}
	}
	change(qs)
	for name, q := range qs {
		maps.DeleteFunc(q.Items, func(_ string, iq reasonQueue) bool { return len(iq.Reasons) == 0 })
		if len(q.Items) == 0 {
			q.Items = nil
		}
		if q.empty() {
			delete(qs, name)
		} else {
			qs[name] = q
		}
	}
	if len(qs) == 0 {
		delete(all, root)
	} else {
		all[root] = qs
	}
	if after, _ := json.Marshal(all[root]); string(after) == string(before) {
		return qs, nil
	}
	if err := d.write(d.roleQueuesFile(), all); err != nil {
		return qs, fmt.Errorf("write the roles' reasons for %s to %s: %w", root, d.roleQueuesFile(), err)
	}
	return qs, nil
}
