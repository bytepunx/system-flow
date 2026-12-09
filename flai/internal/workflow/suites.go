package workflow

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/goccy/go-yaml"
	"github.com/goccy/go-yaml/ast"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// SuitesAll is the word that names every suite, in place of a list
// (ADR-0312 §2); no suite is called it.
const SuitesAll = "all"

// The cluster steps a state's runs may name (ADR-0312 §4).
const (
	KlusterDeploy = "deploy"
	KlusterChecks = "checks"
)

// KlusterSteps are the cluster steps a state's runs may name, in the order
// they run.
var KlusterSteps = []string{KlusterDeploy, KlusterChecks}

// The points outside an item's moves that verify_at gives suites for
// (ADR-0312 §6).
const (
	VerifyAtBatch   = "batch"
	VerifyAtPublish = "publish"
	VerifyAtCI      = "ci"
)

// VerifyAtPoints are the points verify_at takes, in ADR-0312 §6's order.
var VerifyAtPoints = []string{VerifyAtBatch, VerifyAtPublish, VerifyAtCI}

// Suites are the suites a step names: every suite (All) or a list of them
// (Names), and the file line they are given on.
type Suites struct {
	All   bool     `json:"all,omitempty"`
	Names []string `json:"names,omitempty"`
	// Line is the file line the suites' value starts on: all's, or the
	// list's first entry's.
	Line int `json:"line,omitempty"`
}

// Verify is what a move by a transition needs its last flai verify to have
// passed: the suites, the severity of the rule, empty for refuse
// (ADR-0312 §2), and the path patterns of the suites it needs only for a
// story they match (ADR-0359 §1).
type Verify struct {
	Suites   Suites `json:"suites"`
	Severity string `json:"severity,omitempty"`
	// When is the path patterns of each suite that, while the merge queue
	// can batch, a move needs only for a story whose claim or changed paths
	// one of them matches, and leaves to the batch otherwise (ADR-0359 §2);
	// nil when verify gives none. A map keeps no order: what reads its
	// suites in order reads them sorted by name.
	When map[string][]string `json:"when,omitempty"`
	// Line is the file line of the transition's verify key.
	Line int `json:"line"`
	// WhenLine is the file line of verify's when key, 0 when it gives none.
	WhenLine int `json:"when_line,omitempty"`
}

// Runs is what a state runs when a story enters it: suites, the cluster's
// steps, or both (ADR-0312 §4).
type Runs struct {
	Suites  *Suites  `json:"suites,omitempty"`
	Kluster []string `json:"kluster,omitempty"`
	// Line is the file line of the state's runs key.
	Line int `json:"line"`
}

// VerifyAt is the suites each point outside an item's moves runs, nil for
// a point the file does not name (ADR-0312 §6).
type VerifyAt struct {
	Batch   *Suites `json:"batch,omitempty"`
	Publish *Suites `json:"publish,omitempty"`
	CI      *Suites `json:"ci,omitempty"`
}

// At is the suites point runs, nil when the file names none for it or point
// is no point of VerifyAtPoints.
func (v VerifyAt) At(point string) *Suites {
	switch point {
	case VerifyAtBatch:
		return v.Batch
	case VerifyAtPublish:
		return v.Publish
	case VerifyAtCI:
		return v.CI
	}
	return nil
}

const suitesShape = "suites are all, or a list of suite names such as [static, behavior]; a single suite is a list of one, such as [static] (ADR-0312 §2)"

// UnmarshalYAML reads all or a list of suite names.
func (s *Suites) UnmarshalYAML(n ast.Node) error {
	line := n.GetToken().Position.Line
	seq, ok := n.(*ast.SequenceNode)
	if !ok {
		var word string
		if pairs(n) != nil || yaml.NodeToValue(n, &word) != nil || word != SuitesAll {
			return shapeError(n, suitesShape)
		}
		*s = Suites{All: true, Line: line}
		return nil
	}
	out := Suites{Names: make([]string, 0, len(seq.Values)), Line: line}
	if len(seq.Values) > 0 {
		out.Line = seq.Values[0].GetToken().Position.Line
	}
	for _, v := range seq.Values {
		var name string
		if !scalar(v) || yaml.NodeToValue(v, &name) != nil || name == "" {
			at := v
			if at.GetToken() == nil {
				at = n
			}
			return shapeError(at, "a suite is named by a word, such as static; "+suitesShape)
		}
		out.Names = append(out.Names, name)
	}
	*s = out
	return nil
}

