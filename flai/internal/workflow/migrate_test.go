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

// thisRepositorysWhen is the when thisRepository's queue tiers carry over.
var thisRepositorysWhen = map[string][]string{"integration": {"flai/**", "template/**"}, "smoke": {"flai/**", "template/**"}}

// S-0813 (ADR-0323 §1): a suite all of whose tiers that are not manual are
// queue tiers without when is left to the batch and out of the move to
// review's verify; every other suite stays, in the order the tiers first
// name it; a manual-only suite is in neither; and when none or every suite
// would be left, the move verifies all. S-0917 (ADR-0359 §4): a suite all of
// whose tiers that are not manual are queue tiers that give when stays and
// is carried over to when with the union of their patterns, sorted, each
// once, noted when the lists differ; a suite that mixes them with another
// tier is not, and its queue tiers are reported.
func TestMigrateQueueKeys(t *testing.T) {
	for _, c := range []struct {
		name    string
		tiers   []QueueTier
		keys    bool
		review  Suites
		left    []string
		when    map[string][]string
		unioned []string
		mixed   []MixedTier
	}{
		{name: "no queue keys", tiers: []QueueTier{{Name: "lint", Suite: "static"}, {Name: "go-test", Suite: "behavior"}},
			review: Suites{All: true}},
		{name: "a queue suite is left", tiers: []QueueTier{
			{Name: "lint", Suite: "static"}, {Name: "integration", Queue: true}, {Name: "go-test", Suite: "behavior"},
			{Name: "e2e", Suite: "integration", Queue: true}, {Name: "smoke"},
		}, keys: true, review: Suites{Names: []string{"static", "behavior", "smoke"}}, left: []string{"integration"}},
		{name: "this repository's when is carried over", tiers: thisRepository, keys: true, review: Suites{All: true}, when: thisRepositorysWhen},
		{name: "a when alone keeps its suite", tiers: []QueueTier{{Name: "lint"}, {Name: "smoke", When: []string{"flai/**"}}},
			review: Suites{All: true}},
		{name: "a mixed suite stays and is reported", tiers: []QueueTier{
			{Name: "lint", Suite: "static"}, {Name: "go-test", Suite: "behavior"}, {Name: "slow", Suite: "behavior", Queue: true},
			{Name: "smoke", Queue: true},
		}, keys: true, review: Suites{Names: []string{"static", "behavior"}}, left: []string{"smoke"},
			mixed: []MixedTier{{Tier: "slow", Suite: "behavior"}}},
		{name: "a queue tier beside a when tier is reported, and the when tier too", tiers: []QueueTier{
			{Name: "lint"}, {Name: "a", Suite: "slow", Queue: true}, {Name: "b", Suite: "slow", Queue: true, When: []string{"x/**"}},
		}, keys: true, review: Suites{All: true}, mixed: []MixedTier{{Tier: "a", Suite: "slow"}, {Tier: "b", Suite: "slow"}}},
		{name: "a when tier beside a tier without queue is not carried over", tiers: []QueueTier{
			{Name: "lint"}, {Name: "e2e", Suite: "slow", Queue: true, When: []string{"x/**"}}, {Name: "fast", Suite: "slow"},
		}, keys: true, review: Suites{All: true}, mixed: []MixedTier{{Tier: "e2e", Suite: "slow"}}},
		{name: "lists that differ are joined and noted", tiers: []QueueTier{
			{Name: "lint"}, {Name: "a", Suite: "slow", Queue: true, When: []string{"y/**", "x/**"}},
			{Name: "m", Suite: "slow", Manual: true}, {Name: "b", Suite: "slow", Queue: true, When: []string{"z/**", "x/**"}},
			{Name: "c", Suite: "same", Queue: true, When: []string{"x/**", "y/**"}}, {Name: "d", Suite: "same", Queue: true, When: []string{"y/**", "x/**"}},
		}, keys: true, review: Suites{All: true}, when: map[string][]string{"slow": {"x/**", "y/**", "z/**"}, "same": {"x/**", "y/**"}}, unioned: []string{"slow"}},
		{name: "an exclusion every list gives is kept, one some give is not", tiers: []QueueTier{
			{Name: "a", Suite: "slow", Queue: true, When: []string{"x/**", "!x/gen/**", "!x/y/**"}},
			{Name: "b", Suite: "slow", Queue: true, When: []string{"x/y/**", "!x/gen/**"}},
		}, keys: true, review: Suites{All: true}, when: map[string][]string{"slow": {"!x/gen/**", "x/**", "x/y/**"}}, unioned: []string{"slow"}},
		{name: "a suite carried over stays beside one left", tiers: []QueueTier{
			{Name: "lint"}, {Name: "integration", Queue: true}, {Name: "smoke", Queue: true, When: []string{"src/**"}},
		}, keys: true, review: Suites{Names: []string{"lint", "smoke"}}, left: []string{"integration"}, when: map[string][]string{"smoke": {"src/**"}}},
		{name: "a manual-only suite is not listed", tiers: []QueueTier{
			{Name: "gateway", Manual: true}, {Name: "lint"}, {Name: "smoke", Queue: true}, {Name: "race", Suite: "smoke", Manual: true},
		}, keys: true, review: Suites{Names: []string{"lint"}}, left: []string{"smoke"}},
		{name: "every suite left verifies all", tiers: []QueueTier{{Name: "a", Queue: true}, {Name: "b", Queue: true}, {Name: "m", Manual: true}},
			keys: true, review: Suites{All: true}, left: []string{"a", "b"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := MigrateQueueKeys(c.tiers)
			if m.Keys != c.keys || !reflect.DeepEqual(m.Review, c.review) || !slices.Equal(m.Left, c.left) || !reflect.DeepEqual(m.When, c.when) ||
				!slices.Equal(m.Unioned, c.unioned) || !slices.Equal(m.Mixed, c.mixed) {
				t.Errorf("MigrateQueueKeys = %+v; want keys %v, review %+v, left %v, when %v, unioned %v, mixed %v", m, c.keys, c.review, c.left, c.when, c.unioned, c.mixed)
			}
		})
	}
}

