package threads

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// The summary rules (ADR-0433 § 11) are what flai can count of how a decision
// is summed up for the operator, who reads it as a line of the ledger and has
// not seen the thread. Decide refuses a decision that breaks one it can refuse,
// and flai check reports every one under RuleSummary. Both judge with
// judgeSummary, so that they cannot differ.

// RuleSummary is the rule flai check reports a decision's summary under.
const RuleSummary = "threads.decision-summary"

const (
	// VerdictWords is the most words a decision's verdict may have.
	VerdictWords = 25
	// ReasonWords is the most words a decision's reason may have.
	ReasonWords = 120
)

// SummaryBreak is one summary rule that a decision breaks.
type SummaryBreak struct {
	// Says names the field and the rule, by how much it is broken, and what to
	// do. It quotes nothing of the decision but IDs.
	Says string
	// Written is whether the rule leaves the decision to be written, so that
	// flai check alone reports it.
	Written bool
}

// SummaryFinding is a decision on a thread that breaks summary rules.
type SummaryFinding struct {
	// Line is the line of the entry's heading in the thread's file, from 1.
	Line int
	// At is the entry's time.
	At string
	// Breaks are the rules it breaks.
	Breaks []SummaryBreak
}

// summary is the words of a decision that the delegate wrote, and none that
// flai did.
type summary struct {
	verdict, choice, act, reason string
	passedOver                   []string
}

// SummaryFindings are the decisions on the thread that break a summary rule. It
// judges each entry headed as a decision, one with a field missing included,
// which Entries reads as none, and no other entry.
func (th *Thread) SummaryFindings() []SummaryFinding {
	if !strings.Contains(th.Body, decisionMark) {
		return nil
	}
	var out []SummaryFinding
	locs := entryHeading.FindAllStringSubmatchIndex(th.Body, -1)
	for i, loc := range locs {
		if th.Body[loc[4]:loc[5]] != Delegate+decisionMark {
			continue
		}
		end := len(th.Body)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		s, ok := summaryOf(strings.TrimSpace(th.Body[loc[1]:end]))
		if !ok {
			continue
		}
		if breaks := judgeSummary(s); len(breaks) > 0 {
			out = append(out, SummaryFinding{Line: th.above + 1 + strings.Count(th.Body[:loc[0]], "\n"), At: th.Body[loc[2]:loc[3]], Breaks: breaks})
		}
	}
	return out
}

// summaryOf reads the delegate's own words from a decision's text, each field
// empty that the text does not have. It answers false for a text that opens
// with a verdict and cannot be read all the same, a paragraph being there
// twice: which of the two counts cannot be told.
func summaryOf(text string) (summary, bool) {
	fields := paragraphsOf(text, decisionParagraphs)
	if fields == nil && strings.HasPrefix(text, verdictName) {
		return summary{}, false
	}
	s := summary{verdict: fields[verdictName], choice: fields[choiceName], act: fields[actName], reason: fields[reasonName]}
	if namedRecommendation.MatchString(s.choice) {
		s.choice = "" // a confirmation, in flai's words
	}
	if fields[passedOverName] != noOther {
		s.passedOver = strings.Split(fields[passedOverName], "\n")
	}
	return s, true
}

// judgeSummary is every summary rule that s breaks.
func judgeSummary(s summary) []SummaryBreak {
	var out []SummaryBreak
	refuse := func(format string, args ...any) {
		out = append(out, SummaryBreak{Says: fmt.Sprintf(format, args...)})
	}
	n := countWords(s.verdict)
	if n == 0 {
		refuse("it has no verdict: say in one line what was decided")
	}
	if n > 0 && strings.ContainsAny(s.verdict, "\r\n") {
		refuse("the verdict has more than one line: say in one line what was decided, and the rest in the reason")
	}
	if n > VerdictWords {
		refuse("the verdict has %d words, %d over the limit of %d", n, n-VerdictWords, VerdictWords)
	}
	if ids := idsIn(s.verdict); len(ids) > 0 {
		they, them := "they are", "the IDs"
		if len(ids) == 1 {
			they, them = "it is", "the ID"
		}
		refuse("the verdict names %s: say in words what %s, and leave %s to the reason or the source", listed(ids), they, them)
	}
	if n := countWords(s.reason); n > ReasonWords {
		refuse("the reason has %d words, %d over the limit of %d", n, n-ReasonWords, ReasonWords)
	}
	for _, f := range []struct {
		name  string
		texts []string
	}{{"the choice", []string{s.choice}}, {"the act", []string{s.act}}, {"an option passed over", s.passedOver}, {"the reason", []string{s.reason}}} {
		var ids []string
		for _, text := range f.texts {
			ids = append(ids, idsAlone(text)...)
		}
		if ids = unique(ids); len(ids) > 0 {
			out = append(out, SummaryBreak{Written: true, Says: fmt.Sprintf("%s names %s with no words beside it that say what it is", f.name, listed(ids))})
		}
	}
	return out
}

// refuseSummary is the refusal of a decision that breaks summary rules, a line
// for each, or nil when it breaks none that keeps it from being written.
func refuseSummary(s summary) error {
	var says []string
	for _, b := range judgeSummary(s) {
		if !b.Written {
			says = append(says, b.Says)
		}
	}
	switch len(says) {
	case 0:
		return nil
	case 1:
		return errors.New(says[0])
	}
	return fmt.Errorf("it breaks %d of the rules for a summary:\n%s", len(says), strings.Join(says, "\n"))
}

