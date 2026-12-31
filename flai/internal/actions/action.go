// Package actions makes the steps flai tells the operator to take as data: a
// host API write method, its parameters, a label, and how the dashboard
// follows its run (ADR-0402). flai writes an action beside a message's words,
// on a thread entry it writes or on a refusal, and the dashboard draws it as a
// button that runs the method.
//
// An action never names the host action its method needs: the host API adds
// it, read from the method's spec, when it serves the action (ADR-0402 § 1).
package actions

import (
	"fmt"
	"slices"
	"strings"
)

// The follow kinds of ADR-0402 § 5: each names the read and the event the
// dashboard uses to follow a run of the action's method.
const (
	// FollowAnswer follows a write that ends with its answer.
	FollowAnswer = "answer"
	// FollowRun follows a write with no status of its own through run.status.
	FollowRun = "run"
	// FollowResolve follows a rebase and resolve job through resolve.status.
	FollowResolve = "resolve"
	// FollowKluster follows a kluster job through kluster.deployments.
	FollowKluster = "kluster"
	// FollowChecks follows a checks run through checks.status.
	FollowChecks = "checks"
	// FollowImage follows an image job through images.get.
	FollowImage = "image"
	// FollowAgent follows an agent's run through agent.status.
	FollowAgent = "agent"
	// FollowCloseOut follows a close-out job through verify.status.
	FollowCloseOut = "close-out"
	// FollowUpgrade follows a host or dashboard upgrade through host.versions.
	FollowUpgrade = "upgrade"
	// FollowTemplateUpgrade follows a template upgrade through upgrade.status.
	FollowTemplateUpgrade = "template-upgrade"
	// FollowQueue follows the merge queue's batch through board.get.
	FollowQueue = "queue"
	// FollowLane follows a story in the validating lane through board.get.
	FollowLane = "lane"
)

// FollowKinds lists every follow kind, in ADR-0402 § 5's order.
var FollowKinds = []string{
	FollowAnswer, FollowRun, FollowResolve, FollowKluster, FollowChecks, FollowImage,
	FollowAgent, FollowCloseOut, FollowUpgrade, FollowTemplateUpgrade, FollowQueue, FollowLane,
}

// Action is one step for the operator: a host API write method, its params
// without project and request_id, which the dashboard adds, the button's
// label, how its run is followed, and, for a step hard to reverse, the
// question the dashboard asks first.
type Action struct {
	Method  string         `json:"method"`
	Params  map[string]any `json:"params"`
	Label   string         `json:"label"`
	Follow  Follow         `json:"follow"`
	Confirm string         `json:"confirm,omitempty"`
}

// Follow is how the dashboard follows an action's run: its kind, one of
// FollowKinds, and the keys that kind names to find the run.
type Follow struct {
	Kind  string `json:"kind"`
	Story string `json:"story,omitempty"`
}

// examples are the actions example was given, in no order that matters.
var examples []Action

// example gives a, one action of the constructor it stands beside, to
// Examples. Each constructor calls it once, in an init of its own, so that a
// new constructor changes no line another story's is on (ADR-0422).
func example(a Action) { examples = append(examples, a) }

// Examples gives one action of each constructor, for the host API's test that
// every method an action names is a write the dashboard may call. An action
// only a refusal carries is in RefusalExamples instead. No constructor makes
// assistant.send: its message is the operator's own words, which no button can
// supply, so flai writes no action for it.
func Examples() []Action { return slices.Clone(examples) }

// RebaseAndResolve is the operator's Rebase and resolve of story: accept.resolve
// asks flai serve for the job that rebases the story's branch over main and
// closes it out again, followed by resolve.status (ADR-0313).
func RebaseAndResolve(story string) Action {
	return Action{
		Method: "accept.resolve",
		Params: map[string]any{"id": story},
		Label:  "Rebase and resolve",
		Follow: Follow{Kind: FollowResolve, Story: story},
	}
}

func init() { example(RebaseAndResolve("S-0001")) }

// Deploy is the operator's deploy of story into its namespace: kluster.deploy,
// followed by the deploy indicator of ADR-0357.
func Deploy(story string) Action {
	return Action{
		Method: "kluster.deploy",
		Params: map[string]any{"story": story},
		Label:  "Deploy " + story,
		Follow: Follow{Kind: FollowKluster, Story: story},
	}
}

func init() { example(Deploy("S-0001")) }

