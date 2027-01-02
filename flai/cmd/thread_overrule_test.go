package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/check"
	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/docedit"
	"github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/overrule"
	"github.com/bytepunx/system-flow/flai/internal/serve"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// firstDecision is when decidedProject's decision on TH-0001 was made, and
// boardFile the board of this repository, which has the validating lane.
const (
	firstDecision = "2026-09-15T21:02:00Z"
	boardFile     = "design/workflows/board.md"
)

// decidedProject is a decideProject with this repository's board, where the
// delegate overruled the recommendation on TH-0001 and decided on TH-0005, a
// thread on a document, the story is in progress, and the commands are the
// operator's own.
func decidedProject(t *testing.T) *workitem.Repo {
	t.Helper()
	repo := formsProject(t)
	writeIn(t, repo.Root, boardFile, read(t, "../../"+boardFile))
	if _, err := threads.New(repo, threads.NewOptions{Title: "Is the plan right?", On: "design/system/plan.md", Author: "agent-S-0001", Text: "Is it?", Now: answerAt(1)}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"TH-0001", "TH-0005"} {
		decideAs(t, repo, 2, id, "--answer", "The dashboard.", "--verdict", "The dashboard first.", "--class", "scope", "--reason", "Alex asked to see it.")
	}
	inState(t, repo, "ready")
	inState(t, repo, "in-progress")
	return repo
}

// decideAs decides on the thread id as the delegate at minute m, and leaves the
// session the operator's.
func decideAs(t *testing.T, repo *workitem.Repo, m int, id string, args ...string) {
	t.Helper()
	sessionOf(t, theDelegate)
	defer sessionOf(t, nil)
	if _, errOut, code := runInAt(t, repo.Root, answerAt(m), append([]string{"thread", "decide", id}, args...)...); code != 0 {
		t.Fatalf("flai thread decide %s: %d %s", id, code, errOut)
	}
}

// inState writes the story into the state to, entered at minute 3.
func inState(t *testing.T, repo *workitem.Repo, to string) {
	t.Helper()
	it, err := repo.Get("S-0001")
	if err != nil {
		t.Fatal(err)
	}
	it.Status, it.Updated = to, answerAt(3).Format(workitem.TimeFormat)
	it.Transitions = append(it.Transitions, workitem.Transition{To: to, At: it.Updated, By: "alex"})
	if err := repo.Save(it); err != nil {
		t.Fatal(err)
	}
}

// overrules runs flai thread overrule in dir at minute 4.
func overrules(t *testing.T, dir string, args ...string) (string, string, int) {
	t.Helper()
	return runInAt(t, dir, answerAt(4), append([]string{"thread", "overrule"}, args...)...)
}

// overruledJSON is what flai thread overrule answers with --json.
type overruledJSON struct {
	Thread    string            `json:"thread"`
	Title     string            `json:"title"`
	DryRun    bool              `json:"dry_run"`
	Would     *overrule.Effects `json:"would"`
	Did       *overrule.Effects `json:"did"`
	Status    string            `json:"thread_status"`
	ServeRuns bool              `json:"serve_runs"`
	Next      []string          `json:"next"`
	Digest    struct{ Path string }
	Draft     *overrule.Draft
	Removed   []overrule.Waived `json:"waivers_removed"`
	// Preference is the one that was written.
	Preference *overrule.Preference
	Stopped    *struct {
		Written []string
		Final   bool
		Error   string
	}
}

func overrulesJSON(t *testing.T, dir string, args ...string) overruledJSON {
	t.Helper()
	out, errOut, code := overrules(t, dir, append(args, "--json")...)
	var got overruledJSON
	if err := json.Unmarshal([]byte(out), &got); code != 0 || err != nil {
		t.Fatalf("overrule %v: %d %v %s\n%s", args, code, err, errOut, out)
	}
	return got
}