// S-0813: Lines are the baseline's suite lines, each on one line, with the
// migration's verify on the move to review. S-0917 (ADR-0359 §4): with a
// suite carried over, the move to review's verify and the acceptance's give
// its when, quoted.
func TestQueueMigrationLines(t *testing.T) {
	const (
		accept = "; on the transition from review to done by acceptance, verify: "
		rest   = "; on the state review, runs: {kluster: [deploy, checks]}; at the top level, verify_at: {batch: all, ci: all}"
		when   = `when: {integration: ["flai/**", "template/**"], smoke: ["flai/**", "template/**"]}`
	)
	for _, c := range []struct {
		m    QueueMigration
		want string
	}{
		{QueueMigration{Review: Suites{All: true}}, "on the transition from in-progress to review, verify: {suites: all, severity: warn}" + accept + "all" + rest},
		{QueueMigration{Review: Suites{Names: []string{"static", "behavior"}}}, "on the transition from in-progress to review, verify: {suites: [static, behavior], severity: warn}" + accept + "all" + rest},
		{MigrateQueueKeys(thisRepository), "on the transition from in-progress to review, verify: {suites: all, severity: warn, " + when + "}" + accept + "{suites: all, " + when + "}" + rest},
		{QueueMigration{Review: Suites{Names: []string{"lint", "smoke"}}, When: map[string][]string{"smoke": {"!src/x/**", "src/**"}}},
			`on the transition from in-progress to review, verify: {suites: [lint, smoke], severity: warn, when: {smoke: ["!src/x/**", "src/**"]}}` + accept + `{suites: all, when: {smoke: ["!src/x/**", "src/**"]}}` + rest},
	} {
		if got := c.m.Lines(); got != c.want {
			t.Errorf("Lines of %+v:\n got %s\nwant %s", c.m, got, c.want)
		}
	}
}