// countWords counts the runs of characters between spaces that have a letter or
// a digit in them.
func countWords(text string) int {
	n := 0
	for _, run := range strings.Fields(text) {
		if strings.ContainsFunc(run, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) {
			n++
		}
	}
	return n
}

var (
	// hyphenated is a word with what hyphens join to it, such as S-0001,
	// UTF-8, or 2027-01-01. An underscore is none of it, since it may be
	// markdown's emphasis around the word.
	hyphenated = regexp.MustCompile(`[\pL\pN]+(?:-[\pL\pN]+)*`)
	// recordID is the ID of an epic, a story, a task, an issue, a thread, a
	// conversation, an ADR, a digest entry, or a preference that such a word is
	// or holds, as a file's name does.
	recordID = regexp.MustCompile(`(?:^|-)((?:E|S|T|I|TH|MS|ADR|D|P)-[0-9]{1,6})(?:-|$)`)
)

// curves are the elliptic curves whose names read as a preference's number.
var curves = []string{"P-224", "P-256", "P-384", "P-521"}

// idOf is the ID that word, one hyphenated finds, is or holds, or "".
func idOf(word string) string {
	if m := recordID.FindStringSubmatch(word); m != nil && !slices.Contains(curves, m[1]) {
		return m[1]
	}
	return ""
}

// idsIn are the IDs of the project's records that text names, each once.
func idsIn(text string) []string {
	var ids []string
	for _, word := range hyphenated.FindAllString(text, -1) {
		if id := idOf(word); id != "" {
			ids = append(ids, id)
		}
	}
	return unique(ids)
}

var (
	linkTarget = regexp.MustCompile(`\]\([^)\s]*\)`)
	// abbreviated is a word whose full stop ends no sentence.
	abbreviated = regexp.MustCompile(`(?i)\b(e\.g|i\.e|cf|vs)\.`)
	// sentenceEnd ends a sentence, with what closes around its stop.
	sentenceEnd = regexp.MustCompile(`[.!?][)\]"'*_]*(?:\s+|$)`)
	// ownLine opens a line that does not go on with the one before: a list
	// entry, a heading, or a table's row.
	ownLine = regexp.MustCompile(`^\s*(?:[-*+]\s|[0-9]+[.)]\s|#+\s|\|)`)
	// fence opens or closes a fenced block. A line that closes its own
	// backticks is a span of code, and no fence.
	fence = regexp.MustCompile("^\\s*(?:`{3,}[^`]*$|~~~)")
)

// sayNothing are the words that beside an ID do not say what it is: the names
// of the kinds of record, and words that only join.
var sayNothing = func() map[string]bool {
	words := map[string]bool{}
	for _, w := range strings.Fields(`
		epic epics story stories task tasks issue issues thread threads
		conversation conversations message messages adr adrs decision decisions
		record records digest entry entries preference preferences section sections
		a also an and as at both but by cf eg for from ie in like of on or
		per s same see so than that the then these this those to too under via vs with`) {
		words[w] = true
	}
	return words
}()

// idsAlone are the IDs in text with no words beside them that say what they
// are: each in a sentence, or a list entry, that holds nothing but IDs, the
// names of their kinds, and words that only join.
func idsAlone(text string) []string {
	var out []string
	for _, sentence := range sentences(text) {
		ids := idsIn(sentence)
		if len(ids) == 0 {
			continue
		}
		if !slices.ContainsFunc(hyphenated.FindAllString(sentence, -1), func(word string) bool {
			return strings.ContainsFunc(word, unicode.IsLetter) && idOf(word) == "" && !sayNothing[strings.ToLower(word)]
		}) {
			out = append(out, ids...)
		}
	}
	return unique(out)
}

// sentences are the sentences of text, each list entry, heading, and row of a
// table ending the one before it. What a fenced block holds is left out, as is
// where a link leads.
func sentences(text string) []string {
	var blocks []string
	open, fenced := false, false
	for _, line := range strings.Split(linkTarget.ReplaceAllString(text, "]"), "\n") {
		switch {
		case fence.MatchString(line):
			open, fenced = false, !fenced
		case fenced:
		case strings.TrimSpace(line) == "":
			open = false
		case open && !ownLine.MatchString(line):
			blocks[len(blocks)-1] += " " + line
		default:
			blocks, open = append(blocks, line), true
		}
	}
	var out []string
	for _, block := range blocks {
		block = abbreviated.ReplaceAllStringFunc(block, func(w string) string { return strings.ReplaceAll(w, ".", "") })
		out = append(out, sentenceEnd.Split(block, -1)...)
	}
	return out
}

// unique is ids, each once, in the order they came in.
func unique(ids []string) []string {
	var out []string
	for _, id := range ids {
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

// listed is ids as a sentence lists them: "A", "A and B", "A, B, and C".
func listed(ids []string) string {
	switch n := len(ids); n {
	case 1:
		return ids[0]
	case 2:
		return ids[0] + " and " + ids[1]
	default:
		return strings.Join(ids[:n-1], ", ") + ", and " + ids[n-1]
	}
}
