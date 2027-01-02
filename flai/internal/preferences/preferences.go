// Package preferences reads and writes the record of the operator's standing
// preferences (ADR-0433 §9): the numbered rules the delegate decides by, one
// markdown document in the system folder of the project's design folder.
//
// An entry is a heading that is its number alone, such as "### P-01", and one
// list item for each field. The number alone gives an entry a link that stays
// the same whatever its rule says. A struck entry stands below the heading
// "## Struck" with who struck it, when, and why; it keeps its number, no later
// entry takes that number, and it no longer applies.
//
// The package imports neither the threads package nor the check, since both
// import it: whoever calls it says which threads exist.
package preferences

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/atomicfile"
	"github.com/bytepunx/system-flow/flai/internal/filelock"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/secretshape"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// File is the record's name in the design folder's system folder.
const File = "operator-preferences.md"

// The two kinds of entry: what the operator said, and what the delegate
// worked out from an answer of theirs.
const (
	Stated   = "stated"
	Inferred = "inferred"
)

// The fields of an entry, as its list items name them. The last three are a
// struck entry's alone.
const (
	FieldRule     = "Rule"
	FieldApplies  = "Applies"
	FieldThreads  = "Threads"
	FieldKind     = "Kind"
	FieldSince    = "Since"
	FieldStruckBy = "Struck by"
	FieldStruckOn = "Struck on"
	FieldReason   = "Reason"
)

var (
	entryFields  = []string{FieldRule, FieldApplies, FieldThreads, FieldKind, FieldSince}
	struckFields = []string{FieldStruckBy, FieldStruckOn, FieldReason}
)

// The headings of the record's two parts.
const (
	headingEntries = "Entries"
	headingStruck  = "Struck"
)

// NoReason is what a struck entry says when whoever struck it gave no reason.
const NoReason = "none given"

// lockWait is how long a write waits for another writer of the record.
const lockWait = 10 * time.Second

// Path is the record's path, relative to the project root, slash separated.
func Path(m manifest.Manifest) string {
	return path.Join(m.Layout["design"], "system", File)
}

// Entry is one preference. By, On, and Reason are a struck entry's.
type Entry struct {
	ID      string   `json:"id"`
	Rule    string   `json:"rule"`
	Applies string   `json:"applies"`
	Threads []string `json:"threads"`
	Kind    string   `json:"kind"`
	Since   string   `json:"since"`
	Struck  bool     `json:"struck"`
	By      string   `json:"struck_by,omitempty"`
	On      string   `json:"struck_on,omitempty"`
	Reason  string   `json:"reason,omitempty"`
	Line    int      `json:"line"` // of its heading, from 1
	// Lines is the line of each field the entry has.
	Lines map[string]int `json:"-"`

	from, to int // its heading and the line after its last field, from 0
}

// Problem is what is wrong with the record, on its line. Entry is the number
// of the entry it is in, empty for the document's own, and Field the field,
// empty when it is about the entry as a whole.
type Problem struct {
	Entry   string `json:"entry,omitempty"`
	Field   string `json:"field,omitempty"`
	Line    int    `json:"line"`
	Message string `json:"message"`
}

// String is the problem with its line.
func (p Problem) String() string { return fmt.Sprintf("line %d: %s", p.Line, p.Message) }

// Secret is a place in the record whose text has the shape of a secret. It
// never holds the text.
type Secret struct {
	Entry       string `json:"entry,omitempty"`
	Field       string `json:"field,omitempty"`
	Line        int    `json:"line"`
	Description string `json:"description"`
}

// Record is the record as it was read: the entries that apply, those struck,
// and every problem found. An entry with a problem is listed with the others;
// ProblemsOf says what is wrong with it.
type Record struct {
	Path     string    `json:"path"`
	Exists   bool      `json:"exists"`
	Entries  []Entry   `json:"entries"`
	Struck   []Entry   `json:"struck"`
	Problems []Problem `json:"problems"`
	Secrets  []Secret  `json:"-"`
	// Text is the document as it stands.
	Text string `json:"-"`
}

