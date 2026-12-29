package actions

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// MoveIntoLane is the operator's move of story into the validating lane's
// state by hand, as when the lane's pull is held: item.move, followed by the
// story in the lane on the board (ADR-0394).
func MoveIntoLane(story, state string) Action {
	return Action{
		Method: "item.move",
		Params: map[string]any{"id": story, "to": state},
		Label:  "Move into " + state,
		Follow: Follow{Kind: FollowLane, Story: story},
	}
}

// TickCriteria is the operator's ticking of item's acceptance criteria ns,
// its file's content hash as item.show gives it, so that a change made
// meanwhile is a conflict: item.criteria, asked first since a tick says the
// work meets each criterion, and followed by its answer.
func TickCriteria(item, hash string, ns []int) Action {
	what := criteriaWords(ns)
	return Action{
		Method:  "item.criteria",
		Params:  map[string]any{"id": item, "hash": hash, "tick": slices.Clone(ns)},
		Label:   "Tick " + what,
		Follow:  Follow{Kind: FollowAnswer},
		Confirm: fmt.Sprintf("Tick acceptance %s of %s? Tick only what its work meets.", what, item),
	}
}

// WaiveCriteria is the operator's waiving of item's acceptance criteria ns
// with the reason given, one line, and its file's content hash as TickCriteria
// takes it: what a thread that asks for the waiver leaves them (ADR-0408).
// item.criteria, asked first since a waived criterion goes to review unmet,
// and followed by its answer.
func WaiveCriteria(item, hash string, ns []int, reason string) Action {
	what := criteriaWords(ns)
	return Action{
		Method:  "item.criteria",
		Params:  map[string]any{"id": item, "hash": hash, "waive": slices.Clone(ns), "reason": reason},
		Label:   "Waive " + what,
		Follow:  Follow{Kind: FollowAnswer},
		Confirm: fmt.Sprintf("Waive acceptance %s of %s? The story then goes to review, and can be accepted, without it met.", what, item),
	}
}

// criteriaWords is "criterion 2", or "criteria 2, 3".
func criteriaWords(ns []int) string {
	words := make([]string, len(ns))
	for i, n := range ns {
		words[i] = strconv.Itoa(n)
	}
	if len(ns) == 1 {
		return "criterion " + words[0]
	}
	return "criteria " + strings.Join(words, ", ")
}

// Union is the actions of lists in order, each once: a later action with the
// same method and params as an earlier one is left out.
func Union(lists ...[]Action) []Action {
	var out []Action
	seen := map[string]bool{}
	for _, list := range lists {
		for _, a := range list {
			key := a.Method + " " + fmt.Sprint(a.Params)
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, a)
		}
	}
	return out
}

// refusalError is an error with the actions it names for the operator.
type refusalError struct {
	err  error
	acts []Action
}

func (e *refusalError) Error() string { return e.err.Error() }

// Unwrap is the error the actions were added to.
func (e *refusalError) Unwrap() error { return e.err }

// Actions are the steps the error names for the operator.
func (e *refusalError) Actions() []Action { return e.acts }

// WithActions is err carrying acts, its words unchanged, which flai's fatal
// event names beside them (ADR-0402 § 2): nil for a nil err, and err itself
// for no acts.
func WithActions(err error, acts ...Action) error {
	if err == nil || len(acts) == 0 {
		return err
	}
	return &refusalError{err: err, acts: acts}
}

// ShellGuide is the section of the operators guide that lists each step kept
// to a shell on the host and why it stays there (ADR-0385).
const ShellGuide = "docs/operators/index.md#what-you-still-do-in-a-shell"

// ShellStep is a step the operator can take only in a shell on the host, so
// that no action carries it: the guide's reason, word for word, and the
// guide's section. The zero ShellStep is none.
type ShellStep struct {
	Reason string
	Guide  string
}

// The steps kept to a shell that flai's errors name. A test in hostapi holds
// each reason to the guide.
var (
	// ShellAutoApprove is turning the auto-approve host action on.
	ShellAutoApprove = ShellStep{Reason: "With it on, an agent can change its own settings and hooks unattended", Guide: ShellGuide}
	// ShellKey is putting a provider's key in flai serve's environment.
	ShellKey = ShellStep{Reason: "flai keeps the name of the variable and never the key", Guide: ShellGuide}
)

// shellStepError is an error with the step kept to a shell that resolves it.
type shellStepError struct {
	err  error
	step ShellStep
}

func (e *shellStepError) Error() string { return e.err.Error() }

// Unwrap is the error the step was added to.
func (e *shellStepError) Unwrap() error { return e.err }

// WithShellStep is err carrying step, its words unchanged, which flai's fatal
// event names beside them as reason and guide, with any actions err carries:
// nil for a nil err, and err itself for a step without a reason or a guide.
func WithShellStep(err error, step ShellStep) error {
	if err == nil || step.Reason == "" || step.Guide == "" {
		return err
	}
	return &shellStepError{err: err, step: step}
}

// ShellStepOf is the step of the first error in err's chain that carries one,
// the zero ShellStep when none does.
func ShellStepOf(err error) ShellStep {
	var e *shellStepError
	if errors.As(err, &e) {
		return e.step
	}
	return ShellStep{}
}

// RefusalExamples returns one of each action that only a refusal carries,
// for the contract test that holds every action flai makes to a write the
// dashboard may call. The actions in Examples are not repeated here.
func RefusalExamples() []Action {
	out := []Action{
		MoveIntoLane("S-0001", "review"),
		TickCriteria("S-0001", strings.Repeat("a", 64), []int{1, 3}),
		WaiveCriteria("S-0001", strings.Repeat("a", 64), []int{2}, "As asked on TH-0001"),
	}
	out = append(out, commandRefusalExamples()...)
	out = append(out, agentRefusalExamples()...)
	return append(out, settingsRefusalExamples()...)
}
