package upgrade

import (
	"cmp"
	"slices"
	"strings"
)

// Line classes (ADR-0398 §3).
const (
	ClassTemplate        = "template"         // from the new template and not changed by the project
	ClassProject         = "project"          // added or changed for the project, and the result keeps it
	ClassProjectDropped  = "project-dropped"  // the project added or changed it, and the result no longer holds it
	ClassTemplateDropped = "template-dropped" // the new template has it, and the result no longer holds it
	ClassConflict        = "conflict"         // in a section both sides changed apart, and no one has settled it
)

// Thresholds that keep trivial lines, such as blank lines and braces, from
// counting as content both sides hold.
const (
	minMovedWords     = 3  // words a run must hold to count as moved
	minAnchorWords    = 2  // words a line both sides hold needs to split a section both changed
	maxMoveCandidates = 16 // places tried for each line that may have moved
)

// blankToken is the one token of a blank line, so that a blank line matches
// only a blank line, never words, when lines are matched however wrapped.
const blankToken = "\x00"

// Line is one line of a result, or one line a block says the result dropped.
type Line struct {
	Number int    `json:"number,omitempty"` // 1-based line in the result; 0 for a dropped line
	Text   string `json:"text"`
	Class  string `json:"class"`
	Moved  bool   `json:"moved,omitempty"` // a template line the project or the result holds at another place
	Block  int    `json:"block,omitempty"` // the block it belongs to, 1-based; 0 for none
}

// Block is a section that needs a decision: a conflict or a run of dropped lines.
type Block struct {
	ID       int      `json:"id"`
	Kind     string   `json:"kind"`  // conflict, project-dropped, or template-dropped
	After    int      `json:"after"` // the result line it stands after; 0 before the first
	Base     []string `json:"base"`
	Template []string `json:"template"`
	Project  []string `json:"project"`
}

// Provenance is a result's lines, each with its class, and its blocks.
type Provenance struct {
	Text   []byte  `json:"-"`      // the result
	Base   bool    `json:"base"`   // whether a base was given
	Lines  []Line  `json:"lines"`  // result lines in order, with each block's dropped lines placed where they were dropped
	Blocks []Block `json:"blocks"` // in the order they appear
}

// Counts returns the number of lines in each class.
func (p *Provenance) Counts() map[string]int {
	n := map[string]int{}
	for _, l := range p.Lines {
		n[l.Class]++
	}
	return n
}

// MergeFile layers the project's changes over the new template against the
// base, as ADR-0398 §2 says, and classes the result as Classify does.
//
// Lines are matched by content first: equal but for indentation, trailing
// whitespace, and line endings; equal by their words however wrapped; or held
// at another place, which marks them moved. With a base, a section only one
// side changed takes that side; a section both changed keeps what each side
// alone holds where the two hold some content in common, and is a conflict,
// with the template's text in the result, where the two hold different lines
// at one place. With no base, a run only one side holds is kept and only a run
// where the two hold different lines at one place is a conflict. The result
// ends with a newline when the template does, and takes its line endings.
func MergeFile(base []byte, hasBase bool, template, project []byte) *Provenance {
	pl := newLayerPlan(base, hasBase, template, project)
	return pl.classify(pl.compose())
}

// Classify classes each line of a result against the base, the new template,
// and the project, and lists what the result dropped (ADR-0398 §3).
//
// A result line the template holds is a template line, or a conflict line
// while its section is still open: the result holds the template's side of a
// section both sides changed apart whole and none of the project's own lines
// for it. Any other result line is a project line, whether the project holds
// it or a merger or a person wrote it, since anything the result holds that is
// not the template's was written for the project. A template line the result
// lacks is dropped unless the project had deleted it; a line the project added
// or changed that the result lacks is dropped; each run of dropped lines opens
// a block. Classify of the text MergeFile gives returns what MergeFile does.
func Classify(base []byte, hasBase bool, template, project, result []byte) *Provenance {
	return newLayerPlan(base, hasBase, template, project).classify(result)
}

// textLines is one version of a file, split into lines with what they are
// compared by.
type textLines struct {
	raw  []string   // the lines, without their newline
	toks [][]string // each line's tokens
	keys []int      // each line's interned key: equal keys are equal lines
}

// splitLines splits a file into lines; a final newline ends the last line.
func splitLines(b []byte) []string {
	if len(b) == 0 {
		return nil
	}
	return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
}

// lineTokens returns what a line is compared by: a blank line and a table row
// are one token each, so they match only a blank line or the same row; any
// other line gives its words.
func lineTokens(line string) []string {
	f := strings.Fields(line)
	switch {
	case len(f) == 0:
		return []string{blankToken}
	case strings.HasPrefix(f[0], "|"):
		return []string{blankToken + rowKey(line)}
	}
	return f
}

// rowKey returns a table row with each cell's spacing set aside.
func rowKey(line string) string {
	cells := strings.Split(strings.TrimSpace(line), "|")
	for i, c := range cells {
		cells[i] = strings.Join(strings.Fields(c), " ")
	}
	return strings.Join(cells, "|")
}

