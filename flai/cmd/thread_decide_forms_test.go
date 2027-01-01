package cmd

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// formsProject is a decideProject whose story has three criteria, the first
// ticked, and whose agent waits on TH-0003 to write a protected path and asks
// on TH-0004 to waive criteria 2 and 3.
func formsProject(t *testing.T) *workitem.Repo {
	t.Helper()
	repo := decideProject(t)
	story, err := repo.Get("S-0001")
	if err != nil {
		t.Fatal(err)
	}
	s := read(t, story.Path)
	if err := os.WriteFile(story.Path, []byte(strings.Replace(s, "## Acceptance criteria\n- [ ]\n", "## Acceptance criteria\n- [x] it is built\n- [ ] it runs on the host\n- [ ] it is seen by hand\n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, opt := range []threads.NewOptions{
		{Title: "Allow Write .claude/settings.json?", Text: "agent-S-0001 asks to Write `.claude/settings.json` in S-0001's worktree. The path is protected.\n\nReply `allow` to let it write."},
		{Title: "Waive them?", Text: "Only the host shows them.", AskWaiver: []int{2, 3}},
	} {
		opt.On, opt.Author, opt.Now = "S-0001", "agent-S-0001", answerAt(1)
		if _, err := threads.New(repo, opt); err != nil {
			t.Fatal(err)
		}
	}
	return repo
}

// S-1137 criteria 1 and 2, ADR-0433 §5: the delegate allows and denies a
// permission prompt, and waives one criterion and two, by flai thread decide
// and by thread_decide. Both write the same files and answer with the same
// entries and the same waiver_ask, and each waiver is the delegate's, whoever
// FLAI_AGENT names.
func TestThreadDecideAndItsToolTakeEachForm(t *testing.T) {
	sessionOf(t, theDelegate)
	t.Setenv("FLAI_AGENT", "system-flow")
	for _, c := range []struct {
		name, id string
		args     []string
		in       map[string]any
		entry    string
		said     string
		waived   []string
	}{
		{"allow", "TH-0003", []string{"--allow"}, map[string]any{"allow": true}, "Permission: allow", "TH-0003 is answered (2 entries)\n", nil},
		{"deny", "TH-0003", []string{"--deny"}, map[string]any{"deny": true}, "Permission: deny", "TH-0003 is answered (2 entries)\n", nil},
		{"waive one", "TH-0004", []string{"--waive", "3"}, map[string]any{"waive": []int{3}}, "Waives: 3\n\nLeaves open: 2", "    2 it runs on the host (neither ticked nor waived)\n    3 it is seen by hand (waived by delegate at 2026-09-15T21:02:00Z: It fits. (TH-0004))\n", []string{"it is seen by hand"}},
		{"waive two", "TH-0004", []string{"--waive", "2", "--waive", "3"}, map[string]any{"waive": []int{2, 3}}, "Waives: 2, 3", "    2 it runs on the host (waived by delegate at ", []string{"it runs on the host", "it is seen by hand"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			byCommand, byTool := formsProject(t), formsProject(t)
			_, view := answer(t, byCommand.Root, 2, append([]string{"thread", "decide", c.id, "--verdict", "So it is.", "--reason", "It fits."}, c.args...)...)
			c.in["id"], c.in["verdict"], c.in["reason"] = c.id, "So it is.", "It fits."
			out, failed := decideTool(t, byTool, 2, c.in)
			if failed != "" {
				t.Fatalf("thread_decide: %s", failed)
			}
			if a, b := wipOf(t, byCommand), wipOf(t, byTool); !reflect.DeepEqual(a, b) {
				t.Errorf("the command and the tool write other files:\n%v\n%v", a, b)
			}
			if !reflect.DeepEqual(view["entries"], out["entry_list"]) || !reflect.DeepEqual(view["waiver_ask"], out["waiver_ask"]) || view["status"] != "answered" || out["status"] != "answered" {
				t.Errorf("the command and the tool answer otherwise:\n%v\n%v", view, out)
			}
			entries := view["entries"].([]any)
			last := entries[len(entries)-1].(map[string]any)
			if last["author"] != "delegate" || last["decision"] == nil || !strings.Contains(last["text"].(string), c.entry) {
				t.Errorf("the entry lacks %q: %v", c.entry, last)
			}
			it, err := byCommand.Get("S-0001")
			if err != nil {
				t.Fatal(err)
			}
			var want []workitem.Waiver
			for _, words := range c.waived {
				want = append(want, workitem.Waiver{Criterion: words, Reason: "It fits.", By: "delegate", At: "2026-09-15T21:02:00Z", Thread: c.id})
			}
			if !reflect.DeepEqual(it.Waivers, want) {
				t.Errorf("the story's waivers are\n%+v\nwant\n%+v", it.Waivers, want)
			}
			// the same, in words
			said, errOut, code := runInAt(t, formsProject(t).Root, answerAt(2), append([]string{"thread", "decide", c.id, "--verdict", "So it is.", "--reason", "It fits."}, c.args...)...)
			if code != 0 || !strings.Contains(said, c.said) {
				t.Errorf("in words: %d %q %s, want %q", code, said, errOut, c.said)
			}
		})
	}
}

// S-1137 criterion 1, ADR-0379: once the delegate waived every criterion that
// was open, the story goes to review, and while one is left it does not.
func TestAStoryGoesToReviewOnTheDelegatesWaivers(t *testing.T) {
	for _, c := range []struct{ name, waive, refused string }{
		{"one left open", "2", "criterion 3"},
		{"every one waived", "2,3", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			sessionOf(t, nil)
			repo := formsProject(t)
			flai := func(m int, args ...string) {
				t.Helper()
				if _, errOut, code := runInAt(t, repo.Root, answerAt(m), args...); code != 0 {
					t.Fatalf("flai %v: %s", args, errOut)
				}
			}
			flai(1, "move", "S-0001", "ready")
			flai(1, "move", "S-0001", "in-progress")
			flai(1, "task", "new", "Do it", "--story", "S-0001")
			for _, to := range []string{"ready", "in-progress", "done"} {
				flai(1, "move", "T-0001", to)
			}
			sessionOf(t, theDelegate)
			flai(2, "thread", "decide", "TH-0004", "--waive", c.waive, "--verdict", "So it is.", "--reason", "It fits.")
			sessionOf(t, nil)
			for _, id := range []string{"TH-0001", "TH-0002", "TH-0003", "TH-0004"} {
				flai(3, "thread", "resolve", id, "--by", "alex", "--reason", "Settled.")
			}
			_, errOut, code := runInAt(t, repo.Root, answerAt(4), "move", "S-0001", "review")
			if (code == 0) != (c.refused == "") || !strings.Contains(errOut, c.refused) {
				t.Errorf("the move to review: %d %s, want it refused with %q", code, errOut, c.refused)
			}
		})
	}
}

// What the forms do not take is refused alike by the command and the tool,
// each in its own words for the arguments, and nothing is written.
func TestThreadDecideRefusesFormsThatDoNotFit(t *testing.T) {
	sessionOf(t, theDelegate)
	for _, c := range []struct {
		name, id string
		args     []string
		in       map[string]any
		byArgs   string
		byTool   string
	}{
		{"two forms", "TH-0003", []string{"--allow", "--deny"}, map[string]any{"allow": true, "deny": true}, "--allow and --deny do not go together", "allow and deny do not go together"},
		{"a waiver and an answer", "TH-0004", []string{"--waive", "2", "--answer", "Do 3."}, map[string]any{"waive": []int{2}, "answer": "Do 3."}, "give --waive alone and say in --reason", "give waive alone and say in reason"},
		{"an agreement with no commit", "TH-0004", []string{"--accept"}, map[string]any{"accept": true}, "--accept needs --commit", "accept needs commit"},
		{"a commit alone", "TH-0004", []string{"--commit", "4f1c2d9"}, map[string]any{"commit": "4f1c2d9"}, "--commit goes with --accept alone", "commit goes with accept alone"},
		{"a ticked criterion", "TH-0004", []string{"--waive", "1"}, map[string]any{"waive": []int{1}}, "does not ask about criterion 1", "does not ask about criterion 1"},
		{"an allow on another thread", "TH-0001", []string{"--allow"}, map[string]any{"allow": true}, "is no permission prompt", "is no permission prompt"},
	} {
		t.Run(c.name, func(t *testing.T) {
			repo := formsProject(t)
			before := wipOf(t, repo)
			if out, errOut, code := runInAt(t, repo.Root, answerAt(2), append([]string{"--json", "thread", "decide", c.id, "--verdict", "So it is.", "--reason", "It fits."}, c.args...)...); code != 1 || out != "" || !strings.Contains(errOut, c.byArgs) {
				t.Errorf("the command: %d %q %s, want it refused with %q", code, out, errOut, c.byArgs)
			}
			c.in["id"], c.in["verdict"], c.in["reason"] = c.id, "So it is.", "It fits."
			if _, failed := decideTool(t, repo, 3, c.in); !strings.Contains(failed, c.byTool) || strings.Contains(failed, "--") {
				t.Errorf("the tool: %q, want it refused with %q", failed, c.byTool)
			}
			if after := wipOf(t, repo); !reflect.DeepEqual(before, after) {
				t.Errorf("a refused decision wrote:\n%v\n%v", before, after)
			}
		})
	}
}
