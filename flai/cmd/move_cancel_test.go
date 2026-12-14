package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/preview"
	"github.com/bytepunx/system-flow/flai/internal/prompt"
	"github.com/bytepunx/system-flow/flai/internal/threads"
)

// cancelProject is an epic with two stories, one in progress with a task and
// a narrative, one in backlog with a task.
func cancelProject(t *testing.T) string {
	t.Helper()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	for _, args := range [][]string{
		{"config", "set", "author", "olive"},
		{"epic", "new", "Epic"},
		{"story", "new", "First", "--epic", "E-0001"},
		{"story", "new", "Second", "--epic", "E-0001"},
		{"task", "new", "One", "--story", "S-0001"},
		{"task", "new", "Two", "--story", "S-0002"},
	} {
		if _, errOut, code := runIn(t, root, args...); code != 0 {
			t.Fatal(errOut)
		}
	}
	file := filepath.Join(root, "wip/kanban/stories/S-0001-first.md")
	s, _ := os.ReadFile(file)
	_ = os.WriteFile(file, []byte(strings.Replace(string(s), "## Acceptance criteria\n- [ ]\n", "## Acceptance criteria\n- [ ] ok\n", 1)), 0o644)
	for _, args := range [][]string{{"move", "S-0001", "ready"}, {"move", "S-0001", "in-progress"}, {"stream", "open", "S-0001"}} {
		if _, errOut, code := runIn(t, root, args...); code != 0 {
			t.Fatal(errOut)
		}
	}
	return root
}

func statusOf(t *testing.T, root, glob string) string {
	t.Helper()
	m, _ := filepath.Glob(filepath.Join(root, "wip/kanban", glob))
	if len(m) != 1 {
		t.Fatalf("%s: %v", glob, m)
	}
	data, _ := os.ReadFile(m[0])
	for _, l := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(l, "status: ") {
			return strings.TrimPrefix(l, "status: ")
		}
	}
	return ""
}

func TestMoveCancelledDryRunListsAndChangesNothing(t *testing.T) {
	t.Parallel()
	root := cancelProject(t)
	out, errOut, code := runIn(t, root, "move", "E-0001", "cancelled", "--reason", "a different route", "--dry-run")
	if code != 0 {
		t.Fatal(errOut)
	}
	for _, want := range []string{"would also cancel 4 items", "story S-0001  in-progress", "task  T-0001  backlog", "story S-0002  backlog", "S-0001: narrative wip/agents/S-0001.md"} {
		if !strings.Contains(out, want) {
			t.Errorf("dry run does not say %q:\n%s", want, out)
		}
	}
	// in progress with S-0001 (S-0200)
	if st := statusOf(t, root, "epics/E-0001-*.md"); st != "in-progress" {
		t.Errorf("dry run moved the epic to %s", st)
	}
	if st := statusOf(t, root, "tasks/T-0001-*.md"); st != "backlog" {
		t.Errorf("dry run moved a task to %s", st)
	}
	if _, errOut, code := runIn(t, root, "move", "E-0001", "cancelled", "--dry-run"); code == 0 || !strings.Contains(errOut, "--reason") {
		t.Errorf("a dry run reports the refusal the real move would get: %d %s", code, errOut)
	}
	if _, errOut, code := runIn(t, root, "move", "S-0002", "ready", "--dry-run"); code == 0 || !strings.Contains(errOut, "nothing to preview") {
		t.Errorf("--dry-run on another move: %d %s", code, errOut)
	}
}

func TestMoveCancelledCascadesAndReportsJSON(t *testing.T) {
	t.Parallel()
	root := cancelProject(t)
	out, errOut, code := runIn(t, root, "move", "E-0001", "cancelled", "--reason", "a different route", "--json")
	if code != 0 {
		t.Fatal(errOut)
	}
	var res preview.Cancellation
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	ids := []string{}
	for _, c := range res.Cancelled {
		ids = append(ids, c.ID+":"+c.From)
	}
	if got := strings.Join(ids, " "); got != "S-0001:in-progress T-0001:backlog S-0002:backlog T-0002:backlog" {
		t.Errorf("cancelled: %s", got)
	}
	if res.Status != "cancelled" || len(res.LeftBehind) != 1 || res.LeftBehind[0].ID != "S-0001" || res.LeftBehind[0].Narrative == "" {
		t.Errorf("result: %+v", res)
	}
	for _, glob := range []string{"epics/E-0001-*.md", "stories/S-0001-*.md", "stories/S-0002-*.md", "tasks/T-0001-*.md", "tasks/T-0002-*.md"} {
		if st := statusOf(t, root, glob); st != "cancelled" {
			t.Errorf("%s is %s", glob, st)
		}
	}
	m, _ := filepath.Glob(filepath.Join(root, "wip/kanban/tasks/T-0002-*.md"))
	data, _ := os.ReadFile(m[0])
	if !strings.Contains(string(data), "E-0001 cancelled: a different route") || !strings.Contains(string(data), "by: olive") {
		t.Errorf("the task does not say why or who:\n%s", data)
	}
	if _, err := os.Stat(filepath.Join(root, "wip/agents/S-0001.md")); err != nil {
		t.Errorf("the narrative must be left alone: %v", err)
	}
}