// trimCR returns a line without the carriage return of a CRLF line ending.
func trimCR(line string) string { return strings.TrimSuffix(line, "\r") }

// blank reports whether line i holds no words.
func (tx *textLines) blank(i int) bool { return tx.toks[i][0] == blankToken }

// words counts the words in lines i0 to i1.
func (tx *textLines) words(i0, i1 int) int {
	n := 0
	for _, l := range tx.raw[i0:i1] {
		n += len(strings.Fields(l))
	}
	return n
}

// matchRun says lines a[a0:a1] hold what lines b[b0:b1] hold; moved when
// the run stands out of order.
type matchRun struct {
	a0, a1, b0, b1 int
	moved          bool
}

// lineMatch pairs the lines of two versions: runs in order, then moved runs.
type lineMatch struct {
	runs     []matchRun
	aOf, bOf []int // the run holding each line of a and of b, -1 for none
}

// filled returns n indexes set to -1.
func filled(n int) []int {
	s := make([]int, n)
	for i := range s {
		s[i] = -1
	}
	return s
}

// align matches the lines of a and b by content: a longest common
// subsequence of equal lines, then runs equal by their words however wrapped
// between those, then, with moves, runs held at different places.
func align(a, b *textLines, moves bool) *lineMatch {
	m := &lineMatch{aOf: filled(len(a.raw)), bOf: filled(len(b.raw))}
	i, j := 0, 0
	for _, pr := range commonLines(a.keys, b.keys) {
		m.rewrap(a, b, i, pr[0], j, pr[1])
		m.add(matchRun{pr[0], pr[0] + 1, pr[1], pr[1] + 1, false})
		i, j = pr[0]+1, pr[1]+1
	}
	m.rewrap(a, b, i, len(a.raw), j, len(b.raw))
	if moves {
		m.findMoves(a, b)
	}
	return m
}

// add records a run.
func (m *lineMatch) add(r matchRun) {
	for i := r.a0; i < r.a1; i++ {
		m.aOf[i] = len(m.runs)
	}
	for j := r.b0; j < r.b1; j++ {
		m.bOf[j] = len(m.runs)
	}
	m.runs = append(m.runs, r)
}

// inOrder returns the runs in order, without the moved ones.
func (m *lineMatch) inOrder() []matchRun {
	var out []matchRun
	for _, r := range m.runs {
		if !r.moved {
			out = append(out, r)
		}
	}
	return out
}

// rewrap matches runs at the start and then at the end of a[i0:i1] and
// b[j0:j1] whose words are the same however the lines wrap them.
func (m *lineMatch) rewrap(a, b *textLines, i0, i1, j0, j1 int) {
	for i0 < i1 && j0 < j1 {
		n, k, ok := wrapRun(a.toks[i0:i1], b.toks[j0:j1], false)
		if !ok {
			break
		}
		m.add(matchRun{i0, i0 + n, j0, j0 + k, false})
		i0, j0 = i0+n, j0+k
	}
	var tail []matchRun
	for i0 < i1 && j0 < j1 {
		n, k, ok := wrapRun(a.toks[i0:i1], b.toks[j0:j1], true)
		if !ok {
			break
		}
		tail = append(tail, matchRun{i1 - n, i1, j1 - k, j1, false})
		i1, j1 = i1-n, j1-k
	}
	for _, r := range slices.Backward(tail) {
		m.add(r)
	}
}

// wrapRun finds the fewest lines from the start of a and of b, or from their
// end when back, whose tokens are the same, and how many of each it took.
func wrapRun(a, b [][]string, back bool) (int, int, bool) {
	line := func(ls [][]string, k int) []string {
		if !back {
			return ls[k]
		}
		r := slices.Clone(ls[len(ls)-1-k])
		slices.Reverse(r)
		return r
	}
	pa, pb := line(a, 0), line(b, 0)
	n, k := 1, 1
	for {
		c := min(len(pa), len(pb))
		if !slices.Equal(pa[:c], pb[:c]) {
			return 0, 0, false
		}
		pa, pb = pa[c:], pb[c:]
		switch {
		case len(pa) == 0 && len(pb) == 0:
			return n, k, true
		case len(pa) == 0 && n < len(a):
			pa, n = line(a, n), n+1
		case len(pb) == 0 && k < len(b):
			pb, k = line(b, k), k+1
		default:
			return 0, 0, false
		}
	}
}

// findMoves matches runs that the in-order match left apart, equal line by
// line or by their words however wrapped, each holding at least
// minMovedWords words.
func (m *lineMatch) findMoves(a, b *textLines) {
	m.findEqualMoves(a, b)
	m.findWrappedMoves(a, b)
}

