package workflow

import (
	"fmt"
	"slices"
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

// MixedTier is a queue tier without when that stays in the move to review
// because its suite has a tier that is not left to the batch.
type MixedTier struct {
	Tier  string
	Suite string
}

// QueueMigration is what stands in the workflow file in place of the tiers'
// queue and when (ADR-0323 §1).
type QueueMigration struct {
	// Keys reports whether any tier gives queue and no when, the one kind
	// that migrates: a queue tier that gives when keeps both, honoured
	// whatever the workflow file says, since the file cannot say what its
	// when says (ADR-0323 §1, TH-1336).
	Keys bool
	// Review is the suites the move from in-progress to review verifies.
	Review Suites
	// Left are the suites left to the batch, in the order the tiers first
	// name them.
	Left []string
	// Mixed are the queue tiers that cannot be left to the batch alone, in
	// tier order: giving each a suite of its own would leave it.
	Mixed []MixedTier
}

// MigrateQueueKeys is the migration of tiers' queue and when to the
// workflow file's suites, the tiers in manifest order (ADR-0323 §1).
func MigrateQueueKeys(tiers []QueueTier) QueueMigration {
	var m QueueMigration
	var order []string
	// run are the suites with a tier that is not manual, held those with
	// one that a close-out runs.
	run, held := map[string]bool{}, map[string]bool{}
	for _, t := range tiers {
		m.Keys = m.Keys || (t.Queue && len(t.When) == 0)
		s := t.suite()
		if !slices.Contains(order, s) {
			order = append(order, s)
		}
		if !t.Manual {
			run[s] = true
			held[s] = held[s] || !t.leaves()
		}
	}
	var stay []string
	for _, s := range order {
		switch {
		case !run[s]:
		case held[s]:
			stay = append(stay, s)
		default:
			m.Left = append(m.Left, s)
		}
	}
	for _, t := range tiers {
		if t.leaves() && held[t.suite()] {
			m.Mixed = append(m.Mixed, MixedTier{Tier: t.Name, Suite: t.suite()})
		}
	}
	m.Review = Suites{All: true}
	if len(m.Left) > 0 && len(stay) > 0 {
		m.Review = Suites{Names: stay}
	}
	return m
}

// Lines are the baseline's suite lines with the migration's verify on the
// move to review, as one line of text a message can quote: each key as
// "on the transition from <from> to <to>[ by <by>], verify: <value>",
// "on the state <state>, runs: <value>", or "at the top level, verify_at:
// <value>", joined by "; ", every value in YAML's flow form.
func (m QueueMigration) Lines() string {
	b := Baseline()
	review, _ := reviewMove(b)
	var parts []string
	for i, t := range b.Transitions {
		if t.Verify == nil {
			continue
		}
		v := *t.Verify
		if i == review {
			v.Suites = m.Review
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

// Apply is the workflow file content, at path rel, with the suites of its
// move from in-progress to review's verify replaced by the migration's, and
// every other byte, the verify's severity among them, as it was. Content
// whose move the migration leaves verifying all comes back as it is.
func (m QueueMigration) Apply(rel, content string) (string, error) {
	if m.Review.All {
		return content, nil
	}
	want := verifyText(Verify{Suites: m.Review, Severity: SeverityWarn})
	w, prob := Parse(rel, content)
	if prob != nil {
		return "", fmt.Errorf("migrate the tiers' queue and when into %s: %w; fix the file, then migrate again", rel, prob)
	}
	i, ok := reviewMove(w)
	if !ok {
		return "", fmt.Errorf("migrate the tiers' queue and when into %s: it has no transition a story takes from %s to %s; add one with verify: %s", rel, migrateFrom, migrateTo, want)
	}
	if w.Transitions[i].Verify == nil {
		return "", fmt.Errorf("migrate the tiers' queue and when into %s: its transition from %s to %s on line %d gives no verify; add verify: %s to it", rel, migrateFrom, migrateTo, w.Transitions[i].Line, want)
	}
	if line, col, ok := suitesAt(content, i); ok {
		if out, ok := replaceValue(content, line, col, suitesText(m.Review)); ok && verifies(rel, out, m.Review) {
			return out, nil
		}
	}
	return "", fmt.Errorf("migrate the tiers' queue and when into %s: the suites of the verify on line %d are not written as all or a list on one line; write the verify as %s", rel, w.Transitions[i].Verify.Line, want)
}

// verifies reports whether content parses and its move from in-progress to
// review verifies the suites s names.
func verifies(rel, content string, s Suites) bool {
	w, prob := Parse(rel, content)
	if prob != nil {
		return false
	}
	i, ok := reviewMove(w)
	return ok && w.Transitions[i].Verify != nil && !w.Transitions[i].Verify.Suites.All &&
		slices.Equal(w.Transitions[i].Verify.Suites.Names, s.Names)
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

// suitesAt is the 1-based file line and column where the suites of the
// verify of the front matter's transition i start: verify's own value, or
// its suites' when it is a mapping.
func suitesAt(content string, i int) (line, col int, ok bool) {
	fm, _ := frontMatter(content)
	file, err := parser.ParseBytes([]byte("\n"+fm), 0)
	if err != nil || len(file.Docs) == 0 {
		return 0, 0, false
	}
	kv := pairOf(file.Docs[0].Body, "transitions")
	if kv == nil {
		return 0, 0, false
	}
	seq, isSeq := kv.Value.(*ast.SequenceNode)
	if !isSeq || i >= len(seq.Values) {
		return 0, 0, false
	}
	v := pairOf(seq.Values[i], "verify")
	if v == nil || v.Value == nil {
		return 0, 0, false
	}
	n := v.Value
	if pairs(n) != nil {
		s := pairOf(n, "suites")
		if s == nil || s.Value == nil {
			return 0, 0, false
		}
		n = s.Value
	}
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
// replaced by text: a flow list up to its ], a quoted word up to its closing
// quote, or a plain word up to the first space, comma, bracket, brace, or
// comment. It is false when no such value starts there.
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
	case '[', '"', '\'':
		closer := c
		if c == '[' {
			closer = ']'
		}
		k := slices.Index(runes[start+1:], closer)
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

// suitesText is s as the file writes it: all, or [<suite>, ...].
func suitesText(s Suites) string {
	if s.All {
		return SuitesAll
	}
	return "[" + strings.Join(s.Names, ", ") + "]"
}

// verifyText is v as the file writes it: its suites alone when it gives no
// severity, else {suites: ..., severity: ...}.
func verifyText(v Verify) string {
	if v.Severity == "" {
		return suitesText(v.Suites)
	}
	return fmt.Sprintf("{suites: %s, severity: %s}", suitesText(v.Suites), v.Severity)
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
