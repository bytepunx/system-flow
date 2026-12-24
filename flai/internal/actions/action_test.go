package actions

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestAnActionRoundTripsThroughJSON(t *testing.T) {
	for _, a := range append(Examples(), Action{Method: "item.move", Params: map[string]any{"id": "S-0002", "to": "review"}, Label: "Move to review", Follow: Follow{Kind: FollowAnswer}, Confirm: "Move S-0002 to review?"}) {
		raw, err := json.Marshal(a)
		if err != nil {
			t.Fatal(err)
		}
		var back Action
		if err := json.Unmarshal(raw, &back); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(a, back) {
			t.Errorf("%s came back as %+v, want %+v", raw, back, a)
		}
	}
}

func TestAnActionHasTheKeysADR0402Names(t *testing.T) {
	raw, err := json.Marshal(RebaseAndResolve("S-0123"))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"method":"accept.resolve","params":{"id":"S-0123"},"label":"Rebase and resolve","follow":{"kind":"resolve","story":"S-0123"}}`
	if string(raw) != want {
		t.Errorf("Rebase and resolve is\n%s\nwant\n%s", raw, want)
	}
	if strings.Contains(string(raw), "confirm") {
		t.Errorf("an action with no question carries confirm: %s", raw)
	}
	with, _ := json.Marshal(Action{Method: "accept.run", Label: "Accept", Follow: Follow{Kind: FollowRun}, Confirm: "Accept S-0123?"})
	var keys map[string]any
	_ = json.Unmarshal(with, &keys)
	for _, k := range []string{"method", "params", "label", "follow", "confirm"} {
		if _, ok := keys[k]; !ok {
			t.Errorf("%s lacks %s", with, k)
		}
	}
	if _, ok := keys["host_action"]; ok {
		t.Errorf("a written action names its host action, which the host API adds when it serves it: %s", with)
	}
}

func TestEveryExampleFollowsAKindOfTheVocabulary(t *testing.T) {
	if len(FollowKinds) != 12 {
		t.Errorf("ADR-0402 § 5 names 12 follow kinds, the package %d", len(FollowKinds))
	}
	for _, a := range Examples() {
		if !slices.Contains(FollowKinds, a.Follow.Kind) {
			t.Errorf("%s follows %q, not a kind of ADR-0402 § 5", a.Method, a.Follow.Kind)
		}
		if a.Label == "" || a.Method == "" {
			t.Errorf("%+v has no label or no method", a)
		}
		if _, ok := a.Params["request_id"]; ok {
			t.Errorf("%s carries request_id, which the dashboard adds", a.Method)
		}
		if _, ok := a.Params["project"]; ok {
			t.Errorf("%s carries project, which the dashboard adds", a.Method)
		}
	}
}