func TestMoveCancelledAsksOnATerminal(t *testing.T) {
	t.Parallel()
	root := cancelProject(t)
	run := func(answer bool, args ...string) (string, string, int, int) {
		var out, errOut bytes.Buffer
		tty := true
		reply := "n\n"
		if answer {
			reply = "y\n"
		}
		a := &app{configPath: configOf(t), out: &out, errOut: &errOut, cwd: root, stdinIsTerminal: &tty,
			clock:    func() time.Time { return time.Date(2026, 9, 15, 21, 0, 0, 0, time.UTC) },
			prompter: prompt.New(strings.NewReader(reply), &out)}
		cmd := testRoot(t, a)
		cmd.SetArgs(args)
		code := 0
		if err := cmd.Execute(); err != nil {
			a.fail(err)
			code = 1
		}
		return out.String(), errOut.String(), code, strings.Count(out.String(), "[y/N]")
	}
	out, errOut, code, asked := run(false, "move", "E-0001", "cancelled", "--reason", "why")
	if code == 0 || asked != 1 || !strings.Contains(errOut, "nothing was cancelled") || !strings.Contains(out, "also cancels 4 items") {
		t.Errorf("declined: code %d asked %d\n%s\n%s", code, asked, out, errOut)
	}
	if st := statusOf(t, root, "stories/S-0002-*.md"); st != "backlog" {
		t.Errorf("declined, and S-0002 is %s", st)
	}
	// Nothing open under it: no question.
	if _, errOut, code, asked := run(false, "move", "T-0002", "cancelled", "--reason", "why"); code != 0 || asked != 0 {
		t.Errorf("a task: code %d asked %d %s", code, asked, errOut)
	}
	// --yes: no question.
	if _, errOut, code, asked := run(false, "move", "S-0001", "cancelled", "--reason", "why", "--yes"); code != 0 || asked != 0 {
		t.Errorf("--yes: code %d asked %d %s", code, asked, errOut)
	}
	out, errOut, code, asked = run(true, "move", "E-0001", "cancelled", "--reason", "why")
	if code != 0 || asked != 1 || !strings.Contains(out, "1 item cancelled with it") {
		t.Errorf("confirmed: code %d asked %d\n%s\n%s", code, asked, out, errOut)
	}
}

// S-0929: cancelling a story or an epic resolves the threads open or
// answered on it and on what is cancelled with it, its dry run and its
// answer naming them; a thread elsewhere is left open.
func TestMoveCancelledResolvesTheThreadsOnWhatItCancels(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ id, resolved, left, reason string }{
		{"E-0001", "TH-0001 TH-0002 TH-0003 TH-0004", "", "E-0001 was cancelled, with everything open under it"},
		{"S-0001", "TH-0002 TH-0003", "TH-0001 TH-0004", "S-0001 was cancelled, with everything open under it"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			t.Parallel()
			root := cancelProject(t)
			for _, args := range [][]string{
				{"thread", "new", "--on", "E-0001", "--by", "claude", "On the epic", "Is it?"},
				{"thread", "new", "--on", "S-0001", "--by", "claude", "On the story", "Is it?"},
				{"thread", "new", "--on", "T-0001", "--by", "claude", "On the task", "Is it?"},
				{"thread", "reply", "TH-0003", "--by", "alex", "It is."},
				{"thread", "new", "--on", "T-0002", "--by", "claude", "On the other task", "Is it?"},
			} {
				if _, errOut, code := runIn(t, root, args...); code != 0 {
					t.Fatalf("flai %v: %s", args, errOut)
				}
			}
			named := strings.ReplaceAll(tc.resolved, " ", ", ")
			move := []string{"move", tc.id, "cancelled", "--reason", "a different route"}

			out, errOut, code := runIn(t, root, append(move, "--dry-run")...)
			if code != 0 || !strings.Contains(out, "would resolve "+named+", open or answered on what it cancels\n") {
				t.Errorf("the dry run names the threads: %d %s\n%s", code, errOut, out)
			}
			var res preview.Cancellation
			out, errOut, code = runIn(t, root, append(move, "--dry-run", "--json")...)
			if code != 0 {
				t.Fatal(errOut)
			}
			if err := json.Unmarshal([]byte(out), &res); err != nil || strings.Join(res.ResolvedThreads, " ") != tc.resolved {
				t.Errorf("the dry run's resolved_threads: %v, %v", res.ResolvedThreads, err)
			}
			for _, id := range strings.Fields(tc.resolved) {
				if th := thread(t, root, id); !th.Open() {
					t.Errorf("the dry run resolved %s", id)
				}
			}

			out, errOut, code = runIn(t, root, append(move, "--json")...)
			if code != 0 {
				t.Fatal(errOut)
			}
			res = preview.Cancellation{}
			if err := json.Unmarshal([]byte(out), &res); err != nil || strings.Join(res.ResolvedThreads, " ") != tc.resolved {
				t.Errorf("resolved_threads: %v, %v", res.ResolvedThreads, err)
			}
			for _, id := range strings.Fields(tc.resolved) {
				th := thread(t, root, id)
				es := th.Entries()
				if last := es[len(es)-1]; th.Open() || last.Author != "olive" || last.Text != "Resolved: "+tc.reason {
					t.Errorf("%s: %s, %+v", id, th.Status, last)
				}
			}
			for _, id := range strings.Fields(tc.left) {
				if th := thread(t, root, id); !th.Open() {
					t.Errorf("%s, on what stays open, was resolved", id)
				}
			}
		})
	}
}

