package storygit

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// ErrNotSettled marks a markdown file that MergeMarkdown cannot merge by sections.
var ErrNotSettled = errors.New("the markdown file is not settled by sections; resolve the stop by hand")

// MergeMarkdown merges a markdown file from a stopped rebase's three versions by sections (ADR-0175).
//
// A section both sides change merges by lines, and lines both change that are
// prose, list items, or table rows merge by their sentences (ADR-0287) or
// their words (ADR-0314); so do the value lines of a front matter block
// scalar both change under one key line (ADR-0333). ours is the branch being
// rebased onto and theirs the commit being replayed, as Stages names them. A file it cannot settle is an error wrapping
// ErrNotSettled that names each section by its heading path, and each front
// matter key, it could not settle.
func MergeMarkdown(base, ours, theirs string) (string, error) {
	b, o, t := parseMarkdown(base), parseMarkdown(ours), parseMarkdown(theirs)
	front, unsettled := mergeFrontMatter(b.front, o.front, t.front)
	parts, why := mergeSections(b.sections, o.sections, t.sections)
	unsettled = append(unsettled, why...)
	if len(unsettled) > 0 {
		return "", fmt.Errorf("%w: %s", ErrNotSettled, strings.Join(unsettled, "; "))
	}
	return renderMarkdown(front, parts, o.sections, t.sections, o.newline || t.newline), nil
}

// mdDoc is a markdown file cut by sections.
type mdDoc struct {
	front    *frontMatter // nil when the file has none
	sections []mdSection  // the text before the first heading always first
	newline  bool         // the file ends with a newline
}

// frontMatter is a file's YAML front matter, cut by its top-level keys.
type frontMatter struct {
	open, close string // the delimiter lines as written
	entries     []mdPart
}

// mdPart is a front matter key or a section: its key, how an error names
// it, and its lines without their newlines.
type mdPart struct {
	key, where string
	lines      []string
}

// mdSection is a section, or the text before the first heading.
type mdSection = mdPart

// preambleKey keys the text before the first heading, which every version has.
const preambleKey = ""

// parseMarkdown cuts text into its front matter and sections.
func parseMarkdown(text string) mdDoc {
	lines, newline := splitLines(text)
	doc := mdDoc{newline: newline}
	if len(lines) > 0 && isDelimiter(lines[0]) {
		for i := 1; i < len(lines); i++ {
			if isDelimiter(lines[i]) {
				doc.front = &frontMatter{open: lines[0], close: lines[i], entries: frontEntries(lines[1:i])}
				lines = lines[i+1:]
				break
			}
		}
	}
	doc.sections = cutSections(lines)
	return doc
}

// splitLines splits text into lines without their newlines, and reports
// whether it ends with one.
func splitLines(text string) ([]string, bool) {
	if text == "" {
		return nil, false
	}
	newline := strings.HasSuffix(text, "\n")
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n"), newline
}

// isDelimiter reports whether line opens or closes front matter.
func isDelimiter(line string) bool { return strings.TrimRight(line, "\r") == "---" }

// frontEntries cuts front matter lines at its top-level keys; the lines after
// a key up to the next, such as list items and indented lines, belong to it.
func frontEntries(lines []string) []mdPart {
	var out []mdPart
	seen := map[string]int{}
	for _, l := range lines {
		if key, ok := frontKey(l); ok {
			seen[key]++
			out = append(out, mdPart{
				key:   key + "\x00" + strconv.Itoa(seen[key]),
				where: fmt.Sprintf("front matter key %q", key) + occurrence(seen[key]),
				lines: []string{l},
			})
			continue
		}
		if len(out) == 0 {
			out = append(out, mdPart{key: preambleKey, where: "the front matter before its first key"})
		}
		out[len(out)-1].lines = append(out[len(out)-1].lines, l)
	}
	return out
}

// frontKey reads the key of a top-level `key: value` line.
func frontKey(line string) (string, bool) {
	if line == "" || strings.ContainsRune(" \t-#", rune(line[0])) {
		return "", false
	}
	key, _, ok := strings.Cut(line, ":")
	return strings.TrimSpace(key), ok
}

// frontValue is a front matter line's value, without spaces or quotes.
func frontValue(line string) string {
	_, v, _ := strings.Cut(line, ":")
	return strings.Trim(strings.TrimSpace(v), `"'`)
}