// projectFiles is every file of the project but its cache.
func projectFiles(t *testing.T, repo *workitem.Repo) map[string]string {
	t.Helper()
	files := wipOf(t, repo)
	design := filepath.Join(repo.Root, "design")
	if err := filepath.WalkDir(design, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			files[path] = read(t, path)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return files
}

// contains fails the test for each of want that text lacks.
func contains(t *testing.T, name, text string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(text, w) {
			t.Errorf("%s lacks %q:\n%s", name, w, text)
		}
	}
}

// S-1140 criteria 3, 4, 5, 7, and 8: on a story in each state and on a
// document, with a preference and without, the overrule does what its dry run
// said, and the dry run writes nothing.
func TestThreadOverruleDoesWhatItsDryRunSays(t *testing.T) {
	for _, c := range []struct {
		state, thread, status, starts, draft string
		sendsBack                            bool
	}{
		{"ready", "TH-0001", "answered", "", "", false},
		{"in-progress", "TH-0001", "answered", "agent-S-0001", "", false},
		{"review", "TH-0001", "answered", "agent-S-0001", "", true},
		{"validate", "TH-0001", "answered", "agent-S-0001", "", true},
		{"done", "TH-0001", "resolved", "", "remediation", false},
		{"cancelled", "TH-0001", "resolved", "", "", false},
		{"in-progress", "TH-0005", "answered", "", "improvement", false},
	} {
		for _, preference := range []string{"", "Show a thing before its tool"} {
			t.Run(fmt.Sprintf("%s %s %t", c.thread, c.state, preference != ""), func(t *testing.T) {
				repo := decidedProject(t)
				inState(t, repo, c.state)
				args := []string{c.thread, "The CLI, after all.", "--decision", firstDecision}
				if preference != "" {
					args = append(args, "--preference", preference, "--applies", "Both would do")
				}
				was := projectFiles(t, repo)
				dry := overrulesJSON(t, repo.Root, append(args, "--dry-run")...)
				if is := projectFiles(t, repo); !reflect.DeepEqual(was, is) {
					t.Error("the dry run wrote something")
				}
				got := overrulesJSON(t, repo.Root, args...)
				if !dry.DryRun || got.DryRun || dry.Would == nil || !reflect.DeepEqual(dry.Would, got.Did) {
					t.Errorf("the dry run said %+v, and the overrule did %+v", dry.Would, got.Did)
				}
				if got.Status != c.status || got.Did.Starts != c.starts || got.Did.SendsBack != c.sendsBack || got.Did.Drafts != c.draft {
					t.Errorf("the thread is %s, and it did %+v", got.Status, got.Did)
				}
				if (got.Draft != nil) != (c.draft != "") || (got.Preference != nil) != (preference != "") || got.Digest.Path == "" {
					t.Errorf("it made the draft %+v, the preference %+v, and the digest entry %+v", got.Draft, got.Preference, got.Digest)
				}
				if got.Draft != nil {
					contains(t, "the draft", read(t, filepath.Join(repo.Root, got.Draft.Path)), "The dashboard first.", "The CLI, after all.", "nature: "+c.draft, "draft: true")
				}
				shown, _, _ := runIn(t, repo.Root, "thread", "show", c.thread)
				contains(t, "flai thread show", shown, "2026-09-15T21:04:00Z alex (overrule)\nOverrules: the decision of "+firstDecision+" delegate: The dashboard first.", "Answer: The CLI, after all.")
				if n := read(t, repo.NarrativePath("S-0001")); strings.Contains(n, c.thread+" (answered") != (c.status == "answered" && c.thread == "TH-0001") {
					t.Errorf("the narrative mirrors the thread wrongly:\n%s", n)
				}
			})
		}
	}
}

