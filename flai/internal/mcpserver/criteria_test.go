package mcpserver

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// criteriaFixture is setup with the story's criteria three boxes, the second
// ticked, and a box in its notes that is not a criterion.
func criteriaFixture(t *testing.T) (*fixture, string) {
	t.Helper()
	f := setup(t)
	data, err := os.ReadFile(f.story.Path)
	if err != nil {
		t.Fatal(err)
	}
	s := strings.Replace(string(data), "- [x] works\n", "- [ ] one\n- [x] two\n- [ ] three\n", 1)
	s = strings.TrimRight(s, "\n") + "\n\n- [ ] a note, not a criterion\n"
	if !strings.Contains(s, "- [ ] three\n") || !strings.Contains(s, "## Notes") {
		t.Fatalf("the fixture's story is not as expected:\n%s", s)
	}
	if err := os.WriteFile(f.story.Path, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
	return f, s
}

// criteria is the criteria a criteria_tick answer lists, as "n:ticked:text".
func criteria(t *testing.T, out map[string]any) string {
	t.Helper()
	list, ok := out["criteria"].([]any)
	if !ok {
		t.Fatalf("criteria is not a list: %v", out["criteria"])
	}
	var got []string
	for _, c := range list {
		m := c.(map[string]any)
		mark := " "
		if m["ticked"] == true {
			mark = "x"
		}
		got = append(got, fmt.Sprintf("%v:%s:%v", m["n"], mark, m["text"]))
	}
	return strings.Join(got, ",")
}

// S-0282: criteria_tick ticks and unticks a story's criteria by number, and
// changes those boxes and nothing else, the box in the notes left alone;
// nothing is committed, and the answer lists the criteria after the write.
func TestCriteriaTickTicksAndUnticksByNumber(t *testing.T) {
	t.Parallel()
	f, before := criteriaFixture(t)
	got, _ := f.call(t, "item_get", map[string]any{"id": f.story.ID})
	hash := got["hash"].(string)

	out, failed := f.call(t, "criteria_tick", map[string]any{"id": f.story.ID, "hash": hash, "tick": []int{1, 3}, "untick": []int{2}, "evidence": tickEvFor(1, 3)})
	if failed != "" {
		t.Fatal(failed)
	}
	if c := criteria(t, out); c != "1:x:one,2: :two,3:x:three" {
		t.Errorf("criteria after: %s", c)
	}
	if out["id"] != f.story.ID || out["hash"] == hash || len(out["hash"].(string)) != 64 || out["unchanged"] == true ||
		strings.Join(toStrings(out["changed"]), ",") != "criteria,evidence" || out["path"] != "wip/kanban/stories/"+filepath.Base(f.story.Path) {
		t.Errorf("answer: %v", out)
	}
	data, _ := os.ReadFile(f.story.Path)
	after := string(data)
	want := strings.Replace(before, "- [ ] one\n- [x] two\n- [ ] three\n", "- [x] one\n- [ ] two\n- [x] three\n", 1)
	// the edit stamps updated: and writes evidence:, which are front matter
	// flai owns; the body below it is byte for byte what was asked
	if i, j := strings.Index(after, "\n# "), strings.Index(want, "\n# "); i < 0 || j < 0 || after[i:] != want[j:] {
		t.Errorf("the file:\n%s\nwant below the front matter:\n%s", after, want)
	}
	if !strings.Contains(after, "- [ ] a note, not a criterion\n") {
		t.Errorf("the box in the notes changed:\n%s", after)
	}
	if got, _ := f.call(t, "item_get", map[string]any{"id": f.story.ID}); got["hash"] != out["hash"] {
		t.Errorf("the hash returned is not the file's: %v, item_get %v", out["hash"], got["hash"])
	}

	// unticking with the new hash, and ticking what is ticked, changes only
	// the one box
	out, failed = f.call(t, "criteria_tick", map[string]any{"id": f.story.ID, "hash": out["hash"], "tick": []int{1}, "untick": []int{3}, "evidence": tickEvFor(1)})
	if failed != "" {
		t.Fatal(failed)
	}
	if c := criteria(t, out); c != "1:x:one,2: :two,3: :three" {
		t.Errorf("criteria after the untick: %s", c)
	}
	// a write that changes nothing says so and lists the criteria as they are
	out, failed = f.call(t, "criteria_tick", map[string]any{"id": f.story.ID, "tick": []int{1}, "evidence": tickEvFor(1)})
	if failed != "" || out["unchanged"] != true || len(toStringsOrNone(out["changed"])) != 0 || criteria(t, out) != "1:x:one,2: :two,3: :three" {
		t.Errorf("an unchanged tick: %v %s", out, failed)
	}
}

// S-0282: a number with no box, a stale hash, and a closed or archived item
// are refused, and nothing is written.
func TestCriteriaTickRefusesWithoutWriting(t *testing.T) {
	t.Parallel()
	f, before := criteriaFixture(t)
	got, _ := f.call(t, "item_get", map[string]any{"id": f.story.ID})
	hash := got["hash"].(string)
	unchanged := func(what string) {
		t.Helper()
		if data, _ := os.ReadFile(f.story.Path); string(data) != before {
			t.Errorf("%s wrote the file:\n%s", what, data)
		}
	}

	if _, failed := f.call(t, "criteria_tick", map[string]any{"id": f.story.ID, "hash": hash, "tick": []int{1, 4}}); !strings.Contains(failed, "there is no acceptance criterion 4") {
		t.Errorf("out of range: %q", failed)
	}
	unchanged("a number out of range")
	if _, failed := f.call(t, "criteria_tick", map[string]any{"id": f.story.ID, "tick": []int{0}}); !strings.Contains(failed, "no acceptance criterion 0") {
		t.Errorf("zero: %q", failed)
	}
	if _, failed := f.call(t, "criteria_tick", map[string]any{"id": f.story.ID, "tick": []int{1}, "untick": []int{1}}); !strings.Contains(failed, "both to tick and to untick") {
		t.Errorf("both: %q", failed)
	}
	if _, failed := f.call(t, "criteria_tick", map[string]any{"id": f.story.ID}); !strings.Contains(failed, "name the acceptance criteria") {
		t.Errorf("none named: %q", failed)
	}
	unchanged("a refused tick")

	// changed meanwhile: the stale hash is refused, even with numbers that
	// would be out of range in the file now
	edited := strings.Replace(before, "- [ ] three\n", "- [ ] three\n- [ ] four\n", 1)
	if err := os.WriteFile(f.story.Path, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	before = edited
	if _, failed := f.call(t, "criteria_tick", map[string]any{"id": f.story.ID, "hash": hash, "tick": []int{3}}); !strings.Contains(failed, "changed after it was loaded") {
		t.Errorf("a stale hash: %q", failed)
	}
	unchanged("a stale hash")

	// a closed story, and an archived one
	closed, _ := f.repo.Create(workitem.NewOptions{Type: workitem.Story, Title: "Closed", Owner: "alex", Now: t0, Body: "## Goal\n\nG.\n\n## Acceptance criteria\n- [ ] it works\n\n## Tasks\n\n## Notes\n"})
	if _, err := f.repo.Transition(closed, workitem.Cancelled, "alex", "not needed", t0); err != nil {
		t.Fatal(err)
	}
	if _, failed := f.call(t, "criteria_tick", map[string]any{"id": closed.ID, "tick": []int{1}}); !strings.Contains(failed, "a closed item is not edited") {
		t.Errorf("a closed story: %q", failed)
	}
	archived := filepath.Join(f.repo.Root, "wip/archive/kanban/stories/S-0900-done.md")
	content := "---\nid: S-0900\ntype: story\nnature: feature\ntitle: Done\nstatus: done\n---\n# S-0900 Done\n\n## Goal\n\nG.\n\n## Acceptance criteria\n- [ ] it works\n"
	_ = os.MkdirAll(filepath.Dir(archived), 0o755)
	if err := os.WriteFile(archived, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, failed := f.call(t, "criteria_tick", map[string]any{"id": "S-0900", "tick": []int{1}}); !strings.Contains(failed, "archived") {
		t.Errorf("an archived story: %q", failed)
	}
	if data, _ := os.ReadFile(archived); string(data) != content {
		t.Errorf("the archived story was written:\n%s", data)
	}
}

// I-0182, ADR-0197: a story another agent has just started, its narrative
// unwritten, does not refuse a tick of this story. The race the issue saw,
// that story started between the tick's two runs of the check, needs
// itemedit's seam between them, which its own tests use; here the started
// story is there before the tick, as the tool meets it a moment later.
func TestCriteriaTickStandsBesideAStoryJustStarted(t *testing.T) {
	t.Parallel()
	f, _ := criteriaFixture(t)
	other, err := f.repo.Create(workitem.NewOptions{Type: workitem.Story, Title: "Other", Owner: "bob", Now: t0,
		Body: "## Goal\n\nG.\n\n## Acceptance criteria\n- [ ] it works\n\n## Tasks\n\n## Notes\n"})
	if err != nil {
		t.Fatal(err)
	}
	for _, st := range []string{workitem.Ready, workitem.InProgress} {
		other, _ = f.repo.Get(other.ID)
		if _, err := f.repo.Transition(other, st, "bob", "", t0); err != nil {
			t.Fatal(err)
		}
	}
	other, _ = f.repo.Get(other.ID)
	if _, err := f.repo.OpenStream(other, workitem.StreamOptions{Agent: "bob", Now: t0}); err != nil {
		t.Fatal(err)
	}
	out, failed := f.call(t, "criteria_tick", map[string]any{"id": f.story.ID, "tick": []int{1}, "evidence": tickEvFor(1)})
	if failed != "" {
		t.Fatalf("a story just started refused the tick: %s", failed)
	}
	if c := criteria(t, out); c != "1:x:one,2:x:two,3: :three" {
		t.Errorf("criteria after: %s", c)
	}
}

func toStringsOrNone(v any) []string {
	if v == nil {
		return nil
	}
	return toStrings(v)
}

// tickEvFor is criteria_tick's evidence for each of ns, the same for each.
func tickEvFor(ns ...int) []map[string]any {
	out := make([]map[string]any, len(ns))
	for i, n := range ns {
		out[i] = map[string]any{"n": n, "commit": "abc123", "files": []string{"flai/internal/mcpserver/criteria.go"}, "test": "TestCriteriaTick"}
	}
	return out
}

// tickEvOf is the evidence the answer's criterion n carries, nil without.
func tickEvOf(t *testing.T, out map[string]any, n int) map[string]any {
	t.Helper()
	list, _ := out["criteria"].([]any)
	if n < 1 || n > len(list) {
		t.Fatalf("no criterion %d in %v", n, out["criteria"])
	}
	ev, _ := list[n-1].(map[string]any)["evidence"].(map[string]any)
	return ev
}

// S-1064, ADR-0404 §2: a tick's evidence is kept in the story's front matter
// with who gave it and when, and the answer's criteria carry it; ticking the
// ticked criterion again with new evidence replaces it, and an untick, which
// needs none, drops it.
func TestCriteriaTickKeepsItsEvidence(t *testing.T) {
	t.Parallel()
	f, _ := criteriaFixture(t)
	out, failed := f.call(t, "criteria_tick", map[string]any{"id": f.story.ID, "tick": []int{1}, "evidence": tickEvFor(1)})
	if failed != "" {
		t.Fatal(failed)
	}
	ev := tickEvOf(t, out, 1)
	if ev["criterion"] != "one" || ev["commit"] != "abc123" || fmt.Sprint(ev["files"]) != "[flai/internal/mcpserver/criteria.go]" || ev["test"] != "TestCriteriaTick" || ev["by"] != "claude" || ev["at"] != "2026-09-18T17:01:00Z" {
		t.Errorf("the answer's evidence: %v", ev)
	}
	if tickEvOf(t, out, 2) != nil {
		t.Errorf("a criterion ticked without evidence has some: %v", out["criteria"])
	}
	data, _ := os.ReadFile(f.story.Path)
	if !strings.Contains(string(data), "evidence:\n  - criterion: one\n    commit: abc123\n    files: [flai/internal/mcpserver/criteria.go]\n    test: TestCriteriaTick\n    by: claude\n    at: 2026-09-18T17:01:00Z\n") {
		t.Errorf("the story's front matter:\n%s", data)
	}

	again := []map[string]any{{"n": 1, "commit": "def456", "files": []string{"flai/internal/itemedit/criteria.go"}, "test": "flai test flai"}}
	out, failed = f.call(t, "criteria_tick", map[string]any{"id": f.story.ID, "tick": []int{1}, "evidence": again})
	if failed != "" || out["unchanged"] == true || strings.Join(toStrings(out["changed"]), ",") != "evidence" || tickEvOf(t, out, 1)["commit"] != "def456" {
		t.Errorf("a tick again with new evidence: %v %s", out, failed)
	}
	if data, _ := os.ReadFile(f.story.Path); strings.Count(string(data), "- criterion:") != 1 || strings.Contains(string(data), "abc123") {
		t.Errorf("the new evidence did not replace the old:\n%s", data)
	}

	out, failed = f.call(t, "criteria_tick", map[string]any{"id": f.story.ID, "untick": []int{1}})
	if failed != "" || tickEvOf(t, out, 1) != nil {
		t.Errorf("an untick: %v %s", out, failed)
	}
	if data, _ := os.ReadFile(f.story.Path); strings.Contains(string(data), "evidence:") {
		t.Errorf("the untick kept the evidence:\n%s", data)
	}
}

// S-1064, ADR-0404 §2: a tick without evidence for each criterion it ticks,
// with evidence for one it does not, or with evidence lacking a part, is
// refused naming what to give, and nothing is written.
func TestCriteriaTickRefusesATickWithoutEvidence(t *testing.T) {
	t.Parallel()
	f, before := criteriaFixture(t)
	for name, c := range map[string]struct {
		in   map[string]any
		says []string
	}{
		"none":         {map[string]any{"tick": []int{1}}, []string{"criterion 1 has none", "commit", "files", "test"}},
		"one of two":   {map[string]any{"tick": []int{1, 3}, "evidence": tickEvFor(1)}, []string{"criterion 3 has none"}},
		"neither":      {map[string]any{"tick": []int{1, 3}}, []string{"criteria 1, 3 have none"}},
		"not ticked":   {map[string]any{"tick": []int{1}, "evidence": tickEvFor(1, 3)}, []string{"evidence names criterion 3, which tick does not"}},
		"an untick's":  {map[string]any{"untick": []int{2}, "evidence": tickEvFor(2)}, []string{"evidence names criterion 2, which tick does not"}},
		"twice":        {map[string]any{"tick": []int{1}, "evidence": tickEvFor(1, 1)}, []string{"criterion 1 twice"}},
		"no files":     {map[string]any{"tick": []int{1}, "evidence": []map[string]any{{"n": 1, "commit": "abc", "test": "TestA"}}}, []string{"criterion 1's evidence.files is required"}},
		"no test":      {map[string]any{"tick": []int{1}, "evidence": []map[string]any{{"n": 1, "commit": "abc", "files": []string{"a.go"}}}}, []string{"criterion 1's evidence.test is required"}},
		"a path out":   {map[string]any{"tick": []int{1}, "evidence": []map[string]any{{"n": 1, "commit": "abc", "files": []string{"../a.go"}, "test": "TestA"}}}, []string{"is not a path from the repository root"}},
		"no criterion": {map[string]any{"tick": []int{9}, "evidence": tickEvFor(9)}, []string{"there is no acceptance criterion 9"}},
	} {
		c.in["id"] = f.story.ID
		_, failed := f.call(t, "criteria_tick", c.in)
		for _, want := range c.says {
			if !strings.Contains(failed, want) {
				t.Errorf("%s: %q, want %q", name, failed, want)
			}
		}
	}
	if data, _ := os.ReadFile(f.story.Path); string(data) != before {
		t.Errorf("a refused tick wrote the story:\n%s", data)
	}
	if out, failed := f.call(t, "criteria_tick", map[string]any{"id": f.story.ID, "untick": []int{2}}); failed != "" || criteria(t, out) != "1: :one,2: :two,3: :three" {
		t.Errorf("an untick needs no evidence: %v %s", out, failed)
	}
}

// S-1064, ADR-0404 §2: the commit is resolved to its full hash in the story's
// worktree, and one its git does not know is refused naming the story's
// branch, writing nothing.
func TestCriteriaTickResolvesTheCommitInTheWorktree(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	t.Parallel()
	f := setupWith(t, func(o *Options) { o.Runner = execx.System{} })
	wt := f.repo.WorktreePath(f.story.ID)
	if err := os.MkdirAll(wt, 0o755); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) string {
		t.Helper()
		out, err := (execx.System{}).Run(wt, "git", args...)
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
		return strings.TrimSpace(out)
	}
	git("init", "-q", "-b", "story/"+f.story.ID)
	git("-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "one")
	head := git("rev-parse", "HEAD")
	before, _ := os.ReadFile(f.story.Path)

	ev := []map[string]any{{"n": 1, "commit": "no-such-commit", "files": []string{"a.go"}, "test": "TestA"}}
	if _, failed := f.call(t, "criteria_tick", map[string]any{"id": f.story.ID, "tick": []int{1}, "evidence": ev}); !strings.Contains(failed, `"no-such-commit" is not a commit git knows`) || !strings.Contains(failed, "story/"+f.story.ID) {
		t.Errorf("an unknown commit: %q", failed)
	}
	if data, _ := os.ReadFile(f.story.Path); string(data) != string(before) {
		t.Errorf("the refused tick wrote the story:\n%s", data)
	}
	ev[0]["commit"] = head[:9]
	out, failed := f.call(t, "criteria_tick", map[string]any{"id": f.story.ID, "tick": []int{1}, "evidence": ev})
	if failed != "" || tickEvOf(t, out, 1)["commit"] != head {
		t.Errorf("a short hash: %v %s, want %s", out, failed, head)
	}
}

// stopEvFormulaFixture is criteriaFixture with the story a formula's
// instance, and the ID of a done task of another story.
func stopEvFormulaFixture(t *testing.T) (*fixture, string) {
	t.Helper()
	f, s := criteriaFixture(t)
	if err := os.WriteFile(f.story.Path, []byte(strings.Replace(s, "---\n", "---\nformula: release\n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	other, err := f.repo.Create(workitem.NewOptions{Type: workitem.Story, Title: "Other", Parent: f.story.Parent, Owner: "alex", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	theirs, err := f.repo.Create(workitem.NewOptions{Type: workitem.Task, Title: "Theirs", Parent: other.ID, Owner: "alex", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	stopEvSetStatus(t, f.repo, theirs.ID, "done")
	return f, theirs.ID
}

// stopEvSetStatus writes status as the item id's, as a move to it would leave
// it.
func stopEvSetStatus(t *testing.T, repo *workitem.Repo, id, status string) {
	t.Helper()
	it, err := repo.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	it.Status = status
	if err := repo.Save(it); err != nil {
		t.Fatal(err)
	}
}

// S-1064 criterion 1, ADR-0404 §5: a formula's instance ticks a criterion
// with its step's task in place of a commit, files, and a test, kept in its
// evidence; a task of another story, or one not done or cancelled yet, is
// refused, writing nothing.
func TestCriteriaTickTakesAFormulaStepsTask(t *testing.T) {
	t.Parallel()
	f, theirs := stopEvFormulaFixture(t)
	before, _ := os.ReadFile(f.story.Path)
	tick := func(task string) (map[string]any, string) {
		return f.call(t, "criteria_tick", map[string]any{"id": f.story.ID, "tick": []int{1}, "evidence": []map[string]any{{"n": 1, "task": task}}})
	}
	if _, failed := tick(f.task.ID); !strings.Contains(failed, "criterion 1's evidence names task "+f.task.ID+", which is backlog, not done or cancelled") {
		t.Errorf("a task not done: %q", failed)
	}
	if _, failed := tick(theirs); !strings.Contains(failed, "names task "+theirs+", which is not one of "+f.story.ID+"'s tasks") {
		t.Errorf("another story's task: %q", failed)
	}
	if _, failed := f.call(t, "criteria_tick", map[string]any{"id": f.story.ID, "tick": []int{1}, "evidence": []map[string]any{{"n": 1, "task": f.task.ID, "commit": "abc", "files": []string{"a.go"}, "test": "TestA"}}}); !strings.Contains(failed, "task stands in place of the commit, the files, and the test") {
		t.Errorf("a task beside a commit: %q", failed)
	}
	if data, _ := os.ReadFile(f.story.Path); string(data) != string(before) {
		t.Errorf("a refused tick wrote the story:\n%s", data)
	}

	stopEvSetStatus(t, f.repo, f.task.ID, "done")
	// the task as typed, unpadded, is kept in its canonical padding
	out, failed := tick(strings.Replace(f.task.ID, "T-0", "t-", 1))
	if failed != "" || tickEvOf(t, out, 1)["task"] != f.task.ID || tickEvOf(t, out, 1)["commit"] != "" {
		t.Fatalf("a done step task: %v %s", out, failed)
	}
	if data, _ := os.ReadFile(f.story.Path); !strings.Contains(string(data), "evidence:\n  - criterion: one\n    task: "+f.task.ID+"\n    by: claude\n") {
		t.Errorf("the story's evidence:\n%s", data)
	}
}

// S-1064, ADR-0404 §5: a task as evidence is refused on a story with no
// formula:, naming what to give instead, and nothing is written.
func TestCriteriaTickRefusesATaskOutsideAFormula(t *testing.T) {
	t.Parallel()
	f, _ := criteriaFixture(t)
	stopEvSetStatus(t, f.repo, f.task.ID, "done")
	before, _ := os.ReadFile(f.story.Path)
	_, failed := f.call(t, "criteria_tick", map[string]any{"id": f.story.ID, "tick": []int{1}, "evidence": []map[string]any{{"n": 1, "task": f.task.ID}}})
	if !strings.Contains(failed, "task is only for a story with formula") || !strings.Contains(failed, "name the commit, the files, and the test") {
		t.Errorf("a task outside a formula: %q", failed)
	}
	if data, _ := os.ReadFile(f.story.Path); string(data) != string(before) {
		t.Errorf("the refused tick wrote the story:\n%s", data)
	}
}

// S-1069 criterion 3, ADR-0405 §2, §3, ADR-0404 §1: what follows a verifier's
// review that finds a ticked criterion unmet, with the tools the story's agent
// uses. The agent ticks each criterion with evidence; the review finds the
// second unmet, and the agent unticks it with criteria_tick, which drops its
// evidence and keeps the others'; item_move to review is then refused, naming
// it, and the story stays in progress. Ticked again with new evidence, the
// files the review names, or waived by the operator, it lets the move through.
func TestAnUnmetCriterionIsUntickedAndHoldsTheMoveToReview(t *testing.T) {
	t.Parallel()
	for _, then := range []string{"ticked again", "waived"} {
		t.Run(then, func(t *testing.T) {
			t.Parallel()
			f, _ := criteriaFixture(t)
			for _, to := range []string{"ready", "in-progress", "done"} {
				if _, failed := f.call(t, "item_move", map[string]any{"id": f.task.ID, "to": to}); failed != "" {
					t.Fatal(failed)
				}
			}
			out, failed := f.call(t, "criteria_tick", map[string]any{"id": f.story.ID, "tick": []int{1, 2, 3}, "evidence": tickEvFor(1, 2, 3)})
			if failed != "" || criteria(t, out) != "1:x:one,2:x:two,3:x:three" || tickEvOf(t, out, 2)["commit"] != "abc123" {
				t.Fatalf("the agent's ticks: %v %s", out, failed)
			}

			// the review finds criterion 2 unmet: the agent unticks it
			out, failed = f.call(t, "criteria_tick", map[string]any{"id": f.story.ID, "untick": []int{2}})
			if failed != "" || criteria(t, out) != "1:x:one,2: :two,3:x:three" {
				t.Fatalf("the untick: %v %s", out, failed)
			}
			if tickEvOf(t, out, 2) != nil || tickEvOf(t, out, 1) == nil || tickEvOf(t, out, 3) == nil {
				t.Errorf("the untick must drop criterion 2's evidence and keep the others': %v", out["criteria"])
			}
			got, _ := f.call(t, "item_get", map[string]any{"id": f.story.ID})
			var kept []string
			for _, e := range got["evidence"].([]any) {
				kept = append(kept, fmt.Sprint(e.(map[string]any)["criterion"]))
			}
			if strings.Join(kept, ",") != "one,three" {
				t.Errorf("item_get's evidence is for %v, want one and three alone", kept)
			}
			if data, _ := os.ReadFile(f.story.Path); strings.Contains(string(data), "- criterion: two\n") {
				t.Errorf("the story's file keeps the unticked criterion's evidence:\n%s", data)
			}

			// the move to review is refused, naming it, and moves nothing
			_, failed = f.call(t, "item_move", map[string]any{"id": f.story.ID, "to": "review"})
			moveRefusedForCriterion(t, failed, f.story.ID, "")
			if got, _ := f.call(t, "item_get", map[string]any{"id": f.story.ID}); got["status"] != "in-progress" {
				t.Errorf("the refused move left the story %v, want in-progress", got["status"])
			}

			switch then {
			case "ticked again":
				ev := []map[string]any{{"n": 2, "commit": "fed789", "files": []string{"flai/internal/harness/harness.go"}, "test": "TestEveryStoryAgentsPromptAsksForTheVerifiersReviewBeforeReview"}}
				out, failed = f.call(t, "criteria_tick", map[string]any{"id": f.story.ID, "tick": []int{2}, "evidence": ev})
				if failed != "" || criteria(t, out) != "1:x:one,2:x:two,3:x:three" || tickEvOf(t, out, 2)["commit"] != "fed789" {
					t.Fatalf("the tick again with new evidence: %v %s", out, failed)
				}
			case "waived":
				it, err := f.repo.Get(f.story.ID)
				if err != nil {
					t.Fatal(err)
				}
				it.Waivers = append(it.Waivers, workitem.Waiver{Criterion: "two", Reason: "only the host shows it", By: "alex", At: "2026-09-18T17:02:00Z"})
				if err := f.repo.Save(it); err != nil {
					t.Fatal(err)
				}
			}
			out, failed = f.call(t, "item_move", map[string]any{"id": f.story.ID, "to": "review"})
			if failed != "" || out["status"] != "review" {
				t.Fatalf("once criterion 2 is %s, the move to review must go through: %v %s", then, out, failed)
			}
		})
	}
}
