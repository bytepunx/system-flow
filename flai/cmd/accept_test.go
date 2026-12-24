package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/messages"
	"github.com/bytepunx/system-flow/flai/internal/preview"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

func TestAcceptEndToEnd(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	_ = os.MkdirAll(filepath.Join(root, "design", "conventions"), 0o755)
	_ = os.WriteFile(filepath.Join(root, "design", "conventions", "README.md"), []byte("# c\n"), 0o644)
	_ = os.WriteFile(filepath.Join(root, "system-flow.yaml"), []byte("version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\nprojects:\n  - name: cli\n    path: cli\n    kind: go\n    tags: [command]\n"), 0o644)
	_ = os.MkdirAll(filepath.Join(root, "cli"), 0o755)
	_ = os.WriteFile(filepath.Join(root, "cli", "main.go"), []byte("package main\n"), 0o644)
	// flai keeps its cache, the event log among it, out of git (ADR-0211 §4)
	_ = os.WriteFile(filepath.Join(root, ".gitignore"), []byte(".flai-cache/\n"), 0o644)
	r := execx.System{}
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"config", "user.email", "t@t"}, {"config", "user.name", "t"}, {"add", "-A"}, {"commit", "-q", "-m", "init"}} {
		if _, err := r.Run(root, "git", args...); err != nil {
			t.Fatal(err)
		}
	}
	for _, step := range [][]string{
		{"epic", "new", "E"}, {"story", "new", "Ship it", "--epic", "E-0001", "--tag", "command"}, {"task", "new", "T", "--story", "S-0001"},
	} {
		if _, errOut, code := runIn(t, root, step...); code != 0 {
			t.Fatalf("%v: %s", step, errOut)
		}
	}
	sp := filepath.Join(root, "wip", "kanban", "stories", "S-0001-ship-it.md")
	b, _ := os.ReadFile(sp)
	_ = os.WriteFile(sp, []byte(strings.Replace(string(b), "- [ ]\n", "- [x] done\n", 1)), 0o644)
	for _, step := range [][]string{{"move", "S-0001", "ready"}, {"move", "S-0001", "in-progress"}, {"move", "T-0001", "ready"}, {"move", "T-0001", "in-progress"}, {"move", "T-0001", "done"}, {"move", "S-0001", "review"}} {
		if _, errOut, code := runIn(t, root, step...); code != 0 {
			t.Fatalf("%v: %s", step, errOut)
		}
	}
	_ = os.WriteFile(filepath.Join(root, "cli", "feature.go"), []byte("package main\n"), 0o644)
	for _, args := range [][]string{{"add", "-A"}, {"commit", "-q", "-m", "feat: [S-0001] ship it"}} {
		if _, err := r.Run(root, "git", args...); err != nil {
			t.Fatal(err)
		}
	}
	out, errOut, code := runIn(t, root, "release", "S-0001", "--dry-run")
	if code != 0 || !strings.Contains(out, "cli        0.0.0 -> 0.1.0  minor  delivered") {
		t.Fatalf("release dry run: %d %s %s", code, out, errOut)
	}
	out, errOut, code = runIn(t, root, "accept", "S-0001", "--by", "alex", "--trailer", "Co-Authored-By: t <t@t>")
	if code != 0 {
		t.Fatalf("accept: %s\n%s", errOut, out)
	}
	// the story, its task, and E-0001, whose only story it is (S-0200)
	if !strings.Contains(out, "accepted S-0001: done, 3 items archived, committed") || !strings.Contains(out, "E-0001 followed it from review to done, archived") {
		t.Errorf("summary: %s", out)
	}
	if _, err := os.Stat(filepath.Join(root, "wip", "archive", "kanban", "stories", "S-0001-ship-it.md")); err != nil {
		t.Error("story not archived")
	}
	log, _ := r.Run(root, "git", "log", "-1", "--format=%B")
	if !strings.HasPrefix(log, "chore: [S-0001] accept and archive, with E-0001") || !strings.Contains(log, "Co-Authored-By: t <t@t>") {
		t.Errorf("commit message:\n%s", log)
	}
	st, _ := r.Run(root, "git", "status", "--porcelain")
	if strings.TrimSpace(st) != "" {
		t.Errorf("working tree dirty after accept:\n%s", st)
	}
	tag, _ := r.Run(root, "git", "tag", "-l", "cli/*")
	if strings.TrimSpace(tag) != "" {
		t.Errorf("acceptance alone creates no tag: %q", tag)
	}
	_, errOut, code = runIn(t, root, "accept", "S-0001", "--by", "alex")
	if code == 0 || !strings.Contains(errOut, "already done") {
		t.Errorf("second accept must refuse: %s", errOut)
	}
	if _, err := os.Stat(filepath.Join(root, "wip", "archive", "kanban", "epics", "E-0001-e.md")); err != nil {
		t.Error("the epic is archived with its last story")
	}
	// an epic with no story is accepted straight from backlog: walked to
	// done, no release
	if _, errOut, code := runIn(t, root, "epic", "new", "Empty"); code != 0 {
		t.Fatal(errOut)
	}
	out, errOut, code = runIn(t, root, "accept", "E-0002", "--by", "alex")
	if code != 0 || !strings.Contains(out, "accepted E-0002: done") {
		t.Errorf("epic accept from backlog: %d %s %s", code, out, errOut)
	}
}

