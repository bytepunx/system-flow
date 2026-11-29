package guard

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/roles"
)

// call is a tool call as Claude Code hands it to the guard, decoded as flai
// guard decodes it.
func call(t *testing.T, tool, input string) Event {
	t.Helper()
	var e Event
	if err := json.Unmarshal([]byte(`{"tool_name":"`+MCPPrefix+tool+`","tool_input":`+input+`}`), &e); err != nil {
		t.Fatalf("%s %s: %v", tool, input, err)
	}
	return e
}

// I-0240, S-0556: the MCP tool verify asks flai serve for a close-out job, so
// the orchestrator holds it by name, in its role file and in MCPOrchestrates,
// and its own call passes with a role file held and with none, whatever its
// permissions.
func TestTheOrchestratorHoldsVerifyByName(t *testing.T) {
	if !slices.Contains(MCPOrchestrates, "verify") {
		t.Errorf("MCPOrchestrates leaves out verify: %v", MCPOrchestrates)
	}
	file := builtInFile(t, "orchestrator")
	if !slices.ContainsFunc(file.Tools, func(e roles.Call) bool { return e.Call == "verify" && e.When == "" }) {
		t.Errorf("the baseline role file's tools leave out verify: %+v", file.Tools)
	}
	for name, gd := range map[string]Guard{
		"role file held": orchestrating(manifest.Permissions{}, file),
		"no role file":   orchestrator(manifest.Permissions{}),
	} {
		if why := gd.Check(call(t, "verify", `{"story":"S-0001"}`)); why != "" {
			t.Errorf("%s: verify refused: %s", name, why)
		}
	}
}

// described is a call as a test failure names it.
func described(e Event) string {
	return strings.TrimSpace(e.ToolName + " " + e.ToolInput.Command + " " + e.ToolInput.ID + " " + strings.Join(e.ToolInput.Fields, ","))
}

func TestAnInputKnowsTheFieldsItGives(t *testing.T) {
	e := call(t, "item_edit", `{"id":"S-0001","draft":false,"hash":"abc"}`)
	if !slices.Equal(e.ToolInput.Fields, []string{"draft", "hash", "id"}) || e.ToolInput.ID != "S-0001" || e.ToolInput.Draft {
		t.Errorf("input: %+v", e.ToolInput)
	}
	if e := call(t, "item_new", `{"type":"story","draft":true}`); !e.ToolInput.Draft || e.ToolInput.Type != "story" {
		t.Errorf("item_new: %+v", e.ToolInput)
	}
	if e := call(t, "item_edit", `{}`); len(e.ToolInput.Fields) != 0 || e.ToolInput.CostOfDelay != nil {
		t.Errorf("no fields: %+v", e.ToolInput)
	}
	// S-0328: the keys of cost_of_delay, as given; one that is not an object
	// leaves them nil and still decodes, so that the guard reads the call
	e = call(t, "item_edit", `{"id":"S-0001","cost_of_delay":{"revenue_per_week":500,"value":null}}`)
	if got := e.ToolInput.CostOfDelay; len(got) != 2 || string(got["revenue_per_week"]) != "500" || string(got["value"]) != "null" {
		t.Errorf("cost_of_delay: %+v", e.ToolInput.CostOfDelay)
	}
	if e := call(t, "item_edit", `{"id":"S-0001","cost_of_delay":"x"}`); e.ToolInput.CostOfDelay != nil || !slices.Equal(e.ToolInput.Fields, []string{"cost_of_delay", "id"}) {
		t.Errorf("cost_of_delay not an object: %+v", e.ToolInput)
	}
}

