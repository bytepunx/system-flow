package workitem

import (
	"reflect"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/workflow"
)

// S-1064: a story's evidence reads and writes back byte for byte, after its
// waivers, with a key a later flai wrote kept after it as it was.
func TestEvidenceRoundTrip(t *testing.T) {
	doc := plannedHead + "formula: release\n" +
		"waivers:\n  - criterion: two\n    reason: only the cluster shows it\n    by: alex\n    at: 2026-12-15T20:00:00Z\n" +
		"evidence:\n" +
		"  - criterion: \"the board: shows `it`, live\"\n    commit: 38d3eafc1aa\n    files: [flai/a.go, docs/b c.md, \"a,b.md\"]\n    test: flai test flai/internal/workitem\n    by: S-0001\n    at: 2026-12-28T20:00:00Z\n" +
		"  - criterion: three\n    task: T-0002\n    by: flai\n    at: 2026-12-28T20:01:00Z\n" +
		"later:\n  - key: value\n" +
		"---\n\n# S-0001 S\n"
	it, err := ParseItem(doc)
	if err != nil {
		t.Fatal(err)
	}
	want := []Evidence{
		{Criterion: waivedCriterion, Commit: "38d3eafc1aa", Files: []string{"flai/a.go", "docs/b c.md", "a,b.md"}, Test: "flai test flai/internal/workitem", By: "S-0001", At: "2026-12-28T20:00:00Z"},
		{Criterion: "three", Task: "T-0002", By: "flai", At: "2026-12-28T20:01:00Z"},
	}
	if !reflect.DeepEqual(it.Evidence, want) || len(it.Unknown) != 1 || it.Unknown[0].Name != "later" {
		t.Errorf("evidence %+v, unknown %+v", it.Evidence, it.Unknown)
	}
	if err := it.Validate(); err != nil {
		t.Error(err)
	}
	if got := it.Marshal(); got != doc {
		t.Errorf("wrote back:\n%s\nwant:\n%s", got, doc)
	}
	c := it.clone()
	c.Evidence[0].Files[0] = "another"
	if it.Evidence[0].Files[0] != "flai/a.go" {
		t.Error("a clone shares its evidence's files with the item")
	}
}

// S-1064: evidence names its criterion and either a commit, files, and a test
// or, on a formula's instance, a task; files are paths from the repository
// root; and only a story carries it.
func TestValidateRefusesBadEvidence(t *testing.T) {
	good := Evidence{Criterion: "it works", Commit: "abc123", Files: []string{"flai/a.go"}, Test: "flai test flai", By: "S-0001", At: "2026-12-28T20:00:00Z"}
	for _, c := range []struct {
		name   string
		change func(*Item)
		want   string
	}{
		{"no criterion", func(it *Item) { it.Evidence[0].Criterion = " " }, "evidence[0].criterion is required"},
		{"no commit", func(it *Item) { it.Evidence[0].Commit = "" }, "evidence[0].commit is required"},
		{"a commit of words", func(it *Item) { it.Evidence[0].Commit = "the last one" }, "evidence[0].commit \"the last one\" is not one revision"},
		{"no file", func(it *Item) { it.Evidence[0].Files = nil }, "evidence[0].files is required"},
		{"an absolute file", func(it *Item) { it.Evidence[0].Files = []string{"/etc/passwd"} }, "evidence[0].files[0] \"/etc/passwd\" is not a path from the repository root"},
		{"a file outside", func(it *Item) { it.Evidence[0].Files = []string{"flai/../../x"} }, "evidence[0].files[0] \"flai/../../x\" is not a path"},
		{"an empty file", func(it *Item) { it.Evidence[0].Files = []string{"a", " "} }, "evidence[0].files[1]"},
		{"no test", func(it *Item) { it.Evidence[0].Test = "" }, "evidence[0].test is required"},
		{"a test of lines", func(it *Item) { it.Evidence[0].Test = "a\nb" }, "evidence[0].test is more than one line"},
		{"nobody ticked it", func(it *Item) { it.Evidence[0].By = "" }, "evidence[0].by is required"},
		{"no time", func(it *Item) { it.Evidence[0].At = "today" }, "evidence[0].at \"today\" is not a UTC timestamp"},
		{"a task without a formula", func(it *Item) {
			it.Evidence[0] = Evidence{Criterion: "it works", Task: "T-0002", By: "flai", At: good.At}
		}, "evidence[0].task is only for a story with formula"},
		{"an epic carries it", func(it *Item) { it.ID, it.Type, it.Parent = "E-0001", Epic, "" }, "evidence is for stories, and this is an epic"},
		{"a task that is not one", func(it *Item) {
			it.Formula = "release"
			it.Evidence[0] = Evidence{Criterion: "it works", Task: "S-0002", By: "flai", At: good.At}
		}, "evidence[0].task \"S-0002\" is not a task's ID"},
		{"a task beside a commit", func(it *Item) {
			it.Formula = "release"
			it.Evidence[0].Task = "T-0002"
		}, "evidence[0].task stands in place of the commit, the files, and the test"},
	} {
		t.Run(c.name, func(t *testing.T) {
			it, err := ParseItem(plannedHead + "---\n\n# S-0001 S\n")
			if err != nil {
				t.Fatal(err)
			}
			it.Evidence = []Evidence{good}
			if err := it.Validate(); err != nil {
				t.Fatalf("good evidence: %v", err)
			}
			c.change(it)
			if err := it.Validate(); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Validate = %v, want %q", err, c.want)
			}
		})
	}
}