const verifyShape = "verify is all, a list of suites such as [static, behavior], or {suites: all | [<suite>, ...], severity: refuse | warn, when: {<suite>: [<pattern>, ...]}} (ADR-0312 §2, ADR-0359 §1)"

// UnmarshalYAML reads a transition's verify: all, a list of suites, or
// {suites, severity, when}.
func (v *Verify) UnmarshalYAML(n ast.Node) error {
	if _, ok := n.(*ast.MappingNode); !ok && pairs(n) == nil {
		var s Suites
		if err := s.UnmarshalYAML(n); err != nil {
			return err
		}
		*v = Verify{Suites: s}
		return nil
	}
	if err := noValue(n, "suites", "verify's suites is all or a list of suites; give them, or leave verify out"); err != nil {
		return err
	}
	if err := noValue(n, "when", "verify's when gives no value; "+whenShape+", or leave when out"); err != nil {
		return err
	}
	var f verifyFields
	if err := yaml.NodeToValue(n, &f, yaml.Strict()); err != nil {
		return err
	}
	if f.Suites == nil {
		return shapeError(n, "verify's mapping needs suites, all or a list of suites, besides severity and when; "+verifyShape)
	}
	*v = Verify{Suites: *f.Suites, Severity: f.Severity, When: f.When, WhenLine: pairLine(n, "when")}
	return nil
}

const runsShape = "runs is a mapping, {suites: all | [<suite>, ...], kluster: [deploy, checks]}, with suites, kluster, or both (ADR-0312 §4)"

// UnmarshalYAML reads a state's runs: {suites, kluster}.
func (r *Runs) UnmarshalYAML(n ast.Node) error {
	if _, ok := n.(*ast.MappingNode); !ok && pairs(n) == nil {
		return shapeError(n, runsShape)
	}
	for _, key := range []string{"suites", "kluster"} {
		if err := noValue(n, key, fmt.Sprintf("runs gives %s no value; give it, or leave it out: %s", key, runsShape)); err != nil {
			return err
		}
	}
	var f runsFields
	if err := yaml.NodeToValue(n, &f, yaml.Strict()); err != nil {
		return err
	}
	*r = Runs{Suites: f.Suites, Kluster: f.Kluster}
	return nil
}

const verifyAtShape = "verify_at is a mapping of batch, publish, and ci, each all or a list of suites, such as {batch: all, ci: [static]} (ADR-0312 §6)"

// UnmarshalYAML reads verify_at: a mapping of its points to suites.
func (v *VerifyAt) UnmarshalYAML(n ast.Node) error {
	if _, ok := n.(*ast.MappingNode); !ok && pairs(n) == nil {
		return shapeError(n, verifyAtShape)
	}
	for _, point := range VerifyAtPoints {
		if err := noValue(n, point, fmt.Sprintf("verify_at gives %s no value; give it all or a list of suites, or leave it out", point)); err != nil {
			return err
		}
	}
	var f verifyAtFields
	if err := yaml.NodeToValue(n, &f, yaml.Strict()); err != nil {
		return err
	}
	*v = VerifyAt(f)
	return nil
}

// noValue is an error at key in mapping n when the file gives key no value.
func noValue(n ast.Node, key, msg string) error {
	if kv := pairOf(n, key); kv != nil && (kv.Value == nil || kv.Value.Type() == ast.NullType) {
		return shapeError(kv.Key, msg)
	}
	return nil
}