// S-0219, S-0328: each of the five permissions of the orchestrator's
// planning and ordering passes its calls, by MCP and by command line, while
// it is on, and while it is off refuses them naming it, whatever the others
// are. Its cost of delay inputs, which two permissions allow, are below.
func TestTheOrchestratorPlansFinalizesPromotesAndOrdersByItsPermissions(t *testing.T) {
	for _, c := range []struct {
		permit string
		on     manifest.Permissions
		calls  []Event
	}{
		{manifest.PermitPlanBacklogEpics, manifest.Permissions{PlanBacklogEpics: true}, []Event{
			call(t, "plan", `{"id":"E-0016"}`),
			bash("", "flai plan E-0016"),
			bash("", "flai plan --json e-16"),
			bash("", "flai plan --candidates=false E-0016"),
		}},
		{manifest.PermitPlanBacklogStories, manifest.Permissions{PlanBacklogStories: true}, []Event{
			call(t, "plan", `{"id":"S-0328"}`),
			bash("", "flai plan S-0328"),
			bash("", "scripts/flai.sh --config c.json plan --json s-328"),
		}},
		{manifest.PermitFinalizeDrafts, manifest.Permissions{FinalizeDrafts: true}, []Event{
			call(t, "item_edit", `{"id":"S-0001","draft":false}`),
			call(t, "item_edit", `{"project":"system-flow","id":"S-0001","hash":"abc","draft":false}`),
			bash("", "flai edit S-0001 --no-draft"),
			bash("", "flai edit S-0001 --no-draft --hash abc --json"),
		}},
		{manifest.PermitPromoteToReady, manifest.Permissions{PromoteToReady: true}, []Event{
			call(t, "item_move", `{"id":"S-0001","to":"ready"}`),
			bash("", "flai move S-0001 ready"),
			bash("", "flai move --by orchestrator S-0001 ready --reason 'next by wsjf'"),
		}},
		{manifest.PermitOrderReady, manifest.Permissions{OrderReady: true}, []Event{
			bash("", "flai order --by wsjf --apply"),
			bash("", "flai order --apply --by=cod --keep-placed 2h"),
			bash("", "scripts/flai.sh --config c.json order --by fifo --apply --keep-placed=0 --json"),
		}},
	} {
		needs := "orchestration.permissions." + c.permit
		for _, e := range c.calls {
			for _, on := range []manifest.Permissions{c.on, allOn} {
				if r := orchestrator(on).Decide(e); r.Why != "" {
					t.Errorf("%s on: %s refused: %s", c.permit, described(e), r.Why)
				}
			}
			for _, off := range []manifest.Permissions{{}, except(c.permit)} {
				r := orchestrator(off).Decide(e)
				if !strings.HasPrefix(r.Why, "the orchestrator cannot ") || !strings.Contains(r.Why, ": it needs "+needs+", which is off. "+askOperator) || r.Needs != needs || r.Call == "" {
					t.Errorf("%s off: %s: %+v", c.permit, described(e), r)
				}
			}
		}
	}
}

// S-0219: a refusal of item_edit says it would finalize the draft, and
// names the permission.
func TestTheOrchestratorsFinalizingRefusalNamesItsPermission(t *testing.T) {
	r := orchestrator(except(manifest.PermitFinalizeDrafts)).Decide(call(t, "item_edit", `{"id":"S-0001","draft":false}`))
	if want := "the orchestrator cannot finalize S-0001: it needs orchestration.permissions.finalize_drafts, which is off. " + askOperator; r.Why != want || r.Call != "item_edit S-0001" || r.Needs != "orchestration.permissions.finalize_drafts" {
		t.Errorf("got %+v, want %q", r, want)
	}
}

