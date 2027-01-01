package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/itemedit"
)

// criteriaProject is editProject with three criteria on S-0001, the second
// ticked.
func criteriaProject(t *testing.T) (root, file string) {
	t.Helper()
	root = editProject(t)
	file = filepath.Join(root, "wip/kanban/stories/S-0001-a-plain-story.md")
	s := read(t, file)
	_ = os.WriteFile(file, []byte(strings.Replace(s, "- [ ] it works\n", "- [ ] it works\n- [x] it is fast\n  - [ ] it is small\n", 1)), 0o644)
	gitIn(t, root, "commit", "-qam", "criteria")
	return root, file
}

// criteriaJSON is what flai criteria list --json and tick --json print.
type criteriaJSON struct {
	ID       string `json:"id"`
	Path     string `json:"path"`
	Hash     string `json:"hash"`
	Changed  []string
	Criteria []struct {
		N      int    `json:"n"`
		Text   string `json:"text"`
		Ticked bool   `json:"ticked"`
	} `json:"criteria"`
}

// S-0282: flai criteria list numbers the boxes as tick takes them.
func TestCriteriaList(t *testing.T) {
	t.Parallel()
	root, _ := criteriaProject(t)
	out, errOut, code := runIn(t, root, "criteria", "list", "S-0001")
	want := "S-0001: 1 of 3 ticked\n  1 [ ] it works\n  2 [x] it is fast\n  3 [ ] it is small\n"
	if code != 0 || out != want {
		t.Fatalf("list: %d %q %s", code, out, errOut)
	}
	out, errOut, code = runIn(t, root, "criteria", "list", "S-0001", "--json")
	var v criteriaJSON
	if code != 0 || json.Unmarshal([]byte(out), &v) != nil {
		t.Fatalf("list --json: %d %s %s", code, out, errOut)
	}
	if v.ID != "S-0001" || v.Path != "wip/kanban/stories/S-0001-a-plain-story.md" || v.Hash == "" || len(v.Criteria) != 3 || v.Criteria[1].N != 2 || !v.Criteria[1].Ticked || v.Criteria[2].Text != "it is small" {
		t.Errorf("list --json: %+v", v)
	}
	// none is an empty list, not null
	if out, _, _ := runIn(t, root, "criteria", "list", "E-0001", "--json"); !strings.Contains(out, `"criteria": []`) {
		t.Errorf("an epic without boxes: %s", out)
	}
}

// S-0282: tick and untick change the one box, report it, and commit the item
// alone with --autocommit; ticking what is ticked changes nothing.
func TestCriteriaTickAndUntick(t *testing.T) {
	t.Parallel()
	root, file := criteriaProject(t)
	before := read(t, file)
	out, errOut, code := runIn(t, root, "criteria", "tick", "S-0001", "1,3", "--autocommit", "--trailer", "Co-Authored-By: someone <s@s>")
	if code != 0 || !strings.HasPrefix(out, "S-0001: ticked 1, 3\n  committed ") || !strings.HasSuffix(out, "S-0001: 3 of 3 ticked\n  1 [x] it works\n  2 [x] it is fast\n  3 [x] it is small\n") {
		t.Fatalf("tick: %d %q %s", code, out, errOut)
	}
	after := read(t, file)
	want := strings.Replace(strings.Replace(before, "- [ ] it works", "- [x] it works", 1), "- [ ] it is small", "- [x] it is small", 1)
	if below(after) != below(want) {
		t.Errorf("only the boxes change:\n%s", after)
	}
	if msg := gitIn(t, root, "log", "-1", "--format=%B"); !strings.HasPrefix(msg, "chore: [S-0001] tick criteria 1, 3") || !strings.Contains(msg, "Co-Authored-By: someone") {
		t.Errorf("commit message: %s", msg)
	}
	if out, _, code := runIn(t, root, "criteria", "tick", "S-0001", "2"); code != 0 || !strings.HasPrefix(out, "S-0001: unchanged\n") {
		t.Errorf("ticking a ticked box: %d %s", code, out)
	}
	out, errOut, code = runIn(t, root, "criteria", "untick", "S-0001", "2", "--json")
	var v criteriaJSON
	if code != 0 || json.Unmarshal([]byte(out), &v) != nil || strings.Join(v.Changed, ",") != "criteria" || len(v.Criteria) != 3 || v.Criteria[1].Ticked || !v.Criteria[0].Ticked {
		t.Fatalf("untick --json: %d %s %s", code, out, errOut)
	}
	if !strings.Contains(read(t, file), "- [ ] it is fast\n") {
		t.Errorf("untick: %s", read(t, file))
	}
}

