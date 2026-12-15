package workitem

import (
	"reflect"
	"strings"
	"testing"
)

const waivedCriterion = "the board: shows `it`, live"

// S-0969: a story's waivers read and write back byte for byte, after formula,
// the last key.
func TestWaiversRoundTrip(t *testing.T) {
	doc := plannedHead + "formula: release\nwaivers:\n  - criterion: \"the board: shows `it`, live\"\n    reason: only the cluster shows it\n    by: alex\n    at: 2026-12-15T20:00:00Z\n---\n\n# S-0001 S\n"
	it, err := ParseItem(doc)
	if err != nil {
		t.Fatal(err)
	}
	want := []Waiver{{Criterion: waivedCriterion, Reason: "only the cluster shows it", By: "alex", At: "2026-12-15T20:00:00Z"}}
	if !reflect.DeepEqual(it.Waivers, want) || len(it.Unknown) != 0 {
		t.Errorf("waivers %+v, unknown %+v", it.Waivers, it.Unknown)
	}
	if err := it.Validate(); err != nil {
		t.Error(err)
	}
	if got := it.Marshal(); got != doc {
		t.Errorf("wrote back:\n%s\nwant:\n%s", got, doc)
	}
	c := it.clone()
	c.Waivers[0].Reason = "another"
	if it.Waivers[0].Reason != want[0].Reason {
		t.Error("a clone shares its waivers with the item")
	}
}

// S-0969: a waiver says what it waives, why, who waived it, and when, and only
// a story carries one.
func TestValidateRefusesABadWaiver(t *testing.T) {
	good := Waiver{Criterion: "it works", Reason: "seen on the host only", By: "alex", At: "2026-12-15T20:00:00Z"}
	for name, c := range map[string]struct {
		change func(*Item)
		want   string
	}{
		"no criterion":       {func(it *Item) { it.Waivers[0].Criterion = " " }, "waivers[0].criterion is required"},
		"no reason":          {func(it *Item) { it.Waivers[0].Reason = "" }, "waivers[0].reason is required"},
		"a reason of lines":  {func(it *Item) { it.Waivers[0].Reason = "a\nb" }, "waivers[0].reason is more than one line"},
		"nobody waived it":   {func(it *Item) { it.Waivers[0].By = "" }, "waivers[0].by is required"},
		"no time":            {func(it *Item) { it.Waivers[0].At = "today" }, "waivers[0].at \"today\" is not a UTC timestamp"},
		"an epic carries it": {func(it *Item) { it.ID, it.Type, it.Parent = "E-0001", Epic, "" }, "waivers are for stories, and this is an epic"},
	} {
		t.Run(name, func(t *testing.T) {
			it, err := ParseItem(plannedHead + "---\n\n# S-0001 S\n")
			if err != nil {
				t.Fatal(err)
			}
			it.Waivers = []Waiver{good}
			if err := it.Validate(); err != nil {
				t.Fatalf("a good waiver: %v", err)
			}
			c.change(it)
			if err := it.Validate(); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Validate = %v, want %q", err, c.want)
			}
		})
	}
}

// S-0969: a waiver is found by its criterion's exact words, so rewording the
// criterion ends it.
func TestLiveWaiversDropsARewordedCriterions(t *testing.T) {
	ws := []Waiver{{Criterion: "one"}, {Criterion: "two"}}
	body := "## Acceptance criteria\n\n- [ ] one\n- [ ] two, reworded\n\n## Notes\n\n- [ ] two\n"
	if got := LiveWaivers(ws, body); len(got) != 1 || got[0].Criterion != "one" {
		t.Errorf("LiveWaivers = %+v", got)
	}
	if WaiverOf(ws, "one") == nil || WaiverOf(ws, "two, reworded") != nil {
		t.Error("WaiverOf does not go by the criterion's words")
	}
}

// S-0969: lines that end in a carriage return hide no criterion from the move
// to review.
func TestBoxesReadsLinesThatEndInACarriageReturn(t *testing.T) {
	body := "# S\r\n\r\n## Acceptance criteria\r\n\r\n- [x] one\r\n- [ ] two\r\n\r\n## Notes\r\n\r\n- [ ] three\r\n"
	got := Boxes(body)
	if len(got) != 2 || !got[0].Ticked || got[1].Ticked || got[1].Text != "two" || body[got[1].At] != ' ' {
		t.Errorf("Boxes = %+v", got)
	}
}