// S-0219, S-0328, I-0187: the orchestrator never plans an item but an epic or
// a story, edits an item beyond finalizing a draft or giving an epic or a
// story cost of delay inputs, or places a story by hand, whatever its
// permissions.
func TestTheOrchestratorNeverPlansATaskEditsAnItemOrPlacesOneByHand(t *testing.T) {
	edits := []string{
		`{"id":"S-0001"}`,
		`{"id":"S-0001","draft":true}`,
		`{"id":"S-0001","draft":null,"title":"Better"}`,
		// a cost of delay beyond its inputs, or beside another field
		`{"id":"S-0001","cost_of_delay":{"value":300}}`,
		`{"id":"S-0001","cost_of_delay":{"revenue_per_week":500,"value":300}}`,
		`{"id":"S-0001","cost_of_delay":{"revenue_per_week":500},"clear_cost_of_delay":true}`,
		`{"id":"S-0001","clear_cost_of_delay":true}`,
		`{"id":"S-0001","cost_of_delay":{"time_lost_per_cycle":""}}`,
		`{"id":"S-0001","cost_of_delay":{"revenue_per_week":null}}`,
		`{"id":"S-0001","cost_of_delay":{}}`,
		`{"id":"S-0001","cost_of_delay":null}`,
		`{"id":"S-0001","cost_of_delay":"x"}`,
		`{"id":"S-0001","cost_of_delay":{"revenue_per_week":500},"draft":false}`,
		`{"id":"S-0001","cost_of_delay":{"revenue_per_week":500},"forecast":{"duration":"2h"}}`,
		`{"id":"T-0001","cost_of_delay":{"revenue_per_week":500}}`,
		`{"id":"E-0001","cost_of_delay":{"revenue_per_week":500,"value":300}}`,
		`{"id":"E-0001","cost_of_delay":{"revenue_per_week":500},"title":"Better"}`,
		`{"cost_of_delay":{"revenue_per_week":500}}`,
	}
	for _, f := range []string{"title", "nature", "tags", "topics", "touches", "after", "parent", "agent", "clear_agent", "body", "cost_of_delay", "clear_cost_of_delay", "forecast", "clear_forecast"} {
		edits = append(edits, `{"id":"S-0001","draft":false,"`+f+`":"x"}`)
	}
	for _, c := range []struct {
		why   string
		calls []Event
	}{
		{plansCandidates, []Event{
			call(t, "plan", `{"id":"T-0001"}`),
			call(t, "plan", `{}`),
			bash("", "flai plan T-0001"),
			bash("", "flai plan --json"),
		}},
		{editsMCP, nil},
		{editsCLI, []Event{
			bash("", "flai edit S-0001 --title Better"),
			bash("", "flai edit S-0001 --cost-of-delay-value 300"),
			bash("", "flai edit S-0001 --revenue-per-week 500 --cost-of-delay-value=300"),
			bash("", "flai edit S-0001 --clear-cost-of-delay"),
			bash("", "flai edit S-0001 --penalty-per-week ''"),
			bash("", "flai edit S-0001 --revenue-per-week 500 --penalty-per-week="),
			bash("", "flai edit S-0001 --revenue-per-week"),
			bash("", "flai edit S-0001 --revenue-per-week 500 --touches flai"),
			bash("", "flai edit S-0001 --revenue-per-week 500 --no-draft"),
			bash("", "flai edit T-0001 --revenue-per-week 500"),
			bash("", "flai edit E-0001 --clear-cost-of-delay"),
			bash("", "flai edit E-0001 --time-lost-per-cycle 4h --title Better"),
			bash("", "flai edit S-0001"),
		}},
		{byHand, []Event{
			bash("", "flai order S-0001 --top"),
			bash("", "flai order S-0001 --after S-0002 --placed-by orchestrator"),
			bash("", "flai order --before S-0002 S-0001"),
			bash("", "flai order S-0001 --bottom --by=wsjf --apply"),
			bash("", "flai order --by wsjf --apply S-0001"),
			bash("", "flai order --by '' S-0001 --top"),
			bash("", "flai order --keep-placed 2h S-0001"),
			bash("", "flai order --by cod --apply --keep-placed 2h S-0001"),
		}},
	} {
		if c.calls == nil {
			for _, in := range edits {
				c.calls = append(c.calls, call(t, "item_edit", in))
			}
		}
		for _, e := range c.calls {
			r := orchestrator(allOn).Decide(e)
			if !strings.HasPrefix(r.Why, "the orchestrator cannot ") || !strings.Contains(r.Why, ": the orchestrator never does it, whatever its permissions: "+c.why+". "+askOperator) || r.Needs != "" || r.Call == "" {
				t.Errorf("%s: %+v", described(e), r)
			}
		}
	}
}

// neither is every permission on but the two that give cost of delay inputs.
var neither = func() manifest.Permissions {
	p := except(manifest.PermitPlanBacklogStories)
	p.SetCostOfDelay = false
	return p
}()

// S-0523, ADR-0224: the orchestrator gives a story cost of delay inputs, by
// MCP and by command line, while plan_backlog_stories or set_cost_of_delay
// is on, and an epic only while set_cost_of_delay is; while neither is on, a
// story's are refused naming plan_backlog_stories, and an epic's, whatever
// the others are, naming set_cost_of_delay. Which epic or story each allows
// is flai's to judge.
func TestTheOrchestratorSetsCostOfDelayInputsByItsPermissions(t *testing.T) {
	for _, c := range []struct {
		needs   string
		on, off []manifest.Permissions
		calls   []Event
	}{
		{manifest.PermitPlanBacklogStories, []manifest.Permissions{{PlanBacklogStories: true}, {SetCostOfDelay: true}, allOn, except(manifest.PermitPlanBacklogStories), except(manifest.PermitSetCostOfDelay)}, []manifest.Permissions{{}, neither}, []Event{
			call(t, "item_edit", `{"id":"S-0328","cost_of_delay":{"revenue_per_week":500}}`),
			call(t, "item_edit", `{"project":"system-flow","id":"s-328","hash":"abc","cost_of_delay":{"revenue_per_week":500,"penalty_per_week":0,"time_lost_per_cycle":"4h"}}`),
			bash("", "flai edit S-0328 --revenue-per-week 500"),
			bash("", "flai edit --by orchestrator S-0328 --penalty-per-week=50 --time-lost-per-cycle 4h --hash abc --json"),
		}},
		{manifest.PermitSetCostOfDelay, []manifest.Permissions{{SetCostOfDelay: true}, allOn, except(manifest.PermitPlanBacklogStories)}, []manifest.Permissions{{}, neither, {PlanBacklogStories: true}, except(manifest.PermitSetCostOfDelay)}, []Event{
			call(t, "item_edit", `{"id":"E-0001","cost_of_delay":{"revenue_per_week":500}}`),
			call(t, "item_edit", `{"project":"system-flow","id":"e-24","hash":"abc","cost_of_delay":{"time_lost_per_cycle":"4h"}}`),
			bash("", "flai edit E-0001 --revenue-per-week 500"),
			bash("", "flai edit E-0024 --time-lost-per-cycle 4h --hash abc --json"),
		}},
	} {
		needs := "orchestration.permissions." + c.needs
		for _, e := range c.calls {
			for _, on := range c.on {
				if r := orchestrator(on).Decide(e); r.Why != "" {
					t.Errorf("%+v: %s refused: %s", on, described(e), r.Why)
				}
			}
			for _, off := range c.off {
				r := orchestrator(off).Decide(e)
				if !strings.HasPrefix(r.Why, "the orchestrator cannot ") || !strings.Contains(r.Why, ": it needs "+needs+", which is off. "+askOperator) || r.Needs != needs || r.Call == "" {
					t.Errorf("%+v: %s: %+v", off, described(e), r)
				}
			}
		}
	}
}