// findWrappedMoves matches unmatched runs whose words are the same however
// the lines wrap them.
func (m *lineMatch) findWrappedMoves(a, b *textLines) {
	free := map[string][]int{}
	for j := range b.raw {
		if m.bOf[j] < 0 && !b.blank(j) {
			free[b.toks[j][0]] = append(free[b.toks[j][0]], j)
		}
	}
	for i := 0; i < len(a.raw); i++ {
		if m.aOf[i] >= 0 || a.blank(i) {
			continue
		}
		tried := 0
		for _, j := range free[a.toks[i][0]] {
			if m.bOf[j] >= 0 {
				continue
			}
			if tried == maxMoveCandidates {
				break
			}
			tried++
			n, k, ok := wrapRun(a.toks[i:freeEnd(m.aOf, i)], b.toks[j:freeEnd(m.bOf, j)], false)
			if ok && a.words(i, i+n) >= minMovedWords {
				m.add(matchRun{i, i + n, j, j + k, true})
				i += n - 1
				break
			}
		}
	}
}

// freeEnd returns where the run of unmatched lines from i ends.
func freeEnd(of []int, i int) int {
	for i < len(of) && of[i] < 0 {
		i++
	}
	return i
}

// findEqualMoves matches unmatched runs that are equal line by line.
func (m *lineMatch) findEqualMoves(a, b *textLines) {
	free := map[int][]int{}
	for j, k := range b.keys {
		if m.bOf[j] < 0 && !b.blank(j) {
			free[k] = append(free[k], j)
		}
	}
	for i := 0; i < len(a.keys); i++ {
		if m.aOf[i] >= 0 || a.blank(i) {
			continue
		}
		at, n, tried := -1, 0, 0
		for _, j := range free[a.keys[i]] {
			if m.bOf[j] >= 0 {
				continue
			}
			if tried == maxMoveCandidates {
				break
			}
			tried++
			if l := m.freeRun(a, b, i, j); l > n {
				at, n = j, l
			}
		}
		if at < 0 || a.words(i, i+n) < minMovedWords {
			continue
		}
		m.add(matchRun{i, i + n, at, at + n, true})
		i += n - 1
	}
}

// freeRun returns how many unmatched equal lines run from a[i] and b[j],
// without blank lines at its end.
func (m *lineMatch) freeRun(a, b *textLines, i, j int) int {
	n := 0
	for i+n < len(a.keys) && j+n < len(b.keys) && m.aOf[i+n] < 0 && m.bOf[j+n] < 0 && a.keys[i+n] == b.keys[j+n] {
		n++
	}
	for n > 0 && a.blank(i+n-1) {
		n--
	}
	return n
}

// commonLines returns the index pairs of a longest common subsequence of a
// and b, in order, by Myers' linear-space algorithm: O((N+M)·D) time.
func commonLines(a, b []int) [][2]int {
	var out [][2]int
	lcsInto(&out, a, b, 0, 0)
	return out
}

// lcsInto appends the common subsequence of a and b, offset by ao and bo.
func lcsInto(out *[][2]int, a, b []int, ao, bo int) {
	pre := 0
	for pre < len(a) && pre < len(b) && a[pre] == b[pre] {
		*out = append(*out, [2]int{ao + pre, bo + pre})
		pre++
	}
	a, b, ao, bo = a[pre:], b[pre:], ao+pre, bo+pre
	suf := 0
	for suf < len(a) && suf < len(b) && a[len(a)-1-suf] == b[len(b)-1-suf] {
		suf++
	}
	a, b = a[:len(a)-suf], b[:len(b)-suf]
	if len(a) > 0 && len(b) > 0 {
		if x, y, ok := middleSnake(a, b); ok {
			lcsInto(out, a[:x], b[:y], ao, bo)
			lcsInto(out, a[x:], b[y:], ao+x, bo+y)
		}
	}
	for k := range suf {
		*out = append(*out, [2]int{ao + len(a) + k, bo + len(b) + k})
	}
}

// middleSnake returns where a shortest edit script of a and b crosses its
// middle, searching from both ends at once; false when a and b share nothing.
func middleSnake(a, b []int) (int, int, bool) {
	n, m := len(a), len(b)
	maxD := (n + m + 1) / 2
	off, size := maxD, 2*maxD+2
	v1, v2 := filled(size), filled(size)
	v1[off+1], v2[off+1] = 0, 0
	delta := n - m
	front := delta%2 != 0
	split := func(x, y int) (int, int, bool) {
		if (x == 0 && y == 0) || (x == n && y == m) {
			return 0, 0, false
		}
		return x, y, true
	}
	k1s, k1e, k2s, k2e := 0, 0, 0, 0
	for d := range maxD {
		for k := -d + k1s; k <= d-k1e; k += 2 {
			i := off + k
			x := v1[i-1] + 1
			if k == -d || (k != d && v1[i-1] < v1[i+1]) {
				x = v1[i+1]
			}
			y := x - k
			for x < n && y < m && a[x] == b[y] {
				x, y = x+1, y+1
			}
			v1[i] = x
			switch {
			case x > n:
				k1e += 2
			case y > m:
				k1s += 2
			case front:
				if j := off + delta - k; j >= 0 && j < size && v2[j] != -1 && x >= n-v2[j] {
					return split(x, y)
				}
			}
		}
		for k := -d + k2s; k <= d-k2e; k += 2 {
			i := off + k
			x := v2[i-1] + 1
			if k == -d || (k != d && v2[i-1] < v2[i+1]) {
				x = v2[i+1]
			}
			y := x - k
			for x < n && y < m && a[n-x-1] == b[m-y-1] {
				x, y = x+1, y+1
			}
			v2[i] = x
			switch {
			case x > n:
				k2e += 2
			case y > m:
				k2s += 2
			case !front:
				if j := off + delta - k; j >= 0 && j < size && v1[j] != -1 && v1[j] >= n-x {
					return split(v1[j], off+v1[j]-j)
				}
			}
		}
	}
	return 0, 0, false
}

