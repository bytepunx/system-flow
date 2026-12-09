package workflow

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"
)

// S-0806: NamedSuites lists every suite the file names, where, and on which
// line, transitions first, then states, then verify_at's points, and whether
// any place names all.
func TestNamedSuites(t *testing.T) {
	named, all := mustParse(t, suited).NamedSuites()
	want := []Named{
		{Suite: "static", Where: WhereTransition, Name: "review → integration", Line: 16},
		{Suite: "behavior", Where: WhereTransition, Name: "review → integration", Line: 16},
		{Suite: "behavior", Where: WhereTransition, Name: "review → done", Line: 22},
		{Suite: "integration", Where: WhereState, Name: "integration", Line: 11},
		{Suite: "smoke", Where: WhereState, Name: "integration", Line: 11},
		{Suite: "static", Where: WherePoint, Name: VerifyAtCI, Line: 27},
		{Suite: "behavior", Where: WherePoint, Name: VerifyAtCI, Line: 27},
	}
	if !slices.Equal(named, want) || !all {
		t.Errorf("NamedSuites: %+v, %v; want %+v, true", named, all, want)
	}
}

// S-0806: a file that names all alone lists no suite and says so; one that
// names some lists them without all; one that names none lists nothing.
func TestNamedSuitesOfAllSomeAndNone(t *testing.T) {
	named, all := mustParse(t, strings.Replace(minimal, "to: done}", "to: done, verify: all}", 1)).NamedSuites()
	if len(named) != 0 || !all {
		t.Errorf("verify: all: %+v, %v; want none, true", named, all)
	}
	some := strings.Replace(minimal, "  - {from: backlog, to: done}\n", "  - {from: backlog, to: done}\nverify_at: {publish: [smoke]}\n", 1)
	named, all = mustParse(t, some).NamedSuites()
	if want := []Named{{Suite: "smoke", Where: WherePoint, Name: VerifyAtPublish, Line: 10}}; !slices.Equal(named, want) || all {
		t.Errorf("verify_at: {publish: [smoke]}: %+v, %v; want %+v, false", named, all, want)
	}
	named, all = mustParse(t, minimal).NamedSuites()
	if named != nil || all {
		t.Errorf("a file naming none: %+v, %v", named, all)
	}
}

// S-0806 (TH-1289): a file uses ADR-0312's keys when any transition gives
// verify, any state runs, or the file verify_at, each alone; one that gives
// none of them does not, and reads as the baseline's.
func TestUsesSuiteKeys(t *testing.T) {
	if mustParse(t, minimal).UsesSuiteKeys() {
		t.Error("a file giving none of verify, runs, and verify_at uses them")
	}
	for name, text := range map[string]string{
		"verify":    strings.Replace(minimal, "to: done}", "to: done, verify: [static]}", 1),
		"verify_at": strings.Replace(minimal, "  - {from: backlog, to: done}\n", "  - {from: backlog, to: done}\nverify_at: {publish: [smoke]}\n", 1),
	} {
		if !mustParse(t, text).UsesSuiteKeys() {
			t.Errorf("a file giving %s alone does not use the keys", name)
		}
	}
	w := mustParse(t, minimal)
	w.States[0].Runs = &Runs{Kluster: []string{KlusterDeploy}}
	if !w.UsesSuiteKeys() {
		t.Error("a file giving a state's runs alone does not use the keys")
	}
	if !mustParse(t, suited).UsesSuiteKeys() {
		t.Error("the suited file does not use the keys")
	}
}

// S-0806: Clone copies a transition's verify, a state's runs, and verify_at,
// so a change to the copy leaves the original as it was.
func TestCloneCopiesVerifyRunsAndVerifyAt(t *testing.T) {
	w := mustParse(t, suited)
	c := w.Clone()
	c.Transitions[1].Verify.Suites.Names[0] = "changed"
	c.Transitions[1].Verify.Severity = SeverityWarn
	c.States[2].Runs.Suites.Names[0] = "changed"
	c.States[2].Runs.Kluster[0] = "changed"
	c.States[1].Runs.Line = 0
	c.VerifyAt.CI.Names[0] = "changed"
	c.VerifyAt.Batch.All = false
	if v := w.Transitions[1].Verify; v.Suites.Names[0] != "static" || v.Severity != "" {
		t.Errorf("the original's verify changed: %+v", v)
	}
	if r := w.States[2].Runs; r.Suites.Names[0] != "integration" || r.Kluster[0] != KlusterDeploy {
		t.Errorf("the original's runs changed: %+v", r)
	}
	if w.States[1].Runs.Line != 7 {
		t.Error("the original's runs is the copy's")
	}
	if w.VerifyAt.CI.Names[0] != "static" || !w.VerifyAt.Batch.All {
		t.Errorf("the original's verify_at changed: %+v", w.VerifyAt)
	}
	if m := mustParse(t, minimal).Clone(); m.VerifyAt != (VerifyAt{}) || m.Transitions[0].Verify != nil || m.States[0].Runs != nil {
		t.Errorf("a clone of a file giving none of them: %+v", m)
	}
}