// S-0328, S-0523: a refusal of a story's plan, or of its cost of delay
// inputs while set_cost_of_delay is off too, says what the call would do and
// names plan_backlog_stories; an epic's names set_cost_of_delay.
func TestTheOrchestratorsStoryPlanningRefusalsNamePlanBacklogStories(t *testing.T) {
	const needs = "orchestration.permissions.plan_backlog_stories"
	for _, c := range []struct {
		e    Event
		why  string
		call string
	}{
		{call(t, "plan", `{"id":"S-0001"}`), "the orchestrator cannot plan S-0001: it needs " + needs + ", which is off. " + askOperator, "plan S-0001"},
		{call(t, "item_edit", `{"id":"S-0001","cost_of_delay":{"revenue_per_week":500}}`), "the orchestrator cannot give S-0001 cost of delay inputs: it needs " + needs + ", which is off. " + askOperator, "item_edit S-0001"},
		{bash("", "flai edit S-0001 --revenue-per-week 500"), `the orchestrator cannot run "flai edit S-0001 --revenue-per-week 500": it needs ` + needs + ", which is off. " + askOperator, "flai edit S-0001 --revenue-per-week 500"},
	} {
		if r := orchestrator(neither).Decide(c.e); r.Why != c.why || r.Call != c.call || r.Needs != needs {
			t.Errorf("%s:\n got %+v\nwant %q, call %q", described(c.e), r, c.why, c.call)
		}
	}
	const epics = "orchestration.permissions.set_cost_of_delay"
	for _, c := range []struct {
		e    Event
		why  string
		call string
	}{
		{call(t, "item_edit", `{"id":"E-0001","cost_of_delay":{"time_lost_per_cycle":"4h"}}`), "the orchestrator cannot give E-0001 cost of delay inputs: it needs " + epics + ", which is off. " + askOperator, "item_edit E-0001"},
		{bash("", "flai edit E-0001 --time-lost-per-cycle 4h"), `the orchestrator cannot run "flai edit E-0001 --time-lost-per-cycle 4h": it needs ` + epics + ", which is off. " + askOperator, "flai edit E-0001 --time-lost-per-cycle 4h"},
	} {
		if r := orchestrator(except(manifest.PermitSetCostOfDelay)).Decide(c.e); r.Why != c.why || r.Call != c.call || r.Needs != epics {
			t.Errorf("%s:\n got %+v\nwant %q, call %q", described(c.e), r, c.why, c.call)
		}
	}
}