// occurrence names the second and later uses of a repeated key or heading path.
func occurrence(n int) string {
	if n < 2 {
		return ""
	}
	return fmt.Sprintf(" (occurrence %d)", n)
}

// cutSections cuts the body of a markdown file at its ATX headings outside
// fenced code blocks, keying each section by its heading path.
func cutSections(lines []string) []mdSection {
	out := []mdSection{{key: preambleKey, where: "the text before the first heading"}}
	type heading struct {
		level int
		text  string
	}
	var stack []heading
	seen := map[string]int{}
	fence := ""
	for _, l := range lines {
		cur := &out[len(out)-1]
		switch {
		case fence != "":
			if closesFence(l, fence) {
				fence = ""
			}
		case fenceMarker(l) != "":
			fence = fenceMarker(l)
		default:
			level, text, ok := atxHeading(l)
			if !ok {
				break
			}
			for len(stack) > 0 && stack[len(stack)-1].level >= level {
				stack = stack[:len(stack)-1]
			}
			stack = append(stack, heading{level, text})
			texts := make([]string, len(stack))
			for i, h := range stack {
				texts[i] = h.text
			}
			path := strings.Join(texts, "\x00")
			seen[path]++
			out = append(out, mdSection{
				key:   path + "\x00" + strconv.Itoa(seen[path]),
				where: fmt.Sprintf("section %q", strings.Join(texts, " > ")) + occurrence(seen[path]),
				lines: []string{l},
			})
			continue
		}
		cur.lines = append(cur.lines, l)
	}
	return out
}

// fenceMarker is the run of three or more backticks or tildes that opens a
// fenced code block on line, or empty when line opens none.
func fenceMarker(line string) string {
	s := strings.TrimLeft(line, " ")
	if len(line)-len(s) > 3 || (!strings.HasPrefix(s, "```") && !strings.HasPrefix(s, "~~~")) {
		return ""
	}
	n := len(s) - len(strings.TrimLeft(s, s[:1]))
	if s[0] == '`' && strings.Contains(s[n:], "`") {
		return ""
	}
	return s[:n]
}

// closesFence reports whether line closes the fenced code block open opened.
func closesFence(line, open string) bool {
	m := fenceMarker(line)
	return m != "" && m[0] == open[0] && len(m) >= len(open) &&
		strings.TrimSpace(strings.TrimLeft(line, " ")[len(m):]) == ""
}

// atxHeading reads an ATX heading's level and text.
func atxHeading(line string) (int, string, bool) {
	s := strings.TrimLeft(strings.TrimRight(line, "\r"), " ")
	if len(line)-len(strings.TrimLeft(line, " ")) > 3 {
		return 0, "", false
	}
	level := len(s) - len(strings.TrimLeft(s, "#"))
	rest := s[level:]
	if level == 0 || level > 6 || (rest != "" && rest[0] != ' ' && rest[0] != '\t') {
		return 0, "", false
	}
	text := strings.TrimSpace(rest)
	if closed := strings.TrimRight(text, "#"); closed == "" || strings.HasSuffix(closed, " ") || strings.HasSuffix(closed, "\t") {
		text = strings.TrimSpace(closed)
	}
	return level, text, true
}

// sameText reports whether two versions of a part, nil when absent, are alike.
func sameText(a, b *mdPart) bool {
	if a == nil || b == nil {
		return a == b
	}
	return slices.Equal(a.lines, b.lines)
}

// byKey indexes parts by key.
func byKey(parts []mdPart) map[string]*mdPart {
	m := make(map[string]*mdPart, len(parts))
	for i := range parts {
		m[parts[i].key] = &parts[i]
	}
	return m
}