// What becomes of a line of the template or the project in the merge.
const (
	stateKeep     = iota // the result holds it
	stateDrop            // the other side's change removes it, with no block
	stateHeld            // a project line the template holds too: the result shows the template's
	stateConflict        // in a section both sides changed apart
)

// clash is a section both sides changed apart: the template's lines stay in
// the result and the section opens a conflict block.
type clash struct {
	base []string
	t, p []int // its template lines and project lines, without moved ones
	at   int   // the template line it starts at
}

// layerPlan is how the project's changes layer over the new template.
type layerPlan struct {
	keys           map[string]int
	b, t, p        *textLines
	hasBase        bool
	bt, bp, tp     *lineMatch // base with template, base with project, template with project
	tState, pState []int
	tClash, pClash []int // the clash each line is in, -1 for none
	clashes        []clash
	crlf, final    bool // the result's line endings and whether it ends with one
}

// newLayerPlan matches the three versions and decides each line's state.
func newLayerPlan(base []byte, hasBase bool, template, project []byte) *layerPlan {
	pl := &layerPlan{keys: map[string]int{}, hasBase: hasBase}
	pl.t, pl.p = pl.text(template), pl.text(project)
	pl.b = pl.text(nil)
	if hasBase {
		pl.b = pl.text(base)
		pl.bt, pl.bp = align(pl.b, pl.t, false), align(pl.b, pl.p, false)
	}
	pl.tp = align(pl.t, pl.p, true)
	pl.endings(template, project)
	pl.lineStates()
	if !hasBase {
		pl.settleWithoutBase()
		return pl
	}
	for _, s := range pl.sections() {
		if s.tChanged && s.pChanged {
			pl.settleSection(s)
		}
	}
	return pl
}

// text splits a version into lines and interns their keys.
func (pl *layerPlan) text(b []byte) *textLines {
	raw := splitLines(b)
	tx := &textLines{raw: raw, toks: make([][]string, len(raw)), keys: make([]int, len(raw))}
	for i, l := range raw {
		tx.toks[i] = lineTokens(l)
		k := strings.Join(tx.toks[i], " ")
		id, ok := pl.keys[k]
		if !ok {
			id = len(pl.keys)
			pl.keys[k] = id
		}
		tx.keys[i] = id
	}
	return tx
}

// endings takes the result's line endings and final newline from the
// template, or from the project when the template is empty.
func (pl *layerPlan) endings(template, project []byte) {
	from, lines := template, pl.t.raw
	if len(lines) == 0 {
		from, lines = project, pl.p.raw
	}
	pl.final = len(from) > 0 && from[len(from)-1] == '\n'
	pl.crlf = len(lines) > 0 && strings.HasSuffix(lines[0], "\r")
}

// inBaseT reports whether template line t is a base line.
func (pl *layerPlan) inBaseT(t int) bool { return pl.hasBase && pl.bt.bOf[t] >= 0 }

// inBaseP reports whether project line p is a base line.
func (pl *layerPlan) inBaseP(p int) bool { return pl.hasBase && pl.bp.bOf[p] >= 0 }

// movedT reports whether the project holds template line t at another place.
func (pl *layerPlan) movedT(t int) bool { s := pl.tp.aOf[t]; return s >= 0 && pl.tp.runs[s].moved }

// movedP reports whether the template holds project line p at another place.
func (pl *layerPlan) movedP(p int) bool { s := pl.tp.bOf[p]; return s >= 0 && pl.tp.runs[s].moved }

// lineStates gives each line its state outside conflicts: a line both hold is
// the template's; a line one side added is kept; a base line one side holds
// was removed by the other side, whose change wins.
func (pl *layerPlan) lineStates() {
	pl.tState, pl.tClash = make([]int, len(pl.t.raw)), filled(len(pl.t.raw))
	pl.pState, pl.pClash = make([]int, len(pl.p.raw)), filled(len(pl.p.raw))
	for t := range pl.t.raw {
		if pl.tp.aOf[t] < 0 && pl.inBaseT(t) {
			pl.tState[t] = stateDrop
		}
	}
	for p := range pl.p.raw {
		switch {
		case pl.tp.bOf[p] >= 0:
			pl.pState[p] = stateHeld
		case pl.inBaseP(p):
			pl.pState[p] = stateDrop
		}
	}
	if !pl.hasBase {
		pl.dropBlankRuns()
	}
}

// dropBlankRuns drops each run only the project holds that is blank lines
// alone, such as the blank line left where a paragraph moved away: with no
// base it carries no content to keep.
func (pl *layerPlan) dropBlankRuns() {
	for p := 0; p < len(pl.p.raw); {
		end := freeEnd(pl.tp.bOf, p)
		if end == p {
			p++
			continue
		}
		if !solid(pl.p, p, end) {
			for k := p; k < end; k++ {
				pl.pState[k] = stateDrop
			}
		}
		p = end
	}
}

