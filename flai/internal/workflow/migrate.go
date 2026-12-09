package workflow

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/goccy/go-yaml/ast"
	"github.com/goccy/go-yaml/parser"
)

// The move whose verify a QueueMigration rewrites: a story's from
// in-progress to review (ADR-0323 §1).
const (
	migrateFrom = "in-progress"
	migrateTo   = "review"
)

// QueueTier is a manifest test tier as ADR-0323 §1 reads it: its name, its
// suite (empty for its own name), and its queue, when, and manual.
type QueueTier struct {
	Name   string
	Suite  string
	Queue  bool
	Manual bool
	When   []string
}

// suite is the suite the tier belongs to: its own, or its name.
func (t QueueTier) suite() string {
	if t.Suite != "" {
		return t.Suite
	}
	return t.Name
}

// leaves reports whether the tier alone would be left to the batch: not
// manual, queue, and no when.
func (t QueueTier) leaves() bool {
	return !t.Manual && t.Queue && len(t.When) == 0
}

// conditioned reports whether the tier alone would be carried over to
// verify's when: not manual, queue, and when (ADR-0359 §4).
func (t QueueTier) conditioned() bool {
	return !t.Manual && t.Queue && len(t.When) > 0
}

// MixedTier is a queue tier that stays in the move to review without a
// condition because its suite has a tier that is not left to the batch, or,
// for a queue tier that gives when, one that is not carried over with it.
type MixedTier struct {
	Tier  string
	Suite string
}

// QueueMigration is what stands in the workflow file in place of the tiers'
// queue and when (ADR-0323 §1, ADR-0359 §4).
type QueueMigration struct {
	// Keys reports whether any tier gives queue, with or without when: what
	// the workflow file says in their place.
	Keys bool
	// Review is the suites the move from in-progress to review verifies.
	Review Suites
	// Left are the suites left to the batch, in the order the tiers first
	// name them.
	Left []string
	// When is the path patterns of each suite carried over to verify's
	// when, those whose tiers that are not manual all give queue and when:
	// the union of their tiers' patterns, sorted, each once (ADR-0359 §4);
	// nil when there is none.
	When map[string][]string
	// Unioned are the suites of When whose tiers give different when lists,
	// in the order the tiers first name them: the union errs towards
	// running a tier (ADR-0359 §4).
	Unioned []string
	// Mixed are the queue tiers that cannot be left to the batch, or carried
	// over to when, alone, in tier order: giving each a suite of its own
	// would.
	Mixed []MixedTier
}

// MigrateQueueKeys is the migration of tiers' queue and when to the
// workflow file's suites and verify's when, the tiers in manifest order
// (ADR-0323 §1, ADR-0359 §4).
func MigrateQueueKeys(tiers []QueueTier) QueueMigration {
	var m QueueMigration
	var order []string
	// run are the suites with a tier that is not manual; held those with
	// one that a close-out runs whatever the story's paths, and kept those
	// with one that is not carried over to when.
	run, held, kept := map[string]bool{}, map[string]bool{}, map[string]bool{}
	patterns := map[string][][]string{}
	for _, t := range tiers {
		m.Keys = m.Keys || t.Queue
		s := t.suite()
		if !slices.Contains(order, s) {
			order = append(order, s)
		}
		if t.Manual {
			continue
		}
		run[s] = true
		held[s] = held[s] || !t.leaves()
		kept[s] = kept[s] || !t.conditioned()
		if t.conditioned() {
			patterns[s] = append(patterns[s], t.When)
		}
	}
	var stay []string
	for _, s := range order {
		switch {
		case !run[s]:
		case !kept[s]:
			stay = append(stay, s)
			m.carry(s, patterns[s])
		case held[s]:
			stay = append(stay, s)
		default:
			m.Left = append(m.Left, s)
		}
	}
	for _, t := range tiers {
		if t.Queue && !t.Manual && held[t.suite()] && kept[t.suite()] {
			m.Mixed = append(m.Mixed, MixedTier{Tier: t.Name, Suite: t.suite()})
		}
	}
	m.Review = Suites{All: true}
	if len(m.Left) > 0 && len(stay) > 0 {
		m.Review = Suites{Names: stay}
	}
	return m
}