// below is a file from its heading on, which a write leaves as it was but
// for what it changes; a file with no heading is below it whole.
func below(file string) string {
	if _, rest, ok := strings.Cut(file, "\n# "); ok {
		return "\n# " + rest
	}
	return file
}

// S-0282: what the caller gets wrong is a rule, and nothing is written; a
// stale hash is a conflict; a closed or archived item is refused, and listed.
func TestCriteriaRefusals(t *testing.T) {
	t.Parallel()
	root, file := criteriaProject(t)
	before := read(t, file)
	for name, c := range map[string]struct {
		args []string
		says string
	}{
		"out of range": {[]string{"criteria", "tick", "S-0001", "4"}, "there is no acceptance criterion 4"},
		"zero":         {[]string{"criteria", "tick", "S-0001", "1,0"}, `0\" is not the number`},
		"not a number": {[]string{"criteria", "untick", "S-0001", "1", "two"}, `two\" is not the number`},
		"no number":    {[]string{"criteria", "tick", "S-0001"}, "name the acceptance criteria"},
		"no boxes":     {[]string{"criteria", "tick", "E-0001", "1"}, "there are no acceptance criteria"},
	} {
		_, errOut, code := runIn(t, root, c.args...)
		if code == 0 || !strings.Contains(errOut, "rule: ") || !strings.Contains(errOut, c.says) {
			t.Errorf("%s: %d %s", name, code, errOut)
		}
	}
	if read(t, file) != before {
		t.Error("no refusal wrote anything")
	}

	var v criteriaJSON
	out, _, _ := runIn(t, root, "criteria", "list", "S-0001", "--json")
	_ = json.Unmarshal([]byte(out), &v)
	if _, errOut, code := runIn(t, root, "criteria", "tick", "S-0001", "1", "--hash", v.Hash); code != 0 {
		t.Fatalf("tick with the current hash: %d %s", code, errOut)
	}
	if _, errOut, code := runIn(t, root, "criteria", "untick", "S-0001", "1", "--hash", v.Hash); code != exitDocConflict || !strings.Contains(errOut, "changed after it was loaded") {
		t.Errorf("a stale hash: %d %s", code, errOut)
	}
	if !strings.Contains(read(t, file), "- [x] it works") {
		t.Error("the conflict wrote nothing")
	}

	if _, errOut, code := runIn(t, root, "move", "S-0001", "cancelled", "--reason", "test"); code != 0 {
		t.Fatal(errOut)
	}
	if _, errOut, code := runIn(t, root, "criteria", "untick", "S-0001", "1"); code != exitDocRefused || !strings.Contains(errOut, "cancelled") {
		t.Errorf("a closed item: %d %s", code, errOut)
	}
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-qm", "cancelled")
	if _, errOut, code := runIn(t, root, "archive"); code != 0 {
		t.Fatalf("archive: %s", errOut)
	}
	if out, errOut, code := runIn(t, root, "criteria", "list", "S-0001"); code != 0 || !strings.HasPrefix(out, "S-0001: 2 of 3 ticked\n") {
		t.Errorf("an archived item is listed: %d %s %s", code, out, errOut)
	}
	if _, errOut, code := runIn(t, root, "criteria", "tick", "S-0001", "3"); code != exitDocRefused || !strings.Contains(errOut, "archived") {
		t.Errorf("an archived item: %d %s", code, errOut)
	}
}

// S-0969: waive records the operator's approval with its reason, committed
// alone, and list, show, and unwaive follow it.
func TestCriteriaWaiveAndUnwaive(t *testing.T) {
	root, file := criteriaProject(t)
	noAgentEnv(t)
	out, errOut, code := runIn(t, root, "criteria", "waive", "S-0001", "1,3", "--reason", "only the host shows it", "--by", "alex", "--autocommit")
	if code != 0 || !strings.HasPrefix(out, "S-0001: waived 1, 3\n  committed ") || !strings.Contains(out, "  1 [ ] it works\n      waived by alex at ") || !strings.Contains(out, ": only the host shows it\n  2 [x] it is fast\n") {
		t.Fatalf("waive: %d %q %s", code, out, errOut)
	}
	if s := read(t, file); !strings.Contains(s, "waivers:\n  - criterion: it works\n    reason: only the host shows it\n    by: alex\n    at: ") || !strings.Contains(s, "- [ ] it works\n") {
		t.Errorf("the story:\n%s", s)
	}
	if out, _, _ := runIn(t, root, "show", "S-0001"); !strings.Contains(out, "  criterion 1 waived by alex at ") {
		t.Errorf("show: %s", out)
	}
	if out, _, _ := runIn(t, root, "criteria", "list", "S-0001", "--json"); !strings.Contains(out, `"reason": "only the host shows it"`) {
		t.Errorf("list --json: %s", out)
	}
	if out, errOut, code := runIn(t, root, "criteria", "unwaive", "S-0001", "1"); code != 0 || !strings.HasPrefix(out, "S-0001: unwaived 1\n") || strings.Count(read(t, file), "- criterion:") != 1 {
		t.Errorf("unwaive: %d %q %s", code, out, errOut)
	}
	if _, errOut, code := runIn(t, root, "criteria", "waive", "S-0001", "1"); code != 1 || !strings.Contains(errOut, "a waiver needs a reason") {
		t.Errorf("no reason: %d %s", code, errOut)
	}
	if _, errOut, code := runIn(t, root, "criteria", "waive", "S-0001", "1", "--reason", "r", "--hash", strings.Repeat("a", 64)); code != exitDocConflict {
		t.Errorf("another hash: %d %s", code, errOut)
	}
}

