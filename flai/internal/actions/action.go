// Package actions makes the steps flai tells the operator to take as data: a
// host API write method, its parameters, a label, and how the dashboard
// follows its run (ADR-0402). flai writes an action beside a message's words,
// on a thread entry it writes or on a refusal, and the dashboard draws it as a
// button that runs the method.
//
// An action never names the host action its method needs: the host API adds
// it, read from the method's spec, when it serves the action (ADR-0402 § 1).
package actions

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

// Examples gives one action of each constructor, for the host API's test that
// every method an action names is a write the dashboard may call.
func Examples() []Action {
	return []Action{RebaseAndResolve("S-0001")}
}
