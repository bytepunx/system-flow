package storygit

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// itemFront is the front matter of a story in progress, delimiters
// included, with updated, tags, and a transition to each of moves, an hour
// apart from ten on 2026-12-01.
func itemFront(updated, tags string, moves ...string) []string {
	lines := []string{"---", "id: S-0001", "type: story", "nature: feature", "title: A story", "status: in-progress",
		"created: 2026-12-01T10:00:00Z", "updated: " + updated, "transitions:"}
	for i, m := range moves {
		lines = append(lines, "  - to: "+m, fmt.Sprintf("    at: 2026-12-01T%02d:00:00Z", 10+i), "    by: agent")
	}
	return append(lines, "tags: ["+tags+"]", "---")
}

// itemDoc is a work item file of front and body lines.
func itemDoc(front []string, body ...string) string { return md(slices.Concat(front, body)...) }

const (
	at0 = "2026-12-01T11:00:00Z"
	at1 = "2026-12-02T10:00:00Z"
	at2 = "2026-12-03T10:00:00Z"
)

var (
	itemBody    = []string{"", "# S-0001 A story", "", "## Goal", "", "A goal.", "", "## Notes", "", "A note."}
	moveNote1   = "- " + at1 + ": moved to in-progress: the rebase of story/S-0001 onto main stopped on conflicts in wip/kanban/stories/S-0001-a-story.md"
	moveNote2   = "- " + at2 + ": moved to in-progress: the rebase stopped again"
	itemSection = []string{"", "### What the branch found", "", "The branch's finding."}
)

// itemFixture is base, flai's side with two send-backs, and an agent's side
// that appends a section to the end of the story file.
func itemFixture() (base, flai, agent string, flaiFront []string) {
	base = itemDoc(itemFront(at0, "flai", "in-progress"), itemBody...)
	flaiFront = itemFront(at2, "flai", "in-progress", "review", "in-progress", "review", "in-progress")
	flai = itemDoc(flaiFront, slices.Concat(itemBody, []string{moveNote1, moveNote2})...)
	agent = itemDoc(itemFront(at0, "flai", "in-progress"), slices.Concat(itemBody, itemSection)...)
	return base, flai, agent, flaiFront
}

// flai's move notes on main, ours in a rebase, and the branch's section
// appended at the same place keep both: main's notes first, then the
// itemSection, with main's front matter.
func TestMergeWorkItemKeepsFlaisMoveNotesThenTheBranchsSection(t *testing.T) {
	base, flai, agent, flaiFront := itemFixture()
	got, err := MergeWorkItem(base, flai, agent)
	if err != nil {
		t.Fatal(err)
	}
	if want := itemDoc(flaiFront, slices.Concat(itemBody, []string{moveNote1, moveNote2}, itemSection)...); got != want {
		t.Errorf("merged:\n%s\nwant:\n%s", got, want)
	}
}

// With the sides swapped the merge settles too, ours' addition at the one
// place first: the agent's itemSection, then flai's notes.
func TestMergeWorkItemIsSymmetricWithOursFirst(t *testing.T) {
	base, flai, agent, flaiFront := itemFixture()
	got, err := MergeWorkItem(base, agent, flai)
	if err != nil {
		t.Fatal(err)
	}
	if want := itemDoc(flaiFront, slices.Concat(itemBody, itemSection, []string{moveNote1, moveNote2})...); got != want {
		t.Errorf("merged:\n%s\nwant:\n%s", got, want)
	}
}

// An edit of the agent's elsewhere in the body is kept beside flai's notes.
func TestMergeWorkItemKeepsAnEditElsewhereInTheBody(t *testing.T) {
	base, flai, _, flaiFront := itemFixture()
	edited := slices.Clone(itemBody)
	edited[5] = "A better goal."
	agent := itemDoc(itemFront(at0, "flai", "in-progress"), edited...)
	got, err := MergeWorkItem(base, flai, agent)
	if err != nil {
		t.Fatal(err)
	}
	if want := itemDoc(flaiFront, slices.Concat(edited, []string{moveNote1, moveNote2})...); got != want {
		t.Errorf("merged:\n%s\nwant:\n%s", got, want)
	}
}

// The merge refuses what is not one side of flai's move notes alone.
func TestMergeWorkItemRefuses(t *testing.T) {
	base, flai, agent, _ := itemFixture()
	front := itemFront(at0, "flai", "in-progress")
	cases := []struct {
		name, ours, theirs, why string
	}{{
		"two agents' edits at one place",
		itemDoc(front, slices.Concat(itemBody, []string{"Agent one's line."})...),
		itemDoc(front, slices.Concat(itemBody, []string{"Agent two's line."})...),
		"beyond flai's move notes",
	}, {
		"a move note beside another body edit",
		itemDoc(front, slices.Concat(itemBody, []string{moveNote1, "", "An agent's line."})...),
		agent,
		"beyond flai's move notes",
	}, {
		"a note-like line flai does not write",
		itemDoc(front, slices.Concat(itemBody, []string{"- " + at1 + ": moved to review"})...),
		agent,
		"beyond flai's move notes",
	}, {
		"one key both sides change differently",
		flai,
		itemDoc(itemFront(at0, "flai", "in-progress", "done"), slices.Concat(itemBody, itemSection)...),
		`front matter key "transitions": both sides change it differently`,
	}, {
		"a version that is not a work item",
		flai,
		md(slices.Concat(itemBody, itemSection)...),
		"theirs has no front matter",
	}}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := MergeWorkItem(base, c.ours, c.theirs)
			if !errors.Is(err, ErrWorkItemNotSettled) {
				t.Fatalf("merged %q, %v; want ErrWorkItemNotSettled", got, err)
			}
			if !strings.Contains(err.Error(), c.why) {
				t.Errorf("error %q does not say %q", err, c.why)
			}
		})
	}
}