// I-0204: a story branch flai serve pushed tracks origin's copy. The
// acceptance rebase rewrites its commits, so git branch -d refused the branch
// as not merged to its upstream, after main had the work and the worktree was
// gone. The acceptance deletes it with -D and finishes.
func TestAcceptDeletesABranchWhoseUpstreamTheRebaseLeftBehind(t *testing.T) {
	t.Parallel()
	root := pushedStoryInReview(t)
	if _, errOut, code := runIn(t, root, "accept", "S-0001", "--by", "alex"); code != 0 {
		t.Fatalf("accept: %d %s", code, errOut)
	}
	if got := gitIn(t, root, "show", "main:design/x.md"); got != "the story's" {
		t.Errorf("main must carry the story's work: %q", got)
	}
	if gitIn(t, root, "branch", "--list", "story/S-0001") != "" {
		t.Error("an accepted story's branch is removed")
	}
	if b, _ := os.ReadFile(filepath.Join(root, "wip/archive/kanban/stories/S-0001-pushed.md")); !strings.Contains(string(b), "status: done") {
		t.Error("the story is done and archived")
	}
}

// I-0204: an acceptance that stopped after its fast-forward, with the work
// on main, the worktree removed, and the branch left, finishes when run
// again: it fast-forwards nothing and deletes the branch.
func TestAcceptFinishesFromAFastForwardItAlreadyMade(t *testing.T) {
	t.Parallel()
	root := pushedStoryInReview(t)
	wt := filepath.Join(root, ".flai-cache", "worktrees", "S-0001")
	gitIn(t, wt, "rebase", "-q", "main")
	gitIn(t, root, "merge", "-q", "--ff-only", "story/S-0001")
	gitIn(t, root, "worktree", "remove", wt)
	merged := gitIn(t, root, "rev-parse", "main")

	if _, errOut, code := runIn(t, root, "accept", "S-0001", "--by", "alex"); code != 0 {
		t.Fatalf("accepting again must finish: %d %s", code, errOut)
	}
	if gitIn(t, root, "branch", "--list", "story/S-0001") != "" {
		t.Error("the branch left behind is removed")
	}
	if got := gitIn(t, root, "rev-parse", "main~1"); got != merged {
		t.Errorf("main must be the merge it had, %s, and the acceptance commit: main~1 is %s", merged, got)
	}
}

// pushedStoryInReview makes a project with story S-0001 in review whose
// branch commits design/x.md and is pushed to a bare origin with its
// upstream set, as flai serve pushes it for a pull request, and main a
// commit past the branch's base, so the acceptance rebase rewrites it.
func pushedStoryInReview(t *testing.T) (root string) {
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
	_ = os.WriteFile(filepath.Join(root, ".gitignore"), []byte(".flai-cache/\n"), 0o644)
	gitIn(t, root, "init", "-q", "-b", "main")
	gitIn(t, root, "config", "user.email", "t@t")
	gitIn(t, root, "config", "user.name", "t")
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "init")
	origin := filepath.Join(t.TempDir(), "origin.git")
	gitIn(t, root, "init", "-q", "--bare", origin)
	gitIn(t, root, "remote", "add", "origin", origin)
	for _, args := range [][]string{{"epic", "new", "Epic"}, {"story", "new", "Pushed", "--epic", "E-0001"}} {
		if _, errOut, code := runIn(t, root, args...); code != 0 {
			t.Fatal(errOut)
		}
	}
	storyFile := filepath.Join(root, "wip/kanban/stories/S-0001-pushed.md")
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
	wt := filepath.Join(root, ".flai-cache", "worktrees", "S-0001")
	_ = os.WriteFile(filepath.Join(wt, "design", "x.md"), []byte("the story's\n"), 0o644)
	gitIn(t, wt, "add", "-A")
	gitIn(t, wt, "commit", "-q", "-m", "docs: [S-0001] x")
	gitIn(t, wt, "push", "-q", "-u", "origin", "story/S-0001")
	// the story goes to review while its branch contains main (S-1027), and
	// main moves on while it waits there
	if _, errOut, code := runIn(t, root, "move", "S-0001", "review"); code != 0 {
		t.Fatal(errOut)
	}
	_ = os.WriteFile(filepath.Join(root, "design", "y.md"), []byte("main's\n"), 0o644)
	gitIn(t, root, "add", "design/y.md")
	gitIn(t, root, "commit", "-q", "-m", "docs: main's y")
	return root
}