// mergeFrontMatter merges front matter key by key: ours' keys in ours'
// order, then the keys only theirs has.
func mergeFrontMatter(b, o, t *frontMatter) (*frontMatter, []string) {
	entriesOf := func(f *frontMatter) []mdPart {
		if f == nil {
			return nil
		}
		return f.entries
	}
	oe, te := entriesOf(o), entriesOf(t)
	bm, om, tm := byKey(entriesOf(b)), byKey(oe), byKey(te)
	var entries []mdPart
	var unsettled []string
	keep := func(key, where string) {
		e, ok := mergeFrontKey(key, bm[key], om[key], tm[key])
		switch {
		case ok && e != nil:
			entries = append(entries, *e)
		case !ok && om[key] != nil && tm[key] != nil:
			unsettled = append(unsettled, where+": both sides change it differently")
		case !ok:
			unsettled = append(unsettled, where+": one side removes it and the other changes it")
		}
	}
	for _, e := range oe {
		keep(e.key, e.where)
	}
	for _, e := range te {
		if om[e.key] == nil {
			keep(e.key, e.where)
		}
	}
	present := o != nil // the front matter itself follows the side that adds or removes it
	if (o != nil) == (b != nil) {
		present = t != nil
	}
	if !present && len(entries) == 0 {
		return nil, unsettled
	}
	delims := o
	if delims == nil {
		delims = t
	}
	if delims == nil {
		delims = b
	}
	return &frontMatter{open: delims.open, close: delims.close, entries: entries}, unsettled
}

// mergeFrontKey merges one front matter key; updated, changed differently by
// both, takes the later date, and a block scalar both change under one key
// line merges its value's lines as a section's lines merge (ADR-0333). It
// reports false when the key is not settled.
func mergeFrontKey(key string, b, o, t *mdPart) (*mdPart, bool) {
	switch {
	case sameText(o, t), sameText(t, b):
		return o, true
	case sameText(o, b):
		return t, true
	case strings.HasPrefix(key, "updated\x00") && o != nil && t != nil:
		if frontValue(t.lines[0]) > frontValue(o.lines[0]) {
			return t, true
		}
		return o, true
	case b == nil || o == nil || t == nil:
		return nil, false
	case key != preambleKey && blockScalar(b.lines[0]) && o.lines[0] == b.lines[0] && t.lines[0] == b.lines[0]:
		lines, ok := mergeLines(b.lines[1:], o.lines[1:], t.lines[1:])
		if !ok {
			return nil, false
		}
		return &mdPart{key: o.key, where: o.where, lines: append([]string{o.lines[0]}, lines...)}, true
	}
	return nil, false
}

// blockScalar reports whether a front matter key line opens a YAML block
// scalar: its value is '|' or '>', then at most one chomping sign and one
// indentation indicator, in either order (ADR-0333).
func blockScalar(line string) bool {
	_, v, _ := strings.Cut(line, ":")
	v = strings.TrimSpace(v)
	if v == "" || (v[0] != '|' && v[0] != '>') {
		return false
	}
	signs, digits := 0, 0
	for _, c := range v[1:] {
		switch {
		case c == '+' || c == '-':
			signs++
		case '1' <= c && c <= '9':
			digits++
		default:
			return false
		}
	}
	return signs <= 1 && digits <= 1
}

// mdChunk is a section of the merged file, and whether it is ours' addition
// that theirs lacks, which theirs' additions at the same place follow.
type mdChunk struct {
	mdSection
	oursOnly bool
}

// mergeSections merges the sections in ours' order, placing each that only
// theirs adds after the section preceding it in theirs and after ours'
// additions there.
func mergeSections(b, o, t []mdSection) ([]mdChunk, []string) {
	bm, om, tm := byKey(b), byKey(o), byKey(t)
	var out []mdChunk
	var unsettled []string
	theirsToPlace := map[string]bool{}
	for i := range o {
		s := &o[i]
		bs, ts := bm[s.key], tm[s.key]
		switch {
		case sameText(s, ts), sameText(ts, bs):
			out = append(out, mdChunk{*s, bs == nil && !sameText(s, ts)})
		case sameText(s, bs):
			if ts != nil {
				out = append(out, mdChunk{mdSection: *ts})
			}
		case bs == nil:
			out = append(out, mdChunk{*s, true})
			theirsToPlace[s.key] = true
		case ts == nil:
			unsettled = append(unsettled, s.where+": one side removes it and the other changes it")
		default:
			lines, ok := mergeLines(bs.lines, s.lines, ts.lines)
			if !ok {
				unsettled = append(unsettled, s.where+": both sides change the same lines")
				continue
			}
			out = append(out, mdChunk{mdSection: mdSection{key: s.key, where: s.where, lines: lines}})
		}
	}
	for i := range t {
		s := &t[i]
		bs := bm[s.key]
		switch {
		case om[s.key] != nil && !theirsToPlace[s.key]:
			continue
		case om[s.key] == nil && bs != nil:
			if !sameText(s, bs) {
				unsettled = append(unsettled, s.where+": one side removes it and the other changes it")
			}
			continue
		}
		out = slices.Insert(out, placeAfter(out, t[:i]), mdChunk{mdSection: *s})
	}
	return out, unsettled
}