// solid reports whether lines i0 to i1 hold a line that is not blank.
func solid(tx *textLines, i0, i1 int) bool {
	for i := i0; i < i1; i++ {
		if !tx.blank(i) {
			return true
		}
	}
	return false
}

// residue counts the lines that are not blank of t0..t1 the project does not
// hold and of p0..p1 the template does not hold.
func (pl *layerPlan) residue(t0, t1, p0, p1 int) (int, int) {
	tr, pr := 0, 0
	for t := t0; t < t1; t++ {
		if pl.tp.aOf[t] < 0 && !pl.t.blank(t) {
			tr++
		}
	}
	for p := p0; p < p1; p++ {
		if pl.tp.bOf[p] < 0 && !pl.p.blank(p) {
			pr++
		}
	}
	return tr, pr
}

// addClash makes a conflict of template lines t0..t1 and project lines
// p0..p1, leaving out the lines held at another place.
func (pl *layerPlan) addClash(base []string, t0, t1, p0, p1 int) {
	id := len(pl.clashes)
	c := clash{base: base, at: t0}
	for t := t0; t < t1; t++ {
		if !pl.movedT(t) {
			c.t = append(c.t, t)
			pl.tState[t], pl.tClash[t] = stateConflict, id
		}
	}
	for p := p0; p < p1; p++ {
		if !pl.movedP(p) {
			c.p = append(c.p, p)
			pl.pState[p], pl.pClash[p] = stateConflict, id
		}
	}
	pl.clashes = append(pl.clashes, c)
}

// settleWithoutBase makes a conflict of each place where the template and the
// project hold different lines; a run only one side holds stays kept.
func (pl *layerPlan) settleWithoutBase() {
	t, p := 0, 0
	for _, r := range append(pl.tp.inOrder(), matchRun{len(pl.t.raw), len(pl.t.raw), len(pl.p.raw), len(pl.p.raw), false}) {
		if tr, pr := pl.residue(t, r.a0, p, r.b0); tr > 0 && pr > 0 {
			pl.addClash(nil, t, r.a0, p, r.b0)
		}
		t, p = r.a1, r.b1
	}
}

// section is a run of base lines, b0..b1, that one side or both changed, with
// each side's lines for it.
type section struct {
	b0, b1, t0, t1, p0, p1 int
	tChanged, pChanged     bool
}

// edit is a run of base lines, s..e, that one side replaced with x0..x1.
type edit struct {
	s, e, x0, x1 int
	template     bool
}

// edits returns where a side differs from the base.
func edits(m *lineMatch, nBase, nSide int, template bool) []edit {
	var out []edit
	i, j := 0, 0
	for _, r := range append(m.inOrder(), matchRun{nBase, nBase, nSide, nSide, false}) {
		if r.a0 > i || r.b0 > j {
			out = append(out, edit{i, r.a0, j, r.b0, template})
		}
		i, j = r.a1, r.b1
	}
	return out
}

// starts returns, for each base position, the side's line where it starts;
// -1 inside a run matched many lines to many or inside an edit.
func starts(m *lineMatch, es []edit, nBase int) []int {
	lo := filled(nBase + 1)
	for _, r := range m.inOrder() {
		lo[r.a0] = r.b0
	}
	for _, e := range es {
		lo[e.s] = e.x0
	}
	if lo[nBase] < 0 {
		lo[nBase] = len(m.bOf)
	}
	return lo
}

// sections groups the two sides' edits into sections as git merge-file does:
// edits whose base lines overlap, or that start at one place, are one section.
func (pl *layerPlan) sections() []section {
	nb := len(pl.b.raw)
	te, pe := edits(pl.bt, nb, len(pl.t.raw), true), edits(pl.bp, nb, len(pl.p.raw), false)
	tlo, plo := starts(pl.bt, te, nb), starts(pl.bp, pe, nb)
	split := func(x int) bool { return tlo[x] >= 0 && plo[x] >= 0 }
	all := slices.Concat(te, pe)
	slices.SortStableFunc(all, func(x, y edit) int { return cmp.Or(x.s-y.s, x.e-y.e) })
	var out []section
	for k := 0; k < len(all); {
		s := section{b0: all[k].s, b1: all[k].e}
		for ; k < len(all) && (all[k].s < s.b1 || all[k].s == s.b0); k++ {
			s.b1 = max(s.b1, all[k].e)
			s.tChanged = s.tChanged || all[k].template
			s.pChanged = s.pChanged || !all[k].template
			for s.b1 < nb && !split(s.b1) {
				s.b1++
			}
		}
		for s.b0 > 0 && !split(s.b0) {
			s.b0--
		}
		if n := len(out); n > 0 && out[n-1].b1 > s.b0 {
			out[n-1].b1 = max(out[n-1].b1, s.b1)
			out[n-1].tChanged = out[n-1].tChanged || s.tChanged
			out[n-1].pChanged = out[n-1].pChanged || s.pChanged
			continue
		}
		out = append(out, s)
	}
	for i := range out {
		out[i].t0, out[i].t1 = tlo[out[i].b0], tlo[out[i].b1]
		out[i].p0, out[i].p1 = plo[out[i].b0], plo[out[i].b1]
	}
	return out
}