// Find is the entry with the number id, in any form ParseID reads, and
// whether there is one. Entry.Struck says whether it still applies.
func (r Record) Find(id string) (Entry, bool) {
	want, ok := ParseID(id)
	if !ok {
		return Entry{}, false
	}
	for _, list := range [][]Entry{r.Entries, r.Struck} {
		for _, e := range list {
			if e.ID == want {
				return e, true
			}
		}
	}
	return Entry{}, false
}

// Stating is the stated entry that applies, holds rule word for word, and
// names thread, a thread's ID, among those it came from, and whether there is
// one.
func (r Record) Stating(rule, thread string) (Entry, bool) {
	for _, e := range r.Entries {
		if e.Kind == Stated && sameWords(e.Rule, rule) && slices.Contains(e.Threads, thread) {
			return e, true
		}
	}
	return Entry{}, false
}

// ProblemsOf are the problems of the entry with the number id.
func (r Record) ProblemsOf(id string) []Problem {
	var out []Problem
	for _, p := range r.Problems {
		if p.Entry != "" && p.Entry == id {
			out = append(out, p)
		}
	}
	return out
}

var idRe = regexp.MustCompile(`^[Pp]-0*([1-9][0-9]{0,5})$`)

// ParseID reads an entry's number in any case and zero padding, such as p-3,
// and answers it as the record writes it, P-03.
func ParseID(s string) (string, bool) {
	m := idRe.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return "", false
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return "", false
	}
	return formatID(n), true
}

func formatID(n int) string { return fmt.Sprintf("P-%02d", n) }

func number(id string) int {
	n, _ := strconv.Atoi(strings.TrimPrefix(id, "P-"))
	return n
}

// Read reads the record of the checkout repo is open on. A project without
// one has no entries and no problem; a record that cannot be read is an error.
func Read(repo *workitem.Repo) (Record, error) { return ReadAt(repo.Root, repo.Manifest) }

// ReadAt is Read for the checkout at root, such as the main checkout of a
// worktree, whose layout is m's.
func ReadAt(root string, m manifest.Manifest) (Record, error) {
	rel := Path(m)
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if errors.Is(err, os.ErrNotExist) {
		return Record{Path: rel}, nil
	}
	if err != nil {
		return Record{Path: rel}, fmt.Errorf("reading the operator's preferences %s: %w", rel, err)
	}
	rec := Parse(string(data))
	rec.Path = rel
	return rec, nil
}

var (
	headingRe = regexp.MustCompile(`^ {0,3}(#{1,6})(?:[ \t]+(.*?))?(?:[ \t]+#+)?[ \t]*$`)
	numberRe  = regexp.MustCompile(`(?i)^P-?[0-9]+\b`)
	fieldRe   = regexp.MustCompile(`^[-*+][ \t]+(?:\*\*([A-Za-z ]+?)(?::\*\*|\*\*:)|([A-Za-z ]+?):)(?:[ \t]+(.*?))?[ \t]*$`)
	fenceRe   = regexp.MustCompile("^ {0,3}(```+|~~~+)")
	itemRe    = regexp.MustCompile(`^[ \t]*([-*+]|[0-9]+[.)])[ \t]`)
	threadRe  = regexp.MustCompile(`(?i)^TH-0*([0-9]+)$`)
)

// prose tells, for each line, whether it is the document's own text rather
// than front matter, a fenced block, or an HTML comment, so that an example
// of an entry, or one commented out, is not read as an entry.
func prose(lines []string, from int) []bool {
	out := make([]bool, len(lines))
	fence, comment := "", false
	for i := from; i < len(lines); i++ {
		l := lines[i]
		switch {
		case comment:
			comment = !strings.Contains(l, "-->")
		case fence != "":
			t := strings.TrimSpace(l)
			if strings.HasPrefix(t, fence) && strings.Trim(t, fence[:1]) == "" {
				fence = ""
			}
		case fenceRe.MatchString(l):
			fence = fenceRe.FindStringSubmatch(l)[1]
		case strings.HasPrefix(strings.TrimSpace(l), "<!--"):
			comment = !strings.Contains(l, "-->")
		default:
			out[i] = true
		}
	}
	return out
}