// RunChecks is the operator's run of the project's checks for story:
// checks.run, followed by the checks indicator of ADR-0357.
func RunChecks(story string) Action {
	return Action{
		Method: "checks.run",
		Params: map[string]any{"id": story},
		Label:  "Run the checks",
		Follow: Follow{Kind: FollowChecks, Story: story},
	}
}

func init() { example(RunChecks("S-0001")) }

// StartCluster is the operator's start of the project's cluster: kluster.up,
// followed on Ops › Deployments.
func StartCluster() Action {
	return Action{
		Method: "kluster.up",
		Params: map[string]any{},
		Label:  "Start the cluster",
		Follow: Follow{Kind: FollowKluster},
	}
}

func init() { example(StartCluster()) }

// TearDown is the operator's teardown of story's namespace: kluster.teardown,
// asked first since the namespace's deployment goes with it.
func TearDown(story string) Action {
	return Action{
		Method:  "kluster.teardown",
		Params:  map[string]any{"story": story},
		Label:   "Tear down " + story + "'s namespace",
		Follow:  Follow{Kind: FollowKluster, Story: story},
		Confirm: "Tear down " + story + "'s namespace and the deployment in it?",
	}
}

func init() { example(TearDown("S-0001")) }

// Promote is the operator's deploy of main's head into the default namespace:
// kluster.promote, asked first since it replaces what runs there.
func Promote() Action {
	return Action{
		Method:  "kluster.promote",
		Params:  map[string]any{},
		Label:   "Promote main",
		Follow:  Follow{Kind: FollowKluster},
		Confirm: "Deploy main's head into the default namespace, replacing what runs there?",
	}
}

func init() { example(Promote()) }

// RunTier is the operator's run of the test tier named tier in the main
// checkout: test.run, followed through run.status (ADR-0391 § 6).
func RunTier(tier string) Action {
	return Action{
		Method: "test.run",
		Params: map[string]any{"tier": tier},
		Label:  "Run the tier",
		Follow: Follow{Kind: FollowRun},
	}
}

func init() { example(RunTier("gateway")) }

// MakeImages is the operator's new image job for the project's agent images:
// images.ensure, followed by the image job on Ops › Images.
func MakeImages() Action {
	return Action{
		Method: "images.ensure",
		Params: map[string]any{},
		Label:  "Make the image",
		Follow: Follow{Kind: FollowImage},
	}
}

func init() { example(MakeImages()) }

// UpgradeFlai is the operator's upgrade of flai on the host to the release
// version, a bare X.Y.Z, a leading v dropped: host.upgrade, asked first since
// the host restarts, and followed on the Host page until it is back.
func UpgradeFlai(version string) Action {
	version = strings.TrimPrefix(version, "v")
	return Action{
		Method:  "host.upgrade",
		Params:  map[string]any{"version": version},
		Label:   "Upgrade flai",
		Follow:  Follow{Kind: FollowUpgrade},
		Confirm: "Upgrade flai on the host to " + version + "? flai restarts, and the dashboard reconnects once it is back.",
	}
}

func init() { example(UpgradeFlai("1.2.3")) }

// TurnOn is the operator's turning on of hostAction for the project:
// settings.action. Callers never pass settings, auto-approve, auto-upgrade, or
// auto-publish, which are turned on in a shell alone (ADR-0402 § 4); the
// constructor refuses nothing, and settings.action refuses them when run.
func TurnOn(hostAction string) Action {
	return Action{
		Method: "settings.action",
		Params: map[string]any{"action": hostAction, "on": true},
		Label:  "Turn on " + hostAction,
		Follow: Follow{Kind: FollowAnswer},
	}
}

func init() { example(TurnOn("checks")) }

// ClearHold is the operator's clear of the budget or login hold on provider,
// the key flai serve budget lists, such as claude-code meclod, so that the
// next start on it goes: budget.clear, which ends with its answer.
func ClearHold(provider string) Action {
	return Action{
		Method: "budget.clear",
		Params: map[string]any{"provider": provider},
		Label:  "Clear the hold",
		Follow: Follow{Kind: FollowAnswer},
	}
}

func init() { example(ClearHold("claude-code meclod")) }

// ResumeQueue is the operator's resumption of the held merge queue:
// queue.hold with held false, followed by the merge queue on the board, where,
// with no story, the write's answer is the outcome.
func ResumeQueue() Action {
	return Action{
		Method: "queue.hold",
		Params: map[string]any{"held": false},
		Label:  "Resume the queue",
		Follow: Follow{Kind: FollowQueue},
	}
}

