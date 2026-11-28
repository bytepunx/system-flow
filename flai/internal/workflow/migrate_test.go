package workflow

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// thisRepository's tiers are system-flow.yaml's: integration and smoke queue
// tiers with when, race and gateway manual in their suites.
var thisRepository = []QueueTier{
	{Name: "lint", Suite: "static"},
	{Name: "go-test", Suite: "behavior"},
	{Name: "integration", Queue: true, When: []string{"flai/**", "template/**"}},
	{Name: "race", Suite: "integration", Manual: true},
	{Name: "smoke", Queue: true, When: []string{"flai/**", "template/**"}},
	{Name: "gateway", Suite: "smoke", Manual: true},
}

// S-0813 (ADR-0323 §1): a suite all of whose tiers that are not manual are
// queue tiers without when is left to the batch and out of the move to
// review's verify; every other suite stays, in the order the tiers first
// name it; a manual-only suite is in neither; and when none or every suite
// would be left, the move verifies all.
func TestMigrateQueueKeys(t *testing.T) {
	for _, c := range []struct {
		name   string
		tiers  []QueueTier
		keys   bool
		review Suites
		left   []string
		mixed  []MixedTier
	}{
		{name: "no queue keys", tiers: []QueueTier{{Name: "lint", Suite: "static"}, {Name: "go-test", Suite: "behavior"}},
			review: Suites{All: true}},
		{name: "a queue suite is left", tiers: []QueueTier{
			{Name: "lint", Suite: "static"}, {Name: "integration", Queue: true}, {Name: "go-test", Suite: "behavior"},
			{Name: "e2e", Suite: "integration", Queue: true}, {Name: "smoke"},
		}, keys: true, review: Suites{Names: []string{"static", "behavior", "smoke"}}, left: []string{"integration"}},
		{name: "this repository's when keeps its suites", tiers: thisRepository, keys: true, review: Suites{All: true}},
		{name: "a when alone keeps its suite", tiers: []QueueTier{{Name: "lint"}, {Name: "smoke", When: []string{"flai/**"}}},
			keys: true, review: Suites{All: true}},
		{name: "a mixed suite stays and is reported", tiers: []QueueTier{
			{Name: "lint", Suite: "static"}, {Name: "go-test", Suite: "behavior"}, {Name: "slow", Suite: "behavior", Queue: true},
			{Name: "smoke", Queue: true},
		}, keys: true, review: Suites{Names: []string{"static", "behavior"}}, left: []string{"smoke"},
			mixed: []MixedTier{{Tier: "slow", Suite: "behavior"}}},
		{name: "a queue tier beside a when tier is reported", tiers: []QueueTier{
			{Name: "lint"}, {Name: "a", Suite: "slow", Queue: true}, {Name: "b", Suite: "slow", Queue: true, When: []string{"x/**"}},
		}, keys: true, review: Suites{All: true}, mixed: []MixedTier{{Tier: "a", Suite: "slow"}}},
		{name: "a manual-only suite is not listed", tiers: []QueueTier{
			{Name: "gateway", Manual: true}, {Name: "lint"}, {Name: "smoke", Queue: true}, {Name: "race", Suite: "smoke", Manual: true},
		}, keys: true, review: Suites{Names: []string{"lint"}}, left: []string{"smoke"}},
		{name: "every suite left verifies all", tiers: []QueueTier{{Name: "a", Queue: true}, {Name: "b", Queue: true}, {Name: "m", Manual: true}},
			keys: true, review: Suites{All: true}, left: []string{"a", "b"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := MigrateQueueKeys(c.tiers)
			if m.Keys != c.keys || !reflect.DeepEqual(m.Review, c.review) || !slices.Equal(m.Left, c.left) || !slices.Equal(m.Mixed, c.mixed) {
				t.Errorf("MigrateQueueKeys = %+v; want keys %v, review %+v, left %v, mixed %v", m, c.keys, c.review, c.left, c.mixed)
			}
		})
	}
}

// S-0813: Lines are the baseline's suite lines, each on one line, with the
// migration's verify on the move to review.
func TestQueueMigrationLines(t *testing.T) {
	rest := "; on the transition from review to done by acceptance, verify: all; on the state review, runs: {kluster: [deploy, checks]}; at the top level, verify_at: {batch: all, ci: all}"
	for _, c := range []struct {
		review Suites
		want   string
	}{
		{Suites{All: true}, "on the transition from in-progress to review, verify: {suites: all, severity: warn}" + rest},
		{Suites{Names: []string{"static", "behavior"}}, "on the transition from in-progress to review, verify: {suites: [static, behavior], severity: warn}" + rest},
	} {
		if got := (QueueMigration{Review: c.review}).Lines(); got != c.want {
			t.Errorf("Lines of %+v:\n got %s\nwant %s", c.review, got, c.want)
		}
	}
}

