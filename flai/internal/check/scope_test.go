package check

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/agentimage"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// scopeProject copies the good fixture, whose S-004 is in progress with its
// narrative, its task T-003, and the thread TH-0001 anchored on it, and gives
// the archived S-002 a branch that was never merged: story.unaccepted.
func scopeProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS("../metrics/testdata/good")); err != nil {
		t.Fatal(err)
	}
	refs := filepath.Join(root, ".git", "refs", "heads", "story")
	if err := os.MkdirAll(refs, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(refs, "S-002"), []byte("0123456789abcdef0123456789abcdef01234567\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// unmerged counts the findings a check scoped to S-004 leaves out of a
// scopeProject beside those a test adds: the story.unaccepted on S-002,
// outside the story (ADR-0299).
const unmerged = 1

// edit rewrites a fixture file, failing the test when old is not in it.
func edit(t *testing.T, root, rel, old, new string) {
	t.Helper()
	p := filepath.Join(root, rel)
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), old) {
		t.Fatalf("%s has no %q", rel, old)
	}
	if err := os.WriteFile(p, []byte(strings.Replace(string(data), old, new, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

func runScoped(t *testing.T, root string, changed []string) (*Result, *Result) {
	t.Helper()
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	whole, err := Run(repo, now)
	if err != nil {
		t.Fatal(err)
	}
	scoped, err := Run(repo, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := ScopeToStory(scoped, repo, "S-004", changed); err != nil {
		t.Fatal(err)
	}
	return whole, scoped
}

// I-0057, I-0371, ADR-0299: close-outs met story.unaccepted on archived
// stories they did not touch whose story/S-nnnn branch a test had left in the
// main repository, and recorded it. Scoped to another story, the check leaves
// it out and counts it nowhere, and so it does a done story never archived;
// on an item file the story's branch changes it stays inside it; unscoped,
// each is reported and fails --strict.
func TestScopedCheckLeavesOutAStoryUnacceptedOutsideTheStory(t *testing.T) {
	const rel = "wip/archive/kanban/stories/S-002-two.md"
	root := scopeProject(t)
	whole, scoped := runScoped(t, root, nil)
	want := "S-002 is done but its branch story/S-002 was never merged; merge or delete it"
	if got := ruleFindings(whole, "story.unaccepted"); len(got) != 1 || got[0].Message != want || got[0].Level != Warning ||
		!strings.HasSuffix(filepath.ToSlash(got[0].Path), rel) {
		t.Fatalf("unscoped, the run should report S-002's unmerged branch: %+v", whole.Findings)
	}
	if whole.OK(true) || !whole.OK(false) {
		t.Errorf("unscoped, story.unaccepted must fail --strict only: %+v", whole)
	}
	if got := ruleFindings(scoped, "story.unaccepted"); len(got) != 0 {
		t.Errorf("scoped to S-004, the story.unaccepted on S-002, which it did not touch, should be left out: %+v", got)
	}
	if len(scoped.Findings) != len(whole.Findings)-1 || scoped.Warnings != whole.Warnings-1 || scoped.Errors != whole.Errors {
		t.Errorf("scoped findings %d warnings %d errors %d, want %d, %d, %d", len(scoped.Findings), scoped.Warnings, scoped.Errors, len(whole.Findings)-1, whole.Warnings-1, whole.Errors)
	}
	assertCountsMatch(t, scoped)
	if !scoped.OK(true) {
		t.Errorf("scoped to S-004, the run should pass --strict: %+v", scoped.Findings)
	}
	// The other finding is E-001's advisory epic.lags-stories: outside, and
	// counted once, as outside, not again as advisory.
	if scoped.Outside != 1 || scoped.Advisory != 0 || whole.Advisory != 1 {
		t.Errorf("outside %d advisory %d, want 1, 0; unscoped advisory %d, want 1", scoped.Outside, scoped.Advisory, whole.Advisory)
	}
	for _, f := range whole.Findings {
		if f.Outside {
			t.Errorf("unscoped, nothing is outside: %+v", f)
		}
	}

	// A done story never archived waits for flai accept in the main checkout.
	data, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	six := strings.NewReplacer("S-002", "S-006", "- T-002 T2\n", "").Replace(string(data))
	if err := os.WriteFile(filepath.Join(root, "wip/kanban/stories/S-006-six.md"), []byte(six), 0o644); err != nil {
		t.Fatal(err)
	}
	whole, scoped = runScoped(t, root, nil)
	if got := ruleFindings(whole, "story.unaccepted"); len(got) != 2 {
		t.Fatalf("unscoped, the run should report S-002's branch and S-006 never accepted: %+v", got)
	}
	if got := ruleFindings(scoped, "story.unaccepted"); len(got) != 0 {
		t.Errorf("scoped to S-004, the story.unaccepted on S-006, never archived, should be left out too: %+v", got)
	}
	// Left out: both story.unaccepted, and S-006's item.archive (ADR-0122).
	if len(scoped.Findings) != len(whole.Findings)-3 || scoped.Warnings != whole.Warnings-3 {
		t.Errorf("scoped findings %d warnings %d, want %d, %d", len(scoped.Findings), scoped.Warnings, len(whole.Findings)-3, whole.Warnings-3)
	}
	assertCountsMatch(t, scoped)

	// One on an item file the story's branch changes is the story's own.
	_, scoped = runScoped(t, root, []string{rel})
	got := ruleFindings(scoped, "story.unaccepted")
	if len(got) != 1 || got[0].Outside || !strings.HasSuffix(filepath.ToSlash(got[0].Path), rel) {
		t.Errorf("scoped to S-004, which changes S-002's file, its story.unaccepted should be inside it, and S-006's left out: %+v", got)
	}
	if scoped.OK(true) {
		t.Errorf("scoped to S-004, the story.unaccepted on a file it changes should fail --strict: %+v", scoped.Findings)
	}
}

// S-0249: a finding on what the story owns still fails --strict when the
// run is scoped to it; a wip.overlap that names it, even on its own file, and
// an error on another story's file do not (ADR-0115).
func TestScopedCheckFailsOnlyOnTheStorysOwnFindings(t *testing.T) {
	const overview = "design/system/overview.md"
	for _, tc := range []struct {
		name    string
		rule    string
		path    string // the finding's path ends with this
		changed []string
		fails   bool
		setup   func(t *testing.T, root string)
	}{
		{name: "the story's item file", rule: "item.heading", path: "S-004-four.md", fails: true, setup: func(t *testing.T, root string) {
			edit(t, root, "wip/kanban/stories/S-004-four.md", "\n## Notes", "\n")
		}},
		{name: "a task's file", rule: "item.heading", path: "T-003-t3.md", fails: true, setup: func(t *testing.T, root string) {
			edit(t, root, "wip/kanban/tasks/T-003-t3.md", "\n## Notes", "\n")
		}},
		{name: "the narrative", rule: "narrative.section", path: "S-004.md", fails: true, setup: func(t *testing.T, root string) {
			edit(t, root, "wip/agents/S-004.md", "\n## Open questions\n", "\n")
		}},
		{name: "a thread anchored on the story", rule: "threads.entries", path: "TH-0001-is-four-really-done.md", fails: true, setup: func(t *testing.T, root string) {
			p := filepath.Join(root, "wip/threads/TH-0001-is-four-really-done.md")
			data, _ := os.ReadFile(p)
			head, _, _ := strings.Cut(string(data), "\n### ")
			if err := os.WriteFile(p, []byte(head+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "a conversation of the story", rule: "messages.entries", path: "MS-0001-who-takes-flai-cmd.md", fails: true, setup: func(t *testing.T, root string) {
			addStory(t, root, "S-006", "E-001", "")
			writeConversation(t, root, "S-004", "S-006")
		}},
		{name: "a conversation between two other stories", rule: "messages.entries", path: "MS-0001-who-takes-flai-cmd.md", setup: func(t *testing.T, root string) {
			addStory(t, root, "S-006", "E-001", "")
			addStory(t, root, "S-007", "E-001", "")
			writeConversation(t, root, "S-006", "S-007")
		}},
		{name: "a path in the story's diff", rule: "doc.title", path: overview, changed: []string{overview}, fails: true, setup: func(t *testing.T, root string) {
			edit(t, root, overview, "title: Overview\n", "")
		}},
		{name: "a path in a folder the story adds", rule: "doc.title", path: overview, changed: []string{"design/system/"}, fails: true, setup: func(t *testing.T, root string) {
			edit(t, root, overview, "title: Overview\n", "")
		}},
		{name: "a path outside the story's diff", rule: "doc.title", path: overview, changed: []string{"flai/main.go"}, setup: func(t *testing.T, root string) {
			edit(t, root, overview, "title: Overview\n", "")
		}},
		{name: "wip.overlap naming the story with another in progress", rule: "wip.overlap", path: "S-004-four.md", setup: func(t *testing.T, root string) {
			edit(t, root, "wip/kanban/stories/S-004-four.md", "tags: []\n", "tags: []\ntouches: [flai]\n")
			addStory(t, root, "S-006", "E-001", "touches: [flai/cmd]\n")
		}},
		{name: "an error on another story's file", rule: "item.parent-missing", path: "S-006-six.md", setup: func(t *testing.T, root string) {
			addStory(t, root, "S-006", "E-009", "")
		}},
		// I-0344: an item file that does not parse names no parent, so it is
		// the story's by its file name or by the story's diff, and otherwise
		// outside it, a note that does not stop the close-out.
		{name: "another story's task file that does not parse", rule: "item.unreadable", path: "T-009-placeholder.md", setup: func(t *testing.T, root string) {
			addStory(t, root, "S-006", "E-001", "")
			edit(t, root, "wip/kanban/stories/S-006-six.md", "## Tasks\n", "## Tasks\n- T-009 Placeholder\n")
			writePlaceholder(t, root, "wip/kanban/tasks/T-009-placeholder.md")
		}},
		{name: "a task file that does not parse in the story's diff", rule: "item.unreadable", path: "T-009-placeholder.md",
			changed: []string{"wip/kanban/tasks/T-009-placeholder.md"}, fails: true, setup: func(t *testing.T, root string) {
				writePlaceholder(t, root, "wip/kanban/tasks/T-009-placeholder.md")
			}},
		{name: "the story's own task file that does not parse", rule: "item.unreadable", path: "T-003-t3.md", fails: true, setup: func(t *testing.T, root string) {
			writePlaceholder(t, root, "wip/kanban/tasks/T-003-t3.md")
		}},
		{name: "a file that does not parse under the story's own ID", rule: "item.unreadable", path: "S-004-stray.md", fails: true, setup: func(t *testing.T, root string) {
			writePlaceholder(t, root, "wip/kanban/stories/S-004-stray.md")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := scopeProject(t)
			tc.setup(t, root)
			whole, scoped := runScoped(t, root, tc.changed)
			var got *Finding
			for i, f := range scoped.Findings {
				if f.Rule == tc.rule && strings.HasSuffix(filepath.ToSlash(f.Path), tc.path) {
					got = &scoped.Findings[i]
				}
			}
			if got == nil {
				t.Fatalf("no %s on %s: %+v", tc.rule, tc.path, scoped.Findings)
			}
			if whole.OK(true) {
				t.Errorf("unscoped, the run should fail --strict: %+v", whole)
			}
			if got.Outside == tc.fails {
				t.Errorf("outside %v, want %v: %+v", got.Outside, !tc.fails, got)
			}
			if scoped.OK(true) == tc.fails {
				t.Errorf("scoped OK(strict) %v, want %v: %+v", scoped.OK(true), !tc.fails, scoped.Findings)
			}
		})
	}
}

// I-0076, ADR-0115: scoped to a story, a wip.overlap between two other
// stories in progress is left out of the result, and its warning is taken
// back from the counts, so the run neither notes nor records it.
func TestScopedCheckLeavesOutAnOverlapBetweenTwoOtherStories(t *testing.T) {
	root := scopeProject(t)
	edit(t, root, "wip/kanban/board.md", "in-progress: 2\n", "in-progress: 5\n")
	addStory(t, root, "S-006", "E-001", "touches: [flai]\n")
	addStory(t, root, "S-007", "E-001", "touches: [flai/cmd]\n")
	whole, scoped := runScoped(t, root, nil)
	var overlaps []Finding
	for _, f := range whole.Findings {
		if f.Rule == "wip.overlap" {
			overlaps = append(overlaps, f)
		}
	}
	if len(overlaps) != 1 || strings.Join(overlaps[0].Stories, " ") != "S-006 S-007" {
		t.Fatalf("unscoped, the run should report the one overlap of S-006 and S-007: %+v", whole.Findings)
	}
	warnings, outside := 0, 0
	for _, f := range scoped.Findings {
		if f.Rule == "wip.overlap" {
			t.Errorf("scoped to S-004, the overlap of two other stories should be left out: %+v", f)
		}
		if f.Level == Warning {
			warnings++
		}
		if f.Outside {
			outside++
		}
	}
	if len(scoped.Findings) != len(whole.Findings)-1-unmerged || scoped.Warnings != whole.Warnings-1-unmerged || scoped.Errors != whole.Errors {
		t.Errorf("scoped findings %d warnings %d errors %d, want %d, %d, %d", len(scoped.Findings), scoped.Warnings, scoped.Errors, len(whole.Findings)-1-unmerged, whole.Warnings-1-unmerged, whole.Errors)
	}
	if scoped.Warnings != warnings || scoped.Outside != outside {
		t.Errorf("counts should match the findings kept: warnings %d outside %d, findings give %d, %d", scoped.Warnings, scoped.Outside, warnings, outside)
	}
}

// I-0152, ADR-0188: scoped to a story, a touches.folder on another story and
// a wip.after-hub whose hub is another story are left out of the result, with
// their counts, advisory included, taken back, even when the story's branch
// changes that story's file; the story's own are kept, inside it and
// advisory, so the run still passes --strict. Unscoped, all four are
// reported.
func TestScopedCheckLeavesOutAnotherStorysFolderTouchAndAfterHub(t *testing.T) {
	root := scopeProject(t)
	edit(t, root, "wip/kanban/board.md", "in-progress: 2\n", "in-progress: 5\n")
	for _, f := range []string{"flai/cmd/root.go", "flai/internal/serve/serve.go"} {
		writeFile(t, filepath.Join(root, f), "package x\n")
	}
	edit(t, root, "wip/kanban/stories/S-004-four.md", "tags: []\n", "tags: []\ntouches: [flai/cmd]\n")
	addStory(t, root, "S-006", "E-001", "touches: [flai/internal/serve]\n")
	for _, id := range []string{"S-007", "S-008", "S-009"} {
		addStory(t, root, id, "E-001", "after: [S-004, S-006]\n")
	}
	ruleFindings := func(res *Result) map[string][]Finding {
		out := map[string][]Finding{}
		for _, f := range res.Findings {
			if f.Rule == "touches.folder" || f.Rule == "wip.after-hub" {
				out[f.Rule+" "+strings.Join(f.Stories, ",")] = append(out[f.Rule+" "+strings.Join(f.Stories, ",")], f)
			}
		}
		return out
	}
	whole, scoped := runScoped(t, root, []string{"wip/kanban/stories/S-006-six.md"})
	all := ruleFindings(whole)
	for _, k := range []string{"touches.folder S-004", "touches.folder S-006", "wip.after-hub S-004", "wip.after-hub S-006"} {
		if len(all[k]) != 1 || !all[k][0].advisory {
			t.Fatalf("unscoped, the run should report one advisory %s: %+v", k, whole.Findings)
		}
	}
	kept := ruleFindings(scoped)
	if len(kept) != 2 || len(kept["touches.folder S-004"]) != 1 || len(kept["wip.after-hub S-004"]) != 1 {
		t.Fatalf("scoped to S-004, only its own touches.folder and wip.after-hub should be kept: %+v", kept)
	}
	for _, fs := range kept {
		if fs[0].Outside || !fs[0].advisory {
			t.Errorf("S-004's own finding should be inside it and advisory: %+v", fs[0])
		}
	}
	// S-007 to S-009 give no reason for their after, so each S-0551
	// wip.after-reason on them is left out too
	dropped := 2 + unmerged
	for _, f := range whole.Findings {
		if f.Rule == "wip.after-reason" {
			dropped++
		}
	}
	if len(scoped.Findings) != len(whole.Findings)-dropped || scoped.Warnings != whole.Warnings-dropped || scoped.Errors != whole.Errors {
		t.Errorf("scoped findings %d warnings %d errors %d, want %d, %d, %d", len(scoped.Findings), scoped.Warnings, scoped.Errors, len(whole.Findings)-dropped, whole.Warnings-dropped, whole.Errors)
	}
	if scoped.Advisory != 2 {
		t.Errorf("scoped advisory = %d, want S-004's two", scoped.Advisory)
	}
	assertCountsMatch(t, scoped)
	if !scoped.OK(true) {
		t.Errorf("S-004's own advisory findings should not fail --strict: %+v", scoped.Findings)
	}
}

// I-0078, ADR-0122: scoped to a story, an item.archive on another story,
// cancelled from backlog and not archived, is left out of the result, and
// its warning is taken back from the counts, so the run neither notes nor
// records it. Unscoped, it is reported as before.
func TestScopedCheckLeavesOutAnItemArchiveOutsideTheStory(t *testing.T) {
	root := scopeProject(t)
	addCancelledStory(t, root, "S-006")
	whole, scoped := runScoped(t, root, nil)
	var archive []Finding
	for _, f := range whole.Findings {
		if f.Rule == "item.archive" {
			archive = append(archive, f)
		}
	}
	if len(archive) != 1 || archive[0].Message != "S-006 is cancelled; run flai archive" {
		t.Fatalf("unscoped, the run should report S-006's item.archive: %+v", whole.Findings)
	}
	warnings, outside := 0, 0
	for _, f := range scoped.Findings {
		if f.Rule == "item.archive" {
			t.Errorf("scoped to S-004, the item.archive of another story should be left out: %+v", f)
		}
		if f.Level == Warning {
			warnings++
		}
		if f.Outside {
			outside++
		}
	}
	if len(scoped.Findings) != len(whole.Findings)-1-unmerged || scoped.Warnings != whole.Warnings-1-unmerged || scoped.Errors != whole.Errors {
		t.Errorf("scoped findings %d warnings %d errors %d, want %d, %d, %d", len(scoped.Findings), scoped.Warnings, scoped.Errors, len(whole.Findings)-1-unmerged, whole.Warnings-1-unmerged, whole.Errors)
	}
	if scoped.Warnings != warnings || scoped.Outside != outside {
		t.Errorf("counts should match the findings kept: warnings %d outside %d, findings give %d, %d", scoped.Warnings, scoped.Outside, warnings, outside)
	}
}

// I-0122, I-0123, ADR-0133: scoped to a story, a board.wip-limit on the main
// checkout's board, in progress over its limit as at S-0291's, S-0321's, and
// S-0339's close-outs or review over it, advisory, is left out of the result,
// and its counts are taken back, advisory included, so the run neither notes
// nor records it. Unscoped, it is reported as before.
func TestScopedCheckLeavesOutABoardWIPLimitOutsideTheStory(t *testing.T) {
	for _, tc := range []struct {
		name     string
		message  string
		advisory bool
		setup    func(t *testing.T, root string)
	}{
		{"in progress over its limit", "3 stories in in-progress, limit 2", false, func(t *testing.T, root string) {
			addStory(t, root, "S-006", "E-001", "")
			addStory(t, root, "S-007", "E-001", "")
		}},
		{"review over its limit", "2 stories in review, limit 1", true, func(t *testing.T, root string) {
			edit(t, root, "wip/kanban/board.md", "review: 3\n", "review: 1\n")
			for _, id := range []string{"S-006", "S-007"} {
				addStory(t, root, id, "E-001", "")
				rel := "wip/kanban/stories/" + id + "-six.md"
				edit(t, root, rel, "status: in-progress\n", "status: review\n")
				edit(t, root, rel, "    by: agent\ntags: []\n", "    by: agent\n  - to: review\n    at: 2026-08-31T10:00:00Z\n    by: agent\ntags: []\n")
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := scopeProject(t)
			tc.setup(t, root)
			whole, scoped := runScoped(t, root, nil)
			var limits []Finding
			for _, f := range whole.Findings {
				if f.Rule == "board.wip-limit" {
					limits = append(limits, f)
				}
			}
			if len(limits) != 1 || limits[0].Message != tc.message || limits[0].advisory != tc.advisory ||
				!strings.HasSuffix(filepath.ToSlash(limits[0].Path), "wip/kanban/board.md") {
				t.Fatalf("unscoped, the run should report %q on the board: %+v", tc.message, whole.Findings)
			}
			if !tc.advisory && whole.OK(true) {
				t.Errorf("unscoped, in progress over its limit should fail --strict: %+v", whole)
			}
			for _, f := range scoped.Findings {
				if f.Rule == "board.wip-limit" {
					t.Errorf("scoped to S-004, the board.wip-limit should be left out: %+v", f)
				}
			}
			if len(scoped.Findings) != len(whole.Findings)-1-unmerged || scoped.Warnings != whole.Warnings-1-unmerged || scoped.Errors != whole.Errors {
				t.Errorf("scoped findings %d warnings %d errors %d, want %d, %d, %d", len(scoped.Findings), scoped.Warnings, scoped.Errors, len(whole.Findings)-1-unmerged, whole.Warnings-1-unmerged, whole.Errors)
			}
			assertCountsMatch(t, scoped)
			advisory := 0
			for _, f := range scoped.Findings {
				if f.advisory && !f.Outside {
					advisory++
				}
			}
			if scoped.Advisory != advisory {
				t.Errorf("scoped advisory %d, the findings kept give %d", scoped.Advisory, advisory)
			}
			if !scoped.OK(true) {
				t.Errorf("scoped to S-004, the run should pass --strict: %+v", scoped.Findings)
			}
		})
	}
}

// I-0380, ADR-0301 §6: scoped to a story, a board.wip-state on the main
// checkout's board, a limit on backlog, which takes none, is left out of the
// result, and its warning is taken back from the counts, as a board.wip-limit
// is (ADR-0133): no story branch changes the board. On a story that changes
// the board it is inside the story. On a story that changes the workflow file
// it is kept as a note, outside the story, so the close-out of a story that
// takes limit: true off a state shows the limit the board's next write drops
// without failing on a line the story cannot remove. Unscoped, it is reported
// at the key's line.
func TestScopedCheckLeavesOutABoardWIPStateOutsideTheStory(t *testing.T) {
	for _, tc := range []struct {
		name    string
		changed []string
		// kept is whether the scoped run keeps the finding, and outside
		// whether as a note.
		kept, outside bool
	}{
		{"a story that changes neither", nil, false, false},
		{"a story that changes the board", []string{"wip/kanban/board.md"}, true, false},
		{"a story that changes the workflow file", []string{"design/workflows/board.md"}, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := scopeProject(t)
			edit(t, root, "wip/kanban/board.md", "  review: 3\n", "  review: 3\n  backlog: 10\n")
			whole, scoped := runScoped(t, root, tc.changed)
			states := func(res *Result) []Finding {
				return slices.DeleteFunc(slices.Clone(res.Findings), func(f Finding) bool { return f.Rule != "board.wip-state" })
			}
			if got := states(whole); len(got) != 1 || got[0].Level != Warning || got[0].Line != 9 ||
				!strings.HasSuffix(filepath.ToSlash(got[0].Path), "wip/kanban/board.md") {
				t.Fatalf("unscoped, the run should warn of backlog's limit at board.md:9: %+v", got)
			}
			got := states(scoped)
			switch {
			case !tc.kept && len(got) != 0:
				t.Errorf("scoped to S-004, the board.wip-state should be left out: %+v", got)
			case tc.kept && (len(got) != 1 || got[0].Outside != tc.outside):
				t.Errorf("scoped to S-004, want the board.wip-state kept, outside %v: %+v", tc.outside, got)
			}
			left := 1
			if tc.kept {
				left = 0
			}
			if len(scoped.Findings) != len(whole.Findings)-left-unmerged || scoped.Warnings != whole.Warnings-left-unmerged || scoped.Errors != whole.Errors {
				t.Errorf("scoped findings %d warnings %d errors %d, want %d, %d, %d", len(scoped.Findings), scoped.Warnings, scoped.Errors, len(whole.Findings)-left-unmerged, whole.Warnings-left-unmerged, whole.Errors)
			}
			assertCountsMatch(t, scoped)
			if want := !tc.kept || tc.outside; scoped.OK(true) != want {
				t.Errorf("scoped to S-004, --strict passes %v, want %v: %+v", !want, want, scoped.Findings)
			}
		})
	}
}

// I-0134, ADR-0136: scoped to a story, an issues.no-story on an open issue
// that no open story links and the story did not touch, as I-0052's was at
// S-0343's, S-0289's, S-0342's, and S-0361's close-outs, is left out of the
// result, and its warning is taken back from the counts, so the run neither
// notes nor records it. Unscoped, it is reported as before; on an issue file
// the story changes, it stays inside the story.
func TestScopedCheckLeavesOutAnIssuesNoStoryOutsideTheStory(t *testing.T) {
	const rel = "design/issues/I-0052-waits-for-a-story.md"
	root := scopeProject(t)
	addUnlinkedIssue(t, root, rel)
	whole, scoped := runScoped(t, root, nil)
	want := "I-0052 has been open since 2026-08-01 with no open story linking it (issues.story_after is unset, so 168h): make one with flai issue story I-0052"
	if got := noStoryFindings(whole); len(got) != 1 || got[0].Message != want || !strings.HasSuffix(filepath.ToSlash(got[0].Path), rel) {
		t.Fatalf("unscoped, the run should report I-0052's issues.no-story: %+v", whole.Findings)
	}
	if got := noStoryFindings(scoped); len(got) != 0 {
		t.Errorf("scoped to S-004, the issues.no-story on an issue it did not touch should be left out: %+v", got)
	}
	if len(scoped.Findings) != len(whole.Findings)-1-unmerged || scoped.Warnings != whole.Warnings-1-unmerged || scoped.Errors != whole.Errors {
		t.Errorf("scoped findings %d warnings %d errors %d, want %d, %d, %d", len(scoped.Findings), scoped.Warnings, scoped.Errors, len(whole.Findings)-1-unmerged, whole.Warnings-1-unmerged, whole.Errors)
	}
	assertCountsMatch(t, scoped)
	if !scoped.OK(true) {
		t.Errorf("scoped to S-004, the run should pass --strict: %+v", scoped.Findings)
	}

	_, scoped = runScoped(t, root, []string{rel})
	if got := noStoryFindings(scoped); len(got) != 1 || got[0].Outside {
		t.Errorf("scoped to S-004, which changes %s, its issues.no-story should be inside it: %+v", rel, got)
	}
	if scoped.OK(true) {
		t.Errorf("scoped to S-004, its own issues.no-story should fail --strict: %+v", scoped.Findings)
	}
}

// addUnlinkedIssue writes an open issue at rel, first reported a month
// before now, that no story links, and a summary.md that lists it.
func addUnlinkedIssue(t *testing.T, root, rel string) {
	t.Helper()
	dir := filepath.Join(root, filepath.Dir(rel))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	issue := "---\nid: I-0052\ntitle: Waits for a story\nclass: defect\nstatus: open\ncount: 1\nfirst_reported: 2026-08-01T12:00:00Z\n" +
		"last_reported: 2026-08-01T12:00:00Z\nupdated: 2026-08-01T12:00:00Z\n---\n\n# I-0052 Waits for a story\n"
	if err := os.WriteFile(filepath.Join(root, rel), []byte(issue), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "summary.md"), []byte("# Issues\n\n- [I-0052](I-0052-waits-for-a-story.md)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// noStoryFindings is res's issues.no-story findings.
func noStoryFindings(res *Result) []Finding {
	var out []Finding
	for _, f := range res.Findings {
		if f.Rule == "issues.no-story" {
			out = append(out, f)
		}
	}
	return out
}

// I-0135, ADR-0137: scoped to a story, a threads.archived on an open thread
// anchored on an archived story the story did not touch, as TH-0389's on
// S-0338 was at S-0343's, S-0289's, and S-0342's close-outs, is left out of
// the result, and its warning is taken back from the counts, so the run
// neither notes nor records it. Unscoped, it is reported as before; on a
// thread file the story changes, or a thread anchored on one of its tasks,
// it stays inside the story.
func TestScopedCheckLeavesOutAThreadsArchivedOutsideTheStory(t *testing.T) {
	const rel = "wip/threads/TH-0389-waits-for-the-operator.md"
	root := scopeProject(t)
	addOpenThread(t, root, rel, "TH-0389", "wip/kanban/stories/S-003-three.md", "S-003")
	whole, scoped := runScoped(t, root, nil)
	want := "TH-0389 is open but S-003 is archived; resolve it with flai thread resolve TH-0389, or every such thread with flai thread resolve --finished"
	if got := archivedFindings(whole); len(got) != 1 || got[0].Message != want || !strings.HasSuffix(filepath.ToSlash(got[0].Path), rel) {
		t.Fatalf("unscoped, the run should report TH-0389's threads.archived: %+v", whole.Findings)
	}
	if got := archivedFindings(scoped); len(got) != 0 {
		t.Errorf("scoped to S-004, the threads.archived on a thread it did not touch should be left out: %+v", got)
	}
	if len(scoped.Findings) != len(whole.Findings)-1-unmerged || scoped.Warnings != whole.Warnings-1-unmerged || scoped.Errors != whole.Errors {
		t.Errorf("scoped findings %d warnings %d errors %d, want %d, %d, %d", len(scoped.Findings), scoped.Warnings, scoped.Errors, len(whole.Findings)-1-unmerged, whole.Warnings-1-unmerged, whole.Errors)
	}
	assertCountsMatch(t, scoped)
	if !scoped.OK(true) {
		t.Errorf("scoped to S-004, the run should pass --strict: %+v", scoped.Findings)
	}

	_, scoped = runScoped(t, root, []string{rel})
	if got := archivedFindings(scoped); len(got) != 1 || got[0].Outside {
		t.Errorf("scoped to S-004, which changes %s, its threads.archived should be inside it: %+v", rel, got)
	}
	if scoped.OK(true) {
		t.Errorf("scoped to S-004, its own threads.archived should fail --strict: %+v", scoped.Findings)
	}

	// A thread anchored on an archived task of S-004 is the story's own.
	const task = "wip/archive/kanban/tasks/T-005-t5.md"
	data, err := os.ReadFile(filepath.Join(root, "wip/archive/kanban/tasks/T-001-t1.md"))
	if err != nil {
		t.Fatal(err)
	}
	t5 := strings.NewReplacer("T-001", "T-005", "T1", "T5", "S-001", "S-004").Replace(string(data))
	if err := os.WriteFile(filepath.Join(root, task), []byte(t5), 0o644); err != nil {
		t.Fatal(err)
	}
	const own = "wip/threads/TH-0390-on-a-task-of-four.md"
	addOpenThread(t, root, own, "TH-0390", task, "T-005")
	_, scoped = runScoped(t, root, nil)
	got := archivedFindings(scoped)
	if len(got) != 1 || got[0].Outside || !strings.HasSuffix(filepath.ToSlash(got[0].Path), own) {
		t.Errorf("scoped to S-004, the threads.archived on a thread anchored on its task T-005 should be inside it, and TH-0389's left out: %+v", got)
	}
	if scoped.OK(true) {
		t.Errorf("scoped to S-004, the threads.archived on its own thread should fail --strict: %+v", scoped.Findings)
	}
}

// I-0235: five close-outs met narrative.missing on S-0549, a story moved to
// in progress with no narrative, which none of them touched, and recorded it.
// Scoped to another story, the check leaves it out (ADR-0256); scoped to the
// story that lacks its narrative, the finding is its own, an error inside it;
// unscoped, it is reported.
func TestScopedCheckLeavesOutANarrativeMissingOutsideTheStory(t *testing.T) {
	const rel = "wip/kanban/stories/S-006-six.md"
	root := scopeProject(t)
	edit(t, root, "wip/kanban/board.md", "in-progress: 2\n", "in-progress: 5\n")
	addStory(t, root, "S-006", "E-001", "")
	if err := os.Remove(filepath.Join(root, "wip/agents/S-006.md")); err != nil {
		t.Fatal(err)
	}
	whole, scoped := runScoped(t, root, nil)
	want := "S-006 is in-progress but has no narrative; run flai stream open S-006"
	if got := ruleFindings(whole, "narrative.missing"); len(got) != 1 || got[0].Message != want || got[0].Level != Error ||
		!strings.HasSuffix(filepath.ToSlash(got[0].Path), rel) {
		t.Fatalf("unscoped, the run should report S-006's narrative.missing as an error: %+v", whole.Findings)
	}
	if whole.OK(false) {
		t.Errorf("unscoped, the run should fail on S-006's narrative.missing: %+v", whole.Findings)
	}
	if got := ruleFindings(scoped, "narrative.missing"); len(got) != 0 {
		t.Errorf("scoped to S-004, the narrative.missing on S-006, which it did not touch, should be left out: %+v", got)
	}
	if len(scoped.Findings) != len(whole.Findings)-1-unmerged || scoped.Errors != whole.Errors-1 {
		t.Errorf("scoped findings %d errors %d, want %d, %d", len(scoped.Findings), scoped.Errors, len(whole.Findings)-1-unmerged, whole.Errors-1)
	}
	assertCountsMatch(t, scoped)
	if !scoped.OK(true) {
		t.Errorf("scoped to S-004, the run should pass --strict: %+v", scoped.Findings)
	}

	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	own, err := Run(repo, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := ScopeToStory(own, repo, "S-006", nil); err != nil {
		t.Fatal(err)
	}
	if got := ruleFindings(own, "narrative.missing"); len(got) != 1 || got[0].Outside || got[0].Level != Error {
		t.Errorf("scoped to S-006, its own narrative.missing should stay inside it, an error: %+v", got)
	}
	if own.OK(false) {
		t.Errorf("scoped to S-006, its own narrative.missing should fail the run: %+v", own.Findings)
	}
}

// I-0354, ADR-0296: close-outs met item.blocked-closed on items they did not
// touch, closed with a blocked interval left open, and recorded it. Scoped to
// another story, the check leaves it out and counts it nowhere; on a done task
// of the scoped story it stays inside it; unscoped, it is reported.
func TestScopedCheckLeavesOutBlockedClosedOutsideTheStory(t *testing.T) {
	const rel = "wip/archive/kanban/stories/S-003-three.md"
	const openBlock = "blocked:\n  - from: 2026-08-20T10:00:00Z\n    reason: pause for urgent fix\ntags: []\n"
	root := scopeProject(t)
	edit(t, root, rel, "tags: []\n", openBlock)
	whole, scoped := runScoped(t, root, nil)
	want := "cancelled item still has an open blocked interval; close it at the item's close with flai unblock S-003"
	if got := ruleFindings(whole, "item.blocked-closed"); len(got) != 1 || got[0].Message != want ||
		!strings.HasSuffix(filepath.ToSlash(got[0].Path), rel) {
		t.Fatalf("unscoped, the run should report S-003's item.blocked-closed: %+v", whole.Findings)
	}
	if got := ruleFindings(scoped, "item.blocked-closed"); len(got) != 0 {
		t.Errorf("scoped to S-004, the item.blocked-closed on S-003, which it did not touch, should be left out: %+v", got)
	}
	if len(scoped.Findings) != len(whole.Findings)-1-unmerged || scoped.Warnings != whole.Warnings-1-unmerged || scoped.Errors != whole.Errors {
		t.Errorf("scoped findings %d warnings %d errors %d, want %d, %d, %d", len(scoped.Findings), scoped.Warnings, scoped.Errors, len(whole.Findings)-1-unmerged, whole.Warnings-1-unmerged, whole.Errors)
	}
	assertCountsMatch(t, scoped)
	if !scoped.OK(true) {
		t.Errorf("scoped to S-004, the run should pass --strict: %+v", scoped.Findings)
	}

	// A done task of S-004 with an open interval is the story's own.
	const task = "wip/archive/kanban/tasks/T-005-t5.md"
	data, err := os.ReadFile(filepath.Join(root, "wip/archive/kanban/tasks/T-001-t1.md"))
	if err != nil {
		t.Fatal(err)
	}
	t5 := strings.NewReplacer("T-001", "T-005", "T1", "T5", "S-001", "S-004", "tags: []\n", openBlock).Replace(string(data))
	if err := os.WriteFile(filepath.Join(root, task), []byte(t5), 0o644); err != nil {
		t.Fatal(err)
	}
	_, scoped = runScoped(t, root, nil)
	got := ruleFindings(scoped, "item.blocked-closed")
	if len(got) != 1 || got[0].Outside || !strings.HasSuffix(filepath.ToSlash(got[0].Path), task) {
		t.Errorf("scoped to S-004, the item.blocked-closed on its task T-005 should be inside it, and S-003's left out: %+v", got)
	}
	if scoped.OK(true) {
		t.Errorf("scoped to S-004, the item.blocked-closed on its own task should fail --strict: %+v", scoped.Findings)
	}
}

// ruleFindings is res's findings of rule.
// I-0414, ADR-0324: scoped to a story, a docs.unstarted-story on a document
// the story does not change is left out and counted nowhere, so its close-out
// records no issue for another story's line; on a document it changes, the
// finding is kept, inside it and advisory, and --strict passes.
func TestScopedCheckLeavesOutAnUnstartedStoryOutsideTheStory(t *testing.T) {
	const doc = "design/system/overview.md"
	root := scopeProject(t)
	writeFile(t, filepath.Join(root, "wip/kanban/stories/S-006-six.md"), "---\nid: S-006\ntype: story\nnature: feature\ntitle: Six\nstatus: backlog\nparent: E-001\nowner: agent\n"+
		"created: 2026-08-25T09:00:00Z\nupdated: 2026-08-25T09:00:00Z\ntags: []\n---\n\n# S-006 Six\n\n## Goal\ng\n\n## Acceptance criteria\n- [ ] works\n\n## Tasks\n\n## Notes\n")
	edit(t, root, doc, "# Overview\n", "# Overview\n\nStill to come: S-006.\n")
	whole, scoped := runScoped(t, root, nil)
	got := ruleFindings(whole, "docs.unstarted-story")
	if len(got) != 1 || !got[0].advisory || filepath.ToSlash(got[0].Path) != doc || got[0].Line != 9 {
		t.Fatalf("unscoped, the run should give one advisory docs.unstarted-story on %s:9: %+v", doc, got)
	}
	if got := ruleFindings(scoped, "docs.unstarted-story"); len(got) != 0 {
		t.Errorf("scoped to S-004, which does not change %s, the finding should be left out: %+v", doc, got)
	}
	if len(scoped.Findings) != len(whole.Findings)-1-unmerged || scoped.Warnings != whole.Warnings-1-unmerged {
		t.Errorf("scoped findings %d warnings %d, want %d, %d", len(scoped.Findings), scoped.Warnings, len(whole.Findings)-1-unmerged, whole.Warnings-1-unmerged)
	}
	assertCountsMatch(t, scoped)

	whole, scoped = runScoped(t, root, []string{doc})
	got = ruleFindings(scoped, "docs.unstarted-story")
	if len(got) != 1 || got[0].Outside || !got[0].advisory {
		t.Fatalf("scoped to S-004, which changes %s, the finding should be kept, inside and advisory: %+v", doc, got)
	}
	if scoped.Advisory < 1 || scoped.Advisory > whole.Advisory {
		t.Errorf("the kept finding should count as advisory inside: advisory %d, unscoped %d", scoped.Advisory, whole.Advisory)
	}
	assertCountsMatch(t, scoped)
	if !scoped.OK(true) {
		t.Errorf("scoped to S-004, the advisory finding should pass --strict: %+v", scoped.Findings)
	}
}

func ruleFindings(res *Result, rule string) []Finding {
	var out []Finding
	for _, f := range res.Findings {
		if f.Rule == rule {
			out = append(out, f)
		}
	}
	return out
}

// addOpenThread writes an open thread id at rel, anchored on item at path.
func addOpenThread(t *testing.T, root, rel, id, path, item string) {
	t.Helper()
	doc := "---\nid: " + id + "\ntitle: Waits for the operator\nanchor:\n  path: " + path + "\n  item: " + item +
		"\nstatus: open\nparticipants: [orchestrator]\ncreated: 2026-08-30T09:00:00Z\nupdated: 2026-08-30T09:00:00Z\n---\n\n# " + id +
		" Waits for the operator\n\nOn " + item + " (" + path + ").\n\n## Entries\n\n### 2026-08-30T09:00:00Z orchestrator\nOver to the operator.\n"
	if err := os.WriteFile(filepath.Join(root, rel), []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
}

// archivedFindings is res's threads.archived findings.
func archivedFindings(res *Result) []Finding {
	var out []Finding
	for _, f := range res.Findings {
		if f.Rule == "threads.archived" {
			out = append(out, f)
		}
	}
	return out
}

// I-0161, ADR-0171: scoped to a story, the note components.examples gives
// for a sub-project whose svelte is not installed in the worktree, as
// flaiover's was not at S-0392's and S-0393's close-outs, or for a host
// without node, is left out of the result unless the story changes a file
// under the folder it names, and its counts are taken back, advisory
// included, so the run neither notes nor records it. When the story does,
// the note is inside it and stays advisory. Unscoped, it is reported as
// before.
func TestScopedCheckLeavesOutAnUncheckedExamplesNoteOutsideTheStory(t *testing.T) {
	const missing = `{"error":{"code":"svelte-missing","message":"cannot resolve svelte"}}`
	for _, tc := range []struct {
		name    string
		node    *fakeNode
		folder  string // the note's path
		changed []string
		inside  bool
	}{
		{"no svelte, nothing under its folder", &fakeNode{answer: missing}, "design/components/web", []string{"flai/main.go"}, false},
		{"no svelte, no changed path", &fakeNode{answer: missing}, "design/components/web", nil, false},
		{"no svelte, a file beside its folder", &fakeNode{answer: missing}, "design/components/web", []string{"design/components/README.md"}, false},
		{"no svelte, a folder named like its folder", &fakeNode{answer: missing}, "design/components/web", []string{"design/components/webapp/src/lib/Card.examples.json"}, false},
		{"no svelte, an examples file under its folder", &fakeNode{answer: missing}, "design/components/web", []string{"design/components/web/src/lib/Card.examples.json"}, true},
		{"no svelte, a folder under its folder", &fakeNode{answer: missing}, "design/components/web", []string{"design/components/web/src/"}, true},
		{"no svelte, a folder that holds its folder", &fakeNode{answer: missing}, "design/components/web", []string{"design/"}, true},
		{"no node, nothing under its folder", &fakeNode{missing: true}, "design/components", []string{"flai/main.go"}, false},
		{"no node, a file under its folder", &fakeNode{missing: true}, "design/components", []string{"design/components/README.md"}, true},
		{"no node, an examples file under its folder", &fakeNode{missing: true}, "design/components", []string{"design/components/web/src/lib/Card.examples.json"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			withNode(t, tc.node)
			root := scopeProject(t)
			addSvelteExamples(t, root, `{"examples": [{"name": "A", "props": {}}]}`)
			whole, scoped := runScoped(t, root, tc.changed)
			got := examplesFindings(whole)
			if len(got) != 1 || !got[0].unchecked || !got[0].advisory || filepath.ToSlash(got[0].Path) != tc.folder {
				t.Fatalf("unscoped, the run should report one unchecked note on %s: %+v", tc.folder, got)
			}
			got = examplesFindings(scoped)
			if !tc.inside {
				if len(got) != 0 {
					t.Errorf("scoped to S-004, which changes %v, the note on %s should be left out: %+v", tc.changed, tc.folder, got)
				}
				if len(scoped.Findings) != len(whole.Findings)-1-unmerged || scoped.Warnings != whole.Warnings-1-unmerged || scoped.Errors != whole.Errors {
					t.Errorf("scoped findings %d warnings %d errors %d, want %d, %d, %d", len(scoped.Findings), scoped.Warnings, scoped.Errors, len(whole.Findings)-1-unmerged, whole.Warnings-1-unmerged, whole.Errors)
				}
			} else if len(got) != 1 || got[0].Outside || !got[0].advisory {
				t.Errorf("scoped to S-004, which changes %v, the note on %s should be inside it, advisory: %+v", tc.changed, tc.folder, got)
			}
			assertCountsMatch(t, scoped)
			advisory := 0
			for _, f := range scoped.Findings {
				if f.advisory && !f.Outside {
					advisory++
				}
			}
			if scoped.Advisory != advisory {
				t.Errorf("scoped advisory %d, the findings kept give %d", scoped.Advisory, advisory)
			}
			if !scoped.OK(true) {
				t.Errorf("scoped to S-004, the run should pass --strict: %+v", scoped.Findings)
			}
		})
	}
}

// ADR-0171 §2, ADR-0164: any other components.examples finding outside the
// story, such as an example that breaks the format, stays a note outside it,
// as before.
func TestScopedCheckNotesAnExamplesWarningOutsideTheStory(t *testing.T) {
	withNode(t, &fakeNode{})
	root := scopeProject(t)
	addSvelteExamples(t, root, "{\"examples\": [\n  {\"name\": \"A\", \"props\": {}, \"width\": -1}\n]}")
	whole, scoped := runScoped(t, root, []string{"flai/main.go"})
	if got := examplesFindings(whole); len(got) != 1 || got[0].unchecked || got[0].advisory || got[0].Line != 2 {
		t.Fatalf("unscoped, the run should report the width on line 2: %+v", got)
	}
	got := examplesFindings(scoped)
	if len(got) != 1 || !got[0].Outside || !strings.Contains(got[0].Message, "its width -1 is not a whole number") {
		t.Errorf("scoped to S-004, the width should be a note outside it: %+v", got)
	}
	if len(scoped.Findings) != len(whole.Findings)-unmerged || scoped.Warnings != whole.Warnings-unmerged {
		t.Errorf("scoped findings %d warnings %d, want %d, %d", len(scoped.Findings), scoped.Warnings, len(whole.Findings)-unmerged, whole.Warnings-unmerged)
	}
	assertCountsMatch(t, scoped)
}

// addSvelteExamples names a SvelteKit sub-project web in the fixture's
// manifest, with the component src/lib/Card.svelte, and writes its examples
// file with examples.
func addSvelteExamples(t *testing.T, root, examples string) {
	t.Helper()
	edit(t, root, "system-flow.yaml", "  wip: wip\n", "  wip: wip\nprojects:\n  - name: web\n    path: web\n    kind: sveltekit\n")
	writeFile(t, filepath.Join(root, "web", "src", "lib", "Card.svelte"), "")
	writeFile(t, filepath.Join(root, filepath.FromSlash(cardPath)), examples)
}

// examplesFindings is res's components.examples findings.
func examplesFindings(res *Result) []Finding {
	var out []Finding
	for _, f := range res.Findings {
		if f.Rule == "components.examples" {
			out = append(out, f)
		}
	}
	return out
}

// I-0096, ADR-0123: scoped to a story, a markdown finding on the narrative
// of another story in progress, a code span ending in a space as S-0229's
// was, is left out of the result, and its warning is taken back from the
// counts, so the run neither notes nor records it: that story's own
// close-out finds it. Unscoped, it is reported as before.
func TestScopedCheckLeavesOutAMarkdownFindingOnAnotherOpenStorysNarrative(t *testing.T) {
	root := scopeProject(t)
	lintMarkdown(t, root)
	addStory(t, root, "S-006", "E-001", "")
	addCodeSpan(t, root, "wip/agents/S-006.md")
	whole, scoped := runScoped(t, root, nil)
	if got := codeSpanFindings(whole); len(got) != 1 || filepath.ToSlash(got[0].Path) != "wip/agents/S-006.md" {
		t.Fatalf("unscoped, the run should report the MD038 on S-006's narrative: %+v", whole.Findings)
	}
	if got := codeSpanFindings(scoped); len(got) != 0 {
		t.Errorf("scoped to S-004, the MD038 on S-006's narrative should be left out: %+v", got)
	}
	if len(scoped.Findings) != len(whole.Findings)-1-unmerged || scoped.Warnings != whole.Warnings-1-unmerged || scoped.Errors != whole.Errors {
		t.Errorf("scoped findings %d warnings %d errors %d, want %d, %d, %d", len(scoped.Findings), scoped.Warnings, scoped.Errors, len(whole.Findings)-1-unmerged, whole.Warnings-1-unmerged, whole.Errors)
	}
	assertCountsMatch(t, scoped)
}

// ADR-0123 §2: a markdown finding outside the story on anything but another
// open story's narrative stays a note: the narrative of a done or cancelled
// story, an archived narrative, a task, or a thread of another story.
func TestScopedCheckNotesEveryOtherMarkdownFindingOutsideTheStory(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(t *testing.T, root string) string
	}{
		{"done story's narrative", func(t *testing.T, root string) string {
			addStory(t, root, "S-006", "E-001", "")
			edit(t, root, "wip/kanban/stories/S-006-six.md", "status: in-progress\n", "status: done\n")
			return "wip/agents/S-006.md"
		}},
		{"cancelled story's narrative", func(t *testing.T, root string) string {
			addStory(t, root, "S-006", "E-001", "")
			edit(t, root, "wip/kanban/stories/S-006-six.md", "status: in-progress\n", "status: cancelled\n")
			return "wip/agents/S-006.md"
		}},
		{"archived narrative", func(t *testing.T, root string) string {
			if err := os.MkdirAll(filepath.Join(root, "wip/archive/agents"), 0o755); err != nil {
				t.Fatal(err)
			}
			narrative, err := os.ReadFile(filepath.Join(root, "wip/agents/S-004.md"))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "wip/archive/agents/S-005.md"), []byte(strings.ReplaceAll(string(narrative), "S-004", "S-005")), 0o644); err != nil {
				t.Fatal(err)
			}
			return "wip/archive/agents/S-005.md"
		}},
		{"another story's task", func(*testing.T, string) string {
			return "wip/archive/kanban/tasks/T-004-t4.md"
		}},
		{"another story's thread", func(t *testing.T, root string) string {
			addStory(t, root, "S-006", "E-001", "")
			edit(t, root, "wip/threads/TH-0001-is-four-really-done.md", "  item: S-004\n", "  item: S-006\n")
			return "wip/threads/TH-0001-is-four-really-done.md"
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := scopeProject(t)
			lintMarkdown(t, root)
			rel := tc.setup(t, root)
			addCodeSpan(t, root, rel)
			whole, scoped := runScoped(t, root, nil)
			if got := codeSpanFindings(whole); len(got) != 1 || filepath.ToSlash(got[0].Path) != rel {
				t.Fatalf("unscoped, the run should report the MD038 on %s: %+v", rel, whole.Findings)
			}
			if got := codeSpanFindings(scoped); len(got) != 1 || !got[0].Outside {
				t.Errorf("scoped to S-004, the MD038 on %s should be a note outside it: %+v", rel, got)
			}
			assertCountsMatch(t, scoped)
		})
	}
}

// I-0109, ADR-0125: scoped to a story, the narrative.state findings on the
// narrative of another story just started, whose Current state and Next steps
// still hold the template's placeholder as S-0265's did, are left out of the
// result and their warnings taken back from the counts, so the run neither
// notes nor records them: that story's own close-out stops on them. Unscoped,
// they are reported as before, and the story's own stay inside it.
func TestScopedCheckLeavesOutNarrativeStateOnAnotherOpenStorysNarrative(t *testing.T) {
	root := scopeProject(t)
	addStory(t, root, "S-006", "E-001", "")
	unwriteState(t, root, "wip/agents/S-006.md")
	whole, scoped := runScoped(t, root, nil)
	if got := stateFindings(whole); len(got) != 2 || filepath.ToSlash(got[0].Path) != "wip/agents/S-006.md" {
		t.Fatalf("unscoped, the run should report S-006's unwritten Current state and Next steps: %+v", whole.Findings)
	}
	if got := stateFindings(scoped); len(got) != 0 {
		t.Errorf("scoped to S-004, the narrative.state on S-006's narrative should be left out: %+v", got)
	}
	if len(scoped.Findings) != len(whole.Findings)-2-unmerged || scoped.Warnings != whole.Warnings-2-unmerged || scoped.Errors != whole.Errors {
		t.Errorf("scoped findings %d warnings %d errors %d, want %d, %d, %d", len(scoped.Findings), scoped.Warnings, scoped.Errors, len(whole.Findings)-2-unmerged, whole.Warnings-2-unmerged, whole.Errors)
	}
	assertCountsMatch(t, scoped)

	unwriteState(t, root, "wip/agents/S-004.md")
	_, scoped = runScoped(t, root, nil)
	if got := stateFindings(scoped); len(got) != 2 || got[0].Outside || got[1].Outside || filepath.ToSlash(got[0].Path) != "wip/agents/S-004.md" {
		t.Errorf("scoped to S-004, its own unwritten narrative should be inside it: %+v", got)
	}
}

// ADR-0125 §2: another rule's finding on another open story's narrative stays
// a note, as a narrative.section for a section its agent removed.
func TestScopedCheckNotesAnotherNarrativeRuleOnAnotherOpenStorysNarrative(t *testing.T) {
	root := scopeProject(t)
	addStory(t, root, "S-006", "E-001", "")
	edit(t, root, "wip/agents/S-006.md", "## Open questions\n", "")
	_, scoped := runScoped(t, root, nil)
	var got []Finding
	for _, f := range scoped.Findings {
		if f.Rule == "narrative.section" {
			got = append(got, f)
		}
	}
	if len(got) != 1 || !got[0].Outside || filepath.ToSlash(got[0].Path) != "wip/agents/S-006.md" {
		t.Errorf("scoped to S-004, the narrative.section on S-006's narrative should be a note outside it: %+v", got)
	}
	assertCountsMatch(t, scoped)
}

// unwriteState puts back the template's placeholders under a fixture
// narrative's Current state and Next steps, as flai stream open writes them.
func unwriteState(t *testing.T, root, rel string) {
	t.Helper()
	edit(t, root, rel, "## Current state\ns\n\n## Next steps\n1. n\n", "## Current state\n\n## Next steps\n1.\n")
}

// stateFindings is res's narrative.state findings.
func stateFindings(res *Result) []Finding {
	var out []Finding
	for _, f := range res.Findings {
		if f.Rule == "narrative.state" {
			out = append(out, f)
		}
	}
	return out
}

// lintMarkdown gives the project a markdownlint configuration, so the wip
// markdown is linted (S-0179).
func lintMarkdown(t *testing.T, root string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, ".markdownlint.yaml"), []byte("default: true\nMD022:\n  lines_below: 0\nMD024:\n  siblings_only: true\nMD025:\n  front_matter_title: \"\"\nMD041: false\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// addCodeSpan appends to a fixture file a code span ending in a space, which
// the markdown lint reports as MD038 (I-0096).
func addCodeSpan(t *testing.T, root, rel string) {
	t.Helper()
	p := filepath.Join(root, rel)
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, append(data, "\nThe `rule: ` field.\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
}

// codeSpanFindings is res's markdown.MD038 findings.
func codeSpanFindings(res *Result) []Finding {
	var out []Finding
	for _, f := range res.Findings {
		if f.Rule == "markdown.MD038" {
			out = append(out, f)
		}
	}
	return out
}

// assertCountsMatch fails when res's warnings and outside counts are not
// those of the findings it kept.
func assertCountsMatch(t *testing.T, res *Result) {
	t.Helper()
	warnings, outside := 0, 0
	for _, f := range res.Findings {
		if f.Level == Warning {
			warnings++
		}
		if f.Outside {
			outside++
		}
	}
	if res.Warnings != warnings || res.Outside != outside {
		t.Errorf("counts should match the findings kept: warnings %d outside %d, findings give %d, %d", res.Warnings, res.Outside, warnings, outside)
	}
}

// addCancelledStory writes a story under E-001 that was cancelled from
// backlog and never archived, as S-0250 was (I-0078), and lists it in the
// epic.
func addCancelledStory(t *testing.T, root, id string) {
	t.Helper()
	story := "---\nid: " + id + "\ntype: story\nnature: feature\ntitle: Six\nstatus: cancelled\nparent: E-001" +
		"\nowner: agent\ncreated: 2026-08-25T09:00:00Z\nupdated: 2026-08-26T10:00:00Z\ntransitions:\n  - to: cancelled\n    at: 2026-08-26T10:00:00Z\n    by: alex\ntags: []\n" +
		"---\n\n# " + id + " Six\n\n## Goal\ng\n\n## Acceptance criteria\n- [ ] works\n\n## Tasks\n\n## Notes\n"
	if err := os.WriteFile(filepath.Join(root, "wip/kanban/stories", id+"-six.md"), []byte(story), 0o644); err != nil {
		t.Fatal(err)
	}
	edit(t, root, "wip/kanban/epics/E-001-epic.md", "- S-005 Five\n", "- S-005 Five\n- "+id+" Six\n")
}

// addStory writes an in-progress story under parent, with front matter
// extra, and its narrative.
func addStory(t *testing.T, root, id, parent, extra string) {
	t.Helper()
	story := "---\nid: " + id + "\ntype: story\nnature: feature\ntitle: Six\nstatus: in-progress\nparent: " + parent +
		"\nowner: agent\ncreated: 2026-08-25T09:00:00Z\nupdated: 2026-08-31T10:00:00Z\ntransitions:\n  - to: ready\n    at: 2026-08-25T10:00:00Z\n    by: agent\n  - to: in-progress\n    at: 2026-08-31T10:00:00Z\n    by: agent\ntags: []\n" + extra +
		"---\n\n# " + id + " Six\n\n## Goal\ng\n\n## Acceptance criteria\n- [ ] works\n\n## Tasks\n\n## Notes\n"
	if err := os.WriteFile(filepath.Join(root, "wip/kanban/stories", id+"-six.md"), []byte(story), 0o644); err != nil {
		t.Fatal(err)
	}
	narrative, err := os.ReadFile(filepath.Join(root, "wip/agents/S-004.md"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "wip/agents", id+".md"), []byte(strings.ReplaceAll(string(narrative), "S-004", id)), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestScopeToStoryNamesAStory(t *testing.T) {
	repo, err := workitem.Open(scopeProject(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"S-099", "T-003", "nonsense"} {
		if err := ScopeToStory(&Result{}, repo, id, nil); err == nil || !strings.Contains(err.Error(), "scope the check to") {
			t.Errorf("%s: want an error naming the scope, got %v", id, err)
		}
	}
}

// I-0174: scoped to two stories, as a merge queue batch names them, a
// finding inside the second is counted and fails --strict, and one outside
// both is a note. A wip.overlap naming one of them is a note too, a
// narrative.state on the second's narrative stays inside, and one on the
// narrative of an open story that is neither is left out, as is a
// story.unaccepted outside both (ADR-0299).
func TestScopedCheckToTwoStoriesNotesOnlyWhatIsOutsideBoth(t *testing.T) {
	root := scopeProject(t)
	edit(t, root, "wip/kanban/board.md", "in-progress: 2\n", "in-progress: 5\n")
	addStory(t, root, "S-006", "E-001", "touches: [flai]\n")
	addStory(t, root, "S-007", "E-001", "touches: [flai/cmd]\n")
	edit(t, root, "wip/kanban/stories/S-006-six.md", "\n## Notes", "\n")
	unwriteState(t, root, "wip/agents/S-006.md")
	unwriteState(t, root, "wip/agents/S-007.md")
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	scoped, err := Run(repo, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := ScopeToStories(scoped, repo, []string{"S-004", "S-6"}, nil); err != nil {
		t.Fatal(err)
	}
	find := func(rule, path string) []Finding {
		var out []Finding
		for _, f := range scoped.Findings {
			if f.Rule == rule && strings.HasSuffix(filepath.ToSlash(f.Path), path) {
				out = append(out, f)
			}
		}
		return out
	}
	if got := find("item.heading", "S-006-six.md"); len(got) != 1 || got[0].Outside {
		t.Errorf("the item.heading on the second story should be inside: %+v", got)
	}
	if got := find("story.unaccepted", "S-002-two.md"); len(got) != 0 {
		t.Errorf("the story.unaccepted on S-002, outside both, should be left out: %+v", got)
	}
	if got := find("wip.overlap", ""); len(got) != 1 || !got[0].Outside {
		t.Errorf("the overlap of S-006 and S-007 names S-006, so it should be a note: %+v", got)
	}
	if got := find("narrative.state", "wip/agents/S-006.md"); len(got) != 2 || got[0].Outside || got[1].Outside {
		t.Errorf("the narrative.state on the second story's narrative should be inside: %+v", got)
	}
	if got := find("narrative.state", "wip/agents/S-007.md"); len(got) != 0 {
		t.Errorf("the narrative.state on S-007's, open and neither story, should be left out: %+v", got)
	}
	if scoped.OK(true) {
		t.Errorf("a finding inside the second story should fail --strict: %+v", scoped.Findings)
	}
	assertCountsMatch(t, scoped)

	if err := ScopeToStories(&Result{}, repo, nil, nil); err == nil || !strings.Contains(err.Error(), "name a story") {
		t.Errorf("no story: want an error asking for one, got %v", err)
	}
}

// writeConversation writes a conversation between two stories with no dated
// entries, which the messages rule warns on (ADR-0120).
func writeConversation(t *testing.T, root, from, to string) {
	t.Helper()
	doc := "---\nid: MS-0001\ntitle: Who takes flai/cmd\nfrom: " + from + "\nto: " + to + "\nstatus: open\nparticipants: [agent-" + from + "]\ncreated: 2026-10-07T10:00:00Z\nupdated: 2026-10-07T10:00:00Z\n---\n\n# MS-0001 Who takes flai/cmd\n\n## Entries\n"
	p := filepath.Join(root, "wip/messages/MS-0001-who-takes-flai-cmd.md")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
}

// runScopedImage is runScoped with the agent.image check run over a manifest
// naming the layer images/agent/Dockerfile, which exists, and probe
// answering for its image.
func runScopedImage(t *testing.T, root string, changed []string, layerFile bool, probe ImageProbe) (*Result, *Result) {
	t.Helper()
	if layerFile {
		writeFile(t, filepath.Join(root, "images", "agent", "Dockerfile"), "ARG BASE\nFROM ${BASE}\n")
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	repo.Manifest.Agent = &manifest.Agent{Image: &manifest.AgentImage{Layer: "images/agent/Dockerfile"}}
	run := func() *Result {
		res, err := Run(repo, now)
		if err != nil {
			t.Fatal(err)
		}
		AgentImage(res, repo, probe)
		return res
	}
	whole, scoped := run(), run()
	if err := ScopeToStory(scoped, repo, "S-004", changed); err != nil {
		t.Fatal(err)
	}
	return whole, scoped
}

// imageFindings is res's agent.image findings.
func imageFindings(res *Result) []Finding {
	var out []Finding
	for _, f := range res.Findings {
		if f.Rule == "agent.image" {
			out = append(out, f)
		}
	}
	return out
}

// I-0264, ADR-0255: S-0520's close-out, run inside the agent container where
// docker is never on PATH, recorded the agent.image note on system-flow.yaml,
// which S-0520 did not change, and then stopped on the uncommitted issue
// file. Scoped to a story that changes neither the manifest nor the layer's
// Dockerfile, the three findings only the host clears are left out, with the
// counts they added; scoped to one that changes either, they are inside it,
// advisory. Unscoped, each is reported as before.
func TestScopedCheckLeavesOutAnAgentImageFindingOnlyTheHostClears(t *testing.T) {
	probes := []struct {
		name  string
		probe ImageProbe
	}{
		{"docker not on PATH", ImageProbe{Inspect: func(string) (agentimage.Info, bool, error) { return agentimage.Info{}, false, ErrNoDocker }}},
		{"docker cannot say", ImageProbe{Inspect: func(string) (agentimage.Info, bool, error) { return agentimage.Info{}, false, os.ErrDeadlineExceeded }}},
		// The harness image is built; the layer over it is not.
		{"not built", ImageProbe{Inspect: func(ref string) (agentimage.Info, bool, error) {
			return agentimage.Info{ID: "sha256:harness", Labels: map[string]string{agentimage.LabelFlai: "dev"}}, ref == harness.DefaultImages[harness.ClaudeCode], nil
		}}},
	}
	for _, p := range probes {
		for _, tc := range []struct {
			name    string
			changed []string
			inside  bool
		}{
			{"nothing of the image changed", []string{"flai/main.go"}, false},
			{"no changed path", nil, false},
			{"a file beside the layer", []string{"images/agent/README.md"}, false},
			{"the manifest changed", []string{"system-flow.yaml"}, true},
			{"the Dockerfile changed", []string{"images/agent/Dockerfile"}, true},
			{"a folder holding the Dockerfile changed", []string{"images/"}, true},
		} {
			t.Run(p.name+", "+tc.name, func(t *testing.T) {
				whole, scoped := runScopedImage(t, scopeProject(t), tc.changed, true, p.probe)
				got := imageFindings(whole)
				if len(got) != 1 || !got[0].unchecked || !got[0].advisory || got[0].Outside {
					t.Fatalf("unscoped, the run should report one unchecked agent.image finding: %+v", got)
				}
				got = imageFindings(scoped)
				if !tc.inside {
					if len(got) != 0 {
						t.Errorf("scoped to S-004, which changes %v, the finding should be left out: %+v", tc.changed, got)
					}
					if len(scoped.Findings) != len(whole.Findings)-1-unmerged || scoped.Warnings != whole.Warnings-1-unmerged || scoped.Errors != whole.Errors {
						t.Errorf("scoped findings %d warnings %d errors %d, want %d, %d, %d", len(scoped.Findings), scoped.Warnings, scoped.Errors, len(whole.Findings)-1-unmerged, whole.Warnings-1-unmerged, whole.Errors)
					}
					for _, f := range scoped.Findings {
						if f.Rule == "agent.image" {
							t.Errorf("left out, yet kept: %+v", f)
						}
					}
				} else if len(got) != 1 || got[0].Outside || !got[0].advisory {
					t.Errorf("scoped to S-004, which changes %v, the finding should be inside it, advisory: %+v", tc.changed, got)
				}
				assertCountsMatch(t, scoped)
				advisory := 0
				for _, f := range scoped.Findings {
					if f.advisory && !f.Outside {
						advisory++
					}
				}
				if scoped.Advisory != advisory {
					t.Errorf("scoped advisory %d, the findings kept give %d", scoped.Advisory, advisory)
				}
				if !scoped.OK(true) {
					t.Errorf("scoped to S-004, the run should pass --strict: %+v", scoped.Findings)
				}
			})
		}
	}
}

// ADR-0255 §1: a layer that is not a file is a story's to fix, so scoped to a
// story that does not change the manifest it stays a note outside the story,
// as any other finding there does.
func TestScopedCheckNotesAMissingLayerOutsideTheStory(t *testing.T) {
	built := ImageProbe{Inspect: func(string) (agentimage.Info, bool, error) { return agentimage.Info{ID: "sha256:built"}, true, nil }}
	whole, scoped := runScopedImage(t, scopeProject(t), []string{"flai/main.go"}, false, built)
	if got := imageFindings(whole); len(got) != 1 || got[0].unchecked || got[0].advisory || !strings.Contains(got[0].Message, "not a file") {
		t.Fatalf("unscoped, the run should report the missing layer: %+v", got)
	}
	got := imageFindings(scoped)
	if len(got) != 1 || !got[0].Outside || !strings.Contains(got[0].Message, "not a file") {
		t.Errorf("scoped to S-004, the missing layer should be a note outside it: %+v", got)
	}
	if len(scoped.Findings) != len(whole.Findings)-unmerged || scoped.Warnings != whole.Warnings-unmerged {
		t.Errorf("scoped findings %d warnings %d, want %d, %d", len(scoped.Findings), scoped.Warnings, len(whole.Findings)-unmerged, whole.Warnings-unmerged)
	}
	assertCountsMatch(t, scoped)
}

// writePlaceholder writes PLACEHOLDER, with no front matter, at rel: the
// work item file another story's agent had written for a moment (I-0344).
func writePlaceholder(t *testing.T, root, rel string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, rel), []byte("PLACEHOLDER"), 0o644); err != nil {
		t.Fatal(err)
	}
}