// S-1064: a formula's instance may name a step's task in place of a commit,
// files, and a test.
func TestValidateTakesATaskOnAFormulasInstance(t *testing.T) {
	it, err := ParseItem(plannedHead + "formula: release\n---\n\n# S-0001 S\n")
	if err != nil {
		t.Fatal(err)
	}
	it.Evidence = []Evidence{{Criterion: "it works", Task: "T-0002", By: "flai", At: "2026-12-28T20:00:00Z"}}
	if err := it.Validate(); err != nil {
		t.Error(err)
	}
}

// S-1064: evidence lives while its words are a ticked criterion: unticking or
// rewording the criterion ends it, and adding another above it does not.
func TestLiveEvidenceKeepsOnlyTickedCriterions(t *testing.T) {
	ev := []Evidence{{Criterion: "one"}, {Criterion: "two"}, {Criterion: "three"}}
	body := "## Acceptance criteria\n\n- [ ] new above\n- [x] one\n- [ ] two\n- [X] three, reworded\n\n## Notes\n\n- [x] three\n"
	if got := LiveEvidence(ev, body); len(got) != 1 || got[0].Criterion != "one" {
		t.Errorf("LiveEvidence = %+v", got)
	}
	if e := EvidenceOf(ev, "two"); e == nil || e.Criterion != "two" || EvidenceOf(ev, "three, reworded") != nil {
		t.Error("EvidenceOf does not go by the criterion's words")
	}
}

// S-1064 criterion 1, ADR-0404 §5: a tick keeps an entry naming a task only
// while the task is one of the story's and is done or cancelled.
func TestTaskEvidenceRefusalNamesATaskNotTheStorysOrNotDone(t *testing.T) {
	items := []*Item{
		{ID: "T-0002", Type: Task, Parent: "S-0001", Status: "done"},
		{ID: "T-0003", Type: Task, Parent: "S-0001", Status: "cancelled"},
		{ID: "T-0004", Type: Task, Parent: "S-0001", Status: "in-progress"},
		{ID: "T-0005", Type: Task, Parent: "S-0009", Status: "done"},
	}
	wf := workflow.Baseline()
	held := map[int]Evidence{1: {Task: "T-0002"}, 2: {Task: "T-0003"}, 3: {Commit: "abc"}}
	if why := TaskEvidenceRefusal(wf, items, "S-0001", held); why != "" {
		t.Errorf("done and cancelled tasks of the story: %q, want none", why)
	}
	for _, c := range []struct {
		name string
		task string
		want string
	}{
		{"another story's task", "T-0005", "criterion 2's evidence names task T-0005, which is not one of S-0001's tasks"},
		{"no such task", "T-0099", "names task T-0099, which is not one of S-0001's tasks"},
		{"a task not done", "T-0004", "criterion 2's evidence names task T-0004, which is in-progress, not done or cancelled"},
	} {
		got := TaskEvidenceRefusal(wf, items, "S-0001", map[int]Evidence{1: {Task: "T-0002"}, 2: {Task: c.task}})
		if !strings.Contains(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}