// S-1140 criteria 6 and 7, in words: a waiver is taken back, a write that was
// allowed is named, and a document's thread gets a draft story.
func TestThreadOverruleSaysInWordsWhatItDid(t *testing.T) {
	repo := decidedProject(t)
	decideAs(t, repo, 3, "TH-0003", "--allow", "--verdict", "It may.", "--reason", "The story asks for it.")
	decideAs(t, repo, 3, "TH-0004", "--waive", "2", "--verdict", "It is waived.", "--reason", "Only the host shows it.")
	out, errOut, code := overrules(t, repo.Root, "TH-0003", "No, leave it.")
	if code != 0 {
		t.Fatal(errOut)
	}
	contains(t, "the overrule of an allow", out, "TH-0003 Allow Write .claude/settings.json?\n  on S-0001 Slice, in the state in-progress\n", "The decision of 2026-09-15T21:03:00Z is overruled:", "a write of `.claude/settings.json`")
	out, errOut, code = overrules(t, repo.Root, "TH-0004", "No, show it.")
	if code != 0 {
		t.Fatal(errOut)
	}
	contains(t, "the overrule of a waiver", out, "The waivers it gave are taken back, of criterion 2 of S-0001.", "the waiver of criterion 2 taken back: it runs on the host", "the digest entry D-")
	out, _, _ = overrules(t, repo.Root, "TH-0005", "No, it is wrong.", "--preference", "Keep it exact")
	contains(t, "the overrule on a document", out, "TH-0005 Is the plan right?\n  on design/system/plan.md\n", "the draft story S-0002 Follow the operator's answer to: Is the plan right?, in wip/kanban/stories/", "the preference P-01: Keep it exact")
	if list, _, _ := runIn(t, repo.Root, "criteria", "list", "S-0001"); strings.Contains(list, "waived") {
		t.Errorf("the waiver stands:\n%s", list)
	}
}

// S-1140 criterion 3: no session flai serve started overrules, whatever it
// names itself, and each is refused before the thread is read.
func TestThreadOverruleIsTheOperatorsAlone(t *testing.T) {
	repo := decidedProject(t)
	served := func(role, story string) map[string]string {
		return map[string]string{guard.StartedByEnv: guard.StartedByServe, "FLAI_ROLE": role, "FLAI_STORY": story, "FLAI_AGENT": "alex"}
	}
	cases := map[string]map[string]string{"a story's agent": served("", "S-0001"), "its sub-agent": served("verifier", "S-0001"), "the mark alone": served("", ""), "a story by hand": {"FLAI_STORY": "S-0001"}}
	for _, role := range []string{guard.RoleDecide, guard.RolePlan, guard.RoleOrchestrate, guard.RoleAnalyze, guard.RoleCurate, guard.RoleMerge, guard.RoleAssist, "triage"} {
		cases["the role "+role] = served(role, "")
	}
	was := projectFiles(t, repo)
	for name, env := range cases {
		sessionOf(t, env)
		for _, args := range [][]string{{"TH-0001", "No."}, {"TH-0099", "No.", "--by", "alex"}, {"TH-0001"}, {"TH-0001", "No.", "--dry-run"}} {
			if _, errOut, code := overrules(t, repo.Root, args...); code != 1 || !strings.Contains(errOut, "the operator's alone") || !strings.Contains(errOut, "ask the operator on a thread") || !strings.Contains(errOut, "flai thread overrule "+args[0]) {
				t.Errorf("%s, %v: %d %s", name, args, code, errOut)
			}
		}
	}
	if !reflect.DeepEqual(was, projectFiles(t, repo)) {
		t.Error("a refused session wrote something")
	}
}

