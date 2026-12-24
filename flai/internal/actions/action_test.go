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

func TestEachConstructorGivesItsMethodParamsLabelFollowAndQuestion(t *testing.T) {
	cases := []struct {
		name string
		got  Action
		want Action
	}{
		{"RebaseAndResolve", RebaseAndResolve("S-0123"), Action{Method: "accept.resolve", Params: map[string]any{"id": "S-0123"}, Label: "Rebase and resolve", Follow: Follow{Kind: FollowResolve, Story: "S-0123"}}},
		{"Deploy", Deploy("S-0123"), Action{Method: "kluster.deploy", Params: map[string]any{"story": "S-0123"}, Label: "Deploy S-0123", Follow: Follow{Kind: FollowKluster, Story: "S-0123"}}},
		{"RunChecks", RunChecks("S-0123"), Action{Method: "checks.run", Params: map[string]any{"id": "S-0123"}, Label: "Run the checks", Follow: Follow{Kind: FollowChecks, Story: "S-0123"}}},
		{"StartCluster", StartCluster(), Action{Method: "kluster.up", Params: map[string]any{}, Label: "Start the cluster", Follow: Follow{Kind: FollowKluster}}},
		{"TearDown", TearDown("S-0123"), Action{Method: "kluster.teardown", Params: map[string]any{"story": "S-0123"}, Label: "Tear down S-0123's namespace", Follow: Follow{Kind: FollowKluster, Story: "S-0123"}, Confirm: "Tear down S-0123's namespace and the deployment in it?"}},
		{"Promote", Promote(), Action{Method: "kluster.promote", Params: map[string]any{}, Label: "Promote main", Follow: Follow{Kind: FollowKluster}, Confirm: "Deploy main's head into the default namespace, replacing what runs there?"}},
		{"RunTier", RunTier("gateway"), Action{Method: "test.run", Params: map[string]any{"tier": "gateway"}, Label: "Run the tier", Follow: Follow{Kind: FollowRun}}},
		{"MakeImages", MakeImages(), Action{Method: "images.ensure", Params: map[string]any{}, Label: "Make the image", Follow: Follow{Kind: FollowImage}}},
		{"UpgradeFlai", UpgradeFlai("1.2.3"), Action{Method: "host.upgrade", Params: map[string]any{"version": "1.2.3"}, Label: "Upgrade flai", Follow: Follow{Kind: FollowUpgrade}, Confirm: "Upgrade flai on the host to 1.2.3? flai restarts, and the dashboard reconnects once it is back."}},
		{"UpgradeFlai with a v", UpgradeFlai("v1.2.3"), Action{Method: "host.upgrade", Params: map[string]any{"version": "1.2.3"}, Label: "Upgrade flai", Follow: Follow{Kind: FollowUpgrade}, Confirm: "Upgrade flai on the host to 1.2.3? flai restarts, and the dashboard reconnects once it is back."}},
		{"TurnOn", TurnOn("kluster"), Action{Method: "settings.action", Params: map[string]any{"action": "kluster", "on": true}, Label: "Turn on kluster", Follow: Follow{Kind: FollowAnswer}}},
	}
	for _, c := range cases {
		if !reflect.DeepEqual(c.got, c.want) {
			t.Errorf("%s gives\n%+v\nwant\n%+v", c.name, c.got, c.want)
		}
	}
}

func TestExamplesHoldOneActionOfEachConstructor(t *testing.T) {
	want := []string{"accept.resolve", "kluster.deploy", "checks.run", "kluster.up", "kluster.teardown", "kluster.promote", "test.run", "images.ensure", "host.upgrade", "settings.action"}
	var got []string
	for _, a := range Examples() {
		got = append(got, a.Method)
	}
	if !slices.Equal(got, want) {
		t.Errorf("Examples names %v, want %v", got, want)
	}
}