// carry carries suite over to when with the union of lists, its tiers'
// when patterns, noting it in Unioned when they differ. A ! pattern is kept
// only when every list gives it, since one would exclude what another
// list's tier runs for, and the union errs towards running a tier.
func (m *QueueMigration) carry(suite string, lists [][]string) {
	var union []string
	for _, l := range lists {
		for _, p := range l {
			if !strings.HasPrefix(p, "!") || !slices.ContainsFunc(lists, func(o []string) bool { return !slices.Contains(o, p) }) {
				union = append(union, p)
			}
		}
		if !slices.Equal(slices.Sorted(slices.Values(l)), slices.Sorted(slices.Values(lists[0]))) && !slices.Contains(m.Unioned, suite) {
			m.Unioned = append(m.Unioned, suite)
		}
	}
	slices.Sort(union)
	if m.When == nil {
		m.When = map[string][]string{}
	}
	m.When[suite] = slices.Compact(union)
}

// changes reports whether the migration changes what a move verifies: it
// leaves a suite to the batch or carries one over to when.
func (m QueueMigration) changes() bool {
	return !m.Review.All || len(m.When) > 0
}

// review is v, the verify of the move to review, as the migration writes
// it: its suites the migration's, unless it verifies all, and its when the
// migration's.
func (m QueueMigration) review(v Verify) Verify {
	if !m.Review.All {
		v.Suites = Suites{Names: slices.Clone(m.Review.Names)}
	}
	v.When = cloneWhen(m.When)
	return v
}

// accept is v, the verify of the acceptance, as the migration writes it:
// with the migration's when, so that queue_tiers blocks a hand acceptance as
// it did (ADR-0359 §4).
func (m QueueMigration) accept(v Verify) Verify {
	v.When = cloneWhen(m.When)
	return v
}

// Lines are the baseline's suite lines with the migration's verify on the
// move to review and its when on the acceptance's too (ADR-0359 §4), as one
// line of text a message can quote: each key as
// "on the transition from <from> to <to>[ by <by>], verify: <value>",
// "on the state <state>, runs: <value>", or "at the top level, verify_at:
// <value>", joined by "; ", every value in YAML's flow form.
func (m QueueMigration) Lines() string {
	b := Baseline()
	review, _ := reviewMove(b)
	accept, _ := acceptMove(b)
	var parts []string
	for i, t := range b.Transitions {
		if t.Verify == nil {
			continue
		}
		v := *t.Verify
		switch i {
		case review:
			v = m.review(v)
		case accept:
			v = m.accept(v)
		}
		by := ""
		if !slices.Equal(t.By, []string{ByAnyone}) {
			by = " by " + strings.Join(t.By, ", ")
		}
		parts = append(parts, fmt.Sprintf("on the transition from %s to %s%s, verify: %s", strings.Join(t.From, ", "), t.To, by, verifyText(v)))
	}
	for _, s := range b.States {
		if s.Runs != nil {
			parts = append(parts, fmt.Sprintf("on the state %s, runs: %s", s.Name, runsText(*s.Runs)))
		}
	}
	return strings.Join(append(parts, "at the top level, verify_at: "+verifyAtText(b.VerifyAt)), "; ")
}

// Apply is the workflow file content, at path rel, with the migration
// written into it and every other byte as it was. With no suite carried over
// to when, the suites of its move from in-progress to review's verify are
// replaced by the migration's, the verify's severity and form kept. With
// one, the whole verify of that move, and of the acceptance, is written on
// its line with the migration's when, each verify's severity kept, since
// one value cannot be rewritten into a when (ADR-0359 §4). Content whose
// migration changes nothing comes back as it is.
func (m QueueMigration) Apply(rel, content string) (string, error) {
	if !m.changes() {
		return content, nil
	}
	want := verifyText(m.review(Verify{Suites: m.Review, Severity: SeverityWarn}))
	w, prob := Parse(rel, content)
	if prob != nil {
		return "", fmt.Errorf("migrate the tiers' queue and when into %s: %w; fix the file, then migrate again", rel, prob)
	}
	i, ok := reviewMove(w)
	if !ok {
		return "", fmt.Errorf("migrate the tiers' queue and when into %s: it has no transition a story takes from %s to %s; add one with verify: %s", rel, migrateFrom, migrateTo, want)
	}
	rv := w.Transitions[i].Verify
	if rv == nil {
		return "", fmt.Errorf("migrate the tiers' queue and when into %s: its transition from %s to %s on line %d gives no verify; add verify: %s to it", rel, migrateFrom, migrateTo, w.Transitions[i].Line, want)
	}
	if len(m.When) == 0 {
		if line, col, ok := suitesAt(content, i); ok {
			if out, ok := replaceValue(content, line, col, suitesText(m.Review)); ok && m.verifies(rel, out) {
				return out, nil
			}
		}
		return "", fmt.Errorf("migrate the tiers' queue and when into %s: the suites of the verify on line %d are not written as all or a list on one line; write the verify as %s", rel, rv.Line, want)
	}
	j, ok := acceptMove(w)
	accept := verifyText(m.accept(Verify{Suites: Suites{All: true}}))
	if !ok {
		return "", fmt.Errorf("migrate the tiers' queue and when into %s: it has no transition with the %s effect a story takes; add one with verify: %s", rel, EffectAccept, accept)
	}
	av := w.Transitions[j].Verify
	if av == nil {
		return "", fmt.Errorf("migrate the tiers' queue and when into %s: its acceptance on line %d gives no verify; add verify: %s to it", rel, w.Transitions[j].Line, accept)
	}
	want, accept = verifyText(m.review(*rv)), verifyText(m.accept(*av))
	refuse := fmt.Errorf("migrate the tiers' queue and when into %s: the verify on line %d or on line %d is not written on one line; write the move to review's as verify: %s, and the acceptance's as verify: %s", rel, rv.Line, av.Line, want, accept)
	type edit struct {
		line, col int
		text      string
	}
	var edits []edit
	for _, e := range []struct {
		at   int
		text string
	}{{i, want}, {j, accept}} {
		line, col, ok := verifyAt(content, e.at)
		if !ok {
			return "", refuse
		}
		edits = append(edits, edit{line, col, e.text})
	}
	// the later first, so that the earlier's line and column still hold
	slices.SortFunc(edits, func(a, b edit) int { return cmp.Or(cmp.Compare(b.line, a.line), cmp.Compare(b.col, a.col)) })
	out := content
	for _, e := range edits {
		if out, ok = replaceValue(out, e.line, e.col, e.text); !ok {
			return "", refuse
		}
	}
	if !m.verifies(rel, out) {
		return "", refuse
	}
	return out, nil
}