// S-0965: cancelling a story resolves a thread flai moved to
// system-flow.yaml whose story field names it, and one anchored on its
// narrative, each with "Resolved: S-0001 was cancelled"; a thread on
// system-flow.yaml with no story is left open.
func TestMoveCancelledResolvesTheThreadsOnTheStorysFieldAndNarrative(t *testing.T) {
	t.Parallel()
	root := cancelProject(t)
	for _, to := range []string{"ready", "in-progress", "done"} {
		if _, errOut, code := runIn(t, root, "move", "T-0001", to); code != 0 {
			t.Fatal(errOut)
		}
	}
	// T-0001 is done, so flai's own thread on it opens on system-flow.yaml
	th, err := threads.NewByFlai(openProject(t, root), threads.NewOptions{Title: "The teardown failed", On: "T-0001", Author: "flai", Text: "Tear it down by hand.", Now: time.Date(2026, 9, 15, 21, 0, 0, 0, time.UTC)})
	if err != nil || th.ID != "TH-0001" || th.Anchor.Path != "system-flow.yaml" || th.Story != "S-0001" {
		t.Fatalf("NewByFlai on the done task: %v %+v", err, th)
	}
	for _, args := range [][]string{
		{"thread", "new", "--on", "wip/agents/S-0001.md", "--by", "claude", "Is the log right?", "Say so."},
		{"thread", "new", "--on", "system-flow.yaml", "--by", "claude", "Is the manifest right?", "Say so."},
	} {
		if _, errOut, code := runIn(t, root, args...); code != 0 {
			t.Fatalf("flai %v: %s", args, errOut)
		}
	}
	out, errOut, code := runIn(t, root, "move", "S-0001", "cancelled", "--reason", "a different route", "--json")
	if code != 0 {
		t.Fatal(errOut)
	}
	var res preview.Cancellation
	if err := json.Unmarshal([]byte(out), &res); err != nil || strings.Join(res.ResolvedThreads, " ") != "TH-0001 TH-0002" {
		t.Errorf("resolved_threads: %v, %v\n%s", res.ResolvedThreads, err, out)
	}
	for _, id := range []string{"TH-0001", "TH-0002"} {
		th := thread(t, root, id)
		es := th.Entries()
		if last := es[len(es)-1]; th.Open() || last.Author != "olive" || last.Text != "Resolved: S-0001 was cancelled" {
			t.Errorf("%s is resolved by the cancellation: %s, %+v", id, th.Status, last)
		}
	}
	if th := thread(t, root, "TH-0003"); !th.Open() {
		t.Errorf("a thread on system-flow.yaml with no story is left open: %s", th.Status)
	}
}

// A cancellation with no thread says nothing of one, and --json has the
// empty list; one whose threads it resolves says which.
func TestMoveCancelledSaysWhichThreadsItResolved(t *testing.T) {
	t.Parallel()
	root := cancelProject(t)
	out, _, code := runIn(t, root, "move", "S-0002", "cancelled", "--reason", "why", "--dry-run", "--json")
	if code != 0 || !strings.Contains(out, `"resolved_threads": []`) {
		t.Errorf("no threads: %d\n%s", code, out)
	}
	if _, errOut, code := runIn(t, root, "thread", "new", "--on", "S-0001", "--by", "claude", "On the story", "Is it?"); code != 0 {
		t.Fatal(errOut)
	}
	if out, _, _ := runIn(t, root, "move", "S-0002", "cancelled", "--reason", "why"); strings.Contains(out, "resolved TH-") {
		t.Errorf("no threads:\n%s", out)
	}
	if out, _, _ := runIn(t, root, "move", "S-0001", "cancelled", "--reason", "why"); !strings.Contains(out, "resolved TH-0001, open or answered on what it cancelled\n") {
		t.Errorf("the thread is named:\n%s", out)
	}

	// and no thread is opened on it after, by its ID or its file's path
	for _, on := range []string{"S-0001", "wip/kanban/stories/S-0001-first.md"} {
		_, errOut, code := runIn(t, root, "thread", "new", "--on", on, "--by", "claude", "Too late", "Is it?")
		if code == 0 || !strings.Contains(errOut, "S-0001 is cancelled") || !strings.Contains(errOut, "open it on a document or an open story instead") {
			t.Errorf("flai thread new --on %s: %d %s", on, code, errOut)
		}
	}
	if _, errOut, code := runIn(t, root, "thread", "reply", "TH-0001", "--by", "claude", "One more."); code == 0 || !strings.Contains(errOut, "open it on a document or an open story instead") {
		t.Errorf("a reply that reopens it: %d %s", code, errOut)
	}
}