// Parse reads the record's text.
func Parse(text string) Record {
	rec := Record{Exists: true, Text: text}
	lines := strings.Split(text, "\n")
	for i := range lines {
		lines[i] = strings.TrimSuffix(lines[i], "\r")
	}
	start := 0
	if _, body, err := workitem.SplitFrontMatter(strings.Join(lines, "\n")); err != nil {
		rec.Problems = append(rec.Problems, Problem{Line: 1, Message: fmt.Sprintf("the record has no readable front matter (%v): give it title, updated, status, and topics between two lines of ---", err)})
	} else {
		start = len(lines) - len(strings.Split(body, "\n"))
	}
	own := prose(lines, start)
	struck := false
	var cur *Entry
	first := map[string]int{} // the line each number was first used on
	end := func() {
		if cur == nil {
			return
		}
		rec.finish(cur)
		if cur.Struck {
			rec.Struck = append(rec.Struck, *cur)
		} else {
			rec.Entries = append(rec.Entries, *cur)
		}
		cur = nil
	}
	after := "" // the field the line above is, which a wrapped line goes on
	for i := start; i < len(lines); i++ {
		wrapped := after
		after = ""
		if !own[i] {
			continue
		}
		l := lines[i]
		if m := headingRe.FindStringSubmatch(l); m != nil {
			level, title := len(m[1]), strings.TrimSpace(m[2])
			end()
			if n := numberRe.FindString(title); n != "" {
				cur = rec.open(title, n, level, i, struck, first)
			} else if level <= 2 {
				struck = level == 2 && strings.EqualFold(title, headingStruck)
			}
			continue
		}
		if cur == nil {
			continue
		}
		if m := fieldRe.FindStringSubmatch(l); m != nil {
			if f, ok := fieldName(m[1] + m[2]); ok {
				rec.set(cur, f, strings.TrimSpace(m[3]), i)
				after = f
				continue
			}
		}
		if wrapped != "" && strings.TrimSpace(l) != "" && !itemRe.MatchString(l) {
			rec.problem(cur, wrapped, i, "%s's %s goes on over this line: write it on one line", cur.ID, wrapped)
			cur.to = i + 1
			after = wrapped
		}
	}
	end()
	slices.SortStableFunc(rec.Problems, func(a, b Problem) int { return a.Line - b.Line })
	rec.findSecrets(text)
	return rec
}

// open starts the entry whose heading is title, on line i from 0.
func (r *Record) open(title, n string, level, i int, struck bool, first map[string]int) *Entry {
	e := &Entry{ID: n, Struck: struck, Line: i + 1, Lines: map[string]int{}, from: i, to: i + 1}
	id, ok := ParseID(n)
	if ok {
		e.ID = id
	}
	if !ok || title != id || level != 3 {
		want := "a number from 1, such as ### P-01"
		if ok {
			want = "### " + id
		}
		r.problem(e, "", i, "an entry's heading is its number alone: write %s, and the rule in the field %s", want, FieldRule)
	}
	if ok {
		if at, used := first[id]; used {
			r.problem(e, "", i, "the number %s is used twice, first on line %d: give this entry a number of its own, above every other, the struck ones included", id, at)
		} else {
			first[id] = i + 1
		}
	}
	return e
}

func fieldName(s string) (string, bool) {
	s = strings.Join(strings.Fields(s), " ")
	for _, f := range slices.Concat(entryFields, struckFields) {
		if strings.EqualFold(f, s) {
			return f, true
		}
	}
	return "", false
}

func (r *Record) problem(e *Entry, field string, i int, format string, args ...any) {
	r.Problems = append(r.Problems, Problem{Entry: e.ID, Field: field, Line: i + 1, Message: fmt.Sprintf(format, args...)})
}

