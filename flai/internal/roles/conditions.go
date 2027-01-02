package roles

import (
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// The operator's permissions, the <p> of orchestration.permissions.<p> and
// roles.<name>.permissions.<p> (ADR-0207 §5).
const (
	PlanBacklogEpics   = "plan_backlog_epics"
	PlanBacklogStories = "plan_backlog_stories"
	SetCostOfDelay     = "set_cost_of_delay"
	FinalizeDrafts     = "finalize_drafts"
	PromoteToReady     = "promote_to_ready"
	OrderReady         = "order_ready"
	AnswerThreads      = "answer_threads"
	AcceptReviews      = "accept_reviews"
	Publish            = "publish"
	EditSubprojects    = "edit_subprojects"
	// The assistant's alone (S-0970): roles.assistant.permissions.<p>.
	UseKluster        = manifest.PermitUseKluster
	ManageDeployments = manifest.PermitManageDeployments
	RunScripts        = manifest.PermitRunScripts
	RunCommands       = manifest.PermitRunCommands
	ImportProjects    = manifest.PermitImportProjects
	PublishRepos      = manifest.PermitPublishRepos
	CommitRepos       = manifest.PermitCommitRepos
	PublishPackages   = manifest.PermitPublishPackages
	EditDocuments     = manifest.PermitEditDocuments
)

// Permissions are every permission a role file's setting may name, in the
// Settings page's order (ADR-0207 §5).
var Permissions = []string{PlanBacklogEpics, PlanBacklogStories, SetCostOfDelay, FinalizeDrafts, PromoteToReady, OrderReady, AnswerThreads, AcceptReviews, Publish, EditSubprojects, UseKluster, ManageDeployments, RunScripts, RunCommands, ImportProjects, PublishRepos, CommitRepos, PublishPackages, EditDocuments}

// Cond is a named condition flai implements, which a role file names on a
// call entry, a trigger entry, or, for under-folder, each files entry
// (ADR-0207 §5).
type Cond struct {
	Name string `json:"name"`
	// Calls are the calls it qualifies, as a role file writes them: an MCP
	// tool's name (item_new) or a flai command path (flai story new).
	Calls []string `json:"calls,omitempty"`
	// Events are the trigger events it qualifies, for a trigger condition.
	Events []string `json:"events,omitempty"`
	// Schedule is whether it qualifies a schedule trigger.
	Schedule bool `json:"schedule,omitempty"`
	// Files is whether it holds each files entry rather than a call.
	Files bool `json:"files,omitempty"`
	// Argument says what the condition takes as its argument, written
	// when: {<name>: <argument>}; empty for one that takes none (ADR-0304 §1).
	Argument string `json:"argument,omitempty"`
	// Allows says in one line what the call or trigger may do under it.
	Allows string `json:"allows"`
	// Permission is the permission that gates it, empty when none does.
	Permission string `json:"permission,omitempty"`
	// Also are the other permissions it may stand under, as
	// set_cost_of_delay allows cost-inputs (S-0523, ADR-0224). Where Gated
	// names the call under the condition, its rows say which of them allow
	// that call, as commit_repos allows git commit and not git push (S-0976).
	Also []string `json:"also,omitempty"`
	// Role is the one role whose file may name it, whose launcher alone reads
	// what it judges; empty for any role.
	Role string `json:"role,omitempty"`
}

// GatedBy reports whether the condition may stand under permission p: p is
// its Permission or one of its Also.
func (c Cond) GatedBy(p string) bool { return p == c.Permission || slices.Contains(c.Also, p) }

// gate is the permission that gates the condition on a call entry naming
// call inside permission p: p when the entry may stand there, else the first
// it may stand under, or empty when none gates it. Gated's rows for the call
// under the condition decide, or GatedBy for a call with none.
func (c Cond) gate(call, p string) string {
	first := ""
	for _, g := range Gated {
		if g.Call != call || g.Condition != c.Name {
			continue
		}
		if g.Permission == p {
			return p
		}
		if first == "" {
			first = g.Permission
		}
	}
	switch {
	case first != "":
		return first
	case c.GatedBy(p):
		return p
	}
	return c.Permission
}

// Qualifies reports whether the condition may stand on a call entry naming
// call.
func (c Cond) Qualifies(call string) bool { return slices.Contains(c.Calls, call) }

// OnTrigger reports whether the condition qualifies a trigger entry. A
// condition may qualify calls too, as to does (ADR-0211 §3, ADR-0304).
func (c Cond) OnTrigger() bool { return len(c.Events) > 0 || c.Schedule }

// OnCall reports whether the condition qualifies a call entry.
func (c Cond) OnCall() bool { return len(c.Calls) > 0 }

// Occurrence is an event that happened, or a schedule that came round, in
// roles' own terms, which a trigger condition matches (ADR-0211 §3).
type Occurrence struct {
	// Event is the event's name, one of Events; empty for a schedule.
	Event string
	// Schedule is the setting a schedule came round on, as
	// planning.schedule; empty for an event.
	Schedule string
	// To is the state a moved item moved to.
	To string
	// Draft is whether an edited item is a story that is a draft after the
	// edit.
	Draft bool
	// Awaits is whom a thread event's thread awaits: "you" for the reader,
	// or "operator" (ADR-0181).
	Awaits string
	// ByAgent is whether a thread event's thread's newest entry is by a
	// story's agent (agent-S-nnnn) or a planner, the authors whose threads
	// the orchestrator may answer; a thread that awaits the operator matches
	// awaits-orchestrator only then (ADR-0350).
	ByAgent bool
	// Thread is what awaits-delegate reads of a thread event's thread; nil
	// when it was not read, as for every role but the delegate.
	Thread *ThreadState
	// Item is the item an edited event is on, as read after the edit; nil
	// when it is not known.
	Item *workitem.Item
	// Edit is what an edited event changed, by whom, and when.
	Edit Edit
	// Replan is the project's planning.replan as set, empty for its
	// default.
	Replan string
	// Verdict is a verified event's verdict: passed, stopped, failed, or
	// interrupted.
	Verdict string
	// Recorded is whether a verified event's verdict was answered from the
	// verify record, no job having run.
	Recorded bool
	// InReview is whether a verified event's story is, when flai serve
	// looks, in a state of the workflow's waiting kind other than a
	// validating lane's, review on the baseline (ADR-0394 choice 4).
	InReview bool
}

// ThreadState is a thread as awaits-delegate judges it, with the settings it
// is judged under (ADR-0433 §2).
type ThreadState struct {
	// RecommendedBy is the author of the recommendation pending on it, empty
	// when none is.
	RecommendedBy string
	// PermissionPrompt is whether it asks to allow an agent's write.
	PermissionPrompt bool
	// WaiverAsk is whether it asks for a criterion's waiver.
	WaiverAsk bool
	// ByOrchestrator is whether the orchestrator opened it.
	ByOrchestrator bool
	// OrchestratorOn is whether the orchestrator's host action is on.
	OrchestratorOn bool
	// AnswerThreads is orchestration.permissions.answer_threads, one of
	// manifest.AnswerModes; empty is off.
	AnswerThreads string
	// Waited is how long its question has waited for the operator.
	Waited time.Duration
	// After is roles.delegate.after, how long the orchestrator has to answer
	// first; 0 is no wait.
	After time.Duration
	// NeedsCredential is whether its opener or the delegate marked it as
	// needing a credential, Left whether a leave of the delegate's stands on
	// it, and ActWaits whether the act of a decision on it waits for the
	// operator (ADR-0433 §§ 6, 7).
	NeedsCredential, Left, ActWaits bool
	// Overruled is the operator's overrule of the newest decision on it, nil
	// when that decision stands or there is none.
	Overruled *OverruleState
}

// OverruleState is an overrule of a decision of the delegate's as
// awaits-delegate judges it (ADR-0433 §§ 2, 9).
type OverruleState struct {
	// Ago is how long ago the operator wrote it.
	Ago time.Duration
	// Preference is whether they gave a standing preference with it, and
	// Recorded whether the record of preferences has an entry, struck or not,
	// that names the thread.
	Preference, Recorded bool
	// Cancelled is whether the item the thread is on is cancelled.
	Cancelled bool
}

// OverruleWithin is how old an overrule may be for the delegate still to work
// a preference out from it.
const OverruleWithin = 30 * 24 * time.Hour

// wantsPreference reports whether the delegate is to work a preference out
// from the overrule.
func (s *OverruleState) wantsPreference() bool {
	return s != nil && s.Ago <= OverruleWithin && !s.Preference && !s.Recorded && !s.Cancelled
}

// theOperators reports whether the thread is the operator's, whatever else is
// on it: it needs a credential, the delegate left it, or an act on it is
// theirs to carry out.
func (s ThreadState) theOperators() bool { return s.NeedsCredential || s.Left || s.ActWaits }

// orchestratorAnswers reports whether the orchestrator may answer threads:
// its host action is on, and answer_threads is recommend or autonomous.
func (s ThreadState) orchestratorAnswers() bool {
	return s.OrchestratorOn && (s.AnswerThreads == manifest.AnswerRecommend || s.AnswerThreads == manifest.AnswerAutonomous)
}

// DelegateDue reports whether the delegate is due on o's thread now, and,
// when it is not, how long until it is if nothing else changes: 0 for a
// thread that waiting alone does not make due (ADR-0433 §2). To decide, it is
// due only on a thread that awaits the operator and was read, and never on one that
// needs a credential, that the delegate left, or whose decision left the
// operator an act that waits for them: at once on one with
// another author's recommendation, a permission prompt, one that asks for a
// waiver, one the orchestrator opened, and any other while the orchestrator
// may not answer threads; else once After has passed. The delegate's own
// recommendation counts as none. It is also due at once, whomever the thread
// awaits and whatever else is on it, on one whose newest decision the operator
// overruled within OverruleWithin with no preference, while no entry of the
// record names the thread and its item is not cancelled: there it works a
// preference out and decides nothing. It does not look at o's event.
func DelegateDue(o Occurrence) (holds bool, in time.Duration) {
	if o.Thread != nil && o.Thread.Overruled.wantsPreference() {
		return true, 0
	}
	if o.Awaits != "operator" || o.Thread == nil || o.Thread.theOperators() {
		return false, 0
	}
	th := *o.Thread
	switch {
	case th.RecommendedBy != "" && th.RecommendedBy != Delegate,
		th.PermissionPrompt, th.WaiverAsk, th.ByOrchestrator,
		!th.orchestratorAnswers(),
		th.After <= 0, th.Waited >= th.After:
		return true, 0
	}
	return false, th.After - th.Waited
}

// Edit is an edit of an item, as stale-figures judges it (ADR-0084).
type Edit struct {
	// Changed are the fields the edit named, as an edit notice names them:
	// goal, criteria, touches, cost_of_delay, and the others.
	Changed []string
	// By is who edited.
	By string
	// At is when, a workitem.TimeFormat stamp.
	At string
	// Own is the name the edited story's own agent edits by, as
	// agent-S-0001, whose edit makes nothing due (I-0098); empty for none.
	Own string
}

// StaleFields are the fields whose edit makes a planned story's figures
// stale (ADR-0084), in the order StaleFigures names them; an edit of the
// cost of delay is judged apart.
var StaleFields = []string{"goal", "criteria", "touches"}

// CostOfDelayField is the field an edit of a story's cost of delay names.
const CostOfDelayField = "cost_of_delay"

// StaleFigures are the fields of the edit e that leave the forecast or the
// cost of delay value of story it stale, so that the planner is due for it
// again (ADR-0084, ADR-0250 §5): none for an item that is not a backlog or
// ready story on the board, for a planner's edit (planner-<item>), and for
// one by the story's own agent, e.Own. Each of goal, criteria, and touches
// that e changed, in that order, when the story's forecast or its cost of
// delay value is older than e; then cost_of_delay, when e changed it and its
// inputs are now newer than its value. A stamp that cannot be read is not
// older, and an edit whose stamp cannot be read makes nothing due.
func StaleFigures(it *workitem.Item, e Edit) []string {
	if it == nil || it.Archived || it.Type != workitem.Story || (it.Status != workitem.Backlog && it.Status != workitem.Ready) ||
		strings.HasPrefix(e.By, workitem.ActivityPlanner+"-") || (e.Own != "" && e.By == e.Own) {
		return nil
	}
	at, err := time.Parse(workitem.TimeFormat, e.At)
	if err != nil {
		return nil
	}
	var fields []string
	if older(forecastAt(it), at) || older(valueAt(it), at) {
		for _, f := range StaleFields {
			if slices.Contains(e.Changed, f) {
				fields = append(fields, f)
			}
		}
	}
	if slices.Contains(e.Changed, CostOfDelayField) && it.CostOfDelay.Stale() {
		fields = append(fields, CostOfDelayField)
	}
	return fields
}

// forecastAt is when a story's forecast was written, "" when it has none.
func forecastAt(it *workitem.Item) string {
	if it.Forecast.IsZero() {
		return ""
	}
	return it.Forecast.At
}

// valueAt is when a story's cost of delay value was set, "" when it has
// none.
func valueAt(it *workitem.Item) string {
	if it.CostOfDelay == nil || it.CostOfDelay.Value == nil {
		return ""
	}
	return it.CostOfDelay.At
}

// older reports whether the stamp is a time before t.
func older(stamp string, t time.Time) bool {
	at, err := time.Parse(workitem.TimeFormat, stamp)
	return err == nil && at.Before(t)
}

// ReplanAgent are the stories replan-agent starts the planner for after
// work ahead completes or the order changes, while planning.replan is
// agent: each story whose forecast delivery the replay moved, in moved's
// order, once each; none unless replan is agent (ADR-0084, ADR-0250 §5).
// The event's own item is not among them unless the replay moved it.
func ReplanAgent(replan string, moved []string) []string {
	if replan != manifest.ReplanAgent {
		return nil
	}
	return once(moved)
}

// EachReadyStory are the stories each-ready-story starts the planner for
// when its schedule comes round: the ready stories among items, in the pull
// order order gives them, then those it does not name by ID, once each;
// none when the ready column is empty (ADR-0250 §5).
func EachReadyStory(order []string, items []*workitem.Item) []string {
	return workitem.PullSequence(order, items, workitem.Ready)
}

// once is ids in order with each one's repeats left out.
func once(ids []string) []string {
	var out []string
	for _, id := range ids {
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

// matches are the trigger conditions whose match flai implements against an
// occurrence, by name; the event, or the schedule, is checked against the
// condition's Events, or its Schedule, beside it. to, whose match needs its
// argument, is Trigger.Holds's.
var matches = map[string]func(Occurrence) bool{
	"draft-changed":       func(o Occurrence) bool { return o.Draft },
	"awaits-orchestrator": func(o Occurrence) bool { return o.Awaits == "you" || o.Awaits == "operator" && o.ByAgent },
	"awaits-delegate":     func(o Occurrence) bool { holds, _ := DelegateDue(o); return holds },
	"stale-figures":       func(o Occurrence) bool { return len(StaleFigures(o.Item, o.Edit)) > 0 },
	"replan-agent":        func(o Occurrence) bool { return o.Replan == manifest.ReplanAgent },
	"each-ready-story":    func(Occurrence) bool { return true },
	"passed-in-review":    func(o Occurrence) bool { return o.Verdict == VerdictPassed && !o.Recorded && o.InReview },
}

// VerdictPassed is the verdict of a close-out or a rebase and resolve job
// that passed, as a verified event carries it.
const VerdictPassed = "passed"

// Matches reports whether the condition holds for the occurrence o: o is an
// event the condition qualifies, or a schedule for a condition that
// qualifies one, and the condition's match holds. implemented is false for a
// condition with no match against an occurrence: a call or files condition,
// and to, whose argument only Trigger.Holds sees. awaits-orchestrator reads
// the orchestrator as the reader, so a thread that awaits it ("you") holds,
// and one that awaits the operator holds only when its newest entry is by a
// story's agent or a planner, o.ByAgent (ADR-0350). awaits-delegate holds
// when DelegateDue says the delegate is due now. stale-figures holds when
// StaleFigures names a field of o.Edit on o.Item. replan-agent and
// each-ready-story say only whether the trigger applies, not on what: a run
// under replan-agent is on each story ReplanAgent gives, not the event's
// item, and one under each-ready-story on each story EachReadyStory gives.
func (c Cond) Matches(o Occurrence) (holds, implemented bool) {
	match, ok := matches[c.Name]
	if !ok {
		return false, false
	}
	if c.Schedule {
		return o.Event == "" && o.Schedule != "" && match(o), true
	}
	return slices.Contains(c.Events, o.Event) && match(o), true
}

// Holds reports whether the trigger entry t starts its role on the
// occurrence o: o is t's event, or t's schedule come round, and t's
// condition, when it has one, holds. {to: <state>} holds on an event the
// condition qualifies whose item moved to <state> (ADR-0304 §3); any other
// condition holds as its Matches says. implemented is false for a condition
// flai has no match for against an occurrence, or one it does not know.
func (t Trigger) Holds(o Occurrence) (holds, implemented bool) {
	var on bool
	switch t.Kind {
	case TriggerEvent:
		on = o.Event != "" && o.Event == t.Event
	case TriggerSchedule:
		on = o.Event == "" && o.Schedule != "" && o.Schedule == t.Schedule
	}
	if t.When == "" {
		return on, true
	}
	c, ok := Condition(t.When)
	if !ok {
		return false, false
	}
	if c.Name == CondTo {
		return on && slices.Contains(c.Events, o.Event) && o.To == t.To, true
	}
	held, implemented := c.Matches(o)
	return on && held, implemented
}

// QualifiesTrigger reports whether the condition may stand on the trigger
// entry t.
func (c Cond) QualifiesTrigger(t Trigger) bool {
	switch t.Kind {
	case TriggerEvent:
		return slices.Contains(c.Events, t.Event)
	case TriggerSchedule:
		return c.Schedule
	}
	return false
}

// Conditions are every condition a role file may name (ADR-0207 §5).
var Conditions = []Cond{
	{Name: "draft-only", Calls: []string{"item_new", "flai story new"}, Allows: "a story only as a draft (draft true, --draft); an epic or a task as asked"},
	{Name: CondTo, Calls: []string{"item_move", "flai move"}, Events: []string{"moved"}, Argument: "state", Allows: "on a trigger, only a move into the named state, any state the workflow has; on a call, a move into the named state and nowhere else, the workflow's initial state alone (ADR-0304)"},
	{Name: "ungated-edit", Calls: []string{"item_edit", "flai edit"}, Allows: "any edit that neither finalizes a draft (draft false, --no-draft) nor sets a cost of delay input"},
	{Name: "own-thread", Calls: []string{"thread_reply", "thread_resolve", "flai thread reply", "flai thread resolve"}, Allows: "on a thread the role opened, a follow-up, never a recommendation or a source, and resolving it"},
	{Name: "under-folder", Files: true, Allows: "an edit of a file under the folder, after .. and symbolic links are resolved, never of the folder itself"},
	{Name: "plan-epic", Calls: []string{"plan", "flai plan"}, Allows: "starting the planner on an epic", Permission: PlanBacklogEpics},
	{Name: "plan-story", Calls: []string{"plan", "flai plan"}, Allows: "starting the planner on a story", Permission: PlanBacklogStories},
	{Name: "cost-inputs", Calls: []string{"item_edit", "flai edit"}, Allows: "giving a story cost of delay inputs, or under set_cost_of_delay an epic or a story, and changing nothing else: no value, no clearing (ADR-0119, ADR-0224)", Permission: PlanBacklogStories, Also: []string{SetCostOfDelay}},
	{Name: "planner-thread", Calls: []string{"thread_reply", "thread_resolve", "flai thread reply", "flai thread resolve"}, Allows: "on a thread a story's planner opened, an answer, with or without a source, or a recommendation, and resolving it (ADR-0119)", Permission: PlanBacklogStories},
	{Name: "finalize-draft", Calls: []string{"item_edit", "flai edit"}, Allows: "finalizing a draft and changing nothing else", Permission: FinalizeDrafts},
	{Name: "to-ready", Calls: []string{"item_move", "flai move"}, Allows: "a move to ready and nowhere else", Permission: PromoteToReady},
	{Name: "by-policy", Calls: []string{"flai order"}, Allows: "flai order --by <policy> --apply, placing no story by hand", Permission: OrderReady},
	{Name: "answer-threads", Calls: []string{"thread_reply", "flai thread reply"}, Allows: "on a thread the role did not open, a recommendation while the setting is recommend, or an answer citing a source while it is autonomous; never resolving it (ADR-0090)", Permission: AnswerThreads},
	{Name: "accept-as-self", Calls: []string{"flai accept", "flai move"}, Allows: "accepting a story in review, or moving it to done, as the role itself (--by <name>), never with --batch (ADR-0093)", Permission: AcceptReviews},
	{Name: "enqueue-as-self", Calls: []string{"flai queue add"}, Allows: "enqueuing a story for the merge queue as the role itself (--by <name>)", Permission: AcceptReviews},
	{Name: CondUnderImportRoot, Calls: []string{GitClone, "flai import"}, Allows: "git clone into, or flai import of, a folder below one of the host's import folders, after .. and symbolic links are followed, the folder named by its full path (S-0973)", Permission: ImportProjects},
	{Name: CondPendingOnly, Calls: []string{"flai release"}, Allows: "flai release --pending, a command of its own with no flag but --dry-run, --json, and --require-pending, which the push host action still holds (S-0974)", Permission: PublishRepos},
	{Name: CondOutsideProject, Calls: []string{GitPush, GitRemoteAdd, GitAdd, GitCommit, GitTag, GitFetch, GitLsRemote, GitSwitch, GitCheckout, GitMerge, GitPull, NpmPublish, PnpmPublish, YarnPublish}, Allows: "git push, git remote add, git add, git commit, and git tag in a repository other than this project's, its main checkout and every story's worktree, named with git -C and its full path; never a push that forces or deletes a ref (S-0974), a commit that amends or skips a hook, or a tag moved or deleted (S-0976); there too git fetch, ls-remote, switch, checkout of a new or detached branch, and fast-forward merge and pull to bring the clone up to date, never forcing, pruning, discarding local changes, or resetting a branch (S-0981); and npm publish, pnpm publish, and yarn publish of the package in a folder outside them, named by its full path (S-0976)", Permission: PublishRepos, Also: []string{CommitRepos, PublishPackages}},
	{Name: CondUnderDocuments, Calls: []string{"flai doc save", "flai file save"}, Allows: "flai doc save or flai file save of one file under the design or docs folder on the main checkout, after .. and symbolic links are followed, never one under the design folder's workflows, and never with --story or --no-commit (S-1131)", Permission: EditDocuments},
	{Name: CondOnMain, Calls: []string{"flai adr new", "flai adr accept", "flai adr topics"}, Allows: "recording, accepting, or setting the topics of a decision on the main checkout, committed there with --autocommit, never with --commit, which writes in a story's worktree (S-1131)", Permission: EditDocuments},
	{Name: "stale-figures", Events: []string{"edited"}, Allows: "only an edit of a backlog or ready story's goal, criteria, or touches when its forecast or cost of delay value is older than the edit, or of its cost of delay's inputs after its value, by someone other than a planner or the story's own agent (ADR-0250 §5)"},
	{Name: "replan-agent", Events: []string{"accepted", "cancelled", "reordered"}, Allows: "only while planning.replan is agent, for each story whose delivery moved, in the order the replay moved them"},
	{Name: "each-ready-story", Schedule: true, Allows: "once for every ready story, in pull order"},
	{Name: "draft-changed", Events: []string{"edited"}, Allows: "only an edit of a story that is a draft after the edit"},
	{Name: "awaits-orchestrator", Events: []string{"thread"}, Allows: "only a thread that awaits the orchestrator, or the operator when its newest entry is by a story's agent or a planner (ADR-0181, ADR-0350)"},
	{Name: "awaits-delegate", Events: []string{"thread"}, Role: Delegate, Allows: "only a thread that awaits the operator: at once when it has another author's recommendation, is a permission prompt, asks for a waiver, was opened by the orchestrator, or the orchestrator may not answer threads, and else once roles.delegate.after has passed; never one that needs a credential, one the delegate left to the operator, save for a class since turned on, or one whose decided act waits for the operator; and, to work out a preference and decide nothing, a thread whose newest decision the operator overruled in the last 30 days with no preference, while no standing preference names the thread, a struck one included, and its item is not cancelled (ADR-0433)"},
	{Name: "passed-in-review", Events: []string{"verified"}, Allows: "only a job flai serve ran that passed, not a verdict answered from the verify record, on a story in a state of the workflow's waiting kind, other than a validating lane's, when flai serve looks (ADR-0329, ADR-0394)"},
}

// CondUnderImportRoot is the condition that holds a clone or an import to the
// folders flai serve import add names on the host (S-0973).
const CondUnderImportRoot = "under-import-root"

// CondPendingOnly is the condition that holds flai release to its --pending
// form, and CondOutsideProject the one that holds a push, or a remote's
// naming (S-0974), a commit, what it stages, a tag, and a package's publish
// (S-0976), and a fetch, a switch, and a fast-forward that bring a clone up
// to date (S-0981), to repositories other than this project's.
const (
	CondPendingOnly    = "pending-only"
	CondOutsideProject = "outside-project"
)

// CondUnderDocuments is the condition that holds a save to the documents
// under the design and docs folders, and CondOnMain the one that holds a
// decision's record to the main checkout (S-1131, ADR-0434).
const (
	CondUnderDocuments = "under-documents"
	CondOnMain         = "on-main"
)

// The git commands a role file may name: GitClone under CondUnderImportRoot
// in the permissions entry for ImportProjects (S-0973), and, under
// CondOutsideProject, GitPush and GitRemoteAdd in the one for PublishRepos
// (S-0974) and GitAdd, GitCommit, and GitTag (S-0976), and GitFetch,
// GitLsRemote, GitSwitch, GitCheckout, GitMerge, and GitPull (S-0981), in
// the one for CommitRepos. Every role has git's reads, and no setting allows
// another of its writes.
const (
	GitClone     = "git clone"
	GitPush      = "git push"
	GitRemoteAdd = "git remote add"
	GitAdd       = "git add"
	GitCommit    = "git commit"
	GitTag       = "git tag"
	GitFetch     = "git fetch"
	GitLsRemote  = "git ls-remote"
	GitSwitch    = "git switch"
	GitCheckout  = "git checkout"
	GitMerge     = "git merge"
	GitPull      = "git pull"
)

// GitGrants are the git commands a role file may name.
var GitGrants = []string{GitClone, GitPush, GitRemoteAdd, GitAdd, GitCommit, GitTag, GitFetch, GitLsRemote, GitSwitch, GitCheckout, GitMerge, GitPull}

// The package managers' commands a role file may name, each under
// CondOutsideProject in the permissions entry for PublishPackages (S-0976).
// A role file grants no other: npm version commits and tags by itself, and
// others take back a published version or change the operator's npm account.
const (
	NpmPublish  = "npm publish"
	PnpmPublish = "pnpm publish"
	YarnPublish = "yarn publish"
)

// PackagePublishes are the package managers' commands a role file may name.
var PackagePublishes = []string{NpmPublish, PnpmPublish, YarnPublish}

// CondTo is the condition that names the state a move goes to, written
// when: {to: <state>} (ADR-0304).
const CondTo = "to"

// Alias is a condition's old name, which a role file may still write, and
// the condition and argument flai reads it as (ADR-0304 §5).
type Alias struct {
	Cond string `json:"cond"`
	Arg  string `json:"arg"`
}

// String is what a role file writes instead: {to: review}.
func (a Alias) String() string { return whenText(a.Cond, a.Arg) }

// ConditionAliases are the old names a role file's when may still give, by
// name, read as the condition and argument each stands for when the file is
// parsed. They are not among Conditions, and no finding names them (ADR-0304
// §5).
var ConditionAliases = map[string]Alias{
	"to-review":  {Cond: CondTo, Arg: "review"},
	"to-backlog": {Cond: CondTo, Arg: "backlog"},
}

// whenText is a when as a role file writes it: the condition's name, or
// {<name>: <arg>} for one with an argument.
func whenText(name, arg string) string {
	if arg == "" {
		return name
	}
	return "{" + name + ": " + arg + "}"
}

// Condition returns the condition named name.
func Condition(name string) (Cond, bool) {
	i := slices.IndexFunc(Conditions, func(c Cond) bool { return c.Name == name })
	if i < 0 {
		return Cond{}, false
	}
	return Conditions[i], true
}

// ConditionNames are the names of every condition, in the table's order.
func ConditionNames() []string {
	out := make([]string, len(Conditions))
	for i, c := range Conditions {
		out[i] = c.Name
	}
	return out
}

// Gate is one way a call only the operator's settings allow is granted: the
// call, the permission whose setting allows it, and the condition it is
// named under, empty for the call named plainly (ADR-0207 §5).
type Gate struct {
	Call       string `json:"call"`
	Permission string `json:"permission"`
	Condition  string `json:"condition,omitempty"`
}

// Gated are the gated calls and how a role file grants each, the ADR's
// gated-calls table row by row (ADR-0207 §5).
var Gated = []Gate{
	{"plan", PlanBacklogEpics, "plan-epic"},
	{"flai plan", PlanBacklogEpics, "plan-epic"},
	{"plan", PlanBacklogStories, "plan-story"},
	{"flai plan", PlanBacklogStories, "plan-story"},
	{"item_edit", PlanBacklogStories, "cost-inputs"},
	{"flai edit", PlanBacklogStories, "cost-inputs"},
	{"item_edit", SetCostOfDelay, "cost-inputs"},
	{"flai edit", SetCostOfDelay, "cost-inputs"},
	{"item_edit", FinalizeDrafts, "finalize-draft"},
	{"flai edit", FinalizeDrafts, "finalize-draft"},
	{"item_new", FinalizeDrafts, ""},
	{"flai story new", FinalizeDrafts, ""},
	{"item_move", PromoteToReady, "to-ready"},
	{"flai move", PromoteToReady, "to-ready"},
	{"flai order", OrderReady, "by-policy"},
	{"thread_reply", AnswerThreads, "answer-threads"},
	{"flai thread reply", AnswerThreads, "answer-threads"},
	{"flai accept", AcceptReviews, "accept-as-self"},
	{"flai move", AcceptReviews, "accept-as-self"},
	{"queue_add", AcceptReviews, ""},
	{"accept", AcceptReviews, ""},
	{"resolve", AcceptReviews, ""},
	{"flai queue add", AcceptReviews, "enqueue-as-self"},
	{"release_publish", Publish, ""},
	{"subproject_edit", EditSubprojects, ""},
	{"flai subproject add", EditSubprojects, ""},
	{"flai subproject set", EditSubprojects, ""},
	{"flai subproject remove", EditSubprojects, ""},
	{"flai kluster up", UseKluster, ""},
	{"flai kluster down", UseKluster, ""},
	{"flai kluster env", UseKluster, ""},
	{"flai kluster exec", UseKluster, ""},
	{"flai kluster log", UseKluster, ""},
	{"flai kluster deploy", ManageDeployments, ""},
	{"flai kluster promote", ManageDeployments, ""},
	{"flai kluster teardown", ManageDeployments, ""},
	{"kluster_deploy", ManageDeployments, ""},
	{"kluster_checks", ManageDeployments, ""},
	{"kluster_teardown", ManageDeployments, ""},
	{GitClone, ImportProjects, CondUnderImportRoot},
	{"flai import", ImportProjects, CondUnderImportRoot},
	{"release_publish", PublishRepos, ""},
	{"flai release", PublishRepos, CondPendingOnly},
	{GitPush, PublishRepos, CondOutsideProject},
	{GitRemoteAdd, PublishRepos, CondOutsideProject},
	{GitAdd, CommitRepos, CondOutsideProject},
	{GitCommit, CommitRepos, CondOutsideProject},
	{GitTag, CommitRepos, CondOutsideProject},
	{GitFetch, CommitRepos, CondOutsideProject},
	{GitLsRemote, CommitRepos, CondOutsideProject},
	{GitSwitch, CommitRepos, CondOutsideProject},
	{GitCheckout, CommitRepos, CondOutsideProject},
	{GitMerge, CommitRepos, CondOutsideProject},
	{GitPull, CommitRepos, CondOutsideProject},
	{NpmPublish, PublishPackages, CondOutsideProject},
	{PnpmPublish, PublishPackages, CondOutsideProject},
	{YarnPublish, PublishPackages, CondOutsideProject},
	{"flai doc save", EditDocuments, CondUnderDocuments},
	{"flai file save", EditDocuments, CondUnderDocuments},
	{"flai adr new", EditDocuments, CondOnMain},
	{"flai adr accept", EditDocuments, CondOnMain},
	{"flai adr topics", EditDocuments, CondOnMain},
}

// PlainGated are the calls that, named plainly, would allow a gated call,
// so a role file names each plainly only inside a permission whose Gated row
// grants it plain; a thread reply is not among them, since a role replies on
// threads plainly (ADR-0207 §5).
var PlainGated = []string{
	"item_edit", "flai edit", "item_move", "flai move", "item_new", "flai story new",
	"plan", "flai plan", "flai order", "flai accept", "release_publish", "queue_add", "accept", "resolve", "flai queue add",
	"subproject_edit", "flai subproject add", "flai subproject set", "flai subproject remove",
	"flai kluster up", "flai kluster down", "flai kluster env", "flai kluster exec", "flai kluster log",
	"flai kluster deploy", "flai kluster promote", "flai kluster teardown",
	"kluster_deploy", "kluster_checks", "kluster_teardown",
	GitClone, "flai import", GitPush, GitRemoteAdd, GitAdd, GitCommit, GitTag,
	GitFetch, GitLsRemote, GitSwitch, GitCheckout, GitMerge, GitPull,
	NpmPublish, PnpmPublish, YarnPublish,
	"flai doc save", "flai file save", "flai adr new", "flai adr accept", "flai adr topics",
}

// AssistantGated are the PlainGated calls that only the assistant's file
// names under their permission: no setting gates them for another role, whose
// file may name each plainly, as it could before the permission was there
// (S-1131, ADR-0434).
var AssistantGated = []string{"flai doc save", "flai file save", "flai adr new", "flai adr accept", "flai adr topics"}

// GrantsPlain reports whether a role file may name call plainly inside a
// permission entry for p: call is not plain-gated, or a Gated row grants it
// plain under p.
func GrantsPlain(call, p string) bool {
	if !slices.Contains(PlainGated, call) {
		return true
	}
	return slices.Contains(Gated, Gate{Call: call, Permission: p})
}

// Forbidden is a call, or a form of one, that no setting allows (ADR-0207
// §5).
type Forbidden struct {
	// Call is the call as a role file writes it: an MCP tool, a flai command
	// path, a git command, or a package manager's.
	Call string `json:"call"`
	// Form is the form of the call no setting allows; empty for every form.
	Form string `json:"form,omitempty"`
	// Unless are the conditions that hold the call clear of Form.
	Unless []string `json:"unless,omitempty"`
	// Only is the one role whose file may name the call; empty when none may.
	Only string `json:"only,omitempty"`
	// StoryAgent marks a story's agent's call, forbidden only while the
	// role's works_story is false.
	StoryAgent bool `json:"story_agent,omitempty"`
}

// Never are the calls no setting allows, and a role file that names them
// anywhere is roles.grant (ADR-0207 §5). The command forms of a story's
// agent's calls stand beside its MCP tools.
var Never = []Forbidden{
	{Call: "flai release", Form: "any form but --evaluate", Unless: []string{CondPendingOnly}},
	{Call: "flai push"},
	{Call: GitPush, Form: "in this project, or one that forces or deletes a ref", Unless: []string{CondOutsideProject}},
	{Call: GitAdd, Form: "in this project", Unless: []string{CondOutsideProject}},
	{Call: GitCommit, Form: "in this project, or one that amends a commit or skips a hook", Unless: []string{CondOutsideProject}},
	{Call: GitTag, Form: "in this project, or one that moves or deletes a tag", Unless: []string{CondOutsideProject}},
	{Call: GitFetch, Form: "in this project, or one that forces or prunes", Unless: []string{CondOutsideProject}},
	{Call: GitLsRemote, Form: "in this project", Unless: []string{CondOutsideProject}},
	{Call: GitSwitch, Form: "in this project, or one that discards local changes or resets a branch", Unless: []string{CondOutsideProject}},
	{Call: GitCheckout, Form: "in this project, or one that discards local changes, resets a branch, or checks out paths", Unless: []string{CondOutsideProject}},
	{Call: GitMerge, Form: "in this project, or one that is not a fast-forward", Unless: []string{CondOutsideProject}},
	{Call: GitPull, Form: "in this project, or one that forces, prunes, or is not a fast-forward", Unless: []string{CondOutsideProject}},
	{Call: NpmPublish, Form: "in this project", Unless: []string{CondOutsideProject}},
	{Call: PnpmPublish, Form: "in this project", Unless: []string{CondOutsideProject}},
	{Call: YarnPublish, Form: "in this project", Unless: []string{CondOutsideProject}},
	{Call: "flai accept", Form: "--batch", Unless: []string{"accept-as-self"}},
	{Call: "flai queue remove"},
	{Call: "flai queue hold"},
	{Call: "flai queue resume"},
	{Call: "flai order", Form: "placing a story by hand", Unless: []string{"by-policy"}},
	{Call: "flai thread confirm"},
	{Call: "flai thread overrule"},
	{Call: "thread_decide", Only: Delegate},
	{Call: "flai thread decide", Only: Delegate},
	{Call: "flai preference add", Only: Delegate},
	{Call: "flai preference strike"},
	{Call: "item_move", Form: "to done", Unless: []string{CondTo, "to-ready"}},
	{Call: "shared_paths_edit"},
	{Call: "flai shared add"},
	{Call: "flai shared remove"},
	{Call: "flai forge push"},
	{Call: "story_start", StoryAgent: true},
	{Call: "task_done", StoryAgent: true},
	{Call: "criteria_tick", StoryAgent: true},
	{Call: "stream_state", StoryAgent: true},
	{Call: "message_get", StoryAgent: true},
	{Call: "message_send", StoryAgent: true},
	{Call: "message_reply", StoryAgent: true},
	{Call: "message_escalate", StoryAgent: true},
	{Call: "message_share", StoryAgent: true},
	{Call: "flai story start", StoryAgent: true},
	{Call: "flai task done", StoryAgent: true},
	{Call: "flai criteria tick", StoryAgent: true},
	{Call: "flai criteria untick", StoryAgent: true},
	{Call: "flai stream answer", StoryAgent: true},
	{Call: "flai stream log", StoryAgent: true},
	{Call: "flai stream open", StoryAgent: true},
	{Call: "flai stream state", StoryAgent: true},
	{Call: "flai stream sync", StoryAgent: true},
	{Call: "flai message escalate", StoryAgent: true},
	{Call: "flai message reply", StoryAgent: true},
	{Call: "flai message send", StoryAgent: true},
	{Call: "flai message share", StoryAgent: true},
	{Call: "item_move", Form: "to in-progress or review", Unless: []string{CondTo, "to-ready"}, StoryAgent: true},
	{Call: "flai move", Form: "to in-progress or review", Unless: []string{CondTo, "to-ready", "accept-as-self"}, StoryAgent: true},
}

// covers reports whether a call entry naming call reaches target: the same
// call, or a flai <command> * entry and the command itself or one of its
// subcommands.
func covers(call, target string) bool {
	if call == target {
		return true
	}
	prefix, ok := strings.CutSuffix(call, " *")
	return ok && (target == prefix || strings.HasPrefix(target, prefix+" "))
}

// Forbids returns the never-granted entry a call entry naming call under
// condition when (empty for plain) reaches in r's file, as its name and its
// works_story allow.
func Forbids(call, when string, r Role) (Forbidden, bool) {
	for _, f := range Never {
		if !covers(call, f.Call) || (f.StoryAgent && r.WorksStory) || (f.Only != "" && f.Only == r.Name) || (when != "" && slices.Contains(f.Unless, when)) {
			continue
		}
		return f, true
	}
	return Forbidden{}, false
}