// S-0813: Apply rewrites the baseline's move to review to verify the
// migration's suites, severity warn, and leaves every other part of the file
// as the baseline gives it, so that it parses with no error.
func TestApplyOnTheBaseline(t *testing.T) {
	m := QueueMigration{Keys: true, Review: Suites{Names: []string{"static", "behavior"}}, Left: []string{"integration"}}
	out, err := m.Apply(BaselinePath, baselineFile)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	got, prob := Parse(BaselinePath, out)
	if prob != nil {
		t.Fatalf("Parse of the result: %s", prob)
	}
	if errs := errorsOf(got.Findings()); len(errs) > 0 {
		t.Errorf("the result has errors: %+v", errs)
	}
	i, ok := reviewMove(got)
	if !ok || got.Transitions[i].Verify == nil {
		t.Fatalf("the result has no verify on the move to review")
	}
	v := got.Transitions[i].Verify
	if v.Suites.All || !slices.Equal(v.Suites.Names, m.Review.Names) || v.Severity != SeverityWarn {
		t.Errorf("the move to review verifies %+v; want %v, severity warn", v, m.Review.Names)
	}
	want := Baseline()
	want.Transitions[i].Verify.Suites = Suites{Names: m.Review.Names, Line: want.Transitions[i].Verify.Suites.Line}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the result differs from the baseline beyond the move to review:\n got %+v\nwant %+v", got, want)
	}
	if changed := lineDiff(baselineFile, out); len(changed) != 1 || changed[0] != want.Transitions[i].Verify.Line {
		t.Errorf("lines changed: %v; want only the verify's, %d", changed, want.Transitions[i].Verify.Line)
	}
}

// lineDiff are the 1-based lines on which a and b, of as many lines, differ.
func lineDiff(a, b string) []int {
	al, bl := strings.Split(a, "\n"), strings.Split(b, "\n")
	if len(al) != len(bl) {
		return []int{-1}
	}
	var out []int
	for i := range al {
		if al[i] != bl[i] {
			out = append(out, i+1)
		}
	}
	return out
}

// S-0813: Apply replaces the suites of every way a file writes them on one
// line, keeping the severity it gives.
func TestApplyKeepsTheFilesForm(t *testing.T) {
	move := "  - {from: backlog, to: in-progress}\n  - {from: in-progress, to: review}\n  - {from: review, to: done}\n"
	board := strings.Replace(strings.Replace(minimal, "  - {from: backlog, to: done}\n", move, 1),
		"  - {name: done, kind: accepted}\n", "  - {name: in-progress, kind: active}\n  - {name: review, kind: waiting}\n  - {name: done, kind: accepted}\n", 1)
	m := QueueMigration{Review: Suites{Names: []string{"static"}}}
	for _, c := range []struct{ from, want string }{
		{"{from: in-progress, to: review, verify: all}", "{from: in-progress, to: review, verify: [static]}"},
		{"{from: in-progress, to: review, verify: [static, smoke]}", "{from: in-progress, to: review, verify: [static]}"},
		{"{from: in-progress, to: review, verify: {severity: refuse, suites: all}}", "{from: in-progress, to: review, verify: {severity: refuse, suites: [static]}}"},
		{"from: in-progress\n    to: review\n    verify:\n      suites: all # every suite\n      severity: warn", "from: in-progress\n    to: review\n    verify:\n      suites: [static] # every suite\n      severity: warn"},
	} {
		in := strings.Replace(board, "{from: in-progress, to: review}", c.from, 1)
		out, err := m.Apply("design/workflows/board.md", in)
		if err != nil {
			t.Errorf("Apply on %s: %v", c.from, err)
			continue
		}
		if want := strings.Replace(board, "{from: in-progress, to: review}", c.want, 1); out != want {
			t.Errorf("Apply on %s:\n got %s\nwant %s", c.from, out, want)
		}
	}
}

// S-0813: a migration that verifies all gives the content back unchanged,
// even content it could not rewrite.
func TestApplyOfAllLeavesTheContent(t *testing.T) {
	m := QueueMigration{Review: Suites{All: true}}
	for _, content := range []string{baselineFile, minimal, "no front matter"} {
		if out, err := m.Apply(BaselinePath, content); err != nil || out != content {
			t.Errorf("Apply of all changed %q: %q, %v", content, out, err)
		}
	}
}

// S-0813: Apply refuses, saying what to write, a file with no move to
// review, one whose move gives no verify, one whose suites are a block list,
// and one that does not parse.
func TestApplyRefuses(t *testing.T) {
	m := QueueMigration{Review: Suites{Names: []string{"static"}}}
	noVerify := strings.Replace(baselineFile, "    verify: {suites: all, severity: warn}\n", "", 1)
	block := strings.Replace(baselineFile, "    verify: {suites: all, severity: warn}\n", "    verify:\n      suites:\n        - static\n        - smoke\n", 1)
	for _, c := range []struct{ name, content, says string }{
		{"no move to review", minimal, "add one with verify: {suites: [static], severity: warn}"},
		{"no verify", noVerify, "gives no verify; add verify: {suites: [static], severity: warn}"},
		{"a block list", block, "write the verify as {suites: [static], severity: warn}"},
		{"no front matter", "no front matter", "fix the file"},
	} {
		out, err := m.Apply("design/workflows/board.md", c.content)
		if err == nil || out != "" || !strings.Contains(err.Error(), c.says) {
			t.Errorf("Apply on %s: %q, %v; want an error saying %q", c.name, out, err, c.says)
		}
	}
}
