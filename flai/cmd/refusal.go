package cmd

import (
	"errors"

	"github.com/bytepunx/system-flow/flai/internal/actions"
)

// actioner is an error that names the steps the operator can take about it,
// such as serve.ImageJobError, which the fatal event carries (ADR-0402 § 2).
type actioner interface {
	Actions() []actions.Action
}

// withActions is err carrying acts, which the command's fatal event names
// beside err's words; nil for a nil err, and err itself for no acts.
func withActions(err error, acts ...actions.Action) error {
	return actions.WithActions(err, acts...)
}

// errorActions are the actions of the first error in err's chain that has them.
func errorActions(err error) []actions.Action {
	var a actioner
	if errors.As(err, &a) {
		return a.Actions()
	}
	return nil
}