// placeAfter is where in out a section of theirs goes that follows the
// sections before: after the last of them out holds, and after ours'
// additions that follow it.
func placeAfter(out []mdChunk, before []mdSection) int {
	at := -1
	for i := len(before) - 1; i >= 0 && at < 0; i-- {
		for j := len(out) - 1; j >= 0 && at < 0; j-- {
			if out[j].key == before[i].key {
				at = j + 1
			}
		}
	}
	if at < 0 {
		at = len(out)
	}
	for at < len(out) && out[at].oursOnly {
		at++
	}
	return at
}

// renderMarkdown writes the merged file. A section that ends without a blank
// line gets one before the next heading when no side put the two together,
// as when it ended its side's file.
func renderMarkdown(front *frontMatter, parts []mdChunk, o, t []mdSection, newline bool) string {
	adjacent := map[[2]string]bool{}
	for _, side := range [][]mdSection{o, t} {
		for i := 1; i < len(side); i++ {
			adjacent[[2]string{side[i-1].key, side[i].key}] = true
		}
	}
	var lines []string
	if front != nil {
		lines = append(lines, front.open)
		for _, e := range front.entries {
			lines = append(lines, e.lines...)
		}
		lines = append(lines, front.close)
	}
	for i, p := range parts {
		if i > 0 {
			prev := parts[i-1].lines
			if len(prev) > 0 && strings.TrimSpace(prev[len(prev)-1]) != "" && !adjacent[[2]string{parts[i-1].key, p.key}] {
				lines = append(lines, "")
			}
		}
		lines = append(lines, p.lines...)
	}
	text := strings.Join(lines, "\n")
	if newline && len(lines) > 0 {
		text += "\n"
	}
	return text
}

// lineHunk replaces the base lines [start, end) with lines; start == end inserts.
type lineHunk struct {
	start, end int
	lines      []string
}

// mergeLines merges two sides' changes to base line by line. Changes that
// touch different base lines are both kept, even when adjacent; insertions
// at one place take ours' lines, then theirs'; a change both make alike is
// kept once. Where both change the same base lines, and every line there is
// prose, a list item, or a table row on all three sides, it merges those lines
// again by their sentences when none is a table row (ADR-0287), and by their
// words when that does not settle them (ADR-0314). It reports false when both
// change or remove the same base lines and that does not settle them.
func mergeLines(base, ours, theirs []string) ([]string, bool) {
	kb, ko, kt := lineKinds(base), lineKinds(ours), lineKinds(theirs)
	return merge3(base, ours, theirs, false, func(r overlap) ([]string, bool) {
		kinds := slices.Concat(kb[r.start:r.end], ko[r.o0:r.o1], kt[r.t0:r.t1])
		if slices.Contains(kinds, otherLine) {
			return nil, false
		}
		b, o, t := base[r.start:r.end], ours[r.o0:r.o1], theirs[r.t0:r.t1]
		if !slices.Contains(kinds, tableRowLine) {
			if lines, ok := mergeTokens(b, o, t, sentences, false); ok {
				return lines, true
			}
		}
		return mergeTokens(b, o, t, words, true)
	})
}

// overlap is a run of base lines both sides change, base[start:end], with
// each side's lines for it, ours[o0:o1] and theirs[t0:t1].
type overlap struct {
	start, end, o0, o1, t0, t1 int
}