// pairOf is mapping n's pair of key, nil when it has none.
func pairOf(n ast.Node, key string) *ast.MappingValueNode {
	for _, kv := range pairs(n) {
		if kv.Key.GetToken().Value == key {
			return kv
		}
	}
	return nil
}

// pairLine is the file line of key in mapping n, 0 when it has none.
func pairLine(n ast.Node, key string) int {
	if kv := pairOf(n, key); kv != nil {
		return kv.Key.GetToken().Position.Line
	}
	return 0
}

// scalar reports whether n is a single value, no mapping or list.
func scalar(n ast.Node) bool {
	switch n.Type() {
	case ast.MappingType, ast.MappingValueType, ast.SequenceType, ast.NullType:
		return false
	}
	return true
}

// suites is the problem with the suite names s gives at field, the path of
// their list.
func (p *reader) suites(field string, s Suites) *Problem {
	if s.All {
		return nil
	}
	if len(s.Names) == 0 {
		return p.fail(field, "the list of suites is empty; give suites, or all for every suite (ADR-0312 §2)")
	}
	for j, name := range s.Names {
		at := fmt.Sprintf("%s[%d]", field, j)
		switch {
		case name == SuitesAll:
			return p.fail(at, "all names every suite and is no suite's name; write all alone, in place of the list, or name the suites")
		case !kebab.MatchString(name):
			return p.fail(at, "suite %q is not kebab-case; name a suite as the manifest's tests give it, lowercase words joined by dashes", name)
		case slices.Index(s.Names, name) != j:
			return p.fail(at, "suite %s is named twice; name each suite once", name)
		}
	}
	return nil
}

// verify is the problem with a transition's verify v, at at, the
// transition's path.
func (p *reader) verify(at string, v *Verify) *Problem {
	if v == nil {
		return nil
	}
	field := at + ".verify"
	if _, ok := p.lines[field+".suites"]; ok {
		field += ".suites"
	}
	if prob := p.suites(field, v.Suites); prob != nil {
		return prob
	}
	if v.Severity != "" && !slices.Contains(Severities, v.Severity) {
		return p.fail(at+".verify.severity", "verify's severity %q is not one of %s", v.Severity, strings.Join(Severities, ", "))
	}
	return p.when(at+".verify.when", v)
}

const whenShape = "when maps each suite it conditions to a list of path patterns, such as {integration: [flai/**, template/**]} (ADR-0359 §1)"

// when is the problem with verify v's when, at field, its path: a when
// that names no suite, a suite that is all, not kebab-case, or one a list of
// suites does not name, and a suite given no pattern or a pattern that is
// not valid, in file order (ADR-0359 §1). A suite given twice the YAML
// parse refuses.
func (p *reader) when(field string, v *Verify) *Problem {
	if _, ok := p.lines[field]; !ok {
		return nil
	}
	if len(v.When) == 0 {
		return p.fail(field, "verify's when names no suite; "+whenShape+", or leave when out")
	}
	suites := slices.SortedFunc(maps.Keys(v.When), func(a, b string) int {
		return cmp.Or(cmp.Compare(p.line(field+"."+a), p.line(field+"."+b)), cmp.Compare(a, b))
	})
	for _, suite := range suites {
		at := field + "." + suite
		switch {
		case suite == SuitesAll:
			return p.fail(at, "when gives all patterns, but all names every suite and is no suite's name; give the patterns of each suite they condition")
		case !kebab.MatchString(suite):
			return p.fail(at, "when's suite %q is not kebab-case; name a suite as the manifest's tests give it, lowercase words joined by dashes", suite)
		case !v.Needs(suite):
			return p.fail(at, "when gives suite %s patterns, but verify's suites, %s, do not name it; add it to the suites, give suites: all, or remove it from when (ADR-0359 §1)", suite, strings.Join(v.Suites.Names, ", "))
		}
		patterns := v.When[suite]
		if len(patterns) == 0 {
			return p.fail(at, "when gives suite %s no path pattern; give at least one, such as flai/**, or remove the suite from when (ADR-0359 §1)", suite)
		}
		for j, pattern := range patterns {
			if r := PatternProblem(pattern); r != "" {
				return p.fail(fmt.Sprintf("%s[%d]", at, j), "when's pattern %q of suite %s %s", pattern, suite, r)
			}
		}
	}
	return nil
}