func init() { example(ResumeQueue()) }

// Enqueue is the operator's enqueuing of story in the merge queue: queue.add,
// followed by the story's turn in the merge queue on the board.
func Enqueue(story string) Action {
	return Action{
		Method: "queue.add",
		Params: map[string]any{"id": story},
		Label:  "Enqueue " + story,
		Follow: Follow{Kind: FollowQueue, Story: story},
	}
}

func init() { example(Enqueue("S-0001")) }

// Publish is the operator's release of everything accepted and unreleased:
// publish.run, asked first since it tags and pushes to the remote, followed
// through run.status.
func Publish() Action {
	return Action{
		Method:  "publish.run",
		Params:  map[string]any{},
		Label:   "Publish",
		Follow:  Follow{Kind: FollowRun},
		Confirm: "Publish everything accepted and not yet released? flai tags the release and pushes it to the remote.",
	}
}

func init() { example(Publish()) }

// TakeRemoteLabel is TakeRemote's label, which the words beside it name the
// button by (ADR-0402 § 3).
const TakeRemoteLabel = "Take the remote's commits"

// TakeRemote is the operator's taking of what the remote has and this clone
// lacks, commits and release tags, which stops a publish: main.update, asked
// first since it changes the main checkout, and followed through run.status.
func TakeRemote() Action {
	return Action{
		Method:  "main.update",
		Params:  map[string]any{},
		Label:   TakeRemoteLabel,
		Follow:  Follow{Kind: FollowRun},
		Confirm: "Take the remote's commits and release tags into main? flai merges them, and changes nothing when they conflict or would overwrite uncommitted files.",
	}
}

func init() { example(TakeRemote()) }

// Accept is the operator's acceptance of story: accept.run, asked first since
// acceptance merges the story into main and archives it, followed through
// run.status.
func Accept(story string) Action {
	return Action{
		Method:  "accept.run",
		Params:  map[string]any{"id": story},
		Label:   "Accept",
		Follow:  Follow{Kind: FollowRun},
		Confirm: "Accept " + story + "? Its work merges into main and the story is archived.",
	}
}

func init() { example(Accept("S-0001")) }

// StartStory is the operator's start of the ready story: story.start, followed
// through the story's agent.
func StartStory(story string) Action {
	return Action{
		Method: "story.start",
		Params: map[string]any{"story": story},
		Label:  "Start the story",
		Follow: Follow{Kind: FollowAgent, Story: story},
	}
}

func init() { example(StartStory("S-0001")) }

// CloseOut is the operator's new close-out of story in its worktree:
// verify.run, followed through verify.status on the review page.
func CloseOut(story string) Action {
	return Action{
		Method: "verify.run",
		Params: map[string]any{"id": story},
		Label:  "Close out again",
		Follow: Follow{Kind: FollowCloseOut, Story: story},
	}
}

func init() { example(CloseOut("S-0001")) }

// OpenNarrative is the operator's opening, or reopening, of story's narrative
// and worktree, as flai stream open does: stream.open, which ends with its
// answer, so its follow names no story, as no answer's does.
func OpenNarrative(story string) Action {
	return Action{
		Method: "stream.open",
		Params: map[string]any{"id": story},
		Label:  "Open the narrative",
		Follow: Follow{Kind: FollowAnswer},
	}
}

func init() { example(OpenNarrative("S-0001")) }

// StartTemplateUpgrade is the operator's opening of a template upgrade
// session at the version flai upgrade would apply: upgrade.start, followed on
// the Template upgrade page.
func StartTemplateUpgrade() Action {
	return Action{
		Method: "upgrade.start",
		Params: map[string]any{},
		Label:  "Start the template upgrade",
		Follow: Follow{Kind: FollowTemplateUpgrade},
	}
}

func init() { example(StartTemplateUpgrade()) }

// StartMCP is the operator's start of the project's MCP server on the host:
// host.process with process mcp and action start, followed through run.status.
func StartMCP() Action {
	return Action{
		Method: "host.process",
		Params: map[string]any{"process": "mcp", "action": "start"},
		Label:  "Start the MCP server",
		Follow: Follow{Kind: FollowRun},
	}
}

func init() { example(StartMCP()) }

// Curate is the operator's run of the curator from its last run: curate.run,
// followed through agent.status on the curator's page.
func Curate() Action {
	return Action{
		Method: "curate.run",
		Params: map[string]any{},
		Label:  "Curate now",
		Follow: Follow{Kind: FollowAgent},
	}
}

