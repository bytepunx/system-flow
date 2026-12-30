package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// blockProject is a project with story S-0001 in progress.
func blockProject(t *testing.T) string {
	t.Helper()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	must := func(args ...string) {
		t.Helper()
		if _, errOut, code := runIn(t, root, args...); code != 0 {
			t.Fatalf("%v: %s", args, errOut)
		}
	}
	must("epic", "new", "Epic")
	must("story", "new", "Waits", "--epic", "E-0001")
	file := filepath.Join(root, "wip/kanban/stories/S-0001-waits.md")
	s, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(strings.Replace(string(s), "- [ ]\n", "- [ ] ok\n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	must("move", "S-0001", "ready")
	must("move", "S-0001", "in-progress")
	return root
}

func storyOf(t *testing.T, root string) *workitem.Item {
	t.Helper()
	r, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	it, err := r.Get("S-0001")
	if err != nil {
		t.Fatal(err)
	}
	return it
}

// S-1094, ADR-0418: flai block --until moves a story in progress back to
// ready, says so, and tells its agent to end; --json gives the date and the
// state; without --until the story keeps its column and today's answer.
func TestBlockUntilADateFreesTheLane(t *testing.T) {
	const reason = "until 2027-01-04T00:00:00Z: the weeks end then"
	args := []string{"block", "S-0001", "--until", "2027-01-04", "--reason", "the weeks end then"}
	t.Run("text", func(t *testing.T) {
		root := blockProject(t)
		t.Setenv("FLAI_STORY", "S-0001")
		out, errOut, code := runIn(t, root, args...)
		if code != 0 {
			t.Fatal(errOut)
		}
		for _, want := range []string{"S-0001 blocked " + reason, "S-0001 → ready", "E-0001 → ready", "flai serve clears the block", "end your session now"} {
			if !strings.Contains(out, want) {
				t.Errorf("no %q in:\n%s", want, out)
			}
		}
		if it := storyOf(t, root); it.Status != workitem.Ready || !it.IsBlocked() {
			t.Errorf("%s, blocked %+v", it.Status, it.Blocked)
		}
	})
	t.Run("json", func(t *testing.T) {
		out, errOut, code := runIn(t, blockProject(t), append(args, "--json")...)
		var got map[string]any
		if err := json.Unmarshal([]byte(out), &got); code != 0 || err != nil {
			t.Fatalf("%d %v %s", code, err, errOut)
		}
		for k, want := range map[string]any{"id": "S-0001", "blocked": true, "reason": reason, "until": "2027-01-04T00:00:00Z", "status": "ready"} {
			if got[k] != want {
				t.Errorf("%s = %v, want %v", k, got[k], want)
			}
		}
	})
	t.Run("without a date", func(t *testing.T) {
		root := blockProject(t)
		out, errOut, code := runIn(t, root, "block", "S-0001", "--reason", "waiting on X")
		if it := storyOf(t, root); code != 0 || out != "S-0001 blocked: waiting on X\n" || it.Status != workitem.InProgress || !it.IsBlocked() {
			t.Errorf("%d %q %s: %s, %+v", code, out, errOut, it.Status, it.Blocked)
		}
	})
}

func TestBlockUntilADateItCannotReadOrThatHasPassedWritesNothing(t *testing.T) {
	root := blockProject(t)
	before := treeOf(t, root)
	for until, want := range map[string]string{"": "neither a date", "next week": "neither a date", "2026-09-15": "has come already"} {
		_, errOut, code := runIn(t, root, "block", "S-0001", "--until", until, "--reason", "x")
		if code == 0 || !strings.Contains(errOut, want) {
			t.Errorf("--until %q: %d %s, want %q", until, code, errOut, want)
		}
	}
	for p, s := range treeOf(t, root) {
		if before[p] != s {
			t.Errorf("%s was written", p)
		}
	}
}
