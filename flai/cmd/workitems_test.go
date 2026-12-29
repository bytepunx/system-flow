package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// runIn runs the CLI with the working directory and clock fixed.
func runIn(t *testing.T, dir string, args ...string) (string, string, int) {
	t.Helper()
	return runInAt(t, dir, time.Date(2026, 9, 15, 21, 0, 0, 0, time.UTC), args...)
}

// runInAt runs the CLI with the working directory and clock fixed.
func runInAt(t *testing.T, dir string, at time.Time, args ...string) (string, string, int) {
	t.Helper()
	var out, errOut bytes.Buffer
	a := &app{configPath: configOf(t), out: &out, errOut: &errOut, cwd: dir, clock: func() time.Time { return at }}
	if f, ok := acceptForges.get(t); ok {
		a.acceptForge, a.acceptWait = f.make, f.wait
	}
	root := testRoot(t, a)
	root.SetArgs(args)
	code := 0
	if err := root.Execute(); err != nil {
		var ee *exitError
		if errors.As(err, &ee) {
			code = ee.code
			if ee.msg != "" {
				a.fail(err)
			}
		} else {
			a.fail(err)
			code = 1
		}
	}
	return out.String(), errOut.String(), code
}

func tempProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	_ = os.WriteFile(filepath.Join(root, "system-flow.yaml"), []byte("version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"), 0o644)
	for _, d := range []string{"wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents"} {
		_ = os.MkdirAll(filepath.Join(root, d), 0o755)
	}
	return root
}

func testWorkItemLifecycle(t *testing.T) {
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	inEnv(t, "FLAI_AGENT", "tester")
	root := tempProject(t)
	nested := filepath.Join(root, "wip", "kanban")

	out, errOut, code := runIn(t, nested, "epic", "new", "Big thing", "--nature", "research")
	if code != 0 || !strings.HasPrefix(out, "E-0001 Big thing") {
		t.Fatalf("epic new: %d %s %s", code, out, errOut)
	}
	_, errOut, code = runIn(t, nested, "task", "new", "Piece")
	if code == 0 || !strings.Contains(errOut, "story") {
		t.Fatalf("task without --story should fail: %s", errOut)
	}
	out, _, code = runIn(t, nested, "story", "new", "Slice", "--epic", "E-0001", "--tag", "a,b")
	if code != 0 || !strings.HasPrefix(out, "S-0001 Slice") {
		t.Fatalf("story new: %s", out)
	}
	// a story need not belong to an epic (S-0092)
	out, errOut, code = runIn(t, nested, "story", "new", "Standalone")
	if code != 0 || !strings.HasPrefix(out, "S-0002 Standalone") {
		t.Fatalf("story new without --epic: %d %s %s", code, out, errOut)
	}
	standalonePath := filepath.Join(root, "wip", "kanban", "stories", "S-0002-standalone.md")
	b0, _ := os.ReadFile(standalonePath)
	if bytes.Contains(b0, []byte("parent: E")) {
		t.Errorf("standalone story got an epic parent:\n%s", b0)
	}
	out, _, _ = runIn(t, nested, "task", "new", "Piece", "--story", "S-0001", "--json")
	var created map[string]any
	if err := json.Unmarshal([]byte(out), &created); err != nil || created["id"] != "T-0001" {
		t.Fatalf("task new --json: %v %s", err, out)
	}

	// story needs real criteria before ready
	storyPath := filepath.Join(root, "wip", "kanban", "stories", "S-0001-slice.md")
	b, _ := os.ReadFile(storyPath)
	_ = os.WriteFile(storyPath, bytes.Replace(b, []byte("- [ ]\n"), []byte("- [ ] it works\n"), 1), 0o644)

	for _, step := range [][]string{
		{"move", "S-0001", "ready"}, {"move", "S-0001", "in-progress"},
		{"stream", "open", "S-0001"}, {"stream", "log", "S-0001", "started work"},
		{"move", "T-0001", "ready"}, {"move", "T-0001", "in-progress"}, {"block", "T-0001", "--reason", "waiting"},
		{"unblock", "T-0001"}, {"move", "T-0001", "done"},
	} {
		if _, errOut, code := runIn(t, nested, step...); code != 0 {
			t.Fatalf("%v: %s", step, errOut)
		}
	}
	// review refuses a criterion neither ticked nor waived (S-0969)
	if _, errOut, code := runIn(t, nested, "move", "S-0001", "review"); code == 0 || !strings.Contains(errOut, "acceptance criterion 1 is neither ticked nor waived") {
		t.Fatalf("review with an open criterion: %d %s", code, errOut)
	}
	b, _ = os.ReadFile(storyPath)
	_ = os.WriteFile(storyPath, bytes.Replace(b, []byte("tags: "), []byte("waivers:\n  - criterion: it works\n    reason: seen in review\n    by: alex\n    at: 2026-09-15T21:00:00Z\ntags: "), 1), 0o644)
	if _, errOut, code := runIn(t, nested, "move", "S-0001", "review"); code != 0 {
		t.Fatalf("review with the criterion waived: %s", errOut)
	}
	// rewording the criterion ends its waiver, and done refuses it; waived, it
	// is accepted with its box unticked (S-1070)
	waived, _ := os.ReadFile(storyPath)
	_ = os.WriteFile(storyPath, bytes.Replace(waived, []byte("- [ ] it works"), []byte("- [ ] it works, reworded"), 1), 0o644)
	_, errOut, code = runIn(t, nested, "move", "S-0001", "done")
	if code == 0 || !strings.Contains(errOut, "unchecked") {
		t.Fatalf("done with a criterion neither ticked nor waived should fail: %s", errOut)
	}
	_ = os.WriteFile(storyPath, waived, 0o644)
	// Moving a story to done is acceptance (S-0046): outside git that is the
	// transition plus the archive, so the story leaves the board at once.
	out, errOut, code = runIn(t, nested, "move", "S-0001", "done", "--by", "alex")
	if code != 0 || !strings.Contains(out, "accepted S-0001: done, 3 items archived") {
		t.Fatalf("done: %s %s", out, errOut)
	}
	out, _, _ = runIn(t, nested, "show", "S-0001")
	if !strings.Contains(out, "story · feature · done") || !strings.Contains(out, "T-0001  done") || !strings.Contains(out, "by alex") {
		t.Errorf("show:\n%s", out)
	}
	if _, err := os.Stat(storyPath); err == nil {
		t.Error("the accepted story should have left the kanban folder")
	}
	out, _, _ = runIn(t, nested, "board", "--all")
	// nor E-0001, accepted with its only story (S-0200)
	if strings.Contains(out, "S-0001") || strings.Contains(out, "E-0001") {
		t.Errorf("board should no longer list the accepted story or its epic:\n%s", out)
	}
	out, _, code = runIn(t, nested, "archive", "--dry-run")
	if code != 0 || !strings.Contains(out, "nothing to archive") {
		t.Fatalf("archive dry run after acceptance: %s", out)
	}
	if _, err := os.Stat(filepath.Join(root, "wip", "archive", "agents", "S-0001.md")); err != nil {
		t.Error("narrative not archived")
	}
	idx, _ := os.ReadFile(filepath.Join(root, "wip", "agents", "index.md"))
	if strings.Contains(string(idx), "S-0001") {
		t.Error("index still lists archived stream")
	}
	out, _, _ = runIn(t, nested, "show", "S-0001")
	if !strings.Contains(out, "archived") {
		t.Errorf("show archived:\n%s", out)
	}
}