// S-1074, I-0565: a waived criterion that is ticked since keeps its waiver in
// flai criteria list, its --json, and flai show; one with no waiver has none.
func TestCriteriaListKeepsATickedCriterionsWaiver(t *testing.T) {
	root, _ := criteriaProject(t)
	noAgentEnv(t)
	if _, errOut, code := runIn(t, root, "criteria", "waive", "S-0001", "1", "--reason", "only the host shows it", "--by", "alex"); code != 0 {
		t.Fatalf("waive: %d %s", code, errOut)
	}
	waived := "  1 [x] it works\n      waived by alex at "
	if out, errOut, code := runIn(t, root, "criteria", "tick", "S-0001", "1"); code != 0 || !strings.Contains(out, waived) {
		t.Fatalf("tick: %d %q %s", code, out, errOut)
	}
	if out, _, _ := runIn(t, root, "criteria", "list", "S-0001"); !strings.Contains(out, waived) || !strings.Contains(out, ": only the host shows it\n  2 [x] it is fast\n  3 [ ] it is small\n") {
		t.Errorf("list: %q", out)
	}
	out, errOut, _ := runIn(t, root, "criteria", "list", "S-0001", "--json")
	var v struct {
		Criteria []itemedit.Criterion `json:"criteria"`
	}
	if err := json.Unmarshal([]byte(out), &v); err != nil || len(v.Criteria) != 3 {
		t.Fatalf("list --json: %v %s %s", err, out, errOut)
	}
	if c := v.Criteria[0]; !c.Ticked || c.Waived == nil || c.Waived.Criterion != "it works" || c.Waived.Reason != "only the host shows it" || c.Waived.By != "alex" || c.Waived.At == "" {
		t.Errorf("the waived criterion: %+v", c)
	}
	if v.Criteria[1].Waived != nil || v.Criteria[2].Waived != nil {
		t.Errorf("criteria with no waiver: %+v", v.Criteria[1:])
	}
	if out, _, _ := runIn(t, root, "show", "S-0001"); !strings.Contains(out, "  criterion 1 waived by alex at ") || strings.Count(out, " waived by ") != 1 {
		t.Errorf("show: %s", out)
	}
}

// S-0969, ADR-0379: no session flai serve started waives a criterion or ends a
// waiver, the orchestrator's included, and nothing is written.
func TestCriteriaWaiveIsTheOperators(t *testing.T) {
	root, file := criteriaProject(t)
	before := read(t, file)
	for _, env := range [][2]string{{"FLAI_STARTED_BY", "flai-serve"}, {"FLAI_STORY", "S-0001"}, {"FLAI_ROLE", "orchestrate"}} {
		t.Run(env[0], func(t *testing.T) {
			noAgentEnv(t)
			t.Setenv(env[0], env[1])
			for _, args := range [][]string{{"waive", "S-0001", "1", "--reason", "r"}, {"unwaive", "S-0001", "1"}} {
				_, errOut, code := runIn(t, root, append([]string{"criteria"}, args...)...)
				if code != 1 || !strings.Contains(errOut, "flai criteria "+args[0]+" is the operator's") || !strings.Contains(errOut, "ask_waiver") {
					t.Errorf("%v: %d %s", args, code, errOut)
				}
			}
		})
	}
	// S-1137: the delegate is told how it waives, and the orchestrator and a
	// story's agent what they were told before
	for role, want := range map[string]string{
		"decide":      "flai thread decide <thread> --waive <n> (the MCP tool thread_decide with waive)",
		"orchestrate": `"err":"rule: flai criteria waive is the operator's: no session flai serve started gives or ends a waiver (ADR-0379); ask for it on a thread on the story that names each criterion (ask_waiver of the MCP tool thread_open, or flai thread new --ask-waiver) and says why it cannot be verified"}`,
		"":            "no session flai serve started gives or ends a waiver",
	} {
		t.Run("as "+role, func(t *testing.T) {
			noAgentEnv(t)
			t.Setenv("FLAI_STARTED_BY", "flai-serve")
			t.Setenv("FLAI_ROLE", role)
			_, errOut, code := runIn(t, root, "criteria", "waive", "S-0001", "1", "--reason", "r")
			if code != 1 || !strings.Contains(errOut, want) || role == "decide" && strings.Contains(errOut, "ask_waiver") {
				t.Errorf("%d %s", code, errOut)
			}
		})
	}
	if read(t, file) != before {
		t.Error("a refused waiver changed the story")
	}
}