// anchors returns the in-order runs both sides hold inside a section that
// hold a line of at least minAnchorWords words.
func (pl *layerPlan) anchors(s section) []matchRun {
	var out []matchRun
	for _, r := range pl.tp.inOrder() {
		if r.a0 < s.t0 || r.a1 > s.t1 || r.b0 < s.p0 || r.b1 > s.p1 {
			continue
		}
		for t := r.a0; t < r.a1; t++ {
			if len(strings.Fields(pl.t.raw[t])) >= minAnchorWords {
				out = append(out, r)
				break
			}
		}
	}
	return out
}

// settleSection decides a section both sides changed. Content both hold is
// the template's. Split at the content both hold, each place where both hold
// lines of their own is a conflict and each place only one side does keeps
// that side's lines. With no such content, the section is one conflict unless
// one side holds nothing the other does not.
func (pl *layerPlan) settleSection(s section) {
	tr, pr := pl.residue(s.t0, s.t1, s.p0, s.p1)
	if tr == 0 && pr == 0 {
		return
	}
	base := pl.b.raw[s.b0:s.b1]
	anchors := pl.anchors(s)
	if len(anchors) == 0 {
		if (tr == 0 && solid(pl.t, s.t0, s.t1)) || (pr == 0 && solid(pl.p, s.p0, s.p1)) {
			return
		}
		pl.addClash(base, s.t0, s.t1, s.p0, s.p1)
		return
	}
	t, p := s.t0, s.p0
	for _, r := range append(anchors, matchRun{s.t1, s.t1, s.p1, s.p1, false}) {
		if tr, pr := pl.residue(t, r.a0, p, r.b0); tr > 0 && pr > 0 {
			pl.addClash(base, t, r.a0, p, r.b0)
		}
		t, p = r.a1, r.b1
	}
}

// compose writes the merge's result: the template's lines the merge keeps,
// with the project's kept lines at their places.
func (pl *layerPlan) compose() []byte {
	var out []string
	emitT := func(t0, t1 int) {
		for t := t0; t < t1; t++ {
			if pl.tState[t] != stateDrop {
				out = append(out, pl.t.raw[t])
			}
		}
	}
	emitP := func(p0, p1 int) {
		for p := p0; p < p1; p++ {
			if pl.pState[p] == stateKeep {
				out = append(out, pl.p.raw[p])
			}
		}
	}
	t, p := 0, 0
	for _, r := range append(pl.tp.inOrder(), matchRun{len(pl.t.raw), len(pl.t.raw), len(pl.p.raw), len(pl.p.raw), false}) {
		emitT(t, r.a0)
		emitP(p, r.b0)
		if pl.projectForm(r) {
			out = append(out, pl.p.raw[r.b0:r.b1]...)
		} else {
			emitT(r.a0, r.a1)
		}
		t, p = r.a1, r.b1
	}
	return pl.join(out)
}

// projectForm reports whether a run both hold takes the project's text: the
// template left the base's text as it was and the project reformatted it, as
// a merge takes the one side that changed.
func (pl *layerPlan) projectForm(r matchRun) bool {
	if !pl.hasBase || r.a0 == r.a1 || slices.Equal(pl.t.raw[r.a0:r.a1], pl.p.raw[r.b0:r.b1]) {
		return false
	}
	for t := r.a0; t < r.a1; t++ {
		s := pl.bt.bOf[t]
		if pl.tState[t] != stateKeep || s < 0 {
			return false
		}
		b := pl.bt.runs[s]
		if b.a1-b.a0 != 1 || b.b1-b.b0 != 1 || pl.b.raw[b.a0] != pl.t.raw[t] {
			return false
		}
	}
	return true
}

// join writes lines with the result's line endings.
func (pl *layerPlan) join(lines []string) []byte {
	if len(lines) == 0 {
		return nil
	}
	eol := "\n"
	if pl.crlf {
		eol = "\r\n"
	}
	var sb strings.Builder
	for i, l := range lines {
		if i > 0 {
			sb.WriteString(eol)
		}
		sb.WriteString(trimCR(l))
	}
	if pl.final {
		sb.WriteString(eol)
	}
	return []byte(sb.String())
}

// classing is one result matched against the template and the project.
type classing struct {
	pl         *layerPlan
	r          *textLines
	rt, rp     *lineMatch // result with template, result with project
	tBy, pBy   []int      // the result line holding each template and project line, -1 for none
	tBefore    []int      // the result line holding the nearest template line before each, -1 for none
	open       []bool     // whether each clash is still open
	prov       *Provenance
	runClass   string // the class of the run of dropped lines being written, "" for none
	clashBlock map[int]int
	seen       map[[3]int]bool // block, kind of context, index: context already in a block
}

