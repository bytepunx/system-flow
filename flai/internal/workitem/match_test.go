package workitem

import (
	"slices"
	"testing"
)

// S-0971: the board's search matches each word typed anywhere in an item's
// markdown file, or in the ID or title of an item linked to it.
func TestMatchIDs(t *testing.T) {
	item := func(id, typ, parent, title, body string) *Item {
		return &Item{ID: id, Type: typ, Parent: parent, Title: title, Nature: "feature", Status: "ready", Body: body}
	}
	items := []*Item{
		item("E-0001", Epic, "", "Harbour", "\n# E-0001 Harbour\n\n## Goal\n\nShips moor.\n"),
		item("S-0001", Story, "E-0001", `The "north" berths: widened`, "\n# S-0001\n\n## Goal\n\nDredge the channel.\n\n## Notes\n\nAfter S-0002, see the pilot's chart.\n"),
		item("S-0002", Story, "E-0001", "Cranes", "\n# S-0002 Cranes\n\n## Goal\n\nLift 40% more.\n"),
		item("S-0003", Story, "", "Lighthouse", "\n# S-0003 Lighthouse\n\n## Goal\n\nA lamp.\n"),
		item("T-0001", Task, "S-0001", "Survey the silt", "\n# T-0001\n\n## Work\n\nSound the depth.\n"),
	}
	items[3].Tags = []string{"beacon"}
	for _, tc := range []struct {
		name, query string
		want        []string
	}{
		{"its ID, its epic's and its task's cards too", "s-0001", []string{"E-0001", "S-0001", "T-0001"}},
		{"part of a word in the title, ignoring case", "LIGHTH", []string{"S-0003"}},
		{"a title the front matter escapes", `"north"`, []string{"E-0001", "S-0001", "T-0001"}},
		{"the body", "dredge", []string{"S-0001"}},
		{"the notes, and a story they name", "S-0002", []string{"E-0001", "S-0001", "S-0002"}},
		{"the front matter", "beacon", []string{"S-0003"}},
		{"a story by its task's ID", "T-0001", []string{"S-0001", "T-0001"}},
		{"a story by its task's title", "silt", []string{"S-0001", "T-0001"}},
		{"not a story by its task's body", "sound", []string{"T-0001"}},
		{"every word, wherever each is", "  pilot's   silt ", []string{"S-0001"}},
		{"not some of the words", "dredge lamp", []string{}},
		{"punctuation as typed", "40%", []string{"S-0002"}},
		{"a story by its epic's ID, not its title", "ships", []string{"E-0001"}},
		{"nothing typed", "  ", []string{}},
	} {
		if got := MatchIDs(items, tc.query); got == nil || !slices.Equal(got, tc.want) {
			t.Errorf("%s: %q matched %v, want %v", tc.name, tc.query, got, tc.want)
		}
	}
}
