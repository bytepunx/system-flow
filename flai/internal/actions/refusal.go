package actions

import (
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
	words := make([]string, len(ns))
	for i, n := range ns {
		words[i] = strconv.Itoa(n)
	}
	what := "criterion " + strings.Join(words, "")
	if len(ns) != 1 {
		what = "criteria " + strings.Join(words, ", ")
	}
	return Action{
		Method:  "item.criteria",
		Params:  map[string]any{"id": item, "hash": hash, "tick": slices.Clone(ns)},
		Label:   "Tick " + what,
		Follow:  Follow{Kind: FollowAnswer},
		Confirm: fmt.Sprintf("Tick acceptance %s of %s? Tick only what its work meets.", what, item),
	}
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

// RefusalExamples returns one of each action that only a refusal carries,
// for the contract test that holds every action flai makes to a write the
// dashboard may call. The actions in Examples are not repeated here.
func RefusalExamples() []Action {
	out := []Action{
		MoveIntoLane("S-0001", "review"),
		TickCriteria("S-0001", strings.Repeat("a", 64), []int{1, 3}),
	}
	out = append(out, commandRefusalExamples()...)
	out = append(out, agentRefusalExamples()...)
	return append(out, settingsRefusalExamples()...)
}
