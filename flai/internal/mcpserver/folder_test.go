package mcpserver

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bytepunx/system-flow/flai/internal/atomicfile"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// makeProject writes a minimal system-flow project with key at dir.
func makeProject(t *testing.T, dir, key string) *workitem.Repo {
	t.Helper()
	for _, d := range []string{"design/system", "docs/users", "wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents", "wip/archive"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	m := "version: 1\nname: " + key + "\nkey: " + key + "\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"
	if err := os.WriteFile(filepath.Join(dir, "system-flow.yaml"), []byte(m), 0o644); err != nil {
		t.Fatal(err)
	}
	repo, err := workitem.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Create(workitem.NewOptions{Type: workitem.Epic, Title: "Epic of " + key, Owner: "alex", Now: t0}); err != nil {
		t.Fatal(err)
	}
	return repo
}

// backlogStoryIn makes a story with a criterion, left in backlog. It writes
// the criterion atomically, as flai writes items, so that a wait held
// meanwhile never reads the story half-written (I-0102).
func backlogStoryIn(t *testing.T, repo *workitem.Repo, title string, at time.Time, touches ...string) *workitem.Item {
	t.Helper()
	s, err := repo.Create(workitem.NewOptions{Type: workitem.Story, Title: title, Owner: "alex", Touches: touches, Now: at})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(s.Path)
	if err != nil {
		t.Fatal(err)
	}
	if err := atomicfile.WriteFile(s.Path, []byte(strings.Replace(string(data), "## Acceptance criteria\n", "## Acceptance criteria\n- [ ] works\n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if s, err = repo.Get(s.ID); err != nil {
		t.Fatal(err)
	}
	return s
}

// readyStoryIn makes a story with a criterion and moves it to ready.
func readyStoryIn(t *testing.T, repo *workitem.Repo, title string, at time.Time, touches ...string) *workitem.Item {
	t.Helper()
	s := backlogStoryIn(t, repo, title, at, touches...)
	if _, err := repo.Transition(s, workitem.Ready, "alex", "", at); err != nil {
		t.Fatal(err)
	}
	return s
}

type folderFixture struct {
	root  string
	cs    *mcp.ClientSession
	waits *heldWaits // the waits callHeld made, told by their heartbeats
}

func folderSetup(t *testing.T, root string) *folderFixture {
	t.Helper()
	return folderSetupWith(t, root, nil)
}

// folderSetupWith is folderSetup with options changed by with.
func folderSetupWith(t *testing.T, root string, with func(*Options)) *folderFixture {
	t.Helper()
	clock := t0.Add(time.Minute)
	// a held wait's first heartbeat comes once it has fingerprinted the
	// projects, which is how callHeld knows it is holding
	opt := Options{Folder: root, Agent: "claude", Version: "test", Now: func() time.Time { return clock }, Poll: 20 * time.Millisecond, MaxWait: 3 * time.Second, Rescan: time.Nanosecond, Heartbeat: 10 * time.Millisecond}
	if with != nil {
		with(&opt)
	}
	srv := New(opt)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	ct, st := mcp.NewInMemoryTransports()
	if _, err := srv.Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	f := &folderFixture{root: root, waits: newHeldWaits()}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test-agent", Version: "0"}, &mcp.ClientOptions{ProgressNotificationHandler: f.waits.heard}).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	f.cs = cs
	return f
}

// heldSetup is folderSetup for a test that changes a project under a held
// wait: the server holds a wait up to heldWait.
func heldSetup(t *testing.T, root string) *folderFixture {
	t.Helper()
	return folderSetupWith(t, root, func(o *Options) { o.MaxWait = heldWait })
}

func (f *folderFixture) call(t *testing.T, name string, args any) (out map[string]any, failed string) {
	t.Helper()
	res, err := f.cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: protocol error: %v", name, err)
	}
	if res.IsError {
		for _, c := range res.Content {
			if tc, ok := c.(*mcp.TextContent); ok {
				failed += tc.Text
			}
		}
		return nil, failed
	}
	data, _ := json.Marshal(res.StructuredContent)
	_ = json.Unmarshal(data, &out)
	return out, ""
}

// toolAnswer is what call answered, for a call made in a goroutine.
type toolAnswer struct {
	out    map[string]any
	failed string
}

// callHeld is heldWaits.callHeld on the fixture's client.
func (f *folderFixture) callHeld(t *testing.T, name string, args map[string]any) <-chan toolAnswer {
	t.Helper()
	return f.waits.callHeld(t, f.cs, name, args)
}

// answerOf is what call reads from a tool's result, for a call made in a
// goroutine, where t.Fatal cannot stop the test.
func answerOf(name string, res *mcp.CallToolResult, err error) toolAnswer {
	if err != nil {
		return toolAnswer{failed: name + ": protocol error: " + err.Error()}
	}
	var a toolAnswer
	if res.IsError {
		for _, c := range res.Content {
			if tc, ok := c.(*mcp.TextContent); ok {
				a.failed += tc.Text
			}
		}
		return a
	}
	data, _ := json.Marshal(res.StructuredContent)
	_ = json.Unmarshal(data, &a.out)
	return a
}

func projectKeys(out map[string]any) []string {
	var keys []string
	for _, p := range out["projects"].([]any) {
		keys = append(keys, p.(map[string]any)["project"].(string))
	}
	return keys
}

// S-0101: started in a folder that is not a project, the server serves every
// project in it and below it, and nothing else: not a hidden folder (story
// worktrees live in .flai-cache), not a folder with no manifest.
func TestAFolderServesEveryProjectBelowIt(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	alpha := makeProject(t, filepath.Join(root, "alpha"), "alpha")
	makeProject(t, filepath.Join(root, "org", "beta"), "beta")
	makeProject(t, filepath.Join(root, "alpha-copy", ".flai-cache", "worktrees", "x"), "hidden")
	_ = os.MkdirAll(filepath.Join(root, "plain"), 0o755)
	readyStoryIn(t, alpha, "Alpha work", t0)
	f := folderSetup(t, root)

	res, err := f.cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range res.Tools {
		names = append(names, tool.Name)
	}
	sort.Strings(names)
	if strings.Join(names, " ") != "accept activity_log adr_new agent_restart agent_start analyze board criteria_tick curate doc_get doc_search inbox issue_bump issue_close issue_new issue_story item_edit item_get item_move item_new kluster_checks kluster_deploy kluster_teardown message_escalate message_get message_reply message_send message_share order_by_policy permission_prompt plan prime promote_candidates queue_add release_evaluate release_publish resolve role_run shared_paths shared_paths_edit story_start stream_state subproject_edit subprojects task_done test thread_decide thread_get thread_open thread_reply thread_resolve verify versions wait_for_events wait_for_work who_touches" {
		t.Errorf("tools: %v", names)
	}
	in := f.cs.InitializeResult().Instructions
	for _, want := range []string{"When you start a story with story_start, its answer holds the story's prime pack", "when you take up a story of yours again, call prime with it", "A brief is not the document", "doc_get and its heading before relying on it or changing what it describes", "doc_search"} {
		if !strings.Contains(in, want) {
			t.Errorf("the instructions do not say to prime with the pack and fetch what it briefs (%q): %s", want, in)
		}
	}

	out, failed := f.call(t, "inbox", map[string]any{})
	if failed != "" || strings.Join(projectKeys(out), " ") != "alpha beta" {
		t.Fatalf("inbox: %v %s", out, failed)
	}
	first := out["projects"].([]any)[0].(map[string]any)
	if first["folder"] != "alpha" || len(first["ready"].([]any)) != 1 {
		t.Errorf("alpha's entry: %v", first)
	}
	if out, _ := f.call(t, "inbox", map[string]any{"project": "org/beta"}); strings.Join(projectKeys(out), " ") != "beta" {
		t.Errorf("one project by folder: %v", out)
	}
	if _, failed := f.call(t, "inbox", map[string]any{"story": "S-0001"}); !strings.Contains(failed, "name the project") {
		t.Errorf("a story without its project: %q", failed)
	}

	// a per-project tool needs the project when there are several
	if _, failed := f.call(t, "item_get", map[string]any{"id": "E-1"}); !strings.Contains(failed, "name one with project: alpha (alpha), beta (org/beta)") {
		t.Errorf("no project named: %q", failed)
	}
	if out, failed := f.call(t, "item_get", map[string]any{"id": "E-1", "project": "beta"}); failed != "" || out["title"] != "Epic of beta" {
		t.Errorf("beta's epic: %v %s", out, failed)
	}
	if _, failed := f.call(t, "board", map[string]any{"project": "gamma"}); !strings.Contains(failed, `no project "gamma" here`) {
		t.Errorf("an unknown project: %q", failed)
	}

	// a project that appears while the agent works joins
	makeProject(t, filepath.Join(root, "gamma"), "gamma")
	if out, _ := f.call(t, "inbox", map[string]any{}); strings.Join(projectKeys(out), " ") != "alpha beta gamma" {
		t.Errorf("after gamma arrived: %v", projectKeys(out))
	}
}

// wait_for_work looks across every project: it waits when nothing is ready
// anywhere and hands over a story made ready in any of them, with its project.
func TestWaitForWorkAcrossAFolder(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	makeProject(t, filepath.Join(root, "alpha"), "alpha")
	beta := makeProject(t, filepath.Join(root, "beta"), "beta")
	f := heldSetup(t, root)

	quiet, failed := f.call(t, "wait_for_work", map[string]any{"timeout_seconds": 1})
	if failed != "" || quiet["timed_out"] != true || quiet["waiting_for"] != "ready" || len(quiet["projects"].([]any)) != 2 {
		t.Fatalf("nothing ready: %v %s", quiet, failed)
	}
	done := f.callHeld(t, "wait_for_work", map[string]any{"timeout_seconds": int(heldWait / time.Second)})
	story := readyStoryIn(t, beta, "Beta work", t0.Add(2*time.Minute))
	select {
	case a := <-done:
		s, _ := a.out["story"].(map[string]any)
		if a.failed != "" || a.out["reason"] != "pull" || a.out["project"] != "beta" || a.out["folder"] != "beta" || s["id"] != story.ID {
			t.Errorf("handed over: %v %s", a.out, a.failed)
		}
	case <-time.After(heldWait + 10*time.Second):
		t.Fatal("wait_for_work never answered")
	}

	// the agent pulls it in that project
	if out, failed := f.call(t, "item_move", map[string]any{"project": "beta", "id": story.ID, "to": "in-progress"}); failed != "" || out["status"] != "in-progress" {
		t.Errorf("pull: %v %s", out, failed)
	}
}

// I-0102: a held wait that read a story file os.WriteFile had truncated and
// not yet filled failed with the file's parse error. readyStoryIn once wrote
// that way while TestWaitForWorkAcrossAFolder held its wait, and a loaded host
// widened the window until a poll fell into it. I-0344: the list of items now
// leaves such a file out, so the wait goes on past it and answers on its
// timeout, across both projects, as it would without that story.
func TestAHeldWaitGoesOnPastATruncatedStory(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	makeProject(t, filepath.Join(root, "alpha"), "alpha")
	beta := makeProject(t, filepath.Join(root, "beta"), "beta")
	s, err := beta.Create(workitem.NewOptions{Type: workitem.Story, Title: "Beta work", Owner: "alex", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	f := heldSetup(t, root)

	// two seconds is a hundred polls, which see the truncation and go on
	done := f.callHeld(t, "wait_for_work", map[string]any{"timeout_seconds": 2})
	if err := os.Truncate(s.Path, 0); err != nil {
		t.Fatal(err)
	}
	select {
	case a := <-done:
		projects, _ := a.out["projects"].([]any)
		if a.failed != "" || a.out["timed_out"] != true || a.out["waiting_for"] != "ready" || len(projects) != 2 {
			t.Errorf("the wait did not go on past the truncated story to its timeout: %v %q", a.out, a.failed)
		}
	case <-time.After(heldWait + 10*time.Second):
		t.Fatal("wait_for_work never answered")
	}
}

// S-0128: across a folder, wait_for_work passes over a held story to the
// first clear one in any project, and says so when only held ones are left.
func TestWaitForWorkAcrossAFolderSkipsHeldStories(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	alpha := makeProject(t, filepath.Join(root, "alpha"), "alpha")
	beta := makeProject(t, filepath.Join(root, "beta"), "beta")
	open := readyStoryIn(t, alpha, "Open", t0, "flai")
	if _, err := alpha.Transition(open, workitem.InProgress, "codex", "", t0); err != nil {
		t.Fatal(err)
	}
	held := readyStoryIn(t, alpha, "Held", t0, "flai/cmd")
	clear := readyStoryIn(t, beta, "Clear", t0, "docs")
	f := folderSetup(t, root)

	out, failed := f.call(t, "wait_for_work", map[string]any{"timeout_seconds": 1})
	if s, _ := out["story"].(map[string]any); failed != "" || out["reason"] != "pull" || out["project"] != "beta" || s["id"] != clear.ID {
		t.Fatalf("the clear story in beta: %v %s", out, failed)
	}
	if _, failed := f.call(t, "item_move", map[string]any{"project": "beta", "id": clear.ID, "to": "in-progress"}); failed != "" {
		t.Fatal(failed)
	}
	quiet, failed := f.call(t, "wait_for_work", map[string]any{"timeout_seconds": 1})
	if failed != "" || quiet["timed_out"] != true || quiet["waiting_for"] != "held" || quiet["reason"] != "" {
		t.Fatalf("only a held story is left: %v %s", quiet, failed)
	}
	for _, p := range quiet["projects"].([]any) {
		pw := p.(map[string]any)
		if pw["project"] != "alpha" {
			continue
		}
		card := pw["ready"].([]any)[0].(map[string]any)
		if h, _ := card["held"].(map[string]any); card["id"] != held.ID || !strings.HasPrefix(h["reason"].(string), "held (overlap): touches flai/cmd, inside flai which "+open.ID) {
			t.Errorf("alpha's ready: %v", pw["ready"])
		}
	}
}

// S-1094: across a folder, wait_for_work passes over a blocked story to the
// first clear one in any project, and waits when only blocked ones are left.
func TestWaitForWorkAcrossAFolderSkipsBlockedStories(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	alpha := makeProject(t, filepath.Join(root, "alpha"), "alpha")
	beta := makeProject(t, filepath.Join(root, "beta"), "beta")
	blocked := readyStoryIn(t, alpha, "Blocked", t0, "flai")
	blockStory(t, alpha, blocked.ID, "waits for a date")
	clear := readyStoryIn(t, beta, "Clear", t0, "docs")
	f := folderSetup(t, root)

	out, failed := f.call(t, "wait_for_work", map[string]any{"timeout_seconds": 1})
	if s, _ := out["story"].(map[string]any); failed != "" || out["reason"] != "pull" || out["project"] != "beta" || s["id"] != clear.ID {
		t.Fatalf("the clear story in beta: %v %s", out, failed)
	}
	blockStory(t, beta, clear.ID, "waits too")
	quiet, failed := f.call(t, "wait_for_work", map[string]any{"timeout_seconds": 1})
	if failed != "" || quiet["timed_out"] != true || quiet["waiting_for"] != WaitingForHeld || quiet["reason"] != "" {
		t.Fatalf("only blocked stories are left: %v %s", quiet, failed)
	}
}

// I-0059: across a folder too, wait_for_work and wait_for_events hold for
// the timeout asked, up to 30 minutes, and for their defaults when none is.
func TestWaitsAcrossAFolderHoldUpToTheLongestWait(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	makeProject(t, filepath.Join(root, "alpha"), "alpha")
	d := newDeadlines()
	f := folderSetupWith(t, root, func(o *Options) { o.MaxWait, o.After = 0, d.after })
	if _, failed := f.call(t, "inbox", map[string]any{}); failed != "" {
		t.Fatal(failed)
	}
	for tool, def := range map[string]time.Duration{"wait_for_work": 5 * time.Minute, "wait_for_events": time.Minute} {
		t.Run(tool, func(t *testing.T) {
			checkHolds(t, d, func(args map[string]any) map[string]any {
				out, failed := f.call(t, tool, args)
				if failed != "" {
					t.Errorf("%s: %s", tool, failed)
				}
				return out
			}, def)
		})
	}
}

// wait_for_events names the project each event happened in.
func TestWaitForEventsAcrossAFolder(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	makeProject(t, filepath.Join(root, "alpha"), "alpha")
	beta := makeProject(t, filepath.Join(root, "beta"), "beta")
	f := heldSetup(t, root)
	if _, failed := f.call(t, "inbox", map[string]any{}); failed != "" {
		t.Fatal(failed)
	}
	// the story is written before the wait, so that the wait wakes on its
	// move, not on its creation, which is no event
	story := backlogStoryIn(t, beta, "Beta work", t0.Add(2*time.Minute))
	done := f.callHeld(t, "wait_for_events", map[string]any{"timeout_seconds": int(heldWait / time.Second)})
	if _, err := beta.Transition(story, workitem.Ready, "alex", "", t0.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	select {
	case a := <-done:
		out := a.out
		events, _ := out["events"].([]any)
		if a.failed != "" || out["timed_out"] == true || len(events) == 0 {
			t.Fatalf("wait: %v %s", out, a.failed)
		}
		for _, e := range events {
			if e.(map[string]any)["project"] != "beta" {
				t.Errorf("event from elsewhere: %v", e)
			}
		}
		changed := out["changed"].([]any)
		if len(changed) == 0 || !strings.HasPrefix(changed[0].(string), "beta/") {
			t.Errorf("changed paths are relative to the folder: %v", changed)
		}
	case <-time.After(heldWait + 10*time.Second):
		t.Fatal("wait_for_events never answered")
	}
}

// I-0345: across a folder, one project whose task file holds only
// PLACEHOLDER, as an agent's Write left one, fails neither the catch-up
// before the hold nor the one on its wake: the wait reports the other
// project's change rather than fail the whole folder with "no front matter".
func TestWaitForEventsAcrossAFolderAnswersWhileATaskFileHoldsOnlyAPlaceholder(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	alpha := makeProject(t, filepath.Join(root, "alpha"), "alpha")
	beta := makeProject(t, filepath.Join(root, "beta"), "beta")
	parent := backlogStoryIn(t, alpha, "Alpha work", t0)
	task, err := alpha.Create(workitem.NewOptions{Type: workitem.Task, Title: "Alpha task", Parent: parent.ID, Owner: "alex", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	f := heldSetup(t, root)
	if _, failed := f.call(t, "inbox", map[string]any{}); failed != "" {
		t.Fatal(failed)
	}
	story := backlogStoryIn(t, beta, "Beta work", t0.Add(2*time.Minute))
	halfWrite(t, task.Path)
	done := f.callHeld(t, "wait_for_events", map[string]any{"timeout_seconds": int(heldWait / time.Second)})
	if _, err := beta.Transition(story, workitem.Ready, "alex", "", t0.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	select {
	case a := <-done:
		out := a.out
		events, _ := out["events"].([]any)
		if a.failed != "" || out["timed_out"] == true || len(events) == 0 {
			t.Fatalf("wait: %v %s", out, a.failed)
		}
		moved := false
		for _, e := range events {
			e := e.(map[string]any)
			if e["project"] != "beta" {
				t.Errorf("event from elsewhere: %v", e)
			}
			moved = moved || e["id"] == story.ID && e["kind"] == workitem.Moved && e["to"] == workitem.Ready
		}
		if !moved {
			t.Errorf("beta's story moved to ready: %v", events)
		}
	case <-time.After(heldWait + 10*time.Second):
		t.Fatal("wait_for_events never answered")
	}
	if data, err := os.ReadFile(task.Path); err != nil || string(data) != "PLACEHOLDER" {
		t.Errorf("the placeholder stayed throughout: %q %v", data, err)
	}
}

// ADR-0211: across a folder, each kind flai serve, flai accept, and the
// threads add is read back through wait_for_events and through the inbox of
// the project it happened in, with its fields, and in no other project: an
// agent event of each to among them (S-0532).
func TestTheNewEventKindsReachWaitForEventsAndInboxAcrossAFolder(t *testing.T) {
	t.Parallel()
	for _, c := range eventKindCases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			makeProject(t, filepath.Join(root, "alpha"), "alpha")
			beta := makeProject(t, filepath.Join(root, "beta"), "beta")
			story := backlogStoryIn(t, beta, "Beta work", t0)
			clock := t0.Add(time.Minute)
			f := folderSetupWith(t, root, func(o *Options) { o.Now, o.Role = func() time.Time { return clock }, c.role })
			if _, failed := f.call(t, "inbox", map[string]any{}); failed != "" {
				t.Fatal(failed)
			}
			for _, tool := range []string{"wait_for_events", "inbox"} {
				clock = clock.Add(time.Minute)
				id := c.write(t, beta, story.ID, clock)
				out, failed := f.call(t, tool, map[string]any{})
				if failed != "" {
					t.Fatal(failed)
				}
				events := eventsOf(tool, out)
				if tool == "inbox" {
					events = nil
					for _, p := range out["projects"].([]any) {
						events = append(events, eventsOf(tool, p.(map[string]any))...)
					}
				}
				e, wrong := ofKind(events, c.kind)
				switch {
				case wrong != "":
				case e["project"] != "beta":
					wrong = "the event is beta's"
				case e["id"] != id:
					wrong = "the event is on " + id
				default:
					wrong = c.wrong(e, id, story.ID)
				}
				if wrong != "" {
					t.Errorf("%s: %s: %v", tool, wrong, out)
				}
			}
		})
	}
}

// An empty folder is served too: nothing to show, and it says why.
func TestAnEmptyFolderIsServed(t *testing.T) {
	t.Parallel()
	f := folderSetup(t, t.TempDir())
	out, failed := f.call(t, "inbox", map[string]any{})
	if failed != "" || len(out["projects"].([]any)) != 0 {
		t.Errorf("inbox: %v %s", out, failed)
	}
	if _, failed := f.call(t, "item_get", map[string]any{"id": "S-1"}); !strings.Contains(failed, "there is no system-flow project in") {
		t.Errorf("item_get: %q", failed)
	}
	if out, failed := f.call(t, "wait_for_work", map[string]any{"timeout_seconds": 1}); failed != "" || out["waiting_for"] != "ready" {
		t.Errorf("wait_for_work: %v %s", out, failed)
	}
}

// With one project, naming another is a mistake worth saying.
func TestASingleProjectServerRefusesAnotherProject(t *testing.T) {
	t.Parallel()
	f := setup(t)
	if _, failed := f.call(t, "item_get", map[string]any{"id": f.story.ID, "project": "elsewhere"}); !strings.Contains(failed, "serves only t") {
		t.Errorf("another project: %q", failed)
	}
	if out, failed := f.call(t, "item_get", map[string]any{"id": f.story.ID, "project": "t"}); failed != "" || out["id"] != f.story.ID {
		t.Errorf("its own key: %v %s", out, failed)
	}
}

// S-0534: in the folder form, inbox carries the host's budget state once, at
// the top, for every project here, while it is set, and leaves it out once
// it clears; no project's own inbox repeats it, and the instructions tell an
// agent to hold rather than retry.
func TestAFolderInboxCarriesTheHostsBudgetOnce(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	makeProject(t, filepath.Join(root, "alpha"), "alpha")
	makeProject(t, filepath.Join(root, "beta"), "beta")
	state := anthropicOut
	f := folderSetupWith(t, root, func(o *Options) { o.Budgets = budgetState(&state) })
	out, failed := f.call(t, "inbox", map[string]any{})
	if failed != "" {
		t.Fatal(failed)
	}
	if wrong := budgetWrong(out["budget"]); wrong != "" {
		t.Errorf("budget, %s: %v", wrong, out["budget"])
	}
	projects := out["projects"].([]any)
	if len(projects) != 2 {
		t.Fatalf("projects: %v", projectKeys(out))
	}
	for _, p := range projects {
		if b, ok := p.(map[string]any)["budget"]; ok {
			t.Errorf("a project's inbox repeats the host's budget: %v", b)
		}
	}
	state = nil
	if out, failed = f.call(t, "inbox", map[string]any{}); failed != "" {
		t.Fatal(failed)
	}
	if _, ok := out["budget"]; ok {
		t.Errorf("a cleared state leaves budget out: %v", out["budget"])
	}
	if in := f.cs.InitializeResult().Instructions; !strings.Contains(in, budgetInstructions) {
		t.Errorf("the folder's instructions name budget and say to hold rather than retry: %s", in)
	}
}
