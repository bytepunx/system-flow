package actions

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// A refusal's own constructors make the write each names, with the params
// its build reads.
func TestTheRefusalConstructorsNameTheirWrites(t *testing.T) {
	move := MoveIntoLane("S-0001", "validating")
	if move.Method != "item.move" || !reflect.DeepEqual(move.Params, map[string]any{"id": "S-0001", "to": "validating"}) || move.Follow != (Follow{Kind: FollowLane, Story: "S-0001"}) || move.Label != "Move into validating" {
		t.Errorf("the move into the lane is %+v", move)
	}
	ns := []int{2, 3}
	tick := TickCriteria("S-0001", "abc", ns)
	ns[0] = 9
	if tick.Method != "item.criteria" || tick.Params["id"] != "S-0001" || tick.Params["hash"] != "abc" || !slices.Equal(tick.Params["tick"].([]int), []int{2, 3}) ||
		tick.Label != "Tick criteria 2, 3" || tick.Confirm == "" || tick.Follow.Kind != FollowAnswer {
		t.Errorf("the ticking is %+v", tick)
	}
	if one := TickCriteria("S-0001", "abc", []int{4}); one.Label != "Tick criterion 4" {
		t.Errorf("the ticking of one criterion is labelled %q", one.Label)
	}
	for _, a := range RefusalExamples() {
		if !slices.Contains(FollowKinds, a.Follow.Kind) || a.Label == "" {
			t.Errorf("%s has follow %q, label %q", a.Method, a.Follow.Kind, a.Label)
		}
	}
}

// The waiving a thread asks for is item.criteria with the criteria, the hash,
// and the reason, and it asks first (S-1075).
func TestWaiveCriteriaNamesItsWrite(t *testing.T) {
	ns := []int{2, 3}
	waive := WaiveCriteria("S-0001", "abc", ns, "As asked on TH-0007")
	ns[0] = 9
	if waive.Method != "item.criteria" || waive.Params["id"] != "S-0001" || waive.Params["hash"] != "abc" || waive.Params["reason"] != "As asked on TH-0007" ||
		!slices.Equal(waive.Params["waive"].([]int), []int{2, 3}) || waive.Label != "Waive criteria 2, 3" || waive.Confirm == "" || waive.Follow.Kind != FollowAnswer {
		t.Errorf("the waiving is %+v", waive)
	}
	if one := WaiveCriteria("S-0001", "abc", []int{4}, "why"); one.Label != "Waive criterion 4" {
		t.Errorf("the waiving of one criterion is labelled %q", one.Label)
	}
}

// An agent refusal's constructors make the write each names, with the params
// its build reads, and ask first for every step but a restart.
func TestTheAgentRefusalConstructorsNameTheirWrites(t *testing.T) {
	cases := []struct {
		got     Action
		method  string
		params  map[string]any
		follow  Follow
		confirm bool
	}{
		{RunUnguarded("opencode"), "settings.harness", map[string]any{"name": "opencode", "guard": "none"}, Follow{Kind: FollowAnswer}, true},
		{DenyProtected("opencode"), "settings.harness", map[string]any{"name": "opencode", "deny_protected": true}, Follow{Kind: FollowAnswer}, true},
		{RestartAgent("S-0001"), "agent.restart", map[string]any{"id": "S-0001"}, Follow{Kind: FollowAgent, Story: "S-0001"}, false},
		{StopAgent("S-0001"), "agent.stop", map[string]any{"id": "S-0001"}, Follow{Kind: FollowAgent, Story: "S-0001"}, true},
		{RaiseAutoRestarts(4), "settings.manifest", map[string]any{"set": map[string]any{"agent.auto_restarts": 4}}, Follow{Kind: FollowAnswer}, true},
	}
	for _, c := range cases {
		if c.got.Method != c.method || !reflect.DeepEqual(c.got.Params, c.params) || c.got.Follow != c.follow || c.got.Label == "" || (c.got.Confirm != "") != c.confirm {
			t.Errorf("%s is %+v", c.method, c.got)
		}
	}
	for n, want := range map[int]string{4: "Allow 4 restarts", 1: "Allow 1 restart"} {
		if got := RaiseAutoRestarts(n).Label; got != want {
			t.Errorf("the restart limit's label for %d is %q, want %q", n, got, want)
		}
	}
}

// Union keeps each action once, in the order first given.
func TestUnionKeepsEachActionOnce(t *testing.T) {
	got := Union([]Action{Accept("S-0001"), CloseOut("S-0001")}, []Action{Accept("S-0001"), Accept("S-0002")}, nil)
	want := []Action{Accept("S-0001"), CloseOut("S-0001"), Accept("S-0002")}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("union %+v, want %+v", got, want)
	}
}

// WithActions keeps the error's words and chain and adds the actions.
func TestWithActionsKeepsTheErrorsWords(t *testing.T) {
	base := errors.New("refused")
	err := WithActions(base, Accept("S-0001"))
	var a interface{ Actions() []Action }
	if err.Error() != "refused" || !errors.Is(err, base) || !errors.As(err, &a) || !reflect.DeepEqual(a.Actions(), []Action{Accept("S-0001")}) {
		t.Errorf("with actions: %v", err)
	}
	if bare := WithActions(base); WithActions(nil, Accept("S-0001")) != nil || errors.As(bare, &a) || bare.Error() != "refused" {
		t.Error("a nil error stays nil, and no actions leave the error as it was")
	}
}

// WithShellStep keeps the error's words and chain and adds the step, beside
// any actions, in either order of wrapping (I-0562).
func TestWithShellStepKeepsTheErrorsWordsAndActions(t *testing.T) {
	base := errors.New("refused")
	for name, err := range map[string]error{
		"step alone":        WithShellStep(base, ShellKey),
		"step outside":      WithShellStep(WithActions(base, Accept("S-0001")), ShellKey),
		"actions outside":   WithActions(WithShellStep(base, ShellKey), Accept("S-0001")),
		"wrapped once more": fmt.Errorf("%w", WithShellStep(base, ShellKey)),
	} {
		if err.Error() != "refused" || !errors.Is(err, base) || ShellStepOf(err) != ShellKey {
			t.Errorf("%s: %v carries %+v", name, err, ShellStepOf(err))
		}
		var a interface{ Actions() []Action }
		if both := strings.Contains(name, "side"); errors.As(err, &a) != both || both && !reflect.DeepEqual(a.Actions(), []Action{Accept("S-0001")}) {
			t.Errorf("%s: the actions are kept beside the step", name)
		}
	}
	if WithShellStep(nil, ShellKey) != nil {
		t.Error("a nil error stays nil")
	}
	for _, half := range []ShellStep{{}, {Reason: "why"}, {Guide: ShellGuide}} {
		if err := WithShellStep(base, half); !errors.Is(err, base) || ShellStepOf(err) != (ShellStep{}) {
			t.Errorf("%+v is no step, so the error stays as it was", half)
		}
	}
	if ShellStepOf(nil) != (ShellStep{}) {
		t.Error("no error carries no step")
	}
}