// S-0806: a file that gives none of the keys reads as JSON as it did before
// them; one that does gives each where it is.
func TestJSONOfVerifyRunsAndVerifyAt(t *testing.T) {
	plain, err := json.Marshal(mustParse(t, minimal))
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"verify_at"`, `"verify"`, `"runs"`} {
		if strings.Contains(string(plain), key) {
			t.Errorf("a file giving none of them has %s in its JSON: %s", key, plain)
		}
	}
	got, err := json.Marshal(mustParse(t, suited))
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{
		`"verify":{"suites":{"all":true,"line":15},"line":15}`,
		`"verify":{"suites":{"all":true,"line":20},"severity":"warn","line":19}`,
		`"runs":{"kluster":["deploy","checks"],"line":7}`,
		`"runs":{"suites":{"names":["integration","smoke"],"line":11},"kluster":["deploy"],"line":10}`,
		`"verify_at":{"batch":{"all":true,"line":25},"ci":{"names":["static","behavior"],"line":27}}`,
	} {
		if !strings.Contains(string(got), part) {
			t.Errorf("JSON lacks %s: %s", part, got)
		}
	}
}

// S-0812: SuitesAt is the file's verify_at for a point, nil for a point it
// does not name though it uses the keys; a file that gives none of the keys
// reads as the baseline's, all at batch and ci and nothing at publish; and a
// word that is no point gets nil from either.
func TestSuitesAt(t *testing.T) {
	w := mustParse(t, suited)
	if s := w.SuitesAt(VerifyAtCI); s == nil || s.All || !slices.Equal(s.Names, []string{"static", "behavior"}) {
		t.Errorf("ci: %+v, want static, behavior", s)
	}
	if s := w.SuitesAt(VerifyAtBatch); s == nil || !s.All {
		t.Errorf("batch: %+v, want all", s)
	}
	if s := w.SuitesAt(VerifyAtPublish); s != nil {
		t.Errorf("publish, which the file does not name: %+v, want nil", s)
	}
	// a copy: changing it leaves the workflow as it was
	w.SuitesAt(VerifyAtCI).Names[0] = "changed"
	if w.VerifyAt.CI.Names[0] != "static" {
		t.Errorf("SuitesAt shares its list with the workflow: %+v", w.VerifyAt.CI)
	}

	plain := mustParse(t, minimal)
	for point, all := range map[string]bool{VerifyAtBatch: true, VerifyAtCI: true} {
		if s := plain.SuitesAt(point); s == nil || s.All != all || s.Names != nil {
			t.Errorf("%s of a file giving none of the keys: %+v, want the baseline's all", point, s)
		}
	}
	if s := plain.SuitesAt(VerifyAtPublish); s != nil {
		t.Errorf("publish of a file giving none of the keys: %+v, want the baseline's none", s)
	}

	// a file that uses the keys without verify_at names no point
	keyed := mustParse(t, strings.Replace(minimal, "to: done}", "to: done, verify: [static]}", 1))
	if s := keyed.SuitesAt(VerifyAtCI); s != nil {
		t.Errorf("ci of a file with verify and no verify_at: %+v, want nil", s)
	}
	for _, f := range []Workflow{w, plain} {
		if s := f.SuitesAt("deploy"); s != nil {
			t.Errorf("a word that is no point: %+v, want nil", s)
		}
	}
}

// whenBoard gives verify.when on three transitions: the move to review with
// suites: all, on lines 14 to 19, and the move back to backlog and the
// acceptance with a list.
const whenBoard = `---
title: Board
updated: 2026-12-09
status: active
states:
  - {name: backlog, kind: queue, initial: true}
  - {name: in-progress, kind: active}
  - {name: review, kind: waiting}
  - {name: done, kind: accepted}
transitions:
  - {from: backlog, to: in-progress}
  - from: in-progress
    to: review
    verify:
      suites: all
      severity: warn
      when:
        integration: [flai/**, template/**]
        smoke: ["flai/**"]
  - {from: in-progress, to: backlog, verify: {suites: [static, smoke], when: {smoke: [docs/**, flai/**]}}}
  - {from: review, to: done, verify: {suites: [static, integration], when: {integration: ["flai/**", "!flai/docs/**"]}}}
---
`

// S-0917 (ADR-0359 §1): a transition's verify gives when with suites: all
// and with a list, each suite's patterns in their order, and the line of
// its when key; a verify without when gives none.
func TestParseReadsVerifyWhen(t *testing.T) {
	w := mustParse(t, whenBoard)
	review := w.Transitions[1].Verify
	if review == nil || !review.Suites.All || review.Severity != SeverityWarn || review.Line != 14 || review.WhenLine != 17 {
		t.Fatalf("the move to review's verify: %+v", review)
	}
	want := map[string][]string{"integration": {"flai/**", "template/**"}, "smoke": {"flai/**"}}
	if !maps.EqualFunc(review.When, want, slices.Equal) {
		t.Errorf("the move to review's when: %v, want %v", review.When, want)
	}
	done := w.Transitions[3].Verify
	if done == nil || !slices.Equal(done.Suites.Names, []string{"static", "integration"}) || done.WhenLine != 21 ||
		!maps.EqualFunc(done.When, map[string][]string{"integration": {"flai/**", "!flai/docs/**"}}, slices.Equal) {
		t.Errorf("the acceptance's verify: %+v", done)
	}
	for _, text := range []string{suited, minimal} {
		for _, tr := range mustParse(t, text).Transitions {
			if tr.Verify != nil && (tr.Verify.When != nil || tr.Verify.WhenLine != 0) {
				t.Errorf("a verify without when gives one: %+v", tr.Verify)
			}
		}
	}
	got, err := json.Marshal(review)
	if err != nil {
		t.Fatal(err)
	}
	if part := `"when":{"integration":["flai/**","template/**"],"smoke":["flai/**"]},"line":14,"when_line":17`; !strings.Contains(string(got), part) {
		t.Errorf("JSON lacks %s: %s", part, got)
	}
}

// S-0917 (ADR-0359 §1): a when the parser refuses, as workflow.file on its
// line and field: one that names no suite or gives no value, a suite that
// is all, not kebab-case, given twice, or that a list of suites does not
// name, a suite with no pattern, and a pattern that is not valid; when on
// verify_at or a state's runs is an unknown key.
func TestParseRefusesABadVerifyWhen(t *testing.T) {
	swap := func(repl string) string {
		return strings.Replace(minimal, "to: done}", "to: done, verify: "+repl+"}", 1)
	}
	cases := []struct {
		name, content string
		line          int
		field, says   string
	}{
		{"a suite the list does not name", swap("{suites: [static], when: {smoke: [flai/**]}}"), 9, "transitions[0].verify.when.smoke", "when gives suite smoke patterns, but verify's suites, static, do not name it"},
		{"an empty pattern list", swap("{suites: all, when: {smoke: []}}"), 9, "transitions[0].verify.when.smoke", "when gives suite smoke no path pattern"},
		{"a pattern list of no value", swap("{suites: all, when: {smoke: null}}"), 9, "transitions[0].verify.when.smoke", "when gives suite smoke no path pattern"},
		{"an absolute pattern", swap("{suites: [smoke], when: {smoke: [flai/**, /etc]}}"), 9, "transitions[0].verify.when.smoke[1]", `when's pattern "/etc" of suite smoke is an absolute path`},
		{"a ** inside a segment", swap("{suites: all, when: {smoke: [\"flai/a**\"]}}"), 9, "transitions[0].verify.when.smoke[0]", "has ** inside a segment"},
		{"an empty pattern", swap("{suites: all, when: {smoke: [\"\"]}}"), 9, "transitions[0].verify.when.smoke[0]", "is empty"},
		{"a ! alone", swap("{suites: all, when: {smoke: [\"!\"]}}"), 9, "transitions[0].verify.when.smoke[0]", "is empty"},
		{"an empty when", swap("{suites: all, when: {}}"), 9, "transitions[0].verify.when", "verify's when names no suite"},
		{"a when of no value", swap("{suites: all, when: null}"), 9, "transitions[0].verify.when", "verify's when gives no value"},
		{"a when that is a list", swap("{suites: all, when: [flai/**]}"), 9, "transitions[0].verify.when", ""},
		{"a pattern list that is a word", swap("{suites: all, when: {smoke: flai/**}}"), 9, "transitions[0].verify.when.smoke", ""},
		{"a suite that is all", swap("{suites: all, when: {all: [flai/**]}}"), 9, "transitions[0].verify.when.all", "all names every suite"},
		{"a suite not kebab-case", swap("{suites: all, when: {Smoke: [flai/**]}}"), 9, "transitions[0].verify.when.Smoke", `when's suite "Smoke" is not kebab-case`},
		{"a suite twice", swap("{suites: all, when: {smoke: [flai/**], smoke: [docs/**]}}"), 9, "", ""},
		{"when beside a list verify", swap("[static], when: {static: [flai/**]}"), 9, "", ""},
		{"when on verify_at", strings.Replace(minimal, "transitions:\n", "verify_at: {batch: all, when: {smoke: [flai/**]}}\ntransitions:\n", 1), 8, "verify_at.when", "unknown field"},
		{"when on a state's runs", strings.Replace(minimal, "{name: done, kind: accepted}", "{name: done, kind: accepted, runs: {suites: all, when: {smoke: [flai/**]}}}", 1), 7, "states[1].runs.when", "unknown field"},
		{"a bad pattern on its own line", strings.Replace(whenBoard, `smoke: ["flai/**"]`, `smoke: ["flai//x"]`, 1), 19, "transitions[1].verify.when.smoke[0]", "has an empty segment"},
		{"a suite on its own line the list lacks", strings.Replace(whenBoard, "suites: all\n", "suites: [integration]\n", 1), 19, "transitions[1].verify.when.smoke", "do not name it"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, p := Parse("design/workflows/board.md", tc.content)
			if p == nil {
				t.Fatal("parsed, want a problem")
			}
			if p.Code != CodeFile || p.Line != tc.line || (tc.field != "" && p.Field != tc.field) || !strings.Contains(p.Message, tc.says) {
				t.Errorf("got %s (line %d, field %q), want line %d, field %q, saying %q", p, p.Line, p.Field, tc.line, tc.field, tc.says)
			}
		})
	}
}

// S-0917 (ADR-0359 §2): Split answers, of the suites a verify's when
// conditions, those a story's claim or changed paths match and those left
// to the batch, sorted; a ! pattern excludes; a verify without when, or
// none, answers nothing.
func TestVerifySplit(t *testing.T) {
	w := mustParse(t, whenBoard)
	review, done := w.Transitions[1].Verify, w.Transitions[3].Verify
	cases := []struct {
		name           string
		v              *Verify
		claim, changed []string
		needed, left   []string
	}{
		{"a claim every suite matches", review, []string{"flai/internal/check"}, nil, []string{"integration", "smoke"}, nil},
		{"a story that matches none", review, []string{"docs/users"}, []string{"docs/users/guide.md"}, nil, []string{"integration", "smoke"}},
		{"a changed path one suite matches", review, []string{"docs/users"}, []string{"template/root/x.md"}, []string{"integration"}, []string{"smoke"}},
		{"a sub-project's path as the claim", review, []string{"flai"}, nil, []string{"integration", "smoke"}, nil},
		{"a path a ! pattern excludes", done, nil, []string{"flai/docs/a.md"}, nil, []string{"integration"}},
		{"a path the list's pattern matches", done, nil, []string{"flai/cmd/a.go"}, []string{"integration"}, nil},
		{"a verify without when", mustParse(t, suited).Transitions[1].Verify, []string{"flai"}, nil, nil, nil},
		{"no verify", nil, []string{"flai"}, nil, nil, nil},
	}
	for _, tc := range cases {
		needed, left := tc.v.Split(tc.claim, tc.changed)
		if !slices.Equal(needed, tc.needed) || !slices.Equal(left, tc.left) {
			t.Errorf("%s: needed %v, left %v; want %v, %v", tc.name, needed, left, tc.needed, tc.left)
		}
	}
}

// S-0917 (ADR-0359 §3, §5): WhenFrom joins the when of each transition out
// of a state, a suite's patterns in file order and each once, and leaves
// out a suite one of them needs without when; GivesVerifyWhen is true once
// any transition gives when; a file with no when, or none of ADR-0312's
// keys, answers neither.
func TestWhenFromAndGivesVerifyWhen(t *testing.T) {
	w := mustParse(t, whenBoard)
	if !w.GivesVerifyWhen() {
		t.Error("a file giving verify.when does not say so")
	}
	want := map[string][]string{"integration": {"flai/**", "template/**"}, "smoke": {"flai/**", "docs/**"}}
	if got := w.WhenFrom(TypeStory, "in-progress"); !maps.EqualFunc(got, want, slices.Equal) {
		t.Errorf("WhenFrom(in-progress): %v, want %v", got, want)
	}
	if got := w.WhenFrom(TypeStory, "review"); !maps.EqualFunc(got, map[string][]string{"integration": {"flai/**", "!flai/docs/**"}}, slices.Equal) {
		t.Errorf("WhenFrom(review): %v", got)
	}
	if got := w.WhenFrom(TypeStory, "backlog"); got != nil {
		t.Errorf("WhenFrom(backlog), a move with no verify: %v, want nil", got)
	}
	// the move back needs smoke without when, so smoke is needed there
	listed := mustParse(t, strings.Replace(whenBoard, "verify: {suites: [static, smoke], when: {smoke: [docs/**, flai/**]}}", "verify: [static, smoke]", 1))
	if got := listed.WhenFrom(TypeStory, "in-progress"); !maps.EqualFunc(got, map[string][]string{"integration": {"flai/**", "template/**"}}, slices.Equal) {
		t.Errorf("WhenFrom(in-progress) with smoke needed without when: %v, want integration's alone", got)
	}
	all := mustParse(t, strings.Replace(whenBoard, "verify: {suites: [static, smoke], when: {smoke: [docs/**, flai/**]}}", "verify: all", 1))
	if got := all.WhenFrom(TypeStory, "in-progress"); got != nil {
		t.Errorf("WhenFrom(in-progress) with verify: all beside: %v, want nil", got)
	}
	if !all.GivesVerifyWhen() {
		t.Error("a file with when on one transition does not say so")
	}
	for name, f := range map[string]Workflow{"suited": mustParse(t, suited), "minimal": mustParse(t, minimal), "baseline": Baseline()} {
		if f.GivesVerifyWhen() {
			t.Errorf("%s gives verify.when", name)
		}
		for _, s := range []string{"backlog", "in-progress", "review", "integration"} {
			if got := f.WhenFrom(TypeStory, s); got != nil {
				t.Errorf("%s's WhenFrom(%s): %v, want nil", name, s, got)
			}
		}
	}
	// WhenOf is a copy, nil for no verify
	when := w.Transitions[1].Verify.WhenOf()
	when["smoke"][0] = "changed"
	if w.Transitions[1].Verify.When["smoke"][0] != "flai/**" {
		t.Error("WhenOf shares its lists with the verify")
	}
	var none *Verify
	if none.WhenOf() != nil {
		t.Error("WhenOf of no verify is not nil")
	}
}

// S-0917 (ADR-0359 §1): NamedSuites lists the suites a verify of all names
// in its when, on when's line, so that flai check holds them against the
// tiers; a list's when adds none, its suites being the list's.
func TestNamedSuitesOfAWhen(t *testing.T) {
	named, all := mustParse(t, whenBoard).NamedSuites()
	want := []Named{
		{Suite: "integration", Where: WhereTransition, Name: "in-progress → review", Line: 17},
		{Suite: "smoke", Where: WhereTransition, Name: "in-progress → review", Line: 17},
		{Suite: "static", Where: WhereTransition, Name: "in-progress → backlog", Line: 20},
		{Suite: "smoke", Where: WhereTransition, Name: "in-progress → backlog", Line: 20},
		{Suite: "static", Where: WhereTransition, Name: "review → done", Line: 21},
		{Suite: "integration", Where: WhereTransition, Name: "review → done", Line: 21},
	}
	if !slices.Equal(named, want) || !all {
		t.Errorf("NamedSuites: %+v, %v; want %+v, true", named, all, want)
	}
}
