package threads

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// owned is a project for ADR-0407's owners: an epic with a story in progress,
// its task and narrative, a story in the backlog, and a role file for the
// project role reviewer. The operator is alex. Each thread and entry it
// writes is a minute after the last.
type owned struct {
	t                        *testing.T
	r                        *workitem.Repo
	epic, story, task, ready *workitem.Item
	narrative                string
	at                       time.Time
}

func ownedProject(t *testing.T) *owned {
	t.Helper()
	r := project(t)
	roles := filepath.Join(r.Root, "design", "workflows", "roles")
	if err := os.MkdirAll(roles, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(roles, "reviewer.md"), []byte("---\nname: reviewer\n---\n\n# Reviewer\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	o := &owned{t: t, r: r, at: t0}
	var err error
	if o.epic, err = r.Create(workitem.NewOptions{Type: workitem.Epic, Title: "E", Owner: "alex", Now: t0}); err != nil {
		t.Fatal(err)
	}
	o.story, _ = r.Create(workitem.NewOptions{Type: workitem.Story, Title: "S", Parent: o.epic.ID, Owner: "alex", Now: t0})
	o.task, _ = r.Create(workitem.NewOptions{Type: workitem.Task, Title: "T", Parent: o.story.ID, Owner: "alex", Now: t0})
	o.ready, _ = r.Create(workitem.NewOptions{Type: workitem.Story, Title: "R", Parent: o.epic.ID, Owner: "alex", Now: t0})
	if _, err := r.OpenStream(o.story, workitem.StreamOptions{Agent: "claude", Now: t0}); err != nil {
		t.Fatal(err)
	}
	o.narrative = relPath(t, r, r.NarrativePath(o.story.ID))
	o.state(o.story.ID, "in-progress")
	return o
}

// state writes the item's state, its moves not under test here.
func (o *owned) state(id, to string) {
	o.t.Helper()
	it, err := o.r.Get(id)
	if err != nil {
		o.t.Fatal(err)
	}
	setStatus(o.t, it, to)
}

func (o *owned) next() time.Time {
	o.at = o.at.Add(time.Minute)
	return o.at
}

// thread opens a thread on on by opener and answers its ID.
func (o *owned) thread(on, opener string) string {
	o.t.Helper()
	th, err := New(o.r, NewOptions{Title: "Which way", On: on, Author: opener, Text: "Which way?", Now: o.next()})
	if err != nil {
		o.t.Fatal(err)
	}
	return th.ID
}

// reply writes a plain entry by author on the thread.
func (o *owned) reply(id, author string) {
	o.t.Helper()
	if _, err := Reply(o.r, id, author, "Entry by "+author+".", o.next()); err != nil {
		o.t.Fatal(err)
	}
}

// recommend writes a recommendation by author on the thread.
func (o *owned) recommend(id, author string) {
	o.t.Helper()
	if _, err := ReplyWith(o.r, id, author, "This way.", o.next(), Marks{Recommendation: true}); err != nil {
		o.t.Fatal(err)
	}
}

// replyTo answers the thread's owner and the author of the reply to it, ""
// for none.
func (o *owned) replyTo(id string) (Owner, string) {
	o.t.Helper()
	th, err := Get(o.r, id)
	if err != nil {
		o.t.Fatal(err)
	}
	owner, e := ReplyToOwner(o.r, th)
	if e == nil {
		return owner, ""
	}
	return owner, e.Author
}

// wantReply checks the thread's owner and the author of the reply to it.
func (o *owned) wantReply(id string, owner Owner, by string) {
	o.t.Helper()
	gotOwner, gotBy := o.replyTo(id)
	if gotOwner != owner || gotBy != by {
		o.t.Errorf("%s: owner %+v, reply by %q; want owner %+v, reply by %q", id, gotOwner, gotBy, owner, by)
	}
}

func (o *owned) storyAgent() Owner {
	return Owner{Kind: OwnerStory, Name: "agent-" + o.story.ID, Story: o.story.ID}
}

// ADR-0407 § 1: a thread on a started story, on the story, its task, or its
// narrative, is the story's agent's whoever opened it, in progress and in
// review, and an entry by anyone else after the agent's last is a reply.
func TestAThreadOnAStartedStoryIsItsAgentsWhoeverOpenedIt(t *testing.T) {
	o := ownedProject(t)
	agent := "agent-" + o.story.ID

	byOperator := o.thread(o.story.ID, "alex")
	o.reply(byOperator, agent)
	o.reply(byOperator, "alex")
	byOrchestrator := o.thread(o.task.ID, "orchestrator")
	byPlanner := o.thread(o.narrative, "planner-"+o.story.ID)
	o.reply(byPlanner, agent)
	o.reply(byPlanner, "orchestrator")

	o.wantReply(byOperator, o.storyAgent(), "alex")
	o.wantReply(byOrchestrator, o.storyAgent(), "orchestrator")
	o.wantReply(byPlanner, o.storyAgent(), "orchestrator")

	o.state(o.story.ID, "review")
	o.wantReply(byOperator, o.storyAgent(), "alex")
}

// The story's agent writes under agent-S-nnnn, the name that started its
// story, and its task sub-agents' agent-S-nnnn-<task>: an entry by any of
// them is its own.
func TestAnEntryByTheStoryAgentsOtherNamesIsItsOwn(t *testing.T) {
	o := ownedProject(t)
	for _, name := range []string{"agent-" + o.story.ID + "-" + o.task.ID, "claude"} {
		id := o.thread(o.story.ID, "alex")
		o.reply(id, name)
		if name == "claude" {
			// StoryAgents names who last moved the story to an active state
			it, err := o.r.Get(o.story.ID)
			if err != nil {
				t.Fatal(err)
			}
			it.Transitions = append(it.Transitions, workitem.Transition{To: "in-progress", At: o.next().Format(workitem.TimeFormat), By: "claude"})
			if err := o.r.Save(it); err != nil {
				t.Fatal(err)
			}
		}
		o.wantReply(id, o.storyAgent(), "")
	}
}

// ADR-0407 § 1: a thread the orchestrator opened off a started story, on a
// document or on a story in the backlog, is the orchestrator's.
func TestAnOrchestratorsThreadOffAStartedStoryIsTheOrchestrators(t *testing.T) {
	o := ownedProject(t)
	onDoc := o.thread("design/system/plan.md", "orchestrator")
	o.reply(onDoc, "alex")
	onBacklog := o.thread(o.ready.ID, "orchestrator")
	o.reply(onBacklog, "planner-"+o.ready.ID)

	orchestrator := Owner{Kind: OwnerOrchestrator, Name: "orchestrator"}
	o.wantReply(onDoc, orchestrator, "alex")
	o.wantReply(onBacklog, orchestrator, "planner-"+o.ready.ID)
}

// ADR-0407 § 1: a planner's thread on its epic, or on a story still in the
// backlog or ready, is the planner's, on the item its name gives, until the
// story starts; then it is the story's agent's.
func TestAPlannersThreadOnItsEpicOrAnUnstartedStoryIsThePlanners(t *testing.T) {
	o := ownedProject(t)
	epicPlanner, storyPlanner := "planner-"+o.epic.ID, "planner-"+o.ready.ID
	onEpic := o.thread(o.epic.ID, epicPlanner)
	o.reply(onEpic, "alex")
	onStory := o.thread(o.ready.ID, storyPlanner)
	o.reply(onStory, "orchestrator")
	epicsOnStory := o.thread(o.ready.ID, epicPlanner)
	o.reply(epicsOnStory, "alex")

	o.wantReply(onEpic, Owner{Kind: OwnerPlanner, Name: epicPlanner, Item: o.epic.ID}, "alex")
	o.wantReply(onStory, Owner{Kind: OwnerPlanner, Name: storyPlanner, Item: o.ready.ID}, "orchestrator")
	o.wantReply(epicsOnStory, Owner{Kind: OwnerPlanner, Name: epicPlanner, Item: o.epic.ID}, "alex")

	o.state(o.ready.ID, "ready")
	o.wantReply(onStory, Owner{Kind: OwnerPlanner, Name: storyPlanner, Item: o.ready.ID}, "orchestrator")

	o.state(o.ready.ID, "in-progress")
	o.wantReply(onStory, Owner{Kind: OwnerStory, Name: "agent-" + o.ready.ID, Story: o.ready.ID}, "orchestrator")
}

// A planner whose name carries no item plans the item its thread is on.
func TestAPlannerWithNoItemInItsNameTakesTheThreadsItem(t *testing.T) {
	o := ownedProject(t)
	unnamed := o.thread(o.ready.ID, "planner-")
	o.reply(unnamed, "alex")
	o.wantReply(unnamed, Owner{Kind: OwnerPlanner, Name: "planner-", Item: o.ready.ID}, "alex")
}

// ADR-0407 § 1: a thread a project role's run opened, as <role> or
// <role>-<item>, is that run's off a started story.
func TestAProjectRolesRunOwnsTheThreadItOpened(t *testing.T) {
	o := ownedProject(t)
	onDoc := o.thread("design/system/plan.md", "reviewer")
	o.reply(onDoc, "alex")
	onItem := o.thread(o.ready.ID, "reviewer-"+o.ready.ID)
	o.reply(onItem, "orchestrator")
	byAnalyzer := o.thread("design/system/plan.md", "analyzer")
	o.reply(byAnalyzer, "alex")
	onStarted := o.thread(o.story.ID, "reviewer-"+o.story.ID)

	o.wantReply(onDoc, Owner{Kind: OwnerRole, Name: "reviewer", Role: "reviewer"}, "alex")
	o.wantReply(onItem, Owner{Kind: OwnerRole, Name: "reviewer-" + o.ready.ID, Role: "reviewer", Item: o.ready.ID}, "orchestrator")
	o.wantReply(byAnalyzer, Owner{Kind: OwnerRole, Name: "analyzer", Role: "analyzer"}, "alex")
	o.wantReply(onStarted, o.storyAgent(), "reviewer-"+o.story.ID)
}

// ADR-0407 § 1: flai serve's and the operator's own threads, and a thread by
// any other opener off a started story, have no owner and no reply.
func TestAThreadWithNoAgentOwnerGivesNoReply(t *testing.T) {
	o := ownedProject(t)
	for _, opener := range []string{"alex", "flai serve", "flai", "designer", "agent-" + o.story.ID, "reviewers", "reviewer-x"} {
		id := o.thread("design/system/plan.md", opener)
		o.reply(id, "orchestrator")
		o.wantReply(id, Owner{}, "")
	}
	onBacklog := o.thread(o.ready.ID, "alex")
	o.reply(onBacklog, "orchestrator")
	o.wantReply(onBacklog, Owner{}, "")
}

// ADR-0407 § 2: the owner's own entry last is no reply.
func TestTheOwnersOwnEntryLastIsNoReply(t *testing.T) {
	o := ownedProject(t)
	onStory := o.thread(o.story.ID, "alex")
	o.reply(onStory, "agent-"+o.story.ID)
	opened := o.thread(o.story.ID, "agent-"+o.story.ID)
	orchestrators := o.thread("design/system/plan.md", "orchestrator")
	o.reply(orchestrators, "alex")
	o.reply(orchestrators, "orchestrator")

	o.wantReply(onStory, o.storyAgent(), "")
	o.wantReply(opened, o.storyAgent(), "")
	o.wantReply(orchestrators, Owner{Kind: OwnerOrchestrator, Name: "orchestrator"}, "")
}

// ADR-0407 § 2: a recommendation awaiting the operator is no reply, on a
// thread the owner opened or another did; its confirmation is.
func TestAPendingRecommendationIsNoReplyAndItsConfirmationIs(t *testing.T) {
	o := ownedProject(t)
	agent := "agent-" + o.story.ID
	agents := o.thread(o.story.ID, agent)
	o.recommend(agents, "orchestrator")
	planners := o.thread(o.story.ID, "planner-"+o.story.ID)
	o.reply(planners, agent)
	o.recommend(planners, "planner-"+o.epic.ID)
	noticed := o.thread(o.story.ID, agent)
	o.recommend(noticed, "orchestrator")
	o.reply(noticed, "flai")

	o.wantReply(agents, o.storyAgent(), "")
	o.wantReply(planners, o.storyAgent(), "")
	o.wantReply(noticed, o.storyAgent(), "")

	if _, err := Confirm(o.r, agents, "alex", o.next()); err != nil {
		t.Fatal(err)
	}
	o.wantReply(agents, o.storyAgent(), "alex")
}

// ADR-0407 § 2: a resolved thread gives no reply, and a resolve after
// another's entry on a thread opened again is none either.
func TestAResolveIsNoReply(t *testing.T) {
	o := ownedProject(t)
	resolved := o.thread("design/system/plan.md", "orchestrator")
	o.reply(resolved, "alex")
	if _, err := Resolve(o.r, resolved, "alex", "settled", o.next()); err != nil {
		t.Fatal(err)
	}
	o.wantReply(resolved, Owner{Kind: OwnerOrchestrator, Name: "orchestrator"}, "")

	reopened := o.thread("design/system/plan.md", "orchestrator")
	o.reply(reopened, "alex")
	if _, err := Resolve(o.r, reopened, "alex", "settled", o.next()); err != nil {
		t.Fatal(err)
	}
	th, err := Get(o.r, reopened)
	if err != nil {
		t.Fatal(err)
	}
	th.Status = "answered" // opened again by hand, the resolve still its last entry
	if err := th.Save(); err != nil {
		t.Fatal(err)
	}
	o.wantReply(reopened, Owner{Kind: OwnerOrchestrator, Name: "orchestrator"}, "")
}

// ADR-0407 § 4: a thread on a story that is done, cancelled, or archived has
// no owner and gives no reply.
func TestAFinishedStorysThreadHasNoOwner(t *testing.T) {
	for _, finish := range []string{"done", "cancelled", "archived"} {
		t.Run(finish, func(t *testing.T) {
			o := ownedProject(t)
			ids := []string{o.thread(o.story.ID, "alex"), o.thread(o.task.ID, "orchestrator"), o.thread(o.narrative, "planner-"+o.story.ID)}
			for _, id := range ids {
				o.reply(id, "alex")
			}
			if finish == "archived" {
				o.state(o.story.ID, "done")
				it, err := o.r.Get(o.story.ID)
				if err != nil {
					t.Fatal(err)
				}
				archive(t, o.r, it)
			} else {
				o.state(o.story.ID, finish)
			}
			for _, id := range ids {
				o.wantReply(id, Owner{}, "")
			}
		})
	}
}

// ADR-0407 § 2: a notice of flai serve's own is no reply, and one after a
// reply leaves that reply; flai serve's confirmation after confirm_after is a
// reply (TH-1636).
func TestFlaiServesNoticeIsNoReplyButItsTimeoutConfirmationIs(t *testing.T) {
	o := ownedProject(t)
	planner := "planner-" + o.epic.ID
	notice := o.thread(o.epic.ID, planner)
	o.reply(notice, "flai serve")
	o.reply(notice, "flai")
	after := o.thread(o.epic.ID, planner)
	o.reply(after, "alex")
	o.reply(after, "flai serve")
	confirmed := o.thread(o.epic.ID, planner)
	o.recommend(confirmed, "orchestrator")
	if _, err := ConfirmByTimeout(o.r, confirmed, time.Hour, o.at.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}

	owner := Owner{Kind: OwnerPlanner, Name: planner, Item: o.epic.ID}
	o.wantReply(notice, owner, "")
	o.wantReply(after, owner, "alex")
	o.wantReply(confirmed, owner, TimeoutAuthor)
}

// RepliesToOwners lists the open threads with a reply to their owner, in
// thread ID order, and leaves out the rest.
func TestRepliesToOwnersListsEachOpenThreadWithAReply(t *testing.T) {
	o := ownedProject(t)
	toAgent := o.thread(o.story.ID, "alex")
	none := o.thread("design/system/plan.md", "alex")
	toOrchestrator := o.thread("design/system/plan.md", "orchestrator")
	o.reply(toOrchestrator, "alex")
	own := o.thread("design/system/plan.md", "orchestrator")
	resolved := o.thread("design/system/plan.md", "orchestrator")
	o.reply(resolved, "alex")
	if _, err := Resolve(o.r, resolved, "alex", "", o.next()); err != nil {
		t.Fatal(err)
	}

	got, err := RepliesToOwners(o.r)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, g := range got {
		ids = append(ids, g.Thread)
	}
	if !reflect.DeepEqual(ids, []string{toAgent, toOrchestrator}) {
		t.Fatalf("replies on %v, want %s and %s (not %s, %s, or %s)", ids, toAgent, toOrchestrator, none, own, resolved)
	}
	if got[0].Owner != o.storyAgent() || got[0].Entry.Author != "alex" || got[0].Entry.Text != "Which way?" {
		t.Errorf("reply to the story's agent: %+v", got[0])
	}
	if got[1].Owner.Kind != OwnerOrchestrator || got[1].Entry.Author != "alex" || got[1].Entry.Text != "Entry by alex." {
		t.Errorf("reply to the orchestrator: %+v", got[1])
	}
}