// set gives the entry the field on line i, from 0.
func (r *Record) set(e *Entry, field, value string, i int) {
	e.to = i + 1
	if at, twice := e.Lines[field]; twice {
		r.problem(e, field, i, "%s gives %s twice, first on line %d: keep one", e.ID, field, at)
		return
	}
	e.Lines[field] = i + 1
	switch field {
	case FieldRule:
		e.Rule = value
	case FieldApplies:
		e.Applies = value
	case FieldThreads:
		for _, t := range strings.Split(value, ",") {
			if t = strings.TrimSpace(t); t != "" {
				e.Threads = append(e.Threads, t)
			}
		}
	case FieldKind:
		e.Kind = value
	case FieldSince:
		e.Since = value
	case FieldStruckBy:
		e.By = value
	case FieldStruckOn:
		e.On = value
	case FieldReason:
		e.Reason = value
	}
}

// finish reports what the whole entry lacks or has wrong.
func (r *Record) finish(e *Entry) {
	need := entryFields
	if e.Struck {
		need = slices.Concat(entryFields, struckFields)
	}
	has := map[string]bool{
		FieldRule: e.Rule != "", FieldApplies: e.Applies != "", FieldThreads: len(e.Threads) > 0,
		FieldKind: e.Kind != "", FieldSince: e.Since != "",
		FieldStruckBy: e.By != "", FieldStruckOn: e.On != "", FieldReason: e.Reason != "",
	}
	for _, f := range need {
		if has[f] {
			continue
		}
		at, given := e.Lines[f]
		if !given {
			at = e.Line
		}
		switch {
		case f == FieldThreads:
			r.problem(e, f, at-1, "%s names no thread: give it %s, with at least one thread it came from, such as TH-0001", e.ID, f)
		case given:
			r.problem(e, f, at-1, "%s's %s is empty", e.ID, f)
		default:
			r.problem(e, f, at-1, "%s has no %s: add the list item - **%s:**", e.ID, f, f)
		}
	}
	if !e.Struck {
		for _, f := range struckFields {
			if at, given := e.Lines[f]; given {
				r.problem(e, f, at-1, "%s gives %s and still stands among the entries that apply: move it below ## %s, or take the field out", e.ID, f, headingStruck)
			}
		}
	}
	if e.Rule != "" && sentences(e.Rule) > 1 {
		r.problem(e, FieldRule, e.Lines[FieldRule]-1, "%s's %s is more than one sentence: say the rule in one, and when it holds in %s", e.ID, FieldRule, FieldApplies)
	}
	for _, t := range e.Threads {
		if c, ok := canonicalThread(t); !ok || c != t {
			r.problem(e, FieldThreads, e.Lines[FieldThreads]-1, "%s's %s names %q, which is no thread's ID: write IDs such as TH-0001, with commas between", e.ID, FieldThreads, t)
		}
	}
	if e.Kind != "" && e.Kind != Stated && e.Kind != Inferred {
		r.problem(e, FieldKind, e.Lines[FieldKind]-1, "%s's %s is %q: it is %s or %s", e.ID, FieldKind, e.Kind, Stated, Inferred)
	}
	for f, day := range map[string]string{FieldSince: e.Since, FieldStruckOn: e.On} {
		if _, err := time.Parse(time.DateOnly, day); day != "" && err != nil && e.Lines[f] > 0 {
			r.problem(e, f, e.Lines[f]-1, "%s's %s is %q: it is a day, such as 2027-01-31", e.ID, f, day)
		}
	}
}

// canonicalThread is a thread's ID as flai writes it.
func canonicalThread(s string) (string, bool) {
	m := threadRe.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return "", false
	}
	n, err := strconv.Atoi(m[1])
	if err != nil || n == 0 {
		return "", false
	}
	return fmt.Sprintf("TH-%0*d", workitem.IDWidth, n), true
}

var (
	stopRe = regexp.MustCompile(`[.!?]+["'”’)\]*_]*[ \t]+[^ \t]`)
	abbrRe = regexp.MustCompile(`(?i)(^|[^a-z])(e\.g|i\.e|etc|vs|cf|approx)\.$`)
)

