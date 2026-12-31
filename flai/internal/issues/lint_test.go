package issues

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/mdlint"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// lintedRepo is repo with a markdownlint configuration, this repository's
// options, so that what the package writes is linted.
func lintedRepo(t *testing.T) *workitem.Repo {
	t.Helper()
	r := repo(t)
	lintConfig(t, r, "default: true\nMD013: false\nMD022:\n  lines_below: 0\nMD024:\n  siblings_only: true\nMD025:\n  front_matter_title: \"\"\nMD032: false\nMD033: false\nMD041: false\nMD060: false\n")
	return r
}

func lintConfig(t *testing.T, r *workitem.Repo, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(r.Root, ".markdownlint.yaml"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// folder is the issues folder's files by name, with what they hold.
func folder(t *testing.T, r *workitem.Repo) map[string]string {
	t.Helper()
	out := map[string]string{}
	entries, err := os.ReadDir(Dir(r))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(Dir(r), e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		out[e.Name()] = string(data)
	}
	return out
}

// loose is I-0603's text, which stopped S-1095 in the validating lane: a
// pattern twice in a line, outside a code span, is MD037 (I-0605).
const loose = "only .markdownlint.* at the root is read, and .markdownlint.* below it is not"

// rejected is text the lint refuses, by the rule it names: I-0605's case and
// I-0613's three.
var rejected = []struct{ name, text, rule string }{
	{"a pattern with a loose asterisk", loose, "MD037"},
	{"a bare URL", "see https://example.com/runs/1 for the log", "MD034"},
	{"a www. literal", "see www.example.com for the log", "MD034"},
	{"an email address", "ask ops@example.com for the log", "MD034"},
}

// refusedBy checks that err is the lint's refusal, naming rule and the line
// of the text it is about, on a file under the issues folder.
func refusedBy(t *testing.T, what string, err error, rule string) {
	t.Helper()
	var lint *mdlint.Error
	if !errors.As(err, &lint) {
		t.Errorf("%s: %v, want the lint's refusal", what, err)
		return
	}
	if !strings.HasPrefix(lint.Path, "design/issues/I-") {
		t.Errorf("%s: the refusal names %s", what, lint.Path)
	}
	for _, f := range lint.Findings {
		if f.Rule != rule || f.Line < 1 {
			t.Errorf("%s: %+v, want %s and its line", what, f, rule)
		}
	}
	if !regexp.MustCompile(`line \d+: .*` + rule).MatchString(err.Error()) {
		t.Errorf("%s: the refusal does not name the line and %s: %v", what, rule, err)
	}
}

// I-0605, I-0613 (S-1107): an issue is not opened, bumped, or closed with
// text the project's lint rejects, wherever the text is given, and a refusal
// leaves the folder and the issue in memory as they were.
func TestTextTheLintRejectsIsRefusedAndNothingIsWritten(t *testing.T) {
	for _, c := range rejected {
		t.Run(c.name, func(t *testing.T) {
			r := lintedRepo(t)
			for what, opt := range map[string]NewOptions{
				"a new issue's title":    {Title: c.text},
				"a new issue's note":     {Title: "Slow lint", Note: c.text},
				"a new issue's evidence": {Title: "Slow lint", Impact: Impact{TimeLostPerCycle: "4h", Evidence: c.text}},
			} {
				opt.Class, opt.Now = "defect", t0
				is, err := New(r, opt)
				refusedBy(t, what, err, c.rule)
				if is != nil {
					t.Errorf("%s: a refused issue was returned: %+v", what, is)
				}
				if _, _, err := RecordOnce(r, opt); err == nil {
					t.Errorf("%s: RecordOnce wrote it", what)
				}
			}
			if got := folder(t, r); len(got) != 0 {
				t.Fatalf("a refused issue left files: %v", got)
			}

			is, err := New(r, NewOptions{Title: "Slow lint", Class: "defect", Cost: "10m", Note: "first", Now: t0})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := WriteSummary(r, t0); err != nil {
				t.Fatal(err)
			}
			files, held := folder(t, r), is.clone()
			later := t0.Add(time.Hour)
			for what, write := range map[string]func() error{
				"Bump's note":     func() error { return Bump(r, is, "S-0002", "20m", c.text, later) },
				"BumpWith's note": func() error { return BumpWith(r, is, BumpOptions{Cost: "20m", Note: c.text, Now: later}) },
				"BumpWith's evidence": func() error {
					return BumpWith(r, is, BumpOptions{Impact: Impact{TimeLostPerCycle: "4h", Evidence: c.text}, Now: later})
				},
				"Close's reason": func() error { return Close(r, is, c.text, later) },
			} {
				refusedBy(t, what, write(), c.rule)
				if is.Marshal() != held.Marshal() || is.Path != held.Path || !slices.Equal(is.written, held.written) {
					t.Errorf("%s: the refusal changed the issue in memory:\n%s", what, is.Marshal())
				}
				if got := folder(t, r); len(got) != len(files) || got[filepath.Base(is.Path)] != files[filepath.Base(is.Path)] || got[SummaryFile] != files[SummaryFile] {
					t.Errorf("%s: the refusal changed the folder: %v", what, got)
				}
			}
		})
	}
}

// The same text in a code span is written, by each writer.
func TestTextInACodeSpanIsNotRefused(t *testing.T) {
	r := lintedRepo(t)
	quoted := "only `.markdownlint.*` is read, not `https://example.com`, `www.example.com`, or `ops@example.com`"
	is, err := New(r, NewOptions{Title: quoted, Class: "defect", Note: quoted, Impact: Impact{TimeLostPerCycle: "4h", Evidence: quoted}, Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	if err := Bump(r, is, "", "", quoted, t0.Add(time.Hour)); err != nil || is.Count != 2 {
		t.Errorf("bump: %v %+v", err, is)
	}
	if err := Close(r, is, quoted, t0.Add(2*time.Hour)); err != nil || is.Status != "closed" {
		t.Errorf("close: %v %+v", err, is)
	}
	if back, err := Read(is.Path); err != nil || back.Marshal() != is.Marshal() {
		t.Errorf("the file is not the issue in memory: %v", err)
	}
}

// An issue that already holds a finding, as I-0603 did on main, is still
// bumped and closed with clean text, and still refuses more of the same.
func TestAFindingTheIssueAlreadyHoldsRefusesNothing(t *testing.T) {
	r := lintedRepo(t)
	is, err := New(r, NewOptions{Title: "Slow lint", Class: "defect", Note: "first", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	is.Body = strings.Replace(is.Body, "first", loose, 1)
	if err := is.Save(); err != nil {
		t.Fatal(err)
	}
	if err := Bump(r, is, "", "", "again", t0.Add(time.Hour)); err != nil || is.Count != 2 {
		t.Errorf("a clean bump: %v %+v", err, is)
	}
	refusedBy(t, "the same text again", Bump(r, is, "", "", loose, t0.Add(2*time.Hour)), "MD037")
	if err := Close(r, is, "fixed", t0.Add(3*time.Hour)); err != nil || is.Status != "closed" {
		t.Errorf("a clean close: %v %+v", err, is)
	}
}

// A project with no markdownlint configuration is not linted; one whose
// configuration cannot be read refuses the write, naming why.
func TestWhatIsNotLinted(t *testing.T) {
	r := repo(t)
	is, err := New(r, NewOptions{Title: "Slow lint", Class: "defect", Note: loose, Now: t0})
	if err != nil {
		t.Fatalf("no configuration: %v", err)
	}
	if err := Bump(r, is, "", "", loose, t0.Add(time.Hour)); err != nil {
		t.Errorf("no configuration: %v", err)
	}

	lintConfig(t, r, "MD013: [\n")
	files := folder(t, r)
	for what, write := range map[string]func() error{
		"new":   func() error { _, err := New(r, NewOptions{Title: "Two", Class: "defect", Now: t0}); return err },
		"bump":  func() error { return Bump(r, is, "", "", "again", t0.Add(2*time.Hour)) },
		"close": func() error { return Close(r, is, "fixed", t0.Add(2*time.Hour)) },
	} {
		err := write()
		var lint *mdlint.Error
		if err == nil || errors.As(err, &lint) || !strings.Contains(err.Error(), ".markdownlint.yaml") {
			t.Errorf("%s with a configuration that cannot be read: %v, want an error naming the file", what, err)
		}
	}
	if got := folder(t, r); len(got) != len(files) || got[filepath.Base(is.Path)] != files[filepath.Base(is.Path)] || is.Count != 2 || is.Status != "open" {
		t.Errorf("a refusal wrote something: %v %+v", got, is)
	}
}

// No writer that takes text from outside runs without a project to lint for.
func TestAWriteWithNoProjectIsRefused(t *testing.T) {
	is, err := New(repo(t), NewOptions{Title: "Slow lint", Class: "defect", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	held := is.Marshal()
	if err := Bump(nil, is, "", "", "again", t0); err == nil {
		t.Error("a bump with no project was written")
	}
	if err := Close(nil, is, "fixed", t0); err == nil {
		t.Error("a close with no project was written")
	}
	if is.Marshal() != held {
		t.Errorf("a refusal changed the issue:\n%s", is.Marshal())
	}
}

// A title is written clean, as a work item's is, and the same title given
// again finds the issue it made, or one written before titles were cleaned.
func TestATitlesTrailingPunctuationIsDropped(t *testing.T) {
	r := lintedRepo(t)
	opt := NewOptions{Title: " The lint  is slow. ", Class: "defect", Story: "S-0001", Note: "one", Now: t0}
	is, outcome, err := RecordOnce(r, opt)
	if err != nil || outcome != Opened || is.Title != "The lint is slow" || !strings.Contains(is.Body, "# I-0001 The lint is slow\n") {
		t.Fatalf("first: %v %s %+v", err, outcome, is)
	}
	opt.Note, opt.Now = "two", t0.Add(time.Hour)
	if is, outcome, err = RecordOnce(r, opt); err != nil || outcome != Bumped || is.ID != "I-0001" {
		t.Errorf("again: %v %s %+v", err, outcome, is)
	}
	opt.Project = "authstar"
	if is, outcome, err = NewOrBump(r, opt); err != nil || outcome != Bumped || is.ID != "I-0001" {
		t.Errorf("from another project: %v %s %+v", err, outcome, is)
	}
	if got := FindOpenByTitle([]*Issue{{ID: "I-0007", Title: "Old one.", Status: "open"}}, "Old one."); got == nil || got.ID != "I-0007" {
		t.Errorf("an issue written before titles were cleaned is not found: %+v", got)
	}
	for _, title := range []string{"", " ... "} {
		if _, err := New(r, NewOptions{Title: title, Class: "defect", Now: t0}); err == nil || !strings.Contains(err.Error(), "title is required") {
			t.Errorf("title %q: %v", title, err)
		}
	}
}

// summary.md holds every open issue's title, so a title that is clean in its
// own file, but not beside another issue's, is refused too: the lint wants one
// style of emphasis in a document (MD049).
func TestATitleTheLintRejectsInTheSummaryIsRefused(t *testing.T) {
	r := lintedRepo(t)
	first, err := New(r, NewOptions{Title: "Slow *lint*", Class: "defect", Cost: "5m", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := WriteSummary(r, t0); err != nil {
		t.Fatal(err)
	}
	files := folder(t, r)
	for _, cost := range []string{"1m", "1h"} { // below the first in the table, and above it
		_, err := New(r, NewOptions{Title: "Slow _check_", Class: "defect", Cost: cost, Now: t0})
		var lint *mdlint.Error
		if !errors.As(err, &lint) || lint.Path != "design/issues/"+SummaryFile || lint.Findings[0].Rule != "MD049" {
			t.Errorf("cost %s: %v, want MD049 in the summary", cost, err)
		}
	}
	if got := folder(t, r); !maps.Equal(got, files) {
		t.Errorf("a refusal changed the folder: %v", got)
	}
	if err := Close(r, first, "fixed", t0); err != nil {
		t.Fatal(err)
	}
	if _, err := New(r, NewOptions{Title: "Slow _check_", Class: "defect", Now: t0}); err != nil {
		t.Errorf("beside a closed issue: %v", err)
	}
}

// A pipe in a title ends a cell of summary.md's table, in a code span too, so
// the summary escapes it, once.
func TestTheSummaryEscapesAPipeInATitle(t *testing.T) {
	r := lintedRepo(t)
	for _, title := range []string{"Plain a | b", "In a span `new|bump`", `Escaped a \| b`, `After a backslash a \\| b`} {
		if _, err := New(r, NewOptions{Title: title, Class: "defect", Now: t0}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := WriteSummary(r, t0); err != nil {
		t.Fatal(err)
	}
	summary := folder(t, r)[SummaryFile]
	for _, want := range []string{`| Plain a \| b |`, "| In a span `new\\|bump` |", `| Escaped a \| b |`, `| After a backslash a \\\| b |`} {
		if !strings.Contains(summary, want) {
			t.Errorf("the summary lacks %s:\n%s", want, summary)
		}
	}
	if err := r.LintGuard(filepath.Join(Dir(r), SummaryFile), "", summary); err != nil {
		t.Error(err)
	}
}
