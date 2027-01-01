package inbox

import (
	"cmp"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Thread is the kind, and the type, of the change that a thread's newest entry
// makes it await the reader, or, read in the orchestrator's role, the operator
// (ADR-0211 §1, §5): ID and Title are the thread's, To is whom it awaits as
// Summarize says it, "you" or "operator", By the entry's author, Cause the
// thread's story, or its anchor's path when it is on none, and At the entry's
// time. Fields hold FieldAwaits and FieldOn. Threads have no log: CatchUp
// derives the change from the thread files, as it does messages.
const Thread = "thread"

// The keys of a thread change's Fields.
const (
	FieldAwaits = "awaits" // thread: whom it awaits by name, the reader's agent or "operator"
	FieldOn     = "on"     // thread: the item it is anchored to, or its path when on none
)

// threadEvents are the changes of kind thread that the open threads read as
// now: one for each whose newest entry is someone else's than r's and makes it
// await r, or, with operator, the operator, under Summarize's rule
// (ADR-0181). A reply on a thread r owns is one (ADR-0407 § 3): the story's
// agent owns the threads on its story, as its own, and the orchestrator, a
// planner, and a project role's run the threads they opened, as participants
// and as owners (Reader.owns); none is told of its own entry, nor of a
// recommendation that awaits the operator. The newest entry is the one
// threads.Thread.Newest gives: an entry by an author named delegate that is no decision is no news,
// and the one before it is told at its own time. Whether that entry is news is
// the caller's to judge by its time.
// An entry stamped after now, by a writer whose clock is ahead of the
// reader's, waits until the reader's clock reaches it: a cursor set at now
// would let it through on every look until then, where it is told once.
// A thread resolved while the act of a decision on it waited for the operator
// is told its owner, r, once too, by the resolve (ADR-0436).
func threadEvents(repo *workitem.Repo, r Reader, operator bool, now time.Time) ([]Event, error) {
	if r.Agent == "" {
		r.Agent = "agent"
	}
	all, err := threads.List(repo)
	if err != nil {
		return nil, err
	}
	var out []Event
	for _, th := range all {
		if !th.Open() {
			if e, ok := resolvedForOwner(repo, r, th, now); ok {
				out = append(out, e)
			}
			continue
		}
		newest, ok := th.Newest()
		if !ok {
			continue
		}
		sum := Summarize(repo, r, th)
		awaits := ""
		// the reader's own entry is no news to it, whomever the thread awaits
		switch {
		case newest.Author == r.Agent:
			continue
		case sum.Awaiting == "you":
			awaits = r.Agent
		case operator && sum.Awaiting == "operator":
			awaits = "operator"
		default:
			continue
		}
		if t, err := time.Parse(workitem.TimeFormat, newest.At); err == nil && t.After(now) {
			continue
		}
		on := th.Anchor.Item
		if on == "" {
			on = th.Anchor.Path
		}
		cause := sum.Story
		if cause == "" {
			cause = th.Anchor.Path
		}
		c := workitem.Change{ID: th.ID, Type: Thread, Title: th.Title, Kind: Thread, To: sum.Awaiting, By: newest.Author, Cause: cause, At: newest.At}
		out = append(out, Event{Change: c, Summary: describeThread(c), Fields: map[string]string{FieldAwaits: awaits, FieldOn: on}})
	}
	return out, nil
}

// resolvedForOwner is the change that tells r, the owner of the resolved
// thread th, of the resolve that ended the wait for an act on it
// (threads.ReplyToOwner, ADR-0436); ok is false when there is none for r.
func resolvedForOwner(repo *workitem.Repo, r Reader, th *threads.Thread, now time.Time) (e Event, ok bool) {
	if th.ActResolved(repo) == nil {
		return Event{}, false // before its owner is read, since most are resolved
	}
	owner, by := threads.ReplyToOwner(repo, th)
	if by == nil || by.Author == r.Agent || !r.is(owner) {
		return Event{}, false
	}
	if t, err := time.Parse(workitem.TimeFormat, by.At); err == nil && t.After(now) {
		return Event{}, false
	}
	on := cmp.Or(th.Anchor.Item, th.Anchor.Path)
	c := workitem.Change{ID: th.ID, Type: Thread, Title: th.Title, Kind: Thread, To: "you", By: by.Author, Cause: cmp.Or(threads.StoryOf(repo, th), th.Anchor.Path), At: by.At}
	return Event{Change: c, Summary: c.ID + " " + c.Title + " was decided and is resolved now, by " + c.By + ", so what the decision left the operator to carry out no longer waits; read the decision with thread_get and go on",
		Fields: map[string]string{FieldAwaits: r.Agent, FieldOn: on}}, true
}

// owns reports whether r owns th (ADR-0407 § 1). Only an opener owns a thread
// by the name it writes as, the orchestrator, a planner, or a project role's
// run (threads.OwnerOf), so threads.OwnerOf is asked only of a thread r
// opened; the story's agent's own threads are those on r's own story, which
// Summarize counts already.
func (r Reader) owns(repo *workitem.Repo, th *threads.Thread) bool {
	if r.Agent == "" || strings.TrimSpace(th.Opener()) != r.Agent {
		return false
	}
	return r.is(threads.OwnerOf(repo, th))
}

// is reports whether r is the owner o: the story's agent is the reader whose
// own story is o's, and the orchestrator, a planner, and a project role's run
// are the reader that writes as o's name.
func (r Reader) is(o threads.Owner) bool {
	switch o.Kind {
	case threads.OwnerStory:
		return r.Own != "" && workitem.CanonicalID(r.Own) == workitem.CanonicalID(o.Story)
	case threads.OwnerOrchestrator, threads.OwnerPlanner, threads.OwnerRole:
		return r.Agent != "" && r.Agent == o.Name
	}
	return false
}

// describeThread says a change of kind thread: whom the thread awaits, who
// wrote on what, and what to do with it.
func describeThread(c workitem.Change) string {
	whom := "you"
	if c.To == "operator" {
		whom = "the operator"
	}
	wrote := ""
	if c.By != "" {
		wrote = ": " + c.By + " wrote"
		if c.Cause != "" {
			wrote += " on " + c.Cause
		}
	}
	return c.ID + " " + c.Title + " awaits " + whom + wrote + "; read it with thread_get and answer it with thread_reply"
}