// sentences counts the sentences of a line: each stop with more text after it
// ends one, except the stop of a common abbreviation.
func sentences(s string) int {
	n := 1
	for _, at := range stopRe.FindAllStringIndex(s, -1) {
		if !abbrRe.MatchString(s[:at[0]+1]) {
			n++
		}
	}
	return n
}

// findSecrets notes each line whose text has the shape of a secret, with the
// entry and the field it is in.
func (r *Record) findSecrets(text string) {
	for _, m := range secretshape.Find(text) {
		s := Secret{Line: m.Line, Description: m.Description}
		for _, e := range slices.Concat(r.Entries, r.Struck) {
			if m.Line <= e.from || m.Line > e.to {
				continue
			}
			s.Entry = e.ID
			for f, at := range e.Lines {
				if at == m.Line {
					s.Field = f
				}
			}
		}
		r.Secrets = append(r.Secrets, s)
	}
}

// RefusedError is a write to the record that was not made. Nothing it refused
// is left written.
type RefusedError struct{ Message string }

func (e *RefusedError) Error() string { return e.Message }

func refuse(format string, args ...any) error {
	return &RefusedError{Message: fmt.Sprintf(format, args...)}
}

// AddOptions describe an entry to add.
type AddOptions struct {
	Rule    string // one sentence on one line
	Applies string // when it applies
	Threads []string
	Kind    string // Stated or Inferred
	Now     time.Time
	// ThreadExists says whether the project has the thread; nil takes every
	// thread as there.
	ThreadExists func(id string) bool
	// OncePerThread refuses a thread an entry names already, struck or not,
	// so that one answer gives one rule.
	OncePerThread bool
}

// Add writes an entry below those that apply, with the next number, counting
// the struck ones, and makes the record when there is none. It refuses, with
// a *RefusedError and nothing written, what the record could not hold as an
// entry without a problem, a rule that still applies word for word, a text
// with the shape of a secret, and any write to a record with a problem.
func Add(repo *workitem.Repo, opt AddOptions) (Entry, error) {
	opt, change, err := adding(opt)
	if err != nil {
		return Entry{}, err
	}
	return write(repo, opt.Now, change)
}

// Check refuses what Add would refuse, and answers the entry as Add would
// write it now, with its number. It writes nothing and takes no lock, so that
// a caller can ask it before it writes what goes with a preference.
func Check(repo *workitem.Repo, opt AddOptions) (Entry, error) {
	opt, change, err := adding(opt)
	if err != nil {
		return Entry{}, err
	}
	c, err := changed(repo, opt.Now, change)
	return c.entry, err
}

// adding is opt with its time, and the change of the record that adds the
// entry it describes, or why the record could not hold it.
func adding(opt AddOptions) (AddOptions, func(Record) (string, Entry, error), error) {
	if opt.Now.IsZero() {
		opt.Now = time.Now()
	}
	e := Entry{
		Rule: strings.TrimSpace(opt.Rule), Applies: strings.TrimSpace(opt.Applies),
		Kind: strings.TrimSpace(opt.Kind), Since: opt.Now.UTC().Format(time.DateOnly),
	}
	if err := oneLine(FieldRule, e.Rule); err != nil {
		return opt, nil, err
	}
	if sentences(e.Rule) > 1 {
		return opt, nil, refuse("the rule is more than one sentence: say it in one, and when it holds in %s", FieldApplies)
	}
	if err := oneLine(FieldApplies, e.Applies); err != nil {
		return opt, nil, err
	}
	if e.Kind != Stated && e.Kind != Inferred {
		return opt, nil, refuse("a preference is %s or %s, not %q", Stated, Inferred, e.Kind)
	}
	for _, t := range opt.Threads {
		id, ok := canonicalThread(t)
		if !ok {
			return opt, nil, refuse("%q is no thread's ID: name one such as TH-0001", t)
		}
		if opt.ThreadExists != nil && !opt.ThreadExists(id) {
			return opt, nil, refuse("this project has no thread %s: name one the preference came from", id)
		}
		if !slices.Contains(e.Threads, id) {
			e.Threads = append(e.Threads, id)
		}
	}
	if len(e.Threads) == 0 {
		return opt, nil, refuse("a preference names at least one thread it came from")
	}
	return opt, func(rec Record) (string, Entry, error) {
		for _, old := range rec.Entries {
			if sameWords(old.Rule, e.Rule) {
				return "", Entry{}, refuse("%s holds this rule already, and it still applies", old.ID)
			}
		}
		top := 0
		for _, old := range slices.Concat(rec.Entries, rec.Struck) {
			top = max(top, number(old.ID))
			for _, t := range e.Threads {
				if opt.OncePerThread && slices.Contains(old.Threads, t) {
					what := "holds"
					if old.Struck {
						what = "was struck, and held"
					}
					return "", Entry{}, refuse("%s %s the rule from %s already: one answer gives one rule", old.ID, what, t)
				}
			}
		}
		e.ID = formatID(top + 1)
		return insert(rec, e, e.render()), e, nil
	}, nil
}

