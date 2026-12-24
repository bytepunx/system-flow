package cmd

import (
	"errors"
	"fmt"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/preview"
)

// notYetAccepted is the refusal of id's acceptance whose preview res lists
// blockers: each blocker's words, and the actions the preview names for them
// (ADR-0402).
func notYetAccepted(id string, res *preview.Acceptance) error {
	return withActions(fmt.Errorf("%s cannot be accepted yet: %s", id, strings.Join(res.Blockers, "; ")), res.Actions...)
}

// acceptAgain is err, a refusal or a failure of story id's acceptance that
// running flai accept again finishes or retries once what err names is
// fixed, carrying the action that runs it (ADR-0402): its words unchanged.
func acceptAgain(id string, err error) error {
	return withActions(err, actions.Accept(id))
}

// acceptRefusal is err as acceptRefused gives it, and under --json, when err
// is the acceptance's send back of a rebase it could not settle, that
// refusal printed as {"refused": {...}} with exit 4, so the dashboard shows
// each path (ADR-0248). The printed refusal and the exit carry the actions
// err names, its own or those of an error it wraps, such as the preview's or
// the merge queue's, for the dashboard and the fatal event (ADR-0402 § 2).
func (a *app) acceptRefusal(err error) error {
	var s *sentBack
	switch {
	case !a.jsonOut:
		return a.acceptRefused(err)
	case errors.As(err, &s):
		_ = a.printJSON(map[string]any{"refused": sentBackRefusal{sentBack: s, Actions: errorActions(err)}})
	default:
		return a.acceptRefused(err)
	}
	return withActions(&exitError{code: exitDocRefused, msg: err.Error()}, errorActions(err)...)
}

// sentBackRefusal is a send back as flai accept --json prints it under
// refused: its fields, and the actions of the error that carried it, when
// there are any (ADR-0402).
type sentBackRefusal struct {
	*sentBack
	Actions []actions.Action `json:"actions,omitempty"`
}
