package hostapi

import (
	"encoding/json"
	"maps"
	"os"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
)

// The dashboard lists the methods it asks for (REQUIRED_METHODS in
// flaiover's agent.ts) and tells the designer when the connected flai lacks
// one. That list and this table are one contract kept in two languages; this
// test fails when they drift either way.
func TestTheDashboardAsksForExactlyWhatFlaiOffers(t *testing.T) {
	src, err := os.ReadFile("../../../flaiover/src/lib/server/agent.ts")
	if err != nil {
		t.Skip("flaiover is not beside flai in this checkout: " + err.Error())
	}
	block := regexp.MustCompile(`(?s)REQUIRED_METHODS = \[(.*?)\];`).FindSubmatch(src)
	if block == nil {
		t.Fatal("REQUIRED_METHODS not found in agent.ts")
	}
	asked := map[string]bool{}
	for _, m := range regexp.MustCompile(`'([a-z._]+)'`).FindAllSubmatch(block[1], -1) {
		asked[string(m[1])] = true
	}
	offered := Methods("test", nil)
	var missing, unasked []string
	for name := range asked {
		if _, ok := offered[name]; !ok {
			missing = append(missing, name)
		}
	}
	for name := range offered {
		if !asked[name] {
			unasked = append(unasked, name)
		}
	}
	sort.Strings(missing)
	sort.Strings(unasked)
	if len(missing) > 0 {
		t.Errorf("the dashboard asks for methods flai does not offer: %s", strings.Join(missing, ", "))
	}
	if len(unasked) > 0 {
		t.Errorf("flai offers methods the dashboard does not list in REQUIRED_METHODS: %s", strings.Join(unasked, ", "))
	}
}

// S-0420: agent.status's state carries each role under roles, by name, as a
// RoleState, and the dashboard types that entry as RoleState in flaiover's
// roles.ts. This test fails when the fields the two name drift either way,
// and when a field is not in the JSON flai answers; it skips while the
// dashboard does not type the entry yet.
func TestTheDashboardReadsTheRoleEntryFlaiAnswers(t *testing.T) {
	type run struct{}
	var answered map[string]any
	raw, err := json.Marshal(RoleState[run]{})
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &answered); err != nil {
		t.Fatal(err)
	}
	var fields []string
	rt := reflect.TypeFor[RoleState[run]]()
	for i := range rt.NumField() {
		name, _, _ := strings.Cut(rt.Field(i).Tag.Get("json"), ",")
		if _, ok := answered[name]; !ok {
			t.Errorf("the field %s is left out of the JSON when empty; the dashboard reads every field", name)
		}
		fields = append(fields, name)
	}
	if want := []string{"name", "role", "path", "item", "trigger", "action", "indicator", "run", "running", "runs", "held"}; !slices.Equal(fields, want) {
		t.Errorf("a role entry's fields are %v, want %v: change flaiover's RoleState with them", fields, want)
	}
	src, err := os.ReadFile("../../../flaiover/src/lib/roles.ts")
	if err != nil {
		t.Skip("flaiover's roles.ts is not beside flai in this checkout: " + err.Error())
	}
	block := regexp.MustCompile(`(?s)export (?:type RoleState(?:<[^>]*>)? = \{|interface RoleState(?:<[^>]*>)? \{)(.*?)\n\};?`).FindSubmatch(src)
	if block == nil {
		t.Skip("flaiover's roles.ts does not type RoleState yet")
	}
	var typed []string
	for _, m := range regexp.MustCompile(`(?m)^\t([a-z_]+)\??:`).FindAllSubmatch(block[1], -1) {
		typed = append(typed, string(m[1]))
	}
	sort.Strings(typed)
	sort.Strings(fields)
	if !slices.Equal(typed, fields) {
		t.Errorf("flaiover's RoleState types %v; flai answers %v", typed, fields)
	}
}