// hasAcceptT4404 reports whether acts holds Accept for story: accept.run with
// id the story.
func hasAcceptT4404(acts []actions.Action, story string) bool {
	for _, act := range acts {
		if act.Method == "accept.run" && act.Params["id"] == story {
			return true
		}
	}
	return false
}

// fatalActionsT4404 are the actions of the fatal event in errOut, the JSON
// log a command wrote, each as the object it is written as; nil when the
// event names none.
func fatalActionsT4404(t *testing.T, errOut string) []map[string]any {
	t.Helper()
	fatal := find(events(t, errOut), "command failed")
	if fatal == nil {
		t.Fatalf("no fatal event:\n%s", errOut)
	}
	raw, _ := fatal["actions"].([]any)
	var out []map[string]any
	for _, a := range raw {
		m, ok := a.(map[string]any)
		if !ok {
			t.Fatalf("an action is an object: %v", a)
		}
		out = append(out, m)
	}
	return out
}

// fatalHasAcceptT4404 reports whether the fatal event's actions acts hold
// Accept for story.
func fatalHasAcceptT4404(acts []map[string]any, story string) bool {
	for _, a := range acts {
		if params, _ := a["params"].(map[string]any); a["method"] == "accept.run" && params["id"] == story {
			return true
		}
	}
	return false
}

// failRunnerT4404 answers git as the commands it is told of do: the output
// of the first entry of outs whose key the command line holds, failing with
// it when that key is also in fails, and success with no output otherwise.
type failRunnerT4404 struct {
	outs  map[string]string
	fails map[string]bool
}

func (r failRunnerT4404) Run(_, name string, args ...string) (string, error) {
	line := name + " " + strings.Join(args, " ")
	for key, failed := range r.fails {
		if failed && strings.Contains(line, key) {
			return r.outs[key], fmt.Errorf("git %s failed", strings.TrimSpace(key))
		}
	}
	for key, out := range r.outs {
		if strings.Contains(line, key) {
			return out, nil
		}
	}
	return "", nil
}

func (r failRunnerT4404) RunInput(dir, name, _ string, args ...string) (string, error) {
	return r.Run(dir, name, args...)
}

func (failRunnerT4404) LookPath(name string) (string, error) { return name, nil }

