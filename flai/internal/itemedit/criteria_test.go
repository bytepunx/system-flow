package itemedit

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/check"
	"github.com/bytepunx/system-flow/flai/internal/docedit"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

const storyBody = `## Goal

Tick what was verified.

## Acceptance criteria

- [ ] flai criteria list numbers the boxes
- [x] flai criteria tick ticks them
- [ ] the dashboard ticks them too

## Tasks

- [ ] T-0001 A task
- [x] T-0002 Another

## Notes

- [ ] a box in the notes
`

// S-0282: the acceptance criteria are the boxes under their heading, nested
// ones included, numbered in document order; boxes elsewhere are not theirs.
func TestCriteriaListsTheBoxesUnderAcceptanceCriteria(t *testing.T) {
	for _, c := range []struct {
		name string
		body string
		want []Criterion
	}{
		{"a typical story", storyBody, []Criterion{
			{N: 1, Text: "flai criteria list numbers the boxes"},
			{N: 2, Text: "flai criteria tick ticks them", Ticked: true},
			{N: 3, Text: "the dashboard ticks them too"},
		}},
		{"nested boxes and a capital X", "## Acceptance criteria  \n\n- [ ] outer\n  - [X] inner\n\tnot a box\n- [x] trailing spaces  \n- [x]  two spaces is not a box\n- [ ]\n### Detail\n- [ ] under a subheading\n", []Criterion{
			{N: 1, Text: "outer"},
			{N: 2, Text: "inner", Ticked: true},
			{N: 3, Text: "trailing spaces", Ticked: true},
			{N: 4, Text: "under a subheading"},
		}},
		{"no section", "## Goal\n\n- [ ] not a criterion\n", []Criterion{}},
		{"a section without a box", "## Acceptance criteria\n\nSomething true.\n\n## Notes\n- [ ] note\n", []Criterion{}},
		{"the last section", "## Notes\n\n- [x] note\n\n## Acceptance criteria\n- [x] last", []Criterion{{N: 1, Text: "last", Ticked: true}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := Criteria(c.body)
			if got == nil || !reflect.DeepEqual(got, c.want) {
				t.Errorf("Criteria = %#v, want %#v", got, c.want)
			}
		})
	}
}

// S-0282: a tick or an untick changes the marks it names and no other byte.
func TestTickSetsTheNamedBoxesAndNothingElse(t *testing.T) {
	for _, c := range []struct {
		name         string
		body         string
		tick, untick []int
		want         string
	}{
		{"tick", storyBody, []int{1, 3}, nil,
			strings.Replace(strings.Replace(storyBody, "- [ ] flai criteria list", "- [x] flai criteria list", 1), "- [ ] the dashboard", "- [x] the dashboard", 1)},
		{"untick", storyBody, nil, []int{2},
			strings.Replace(storyBody, "- [x] flai criteria tick", "- [ ] flai criteria tick", 1)},
		{"tick and untick at once, a number twice", storyBody, []int{3, 3}, []int{2},
			strings.Replace(strings.Replace(storyBody, "- [x] flai criteria tick", "- [ ] flai criteria tick", 1), "- [ ] the dashboard", "- [x] the dashboard", 1)},
		{"ticking a ticked box leaves the body as it was", storyBody, []int{2}, nil, storyBody},
		{"a capital X ticked again stays", "## Acceptance criteria\n- [X] done\n", []int{1}, nil, "## Acceptance criteria\n- [X] done\n"},
		{"a capital X is unticked", "## Acceptance criteria\n- [X] done\n", nil, []int{1}, "## Acceptance criteria\n- [ ] done\n"},
		{"a nested box", "## Acceptance criteria\n- [ ] outer\n  - [ ] inner\n", []int{2}, nil, "## Acceptance criteria\n- [ ] outer\n  - [x] inner\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := Tick(c.body, c.tick, c.untick)
			if err != nil {
				t.Fatal(err)
			}
			if got != c.want {
				t.Errorf("Tick =\n%s\nwant\n%s", got, c.want)
			}
		})
	}
}

// S-0282: what cannot be ticked is refused as the caller's mistake, with
// what to do instead.
func TestTickRefusesWhatCannotBeTicked(t *testing.T) {
	for _, c := range []struct {
		name         string
		body         string
		tick, untick []int
		says         string
	}{
		{"no criteria", "## Goal\n\n- [ ] not a criterion\n", []int{1}, nil, "no acceptance criteria with a checkbox"},
		{"nothing to tick or untick", storyBody, nil, nil, "flai criteria list"},
		{"zero", storyBody, []int{0}, nil, "there are 3, numbered 1 to 3 as flai criteria list"},
		{"past the last", storyBody, nil, []int{4}, "no acceptance criterion 4: there are 3"},
		{"in both lists", storyBody, []int{1}, []int{1}, "both to tick and to untick"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := Tick(c.body, c.tick, c.untick)
			var inv *InvalidError
			if !errors.As(err, &inv) {
				t.Fatalf("want an InvalidError, got %q, %v", got, err)
			}
			if !strings.Contains(err.Error(), c.says) {
				t.Errorf("message %q does not say %q", err, c.says)
			}
		})
	}
}