// S-0219: the orchestrator's new reads pass with every permission off, for
// the orchestrator and its sub-agents alike, and their forms that write do
// not pass as reads.
func TestTheOrchestratorsNewReadsPassWithEveryPermissionOff(t *testing.T) {
	none := orchestrator(manifest.Permissions{})
	for _, c := range []string{
		"flai plan --candidates",
		"flai plan --candidates --json",
		"flai promote --candidates",
		"flai promote --drafts",
		"scripts/flai.sh --config c.json promote --drafts=true --json",
		"flai order --by wsjf",
		"flai order --by cod --keep-placed 2h --json",
		"flai release --evaluate",
	} {
		if why := none.Check(bash("", c)); why != "" {
			t.Errorf("orchestrator %q refused: %s", c, why)
		}
		if why := none.Check(bash("explorer", c)); why != "" {
			t.Errorf("sub-agent %q refused: %s", c, why)
		}
	}
	for _, c := range []string{
		"flai plan E-0016 --candidates=false",
		"flai promote --drafts=false",
		"flai order --by wsjf S-0001",
		"flai order --by wsjf --top",
		"flai order --by '' S-0001",
	} {
		if why := none.Check(bash("explorer", c)); !strings.Contains(why, "a sub-agent (explorer) cannot run") {
			t.Errorf("sub-agent %q: %q", c, why)
		}
		if r := none.Decide(bash("", c)); r.Why == "" {
			t.Errorf("orchestrator %q passed", c)
		}
	}
}

// queueing is the orchestrator's guard with permissions p and flai queue
// among the commands it knows.
func queueing(p manifest.Permissions) Guard {
	o := orchestrator(p)
	o.Commands = append(o.Commands, "queue")
	return o
}

// S-0403 criterion 2: while accept_reviews is on, the orchestrator enqueues a
// story, with queue_add or flai queue add, only as itself, and lists the
// queue whatever its permissions; it never lands a story with flai accept
// --batch, nor takes one out of the queue, holds it, or resumes it, whatever
// its permissions, and each refusal names queue_add.
func TestTheOrchestratorOnlyEnqueuesInTheMergeQueue(t *testing.T) {
	on, off := queueing(manifest.Permissions{AcceptReviews: true}), queueing(except(manifest.PermitAcceptReviews))
	needs := "orchestration.permissions." + manifest.PermitAcceptReviews
	for _, c := range []string{"flai queue", "flai queue --json", "scripts/flai.sh --config c.json queue --json"} {
		if r := queueing(manifest.Permissions{}).Decide(bash("", c)); r.Why != "" {
			t.Errorf("%q refused with every permission off: %+v", c, r)
		}
	}
	for _, e := range []Event{
		call(t, QueueAdd, `{"story":"S-0001","verified":"abc","evidence":"Verdict: pass\n- 1: x"}`),
		bash("", "flai queue add S-0001 --by orchestrator --verified abc --evidence -"),
		bash("", "scripts/flai.sh --config c.json queue add --by=orchestrator s-1 --verified=abc --evidence=evidence.md --json"),
	} {
		if r := on.Decide(e); r.Why != "" {
			t.Errorf("on: %s refused: %+v", described(e), r)
		}
		if r := off.Decide(e); !strings.Contains(r.Why, ": it needs "+needs+", which is off. "+askOperator) || r.Needs != needs || r.Call == "" {
			t.Errorf("off: %s: %+v", described(e), r)
		}
	}
	if r := off.Decide(call(t, QueueAdd, `{"story":"S-0001"}`)); r.Call != "queue_add S-0001" || !strings.HasPrefix(r.Why, "the orchestrator cannot enqueue S-0001: ") {
		t.Errorf("the refusal of queue_add names the story: %+v", r)
	}
	for _, c := range []string{"flai queue add S-0001", "flai queue add S-0001 --by alex --verified abc --evidence -"} {
		if r := on.Decide(bash("", c)); r.Why != fmt.Sprintf("the orchestrator cannot run %q: %s. %s", c, enqueuesAsSelf, askOperator) || r.Needs != needs {
			t.Errorf("on %q: %+v", c, r)
		}
	}
	for _, c := range []string{
		"flai queue remove S-0001",
		"flai queue hold",
		"flai queue resume",
		"scripts/flai.sh --config c.json queue remove s-1 --json",
		"flai accept S-0001 --by orchestrator --batch 20261019-041200",
		"flai accept S-0001 --by=orchestrator --batch=20261019-041200 --dry-run",
		"flai queue add S-0001 --by orchestrator --verified abc --evidence - && flai queue hold",
	} {
		for _, gr := range []Guard{on, queueing(allOn)} {
			r := gr.Decide(bash("", c))
			if !strings.Contains(r.Why, ": the orchestrator never does it, whatever its permissions: "+enqueuesOnly+". "+askOperator) || !strings.Contains(r.Why, "queue_add") || r.Needs != "" || r.Call == "" {
				t.Errorf("%q: %+v", c, r)
			}
		}
	}
	if r := on.Decide(bash("", "flai accept S-0001 --by orchestrator --verified abc --evidence -")); r.Why != "" {
		t.Errorf("the orchestrator's acceptance without --batch is flai accept's to judge by the queue: %+v", r)
	}
}