// PatternProblem says what is wrong with a path pattern of a tier's when or
// a verify's when, "" when it is valid: a pattern as claims.shared takes
// one, after a leading ! that excludes what it matches (ADR-0233,
// ADR-0359 §1).
func PatternProblem(pattern string) string {
	if errs := (manifest.Claims{Shared: []string{strings.TrimPrefix(pattern, "!")}}).Errors(); len(errs) > 0 {
		return errs[0].Reason
	}
	return ""
}

// runs is the problem with state s's runs, at at, the state's path.
func (p *reader) runs(at string, s State) *Problem {
	r := s.Runs
	if r == nil {
		return nil
	}
	if r.Suites == nil && r.Kluster == nil {
		return p.fail(at+".runs", "state %s's runs names nothing; give suites, kluster, or both, or leave runs out: %s", s.Name, runsShape)
	}
	if r.Suites != nil {
		if prob := p.suites(at+".runs.suites", *r.Suites); prob != nil {
			return prob
		}
	}
	if r.Kluster != nil && len(r.Kluster) == 0 {
		return p.fail(at+".runs.kluster", "state %s's kluster is empty; give %s, or leave kluster out", s.Name, strings.Join(KlusterSteps, ", "))
	}
	for j, k := range r.Kluster {
		field := fmt.Sprintf("%s.runs.kluster[%d]", at, j)
		if !slices.Contains(KlusterSteps, k) {
			return p.fail(field, "kluster step %q is not one of %s (ADR-0312 §4)", k, strings.Join(KlusterSteps, ", "))
		}
		if slices.Index(r.Kluster, k) != j {
			return p.fail(field, "kluster step %s is named twice; name each step once", k)
		}
	}
	return nil
}

// verifyAt is the problem with the file's verify_at v, nil when the file
// gives none.
func (p *reader) verifyAt(v VerifyAt) *Problem {
	if _, ok := p.lines["verify_at"]; !ok {
		return nil
	}
	named := false
	for _, point := range VerifyAtPoints {
		s := v.At(point)
		if s == nil {
			continue
		}
		named = true
		if prob := p.suites("verify_at."+point, *s); prob != nil {
			return prob
		}
	}
	if !named {
		return p.fail("verify_at", "verify_at names no point; give %s, or leave verify_at out (ADR-0312 §6)", strings.Join(VerifyAtPoints, ", "))
	}
	return nil
}

// Where a suite is named, as a Named gives it.
const (
	WhereTransition = "transition"
	WhereState      = "state"
	WherePoint      = "point"
)

// Named is a suite the workflow file names and where: in a transition's
// verify, a state's runs, or a point of verify_at.
type Named struct {
	Suite string `json:"suite"`
	// Where is WhereTransition, WhereState, or WherePoint.
	Where string `json:"where"`
	// Name is the transition as "in-progress → review", the state's name, or
	// the point's.
	Name string `json:"name"`
	// Line is the file line the suites are given on.
	Line int `json:"line"`
}

// NamedSuites lists each suite name the file gives, once for every place it
// is given, in the order transitions, states, then verify_at's points, and
// whether any place gives all. A place that gives all lists no name, save
// the suites a transition's verify of all names in its when, on when's
// line, sorted (ADR-0359 §1).
func (w Workflow) NamedSuites() (named []Named, all bool) {
	add := func(s *Suites, where, name string) {
		if s == nil {
			return
		}
		if s.All {
			all = true
		}
		for _, suite := range s.Names {
			named = append(named, Named{Suite: suite, Where: where, Name: name, Line: s.Line})
		}
	}
	for _, t := range w.Transitions {
		if t.Verify == nil {
			continue
		}
		name := strings.Join(t.From, ", ") + " → " + t.To
		add(&t.Verify.Suites, WhereTransition, name)
		if t.Verify.Suites.All {
			for _, suite := range slices.Sorted(maps.Keys(t.Verify.When)) {
				named = append(named, Named{Suite: suite, Where: WhereTransition, Name: name, Line: t.Verify.WhenLine})
			}
		}
	}
	for _, s := range w.States {
		if s.Runs != nil {
			add(s.Runs.Suites, WhereState, s.Name)
		}
	}
	for _, point := range VerifyAtPoints {
		add(w.VerifyAt.At(point), WherePoint, point)
	}
	return named, all
}