// raceRepo is a project that lints its markdown, with an epic and under it
// story A in progress, whose criterion the tests tick, with its task, story B
// in progress, each with its narrative written, and story C ready to start.
func raceRepo(t *testing.T) (repo *workitem.Repo, a, task, b, c *workitem.Item) {
	t.Helper()
	root := t.TempDir()
	_ = os.WriteFile(filepath.Join(root, "system-flow.yaml"), []byte("version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"), 0o644)
	_ = os.WriteFile(filepath.Join(root, ".markdownlint.yaml"), []byte("default: true\nMD013: false\nMD022:\n  lines_below: 0\nMD024:\n  siblings_only: true\nMD025:\n  front_matter_title: \"\"\nMD032: false\nMD041: false\n"), 0o644)
	for _, d := range []string{"wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents", "wip/archive"} {
		_ = os.MkdirAll(filepath.Join(root, d), 0o755)
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 10, 1, 9, 0, 0, 0, time.UTC)
	create := func(typ, title, parent string) *workitem.Item {
		t.Helper()
		o := workitem.NewOptions{Type: typ, Title: title, Parent: parent, Nature: "feature", Owner: "alex", Now: at}
		if typ == workitem.Story {
			o.Body = "## Goal\n\nDo it.\n\n## Acceptance criteria\n- [ ] it works\n\n## Tasks\n\n## Notes\n"
		}
		it, err := repo.Create(o)
		if err != nil {
			t.Fatal(err)
		}
		return it
	}
	epic := create(workitem.Epic, "Epic", "")
	a = create(workitem.Story, "Story A", epic.ID)
	task = create(workitem.Task, "Task of A", a.ID)
	b = create(workitem.Story, "Story B", epic.ID)
	c = create(workitem.Story, "Story C", epic.ID)
	for _, move := range []struct {
		id string
		to []string
	}{{a.ID, []string{workitem.Ready, workitem.InProgress}}, {b.ID, []string{workitem.Ready, workitem.InProgress}}, {c.ID, []string{workitem.Ready}}} {
		for _, st := range move.to {
			s, _ := repo.Get(move.id)
			if _, err := repo.Transition(s, st, "alex", "", at); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, s := range []*workitem.Item{a, b} {
		s, _ = repo.Get(s.ID)
		if _, err := repo.OpenStream(s, workitem.StreamOptions{Agent: "claude", Now: at}); err != nil {
			t.Fatal(err)
		}
		if _, err := repo.SetStreamState(s.ID, "Working.", "- Go on.", workitem.StreamOptions{Agent: "claude", Now: at}); err != nil {
			t.Fatal(err)
		}
	}
	return repo, a, task, b, c
}

// between has another writer run write between an edit's two runs of the
// check, as another agent does in the main checkout (I-0182).
func between(t *testing.T, write func(repo *workitem.Repo)) {
	t.Helper()
	betweenItemWrite(t, write)
}

// tick ticks story's first criterion through Apply.
func tick(t *testing.T, repo *workitem.Repo, story string) (*Result, error) {
	t.Helper()
	v, err := Show(repo, story)
	if err != nil {
		t.Fatal(err)
	}
	body, err := Tick(v.Body, []int{1}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return Apply(repo, nil, story, Change{Body: &body}, Options{Hash: v.Hash, By: "alex", NoCommit: true, Now: time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)})
}

// blankLines gives the file at path three blank lines in a row, a
// markdown.MD012 finding.
func blankLines(t *testing.T, path string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(data, []byte("\n\n\nMore.\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
}

// findings is the findings of a check of repo on path with rule.
func findings(t *testing.T, repo *workitem.Repo, rule, path string) []check.Finding {
	t.Helper()
	res, err := check.Run(repo, time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	var out []check.Finding
	for _, f := range res.Findings {
		if strings.HasPrefix(f.Rule, rule) && filepath.Join(repo.Root, f.Path) == filepath.Clean(path) {
			out = append(out, f)
		}
	}
	return out
}

// I-0182, ADR-0197: a story another agent starts between a tick's two runs
// of the check brings narrative.state findings on its narrative, which a
// check scoped to the ticked story leaves out: the tick stands, with no
// warning for them.
func TestATickStandsWhenAnotherStoryStartsBetweenTheChecks(t *testing.T) {
	repo, a, _, _, c := raceRepo(t)
	between(t, func(repo *workitem.Repo) {
		s, _ := repo.Get(c.ID)
		if _, err := repo.Transition(s, workitem.InProgress, "bob", "", time.Date(2026, 10, 1, 9, 30, 0, 0, time.UTC)); err != nil {
			t.Fatal(err)
		}
		s, _ = repo.Get(c.ID)
		if _, err := repo.OpenStream(s, workitem.StreamOptions{Agent: "bob", Now: time.Date(2026, 10, 1, 9, 30, 0, 0, time.UTC)}); err != nil {
			t.Fatal(err)
		}
		// as flai story start does once the narrative is open
		items, err := repo.List(false)
		if err != nil {
			t.Fatal(err)
		}
		if err := repo.WriteIndex(items, time.Date(2026, 10, 1, 9, 30, 0, 0, time.UTC)); err != nil {
			t.Fatal(err)
		}
	})
	res, err := tick(t, repo, a.ID)
	if r, ok := docedit.IsRefused(err); ok {
		t.Fatalf("a story started meanwhile refused the tick: %+v", r.Findings)
	}
	if err != nil {
		t.Fatal(err)
	}
	narrative := repo.NarrativePath(c.ID)
	if len(findings(t, repo, "narrative.state", narrative)) == 0 {
		t.Fatal("the other story's narrative has no narrative.state finding: the test reproduces nothing")
	}
	for _, f := range res.Warnings {
		if filepath.Join(repo.Root, f.Path) == narrative {
			t.Errorf("a finding the scoped check leaves out is no warning: %+v", f)
		}
	}
	if got := Criteria(mustGet(t, repo, a.ID).Body); len(got) != 1 || !got[0].Ticked {
		t.Errorf("the criterion is not ticked: %+v", got)
	}
}

// I-0182, ADR-0197: a markdown finding on another story's task, written
// meanwhile and untracked, is outside the ticked story: the tick stands. The
// item-write rules lint only the files the tick wrote and its story's, so
// the finding is no warning either, and one that is would be marked outside
// (S-0598).
func TestATickStandsOverAFindingOnAnotherStorysTaskWrittenBetweenTheChecks(t *testing.T) {
	repo, a, _, b, _ := raceRepo(t)
	var theirs string
	between(t, func(repo *workitem.Repo) {
		task, err := repo.Create(workitem.NewOptions{Type: workitem.Task, Title: "Task of B", Parent: b.ID, Owner: "bob", Now: time.Date(2026, 10, 1, 9, 30, 0, 0, time.UTC)})
		if err != nil {
			t.Fatal(err)
		}
		theirs = task.Path
		blankLines(t, theirs)
	})
	res, err := tick(t, repo, a.ID)
	if r, ok := docedit.IsRefused(err); ok {
		t.Fatalf("another story's task written meanwhile refused the tick: %+v", r.Findings)
	}
	if err != nil {
		t.Fatal(err)
	}
	if len(findings(t, repo, "markdown.MD012", theirs)) == 0 {
		t.Fatalf("%s has no markdown.MD012 finding: the test reproduces nothing", theirs)
	}
	for _, f := range res.Warnings {
		if f.Rule == "markdown.MD012" && filepath.Join(repo.Root, f.Path) == theirs && !f.Outside {
			t.Errorf("the warning is not marked outside the story: %+v", f)
		}
	}
	if got := Criteria(mustGet(t, repo, a.ID).Body); len(got) != 1 || !got[0].Ticked {
		t.Errorf("the criterion is not ticked: %+v", got)
	}
}

// ADR-0197: a new finding inside the ticked story, here on its own task,
// still refuses the tick, and the story is left as it was.
func TestATickIsRefusedOnANewFindingInsideItsStory(t *testing.T) {
	repo, a, task, _, _ := raceRepo(t)
	was, _ := os.ReadFile(a.Path)
	between(t, func(*workitem.Repo) { blankLines(t, task.Path) })
	_, err := tick(t, repo, a.ID)
	r, ok := docedit.IsRefused(err)
	if !ok {
		t.Fatalf("want a refusal, got %v", err)
	}
	if len(r.Findings) == 0 {
		t.Error("the refusal names no finding")
	}
	for _, f := range r.Findings {
		if f.Rule != "markdown.MD012" || filepath.Join(repo.Root, f.Path) != task.Path || f.Outside {
			t.Errorf("finding: %+v", f)
		}
	}
	if now, _ := os.ReadFile(a.Path); string(now) != string(was) {
		t.Errorf("a refused tick changed the story:\n%s", now)
	}
}

// ADR-0197: an epic has no story, so an edit of one refuses a new finding
// only on a path it wrote; a finding on a story's task written meanwhile
// refuses nothing. The item-write rules do not lint that task, so it is no
// warning either, and one that is would be marked outside (S-0598).
func TestAnEpicEditStandsOverANewFindingOnAPathItDidNotWrite(t *testing.T) {
	repo, _, task, _, _ := raceRepo(t)
	epic := mustGet(t, repo, "E-0001")
	between(t, func(*workitem.Repo) { blankLines(t, task.Path) })
	title := "Epic renamed"
	res, err := Apply(repo, nil, epic.ID, Change{Title: &title}, Options{By: "alex", NoCommit: true, Now: time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatalf("a finding on a path the edit did not write refused it: %v", err)
	}
	if len(findings(t, repo, "markdown.MD012", task.Path)) == 0 {
		t.Fatalf("%s has no markdown.MD012 finding: the test reproduces nothing", task.Path)
	}
	for _, f := range res.Warnings {
		if f.Rule == "markdown.MD012" && filepath.Join(repo.Root, f.Path) == task.Path && !f.Outside {
			t.Errorf("the warning is not marked outside: %+v", f)
		}
	}
}

func mustGet(t *testing.T, repo *workitem.Repo, id string) *workitem.Item {
	t.Helper()
	it, err := repo.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	return it
}

// S-0969: a waiver records the criterion by its words, the reason, who, and
// when, leaves the body as it was, and tells agents the waivers changed; a
// new reason replaces it, unwaiving ends it, and a write drops one whose
// criterion was reworded.
func TestApplyWaivesAndUnwaivesACriterion(t *testing.T) {
	repo, a, _, _, _ := raceRepo(t)
	now := time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)
	waivers := func(e WaiversEdit, by string) (*Result, []workitem.Waiver) {
		t.Helper()
		res, err := Apply(repo, nil, a.ID, Change{Waivers: &e}, Options{By: by, Now: now, NoCommit: true})
		if err != nil {
			t.Fatal(err)
		}
		return res, mustGet(t, repo, a.ID).Waivers
	}
	body := mustGet(t, repo, a.ID).Body
	words := Criteria(body)[0].Text
	res, got := waivers(WaiversEdit{Waive: []int{1}, Reason: " the host shows it "}, "alex")
	want := []workitem.Waiver{{Criterion: words, Reason: "the host shows it", By: "alex", At: "2026-10-01T10:00:00Z"}}
	if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(res.Changed, []string{"waivers"}) {
		t.Errorf("waived: %+v, changed %v", got, res.Changed)
	}
	if after := mustGet(t, repo, a.ID).Body; after != body {
		t.Errorf("a waiver changed the body:\n%s", after)
	}
	if v, err := Show(repo, a.ID); err != nil || !reflect.DeepEqual(v.Waivers, want) || CriteriaOf(v.Body, v.Waivers, v.Evidence)[0].Waived == nil {
		t.Errorf("Show: %+v %v", v, err)
	}
	if res, _ := waivers(WaiversEdit{Waive: []int{1}, Reason: "the host shows it"}, "bea"); !res.Unchanged {
		t.Error("the same waiver again is a change")
	}
	if _, got := waivers(WaiversEdit{Waive: []int{1}, Reason: "another"}, "bea"); len(got) != 1 || got[0].Reason != "another" || got[0].By != "bea" {
		t.Errorf("waived for another reason: %+v", got)
	}
	// reworded by an edit of the body, the waiver no longer holds, and the
	// next write drops it
	reworded := strings.Replace(below(body), "- [ ] "+words, "- [ ] "+words+", twice", 1)
	if _, err := Apply(repo, nil, a.ID, Change{Body: &reworded}, Options{By: "agent", Now: now, NoCommit: true}); err != nil {
		t.Fatal(err)
	}
	it := mustGet(t, repo, a.ID)
	if CriteriaOf(it.Body, it.Waivers, it.Evidence)[0].Waived != nil {
		t.Error("a reworded criterion is still waived")
	}
	if _, got := waivers(WaiversEdit{Waive: []int{1}, Reason: "now this"}, "alex"); len(got) != 1 || got[0].Criterion != words+", twice" {
		t.Errorf("the waivers after a rewording: %+v", got)
	}
	if _, got := waivers(WaiversEdit{Unwaive: []int{1}}, "alex"); len(got) != 0 {
		t.Errorf("unwaived: %+v", got)
	}
	if res, _ := waivers(WaiversEdit{Unwaive: []int{1}}, "alex"); !res.Unchanged {
		t.Error("ending a waiver there is not is a change")
	}
}

// S-1137: a waiver keeps the thread it was decided on; the same criterion
// waived for another reason and on another thread has one waiver, with the new
// ones, on another thread alone too, and ending it removes both.
func TestApplyKeepsTheThreadOfAWaiver(t *testing.T) {
	repo, a, _, _, _ := raceRepo(t)
	now := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
	words := Criteria(mustGet(t, repo, a.ID).Body)[0].Text
	for _, c := range []struct {
		name string
		edit WaiversEdit
		want []workitem.Waiver
	}{
		{"on a thread", WaiversEdit{Waive: []int{1}, Reason: "one", Thread: "TH-0001"}, []workitem.Waiver{{Criterion: words, Reason: "one", Thread: "TH-0001"}}},
		{"another reason and thread", WaiversEdit{Waive: []int{1}, Reason: "two", Thread: "TH-0002"}, []workitem.Waiver{{Criterion: words, Reason: "two", Thread: "TH-0002"}}},
		{"another thread", WaiversEdit{Waive: []int{1}, Reason: "two", Thread: "TH-0003"}, []workitem.Waiver{{Criterion: words, Reason: "two", Thread: "TH-0003"}}},
		{"no thread", WaiversEdit{Waive: []int{1}, Reason: "two"}, []workitem.Waiver{{Criterion: words, Reason: "two"}}},
		{"ended", WaiversEdit{Unwaive: []int{1}}, nil},
	} {
		for i := range c.want {
			c.want[i].By, c.want[i].At = "delegate", "2027-01-01T10:00:00Z"
		}
		if _, err := Apply(repo, nil, a.ID, Change{Waivers: &c.edit}, Options{By: "delegate", Now: now, NoCommit: true}); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got := mustGet(t, repo, a.ID).Waivers; !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
}

// S-1137: a waiver is shown with its thread when it names one.
func TestWaivedByNamesTheThread(t *testing.T) {
	w := workitem.Waiver{Reason: "r", By: "delegate", At: "2027-01-01T10:00:00Z"}
	if got := WaivedBy(w); got != "waived by delegate at 2027-01-01T10:00:00Z: r" {
		t.Errorf("with no thread: %q", got)
	}
	w.Thread = "TH-0001"
	if got := WaivedBy(w); got != "waived by delegate at 2027-01-01T10:00:00Z: r (TH-0001)" {
		t.Errorf("with a thread: %q", got)
	}
}

// S-0969: what cannot be waived is the caller's mistake, and writes nothing.
func TestApplyRefusesAWaiverItCannotRecord(t *testing.T) {
	story := func() *workitem.Item { return &workitem.Item{ID: "S-0001", Type: workitem.Story, Body: storyBody} }
	for name, c := range map[string]struct {
		it   *workitem.Item
		edit WaiversEdit
		want string
	}{
		"no such number":   {story(), WaiversEdit{Waive: []int{4}, Reason: "r"}, "there is no acceptance criterion 4: there are 3"},
		"a ticked one":     {story(), WaiversEdit{Waive: []int{1, 2}, Reason: "r"}, "acceptance criterion 2 is ticked"},
		"no reason":        {story(), WaiversEdit{Waive: []int{1}, Reason: "  "}, "a waiver needs a reason"},
		"a reason of two":  {story(), WaiversEdit{Waive: []int{1}, Reason: "a\nb"}, "one line"},
		"no thread's ID":   {story(), WaiversEdit{Waive: []int{1}, Reason: "r", Thread: "th-1"}, "names the thread it was decided on by its ID"},
		"no number":        {story(), WaiversEdit{}, "name the acceptance criteria"},
		"both":             {story(), WaiversEdit{Waive: []int{1}, Unwaive: []int{1}, Reason: "r"}, "both to waive and to unwaive"},
		"a task":           {&workitem.Item{ID: "T-0001", Type: workitem.Task, Body: storyBody}, WaiversEdit{Waive: []int{1}, Reason: "r"}, "only a story's"},
		"without criteria": {&workitem.Item{ID: "S-0001", Type: workitem.Story}, WaiversEdit{Waive: []int{1}, Reason: "r"}, "no acceptance criteria"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := applyWaivers(c.it, c.edit, "alex", "2026-10-01T10:00:00Z")
			var inv *InvalidError
			if !errors.As(err, &inv) || !strings.Contains(inv.Error(), c.want) || len(c.it.Waivers) != 0 {
				t.Errorf("err %v, waivers %+v, want %q", err, c.it.Waivers, c.want)
			}
		})
	}
}

// S-1064: a ticked criterion gives its evidence and an unticked one none,
// whatever the evidence holds.
func TestCriteriaOfGivesATickedCriterionsEvidence(t *testing.T) {
	ev := []workitem.Evidence{
		{Criterion: "flai criteria tick ticks them", Commit: "abc", Files: []string{"a.go"}, Test: "flai test"},
		{Criterion: "flai criteria list numbers the boxes", Commit: "abc", Files: []string{"a.go"}, Test: "flai test"},
	}
	got := CriteriaOf(storyBody, nil, ev)
	if got[1].Evidence == nil || got[1].Evidence.Commit != "abc" || got[0].Evidence != nil || got[2].Evidence != nil {
		t.Errorf("CriteriaOf = %+v", got)
	}
}

// S-1074: a waived criterion keeps its waiver once it is ticked, beside its
// evidence; one with no waiver, and one reworded since its waiver, have none.
func TestCriteriaOfGivesATickedCriterionsWaiver(t *testing.T) {
	words := Criteria(storyBody)
	waivers := []workitem.Waiver{
		{Criterion: words[0].Text, Reason: "r", By: "alex", At: "2026-12-28T20:00:00Z"},
		{Criterion: words[1].Text, Reason: "r", By: "alex", At: "2026-12-28T20:00:00Z"},
		{Criterion: words[2].Text + ", as it was", Reason: "r", By: "alex", At: "2026-12-28T20:00:00Z"},
	}
	ev := []workitem.Evidence{{Criterion: words[1].Text, Commit: "abc", Files: []string{"a.go"}, Test: "flai test"}}
	got := CriteriaOf(storyBody, waivers, ev)
	if got[0].Ticked || got[0].Waived == nil || !got[1].Ticked || got[1].Waived == nil || got[1].Evidence == nil || got[2].Waived != nil {
		t.Errorf("CriteriaOf = %+v", got)
	}
	for _, c := range Criteria(storyBody) {
		if c.Waived != nil {
			t.Errorf("a criterion with no waiver is waived: %+v", c)
		}
	}
}

// S-1064: ApplyEvidence records each named criterion's evidence by its words,
// replaces it on a second tick, keeps it when a criterion is added above, and
// drops it once the criterion is unticked; a criterion the operator ticked
// keeps none.
func TestApplyEvidenceRecordsReplacesAndDrops(t *testing.T) {
	at := "2026-12-28T20:00:00Z"
	body, err := Tick(storyBody, []int{1}, nil)
	if err != nil {
		t.Fatal(err)
	}
	it := &workitem.Item{ID: "S-0001", Type: workitem.Story, Body: body}
	apply := func(entries map[int]workitem.Evidence) bool {
		t.Helper()
		changed, err := ApplyEvidence(it, entries, "S-0001", at)
		if err != nil {
			t.Fatal(err)
		}
		return changed
	}
	first := workitem.Evidence{Commit: "abc", Files: []string{"flai/a.go"}, Test: "flai test flai"}
	if !apply(map[int]workitem.Evidence{1: first}) {
		t.Error("the first evidence is not a change")
	}
	want := []workitem.Evidence{{Criterion: "flai criteria list numbers the boxes", Commit: "abc", Files: []string{"flai/a.go"}, Test: "flai test flai", By: "S-0001", At: at}}
	if !reflect.DeepEqual(it.Evidence, want) {
		t.Errorf("evidence %+v", it.Evidence)
	}
	if apply(map[int]workitem.Evidence{1: first}) {
		t.Error("the same evidence again is a change")
	}
	if !apply(map[int]workitem.Evidence{1: {Commit: "def", Files: []string{"flai/b.go"}, Test: "flai test flai"}}) || len(it.Evidence) != 1 || it.Evidence[0].Commit != "def" {
		t.Errorf("a second tick did not replace the evidence: %+v", it.Evidence)
	}
	if c := CriteriaOf(it.Body, nil, it.Evidence); c[1].Evidence != nil {
		t.Errorf("the operator's tick has evidence: %+v", c[1])
	}
	it.Body = strings.Replace(it.Body, "## Acceptance criteria\n\n", "## Acceptance criteria\n\n- [ ] a new first\n", 1)
	if apply(nil) || CriteriaOf(it.Body, nil, it.Evidence)[1].Evidence == nil {
		t.Errorf("a criterion added above moved the evidence: %+v", it.Evidence)
	}
	if it.Body, err = Tick(it.Body, nil, []int{2}); err != nil {
		t.Fatal(err)
	}
	if !apply(nil) || len(it.Evidence) != 0 {
		t.Errorf("an untick kept the evidence: %+v", it.Evidence)
	}
}

// S-1064: evidence ApplyEvidence cannot record is the caller's mistake, and
// leaves the item as it was.
func TestApplyEvidenceRefusesWhatItCannotRecord(t *testing.T) {
	good := workitem.Evidence{Commit: "abc", Files: []string{"flai/a.go"}, Test: "flai test flai"}
	for name, c := range map[string]struct {
		typ     string
		entries map[int]workitem.Evidence
		want    string
	}{
		"no box":             {workitem.Story, map[int]workitem.Evidence{9: good}, "there is no acceptance criterion 9"},
		"an unticked box":    {workitem.Story, map[int]workitem.Evidence{1: good}, "acceptance criterion 1 is not ticked"},
		"no commit":          {workitem.Story, map[int]workitem.Evidence{2: {Files: good.Files, Test: good.Test}}, "criterion 2's evidence.commit is required"},
		"no file":            {workitem.Story, map[int]workitem.Evidence{2: {Commit: "abc", Test: good.Test}}, "criterion 2's evidence.files is required"},
		"a task, no formula": {workitem.Story, map[int]workitem.Evidence{2: {Task: "T-0001"}}, "task is only for a story with formula"},
		"an epic":            {workitem.Epic, map[int]workitem.Evidence{2: good}, "only a story's acceptance criteria carry evidence"},
	} {
		t.Run(name, func(t *testing.T) {
			it := &workitem.Item{ID: "S-0001", Type: c.typ, Body: storyBody}
			changed, err := ApplyEvidence(it, c.entries, "S-0001", "2026-12-28T20:00:00Z")
			if err == nil || changed || !strings.Contains(err.Error(), c.want) || it.Evidence != nil {
				t.Errorf("ApplyEvidence = %v, %v, evidence %+v; want %q", changed, err, it.Evidence, c.want)
			}
		})
	}
}

// S-1064: an edit of the body that rewords a ticked criterion drops its
// evidence, and one that adds a criterion above it does not.
func TestApplyDropsTheEvidenceOfARewordedCriterion(t *testing.T) {
	repo, a, _, _, _ := raceRepo(t)
	now := time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)
	edit := func(from, to string) *workitem.Item {
		t.Helper()
		body := strings.Replace(below(mustGet(t, repo, a.ID).Body), from, to, 1)
		if _, err := Apply(repo, nil, a.ID, Change{Body: &body}, Options{By: "agent", Now: now, NoCommit: true}); err != nil {
			t.Fatal(err)
		}
		return mustGet(t, repo, a.ID)
	}
	it := edit("- [ ] it works", "- [x] it works")
	it.Evidence = []workitem.Evidence{{Criterion: "it works", Commit: "abc", Files: []string{"flai/a.go"}, Test: "flai test flai", By: "S-0002", At: "2026-10-01T09:30:00Z"}}
	if err := repo.Save(it); err != nil {
		t.Fatal(err)
	}
	if it := edit("- [x] it works", "- [ ] first\n- [x] it works"); len(it.Evidence) != 1 {
		t.Errorf("a criterion added above dropped the evidence: %+v", it.Evidence)
	}
	if it := edit("- [x] it works", "- [x] it works, reworded"); len(it.Evidence) != 0 {
		t.Errorf("a reworded criterion kept its evidence: %+v", it.Evidence)
	}
}

// S-1064, ADR-0404 §2: a tick and its evidence are one write through Apply;
// ticking the ticked criterion again with new evidence replaces it and is a
// change, the same evidence again is none, an untick drops it, and evidence
// for an unticked criterion is refused and writes nothing.
func TestApplyTicksWithEvidenceInOneWrite(t *testing.T) {
	repo, a, _, _, _ := raceRepo(t)
	now := time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)
	tickEvApply := func(ev workitem.Evidence) *Result {
		t.Helper()
		v, err := Show(repo, a.ID)
		if err != nil {
			t.Fatal(err)
		}
		body, err := Tick(v.Body, []int{1}, nil)
		if err != nil {
			t.Fatal(err)
		}
		res, err := Apply(repo, nil, a.ID, Change{Body: &body, Evidence: &EvidenceEdit{Entries: map[int]workitem.Evidence{1: ev}}}, Options{By: "S-0002", Now: now, NoCommit: true})
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	first := workitem.Evidence{Commit: "abc", Files: []string{"flai/a.go"}, Test: "flai test flai"}
	res := tickEvApply(first)
	it := mustGet(t, repo, a.ID)
	want := []workitem.Evidence{{Criterion: "it works", Commit: "abc", Files: []string{"flai/a.go"}, Test: "flai test flai", By: "S-0002", At: "2026-10-01T10:00:00Z"}}
	if !reflect.DeepEqual(res.Changed, []string{"criteria", "evidence"}) || !reflect.DeepEqual(it.Evidence, want) || !strings.Contains(it.Body, "- [x] it works\n") {
		t.Errorf("the tick with evidence: changed %v, evidence %+v\n%s", res.Changed, it.Evidence, it.Body)
	}
	second := workitem.Evidence{Commit: "def", Files: []string{"flai/b.go"}, Test: "TestB"}
	if res := tickEvApply(second); res.Unchanged || !reflect.DeepEqual(res.Changed, []string{"evidence"}) {
		t.Errorf("a tick again with new evidence: %+v", res)
	}
	if it := mustGet(t, repo, a.ID); len(it.Evidence) != 1 || it.Evidence[0].Commit != "def" || it.Evidence[0].Test != "TestB" {
		t.Errorf("the new evidence did not replace the old: %+v", it.Evidence)
	}
	if res := tickEvApply(second); !res.Unchanged {
		t.Errorf("the same evidence again is a change: %+v", res)
	}
	v, _ := Show(repo, a.ID)
	body, _ := Tick(v.Body, nil, []int{1})
	if _, err := Apply(repo, nil, a.ID, Change{Body: &body}, Options{By: "S-0002", Now: now, NoCommit: true}); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(a.Path)
	if it := mustGet(t, repo, a.ID); len(it.Evidence) != 0 {
		t.Errorf("the untick kept the evidence: %+v", it.Evidence)
	}
	if _, err := Apply(repo, nil, a.ID, Change{Evidence: &EvidenceEdit{Entries: map[int]workitem.Evidence{1: first}}}, Options{By: "S-0002", Now: now, NoCommit: true}); err == nil || !strings.Contains(err.Error(), "acceptance criterion 1 is not ticked") {
		t.Errorf("evidence for an unticked criterion: %v", err)
	}
	if after, _ := os.ReadFile(a.Path); string(after) != string(before) {
		t.Errorf("the refused evidence wrote the story:\n%s", after)
	}
}

// tickEvGit is a runner with no git on its path.
type tickEvGit struct{ ran int }

func (g *tickEvGit) Run(string, string, ...string) (string, error) {
	g.ran++
	return "", errors.New("no git")
}

func (g *tickEvGit) RunInput(string, string, string, ...string) (string, error) {
	g.ran++
	return "", errors.New("no git")
}

func (g *tickEvGit) LookPath(name string) (string, error) { return "", errors.New(name + " not found") }

// S-1064, ADR-0404 §2: a commit is resolved to its full hash in the story's
// worktree, and one its git does not know is refused naming it and the
// story's branch; without a runner, a worktree, or git, it is kept as given.
func TestResolveCommitInTheStorysWorktree(t *testing.T) {
	repo, a, _, _, _ := raceRepo(t)
	r := execx.System{}
	if got, err := ResolveCommit(r, repo, a.ID, "HEAD"); err != nil || got != "HEAD" {
		t.Errorf("no worktree: %q %v", got, err)
	}
	wt := repo.WorktreePath(a.ID)
	if err := os.MkdirAll(wt, 0o755); err != nil {
		t.Fatal(err)
	}
	if got, err := ResolveCommit(nil, repo, a.ID, " abc "); err != nil || got != "abc" {
		t.Errorf("no runner: %q %v", got, err)
	}
	noGit := &tickEvGit{}
	if got, err := ResolveCommit(noGit, repo, a.ID, "abc"); err != nil || got != "abc" || noGit.ran != 0 {
		t.Errorf("no git: %q %v, ran %d", got, err, noGit.ran)
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	for _, args := range [][]string{{"init", "-q", "-b", "story/" + a.ID}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "one"}} {
		if out, err := r.Run(wt, "git", args...); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	head, err := r.Run(wt, "git", "rev-parse", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	head = strings.TrimSpace(head)
	for _, rev := range []string{"HEAD", head[:9], head} {
		if got, err := ResolveCommit(r, repo, a.ID, rev); err != nil || got != head {
			t.Errorf("%s: %q %v, want %s", rev, got, err, head)
		}
	}
	for _, rev := range []string{"nope", "HEAD~5", "-x"} {
		got, err := ResolveCommit(r, repo, a.ID, rev)
		var inv *InvalidError
		if !errors.As(err, &inv) || !strings.Contains(err.Error(), `"`+rev+`"`) || !strings.Contains(err.Error(), "story/"+a.ID) || got != "" {
			t.Errorf("%s: %q %v", rev, got, err)
		}
	}
}

// S-1064: a criterion's evidence reads with its commit's short hash.
func TestEvidencedBy(t *testing.T) {
	e := workitem.Evidence{Commit: strings.Repeat("a", 40), Files: []string{"a.go", "b.go"}, Test: "TestA", By: "S-0001", At: "2026-12-28T20:00:00Z"}
	if got := EvidencedBy(e); got != "evidence by S-0001 at 2026-12-28T20:00:00Z: commit aaaaaaaaaaaa, files a.go, b.go, test: TestA" {
		t.Errorf("EvidencedBy = %q", got)
	}
	if got := EvidencedBy(workitem.Evidence{Task: "T-0001", By: "flai", At: "2026-12-28T20:00:00Z"}); got != "evidence by flai at 2026-12-28T20:00:00Z: task T-0001" {
		t.Errorf("a task's: %q", got)
	}
}