// StrikeOptions describe a strike.
type StrikeOptions struct {
	ID     string
	By     string
	Reason string // NoReason when empty
	Now    time.Time
}

// Strike moves an entry below the heading Struck, with who struck it, when,
// and why, so that it no longer applies. What a person wrote between its
// heading and its last field goes with it. It refuses, with a *RefusedError and
// nothing written, a number the record does not have or has struck already, a
// text with the shape of a secret, and any write to a record with a problem.
func Strike(repo *workitem.Repo, opt StrikeOptions) (Entry, error) {
	if opt.Now.IsZero() {
		opt.Now = time.Now()
	}
	id, ok := ParseID(opt.ID)
	if !ok {
		return Entry{}, refuse("%q is no preference's number: name one such as P-01", opt.ID)
	}
	by, reason := strings.TrimSpace(opt.By), strings.TrimSpace(opt.Reason)
	if reason == "" {
		reason = NoReason
	}
	if err := oneLine(FieldStruckBy, by); err != nil {
		return Entry{}, err
	}
	if err := oneLine(FieldReason, reason); err != nil {
		return Entry{}, err
	}
	return write(repo, opt.Now, func(rec Record) (string, Entry, error) {
		e, found := rec.Find(id)
		if !found {
			return "", Entry{}, refuse("the operator's preferences have no %s", id)
		}
		if e.Struck {
			return "", Entry{}, refuse("%s was struck already, on %s by %s", id, e.On, e.By)
		}
		e.Struck, e.By, e.On, e.Reason = true, by, opt.Now.UTC().Format(time.DateOnly), reason
		// its own lines, and not its fields written again, so that a note of
		// the operator's among them is kept
		block := slices.Clone(strings.Split(rec.Text, "\n")[e.from:e.to])
		fields := e.render()
		block = append(block, fields[len(fields)-len(struckFields):]...)
		rec.Text = remove(rec.Text, e)
		return insert(rec, e, block), e, nil
	})
}

// oneLine refuses an empty text, one of more than one line, and one with the
// shape of a secret, which it never repeats.
func oneLine(field, text string) error {
	name := strings.ToLower(field)
	if text == "" {
		return refuse("a preference needs its %s", name)
	}
	if strings.ContainsAny(text, "\n\r") {
		return refuse("a preference's %s is one line", name)
	}
	if m := secretshape.Find(text); len(m) > 0 {
		return refuse("a preference's %s has the shape of %s: say it without the value, which never belongs in the repository", name, m[0].Description)
	}
	return nil
}

func sameWords(a, b string) bool {
	norm := func(s string) string { return strings.TrimRight(strings.Join(strings.Fields(s), " "), ".") }
	return strings.EqualFold(norm(a), norm(b))
}