// UsesSuiteKeys reports whether the file gives any of ADR-0312's keys: a
// transition's verify, a state's runs, or verify_at. A file that gives none
// predates them, as one flai upgrade added before S-0806 does (ADR-0307 §4),
// and reads as giving the baseline's: verify: {suites: all, severity: warn}
// on the move to review, verify: all on the acceptance, runs: {kluster:
// [deploy, checks]} on review, and verify_at: {batch: all, ci: all}, so that
// it runs what it ran before (ADR-0312 §8, TH-1289).
func (w Workflow) UsesSuiteKeys() bool {
	if w.VerifyAt != (VerifyAt{}) {
		return true
	}
	return slices.ContainsFunc(w.Transitions, func(t Transition) bool { return t.Verify != nil }) ||
		slices.ContainsFunc(w.States, func(s State) bool { return s.Runs != nil })
}

// SuitesAt is the suites point runs (ADR-0312 §6): the file's verify_at for
// it, or, for a file that gives none of ADR-0312's keys, the baseline's, as
// UsesSuiteKeys reads it; nil when the point gets none or point is no point
// of VerifyAtPoints. It is a copy, which the caller may change.
func (w Workflow) SuitesAt(point string) *Suites {
	if !w.UsesSuiteKeys() {
		return Baseline().VerifyAt.At(point)
	}
	return cloneSuites(w.VerifyAt.At(point))
}

// cloneSuites is a copy of s that shares no list with it.
func cloneSuites(s *Suites) *Suites {
	if s == nil {
		return nil
	}
	c := *s
	c.Names = slices.Clone(s.Names)
	return &c
}

// Needs reports whether a move by the transition needs suite, with or
// without a condition: verify gives all, or its list names suite.
func (v Verify) Needs(suite string) bool {
	return v.Suites.All || slices.Contains(v.Suites.Names, suite)
}

// WhenOf is a copy of v's when, nil when v is nil or gives none.
func (v *Verify) WhenOf() map[string][]string {
	if v == nil {
		return nil
	}
	return cloneWhen(v.When)
}

// Split answers, of the suites v's when conditions, those a move needs for
// a story whose claim and changed paths are these, as StoryMatch matches
// them, and those it leaves to the merge queue's batch, each sorted by name
// (ADR-0359 §2). It judges only when's suites, and not whether the queue
// can batch, which the caller does; nil, nil when v is nil or gives no
// when.
func (v *Verify) Split(claim, changed []string) (needed, left []string) {
	if v == nil {
		return nil, nil
	}
	return SplitWhen(v.When, claim, changed)
}

// SplitWhen is Verify.Split of a when, such as WhenFrom's.
func SplitWhen(when map[string][]string, claim, changed []string) (needed, left []string) {
	for _, suite := range slices.Sorted(maps.Keys(when)) {
		if _, _, ok := StoryMatch(when[suite], claim, changed); ok {
			needed = append(needed, suite)
		} else {
			left = append(left, suite)
		}
	}
	return needed, left
}

// GivesVerifyWhen reports whether any transition's verify gives when, after
// which flai ignores queue and when on every test tier (ADR-0359 §5). A
// file that gives none of ADR-0312's keys reads as the baseline, which
// gives none.
func (w Workflow) GivesVerifyWhen() bool {
	return slices.ContainsFunc(w.Transitions, func(t Transition) bool {
		return t.Verify != nil && len(t.Verify.When) > 0
	})
}

