package preferences

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/mdlint"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

var (
	day1 = time.Date(2027, 1, 2, 23, 0, 0, 0, time.UTC)
	day2 = time.Date(2027, 1, 5, 1, 0, 0, 0, time.UTC)
)

func newRepo(t *testing.T, design string) *workitem.Repo {
	t.Helper()
	root := t.TempDir()
	put(t, filepath.Join(root, "system-flow.yaml"), "version: 1\nname: t\nkey: t\nlayout:\n  design: "+design+"\n  docs: docs\n  wip: wip\n")
	r, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func put(t *testing.T, file, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func recordFile(r *workitem.Repo) string {
	return filepath.Join(r.Root, filepath.FromSlash(Path(r.Manifest)))
}

// content is the record's text, and "absent" without one.
func content(t *testing.T, r *workitem.Repo) string {
	t.Helper()
	data, err := os.ReadFile(recordFile(r))
	if errors.Is(err, os.ErrNotExist) {
		return "absent"
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func read(t *testing.T, r *workitem.Repo) Record {
	t.Helper()
	rec, err := Read(r)
	if err != nil {
		t.Fatal(err)
	}
	return rec
}

func opts(rule string) AddOptions {
	return AddOptions{Rule: rule, Applies: "always", Threads: []string{"TH-0001"}, Kind: Stated, Now: day1}
}

func add(t *testing.T, r *workitem.Repo, rule string) Entry {
	t.Helper()
	e, err := Add(r, opts(rule))
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func ids(list []Entry) []string {
	var out []string
	for _, e := range list {
		out = append(out, e.ID)
	}
	return out
}

const front = "---\ntitle: Preferences\nupdated: 2027-01-01\nstatus: active\ntopics: [orchestration]\n---\n\n# Preferences\n\n"

// one is a sound entry with the number id.
func one(id, rule string) string {
	return "### " + id + "\n\n- **Rule:** " + rule + "\n- **Applies:** always\n- **Threads:** TH-0001\n- **Kind:** stated\n- **Since:** 2027-01-01\n"
}

const struckTail = "- **Struck by:** alex\n- **Struck on:** 2027-01-03\n- **Reason:** none given\n"

// S-1139: an entry added to a project without a record makes the document,
// and it, the next one, and a struck one read back with every field, whatever
// the design folder is called.
func TestAddAndStrikeReadBack(t *testing.T) {
	for _, design := range []string{"design", "plans"} {
		t.Run(design, func(t *testing.T) {
			r := newRepo(t, design)
			if rec := read(t, r); rec.Exists || len(rec.Entries)+len(rec.Struck)+len(rec.Problems) != 0 {
				t.Fatalf("a project without a record = %+v", rec)
			}
			got, err := Add(r, AddOptions{Rule: " Avoid spend, e.g. a paid plan. ", Applies: "an option costs money", Threads: []string{"th-532", "TH-0789", "TH-532"}, Kind: Inferred, Now: day1})
			if err != nil {
				t.Fatal(err)
			}
			if got.ID != "P-01" || got.Rule != "Avoid spend, e.g. a paid plan." || got.Applies != "an option costs money" || got.Kind != Inferred || got.Since != "2027-01-02" || !slices.Equal(got.Threads, []string{"TH-0532", "TH-0789"}) {
				t.Errorf("added = %+v", got)
			}
			if _, err := os.Stat(filepath.Join(r.Root, design, "system", File)); err != nil {
				t.Error(err)
			}
			add(t, r, "Keep a rule strict")
			struck, err := Strike(r, StrikeOptions{ID: "p-1", By: "alex", Reason: "too wide", Now: day2})
			if err != nil {
				t.Fatal(err)
			}
			rec := read(t, r)
			if len(rec.Problems) != 0 || !slices.Equal(ids(rec.Entries), []string{"P-02"}) || !slices.Equal(ids(rec.Struck), []string{"P-01"}) {
				t.Fatalf("read back = %+v", rec)
			}
			s := rec.Struck[0]
			if !s.Struck || s.By != "alex" || s.On != "2027-01-05" || s.Reason != "too wide" || s.Rule != got.Rule || s.Since != got.Since || !slices.Equal(s.Threads, got.Threads) || struck.Line != s.Line {
				t.Errorf("struck = %+v, answered %+v", s, struck)
			}
			if text := content(t, r); !strings.Contains(text, "updated: 2027-01-05\n") || strings.Index(text, "### P-01") < strings.Index(text, "## Struck") {
				t.Errorf("record:\n%s", text)
			}
		})
	}
}

// S-1139: no entry takes a number that was used, the highest struck included.
func TestANumberIsNeverUsedAgain(t *testing.T) {
	r := newRepo(t, "design")
	add(t, r, "One")
	add(t, r, "Two")
	if _, err := Strike(r, StrikeOptions{ID: "P-02", By: "alex", Now: day1}); err != nil {
		t.Fatal(err)
	}
	if e := add(t, r, "Two"); e.ID != "P-03" {
		t.Errorf("after striking P-02, the next is %s, want P-03", e.ID)
	}
	rec := read(t, r)
	if !slices.Equal(ids(rec.Entries), []string{"P-01", "P-03"}) || rec.Struck[0].Reason != NoReason {
		t.Errorf("record = %+v", rec)
	}
}

// S-1139: a refused write leaves the record as it was, or absent, and never
// repeats a secret.
func TestRefusals(t *testing.T) {
	secret := "ghp_" + strings.Repeat("a1B2", 9)
	with := func(f func(*AddOptions)) func(*workitem.Repo) error {
		return func(r *workitem.Repo) error {
			o := opts("A new rule")
			f(&o)
			_, asked := Check(r, o)
			_, err := Add(r, o)
			if fmt.Sprint(asked) != fmt.Sprint(err) {
				t.Errorf("the check says %v, and the write %v", asked, err)
			}
			return err
		}
	}
	strike := func(o StrikeOptions) func(*workitem.Repo) error {
		return func(r *workitem.Repo) error { _, err := Strike(r, o); return err }
	}
	for _, c := range []struct {
		name, want string
		do         func(*workitem.Repo) error
		withRecord bool // only where the record is there
	}{
		{"two lines", "one line", with(func(o *AddOptions) { o.Rule = "one\ntwo" }), false},
		{"two sentences", "more than one sentence", with(func(o *AddOptions) { o.Rule = "Do this. Then that." }), false},
		{"no rule", "needs its rule", with(func(o *AddOptions) { o.Rule = " " }), false},
		{"no when", "needs its applies", with(func(o *AddOptions) { o.Applies = "" }), false},
		{"no thread", "at least one thread", with(func(o *AddOptions) { o.Threads = nil }), false},
		{"not a thread", "no thread's ID", with(func(o *AddOptions) { o.Threads = []string{"S-0001"} }), false},
		{"unknown thread", "no thread TH-0009", with(func(o *AddOptions) {
			o.Threads = []string{"TH-9"}
			o.ThreadExists = func(id string) bool { return id == "TH-0001" }
		}), false},
		{"no kind", "stated or inferred", with(func(o *AddOptions) { o.Kind = "" }), false},
		{"another kind", "stated or inferred", with(func(o *AddOptions) { o.Kind = "guessed" }), false},
		{"secret in the rule", "shape of", with(func(o *AddOptions) { o.Rule = "Use " + secret }), false},
		{"secret in when", "shape of", with(func(o *AddOptions) { o.Applies = "Use " + secret }), false},
		{"same rule", "P-01 holds this rule already", with(func(o *AddOptions) { o.Rule = "keep  it exact." }), true},
		{"unknown number", "have no P-09", strike(StrikeOptions{ID: "P-9", By: "alex"}), false},
		{"not a number", "no preference's number", strike(StrikeOptions{ID: "nine", By: "alex"}), false},
		{"nobody", "struck by", strike(StrikeOptions{ID: "P-01"}), false},
		{"struck already", "struck already, on 2027-01-02 by alex", strike(StrikeOptions{ID: "P-02", By: "alex"}), true},
		{"secret in the reason", "shape of", strike(StrikeOptions{ID: "P-01", By: "alex", Reason: secret}), false},
	} {
		for _, there := range []bool{true, false} {
			if c.withRecord && !there {
				continue
			}
			r := newRepo(t, "design")
			if there {
				add(t, r, "Keep it exact")
				add(t, r, "Gone")
				if _, err := Strike(r, StrikeOptions{ID: "P-02", By: "alex", Now: day1}); err != nil {
					t.Fatal(err)
				}
			}
			before := content(t, r)
			err := c.do(r)
			var refused *RefusedError
			if !errors.As(err, &refused) || !strings.Contains(err.Error(), c.want) {
				t.Errorf("%s (record %v): error = %v, want it to say %q", c.name, there, err, c.want)
			} else if strings.Contains(err.Error(), secret) {
				t.Errorf("%s: the refusal repeats the secret", c.name)
			}
			if got := content(t, r); got != before {
				t.Errorf("%s (record %v): the record changed to\n%s", c.name, there, got)
			}
		}
	}
}

// S-1140: Check answers the entry Add writes next, and writes nothing, neither
// a record nor the folder it goes in.
func TestCheckWritesNothing(t *testing.T) {
	r := newRepo(t, "design")
	for n := range 2 {
		was := content(t, r)
		opt := opts(fmt.Sprintf("Rule %d", n))
		want, err := Check(r, opt)
		if err != nil {
			t.Fatal(err)
		}
		if got := content(t, r); got != was {
			t.Errorf("the check wrote\n%s", got)
		}
		if _, err := os.Stat(filepath.Dir(recordFile(r))); n == 0 && !os.IsNotExist(err) {
			t.Errorf("the check made the record's folder: %v", err)
		}
		got, err := Add(r, opt)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("Add wrote %+v, and the check said %+v: %v", got, want, err)
		}
	}
}

// S-1140: a stated rule that applies is found by its words and its thread.
func TestStatingFindsTheRuleOfAThread(t *testing.T) {
	r := newRepo(t, "design")
	add(t, r, "Keep it exact")
	inferred := opts("Keep it short")
	inferred.Kind = Inferred
	if _, err := Add(r, inferred); err != nil {
		t.Fatal(err)
	}
	thread := opts("").Threads[0]
	for _, c := range []struct {
		rule, thread string
		want         bool
	}{
		{"keep  it exact.", thread, true}, {"Keep it exact", "TH-9999", false}, {"Keep it", thread, false}, {"Keep it short", thread, false},
	} {
		if e, ok := read(t, r).Stating(c.rule, c.thread); ok != c.want || ok && e.ID != "P-01" {
			t.Errorf("%q of %s: %+v %v", c.rule, c.thread, e, ok)
		}
	}
	if _, err := Strike(r, StrikeOptions{ID: "P-01", By: "alex"}); err != nil {
		t.Fatal(err)
	}
	if e, ok := read(t, r).Stating("Keep it exact", thread); ok {
		t.Errorf("a struck rule is found: %+v", e)
	}
}

// S-1139: a record with a problem takes no write, and the refusal names it.
func TestABrokenRecordTakesNoWrite(t *testing.T) {
	r := newRepo(t, "design")
	text := front + "## Entries\n\n" + strings.Replace(one("P-01", "One"), "- **Kind:** stated\n", "", 1)
	put(t, recordFile(r), text)
	_, errAdd := Add(r, opts("Two"))
	_, errStrike := Strike(r, StrikeOptions{ID: "P-01", By: "alex"})
	for _, err := range []error{errAdd, errStrike} {
		if err == nil || !strings.Contains(err.Error(), "P-01 has no Kind") {
			t.Errorf("error = %v, want the problem named", err)
		}
	}
	if content(t, r) != text {
		t.Error("the broken record was changed")
	}
}

// S-1139: each problem is reported on its line, and the sound entries are
// still read.
func TestProblems(t *testing.T) {
	sound := one("P-01", "One")
	second := func(from, to string) string {
		return front + "## Entries\n\n" + sound + "\n" + strings.Replace(one("P-02", "Two"), from, to, 1)
	}
	type want struct{ entry, field, line, message string }
	cases := []struct {
		name, text string
		want       []want // line is the text of the line reported
	}{
		{"no thread", second("TH-0001", ""), []want{{"P-02", FieldThreads, "- **Threads:** ", "names no thread"}}},
		{"no threads field", second("- **Threads:** TH-0001\n", ""), []want{{"P-02", FieldThreads, "### P-02", "names no thread"}}},
		{"no rule", second("- **Rule:** Two\n", ""), []want{{"P-02", FieldRule, "### P-02", "has no Rule"}}},
		{"no when", second("- **Applies:** always\n", ""), []want{{"P-02", FieldApplies, "### P-02", "has no Applies"}}},
		{"no kind", second("- **Kind:** stated\n", ""), []want{{"P-02", FieldKind, "### P-02", "has no Kind"}}},
		{"no since", second("- **Since:** 2027-01-01\n", ""), []want{{"P-02", FieldSince, "### P-02", "has no Since"}}},
		{"empty rule", second("** Two", "**"), []want{{"P-02", FieldRule, "- **Rule:**", "is empty"}}},
		{"a field twice", second("- **Kind:** stated\n", "- **Kind:** stated\n- **Kind:** inferred\n"), []want{{"P-02", FieldKind, "- **Kind:** inferred", "twice"}}},
		{"another kind", second("stated", "guessed"), []want{{"P-02", FieldKind, "- **Kind:** guessed", "stated or inferred"}}},
		{"not a thread", second("TH-0001", "TH-0001, S-0002"), []want{{"P-02", FieldThreads, "- **Threads:** TH-0001, S-0002", "no thread's ID"}}},
		{"not a day", second("2027-01-01", "soon"), []want{{"P-02", FieldSince, "- **Since:** soon", "it is a day"}}},
		{"two sentences", second("Two", "Two. And three"), []want{{"P-02", FieldRule, "- **Rule:** Two. And three", "more than one sentence"}}},
		{"a wrapped rule", second("Two", "Two\n  and three"), []want{{"P-02", FieldRule, "  and three", "one line"}}},
		{"a repeated number", second("P-02", "P-01"), []want{{"P-01", "", "### P-01", "used twice"}}},
		{"a number short of a digit", second("P-02", "P-2"), []want{{"P-02", "", "### P-2", "number alone"}}},
		{"a heading with its rule", second("P-02", "P-02 Two"), []want{{"P-02", "", "### P-02 Two", "number alone"}}},
		{"a heading of another level", second("### P-02", "#### P-02"), []want{{"P-02", "", "#### P-02", "number alone"}}},
		{"struck fields above Struck", second("- **Since:** 2027-01-01\n", "- **Since:** 2027-01-01\n- **Reason:** wrong\n"), []want{{"P-02", FieldReason, "- **Reason:** wrong", "still stands"}}},
		{"repeated among the struck", front + "## Entries\n\n" + sound + "\n## Struck\n\n" + one("P-01", "Two") + struckTail, []want{{"P-01", "", "### P-01", "used twice"}}},
		{"struck by nobody", front + "## Entries\n\n" + sound + "\n## Struck\n\n" + one("P-02", "Two"), []want{{"P-02", FieldStruckBy, "### P-02", "Struck by"}, {"P-02", FieldStruckOn, "### P-02", "Struck on"}, {"P-02", FieldReason, "### P-02", "Reason"}}},
		{"no front matter", "# Preferences\n\n## Entries\n\n" + sound, []want{{"", "", "# Preferences", "front matter"}}},
	}
	for _, c := range cases {
		rec := Parse(c.text)
		if len(rec.Problems) != len(c.want) {
			t.Errorf("%s: problems = %v, want %d", c.name, rec.Problems, len(c.want))
			continue
		}
		lines := strings.Split(c.text, "\n")
		for i, w := range c.want {
			p := rec.Problems[i]
			if p.Entry != w.entry || p.Field != w.field || lines[p.Line-1] != w.line || !strings.Contains(p.Message, w.message) {
				t.Errorf("%s: problem = %+v on %q, want %+v", c.name, p, lines[p.Line-1], w)
			}
		}
		if e, ok := rec.Find("P-01"); !ok || e.Rule != "One" || len(e.Threads) != 1 {
			t.Errorf("%s: the sound entry = %+v", c.name, e)
		}
	}
	// The second use of a number is the one reported.
	if rec := Parse(second("P-02", "P-01")); rec.Problems[0].Line == rec.Entries[0].Line || len(rec.ProblemsOf("P-01")) != 1 {
		t.Errorf("repeated number: %+v", rec.Problems)
	}
}

// S-1139: an example in a fenced block or a comment is no entry.
func TestExamplesAreNoEntries(t *testing.T) {
	rec := Parse(front + "```markdown\n" + one("P-07", "Example") + "```\n\n<!--\n" + one("P-08", "Hidden") + "-->\n\n## Entries\n\n" + one("P-01", "One"))
	if len(rec.Problems) != 0 || !slices.Equal(ids(rec.Entries), []string{"P-01"}) {
		t.Errorf("record = %+v", rec)
	}
}

// S-1139: what a person wrote around the entries stays as it is.
func TestHandWrittenTextStays(t *testing.T) {
	r := newRepo(t, "design")
	notes := []string{"About the first.\n", "## Why there are few\n\nSaid by hand.\n", "Last words.\n"}
	put(t, recordFile(r), front+"Above.\n\n## Entries\n\nSpending:\n\n"+one("P-01", "One")+"\n"+notes[0]+"\n"+one("P-02", "Two")+"\n"+notes[1]+"\n"+notes[2])
	add(t, r, "Three")
	if _, err := Strike(r, StrikeOptions{ID: "P-01", By: "alex", Now: day1}); err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(front, "2027-01-01", "2027-01-02", 1) + "Above.\n\n## Entries\n\nSpending:\n\n" + notes[0] + "\n" + one("P-02", "Two") + "\n" +
		strings.Replace(one("P-03", "Three"), "2027-01-01", "2027-01-02", 1) + "\n" + notes[1] + "\n" + notes[2] +
		"\n## Struck\n\n" + one("P-01", "One") + strings.Replace(struckTail, "01-03", "01-02", 1)
	if got := content(t, r); got != want {
		t.Errorf("record:\n%s\nwant:\n%s", got, want)
	}
	// The next strike goes below the first, and an entry still goes above them.
	if _, err := Strike(r, StrikeOptions{ID: "P-03", By: "alex", Now: day1}); err != nil {
		t.Fatal(err)
	}
	add(t, r, "Four")
	rec := read(t, r)
	if !slices.Equal(ids(rec.Entries), []string{"P-02", "P-04"}) || !slices.Equal(ids(rec.Struck), []string{"P-01", "P-03"}) {
		t.Errorf("record = %v and %v struck", ids(rec.Entries), ids(rec.Struck))
	}
}

// S-1139: what a person wrote inside an entry goes with it when it is struck.
func TestAStrikeKeepsANoteInTheEntry(t *testing.T) {
	r := newRepo(t, "design")
	noted := strings.Replace(one("P-01", "One"), "\n\n- **Rule:**", "\n\nSaid at the first review.\n\n<!-- ask again in spring -->\n\n- **Rule:**", 1)
	if !strings.Contains(noted, "spring") {
		t.Fatalf("the note is not in the entry:\n%s", noted)
	}
	put(t, recordFile(r), front+"## Entries\n\n"+noted+"\n"+one("P-02", "Two"))
	if _, err := Strike(r, StrikeOptions{ID: "P-01", By: "alex", Now: day1}); err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(front, "2027-01-01", "2027-01-02", 1) + "## Entries\n\n" + one("P-02", "Two") + "\n## Struck\n\n" + noted + strings.Replace(struckTail, "01-03", "01-02", 1)
	if got := content(t, r); got != want {
		t.Errorf("record:\n%s\nwant:\n%s", got, want)
	}
	if got := read(t, r).Applying(); strings.Contains(got, "spring") {
		t.Errorf("the note of a struck entry still applies:\n%s", got)
	}
}

// S-1139: the applying text is the document without the struck entries, and
// keeps what a person wrote among them.
func TestApplyingLeavesOutTheStruck(t *testing.T) {
	head := front + "Above.\n\n## Entries\n\n" + one("P-01", "One")
	struck := one("P-02", "Two") + struckTail + "\n" + one("P-03", "Three") + struckTail
	for _, c := range []struct{ name, text, want string }{
		{"none struck", head, head},
		{"an empty Struck", head + "\n## Struck\n", head + "\n## Struck\n"},
		{"two struck", head + "\n## Struck\n\n" + struck, head},
		{"a part after them", head + "\n## Struck\n\n" + struck + "\n## Notes\n\nLast.\n", head + "\n## Notes\n\nLast.\n"},
		{"words among them", head + "\n## Struck\n\nNo longer so.\n\n" + struck, head + "\n## Struck\n\nNo longer so.\n"},
	} {
		if got := Parse(c.text).Applying(); got != c.want {
			t.Errorf("%s:\n%q\nwant:\n%q", c.name, got, c.want)
		}
	}
}

// S-1139: two writers at once take two numbers, and neither entry is lost.
func TestTwoWritersAtOnce(t *testing.T) {
	r := newRepo(t, "design")
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i, rule := range []string{"One", "Two"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = Add(r, opts(rule))
		}()
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		t.Fatal(err)
	}
	if got := ids(read(t, r).Entries); !slices.Equal(got, []string{"P-01", "P-02"}) {
		t.Errorf("entries = %v, want P-01 and P-02", got)
	}
}

// S-1139: what the package writes passes the markdown lint, and a write that
// would not is refused.
func TestWritesPassTheMarkdownLint(t *testing.T) {
	r := newRepo(t, "design")
	config := "default: true\nMD013: false\nMD024:\n  siblings_only: true\nMD025:\n  front_matter_title: \"\"\n"
	put(t, filepath.Join(r.Root, ".markdownlint.yaml"), config)
	add(t, r, "One")
	add(t, r, "Two")
	if _, err := Strike(r, StrikeOptions{ID: "P-01", By: "alex", Now: day1}); err != nil {
		t.Fatal(err)
	}
	c, err := mdlint.Load(r.Root)
	if err != nil {
		t.Fatal(err)
	}
	if found := c.Lint(content(t, r)); len(found) != 0 {
		t.Errorf("findings = %v in\n%s", found, content(t, r))
	}
	before := content(t, r)
	_, err = Add(r, opts("See https://example.com for it"))
	var lint *mdlint.Error
	if !errors.As(err, &lint) || content(t, r) != before {
		t.Errorf("a bare URL: error = %v, want the lint's and nothing written", err)
	}
}

// S-1139: a secret in the record is reported by its place, never its text.
func TestSecretsAreFoundByPlace(t *testing.T) {
	secret := "ghp_" + strings.Repeat("a1B2", 9)
	rec := Parse(front + secret + "\n\n## Entries\n\n" + one("P-01", "Use "+secret))
	if len(rec.Secrets) != 2 || rec.Secrets[0].Entry != "" || rec.Secrets[1].Entry != "P-01" || rec.Secrets[1].Field != FieldRule || rec.Secrets[1].Line != rec.Entries[0].Lines[FieldRule] {
		t.Errorf("secrets = %+v", rec.Secrets)
	}
	if clean := Parse(front + "## Entries\n\n" + one("P-01", "One")); len(clean.Secrets) != 0 {
		t.Errorf("secrets in a clean record = %+v", clean.Secrets)
	}
}

func TestParseID(t *testing.T) {
	for in, want := range map[string]string{"P-01": "P-01", "p-3": "P-03", "P-0012": "P-12", "P-100": "P-100", "P-0": "", "P3": "", "P-": "", "TH-0001": ""} {
		if got, ok := ParseID(in); got != want || ok != (want != "") {
			t.Errorf("ParseID(%q) = %q, %v, want %q", in, got, ok, want)
		}
	}
}