// ADR-0402 § 1: flai writes no action whose method is not a write the
// dashboard may call. Each action flai makes names a write the host API
// registers, its params with a request_id pass that write's own check, and
// the host action the host API serves with it is the one its spec names.
// accept.run names none statically: it needs forge, through its spec's needs,
// only where the project accepts by pull request. The actions a refusal
// carries (actions.RefusalExamples) are held to the same contract.
func TestEveryActionFlaiMakesNamesAWriteTheDashboardMayCall(t *testing.T) {
	needs := map[string]string{ // method: the host action it needs, "" for none
		"accept.resolve":    "",
		"kluster.deploy":    ActionKluster,
		"checks.run":        ActionChecks,
		"kluster.up":        ActionKluster,
		"kluster.teardown":  ActionKluster,
		"kluster.promote":   ActionKluster,
		"test.run":          ActionChecks,
		"images.ensure":     ActionAgent,
		"host.upgrade":      ActionHost,
		"settings.action":   ActionSettings,
		"budget.clear":      ActionSettings,
		"queue.hold":        ActionMergeQueue,
		"queue.add":         ActionMergeQueue,
		"main.stash":        "", // S-1046: asked for from the dirty-main hold itself, as accept.run is
		"publish.run":       ActionPush,
		"accept.run":        "",
		"story.start":       "",
		"verify.run":        ActionChecks,
		"upgrade.start":     ActionTemplateUpgrade,
		"host.process":      ActionHost,
		"curate.run":        ActionCurate,
		"plan.run":          ActionPlan,
		"analyze.run":       ActionAnalyze,
		"orchestrate.start": ActionOrchestrate,
		"item.move":         "",
		"item.criteria":     "",
		"thread.new":        "",
		"settings.manifest": ActionSettings,
		"agent.start":       ActionAgent,
		// S-1043: opening a story's narrative, as the other stream writes, under none
		"stream.open": "",
		// S-1040: the host-wide checks' writes, under settings for every project
		"settings.checks_move":  ActionSettings,
		"settings.checks_clear": ActionSettings,
		// S-1042: a story's branch pushed to the forge, under forge
		"forge.push": ActionForge,
		// S-1056: an agent refusal's steps, the harness's under settings for every project
		"settings.harness": ActionSettings,
		"agent.restart":    ActionAgent,
		"agent.stop":       ActionAgent,
	}
	local := withDocs(t)
	// A method that refuses a project not under pull-request acceptance
	// builds its action's params in one that is (S-1042).
	pr := underPullRequest(t, withDocs(t))
	inPullRequest := map[string]bool{"forge.push": true}
	offered := Methods("test", nil)
	for _, a := range append(actions.Examples(), actions.RefusalExamples()...) {
		sp, ok := writeSpec(a.Method)
		if !ok {
			t.Errorf("%s (%q) names no write the host API registers", a.Method, a.Label)
			continue
		}
		if _, ok := offered[a.Method]; !ok {
			t.Errorf("%s is in a spec table but not among the methods the host API offers", a.Method)
		}
		params := maps.Clone(a.Params)
		if params == nil {
			params = map[string]any{}
		}
		params["request_id"] = "contract-0001"
		raw, _ := json.Marshal(params)
		p := local
		if inPullRequest[a.Method] {
			p = pr
		}
		args, stdin, e := sp.build(p, raw)
		if e != nil {
			t.Errorf("%s refuses the params its action gives, %s: %s", a.Method, raw, e.Message)
		}
		// A param the method does not read decodes without complaint, so each
		// is renamed in turn: the build must then answer otherwise.
		for key := range a.Params {
			renamed := maps.Clone(params)
			delete(renamed, key)
			renamed["unread_"+key] = a.Params[key]
			other, _ := json.Marshal(renamed)
			oargs, ostdin, oe := sp.build(p, other)
			if oe == nil && e == nil && slices.Equal(args, oargs) && stdin == ostdin {
				t.Errorf("%s does not read the param %s its action gives: %s builds as %s does", a.Method, key, other, raw)
			}
		}
		want, known := needs[a.Method]
		if !known {
			t.Errorf("%s has no expected host action in this test: add it to needs", a.Method)
			continue
		}
		if got, _ := writeAction(a.Method); got != want {
			t.Errorf("%s needs the host action %q, the test expects %q", a.Method, got, want)
		}
		if sp.actionOf != nil {
			if got := sp.actionOf(p, raw); got != want {
				t.Errorf("%s with %s is the host action %q, the test expects %q", a.Method, raw, got, want)
			}
		}
	}
}

// writeTables, which an action's method is looked up in, lists exactly the
// writes writeMethods makes, so that a table added to one is added to the other.
func TestTheActionLookupSeesEveryWrite(t *testing.T) {
	listed := map[string]bool{}
	for _, table := range writeTables(time.Now, systemGit) {
		for name := range table {
			listed[name] = true
		}
	}
	made := writeMethods(nil, time.Now, Host{})
	for name := range made {
		if !listed[name] {
			t.Errorf("writeMethods makes %s, which writeTables does not list", name)
		}
	}
	for name := range listed {
		if _, ok := made[name]; !ok {
			t.Errorf("writeTables lists %s, which writeMethods does not make", name)
		}
	}
	if _, ok := writeSpec("resolve.status"); ok {
		t.Error("resolve.status is a read, not a write an action may name")
	}
	if _, ok := writeSpec("no.such"); ok {
		t.Error("a method no table holds is taken for a write")
	}
}