// WhenFrom is the joined when of the verify of each transition an item of
// type typ may take out of state, which a close-out there reads
// (ADR-0359 §3): a suite's patterns from each transition that gives them, in
// file order, each once. A suite one of those transitions needs without a
// when entry, named in its list or under all, is needed without condition
// and left out. A file that gives none of ADR-0312's keys reads as the
// baseline's, as NeededSuites reads it. Nil when no suite is left.
func (w Workflow) WhenFrom(typ, state string) map[string][]string {
	if !w.UsesSuiteKeys() {
		w = Baseline()
	}
	var verifies []*Verify
	for _, t := range w.From(typ, state) {
		if t.Verify != nil {
			verifies = append(verifies, t.Verify)
		}
	}
	var out map[string][]string
	for _, v := range verifies {
		for _, suite := range slices.Sorted(maps.Keys(v.When)) {
			if out == nil {
				out = map[string][]string{}
			}
			for _, p := range v.When[suite] {
				if !slices.Contains(out[suite], p) {
					out[suite] = append(out[suite], p)
				}
			}
		}
	}
	for suite := range out {
		for _, v := range verifies {
			if _, ok := v.When[suite]; !ok && v.Needs(suite) {
				delete(out, suite)
				break
			}
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// FirstMatch is the first of entries that a pattern matches and no !
// pattern does, as Matching reads them, and the first pattern that matches
// it; ok is false when none does. An entry may be a path or a claim's entry,
// a folder such as flai/internal/check or a sub-project's path such as flai,
// which a pattern such as flai/** matches as it matches a path below it
// (ADR-0233). It is the one matcher of a tier's when and a verify's when.
func FirstMatch(patterns, entries []string) (pattern, entry string, ok bool) {
	in, out := splitPatterns(patterns)
	for _, e := range entries {
		if pattern, ok := matchPath(in, out, e); ok {
			return pattern, e, true
		}
	}
	return "", "", false
}

// StoryMatch is FirstMatch on a story's claim, as Holds.Claim reads it, and
// then on the paths its branch changes (ADR-0233, ADR-0359 §2).
func StoryMatch(patterns, claim, changed []string) (pattern, entry string, ok bool) {
	if pattern, entry, ok = FirstMatch(patterns, claim); ok {
		return pattern, entry, ok
	}
	return FirstMatch(patterns, changed)
}

// Matching are the paths, in their order, that a pattern matches and no !
// pattern does.
func Matching(patterns, paths []string) []string {
	in, out := splitPatterns(patterns)
	var got []string
	for _, p := range paths {
		if _, ok := matchPath(in, out, p); ok {
			got = append(got, p)
		}
	}
	return got
}

// splitPatterns are patterns as claims to match: in those without a leading
// !, and out those with one, without it.
func splitPatterns(patterns []string) (in, out manifest.Claims) {
	for _, p := range patterns {
		if rest, ok := strings.CutPrefix(p, "!"); ok {
			out.Shared = append(out.Shared, rest)
		} else {
			in.Shared = append(in.Shared, p)
		}
	}
	return in, out
}

// matchPath is the first pattern of in that matches p, and whether one does
// and no pattern of out does.
func matchPath(in, out manifest.Claims, p string) (string, bool) {
	pattern, ok := in.Match(p)
	if !ok {
		return "", false
	}
	if _, ok := out.Match(p); ok {
		return "", false
	}
	return pattern, true
}

// clone is a copy of v that shares no list or map with it, nil for nil.
func (v *Verify) clone() *Verify {
	if v == nil {
		return nil
	}
	c := *v
	c.Suites.Names = slices.Clone(v.Suites.Names)
	c.When = cloneWhen(v.When)
	return &c
}

// cloneWhen is a copy of when that shares no list with it.
func cloneWhen(when map[string][]string) map[string][]string {
	if when == nil {
		return nil
	}
	out := make(map[string][]string, len(when))
	for suite, patterns := range when {
		out[suite] = slices.Clone(patterns)
	}
	return out
}