func TestThreadOverruleRefusesWhatCannotBeOverruled(t *testing.T) {
	repo := decidedProject(t)
	if _, err := threads.Reply(repo, "TH-0005", "agent-S-0001", "And now?", answerAt(3)); err != nil {
		t.Fatal(err)
	}
	decideAs(t, repo, 3, "TH-0005", "--answer", "Yes.", "--verdict", "It is right.", "--class", "scope", "--reason", "It reads well.")
	mustPreference(t, repo.Root, "add", "Keep it exact", "--applies", "always", "--thread", "TH-0002")
	was := projectFiles(t, repo)
	for name, c := range map[string]struct {
		want string
		args []string
	}{
		"no answer":               {"rule: an overrule needs two things, the ID of the thread and your answer in quotes", []string{"TH-0001"}},
		"a blank answer":          {"rule: the overrule on TH-0001: it has no answer", []string{"TH-0001", "  "}},
		"no such thread":          {"TH-0099 not found", []string{"TH-0099", "No."}},
		"no decision":             {"rule: TH-0002 has no decision of the delegate's to overrule", []string{"TH-0002", "No."}},
		"a newer decision":        {"rule: the decision of " + firstDecision + " is no longer the newest on TH-0005", []string{"TH-0005", "No.", "--decision", firstDecision}},
		"an empty decision":       {"rule: --decision is empty", []string{"TH-0001", "No.", "--decision", ""}},
		"applies alone":           {"rule: --applies says when a preference applies", []string{"TH-0001", "No.", "--applies", "always"}},
		"another's name":          {"rule: sam is none of the operator's names", []string{"TH-0001", "No.", "--by", "sam"}},
		"a preference held":       {"rule: the preference given with the overrule on TH-0001", []string{"TH-0001", "No.", "--preference", "Keep it exact"}},
		"a preference on 2 lines": {"rule: the preference given with the overrule on TH-0001", []string{"TH-0001", "No.", "--preference", "Keep it\nexact"}},
	} {
		for _, more := range [][]string{nil, {"--dry-run"}} {
			if out, errOut, code := overrules(t, repo.Root, append(more, c.args...)...); code != 1 || out != "" || !strings.Contains(errOut, c.want) {
				t.Errorf("%s %v: %d %s %s, want %q", name, more, code, out, errOut, c.want)
			}
		}
	}
	if !reflect.DeepEqual(was, projectFiles(t, repo)) {
		t.Error("a refused overrule wrote something")
	}
}

// A draft story flai check refuses is told with its findings and the exit code
// of a refused write, also when a part of the overrule was written before it.
func TestThreadOverrulePrintsWhyADraftIsRefused(t *testing.T) {
	t.Parallel()
	refused := fmt.Errorf("the draft story is not made: %w", &docedit.RefusedError{Reason: "flai check has 1 finding", Findings: []check.Finding{{Path: "wip/a.md", Line: 3, Level: "error", Rule: "item.sequence", Message: "it cannot follow"}}})
	for name, c := range map[string]struct {
		err     error
		stopped bool
	}{"nothing written": {refused, false}, "a part written": {&overrule.StoppedError{Thread: "TH-0001", Written: []string{"the preference P-01"}, Err: refused}, true}} {
		var text bytes.Buffer
		var out overruled
		var exit *exitError
		err := (&app{out: &text}).overruleFailed(&out, c.err)
		if !errors.As(err, &exit) || exit.code != exitDocRefused || out.Refused == nil || (out.Stopped != nil) != c.stopped || text.String() != "wip/a.md:3: error: item.sequence: it cannot follow\n" {
			t.Errorf("%s: %v, %+v, and the text %q", name, err, out, text.String())
		}
	}
}

// An overrule whose thread could not be written says what was, and the same
// command finishes it and writes nothing twice.
func TestThreadOverruleThatStoppedIsFinishedByTheSameCommand(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes to any folder")
	}
	repo := decidedProject(t)
	dir := filepath.Join(repo.Root, "wip", "threads")
	chmod := func(mode os.FileMode) {
		t.Helper()
		if err := os.Chmod(dir, mode); err != nil {
			t.Fatal(err)
		}
	}
	args := []string{"TH-0001", "The CLI.", "--preference", "Show the tool first", "--json"}
	chmod(0o555)
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	out, errOut, code := overrules(t, repo.Root, args...)
	text, _, _ := overrules(t, repo.Root, args[:4]...)
	chmod(0o755)
	var got overruledJSON
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != 1 || got.Stopped == nil || got.Stopped.Final || !reflect.DeepEqual(got.Stopped.Written, []string{"the preference P-01"}) || got.Digest.Path != "" {
		t.Fatalf("the overrule that stopped: %d %v %s\n%s", code, err, errOut, out)
	}
	contains(t, "its error", errOut, "stopped after it had written the preference P-01", "make the same call again")
	contains(t, "its text", text, "did not finish. It was to do this:", "the preference P-01: Show the tool first (made by an earlier call)")
	if got = overrulesJSON(t, repo.Root, args[:4]...); got.Stopped != nil || got.Status != "answered" || got.Preference == nil || !got.Preference.Found || got.Digest.Path == "" {
		t.Errorf("the second call: %+v", got)
	}
	if n := strings.Count(recordOf(t, repo.Root), "### P-"); n != 1 {
		t.Errorf("the record has %d entries", n)
	}
}

