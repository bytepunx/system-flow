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
		{"ClearHold", ClearHold("claude-code meclod"), Action{Method: "budget.clear", Params: map[string]any{"provider": "claude-code meclod"}, Label: "Clear the hold", Follow: Follow{Kind: FollowAnswer}}},
		{"ResumeQueue", ResumeQueue(), Action{Method: "queue.hold", Params: map[string]any{"held": false}, Label: "Resume the queue", Follow: Follow{Kind: FollowQueue}}},
		{"Enqueue", Enqueue("S-0123"), Action{Method: "queue.add", Params: map[string]any{"id": "S-0123"}, Label: "Enqueue S-0123", Follow: Follow{Kind: FollowQueue, Story: "S-0123"}}},
		{"Publish", Publish(), Action{Method: "publish.run", Params: map[string]any{}, Label: "Publish", Follow: Follow{Kind: FollowRun}, Confirm: "Publish everything accepted and not yet released? flai tags the release and pushes it to the remote."}},
		{"Accept", Accept("S-0123"), Action{Method: "accept.run", Params: map[string]any{"id": "S-0123"}, Label: "Accept", Follow: Follow{Kind: FollowRun}, Confirm: "Accept S-0123? Its work merges into main and the story is archived."}},
		{"StartStory", StartStory("S-0123"), Action{Method: "story.start", Params: map[string]any{"story": "S-0123"}, Label: "Start the story", Follow: Follow{Kind: FollowAgent, Story: "S-0123"}}},
		{"CloseOut", CloseOut("S-0123"), Action{Method: "verify.run", Params: map[string]any{"id": "S-0123"}, Label: "Close out again", Follow: Follow{Kind: FollowCloseOut, Story: "S-0123"}}},
		{"OpenNarrative", OpenNarrative("S-0123"), Action{Method: "stream.open", Params: map[string]any{"id": "S-0123"}, Label: "Open the narrative", Follow: Follow{Kind: FollowAnswer}}},
		{"StartTemplateUpgrade", StartTemplateUpgrade(), Action{Method: "upgrade.start", Params: map[string]any{}, Label: "Start the template upgrade", Follow: Follow{Kind: FollowTemplateUpgrade}}},
		{"StartMCP", StartMCP(), Action{Method: "host.process", Params: map[string]any{"process": "mcp", "action": "start"}, Label: "Start the MCP server", Follow: Follow{Kind: FollowRun}}},
		{"Curate", Curate(), Action{Method: "curate.run", Params: map[string]any{}, Label: "Curate now", Follow: Follow{Kind: FollowAgent}}},
		{"Plan", Plan("E-0042"), Action{Method: "plan.run", Params: map[string]any{"id": "E-0042"}, Label: "Plan E-0042", Follow: Follow{Kind: FollowAgent}}},
		{"Analyze on a focus", Analyze("risk"), Action{Method: "analyze.run", Params: map[string]any{"focus": "risk"}, Label: "Analyze now", Follow: Follow{Kind: FollowAgent}}},
		{"Analyze on every focus", Analyze(""), Action{Method: "analyze.run", Params: map[string]any{}, Label: "Analyze now", Follow: Follow{Kind: FollowAgent}}},
		{"StartOrchestrator", StartOrchestrator(), Action{Method: "orchestrate.start", Params: map[string]any{}, Label: "Start the orchestrator", Follow: Follow{Kind: FollowAgent}}},
		{"ChecksMove", ChecksMove("/home/me/git/blog"), Action{Method: "settings.checks_move", Params: map[string]any{"to": []any{"/home/me/git/blog"}}, Label: "Move the checks", Follow: Follow{Kind: FollowAnswer}}},
		{"SetChangesAside for a story", SetChangesAside(HoldDirtyMain, "S-0123", []string{"cli/feature.go", "docs/it's here.md"}), Action{Method: "main.stash", Params: map[string]any{"paths": []any{"cli/feature.go", "docs/it's here.md"}, "hold": "dirty_main", "story": "S-0123"}, Label: "Set the changes aside", Follow: Follow{Kind: FollowRun}, Confirm: "Set aside the main checkout's uncommitted changes to cli/feature.go, docs/it's here.md in a stash named for this hold? They stay in the stash until you restore them."}},
		{"SetChangesAside for no story", SetChangesAside(HoldPreflight, "", []string{"design/a.md"}), Action{Method: "main.stash", Params: map[string]any{"paths": []any{"design/a.md"}, "hold": "preflight"}, Label: "Set the changes aside", Follow: Follow{Kind: FollowRun}, Confirm: "Set aside the main checkout's uncommitted changes to design/a.md in a stash named for this hold? They stay in the stash until you restore them."}},
		{"ChecksClear", ChecksClear(), Action{Method: "settings.checks_clear", Params: map[string]any{}, Label: "Clear the checks", Follow: Follow{Kind: FollowAnswer}, Confirm: "Clear the host-wide checks? The list and its timeout are removed for good and moved into no project."}},
		{"PushStory", PushStory("S-0123"), Action{Method: "forge.push", Params: map[string]any{"id": "S-0123"}, Label: "Push to the forge", Follow: Follow{Kind: FollowRun}}},
	}
	for _, c := range cases {
		if !reflect.DeepEqual(c.got, c.want) {
			t.Errorf("%s gives\n%+v\nwant\n%+v", c.name, c.got, c.want)
		}
	}
}

func TestExamplesHoldOneActionOfEachConstructor(t *testing.T) {
	want := []string{"accept.resolve", "kluster.deploy", "checks.run", "kluster.up", "kluster.teardown", "kluster.promote", "test.run", "images.ensure", "host.upgrade", "settings.action",
		"budget.clear", "queue.hold", "queue.add", "publish.run", "accept.run", "story.start", "verify.run", "stream.open", "upgrade.start", "host.process", "curate.run", "plan.run", "analyze.run", "orchestrate.start",
		"settings.checks_move", "settings.checks_clear", "forge.push", "main.stash"}
	var got []string
	for _, a := range Examples() {
		got = append(got, a.Method)
	}
	if !slices.Equal(got, want) {
		t.Errorf("Examples names %v, want %v", got, want)
	}
}