// S-1064 criterion 1: flai show prints each ticked criterion's evidence, the
// commit by its short hash, the files, and the test, and none for a criterion
// the operator ticked or for a story with none; --json gives it in item.
func TestShowGivesTheEvidenceOfEachTickedCriterion(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	if _, errOut, code := runIn(t, root, "story", "new", "Slice"); code != 0 {
		t.Fatal(errOut)
	}
	file := filepath.Join(root, "wip/kanban/stories/S-0001-slice.md")
	data, _ := os.ReadFile(file)
	s := strings.Replace(string(data), "- [ ]\n", "- [x] it works\n- [x] ticked by the operator\n", 1)
	_ = os.WriteFile(file, []byte(s), 0o644)
	if out, _, _ := runIn(t, root, "show", "S-0001"); strings.Contains(out, "evidence") {
		t.Errorf("show of a story with no evidence:\n%s", out)
	}

	ev := "evidence:\n  - criterion: it works\n    commit: 0123456789abcdef0123456789abcdef01234567\n    files: [flai/cmd/items.go, flai/cmd/workitems_test.go]\n    test: TestShow\n    by: claude\n    at: 2026-12-28T20:00:00Z\ntags: "
	_ = os.WriteFile(file, []byte(strings.Replace(s, "tags: ", ev, 1)), 0o644)
	out, errOut, code := runIn(t, root, "show", "S-0001")
	want := "  criterion 1 evidence by claude at 2026-12-28T20:00:00Z: commit 0123456789ab, files flai/cmd/items.go, flai/cmd/workitems_test.go, test: TestShow\n"
	if code != 0 || !strings.Contains(out, want) || strings.Contains(out, "criterion 2 evidence") {
		t.Errorf("show: %d %s\n%s", code, errOut, out)
	}
	out, _, _ = runIn(t, root, "show", "S-0001", "--json")
	var got struct {
		Item struct {
			Evidence []struct {
				Criterion string   `json:"criterion"`
				Commit    string   `json:"commit"`
				Files     []string `json:"files"`
				Test      string   `json:"test"`
			} `json:"evidence"`
		} `json:"item"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("show --json: %v %s", err, out)
	}
	if e := got.Item.Evidence; len(e) != 1 || e[0].Criterion != "it works" || e[0].Commit != "0123456789abcdef0123456789abcdef01234567" || strings.Join(e[0].Files, ",") != "flai/cmd/items.go,flai/cmd/workitems_test.go" || e[0].Test != "TestShow" {
		t.Errorf("show --json evidence: %+v", e)
	}
}

func TestCommandsOutsideProject(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	_, errOut, code := runIn(t, t.TempDir(), "board")
	if code == 0 || !strings.Contains(errOut, "system-flow.yaml") {
		t.Fatalf("expected manifest error: %s", errOut)
	}
}
