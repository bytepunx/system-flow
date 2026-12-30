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

// The dashboard keeps the methods it asks for in one table (METHODS in
// flaiover's agent.ts) and tells the designer when the connected flai lacks
// one. That table and this one are one contract kept in two languages; this
// test fails when they drift either way.
func TestTheDashboardAsksForExactlyWhatFlaiOffers(t *testing.T) {
	src, err := os.ReadFile("../../../flaiover/src/lib/server/agent.ts")
	if err != nil {
		t.Skip("flaiover is not beside flai in this checkout: " + err.Error())
	}
	offered := slices.Sorted(maps.Keys(Methods("test", nil)))
	for _, fault := range methodDrift(string(src), offered) {
		t.Error(fault)
	}
}

// methodDrift says how the table METHODS in src, the source of flaiover's
// agent.ts, differs from the methods flai offers: nothing when they are the
// same, and a fault when it finds no table, or a line in it that it cannot
// read as a method's row.
func methodDrift(src string, offered []string) []string {
	table := regexp.MustCompile(`(?s)\nexport const METHODS\b[^=\n]*= \{\n(.*?)\n\};\n`).FindStringSubmatch(src)
	if table == nil {
		return []string{"the table METHODS is not found in agent.ts"}
	}
	row := regexp.MustCompile(`^'([a-z._]+)': '[^']*',$`)
	var faults, asked []string
	for line := range strings.Lines(table[1]) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		m := row.FindStringSubmatch(line)
		if m == nil {
			faults = append(faults, "a line of METHODS in agent.ts is not one method and its release with a comma after: "+line)
			continue
		}
		asked = append(asked, m[1])
	}
	for _, name := range asked {
		if !slices.Contains(offered, name) {
			faults = append(faults, "the dashboard asks for a method flai does not offer: "+name)
		}
	}
	for _, name := range offered {
		if !slices.Contains(asked, name) {
			faults = append(faults, "flai offers a method the dashboard does not list in METHODS: "+name)
		}
	}
	return faults
}

// Each way the dashboard's table and flai's methods can differ is a fault of
// methodDrift, a table it does not find among them, so that the contract test
// never passes on a table it did not read.
func TestMethodDriftNamesWhatDiffers(t *testing.T) {
	const head = "\nexport const METHODS: Readonly<Record<string, string>> = {\n"
	const table = head + "\t// S-0001: a comment that names 'doc.get'\n\t'board.get': '',\n\t'item.new': '1.2.3',\n};\n"
	offered := []string{"board.get", "item.new"}
	for _, c := range []struct {
		name, src string
		offered   []string
		want      []string
	}{
		{"the same", table, offered, nil},
		{"no table", "\nexport const REQUIRED_METHODS = [\n\t'board.get',\n\t'item.new'\n];\n", offered,
			[]string{"the table METHODS is not found in agent.ts"}},
		{"flai lacks one", table, []string{"board.get"},
			[]string{"the dashboard asks for a method flai does not offer: item.new"}},
		{"flai offers one more", table, []string{"board.get", "doc.get", "item.new"},
			[]string{"flai offers a method the dashboard does not list in METHODS: doc.get"}},
		{"a row it cannot read", head + "\t'board.get': '',\n\t'item.new': '1.2.3'\n};\n", []string{"board.get"},
			[]string{"a line of METHODS in agent.ts is not one method and its release with a comma after: 'item.new': '1.2.3'"}},
	} {
		if got := methodDrift(c.src, c.offered); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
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