// noAgentEnv clears what says flai serve started the session the tests run in.
func noAgentEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{"FLAI_STARTED_BY", "FLAI_STORY", "FLAI_ROLE"} {
		t.Setenv(k, "")
	}
}

// S-1064, ADR-0404 §2: an agent's tick without --commit, --file, and --test
// is refused naming them, and writes nothing; with them the evidence is kept,
// its commit resolved in the story's worktree, and list shows it below the
// criterion; untick takes none. The operator's tick needs none, and keeps
// what it is given.
func TestCriteriaTickTakesEvidence(t *testing.T) {
	root, file := criteriaProject(t)
	wt := filepath.Join(root, ".flai-cache/worktrees/S-0001")
	if _, err := os.Stat(wt); err != nil {
		gitIn(t, root, "worktree", "add", "-q", "-b", "story/S-0001", wt)
	}
	head := strings.TrimSpace(gitIn(t, wt, "rev-parse", "HEAD"))
	before := read(t, file)
	noAgentEnv(t)
	t.Setenv("FLAI_STORY", "S-0001")
	for _, flags := range [][]string{nil, {"--commit", "HEAD"}, {"--commit", "HEAD", "--file", "flai/a.go"}, {"--file", "flai/a.go", "--test", "TestA"}} {
		_, errOut, code := runIn(t, root, append([]string{"criteria", "tick", "S-0001", "1,3"}, flags...)...)
		if code != 1 || !strings.Contains(errOut, "rule: an agent's tick needs its evidence, and the tick of criteria 1, 3 lacks it") || !strings.Contains(errOut, "--commit <rev>") || !strings.Contains(errOut, "--file <path>") || !strings.Contains(errOut, `--test \"<what>\"`) {
			t.Errorf("%v: %d %s", flags, code, errOut)
		}
	}
	if _, errOut, code := runIn(t, root, "criteria", "tick", "S-0001", "1", "--commit", "no-such-commit", "--file", "flai/a.go", "--test", "TestA"); code != 1 || !strings.Contains(errOut, `\"no-such-commit\" is not a commit git knows`) || !strings.Contains(errOut, "story/S-0001") {
		t.Errorf("an unknown commit: %d %s", code, errOut)
	}
	if read(t, file) != before {
		t.Fatal("a refused tick wrote the story")
	}

	out, errOut, code := runIn(t, root, "criteria", "tick", "S-0001", "1", "--commit", "HEAD", "--file", "flai/a.go", "--file", "flai/b.go", "--test", "TestA", "--by", "agent-S-0001")
	line := "      evidence by agent-S-0001 at "
	if code != 0 || !strings.HasPrefix(out, "S-0001: ticked 1 with evidence\n") || !strings.Contains(out, "  1 [x] it works\n"+line) || !strings.Contains(out, ": commit "+head[:12]+", files flai/a.go, flai/b.go, test: TestA\n  2 [x] it is fast\n  3 [ ] it is small\n") {
		t.Fatalf("an agent's tick with evidence: %d %q %s", code, out, errOut)
	}
	if s := read(t, file); !strings.Contains(s, "evidence:\n  - criterion: it works\n    commit: "+head+"\n    files: [flai/a.go, flai/b.go]\n    test: TestA\n    by: agent-S-0001\n    at: ") {
		t.Errorf("the story:\n%s", s)
	}
	if out, _, _ := runIn(t, root, "criteria", "list", "S-0001"); !strings.Contains(out, "  1 [x] it works\n"+line) || strings.Count(out, "evidence by") != 1 {
		t.Errorf("list: %s", out)
	}
	if out, _, _ := runIn(t, root, "criteria", "list", "S-0001", "--json"); !strings.Contains(out, `"commit": "`+head+`"`) || !strings.Contains(out, `"test": "TestA"`) {
		t.Errorf("list --json: %s", out)
	}
	if _, errOut, code := runIn(t, root, "criteria", "untick", "S-0001", "1", "--commit", "HEAD"); code == 0 || !strings.Contains(errOut, "unknown flag: --commit") {
		t.Errorf("untick takes no evidence: %d %s", code, errOut)
	}
	if out, errOut, code := runIn(t, root, "criteria", "untick", "S-0001", "1"); code != 0 || strings.Contains(out, "evidence by") || strings.Contains(read(t, file), "evidence:") {
		t.Errorf("an agent's untick: %d %q %s", code, out, errOut)
	}

	noAgentEnv(t)
	if out, errOut, code := runIn(t, root, "criteria", "tick", "S-0001", "3"); code != 0 || !strings.HasPrefix(out, "S-0001: ticked 3\n") || strings.Contains(out, "evidence by") {
		t.Errorf("the operator's tick without evidence: %d %q %s", code, out, errOut)
	}
	if out, errOut, code := runIn(t, root, "criteria", "tick", "S-0001", "1", "--commit", head, "--file", "flai/a.go", "--test", "TestA", "--by", "alex"); code != 0 || !strings.Contains(out, "  1 [x] it works\n      evidence by alex at ") {
		t.Errorf("the operator's tick with evidence: %d %q %s", code, out, errOut)
	}
}

