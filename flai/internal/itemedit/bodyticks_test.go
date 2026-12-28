package itemedit

import (
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

// S-1064, ADR-0404 §3: what an edit of the body ticks is the criteria it
// leaves ticked whose words were not ticked before, by their numbers after.
func TestNewTicks(t *testing.T) {
	const before = "## Acceptance criteria\n- [x] one\n- [ ] two\n- [x] three\n\n## Notes\n- [ ] a note\n"
	for name, c := range map[string]struct {
		after string
		want  []int
	}{
		"unchanged":             {before, nil},
		"ticked by hand":        {strings.Replace(before, "- [ ] two", "- [x] two", 1), []int{2}},
		"a ticked one reworded": {strings.Replace(before, "- [x] three", "- [x] three, reworded", 1), []int{3}},
		"added ticked":          {strings.Replace(before, "- [x] three", "- [x] three\n- [X] four", 1), []int{4}},
		"unticked":              {strings.Replace(before, "- [x] one", "- [ ] one", 1), nil},
		"moved about":           {"## Acceptance criteria\n- [ ] two\n- [x] three\n- [x] one\n", nil},
		"ticked twice":          {strings.Replace(before, "- [ ] two", "- [x] one", 1), []int{2}},
		"a box in the notes":    {strings.Replace(before, "- [ ] a note", "- [x] a note", 1), nil},
	} {
		t.Run(name, func(t *testing.T) {
			if got := newTicks(before, c.after); !reflect.DeepEqual(got, c.want) {
				t.Errorf("newTicks = %v, want %v", got, c.want)
			}
		})
	}
}

// S-1064, ADR-0404 §3: with RefuseTicks, an edit of a story's body that ticks
// a criterion by hand, or rewords a ticked one, is refused, naming the
// criterion and criteria_tick, and writes nothing; unticking, and editing
// other text with the ticks kept, are written; without it a tick is written.
func TestApplyRefusesABodyThatTicks(t *testing.T) {
	repo, a, _, _, _ := raceRepo(t)
	now := time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)
	bodyTickApply := func(from, to string, refuse bool) error {
		t.Helper()
		body := strings.Replace(below(mustGet(t, repo, a.ID).Body), from, to, 1)
		_, err := Apply(repo, nil, a.ID, Change{Body: &body}, Options{By: "S-0002", Now: now, NoCommit: true, RefuseTicks: refuse})
		return err
	}
	bodyTickRefused := func(name, from, to, want string) {
		t.Helper()
		before, _ := os.ReadFile(a.Path)
		err := bodyTickApply(from, to, true)
		var inv *InvalidError
		if err == nil || !errors.As(err, &inv) {
			t.Fatalf("%s: not refused as a rule: %v", name, err)
		}
		for _, w := range []string{want, "a tick carries evidence", "criteria_tick", "flai criteria tick " + a.ID, "--commit <rev> --file <path> --test", "nothing was changed"} {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("%s: the refusal lacks %q: %v", name, w, err)
			}
		}
		if after, _ := os.ReadFile(a.Path); string(after) != string(before) {
			t.Errorf("%s: the refused edit wrote the story:\n%s", name, after)
		}
	}
	bodyTickRefused("ticked by hand", "- [ ] it works", "- [x] it works", "acceptance criterion 1 ticked")
	bodyTickRefused("two ticked", "- [ ] it works", "- [x] it works\n- [x] it is fast", "acceptance criteria 1 and 2 ticked")

	// the operator's edit, or criteria tick's, which do not set it
	if err := bodyTickApply("- [ ] it works", "- [x] it works", false); err != nil {
		t.Fatalf("without RefuseTicks: %v", err)
	}
	bodyTickRefused("a ticked one reworded", "- [x] it works", "- [x] it works well", "acceptance criterion 1 ticked")
	if err := bodyTickApply("Do it.", "Do it well.", true); err != nil {
		t.Errorf("other text with the tick kept: %v", err)
	}
	if err := bodyTickApply("- [x] it works", "- [ ] first\n- [x] it works", true); err != nil {
		t.Errorf("a criterion added above the ticked one: %v", err)
	}
	if err := bodyTickApply("- [x] it works", "- [ ] it works", true); err != nil {
		t.Errorf("unticking: %v", err)
	}
	if it := mustGet(t, repo, a.ID); !strings.Contains(it.Body, "Do it well.") || !strings.Contains(it.Body, "- [ ] first\n- [ ] it works\n") {
		t.Errorf("the edits allowed were not written:\n%s", it.Body)
	}
}