// write changes the record under its lock, as changed has it.
func write(repo *workitem.Repo, now time.Time, change func(Record) (string, Entry, error)) (Entry, error) {
	unlock, err := filelock.Lock(filepath.Join(repo.CacheDir(), "preferences.lock"), lockWait)
	if err != nil {
		return Entry{}, fmt.Errorf("writing the operator's preferences: %w", err)
	}
	defer unlock()
	c, err := changed(repo, now, change)
	if err != nil {
		return Entry{}, err
	}
	if err := os.MkdirAll(filepath.Dir(c.file), 0o755); err != nil {
		return Entry{}, fmt.Errorf("writing the operator's preferences: %w", err)
	}
	if err := atomicfile.WriteFile(c.file, []byte(c.text), 0o644); err != nil {
		return Entry{}, fmt.Errorf("writing the operator's preferences: %w", err)
	}
	return c.entry, nil
}

// changedRecord is the record's file, its text after a change, and the entry
// the change made, as it reads back from that text.
type changedRecord struct {
	file, text string
	entry      Entry
}

// changed is the record after change, not written: change answers the new text
// and the entry it changed, which changed reads back from that text. It refuses
// a text that does not read back whole, or that the markdown lint refuses.
func changed(repo *workitem.Repo, now time.Time, change func(Record) (string, Entry, error)) (changedRecord, error) {
	rec, err := Read(repo)
	if err != nil {
		return changedRecord{}, err
	}
	if len(rec.Problems) > 0 {
		lines := []string{fmt.Sprintf("%s has %d problem(s), so nothing was written; fix them and run it again:", rec.Path, len(rec.Problems))}
		for _, p := range rec.Problems {
			lines = append(lines, "  "+p.String())
		}
		return changedRecord{}, refuse("%s", strings.Join(lines, "\n"))
	}
	before := rec.Text
	day := now.UTC().Format(time.DateOnly)
	if !rec.Exists {
		rec.Text = blank(day)
	}
	text, want, err := change(rec)
	if err != nil {
		return changedRecord{}, err
	}
	text = stamp(text, day)
	after := Parse(text)
	if len(after.Problems) > 0 {
		return changedRecord{}, refuse("the record could not hold it: %s", after.Problems[0].Message)
	}
	e, found := after.Find(want.ID)
	if !found || !slices.Equal(e.render(), want.render()) || len(after.Entries)+len(after.Struck) < len(rec.Entries)+len(rec.Struck) {
		return changedRecord{}, refuse("the record could not hold it: %s does not read back from it as given", want.ID)
	}
	file := filepath.Join(repo.Root, filepath.FromSlash(rec.Path))
	if err := repo.LintGuard(file, before, text); err != nil {
		return changedRecord{}, err
	}
	return changedRecord{file: file, text: text, entry: e}, nil
}

// blank is a record with no entry.
func blank(day string) string {
	return `---
title: The operator's standing preferences
updated: ` + day + `
status: active
topics: [orchestration]
---

# The operator's standing preferences

The rules the delegate decides by in the operator's place. It reads every entry below on each run, and a decision cites the one it rests on by its number. ` + "`flai preference`" + ` writes this record: the operator's entries are ` + "`stated`" + `, and the delegate's are ` + "`inferred`" + `. Only the operator strikes one.

When two entries disagree, a stated one wins over an inferred one, then the narrower wins, then the newer.

## ` + headingEntries + `
`
}

var updatedRe = regexp.MustCompile(`(?m)^updated:[^\r\n]*`)

// stamp sets the front matter's updated day.
func stamp(text, day string) string {
	fm, _, err := workitem.SplitFrontMatter(text)
	if err != nil {
		return text
	}
	at := updatedRe.FindStringIndex(fm)
	if at == nil {
		return text
	}
	const open = len("---\n")
	return text[:open+at[0]] + "updated: " + day + text[open+at[1]:]
}

// render is the entry as the record writes it.
func (e Entry) render() []string {
	out := []string{"### " + e.ID, ""}
	add := func(f, v string) { out = append(out, "- **"+f+":** "+v) }
	add(FieldRule, e.Rule)
	add(FieldApplies, e.Applies)
	add(FieldThreads, strings.Join(e.Threads, ", "))
	add(FieldKind, e.Kind)
	add(FieldSince, e.Since)
	if e.Struck {
		add(FieldStruckBy, e.By)
		add(FieldStruckOn, e.On)
		add(FieldReason, e.Reason)
	}
	return out
}