// S-0491 (ADR-0195): while edit_subprojects is on, the orchestrator adds,
// changes, and removes a sub-project, with flai subproject and its
// --autocommit, which commits the change on main, or with subproject_edit;
// while it is off, whatever the others are, each is refused naming the
// permission. Listing them passes with every permission off.
func TestTheOrchestratorEditsSubprojectsByItsPermission(t *testing.T) {
	subprojecting := func(p manifest.Permissions) Guard {
		o := orchestrator(p)
		o.Commands = append(o.Commands, "subproject")
		return o
	}
	needs := "orchestration.permissions." + manifest.PermitEditSubprojects
	for _, e := range []Event{
		call(t, SubprojectEdit, `{"op":"add","name":"web","kind":"sveltekit"}`),
		call(t, SubprojectEdit, `{"op":"remove","name":"web"}`),
		bash("", "flai subproject add web --kind sveltekit --autocommit --trailer 'Co-Authored-By: someone <s@s>'"),
		bash("", "flai subproject set web --tags ui,app --autocommit"),
		bash("", "scripts/flai.sh --config c.json subproject remove web --autocommit --json"),
	} {
		for _, on := range []manifest.Permissions{{EditSubprojects: true}, allOn} {
			if r := subprojecting(on).Decide(e); r.Why != "" {
				t.Errorf("on: %s refused: %+v", described(e), r)
			}
		}
		for _, off := range []manifest.Permissions{{}, except(manifest.PermitEditSubprojects)} {
			r := subprojecting(off).Decide(e)
			if !strings.HasPrefix(r.Why, "the orchestrator cannot ") || !strings.Contains(r.Why, ": it needs "+needs+", which is off. "+askOperator) || r.Needs != needs || r.Call == "" {
				t.Errorf("off: %s: %+v", described(e), r)
			}
		}
	}
	if r := subprojecting(manifest.Permissions{}).Decide(call(t, SubprojectEdit, `{"op":"add","name":"web"}`)); r.Why != "the orchestrator cannot edit sub-projects: it needs "+needs+", which is off. "+askOperator || r.Call != SubprojectEdit {
		t.Errorf("the refusal of subproject_edit: %+v", r)
	}
	for _, e := range []Event{call(t, Subprojects, `{}`), bash("", "flai subproject list --json"), bash("", "flai subproject")} {
		if r := subprojecting(manifest.Permissions{}).Decide(e); r.Why != "" {
			t.Errorf("%s refused with every permission off: %+v", described(e), r)
		}
	}
}