// S-0917 (ADR-0359 §4): Apply writes this repository's migration into the
// baseline: the move to review verifies all, severity warn, with the
// queue tiers' when, the acceptance all with the same when, and every other
// line is as the baseline gives it, so that it parses with no error.
func TestApplyWritesWhenOnTheBaseline(t *testing.T) {
	m := MigrateQueueKeys(thisRepository)
	out, err := m.Apply(BaselinePath, baselineFile)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	got, prob := Parse(BaselinePath, out)
	if prob != nil {
		t.Fatalf("Parse of the result: %s\n%s", prob, out)
	}
	if errs := errorsOf(got.Findings()); len(errs) > 0 {
		t.Errorf("the result has errors: %+v", errs)
	}
	i, _ := reviewMove(got)
	j, ok := acceptMove(got)
	if !ok {
		t.Fatal("the result has no acceptance")
	}
	review, accept := got.Transitions[i].Verify, got.Transitions[j].Verify
	if review == nil || !review.Suites.All || review.Severity != SeverityWarn || !reflect.DeepEqual(review.When, thisRepositorysWhen) {
		t.Errorf("the move to review verifies %+v; want all, severity warn, when %v", review, thisRepositorysWhen)
	}
	if accept == nil || !accept.Suites.All || accept.Severity != "" || !reflect.DeepEqual(accept.When, thisRepositorysWhen) {
		t.Errorf("the acceptance verifies %+v; want all, when %v", accept, thisRepositorysWhen)
	}
	if !got.GivesVerifyWhen() {
		t.Error("the result gives no verify.when")
	}
	if changed, want := lineDiff(baselineFile, out), []int{review.Line, accept.Line}; !slices.Equal(changed, want) {
		t.Errorf("lines changed: %v; want only the verifies', %v", changed, want)
	}
	if !strings.Contains(out, `    verify: {suites: all, severity: warn, when: {integration: ["flai/**", "template/**"], smoke: ["flai/**", "template/**"]}}`+"\n") {
		t.Errorf("the move to review's verify is not written on its line:\n%s", out)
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

// S-0917 (ADR-0359 §4): with when, Apply writes the whole verify of the move
// to review and of the acceptance, each on its line and in its place, the
// severity each gives kept, and refuses a verify written over several lines,
// saying what to write.
func TestApplyWritesWhenInTheFilesForm(t *testing.T) {
	move := "  - {from: backlog, to: in-progress}\n  - {from: in-progress, to: review}\n  - {from: review, to: done, by: [acceptance], effects: [accept], verify: all}\n"
	board := strings.Replace(strings.Replace(minimal, "  - {from: backlog, to: done}\n", move, 1),
		"  - {name: done, kind: accepted}\n", "  - {name: in-progress, kind: active}\n  - {name: review, kind: waiting}\n  - {name: done, kind: accepted}\n", 1)
	m := QueueMigration{Keys: true, Review: Suites{Names: []string{"static", "smoke"}}, Left: []string{"slow"}, When: map[string][]string{"smoke": {"src/**"}}}
	const accepted = `{from: review, to: done, by: [acceptance], effects: [accept], verify: {suites: all, when: {smoke: ["src/**"]}}}`
	for _, c := range []struct{ from, want string }{
		{"{from: in-progress, to: review, verify: all}", `{from: in-progress, to: review, verify: {suites: [static, smoke], when: {smoke: ["src/**"]}}}`},
		{"{from: in-progress, to: review, verify: [static, smoke]}", `{from: in-progress, to: review, verify: {suites: [static, smoke], when: {smoke: ["src/**"]}}}`},
		{"{from: in-progress, to: review, verify: {severity: refuse, suites: all, when: {smoke: [\"x/**\"]}}}", `{from: in-progress, to: review, verify: {suites: [static, smoke], severity: refuse, when: {smoke: ["src/**"]}}}`},
		{"from: in-progress\n    to: review\n    verify: {suites: all, severity: warn} # every suite", "from: in-progress\n    to: review\n    verify: {suites: [static, smoke], severity: warn, when: {smoke: [\"src/**\"]}} # every suite"},
	} {
		in := strings.Replace(board, "{from: in-progress, to: review}", c.from, 1)
		out, err := m.Apply("design/workflows/board.md", in)
		if err != nil {
			t.Errorf("Apply on %s: %v", c.from, err)
			continue
		}
		want := strings.Replace(strings.Replace(board, "{from: in-progress, to: review}", c.want, 1), "{from: review, to: done, by: [acceptance], effects: [accept], verify: all}", accepted, 1)
		if out != want {
			t.Errorf("Apply on %s:\n got %s\nwant %s", c.from, out, want)
		}
	}
	block := strings.Replace(board, "{from: in-progress, to: review}", "from: in-progress\n    to: review\n    verify:\n      suites: all\n      severity: warn", 1)
	noAccept := strings.Replace(strings.Replace(board, "{from: in-progress, to: review}", "{from: in-progress, to: review, verify: [static, smoke]}", 1), ", verify: all}\n", "}\n", 1)
	for _, c := range []struct{ name, content, says string }{
		{"a block mapping", block, `the verify on line 14 or on line 17 is not written on one line; write the move to review's as verify: {suites: [static, smoke], severity: warn, when: {smoke: ["src/**"]}}, and the acceptance's as verify: {suites: all, when: {smoke: ["src/**"]}}`},
		{"an acceptance without verify", noAccept, `its acceptance on line 13 gives no verify; add verify: {suites: all, when: {smoke: ["src/**"]}} to it`},
	} {
		if out, err := m.Apply("design/workflows/board.md", c.content); err == nil || out != "" || !strings.Contains(err.Error(), c.says) {
			t.Errorf("Apply on %s: %q, %v; want an error saying %q", c.name, out, err, c.says)
		}
	}
}

// S-0813: a migration that verifies all, and carries no suite over to when,
// gives the content back unchanged, even content it could not rewrite.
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