// Front matter merges key by key: each side's change to a key of its own is
// taken, and updated, changed by both, takes the later time.
func TestMergeWorkItemMergesFrontMatterByKey(t *testing.T) {
	base, flai, _, _ := itemFixture()
	agent := itemDoc(itemFront(at1, "flai, accept", "in-progress"), slices.Concat(itemBody, itemSection)...)
	got, err := MergeWorkItem(base, flai, agent)
	if err != nil {
		t.Fatal(err)
	}
	front := itemFront(at2, "flai, accept", "in-progress", "review", "in-progress", "review", "in-progress")
	if want := itemDoc(front, slices.Concat(itemBody, []string{moveNote1, moveNote2}, itemSection)...); got != want {
		t.Errorf("merged:\n%s\nwant:\n%s", got, want)
	}
}

// A move note that opens the Notes section base lacks settles only when the
// other side leaves the body as it was.
func TestMergeWorkItemOpeningNotes(t *testing.T) {
	body := itemBody[:6]
	front := itemFront(at0, "flai", "in-progress")
	flaiFront := itemFront(at1, "flai", "in-progress", "review", "in-progress")
	base := itemDoc(front, body...)
	flai := itemDoc(flaiFront, slices.Concat(body, []string{"", "## Notes", moveNote1})...)
	got, err := MergeWorkItem(base, flai, itemDoc(itemFront(at0, "flai, accept", "in-progress"), body...))
	if err != nil {
		t.Fatal(err)
	}
	if want := itemDoc(itemFront(at1, "flai, accept", "in-progress", "review", "in-progress"), slices.Concat(body, []string{"", "## Notes", moveNote1})...); got != want {
		t.Errorf("merged:\n%s\nwant:\n%s", got, want)
	}
	if _, err := MergeWorkItem(base, flai, itemDoc(front, slices.Concat(body, itemSection)...)); !errors.Is(err, ErrWorkItemNotSettled) {
		t.Errorf("the notes opening the Notes section beside the agent's section merged: %v", err)
	}
}

// The work item files are the markdown files directly in the kanban epics,
// stories, and tasks folders under the manifest's wip folder.
func TestWorkItemFiles(t *testing.T) {
	dir := t.TempDir()
	if WorkItemFiles(dir)("wip/kanban/stories/S-0001-a.md") {
		t.Error("a checkout without a manifest has work item files")
	}
	manifest := "version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: work/wip\n"
	if err := os.WriteFile(filepath.Join(dir, "system-flow.yaml"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	match := WorkItemFiles(dir)
	for p, want := range map[string]bool{
		"work/wip/kanban/stories/S-0001-a.md": true,
		"work/wip/kanban/tasks/T-0001-a.md":   true,
		"work/wip/kanban/epics/E-0001-a.md":   true,
		"work/wip/kanban/board.md":            false,
		"work/wip/kanban/stories/old/x.md":    false,
		"work/wip/agents/S-0001.md":           false,
		"wip/kanban/stories/S-0001-a.md":      false,
		"work/wip/kanban/stories/S-0001.txt":  false,
	} {
		if got := match(p); got != want {
			t.Errorf("%s: work item file %v, want %v", p, got, want)
		}
	}
}

// A work item file Merged or Shared takes is theirs to merge, and the trial
// merge still reports one items merges.
func TestWorkItemFilesComeAfterTheOtherMerges(t *testing.T) {
	var calls []string
	merged := func(name string) MergedFiles {
		return MergedFiles{
			Match: func(p string) bool { return strings.HasSuffix(p, ".md") },
			Merge: func(p string) error { calls = append(calls, name+" "+p); return nil },
		}
	}
	files := Files{items: merged("items")}
	merge, _, ok := resolvable([]string{"wip/kanban/stories/S-0001-a.md"}, files)
	if !ok || len(merge) != 1 {
		t.Fatalf("resolvable: %v %v, want the work item merged", merge, ok)
	}
	files.Shared = merged("shared")
	if err := files.merge(merge[0]); err != nil {
		t.Fatal(err)
	}
	if want := []string{"shared wip/kanban/stories/S-0001-a.md"}; !slices.Equal(calls, want) {
		t.Errorf("merged with %v, want %v", calls, want)
	}
	if got := files.Unresolved(merge); !slices.Equal(got, merge) {
		t.Errorf("the trial merge reports %v, want %v", got, merge)
	}
}
