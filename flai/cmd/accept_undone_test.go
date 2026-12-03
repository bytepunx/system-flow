package cmd

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// S-0868: a story branch that, rebased onto main, removes a line main added
// since its old base, as a revert replayed over main's identical change does
// (I-0124), is accepted as it is, whether the story was synced before review
// or the acceptance's own rebase meets main's change: the dry run carries no
// undoes_main and no blocker, and the acceptance lands the branch's content
// on main and removes its worktree and branch.
func TestAcceptLandsABranchThatRemovesMainsLines(t *testing.T) {
	t.Parallel()
	for name, synced := range map[string]bool{"synced before review": true, "rebased by the acceptance": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			root, wt := removingStoryInReview(t, synced)
			if !synced {
				if err := os.WriteFile(filepath.Join(root, "docs", "guide.md"), []byte("line one\nline two\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				gitIn(t, root, "commit", "-q", "-am", "feat: [S-0002] line two")
			}
			js, errOut, code := runIn(t, root, "accept", "S-0001", "--dry-run", "--json")
			if code != 0 {
				t.Fatalf("flai accept --dry-run: %d %s", code, errOut)
			}
			var dry map[string]json.RawMessage
			if err := json.Unmarshal([]byte(js), &dry); err != nil {
				t.Fatalf("%v: %s", err, js)
			}
			if undoes, has := dry["undoes_main"]; has {
				t.Errorf("the preview must carry no undoes_main: %s", undoes)
			}
			if blockers, has := dry["blockers"]; has {
				t.Errorf("the preview must list no blocker: %s", blockers)
			}

			if _, errOut, code := runIn(t, root, "accept", "S-0001"); code != 0 {
				t.Fatalf("a branch that removes main's line must be accepted: %d %s", code, errOut)
			}
			if got := gitIn(t, root, "show", "main:docs/guide.md"); got != "line one" {
				t.Errorf("main must hold the branch's content: %q", got)
			}
			if gitIn(t, root, "branch", "--list", "story/S-0001") != "" {
				t.Error("the accepted story's branch must be gone")
			}
			if _, err := os.Stat(wt); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("the accepted story's worktree must be gone: %v", err)
			}
		})
	}
}

// removingStoryInReview makes a project with story S-0001 in review whose
// branch added line two to docs/guide.md and reverted it, as S-0232 did in
// I-0124, and returns the main checkout and the story's worktree. With
// mainFirst, main makes the same change and the story is synced before
// review, which replays the revert over main's change; without it, main is
// left for the caller.
func removingStoryInReview(t *testing.T, mainFirst bool) (root, wt string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root = tempProject(t)
	for _, d := range []string{"wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents", "wip/archive", "design"} {
		_ = os.MkdirAll(filepath.Join(root, d), 0o755)
		_ = os.WriteFile(filepath.Join(root, d, ".gitkeep"), nil, 0o644)
	}
	_ = os.MkdirAll(filepath.Join(root, "docs"), 0o755)
	_ = os.WriteFile(filepath.Join(root, "docs", "guide.md"), []byte("line one\n"), 0o644)
	_ = os.WriteFile(filepath.Join(root, ".gitignore"), []byte(".flai-cache/\n"), 0o644)
	gitIn(t, root, "init", "-q", "-b", "main")
	gitIn(t, root, "config", "user.email", "t@t")
	gitIn(t, root, "config", "user.name", "t")
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "init")
	for _, args := range [][]string{{"epic", "new", "Epic"}, {"story", "new", "Undoing", "--epic", "E-0001"}} {
		if _, errOut, code := runIn(t, root, args...); code != 0 {
			t.Fatal(errOut)
		}
	}
	storyFile := filepath.Join(root, "wip/kanban/stories/S-0001-undoing.md")
	s, _ := os.ReadFile(storyFile)
	_ = os.WriteFile(storyFile, []byte(strings.Replace(string(s), "## Acceptance criteria\n- [ ]\n", "## Acceptance criteria\n- [x] done\n", 1)), 0o644)
	for _, args := range [][]string{
		{"move", "S-0001", "ready"}, {"move", "S-0001", "in-progress"}, {"stream", "open", "S-0001"},
		{"task", "new", "Do it", "--story", "S-0001"},
		{"move", "T-0001", "ready"}, {"move", "T-0001", "in-progress"}, {"move", "T-0001", "done"},
	} {
		if _, errOut, code := runIn(t, root, args...); code != 0 {
			t.Fatalf("flai %v: %s", args, errOut)
		}
	}
	wt = filepath.Join(root, ".flai-cache", "worktrees", "S-0001")
	guide := filepath.Join(wt, "docs", "guide.md")
	_ = os.WriteFile(guide, []byte("line one\nline two\n"), 0o644)
	gitIn(t, wt, "commit", "-q", "-am", "feat: [S-0001] line two")
	_ = os.WriteFile(guide, []byte("line one\n"), 0o644)
	gitIn(t, wt, "commit", "-q", "-am", "revert: [S-0001] line two, as main of the time")
	if mainFirst {
		_ = os.WriteFile(filepath.Join(root, "docs", "guide.md"), []byte("line one\nline two\n"), 0o644)
		gitIn(t, root, "commit", "-q", "-am", "feat: [S-0002] line two")
		if _, errOut, code := runIn(t, root, "stream", "sync", "S-0001"); code != 0 {
			t.Fatalf("flai stream sync: %s", errOut)
		}
		if got, _ := os.ReadFile(guide); string(got) != "line one\n" {
			t.Fatalf("the sync did not replay the revert over main's change: %q", got)
		}
	}
	if _, errOut, code := runIn(t, root, "move", "S-0001", "review"); code != 0 {
		t.Fatal(errOut)
	}
	return root, wt
}