// projectT4404 is a project with story S-0001, opened.
func projectT4404(t *testing.T) (*workitem.Repo, *workitem.Item) {
	t.Helper()
	repo, err := workitem.Open(tempProject(t))
	if err != nil {
		t.Fatal(err)
	}
	it, err := repo.Create(workitem.NewOptions{Type: workitem.Story, Title: "Ship it", Owner: "t", Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	return repo, it
}

// S-1035 (ADR-0402): each failure of an acceptance that running flai accept
// again finishes or retries carries Accept for the story, and its words, and
// the error it wraps, are as before.
func TestAcceptAgainFailuresCarryAcceptT4404(t *testing.T) {
	t.Parallel()
	gitErr := errors.New("pre-commit refuses the commit")
	for _, c := range []struct {
		name string
		err  error
		want string
	}{
		{"notCommittedShared", notCommittedShared("S-0001", "commit", "index.lock exists"),
			"commit the main checkout's uncommitted files under wip, design, and the shared paths before accepting S-0001: index.lock exists\nnothing is merged and the story stays in review; once git's error above is resolved, run flai accept S-0001 again"},
		{"notCommitted", notCommitted("S-0001", &preview.Acceptance{Merged: true, Branch: "story/S-0001"}, "staged", gitErr),
			"commit the acceptance of S-0001: pre-commit refuses the commit\nstory/S-0001 is merged and S-0001 is done and archived, and its changes are staged in the main checkout but not committed; once git's error above is resolved, run flai accept S-0001 to commit them"},
	} {
		if c.err.Error() != c.want {
			t.Errorf("%s: the words must stay:\n%s\nwant:\n%s", c.name, c.err, c.want)
		}
		if acts := errorActions(c.err); len(acts) != 1 || !hasAcceptT4404(acts, "S-0001") {
			t.Errorf("%s must carry Accept S-0001: %+v", c.name, acts)
		}
	}
	if err := notCommitted("S-0001", &preview.Acceptance{}, "staged", gitErr); !errors.Is(err, gitErr) {
		t.Errorf("notCommitted keeps git's error in its chain: %v", err)
	}
}

// S-1035 (ADR-0402): an approval refused while flai queue hold holds the
// validating lane's pull carries the steps its text names, Accept among
// them, its words as before, and is no exit code, so it exits 1 as before.
func TestLaneHeldCarriesItsStepsT4404(t *testing.T) {
	t.Parallel()
	lane := workflow.Lane{State: "validating", Approve: "review"}
	err := laneHeld("S-0001", lane, mergequeue.State{Held: true, HeldBy: "alex"})
	if want := "rule: " + mergequeue.LaneHeldText("S-0001", lane, "alex"); err.Error() != want {
		t.Errorf("the words must stay:\n%s\nwant:\n%s", err, want)
	}
	acts := errorActions(err)
	if !reflect.DeepEqual(acts, mergequeue.LaneHeldActions("S-0001", lane)) || !hasAcceptT4404(acts, "S-0001") {
		t.Errorf("laneHeld must carry the lane's steps, Accept S-0001 among them: %+v", acts)
	}
	var ee *exitError
	if errors.As(err, &ee) {
		t.Errorf("a rule refusal is no exit code: %v", ee)
	}
}

// S-1035 (ADR-0402): an acceptance its preview's blockers hold is refused
// with their words, as before, carrying the actions the preview names for
// them; with none, it carries none.
func TestNotYetAcceptedCarriesThePreviewsActionsT4404(t *testing.T) {
	t.Parallel()
	res := &preview.Acceptance{ID: "S-0001", Blockers: []string{"the queue tiers did not run", "the namespace is not deployed"},
		Actions: []actions.Action{actions.CloseOut("S-0001"), actions.Deploy("S-0001")}}
	err := notYetAccepted("S-0001", res)
	if want := "S-0001 cannot be accepted yet: the queue tiers did not run; the namespace is not deployed"; err.Error() != want {
		t.Errorf("the words must stay:\n%s\nwant:\n%s", err, want)
	}
	if acts := errorActions(err); !reflect.DeepEqual(acts, res.Actions) {
		t.Errorf("the refusal must carry the preview's actions: %+v", acts)
	}
	if acts := errorActions(notYetAccepted("S-0001", &preview.Acceptance{Blockers: []string{"held"}})); acts != nil {
		t.Errorf("a preview with no actions gives none: %+v", acts)
	}
}

// S-1035 (ADR-0402): the threads or conversations an acceptance could not
// resolve or close, and the shared set it could not check before the merge,
// carry Accept, and their words are as before.
func TestAcceptStepsThatFailCarryAcceptT4404(t *testing.T) {
	t.Parallel()
	repo, it := projectT4404(t)
	for _, dir := range []string{threads.Dir(repo), messages.Dir(repo)} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// a thread and a conversation that cannot be read
	if err := os.WriteFile(filepath.Join(threads.Dir(repo), "TH-0001-broken.md"), []byte("---\nid: [\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(messages.Dir(repo), "MS-0001-broken.md"), []byte("---\nid: [\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := &app{out: &bytes.Buffer{}, errOut: &bytes.Buffer{}, clock: func() time.Time { return time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC) }}
	res := &preview.Acceptance{ID: it.ID}

	err := a.resolveAccepted(repo, it, res, []string{it.ID}, "alex")
	if err == nil || !strings.HasPrefix(err.Error(), "resolve the threads on what the acceptance of S-0001 archived: ") ||
		!strings.HasSuffix(err.Error(), "\nS-0001 is done and archived, but not committed; once the thread above is fixed, run flai accept S-0001 to resolve the threads left and commit") {
		t.Errorf("resolveAccepted's words must stay: %v", err)
	}
	if !hasAcceptT4404(errorActions(err), "S-0001") {
		t.Errorf("resolveAccepted must carry Accept S-0001: %+v", errorActions(err))
	}

	err = a.closeAccepted(repo, it, &accepted{Acceptance: res}, []string{it.ID}, "alex")
	if err == nil || !strings.HasPrefix(err.Error(), "close the conversations of what the acceptance of S-0001 archived: ") ||
		!strings.HasSuffix(err.Error(), "\nS-0001 is done and archived, but not committed; once the conversation above is fixed, run flai accept S-0001 to close the conversations left and commit") {
		t.Errorf("closeAccepted's words must stay: %v", err)
	}
	if !hasAcceptT4404(errorActions(err), "S-0001") {
		t.Errorf("closeAccepted must carry Accept S-0001: %+v", errorActions(err))
	}

	a.runner = failRunnerT4404{outs: map[string]string{"rev-parse --abbrev-ref HEAD": "main", " diff ": ""}, fails: map[string]bool{" diff ": true}}
	err = a.commitSharedBeforeMerge(repo, it, &preview.Acceptance{ID: it.ID, Branch: "story/S-0001", SharedUncommitted: []string{"wip/notes.md"}}, nil)
	if want := "cannot read the files the change from main to story/S-0001 changes: git diff failed; check that both commits are in the repository; nothing is merged, so fix that and run flai accept S-0001 again"; err == nil || err.Error() != want {
		t.Errorf("commitSharedBeforeMerge's words must stay:\n%v\nwant:\n%s", err, want)
	}
	if !hasAcceptT4404(errorActions(err), "S-0001") {
		t.Errorf("commitSharedBeforeMerge must carry Accept S-0001: %+v", errorActions(err))
	}
}

// refusalT4404 is a refusal with actions of its own, as the preview's and the
// merge queue's carry (ADR-0402).
type refusalT4404 struct{ story string }

func (r *refusalT4404) Error() string { return "rule: " + r.story + " is held" }

func (r *refusalT4404) Actions() []actions.Action { return []actions.Action{actions.Accept(r.story)} }

// S-1035 (ADR-0402 § 2): flai accept's refusal keeps the actions of the
// error it was given, its own or one it wraps, in the error it returns, and
// so in the fatal event, with the exit code as before: under --json the send
// back is printed with them, and exits 4.
func TestAcceptRefusalKeepsTheErrorsActionsT4404(t *testing.T) {
	t.Setenv("LOG_FORMAT", "json")
	held := fmt.Errorf("accept S-0001: %w", &refusalT4404{story: "S-0001"})
	for _, jsonOut := range []bool{false, true} {
		var out, errOut bytes.Buffer
		a := &app{out: &out, errOut: &errOut, jsonOut: jsonOut}
		err := a.acceptRefusal(held)
		if err.Error() != held.Error() || !hasAcceptT4404(errorActions(err), "S-0001") {
			t.Errorf("json %v: a refusal with actions keeps them and its words: %v %+v", jsonOut, err, errorActions(err))
		}
		if code := a.exitCode(err); code != 1 || !fatalHasAcceptT4404(fatalActionsT4404(t, errOut.String()), "S-0001") {
			t.Errorf("json %v: exit %d, want 1, with Accept in the fatal event:\n%s", jsonOut, code, errOut.String())
		}
	}

	sent := &sentBack{ID: "S-0001", Reason: "S-0001 was sent back", SentBack: true, Branch: "story/S-0001", Base: "main", Conflicts: []string{"a.go"}, Thread: "TH-0001"}
	for _, c := range []struct {
		name string
		err  error
		acts int
	}{
		{"with actions", withActions(sent, actions.RebaseAndResolve("S-0001")), 1},
		{"without actions", sent, 0},
	} {
		var out, errOut bytes.Buffer
		a := &app{out: &out, errOut: &errOut, jsonOut: true}
		err := a.acceptRefusal(c.err)
		var printed struct {
			Refused map[string]any `json:"refused"`
		}
		if jerr := json.Unmarshal(out.Bytes(), &printed); jerr != nil {
			t.Fatalf("%s: %v: %s", c.name, jerr, out.String())
		}
		if printed.Refused["id"] != "S-0001" || printed.Refused["reason"] != "S-0001 was sent back" || printed.Refused["thread"] != "TH-0001" || printed.Refused["sent_back"] != true {
			t.Errorf("%s: the send back keeps its fields: %v", c.name, printed.Refused)
		}
		acts, _ := printed.Refused["actions"].([]any)
		_, has := printed.Refused["actions"]
		if len(acts) != c.acts || (c.acts == 0 && has) {
			t.Errorf("%s: the printed refusal must carry %d actions: %v", c.name, c.acts, printed.Refused)
		}
		if c.acts > 0 && acts[0].(map[string]any)["method"] != "accept.resolve" {
			t.Errorf("%s: the printed action is the error's: %v", c.name, acts)
		}
		if code := a.exitCode(err); code != exitDocRefused || len(fatalActionsT4404(t, errOut.String())) != c.acts {
			t.Errorf("%s: exit %d, want %d, with %d actions in the fatal event:\n%s", c.name, code, exitDocRefused, c.acts, errOut.String())
		}
	}
}