// classify classes each line of a result and lists what it dropped.
func (pl *layerPlan) classify(result []byte) *Provenance {
	r := pl.text(result)
	c := &classing{pl: pl, r: r, rt: align(r, pl.t, true), rp: align(r, pl.p, true), clashBlock: map[int]int{}, seen: map[[3]int]bool{}}
	c.tBy = heldBy(c.rt, len(pl.t.raw))
	c.pBy = c.projectHeldBy()
	c.tBefore = make([]int, len(pl.t.raw)+1)
	last := -1
	for t, by := range c.tBy {
		c.tBefore[t] = last
		if by >= 0 {
			last = by
		}
	}
	c.tBefore[len(pl.t.raw)] = last
	c.open = c.openClashes()
	c.prov = &Provenance{Text: result, Base: pl.hasBase, Lines: []Line{}, Blocks: []Block{}}
	c.assemble()
	return c.prov
}

// heldBy returns, for each line of a match's second version, the line of the
// first that holds it, -1 for none.
func heldBy(m *lineMatch, n int) []int {
	by := filled(n)
	for _, r := range m.runs {
		for k := r.b0; k < r.b1; k++ {
			by[k] = r.a0 + min(k-r.b0, r.a1-r.a0-1)
		}
	}
	return by
}

// projectHeldBy returns the result line holding each project line, itself or
// through the template line that holds it.
func (c *classing) projectHeldBy() []int {
	by := heldBy(c.rp, len(c.pl.p.raw))
	for p := range by {
		s := c.pl.tp.bOf[p]
		if by[p] >= 0 || s < 0 {
			continue
		}
		r := c.pl.tp.runs[s]
		for t := r.a0; t < r.a1 && by[p] < 0; t++ {
			by[p] = c.tBy[t]
		}
	}
	return by
}

// openClashes reports, for each clash, whether the result still holds its
// template side whole and none of the project's own lines for it.
func (c *classing) openClashes() []bool {
	open := make([]bool, len(c.pl.clashes))
	for i, cl := range c.pl.clashes {
		open[i] = !slices.ContainsFunc(cl.t, func(t int) bool { return c.tBy[t] < 0 }) && !slices.ContainsFunc(cl.p, c.takenAlone)
	}
	return open
}

// takenAlone reports whether the result holds project line p, one the
// template does not hold, in a line the template does not hold either.
func (c *classing) takenAlone(p int) bool {
	s := c.rp.bOf[p]
	if c.pl.tp.bOf[p] >= 0 || s < 0 {
		return false
	}
	r := c.rp.runs[s]
	for i := r.a0; i < r.a1; i++ {
		if c.rt.aOf[i] < 0 {
			return true
		}
	}
	return false
}

// projectDropped reports whether project line p is one the project added or
// changed that the result no longer holds, outside an open conflict.
func (c *classing) projectDropped(p int) bool {
	if c.pBy[p] >= 0 || c.pl.tp.bOf[p] >= 0 || c.pl.pState[p] == stateDrop || c.pl.inBaseP(p) {
		return false
	}
	cl := c.pl.pClash[p]
	return cl < 0 || !c.open[cl]
}

// Kinds of entry placed among the result's lines, in the order they stand
// after one result line.
const (
	entryTemplate = iota // a dropped template line
	entryClash           // an open clash with no template lines
	entryProject         // a dropped project line
)

// entry is something placed among the result's lines: a dropped line or an
// open clash the result holds no line of.
type entry struct {
	after, kind, idx int // the result line it follows, -1 for none
}

// entries returns the dropped lines and the clashes with no template lines,
// each after the result line that holds the nearest line before it.
func (c *classing) entries() []entry {
	var out []entry
	for t, by := range c.tBy {
		if by < 0 && c.pl.tState[t] != stateDrop {
			out = append(out, entry{c.tBefore[t], entryTemplate, t})
		}
	}
	for i, cl := range c.pl.clashes {
		if c.open[i] && len(cl.t) == 0 {
			out = append(out, entry{c.tBefore[cl.at], entryClash, i})
		}
	}
	last := -1
	for p, by := range c.pBy {
		if by >= 0 {
			last = by
		} else if c.projectDropped(p) {
			out = append(out, entry{last, entryProject, p})
		}
	}
	slices.SortStableFunc(out, func(x, y entry) int { return cmp.Or(x.after-y.after, x.kind-y.kind, x.idx-y.idx) })
	return out
}

// assemble writes the result's lines with the entries among them.
func (c *classing) assemble() {
	es := c.entries()
	k := 0
	place := func(after int) {
		for ; k < len(es) && es[k].after == after; k++ {
			c.placeEntry(es[k])
		}
	}
	place(-1)
	for i := range c.r.raw {
		c.resultLine(i)
		place(i)
	}
}