// I-0230, S-0613: a redirection neither allows nor refuses the orchestrator's
// command line. The reads and the ordering by a policy that I-0230 found
// refused pass under flai's baseline role file with a redirection as they do
// without one, and its rules in Go judge each alike with one and without;
// flai serve status, which I-0318 found refused alike with one and without,
// passes alike since S-0680 counts it among the reads, and flai serve stop is
// refused alike. A call refused without a redirection is refused
// alike with one, wherever it stands, so that a redirection before the
// subcommand is not read as the command.
func TestARedirectionNeitherAllowsNorRefusesTheOrchestratorsCommand(t *testing.T) {
	served := func(gr Guard) Guard {
		gr.Commands = append(slices.Clone(gr.Commands), "queue", "serve")
		return gr
	}
	guards := func(p manifest.Permissions) map[string]Guard {
		return map[string]Guard{"its rules in Go": served(orchestrator(p)), "its baseline file": served(orchestrating(p, nil))}
	}
	for _, c := range []struct {
		without, with string
		refused       bool // refused without a redirection too
	}{
		{"flai order --by throughput --apply", "flai order --by throughput --apply 2>&1", false},
		{"flai order --by throughput --apply --json | jq .", "flai order --by throughput --apply --json 2>&1 | jq .", false},
		{"cd /home/alex/git/system-flow && flai order --by throughput --apply", "cd /home/alex/git/system-flow && flai order --by throughput --apply 2>&1", false},
		{"flai order --by throughput --apply", "flai order --by throughput --apply 2> /dev/null", false},
		{"flai board --json", "flai board --json 2>/dev/null", false},
		{"flai board --json", "flai board 2>/dev/null --json", false},
		{"flai board --json", "flai 2>/dev/null board --json", false},
		{"flai queue --json", "flai queue --json 2>/dev/null", false},
		{"flai serve status", "flai serve status 2>&1", false},
		{"flai serve stop", "flai serve stop 2>&1", true},
	} {
		for name, gr := range guards(allOn) {
			want, got := gr.Decide(bash("", c.without)), gr.Decide(bash("", c.with))
			if name == "its baseline file" && (want.Why != "") != c.refused {
				t.Fatalf("%s: %q without a redirection: %+v", name, c.without, want)
			}
			if got.Why != want.Why {
				t.Errorf("%s: %q: %q, want it judged as %q is: %q", name, c.with, got.Why, c.without, want.Why)
			}
		}
	}
	for _, c := range []struct {
		p       manifest.Permissions
		without string
		with    []string
	}{
		{allOn, "flai order S-0001 --top", []string{"flai order S-0001 --top 2>&1", "flai 2>&1 order S-0001 --top", "flai order 2>/dev/null S-0001 --top"}},
		{except(manifest.PermitOrderReady), "flai order --by throughput --apply", []string{"flai order --by throughput --apply 2>&1", "flai 2>/dev/null order --by throughput --apply"}},
		{except(manifest.PermitAcceptReviews), "flai accept S-0001 --by orchestrator", []string{"flai accept S-0001 --by orchestrator 2>&1", "flai 2>&1 accept S-0001 --by orchestrator", "flai >/dev/null 2>&1 accept S-0001 --by orchestrator"}},
		{except(manifest.PermitPromoteToReady), "flai move S-0001 ready", []string{"flai 2>/dev/null move S-0001 ready", "cd /w && flai move S-0001 ready >/dev/null 2>&1"}},
	} {
		for name, gr := range guards(c.p) {
			want := gr.Decide(bash("", c.without))
			if want.Why == "" {
				t.Fatalf("%s: %q passes without a redirection", name, c.without)
			}
			for _, line := range c.with {
				if r := gr.Decide(bash("", line)); r.Why != want.Why || r.Needs != want.Needs || r.Call != want.Call {
					t.Errorf("%s: %q: %+v, want it refused as %q is: %+v", name, line, r, c.without, want)
				}
			}
		}
	}
	// a shell's script is judged as the line is, its refusal naming the
	// shell's command line
	for name, gr := range guards(except(manifest.PermitPromoteToReady)) {
		line := "bash -c 'flai 2>&1 move S-0001 ready'"
		if r := gr.Decide(bash("", line)); !strings.Contains(r.Why, "it needs orchestration.permissions.promote_to_ready, which is off") || r.Needs != "orchestration.permissions."+manifest.PermitPromoteToReady {
			t.Errorf("%s: %q: %+v", name, line, r)
		}
	}
}

// acceptingFile is the orchestrator's baseline role file with the MCP tool
// accept granted under accept_reviews (ADR-0278), as the baseline grants it
// once its copies name the tool.
func acceptingFile(t *testing.T) *roles.Role {
	t.Helper()
	file := builtInFile(t, "orchestrator")
	if slices.ContainsFunc(file.Permissions, func(p roles.Permission) bool {
		return slices.ContainsFunc(p.Tools, func(c roles.Call) bool { return c.Call == Accept })
	}) {
		return file
	}
	return builtInFile(t, "orchestrator", "    tools: [queue_add]\n", "    tools: [queue_add, accept]\n")
}

// refusingFile is the orchestrator's baseline role file with accept taken
// out of what accept_reviews grants.
func refusingFile(t *testing.T) *roles.Role {
	t.Helper()
	file := builtInFile(t, "orchestrator")
	if slices.ContainsFunc(file.Permissions, func(p roles.Permission) bool {
		return slices.ContainsFunc(p.Tools, func(c roles.Call) bool { return c.Call == Accept })
	}) {
		return builtInFile(t, "orchestrator", "    tools: [queue_add, accept, resolve]\n", "    tools: [queue_add, resolve]\n")
	}
	return file
}