// S-1064 criterion 1, ADR-0404 §5: an agent's tick on a formula's instance
// takes --task, the step's task, in place of --commit, --file, and --test,
// once the task is done; a task on a story with no formula:, a task of
// another story, one not done, and one beside a commit are refused, and
// nothing is written.
func TestCriteriaTickTakesAFormulaStepsTask(t *testing.T) {
	root, file := criteriaProject(t)
	noAgentEnv(t)
	for _, args := range [][]string{{"task", "new", "--story", "S-0001", "Step one"}, {"story", "new", "Another story", "--epic", "E-0001"}, {"task", "new", "--story", "S-0002", "Theirs"}} {
		if _, errOut, code := runIn(t, root, args...); code != 0 {
			t.Fatalf("flai %v: %s", args, errOut)
		}
	}
	t.Setenv("FLAI_STORY", "S-0001")
	tick := func(flags ...string) (string, string, int) {
		return runIn(t, root, append([]string{"criteria", "tick", "S-0001", "1"}, flags...)...)
	}
	before := read(t, file)
	if _, errOut, code := tick("--task", "T-0001"); code != 1 || !strings.Contains(errOut, "task is only for a story with formula") {
		t.Errorf("a task outside a formula: %d %s", code, errOut)
	}
	if read(t, file) != before {
		t.Fatal("a refused tick wrote the story")
	}

	before = strings.Replace(before, "---\n", "---\nformula: release\n", 1)
	_ = os.WriteFile(file, []byte(before), 0o644)
	for _, c := range []struct {
		flags []string
		says  string
	}{
		{[]string{"--task", "T-0002"}, "rule: criterion 1's evidence names task T-0002, which is not one of S-0001's tasks"},
		{[]string{"--task", "T-0001"}, "rule: criterion 1's evidence names task T-0001, which is backlog, not done or cancelled"},
		{[]string{"--task", "T-0001", "--commit", "HEAD"}, "task stands in place of the commit, the files, and the test"},
	} {
		if _, errOut, code := tick(c.flags...); code != 1 || !strings.Contains(errOut, c.says) {
			t.Errorf("%v: %d %s", c.flags, code, errOut)
		}
	}
	if read(t, file) != before {
		t.Fatal("a refused tick wrote the story")
	}

	for _, to := range []string{"ready", "in-progress", "done"} {
		if _, errOut, code := runIn(t, root, "move", "T-0001", to); code != 0 {
			t.Fatalf("move T-0001 %s: %s", to, errOut)
		}
	}
	out, errOut, code := tick("--task", "t-1", "--by", "agent-S-0001")
	if code != 0 || !strings.HasPrefix(out, "S-0001: ticked 1 with evidence\n") || !strings.Contains(out, "  1 [x] it works\n      evidence by agent-S-0001 at ") || !strings.Contains(out, ": task T-0001\n") {
		t.Fatalf("a done step task: %d %q %s", code, out, errOut)
	}
	if s := read(t, file); !strings.Contains(s, "evidence:\n  - criterion: it works\n    task: T-0001\n    by: agent-S-0001\n") {
		t.Errorf("the story:\n%s", s)
	}
}