func init() { example(Curate()) }

// Plan is the operator's run of the planner for the epic or story item:
// plan.run, followed through agent.status on the item's page.
func Plan(item string) Action {
	return Action{
		Method: "plan.run",
		Params: map[string]any{"id": item},
		Label:  "Plan " + item,
		Follow: Follow{Kind: FollowAgent},
	}
}

func init() { example(Plan("E-0001")) }

// Analyze is the operator's run of the analyzer on focus, or on every focus
// when focus is empty: analyze.run, followed through agent.status on the
// analyzer's page.
func Analyze(focus string) Action {
	params := map[string]any{}
	if focus != "" {
		params["focus"] = focus
	}
	return Action{
		Method: "analyze.run",
		Params: params,
		Label:  "Analyze now",
		Follow: Follow{Kind: FollowAgent},
	}
}

func init() { example(Analyze("risk")) }

// StartOrchestrator is the operator's start of the orchestrator, its hold
// lifted: orchestrate.start, followed through agent.status on its page.
func StartOrchestrator() Action {
	return Action{
		Method: "orchestrate.start",
		Params: map[string]any{},
		Label:  "Start the orchestrator",
		Follow: Follow{Kind: FollowAgent},
	}
}

func init() { example(StartOrchestrator()) }

// ChecksMove is the operator's move of the host-wide checks list into the own
// checks of the project whose main checkout is root: settings.checks_move,
// whose answer is the outcome. The list goes as JSON gives it back, []any.
func ChecksMove(root string) Action {
	return Action{
		Method: "settings.checks_move",
		Params: map[string]any{"to": []any{root}},
		Label:  "Move the checks",
		Follow: Follow{Kind: FollowAnswer},
	}
}

func init() { example(ChecksMove("/home/me/git/blog")) }

// ChecksClear is the operator's removal of the host-wide checks list:
// settings.checks_clear, asked first since the list goes for good.
func ChecksClear() Action {
	return Action{
		Method:  "settings.checks_clear",
		Params:  map[string]any{},
		Label:   "Clear the checks",
		Follow:  Follow{Kind: FollowAnswer},
		Confirm: "Clear the host-wide checks? The list and its timeout are removed for good and moved into no project.",
	}
}

func init() { example(ChecksClear()) }

// PushStory is the operator's push of story's branch to origin, its pull
// request opened or updated: forge.push, followed through run.status.
func PushStory(story string) Action {
	return Action{
		Method: "forge.push",
		Params: map[string]any{"id": story},
		Label:  "Push to the forge",
		Follow: Follow{Kind: FollowRun},
	}
}

func init() { example(PushStory("S-0001")) }

// The kinds of hold whose changes SetChangesAside sets aside, which name the
// stash main.stash makes for them.
const (
	// HoldDirtyMain is the hold of a landing or an acceptance whose story's
	// change would overwrite files the main checkout has not committed
	// (ADR-0178, ADR-0248).
	HoldDirtyMain = "dirty_main"
	// HoldPreflight is the landing's preflight hold on the main checkout's
	// uncommitted files a landing would fail on (ADR-0234).
	HoldPreflight = "preflight"
	// HoldMainUpdate is main.update's hold on uncommitted files that taking
	// the remote's commits would overwrite (S-1096).
	HoldMainUpdate = "main_update"
	// HoldMainSwitch is main.switch's hold on uncommitted files that going
	// back on main would overwrite (S-1096).
	HoldMainSwitch = "main_switch"
)

// SetChangesAsideLabel is SetChangesAside's label, which the words beside it
// name the button by (ADR-0402 § 3).
const SetChangesAsideLabel = "Set the changes aside"

// SetChangesAside is the operator's setting aside of paths, uncommitted files
// of the main checkout that the hold of kind hold names, in a stash named for
// the hold and for story, when the hold is a story's: main.stash, asked first
// since it changes the operator's own work, and followed through run.status.
// The stash is never dropped: the changes stay in it until the operator
// restores them. The paths go as JSON gives them back, []any.
func SetChangesAside(hold, story string, paths []string) Action {
	list := make([]any, len(paths))
	for i, p := range paths {
		list[i] = p
	}
	params := map[string]any{"paths": list, "hold": hold}
	if story != "" {
		params["story"] = story
	}
	return Action{
		Method:  "main.stash",
		Params:  params,
		Label:   SetChangesAsideLabel,
		Follow:  Follow{Kind: FollowRun},
		Confirm: "Set aside the main checkout's uncommitted changes to " + strings.Join(paths, ", ") + " in a stash named for this hold? They stay in the stash until you restore them.",
	}
}