// ADR-0278 §2: the orchestrator calls the MCP tool accept only while
// accept_reviews is on, and the refusal names the story and the permission;
// no other session calls it, nor any sub-agent, whatever its permissions.
func TestOnlyTheOrchestratorCallsAcceptWhileAcceptReviewsIsOn(t *testing.T) {
	file := acceptingFile(t)
	needs := "orchestration.permissions." + manifest.PermitAcceptReviews
	accept := call(t, Accept, `{"story":"S-0001","verified":"abc1234","evidence":"Verdict: pass\n- 1: x"}`)
	for name, gr := range map[string]Guard{
		"accept_reviews on":   orchestrating(manifest.Permissions{AcceptReviews: true}, file),
		"every permission on": orchestrating(allOn, file),
	} {
		if r := gr.Decide(accept); r.Why != "" {
			t.Errorf("%s: accept refused: %+v", name, r)
		}
	}
	off := orchestrating(except(manifest.PermitAcceptReviews), file)
	if r := off.Decide(accept); r.Why != "the orchestrator cannot accept S-0001: it needs "+needs+", which is off. "+askOperator || r.Needs != needs || r.Call != "accept S-0001" {
		t.Errorf("off: accept: %+v", r)
	}
	if r := orchestrating(allOn, refusingFile(t)).Decide(accept); r.Why == "" {
		t.Error("a role file whose accept_reviews grants no accept lets the orchestrator call it")
	}
	story := Guard{Commands: g.Commands}
	if r := story.Decide(accept); r.Why != "only the orchestrator calls "+Accept+": "+orchestratorAccepts {
		t.Errorf("a story's agent: %+v", r)
	}
	if why := planGuard.Check(accept); !strings.HasPrefix(why, "the planner cannot call accept") {
		t.Errorf("the planner: %q", why)
	}
	sub := accept
	sub.AgentID, sub.AgentType = "a1", "verifier"
	for name, gr := range map[string]Guard{"a story's sub-agent": story, "the orchestrator's sub-agent": orchestrating(allOn, file)} {
		if r := gr.Decide(sub); r.Why == "" {
			t.Errorf("%s calls accept", name)
		}
	}
}

// ADR-0331 §3: the orchestrator calls the MCP tool resolve, and runs flai
// accept --resolve --by orchestrator in its shell, only while accept_reviews
// is on, as itself; a role file whose accept_reviews grants no resolve
// refuses it, and neither the planner nor any sub-agent calls it.
func TestTheOrchestratorAsksForRebaseAndResolveWhileAcceptReviewsIsOn(t *testing.T) {
	file := builtInFile(t, "orchestrator")
	needs := "orchestration.permissions." + manifest.PermitAcceptReviews
	on, off := orchestrating(manifest.Permissions{AcceptReviews: true}, file), orchestrating(except(manifest.PermitAcceptReviews), file)
	resolve := call(t, Resolve, `{"story":"S-0001"}`)
	for name, gr := range map[string]Guard{"accept_reviews on": on, "every permission on": orchestrating(allOn, file)} {
		if r := gr.Decide(resolve); r.Why != "" {
			t.Errorf("%s: resolve refused: %+v", name, r)
		}
	}
	if r := off.Decide(resolve); r.Why != "the orchestrator cannot ask for the rebase and resolve of S-0001: it needs "+needs+", which is off. "+askOperator || r.Needs != needs || r.Call != "resolve S-0001" {
		t.Errorf("off: resolve: %+v", r)
	}
	if r := (Guard{Commands: g.Commands}).Decide(resolve); r.Why != "only the orchestrator calls "+Resolve+": "+orchestratorResolves {
		t.Errorf("a story's agent: resolve: %+v", r)
	}
	ungranted := builtInFile(t, "orchestrator", "    tools: [queue_add, accept, resolve]\n", "    tools: [queue_add, accept]\n")
	if r := orchestrating(allOn, ungranted).Decide(resolve); r.Why == "" {
		t.Error("a role file whose accept_reviews grants no resolve lets the orchestrator call it")
	}
	if why := planGuard.Check(resolve); !strings.HasPrefix(why, "the planner cannot call resolve") {
		t.Errorf("the planner: %q", why)
	}
	sub := resolve
	sub.AgentID, sub.AgentType = "a1", "verifier"
	for name, gr := range map[string]Guard{"a story's sub-agent": {Commands: g.Commands}, "the orchestrator's sub-agent": orchestrating(allOn, file)} {
		if r := gr.Decide(sub); r.Why == "" {
			t.Errorf("%s calls resolve", name)
		}
	}
	for _, c := range []string{"flai accept S-0001 --resolve --by orchestrator", "scripts/flai.sh --config c.json accept --by=orchestrator s-1 --resolve --json"} {
		if r := on.Decide(bash("", c)); r.Why != "" {
			t.Errorf("on: %q refused: %+v", c, r)
		}
		if r := off.Decide(bash("", c)); !strings.Contains(r.Why, ": it needs "+needs+", which is off. "+askOperator) || r.Needs != needs {
			t.Errorf("off: %q: %+v", c, r)
		}
	}
	for _, c := range []string{"flai accept S-0001 --resolve", "flai accept S-0001 --resolve --by alex"} {
		if r := on.Decide(bash("", c)); r.Why != fmt.Sprintf("the orchestrator cannot run %q: %s. %s", c, acceptsAsSelf, askOperator) || r.Needs != needs {
			t.Errorf("on: %q: %+v", c, r)
		}
	}
}
