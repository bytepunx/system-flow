package threads

import (
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Every thread has at most one agent that owns it, and a reply to that owner
// starts it when it is not running (ADR-0407): a thread on a started story is
// its agent's, whoever opened it, and any other thread is its opener's.

// OwnerKind names what kind of agent owns a thread (ADR-0407 § 1).
type OwnerKind string

const (
	// OwnerNone is no agent: flai serve's or the operator's own thread, a
	// story's agent's thread not on a started story, or any thread on a
	// story that is done, cancelled, or archived.
	OwnerNone OwnerKind = ""
	// OwnerStory is the story's agent, owning every thread on its started
	// story.
	OwnerStory OwnerKind = "story"
	// OwnerOrchestrator is the orchestrator, owning the threads it opened.
	OwnerOrchestrator OwnerKind = "orchestrator"
	// OwnerPlanner is a planner, owning the threads it opened that are not
	// on a started story.
	OwnerPlanner OwnerKind = "planner"
	// OwnerRole is a project role's run, owning the threads it opened that
	// are not on a started story.
	OwnerRole OwnerKind = "role"
)

// Owner is the agent that owns a thread, as OwnerOf names it. The zero value
// is no owner.
type Owner struct {
	Kind OwnerKind `json:"kind"`
	// Name is the author name the owner writes as: agent-S-nnnn, orchestrator,
	// the planner's name, planner-E-nnnn or planner-S-nnnn, or the role run's
	// name, <role> or <role>-<item>.
	Name string `json:"name"`
	// Story is the story whose agent owns the thread, for OwnerStory.
	Story string `json:"story,omitempty"`
	// Item is the item the run is on: for OwnerPlanner the epic or story it
	// plans, and for OwnerRole the item of a run on one, empty for a run on
	// none.
	Item string `json:"item,omitempty"`
	// Role is the role's name, for OwnerRole.
	Role string `json:"role,omitempty"`
}

// OwnerReply is a thread with a reply to its owner, as RepliesToOwners
// lists it.
type OwnerReply struct {
	Thread string `json:"thread"`
	Owner  Owner  `json:"owner"`
	Entry  Entry  `json:"entry"`
	// Decided is set when the reply tells the owner of a decision of the
	// delegate's: the decision itself, or the resolve that ended the wait for
	// its act (ADR-0436).
	Decided bool `json:"decided,omitempty"`
}

// OwnerOf answers who owns th (ADR-0407 § 1). A thread whose StoryOf is a
// story in progress or waiting, the review and validating lanes, is that
// story's agent's, whoever opened it; one whose story is done, cancelled, or
// archived has no owner. Any other thread, one on a story in the backlog or
// ready or on no story, is its opener's: the orchestrator's, a planner's, a
// project role's run's, or no one's for any other opener, such as flai, the
// operator, or a story's agent.
func OwnerOf(r *workitem.Repo, th *Thread) Owner {
	if story := StoryOf(r, th); story != "" {
		if it, err := r.Get(story); err == nil {
			if it.Archived || it.Closed() {
				return Owner{}
			}
			if started(r, it) {
				return Owner{Kind: OwnerStory, Name: "agent-" + it.ID, Story: it.ID}
			}
		}
	}
	return openerOwner(r, th)
}

// started reports whether a story is in progress or later and not finished:
// its state is of the active or the waiting kind.
func started(r *workitem.Repo, it *workitem.Item) bool {
	switch r.Flow().Kind(it.Status) {
	case workflow.KindActive, workflow.KindWaiting:
		return true
	}
	return false
}

// openerOwner is the owner of a thread that is not on a started story: its
// opener, when that is the orchestrator, a planner, or a project role's run.
func openerOwner(r *workitem.Repo, th *Thread) Owner {
	opener := strings.TrimSpace(th.Opener())
	switch {
	case opener == "" || FlaiAuthor(opener):
		return Owner{}
	case workitem.IsOrchestrator(opener):
		return Owner{Kind: OwnerOrchestrator, Name: opener}
	case workitem.IsPlanner("", opener):
		item := runItem(strings.TrimPrefix(opener, workitem.ActivityPlanner+"-"))
		if item == "" {
			item = anchorItem(r, th)
		}
		return Owner{Kind: OwnerPlanner, Name: opener, Item: item}
	}
	if role, item, ok := roleRun(r, opener); ok {
		return Owner{Kind: OwnerRole, Name: opener, Role: role, Item: item}
	}
	return Owner{}
}

// runItem is s as an item ID when it is one, as the part of a run's name
// after its role's is, and empty otherwise.
func runItem(s string) string {
	if s == "" || workitem.TypeOfID(workitem.CanonicalID(s)) == "" {
		return ""
	}
	return s
}

// anchorItem is the epic or story a thread is on: its anchored epic or
// story, an anchored task's story, or StoryOf for a narrative or the story
// field; empty for a thread on none.
func anchorItem(r *workitem.Repo, th *Thread) string {
	if th.Anchor.Item != "" && workitem.TypeOfID(workitem.CanonicalID(th.Anchor.Item)) == workitem.Epic {
		return th.Anchor.Item
	}
	return StoryOf(r, th)
}

// roleRun reads name as a project role's run's name, <role> or <role>-<item>
// (harness.RoleAgent): one of the project's strategic agents' kinds
// (Repo.ActivityKinds), but the planner and the orchestrator, which OwnerOf
// names apart. The roles that cannot be read are the built-in ones.
func roleRun(r *workitem.Repo, name string) (role, item string, ok bool) {
	kinds, err := r.ActivityKinds()
	if err != nil {
		kinds = workitem.ActivityKinds
	}
	for _, kind := range kinds {
		if kind == workitem.ActivityPlanner || kind == workitem.ActivityOrchestrator {
			continue
		}
		if name == kind {
			return kind, "", true
		}
		if rest, cut := strings.CutPrefix(name, kind+"-"); cut {
			if item := runItem(rest); item != "" {
				return kind, item, true
			}
		}
	}
	return "", "", false
}

// ReplyToOwner answers th's owner and the newest reply to it, or nil (ADR-0407
// § 2). Walking back from the newest entry, a flai notice, an entry by flai
// that is no confirmation, is passed over; the first other entry is the reply
// unless it is the owner's own, a resolve, or a recommendation, which, not
// confirmed after, awaits the operator, and then there is none. flai serve's
// confirmation after confirm_after is a reply, and so is a decision of the
// delegate's; an entry by an author named delegate that is none is passed over
// (ADR-0433 §5). One with no owner, one where the act of a decision waits for
// the operator (WaitingAct), and a resolved one give none, save one resolved
// while such an act waited, whose resolve is the reply unless it is the
// owner's own (ActResolved, ADR-0436).
func ReplyToOwner(r *workitem.Repo, th *Thread) (Owner, *Entry) {
	o := OwnerOf(r, th)
	if o.Kind == OwnerNone || th.WaitingAct(r) != nil {
		return o, nil
	}
	own := ownerNames(r, o)
	if !th.Open() {
		if e := th.ActResolved(r); e != nil && !own(e.Author) {
			return o, e
		}
		return o, nil
	}
	es := th.Entries()
	for i := len(es) - 1; i >= 0; i-- {
		e := es[i]
		switch {
		case own(e.Author), Resolves(e), e.Recommendation:
			return o, nil
		case FlaiAuthor(e.Author) && !e.Confirms(), e.answersNothing(es[0].Author):
			continue
		default:
			return o, &e
		}
	}
	return o, nil
}

// ownerNames reports whether an author is o writing: its name, and for a
// story's agent each name StoryAgents gives and a sub-agent of its story's,
// agent-S-nnnn-<task>.
func ownerNames(r *workitem.Repo, o Owner) func(author string) bool {
	names := []string{o.Name}
	if o.Kind == OwnerStory {
		if it, err := r.Get(o.Story); err == nil {
			names = append(names, StoryAgents(r, it)...)
		}
	}
	return func(author string) bool {
		if slices.Contains(names, author) {
			return true
		}
		return o.Kind == OwnerStory && strings.HasPrefix(author, o.Name+"-")
	}
}

// RepliesToOwners lists, in thread ID order, each thread with a reply to its
// owner (ReplyToOwner): an open one, or one resolved while an act on it waited
// for the operator.
func RepliesToOwners(r *workitem.Repo) ([]OwnerReply, error) {
	all, err := List(r)
	if err != nil {
		return nil, err
	}
	var out []OwnerReply
	for _, th := range all {
		if !th.Open() && th.ActResolved(r) == nil {
			continue // before its owner is read, since most are resolved
		}
		if o, e := ReplyToOwner(r, th); e != nil {
			out = append(out, OwnerReply{Thread: th.ID, Owner: o, Entry: *e, Decided: e.Decision != nil || !th.Open()})
		}
	}
	return out, nil
}
