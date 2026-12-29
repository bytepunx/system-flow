package cmd

import (
	"bytes"
	"errors"
	"fmt"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/actions"
)

// ADR-0402 § 2: withActions keeps the error's words and chain, and adds the
// actions errorActions finds through any wrapping.
func TestWithActionsWrapsAndUnwraps(t *testing.T) {
	base := errors.New("the host action checks is off")
	turnOn := actions.TurnOn("checks")
	err := withActions(base, turnOn)
	if err.Error() != base.Error() || !errors.Is(err, base) {
		t.Errorf("withActions keeps the words and the chain: %q", err)
	}
	wrapped := fmt.Errorf("checks: %w", err)
	if acts := errorActions(wrapped); len(acts) != 1 || acts[0].Method != "settings.action" {
		t.Errorf("errorActions finds the actions through a wrap: %+v", acts)
	}
	if withActions(nil, turnOn) != nil {
		t.Error("withActions(nil) is nil")
	}
	if !errors.Is(base, withActions(base)) {
		t.Error("withActions with no actions is the error itself")
	}
	if acts := errorActions(base); acts != nil {
		t.Errorf("an error with no actions has none: %+v", acts)
	}
}

// ADR-0402 § 2: the fatal event of an error that names actions carries them
// as actions, an array of action objects, beside err, with LOG_FORMAT=json,
// for an exit code with words as for any other error; an exit code without
// words logs nothing.
func TestTheFatalEventCarriesTheErrorsActions(t *testing.T) {
	t.Setenv("LOG_FORMAT", "json")
	cases := []struct {
		name string
		err  error
		code int
	}{
		{"an error", withActions(errors.New("the host action checks is off"), actions.TurnOn("checks"), actions.RunChecks("S-0001")), 1},
		{"an exit code with words", withActions(&exitError{code: 4, msg: "refused: the host action checks is off"}, actions.TurnOn("checks"), actions.RunChecks("S-0001")), 4},
	}
	for _, c := range cases {
		var errOut bytes.Buffer
		a := &app{errOut: &errOut}
		if code := a.exitCode(c.err); code != c.code {
			t.Errorf("%s: exit %d, want %d", c.name, code, c.code)
		}
		fatal := find(events(t, errOut.String()), "command failed")
		if fatal == nil || fatal["level"] != "FATAL" || fatal["err"] != c.err.Error() {
			t.Fatalf("%s: fatal event: %s", c.name, errOut.String())
		}
		acts, ok := fatal["actions"].([]any)
		if !ok || len(acts) != 2 {
			t.Fatalf("%s: actions must be an array of two: %s", c.name, errOut.String())
		}
		first, ok := acts[0].(map[string]any)
		if !ok || first["method"] != "settings.action" || first["label"] != "Turn on checks" {
			t.Errorf("%s: an action is an object with its method and label: %v", c.name, acts[0])
		}
		if params, _ := first["params"].(map[string]any); params["action"] != "checks" || params["on"] != true {
			t.Errorf("%s: an action's params are an object: %v", c.name, first["params"])
		}
		if follow, _ := acts[1].(map[string]any)["follow"].(map[string]any); follow["kind"] != actions.FollowChecks || follow["story"] != "S-0001" {
			t.Errorf("%s: an action's follow is an object: %v", c.name, acts[1])
		}
	}

	var errOut bytes.Buffer
	a := &app{errOut: &errOut}
	if code := a.exitCode(errors.New("disk full")); code != 1 || find(events(t, errOut.String()), "command failed")["actions"] != nil {
		t.Errorf("an error with no actions logs none: %s", errOut.String())
	}
	errOut.Reset()
	if code := a.exitCode(withActions(&exitError{code: 2}, actions.TurnOn("checks"))); code != 2 || errOut.Len() != 0 {
		t.Errorf("an exit code without words logs nothing: %d %q", code, errOut.String())
	}
}

// I-0562: the fatal event of an error that carries a step kept to a shell
// names the guide's reason and section, beside any actions; one with no such
// step names neither.
func TestTheFatalEventCarriesTheErrorsShellStep(t *testing.T) {
	t.Setenv("LOG_FORMAT", "json")
	base := errors.New("the key is unset")
	for _, c := range []struct {
		name          string
		err           error
		reason, guide any
		acts          int
	}{
		{"a step alone", actions.WithShellStep(base, actions.ShellKey), actions.ShellKey.Reason, actions.ShellGuide, 0},
		{"a step and an action", actions.WithShellStep(withActions(base, actions.TurnOn("checks")), actions.ShellAutoApprove), actions.ShellAutoApprove.Reason, actions.ShellGuide, 1},
		{"an action alone", withActions(base, actions.TurnOn("checks")), nil, nil, 1},
		{"neither", base, nil, nil, 0},
	} {
		var errOut bytes.Buffer
		a := &app{errOut: &errOut}
		a.exitCode(c.err)
		fatal := find(events(t, errOut.String()), "command failed")
		acts, _ := fatal["actions"].([]any)
		if fatal["err"] != base.Error() || fatal["reason"] != c.reason || fatal["guide"] != c.guide || len(acts) != c.acts {
			t.Errorf("%s: fatal event: %s", c.name, errOut.String())
		}
	}
}