// S-1140 criteria 4 and 8: the answer says what flai serve does next, and that
// it does nothing while it does not run or may not.
func TestThreadOverruleSaysWhatHappensNext(t *testing.T) {
	const infers, off, down, held = "flai serve starts the delegate to work one out", "flai preference add", "flai serve does not run for this project", "flai serve enable agent"
	for name, c := range map[string]struct {
		actions []string
		runs    bool
		args    []string
		next    []string
	}{
		"all runs":                {[]string{"agent", "delegate"}, true, nil, []string{infers}},
		"with a preference":       {[]string{"agent", "delegate"}, true, []string{"--preference", "Show the tool first"}, nil},
		"flai serve is down":      {[]string{"agent", "delegate"}, false, nil, []string{infers, down}},
		"the delegate is off":     {[]string{"agent"}, true, nil, []string{off}},
		"no agent may be started": {[]string{"delegate"}, true, nil, []string{held, infers}},
		"nothing is on or runs":   {nil, false, []string{"--preference", "Show the tool first"}, []string{held, down}},
	} {
		t.Run(name, func(t *testing.T) {
			repo := decidedProject(t)
			actionsOn(t, config.AllProjects, c.actions...)
			if c.runs {
				writeServeState(t, configOf(t), serve.Status{Connections: map[string]channel.State{repo.Root: {}}})
			}
			out, errOut, code := overrules(t, repo.Root, append([]string{"TH-0001", "The CLI.", "--dry-run", "--json"}, c.args...)...)
			var got overruledJSON
			if err := json.Unmarshal([]byte(out), &got); code != 0 || err != nil {
				t.Fatalf("%d %v %s", code, err, errOut)
			}
			if got.ServeRuns != c.runs || len(got.Next) != len(c.next) {
				t.Fatalf("flai serve runs: %v, and next is %q", got.ServeRuns, got.Next)
			}
			for i, want := range c.next {
				contains(t, "what is next", got.Next[i], want)
			}
		})
	}
}

// The overrule is the main checkout's wherever it runs: from a story's worktree
// it writes the same files as from the main checkout.
func TestThreadOverruleFromAWorktree(t *testing.T) {
	here, there := decidedProject(t), decidedProject(t)
	wt := there.WorktreePath("S-0001")
	writeIn(t, wt, ".git", "gitdir: "+filepath.Join(there.Root, ".git", "worktrees", "S-0001")+"\n")
	writeIn(t, wt, "system-flow.yaml", decideManifest)
	args := []string{"TH-0005", "No.", "--preference", "Keep it exact"}
	if a, b := overrulesJSON(t, here.Root, args...), overrulesJSON(t, wt, args...); !reflect.DeepEqual(a, b) {
		t.Errorf("the main checkout answers %+v, and the worktree %+v", a, b)
	}
	strip := func(repo *workitem.Repo) map[string]string {
		out := map[string]string{}
		for path, text := range projectFiles(t, repo) {
			out[strings.TrimPrefix(path, repo.Root)] = text
		}
		return out
	}
	if a, b := strip(here), strip(there); !maps.Equal(a, b) {
		t.Error("the worktree's overrule wrote other files than the main checkout's")
	}
}