// verifies reports whether content parses and its move from in-progress to
// review verifies what the migration writes: the suites it names, unless
// it verifies all, and its when, which the acceptance's verify gives too.
func (m QueueMigration) verifies(rel, content string) bool {
	w, prob := Parse(rel, content)
	if prob != nil {
		return false
	}
	i, ok := reviewMove(w)
	if !ok || w.Transitions[i].Verify == nil {
		return false
	}
	v := w.Transitions[i].Verify
	if !m.Review.All && (v.Suites.All || !slices.Equal(v.Suites.Names, m.Review.Names)) {
		return false
	}
	if !maps.EqualFunc(v.When, m.When, slices.Equal) {
		return false
	}
	if len(m.When) == 0 {
		return true
	}
	j, ok := acceptMove(w)
	return ok && w.Transitions[j].Verify != nil && maps.EqualFunc(w.Transitions[j].Verify.When, m.When, slices.Equal)
}

// reviewMove is the index of w's transition a story takes from in-progress
// to review.
func reviewMove(w Workflow) (int, bool) {
	t, ok := w.Find(TypeStory, migrateFrom, migrateTo)
	if !ok {
		return 0, false
	}
	return slices.IndexFunc(w.Transitions, func(u Transition) bool { return u.Line == t.Line }), true
}

// acceptMove is the index of w's first transition a story takes that gives
// the accept effect.
func acceptMove(w Workflow) (int, bool) {
	t, ok := w.WithEffect(TypeStory, EffectAccept)
	if !ok {
		return 0, false
	}
	return slices.IndexFunc(w.Transitions, func(u Transition) bool { return u.Line == t.Line }), true
}

// verifyNode is the value of the verify of the front matter's transition i,
// nil when it gives none or the front matter does not parse.
func verifyNode(content string, i int) ast.Node {
	fm, _ := frontMatter(content)
	file, err := parser.ParseBytes([]byte("\n"+fm), 0)
	if err != nil || len(file.Docs) == 0 {
		return nil
	}
	kv := pairOf(file.Docs[0].Body, "transitions")
	if kv == nil {
		return nil
	}
	seq, isSeq := kv.Value.(*ast.SequenceNode)
	if !isSeq || i >= len(seq.Values) {
		return nil
	}
	v := pairOf(seq.Values[i], "verify")
	if v == nil {
		return nil
	}
	return v.Value
}

// suitesAt is the 1-based file line and column where the suites of the
// verify of the front matter's transition i start: verify's own value, or
// its suites' when it is a mapping.
func suitesAt(content string, i int) (line, col int, ok bool) {
	n := verifyNode(content, i)
	if n == nil {
		return 0, 0, false
	}
	if pairs(n) != nil {
		s := pairOf(n, "suites")
		if s == nil || s.Value == nil {
			return 0, 0, false
		}
		n = s.Value
	}
	return oneLine(n)
}