// resultLine classes result line i and adds it.
func (c *classing) resultLine(i int) {
	c.runClass = ""
	ln := Line{Number: i + 1, Text: trimCR(c.r.raw[i]), Class: ClassProject}
	if s := c.rt.aOf[i]; s >= 0 {
		r := c.rt.runs[s]
		ln.Class, ln.Moved = ClassTemplate, r.moved
		for t := r.b0; t < r.b1; t++ {
			if cl := c.pl.tClash[t]; cl >= 0 && c.open[cl] {
				ln.Class, ln.Moved, ln.Block = ClassConflict, false, c.clashBlockID(cl, i)
				break
			}
			ln.Moved = ln.Moved || c.pl.movedT(t)
		}
	}
	c.prov.Lines = append(c.prov.Lines, ln)
}

// placeEntry adds a dropped line to its block, or opens a clash's block.
func (c *classing) placeEntry(e entry) {
	switch e.kind {
	case entryClash:
		c.runClass = ""
		c.clashBlockID(e.idx, e.after+1)
	case entryTemplate:
		id := c.dropBlock(ClassTemplateDropped, e.after+1)
		text := trimCR(c.pl.t.raw[e.idx])
		c.block(id).Template = append(c.block(id).Template, text)
		c.templateContext(id, e.idx)
		c.prov.Lines = append(c.prov.Lines, Line{Text: text, Class: ClassTemplateDropped, Block: id})
	case entryProject:
		id := c.dropBlock(ClassProjectDropped, e.after+1)
		text := trimCR(c.pl.p.raw[e.idx])
		c.block(id).Project = append(c.block(id).Project, text)
		c.projectContext(id, e.idx)
		c.prov.Lines = append(c.prov.Lines, Line{Text: text, Class: ClassProjectDropped, Block: id})
	}
}

// block returns the block with an id.
func (c *classing) block(id int) *Block { return &c.prov.Blocks[id-1] }

// newBlock opens a block after a result line and returns its id.
func (c *classing) newBlock(kind string, after int) int {
	c.prov.Blocks = append(c.prov.Blocks, Block{ID: len(c.prov.Blocks) + 1, Kind: kind, After: after, Base: []string{}, Template: []string{}, Project: []string{}})
	return len(c.prov.Blocks)
}

// clashBlockID returns the block of an open clash, opening it after a result
// line the first time.
func (c *classing) clashBlockID(cl, after int) int {
	if id, ok := c.clashBlock[cl]; ok {
		return id
	}
	id := c.newBlock(ClassConflict, after)
	c.clashBlock[cl] = id
	b := c.block(id)
	b.Base = append(b.Base, trimAll(c.pl.clashes[cl].base)...)
	b.Template = append(b.Template, c.texts(c.pl.t, c.pl.clashes[cl].t)...)
	b.Project = append(b.Project, c.texts(c.pl.p, c.pl.clashes[cl].p)...)
	return id
}

// dropBlock returns the block of the run of dropped lines a line of a class
// continues, or opens one after a result line.
func (c *classing) dropBlock(class string, after int) int {
	if c.runClass != class {
		c.runClass = class
		c.newBlock(class, after)
	}
	return len(c.prov.Blocks)
}

// Kinds of context a dropped block gathers, so each is added once.
const (
	contextClash = iota
	contextBase
	contextOther
)

// templateContext adds to a template-dropped block the base and project text
// the dropped template line stands for.
func (c *classing) templateContext(id, t int) {
	b := c.block(id)
	if cl := c.pl.tClash[t]; cl >= 0 {
		if c.once(id, contextClash, cl) {
			b.Base = append(b.Base, trimAll(c.pl.clashes[cl].base)...)
			b.Project = append(b.Project, c.texts(c.pl.p, c.pl.clashes[cl].p)...)
		}
		return
	}
	if c.pl.hasBase {
		if s := c.pl.bt.bOf[t]; s >= 0 && c.once(id, contextBase, s) {
			r := c.pl.bt.runs[s]
			b.Base = append(b.Base, trimAll(c.pl.b.raw[r.a0:r.a1])...)
		}
	}
	if s := c.pl.tp.aOf[t]; s >= 0 && c.once(id, contextOther, s) {
		r := c.pl.tp.runs[s]
		b.Project = append(b.Project, trimAll(c.pl.p.raw[r.b0:r.b1])...)
	}
}

// projectContext adds to a project-dropped block the base and template text
// of the conflict the dropped project line was in.
func (c *classing) projectContext(id, p int) {
	cl := c.pl.pClash[p]
	if cl < 0 || !c.once(id, contextClash, cl) {
		return
	}
	b := c.block(id)
	b.Base = append(b.Base, trimAll(c.pl.clashes[cl].base)...)
	b.Template = append(b.Template, c.texts(c.pl.t, c.pl.clashes[cl].t)...)
}

// once reports whether a block has not had a piece of context yet, and
// records that it has.
func (c *classing) once(id, kind, idx int) bool {
	key := [3]int{id, kind, idx}
	if c.seen[key] {
		return false
	}
	c.seen[key] = true
	return true
}

// texts returns the text of some lines of a version.
func (c *classing) texts(tx *textLines, idx []int) []string {
	out := make([]string, 0, len(idx))
	for _, i := range idx {
		out = append(out, trimCR(tx.raw[i]))
	}
	return out
}

// trimAll returns lines without carriage returns.
func trimAll(lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = trimCR(l)
	}
	return out
}