// remove takes the entry's heading and fields out of the text. What a person
// wrote around them stays as it is.
func remove(text string, e Entry) string {
	lines := strings.Split(text, "\n")
	to := e.to
	for to < len(lines)-1 && isBlank(lines[to]) && e.from > 0 && isBlank(lines[e.from-1]) {
		to++
	}
	return strings.Join(slices.Concat(lines[:e.from], lines[to:]), "\n")
}

// Applying is the document without its struck entries, and without the heading
// Struck when nothing else stands below it: what it says above the entries,
// each entry that applies, and what a person wrote around them.
func (r Record) Applying() string {
	text := r.Text
	for _, e := range slices.Backward(r.Struck) {
		text = remove(text, e)
	}
	lines := strings.Split(text, "\n")
	at := slices.IndexFunc(lines, func(l string) bool {
		m := headingRe.FindStringSubmatch(strings.TrimSuffix(l, "\r"))
		return m != nil && len(m[1]) == 2 && strings.EqualFold(strings.TrimSpace(m[2]), headingStruck)
	})
	if len(r.Struck) == 0 || at < 0 {
		return text
	}
	next := at + 1
	for next < len(lines) && isBlank(lines[next]) {
		next++
	}
	if next < len(lines) && !headingRe.MatchString(strings.TrimSuffix(lines[next], "\r")) {
		return strings.TrimRight(text, "\r\n") + "\n"
	}
	out := strings.TrimRight(strings.Join(lines[:at], "\n"), "\r\n") + "\n"
	if next < len(lines) {
		out += "\n" + strings.Join(lines[next:], "\n")
	}
	return out
}

// insert puts the entry, whose lines are block, at the end of the part it belongs to: below Struck
// when it is struck, else below the entries that apply, making the part's
// heading when the text has none.
func insert(rec Record, e Entry, block []string) string {
	lines := strings.Split(strings.TrimRight(rec.Text, "\r\n")+"\n", "\n")
	lines = lines[:len(lines)-1]
	at, ok := partEnd(lines, e.Struck)
	if !ok {
		heading := headingEntries
		if e.Struck {
			heading = headingStruck
		}
		block = slices.Concat([]string{"## " + heading, ""}, block)
	}
	for at > 0 && isBlank(lines[at-1]) {
		at--
	}
	rest := lines[at:]
	for len(rest) > 0 && isBlank(rest[0]) {
		rest = rest[1:]
	}
	out := slices.Concat(lines[:at], []string{""}, block)
	if len(rest) > 0 {
		out = slices.Concat(out, []string{""}, rest)
	}
	return strings.Join(out, "\n") + "\n"
}

// partEnd is the line, from 0, at which the part for struck or applying
// entries ends, and whether the text has that part. Without it, it is where
// the part belongs: at the end for the struck, before them for the others.
func partEnd(lines []string, struck bool) (int, bool) {
	start := 0
	clean := make([]string, len(lines))
	for i, l := range lines {
		clean[i] = strings.TrimSuffix(l, "\r")
	}
	if _, body, err := workitem.SplitFrontMatter(strings.Join(clean, "\n") + "\n"); err == nil {
		start = len(lines) + 1 - len(strings.Split(body, "\n"))
	}
	own := prose(clean, start)
	want, found, before := headingEntries, false, len(lines)
	if struck {
		want = headingStruck
	}
	for i := start; i < len(lines); i++ {
		m := headingRe.FindStringSubmatch(clean[i])
		if !own[i] || m == nil || len(m[1]) > 2 {
			continue
		}
		if found {
			return i, true
		}
		title := strings.TrimSpace(m[2])
		if len(m[1]) == 2 && strings.EqualFold(title, want) {
			found = true
		} else if !struck && len(m[1]) == 2 && strings.EqualFold(title, headingStruck) {
			before = i
		}
	}
	return map[bool]int{true: len(lines), false: before}[found], found
}

func isBlank(s string) bool { return strings.TrimSpace(s) == "" }