// verifyAt is the 1-based file line and column where the verify of the
// front matter's transition i starts, when it is written on one line: all,
// a flow list, or a flow mapping.
func verifyAt(content string, i int) (line, col int, ok bool) {
	n := verifyNode(content, i)
	if n == nil {
		return 0, 0, false
	}
	switch v := n.(type) {
	case *ast.MappingValueNode:
		return 0, 0, false
	case *ast.MappingNode:
		if !v.IsFlowStyle {
			return 0, 0, false
		}
	}
	return oneLine(n)
}

// oneLine is the line and column node n starts at, when it is a value
// written on one line: a word or a flow list. A flow mapping's start is its
// {.
func oneLine(n ast.Node) (line, col int, ok bool) {
	if seq, isSeq := n.(*ast.SequenceNode); isSeq && !seq.IsFlowStyle {
		return 0, 0, false
	}
	if n.GetToken() == nil {
		return 0, 0, false
	}
	pos := n.GetToken().Position
	return pos.Line, pos.Column, true
}

// replaceValue is content with the value that starts on line at column col
// replaced by text: a flow list or mapping up to the ] or } that closes it,
// a quoted word up to its closing quote, or a plain word up to the first
// space, comma, bracket, brace, or comment. It is false when no such value
// starts there or it does not end on the line.
func replaceValue(content string, line, col int, text string) (string, bool) {
	lines := strings.SplitAfter(content, "\n")
	if line < 1 || line > len(lines) {
		return "", false
	}
	runes := []rune(lines[line-1])
	start := col - 1
	if start < 0 || start >= len(runes) {
		return "", false
	}
	end := start
	switch c := runes[start]; c {
	case '[', '{':
		k, ok := flowEnd(runes[start:])
		if !ok {
			return "", false
		}
		end = start + k
	case '"', '\'':
		k := slices.Index(runes[start+1:], c)
		if k < 0 {
			return "", false
		}
		end = start + 1 + k + 1
	default:
		for end < len(runes) && !strings.ContainsRune(" \t\r\n,[]{}#", runes[end]) {
			end++
		}
	}
	if end == start {
		return "", false
	}
	lines[line-1] = string(runes[:start]) + text + string(runes[end:])
	return strings.Join(lines, ""), true
}

// flowEnd is the length of the flow list or mapping runes starts with, up to
// and with the ] or } that closes it, past nested ones and quoted words;
// false when it does not close.
func flowEnd(runes []rune) (int, bool) {
	depth := 0
	for k := 0; k < len(runes); k++ {
		switch c := runes[k]; c {
		case '[', '{':
			depth++
		case ']', '}':
			depth--
			if depth == 0 {
				return k + 1, true
			}
		case '"', '\'':
			q := slices.Index(runes[k+1:], c)
			if q < 0 {
				return 0, false
			}
			k += 1 + q
		}
	}
	return 0, false
}

// suitesText is s as the file writes it: all, or [<suite>, ...].
func suitesText(s Suites) string {
	if s.All {
		return SuitesAll
	}
	return "[" + strings.Join(s.Names, ", ") + "]"
}

// verifyText is v as the file writes it: its suites alone when it gives
// neither severity nor when, else {suites: ...[, severity: ...][, when:
// {<suite>: ["<pattern>", ...], ...}]}, when's suites sorted by name and
// each pattern quoted.
func verifyText(v Verify) string {
	if v.Severity == "" && len(v.When) == 0 {
		return suitesText(v.Suites)
	}
	parts := []string{"suites: " + suitesText(v.Suites)}
	if v.Severity != "" {
		parts = append(parts, "severity: "+v.Severity)
	}
	if len(v.When) > 0 {
		var when []string
		for _, suite := range slices.Sorted(maps.Keys(v.When)) {
			quoted := make([]string, len(v.When[suite]))
			for k, p := range v.When[suite] {
				quoted[k] = strconv.Quote(p)
			}
			when = append(when, suite+": ["+strings.Join(quoted, ", ")+"]")
		}
		parts = append(parts, "when: {"+strings.Join(when, ", ")+"}")
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

// runsText is r as the file writes it: {suites: ..., kluster: [...]}, each
// part it gives.
func runsText(r Runs) string {
	var parts []string
	if r.Suites != nil {
		parts = append(parts, "suites: "+suitesText(*r.Suites))
	}
	if r.Kluster != nil {
		parts = append(parts, "kluster: ["+strings.Join(r.Kluster, ", ")+"]")
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

// verifyAtText is v as the file writes it: {batch: ..., publish: ..., ci:
// ...}, each point it names.
func verifyAtText(v VerifyAt) string {
	var parts []string
	for _, point := range VerifyAtPoints {
		if s := v.At(point); s != nil {
			parts = append(parts, point+": "+suitesText(*s))
		}
	}
	return "{" + strings.Join(parts, ", ") + "}"
}