// merge3 merges two sides' changes to base element by element, as mergeLines
// describes. With strictPoints, changes of the two sides that meet at one point
// between elements make merge3 report false: different insertions there, or an
// insertion where the other side's change begins or ends. Without it,
// insertions at one place take ours' elements, then theirs'. Where both change
// the same elements it gathers the run of base elements their overlapping
// changes span and settles it with settle; a nil settle, or one that reports
// false, makes merge3 report false.
func merge3(base, ours, theirs []string, strictPoints bool, settle func(overlap) ([]string, bool)) ([]string, bool) {
	ho, ht := lineHunks(base, ours), lineHunks(base, theirs)
	oShift, tShift := 0, 0 // how far each side's index runs ahead of base's past the hunks taken
	popO := func() lineHunk {
		h := ho[0]
		ho = ho[1:]
		oShift += len(h.lines) - (h.end - h.start)
		return h
	}
	popT := func() lineHunk {
		h := ht[0]
		ht = ht[1:]
		tShift += len(h.lines) - (h.end - h.start)
		return h
	}
	var out []string
	pos := 0
	for len(ho) > 0 || len(ht) > 0 {
		var h lineHunk
		switch {
		case len(ht) == 0:
			h = popO()
		case len(ho) == 0:
			h = popT()
		default:
			a, c := ho[0], ht[0]
			switch {
			case a.start == c.start && a.end == c.end && slices.Equal(a.lines, c.lines):
				h = popO()
				popT()
			case strictPoints && meetAtPoint(a, c):
				return nil, false
			case a.start == a.end && c.start == c.end && a.start == c.start:
				h = lineHunk{a.start, a.end, slices.Concat(popO().lines, popT().lines)}
			case touches(a, c):
				if settle == nil {
					return nil, false
				}
				span := lineHunk{start: min(a.start, c.start), end: max(a.end, c.end)}
				o0, t0 := span.start+oShift, span.start+tShift
				for grows := true; grows; {
					switch {
					case len(ho) > 0 && touches(ho[0], span):
						span.end = max(span.end, popO().end)
					case len(ht) > 0 && touches(ht[0], span):
						span.end = max(span.end, popT().end)
					default:
						grows = false
					}
				}
				lines, ok := settle(overlap{span.start, span.end, o0, span.end + oShift, t0, span.end + tShift})
				if !ok {
					return nil, false
				}
				h = lineHunk{span.start, span.end, lines}
			// I-0407: the hunk that starts first goes first, and of two that
			// start at one place the insertion; an insertion of ours after
			// theirs' start taken first made base[pos:h.start] run backwards.
			// Past a.start < c.start, a.end == c.start holds only for an
			// insertion of ours where theirs' change starts.
			case a.start < c.start || a.end == c.start:
				h = popO()
			default:
				h = popT()
			}
		}
		out = append(out, base[pos:h.start]...)
		out = append(out, h.lines...)
		pos = h.end
	}
	return append(out, base[pos:]...), true
}

// lineKind is what a line is to the merges of lines both sides change.
type lineKind int

const (
	otherLine    lineKind = iota // a heading, a fence line, or a line inside a fenced code block
	proseLine                    // prose or a list item
	tableRowLine                 // a line that starts with '|'
)

// lineKinds marks each line's kind.
func lineKinds(lines []string) []lineKind {
	out := make([]lineKind, len(lines))
	fence := ""
	for i, l := range lines {
		switch {
		case fence != "":
			if closesFence(l, fence) {
				fence = ""
			}
		case fenceMarker(l) != "":
			fence = fenceMarker(l)
		default:
			if _, _, heading := atxHeading(l); heading {
				break
			}
			out[i] = proseLine
			if strings.HasPrefix(strings.TrimSpace(l), "|") {
				out[i] = tableRowLine
			}
		}
	}
	return out
}

// mergeTokens merges three versions of a run of lines by the tokens cut cuts
// them into, reporting false when both sides change or remove the same token,
// or, with strictPoints, when their changes meet at one point (merge3).
func mergeTokens(base, ours, theirs []string, cut func([]string) []string, strictPoints bool) ([]string, bool) {
	tokens, ok := merge3(cut(base), cut(ours), cut(theirs), strictPoints, nil)
	if !ok {
		return nil, false
	}
	text := strings.Join(tokens, "")
	if text == "" {
		return nil, true
	}
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n"), true
}

// sentences cuts lines into tokens that join back into them: each sentence,
// which ends at '.', '?', or '!' followed by a space or the line's end; each
// run of spaces and tabs; and the line break that ends each line.
func sentences(lines []string) []string { return cutTokens(lines, sentenceEnd) }