// The example names no story: main.stash only checks a story it is given, so
// the host API's test, which renames each param in turn to see the method read
// it, could not tell an optional story read from one ignored.
func init() { example(SetChangesAside(HoldDirtyMain, "", []string{"cli/feature.go"})) }

// MainCheckoutPage is the dashboard's page of how git stands in the main
// checkout, as words name it.
const MainCheckoutPage = "Ops › Main checkout"

// RestoreStashLabel is RestoreStash's label, which the words beside it name
// the button by (ADR-0402 § 3).
const RestoreStashLabel = "Restore the changes"

// RestoreStash is the operator's restoring into the main checkout of the stash
// of name name that main.stash made at commit: main.restore, asked first since
// it changes the operator's working files, and followed through run.status.
func RestoreStash(name, commit string) Action {
	return Action{
		Method:  "main.restore",
		Params:  map[string]any{"commit": commit},
		Label:   RestoreStashLabel,
		Follow:  Follow{Kind: FollowRun},
		Confirm: "Restore the changes of the stash " + name + " into the main checkout? The stash is kept, and nothing is changed when they conflict with what is there.",
	}
}

func init() { example(RestoreStash("flai: dirty_main hold at 2026-12-25T00:20:00Z", "0a1b2c3d")) }

// What becomes of the commits main lacks when the main checkout goes back on
// main, as BackOnMain and main.switch name it.
const (
	TakeCommits  = "take"
	LeaveCommits = "leave"
)

// BackOnMain is the operator's putting of a main checkout left on branch, ""
// for none, back on main: main.switch, asked first since it changes the main
// checkout, and followed through run.status. commits is what becomes of the
// count commits there that main lacks, TakeCommits or LeaveCommits, "" when
// there are none, and wip says that one of them changes the board's files.
func BackOnMain(commits, branch, main string, count int, wip bool) Action {
	held := fmt.Sprintf("the %d commits", count)
	if count == 1 {
		held = "the commit"
	}
	at, kept, stay, leave := "on "+branch, "The branch is kept, and so are uncommitted files.", "They stay on the branch", "Leave them on the branch"
	if branch == "" {
		held += " checked out on no branch"
		at, kept, stay, leave = "on no branch", "Uncommitted files are kept.", "A branch or a tag holds them", "Leave them where they are"
	} else {
		held += " of " + branch
	}
	a := Action{Method: "main.switch", Params: map[string]any{}, Follow: Follow{Kind: FollowRun}}
	if commits != "" {
		a.Params["commits"] = commits
	}
	switch commits {
	case TakeCommits:
		a.Label = "Take them to main"
		a.Confirm = "Bring " + main + " to " + held + " that it lacks, and put the main checkout on " + main + "? " + kept
	case LeaveCommits:
		a.Label = leave
		a.Confirm = "Put the main checkout on " + main + " without " + held + " that it lacks? " + stay + ", and uncommitted files are kept."
		if wip {
			a.Confirm += " They change files under wip, so the board goes back to what " + main + " holds."
		}
	default:
		a.Label = "Go back on main"
		a.Confirm = "Put the main checkout, " + at + ", back on " + main + "? " + main + " has all its commits, and uncommitted files are kept."
	}
	return a
}

func init() { example(BackOnMain(LeaveCommits, "template-upgrade", "main", 2, true)) }

// DeleteOriginBranchLabel is DeleteOriginBranch's label, which the words
// beside it name the button by (ADR-0402 § 3).
const DeleteOriginBranchLabel = "Delete the branch on origin"

// DeleteOriginBranch is the operator's deletion of story's branch from origin,
// where it was shown at commit: forge.branch_delete, asked first since the
// branch's commits may be nowhere else, and followed through run.status.
func DeleteOriginBranch(story, commit string) Action {
	return Action{
		Method:  "forge.branch_delete",
		Params:  map[string]any{"id": story, "commit": commit},
		Label:   DeleteOriginBranchLabel,
		Follow:  Follow{Kind: FollowRun},
		Confirm: "Delete story/" + story + " on origin, at the commit " + commit + "? Commits that no other branch has go with it. A branch that someone pushed to since is kept.",
	}
}

func init() { example(DeleteOriginBranch("S-0001", strings.Repeat("0a1b", 10))) }
