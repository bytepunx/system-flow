package actions

import (
	"errors"
	"reflect"
	"slices"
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