// words cuts lines into tokens that join back into them: each run of
// characters that are not spaces or tabs; each run of spaces and tabs; and
// the line break that ends each line.
func words(lines []string) []string { return cutTokens(lines, wordEnd) }

// cutTokens cuts lines into runs of spaces and tabs, the tokens end measures
// between them, and the line break that ends each line.
func cutTokens(lines []string, end func(string) int) []string {
	var out []string
	for _, l := range lines {
		for l != "" {
			n := len(l) - len(strings.TrimLeft(l, " \t"))
			if n == 0 {
				n = end(l)
			}
			out = append(out, l[:n])
			l = l[n:]
		}
		out = append(out, "\n")
	}
	return out
}

// wordEnd is the length of the word that starts line: up to its first space
// or tab, or the whole line when it has none.
func wordEnd(line string) int {
	if n := strings.IndexAny(line, " \t"); n >= 0 {
		return n
	}
	return len(line)
}

// sentenceEnd is the length of the sentence that starts line: through its
// first '.', '?', or '!' followed by a space, a tab, or the line's end, or the
// whole line when it has none.
func sentenceEnd(line string) int {
	for i := 0; i < len(line); i++ {
		if strings.IndexByte(".?!", line[i]) >= 0 && (i+1 == len(line) || line[i+1] == ' ' || line[i+1] == '\t') {
			return i + 1
		}
	}
	return len(line)
}

// touches reports whether two hunks change the same base lines, or one
// inserts lines inside those the other changes.
func touches(a, c lineHunk) bool {
	switch {
	case a.start == a.end:
		return c.start < a.start && a.start < c.end
	case c.start == c.end:
		return a.start < c.start && c.start < a.end
	}
	return a.start < c.end && c.start < a.end
}

// meetAtPoint reports whether one hunk inserts where the other inserts,
// begins, or ends.
func meetAtPoint(a, c lineHunk) bool {
	return a.start == a.end && (a.start == c.start || a.start == c.end) ||
		c.start == c.end && (c.start == a.start || c.start == a.end)
}

// lineHunks diffs other against base by their longest common subsequence,
// after setting aside the lines they share at the start and the end, and puts
// each insertion as late as the base lines after it allow, so that two diffs
// inserting the same lines insert them at one place. Time and memory grow
// with the product of the lines left in each, so a section of thousands of
// lines both sides rewrite whole costs tens of megabytes.
func lineHunks(base, other []string) []lineHunk {
	p := 0
	for p < len(base) && p < len(other) && base[p] == other[p] {
		p++
	}
	s := 0
	for s < len(base)-p && s < len(other)-p && base[len(base)-1-s] == other[len(other)-1-s] {
		s++
	}
	a, b := base[p:len(base)-s], other[p:len(other)-s]
	n, m := len(a), len(b)
	lcs := make([]int, (n+1)*(m+1)) // lcs[i*(m+1)+j] is the LCS of a[i:] and b[j:]
	at := func(i, j int) int { return lcs[i*(m+1)+j] }
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i*(m+1)+j] = 1 + at(i+1, j+1)
			} else {
				lcs[i*(m+1)+j] = max(at(i+1, j), at(i, j+1))
			}
		}
	}
	var hunks []lineHunk
	var cur *lineHunk
	i, j := 0, 0
	for i < n || j < m {
		if i < n && j < m && a[i] == b[j] {
			if cur != nil {
				hunks = append(hunks, *cur)
				cur = nil
			}
			i, j = i+1, j+1
			continue
		}
		if cur == nil {
			cur = &lineHunk{start: p + i, end: p + i}
		}
		if j < m && (i == n || at(i, j+1) >= at(i+1, j)) {
			cur.lines = append(cur.lines, b[j])
			j++
		} else {
			i++
			cur.end = p + i
		}
	}
	if cur != nil {
		hunks = append(hunks, *cur)
	}
	for k := range hunks {
		h, limit := &hunks[k], len(base)
		if k+1 < len(hunks) {
			limit = hunks[k+1].start
		}
		for h.start == h.end && h.start < limit && h.lines[0] == base[h.start] {
			h.lines = append(h.lines[1:], base[h.start])
			h.start++
			h.end++
		}
	}
	return hunks
}
