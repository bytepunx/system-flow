package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/conventions"
	"github.com/bytepunx/system-flow/flai/internal/forge"
	"github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/itemedit"
	"github.com/bytepunx/system-flow/flai/internal/kluster"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/messages"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

var t0 = time.Date(2026, 9, 18, 17, 0, 0, 0, time.UTC)

// sessionEnv are the variables flai serve sets in an agent's session, which
// flai mcp reads with SessionFromEnv and gives the server through Options.
var sessionEnv = []string{"FLAI_STORY", "FLAI_ROLE", "FLAI_SESSION", harness.ReasonsEnv, guard.StartedByEnv}

// TestMain clears sessionEnv, so that no test inherits the session of the
// agent that runs the tests: a test gives its server a session through
// Options (I-0234). It isolates git and gives it an identity once for the
// package, as gittest.Identity does for one test, so that the tests that run
// real git need not set the environment themselves and can run in parallel
// (S-0548). It sets GIT_CEILING_DIRECTORIES to the temporary folder, so that
// git in a test's project with no git of its own does not find the
// repository that holds the folder: S-0777's agent ran the tests with TMPDIR
// in its worktree, and story_start in such a project made story branches in
// this repository (I-0371).
func TestMain(m *testing.M) {
	for _, v := range sessionEnv {
		if err := os.Unsetenv(v); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	gitDir, err := isolateGit()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.Setenv("GIT_CEILING_DIRECTORIES", gitCeiling(os.TempDir())); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	code := m.Run()
	_ = os.RemoveAll(gitDir)
	os.Exit(code)
}

// gitCeiling is GIT_CEILING_DIRECTORIES for a root git must not search up
// into: the root with its symbolic links resolved, or as it is when they
// cannot be.
func gitCeiling(root string) string {
	if resolved, err := filepath.EvalSymlinks(root); err == nil {
		return resolved
	}
	return filepath.Clean(root)
}

// gitIdentity is the name and the email the package's tests author and
// commit with.
const gitIdentity, gitEmail = "t", "t@t"

// isolateGit makes git, for the whole package, read no system configuration,
// read an empty file of its own as its global configuration, and author and
// commit as gitIdentity, as gittest.Identity does for one test. It returns
// the folder that holds the file.
func isolateGit() (string, error) {
	dir, err := os.MkdirTemp("", "mcpserver-git-")
	if err != nil {
		return "", err
	}
	global := filepath.Join(dir, "gitconfig")
	if err := os.WriteFile(global, nil, 0o600); err != nil {
		return dir, err
	}
	for k, v := range map[string]string{"GIT_CONFIG_GLOBAL": global, "GIT_CONFIG_NOSYSTEM": "1", "GIT_AUTHOR_NAME": gitIdentity, "GIT_AUTHOR_EMAIL": gitEmail, "GIT_COMMITTER_NAME": gitIdentity, "GIT_COMMITTER_EMAIL": gitEmail} {
		if err := os.Setenv(k, v); err != nil {
			return dir, err
		}
	}
	return dir, os.Unsetenv("EMAIL")
}

type fixture struct {
	repo  *workitem.Repo
	cs    *mcp.ClientSession
	story *workitem.Item
	task  *workitem.Item
	clock *time.Time // what the server reads as now; tests move it
	waits *heldWaits // the waits callHeld made, told by their heartbeats; nil where the client hears none
	// with changed the server's options when setupWith made it; as makes
	// another server with them
	with []func(*Options)
}

func setup(t *testing.T) *fixture {
	t.Helper()
	return setupWith(t, nil)
}

// setupWith is setup with the server's options changed by with.
func setupWith(t *testing.T, with func(*Options)) *fixture {
	t.Helper()
	root := t.TempDir()
	_ = os.WriteFile(filepath.Join(root, "system-flow.yaml"), []byte("version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"), 0o644)
	for _, d := range []string{"design/system", "docs/users", "wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents", "wip/archive"} {
		_ = os.MkdirAll(filepath.Join(root, d), 0o755)
	}
	_ = os.WriteFile(filepath.Join(root, "design/system/plan.md"), []byte("---\ntitle: Plan\n---\n\n# Plan\n\n## Shape\ntext\n"), 0o644)
	_ = os.WriteFile(filepath.Join(root, "secret.md"), []byte("not served\n"), 0o644)
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	epic, _ := repo.Create(workitem.NewOptions{Type: workitem.Epic, Title: "Epic", Owner: "alex", Now: t0})
	story, _ := repo.Create(workitem.NewOptions{Type: workitem.Story, Title: "Story", Parent: epic.ID, Owner: "alex", Touches: []string{"flai/internal/mcpserver"}, Now: t0})
	task, _ := repo.Create(workitem.NewOptions{Type: workitem.Task, Title: "Task", Parent: story.ID, Owner: "alex", Now: t0})
	sp := story.Path
	data, _ := os.ReadFile(sp)
	_ = os.WriteFile(sp, []byte(strings.Replace(string(data), "## Acceptance criteria\n", "## Acceptance criteria\n- [x] works\n", 1)), 0o644)
	story, _ = repo.Get(story.ID)
	for _, st := range []string{workitem.Ready, workitem.InProgress} {
		if _, err := repo.Transition(story, st, "alex", "", t0); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := repo.OpenStream(story, workitem.StreamOptions{Agent: "claude", Now: t0}); err != nil {
		t.Fatal(err)
	}

	clock := t0.Add(time.Minute)
	f := &fixture{repo: repo, story: story, task: task, clock: &clock}
	if with != nil {
		f.with = []func(*Options){with}
	}
	f.serve(t)
	return f
}

// serve makes f's server, on f's project at f's clock, with the options
// f.with changes, and connects f's client to it.
func (f *fixture) serve(t *testing.T) {
	t.Helper()
	clock := f.clock
	// a held wait's first heartbeat comes once it has fingerprinted the
	// project, which is how callHeld knows it is holding
	opt := Options{Repo: f.repo, Agent: "claude", Version: "test", Now: func() time.Time { return *clock }, Poll: 20 * time.Millisecond, MaxWait: 3 * time.Second, Heartbeat: 10 * time.Millisecond}
	for _, with := range f.with {
		with(&opt)
	}
	srv := New(opt)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	ct, st := mcp.NewInMemoryTransports()
	if _, err := srv.Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	waits := newHeldWaits()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test-agent", Version: "0"}, &mcp.ClientOptions{ProgressNotificationHandler: waits.heard}).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	f.cs, f.waits = cs, waits
}

// as is f with a server of its own on f's project and clock, made with f's
// options changed by with too, as an agent in another session would see the
// project: a test gives a session's story or role this way, as flai mcp
// passes them in Options (I-0234).
func (f *fixture) as(t *testing.T, with ...func(*Options)) *fixture {
	t.Helper()
	g := *f
	g.with = append(append([]func(*Options){}, f.with...), with...)
	g.serve(t)
	return &g
}

// asStory gives the server the session of story's agent, as flai serve
// starts it with FLAI_STORY (S-0272).
func asStory(story string) func(*Options) {
	return func(o *Options) { o.Story = story }
}

// asRole gives the server the session of a strategic agent in role, as
// flai serve starts it with FLAI_ROLE (S-0219).
func asRole(role string) func(*Options) {
	return func(o *Options) { o.Role = role }
}

// heldWait is how long a test holds a wait it changes the project under:
// long enough that a loaded host's polls see the change (I-0246, I-0247),
// and spent only on a run that fails, since the wait answers as soon as it
// sees it.
const heldWait = 30 * time.Second

// heldSeconds is heldWait as a wait's timeout_seconds.
const heldSeconds = int(heldWait / time.Second)

// holdLong lets the server hold a wait up to heldWait, for a test that
// changes the project under a held wait.
func holdLong(o *Options) { o.MaxWait = heldWait }

// heldWaits has a channel per progress token callHeld gave a call, closed on
// the first progress notification of that call.
type heldWaits struct {
	mu   sync.Mutex
	held map[any]chan struct{}
}

func newHeldWaits() *heldWaits { return &heldWaits{held: map[any]chan struct{}{}} }

// heard is the client's progress handler: a call's first heartbeat says its
// wait holds.
func (h *heldWaits) heard(_ context.Context, req *mcp.ProgressNotificationClientRequest) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if ch, ok := h.held[req.Params.ProgressToken]; ok {
		close(ch)
		delete(h.held, req.Params.ProgressToken)
	}
}

// callHeld makes a wait on cs in a goroutine and returns once the wait is
// holding, so that a test changes the project only after the wait has
// fingerprinted it: a change made before then is read by the wait's
// catch-up or its first look, or lost between them (I-0186, I-0246,
// I-0247). The answer comes on the channel; a wait that answers before it
// holds fails the test.
func (h *heldWaits) callHeld(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) <-chan toolAnswer {
	t.Helper()
	token := name + "-" + t.Name()
	holding := make(chan struct{})
	h.mu.Lock()
	h.held[token] = holding
	h.mu.Unlock()
	params := &mcp.CallToolParams{Name: name, Arguments: args}
	params.SetProgressToken(token)
	done := make(chan toolAnswer, 1)
	go func() {
		res, err := cs.CallTool(context.Background(), params)
		done <- answerOf(name, res, err)
	}()
	select {
	case <-holding:
		return done
	case a := <-done:
		t.Fatalf("%s answered before it held: %v %s", name, a.out, a.failed)
	case <-time.After(heldWait):
		t.Fatalf("%s never held", name)
	}
	return nil
}

// callHeld is heldWaits.callHeld on the fixture's client.
func (f *fixture) callHeld(t *testing.T, name string, args map[string]any) <-chan toolAnswer {
	t.Helper()
	if f.waits == nil {
		t.Fatal("this fixture's client hears no heartbeats: make it with setupWith")
	}
	return f.waits.callHeld(t, f.cs, name, args)
}

// heldWork is held for a wait_for_work of timeout seconds made with
// callHeld: it returns once the wait holds.
func (f *fixture) heldWork(t *testing.T, timeout int) <-chan map[string]any {
	t.Helper()
	held := f.callHeld(t, "wait_for_work", map[string]any{"timeout_seconds": timeout})
	done := make(chan map[string]any, 1)
	go func() {
		a := <-held
		if a.failed != "" {
			t.Errorf("wait_for_work: %s", a.failed)
		}
		done <- a.out
	}()
	return done
}

// call invokes a tool and decodes its structured result; failed is the
// tool-level error text, which is how rule refusals reach an agent.
func (f *fixture) call(t *testing.T, name string, args any) (out map[string]any, failed string) {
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

func TestToolsAreAdvertised(t *testing.T) {
	t.Parallel()
	f := setup(t)
	res, err := f.cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range res.Tools {
		names = append(names, tool.Name)
		if tool.Description == "" || tool.InputSchema == nil {
			t.Errorf("%s needs a description and an input schema", tool.Name)
		}
	}
	sort.Strings(names)
	want := "accept activity_log adr_new agent_restart agent_start analyze board criteria_tick curate doc_get doc_search inbox issue_bump issue_close issue_new issue_story item_edit item_get item_move item_new kluster_checks kluster_deploy kluster_teardown message_escalate message_get message_reply message_send message_share order_by_policy permission_prompt plan prime promote_candidates queue_add release_evaluate release_publish resolve role_run shared_paths shared_paths_edit story_start stream_state subproject_edit subprojects task_done test thread_decide thread_get thread_open thread_reply thread_resolve verify versions wait_for_events wait_for_work who_touches"
	if strings.Join(names, " ") != want {
		t.Errorf("tools: %v", names)
	}
	in := f.cs.InitializeResult().Instructions
	for _, want := range []string{"When you start a story with story_start, its answer holds the story's prime pack", "when you take up a story of yours again, call prime with it", "A brief is not the document", "doc_get and its heading before relying on it or changing what it describes", "doc_search"} {
		if !strings.Contains(in, want) {
			t.Errorf("the instructions do not say to prime with the pack and fetch what it briefs (%q): %s", want, in)
		}
	}
}

func TestInboxReplyAndMirror(t *testing.T) {
	t.Parallel()
	f := setup(t)
	// the thread is on the agent's own story, so it awaits the agent (ADR-0181)
	f = f.as(t, asStory(f.story.ID))
	th, err := threads.New(f.repo, threads.NewOptions{Title: "Which library?", On: f.task.ID, Author: "alex", Text: "SDK or hand-rolled?", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	out, _ := f.call(t, "inbox", map[string]any{})
	if out["agent"] != "claude" || out["awaiting_you"].(float64) != 1 {
		t.Fatalf("inbox: %v", out)
	}
	first := out["threads"].([]any)[0].(map[string]any)
	if first["id"] != th.ID || first["awaiting"] != "you" || first["story"] != f.story.ID || first["last_entry"] != "SDK or hand-rolled?" {
		t.Errorf("thread summary: %v", first)
	}
	if out, _ := f.call(t, "inbox", map[string]any{"story": "S-99"}); len(out["threads"].([]any)) != 0 {
		t.Errorf("story filter: %v", out)
	}

	reply, _ := f.call(t, "thread_reply", map[string]any{"id": "th-1", "text": "The official Go SDK."})
	if reply["status"] != "answered" || reply["awaiting"] != "operator" || len(reply["entry_list"].([]any)) != 2 {
		t.Errorf("reply: %v", reply)
	}
	back, _ := threads.Get(f.repo, th.ID)
	if e := back.Entries(); e[1].Author != "claude" || e[1].At != "2026-09-18T17:01:00Z" {
		t.Errorf("the reply is written as the agent through the threads package: %+v", e)
	}
	narrative, _ := os.ReadFile(f.repo.NarrativePath(f.story.ID))
	if !strings.Contains(string(narrative), th.ID+" (answered") {
		t.Errorf("narrative mirror not refreshed:\n%s", narrative)
	}
	if out, _ := f.call(t, "inbox", map[string]any{}); out["awaiting_you"].(float64) != 0 || len(out["threads"].([]any)) != 0 {
		t.Errorf("answered threads leave the default inbox: %v", out)
	}
	if out, _ := f.call(t, "inbox", map[string]any{"all": true}); len(out["threads"].([]any)) != 1 {
		t.Errorf("all=true keeps them: %v", out)
	}
	opened, _ := f.call(t, "thread_open", map[string]any{"on": "design/system/plan.md", "heading": "Shape", "title": "Is the shape final?", "text": "Asking before I build on it."})
	if opened["id"] != "TH-0002" || opened["last_by"] != "claude" {
		t.Errorf("open: %v", opened)
	}
	if _, failed := f.call(t, "thread_open", map[string]any{"on": "design/system/plan.md", "heading": "Nope", "title": "x", "text": "y"}); !strings.Contains(failed, "heading") {
		t.Errorf("a bad anchor should be refused with the reason: %q", failed)
	}
	resolved, _ := f.call(t, "thread_resolve", map[string]any{"id": th.ID, "reason": "decided"})
	if resolved["status"] != "resolved" {
		t.Errorf("resolve: %v", resolved)
	}
}

func TestItemsAndRules(t *testing.T) {
	t.Parallel()
	f := setup(t)
	got, _ := f.call(t, "item_get", map[string]any{"id": "s-1"})
	if got["id"] != f.story.ID || got["status"] != "in-progress" || len(got["children"].([]any)) != 1 || !strings.Contains(got["body"].(string), "## Goal") {
		t.Errorf("item_get: %v", got)
	}
	for _, to := range []string{"ready", "in-progress"} {
		if out, failed := f.call(t, "item_move", map[string]any{"id": f.task.ID, "to": to}); failed != "" || out["status"] != to {
			t.Fatalf("move task to %s: %v %s", to, out, failed)
		}
	}
	task, _ := f.repo.Get(f.task.ID)
	if n := len(task.Transitions); task.Transitions[n-1].By != "claude" {
		t.Errorf("transitions are recorded as the agent: %+v", task.Transitions)
	}
	if _, failed := f.call(t, "item_move", map[string]any{"id": f.task.ID, "to": "backlog"}); !strings.Contains(failed, "cannot go") {
		t.Errorf("the workflow rule should reach the agent verbatim: %q", failed)
	}
	if _, failed := f.call(t, "item_move", map[string]any{"id": f.story.ID, "to": "done"}); !strings.Contains(failed, "only the operator") {
		t.Errorf("agents must not accept stories: %q", failed)
	}
	story, _ := f.repo.Get(f.story.ID)
	if story.Status != "in-progress" {
		t.Errorf("the refused move must change nothing: %s", story.Status)
	}
	who, _ := f.call(t, "who_touches", map[string]any{"path": "flai/internal/mcpserver/server.go"})
	if items := who["items"].([]any); len(items) != 1 || items[0].(map[string]any)["id"] != f.story.ID {
		t.Errorf("who_touches: %v", who)
	}
	if who, _ := f.call(t, "who_touches", map[string]any{"path": "docs"}); len(who["items"].([]any)) != 0 {
		t.Errorf("nobody touches docs: %v", who)
	}
}

// S-0394 criterion 2: item_get carries a story's pull request as flai serve
// last read it, from the kept state and without its events; a story without
// one, and a task, carry none; a kept state that cannot be read is said in
// pull_request_error, and the item is still served.
func TestItemGetCarriesTheKeptPullRequest(t *testing.T) {
	t.Parallel()
	f := setup(t)
	for _, id := range []string{f.story.ID, f.task.ID} {
		got, failed := f.call(t, "item_get", map[string]any{"id": id})
		if _, has := got["pull_request"]; failed != "" || has || got["pull_request_error"] != nil {
			t.Errorf("item_get %s before any read: %v %s", id, got, failed)
		}
	}
	kept := forge.Status{
		Story: f.story.ID, PullRequest: 7, URL: "https://github.com/o/r/pull/7", HeadSHA: "abc123", ReadAt: "2026-10-17T16:00:00Z",
		Checks:  []forge.CheckStatus{{Name: "build", State: forge.CheckFailed, URL: "https://github.com/o/r/runs/1", Since: "2026-10-17T15:58:00Z"}},
		Reviews: []forge.ReviewStatus{{Author: "alice", State: forge.ReviewChangesRequested, URL: "https://github.com/o/r/pull/7#pullrequestreview-1"}},
		Events:  []forge.StatusEvent{{At: "2026-10-17T15:58:00Z", Kind: forge.EventCheck, Name: "build", To: "failed", Commit: "abc123"}},
	}
	if err := forge.WriteStatus(f.repo.CacheDir(), kept); err != nil {
		t.Fatal(err)
	}
	res, err := f.cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "item_get", Arguments: map[string]any{"id": f.story.ID}})
	if err != nil || res.IsError {
		t.Fatalf("item_get: %v %+v", err, res)
	}
	data, _ := json.Marshal(res.StructuredContent)
	var got struct {
		PullRequest *forge.Status `json:"pull_request"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	kept.Events = nil
	if !reflect.DeepEqual(got.PullRequest, &kept) {
		t.Errorf("pull_request = %+v\nwant %+v", got.PullRequest, kept)
	}
	if strings.Contains(string(data), `"events"`) {
		t.Errorf("pull_request carries its events: %s", data)
	}
	if got, _ := f.call(t, "item_get", map[string]any{"id": f.task.ID}); got["pull_request"] != nil {
		t.Errorf("a task carries a pull request: %v", got)
	}

	if err := os.WriteFile(forge.StatusPath(f.repo.CacheDir(), f.story.ID), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	broken, failed := f.call(t, "item_get", map[string]any{"id": f.story.ID})
	why, _ := broken["pull_request_error"].(string)
	if failed != "" || broken["id"] != f.story.ID || broken["pull_request"] != nil || !strings.Contains(why, "delete it, and flai serve reads the pull request afresh") {
		t.Errorf("item_get with a corrupt kept state: %v %s", broken, failed)
	}
}

// showEvFrontMatter is the waiver and the evidence showEvStory writes.
const showEvFrontMatter = "waivers:\n  - criterion: seen by hand\n    reason: only the host shows it\n    by: alex\n    at: 2026-12-28T20:00:00Z\n" +
	"evidence:\n  - criterion: works\n    commit: 0123456789abcdef0123456789abcdef01234567\n    files: [flai/internal/mcpserver/server.go, flai/cmd/items.go]\n    test: TestItemGet\n    by: claude\n    at: 2026-12-28T20:01:00Z\n"

// showEvStory gives f's story a criterion the operator ticked and one it
// waived beside its ticked one, and the evidence of that one.
func showEvStory(t *testing.T, f *fixture) {
	t.Helper()
	data, err := os.ReadFile(f.story.Path)
	if err != nil {
		t.Fatal(err)
	}
	s := strings.Replace(string(data), "- [x] works\n", "- [x] works\n- [x] ticked by the operator\n- [ ] seen by hand\n", 1)
	s = strings.Replace(s, "\ntags:", "\n"+showEvFrontMatter+"tags:", 1)
	if !strings.Contains(s, "evidence:\n") || !strings.Contains(s, "- [ ] seen by hand\n") {
		t.Fatalf("the fixture's story is not as expected:\n%s", s)
	}
	if err := os.WriteFile(f.story.Path, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

// S-1064 criterion 1: item_get gives a story's waivers and the evidence of
// each ticked criterion that has it; a criterion the operator ticked has
// none, and a story with neither answers without the two fields.
func TestItemGetGivesWaiversAndEvidence(t *testing.T) {
	t.Parallel()
	f := setup(t)
	if got, failed := f.call(t, "item_get", map[string]any{"id": f.story.ID}); failed != "" || got["waivers"] != nil || got["evidence"] != nil {
		t.Errorf("a story with neither: %v %s", got, failed)
	}
	showEvStory(t, f)
	res, err := f.cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "item_get", Arguments: map[string]any{"id": f.story.ID}})
	if err != nil || res.IsError {
		t.Fatalf("item_get: %v %+v", err, res)
	}
	data, _ := json.Marshal(res.StructuredContent)
	var got struct {
		Waivers  []workitem.Waiver   `json:"waivers"`
		Evidence []workitem.Evidence `json:"evidence"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	wantEv := []workitem.Evidence{{Criterion: "works", Commit: "0123456789abcdef0123456789abcdef01234567", Files: []string{"flai/internal/mcpserver/server.go", "flai/cmd/items.go"}, Test: "TestItemGet", By: "claude", At: "2026-12-28T20:01:00Z"}}
	if !reflect.DeepEqual(got.Evidence, wantEv) {
		t.Errorf("evidence = %+v\nwant %+v", got.Evidence, wantEv)
	}
	if len(got.Waivers) != 1 || got.Waivers[0].Criterion != "seen by hand" || got.Waivers[0].Reason != "only the host shows it" || got.Waivers[0].By != "alex" {
		t.Errorf("waivers = %+v", got.Waivers)
	}
	if got, _ := f.call(t, "item_get", map[string]any{"id": f.task.ID}); got["waivers"] != nil || got["evidence"] != nil {
		t.Errorf("a task carries waivers or evidence: %v", got)
	}
}

// S-1074, I-0565: item_get gives every waiver of a story that holds, whole,
// a criterion ticked since included, and leaves out one whose criterion was
// reworded; its description names waivers and says what they spare the agent.
func TestItemGetGivesEachWaiverThatHolds(t *testing.T) {
	t.Parallel()
	f := setup(t)
	data, err := os.ReadFile(f.story.Path)
	if err != nil {
		t.Fatal(err)
	}
	at := "2026-12-28T20:00:00Z"
	want := []workitem.Waiver{
		{Criterion: "works", Reason: "seen in review", By: "alex", At: at},
		{Criterion: "seen by hand", Reason: "only the host shows it", By: "delegate", At: at, Thread: "TH-0001"},
	}
	block := "waivers:\n"
	for _, w := range append(slices.Clone(want), workitem.Waiver{Criterion: "as it was worded", Reason: "r", By: "alex", At: at}) {
		block += "  - criterion: " + w.Criterion + "\n    reason: " + w.Reason + "\n    by: " + w.By + "\n    at: " + w.At + "\n"
		if w.Thread != "" {
			block += "    thread: " + w.Thread + "\n"
		}
	}
	s := strings.Replace(string(data), "- [x] works\n", "- [x] works\n- [ ] seen by hand\n- [ ] as it is worded now\n", 1)
	s = strings.Replace(s, "\ntags:", "\n"+block+"tags:", 1)
	if !strings.Contains(s, "- [ ] seen by hand\n") || !strings.Contains(s, block) {
		t.Fatalf("the fixture's story is not as expected:\n%s", s)
	}
	if err := os.WriteFile(f.story.Path, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := f.cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "item_get", Arguments: map[string]any{"id": f.story.ID}})
	if err != nil || res.IsError {
		t.Fatalf("item_get: %v %+v", err, res)
	}
	out, _ := json.Marshal(res.StructuredContent)
	var got struct {
		Waivers []workitem.Waiver `json:"waivers"`
	}
	if err := json.Unmarshal(out, &got); err != nil || !reflect.DeepEqual(got.Waivers, want) {
		t.Errorf("waivers = %+v, %v\nwant %+v", got.Waivers, err, want)
	}
	tools, err := f.cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(tools.Tools, func(tool *mcp.Tool) bool { return tool.Name == "item_get" })
	if i < 0 || !strings.Contains(tools.Tools[i].Description, "A story carries waivers") || !strings.Contains(tools.Tools[i].Description, "needs no tick from the story's agent") {
		t.Errorf("item_get's description does not say what waivers are (tool %d)", i)
	}
}

// S-0662 criterion 3, ADR-0292 §3, §6: item_get carries what a story's
// kluster namespace shows at its branch's head, read live: its last deploy
// and checks run, each with its commit and outcome, and whether they passed
// there; a task carries none, and neither does a story while the kluster
// host action is off; evidence that cannot be read is said in kluster_error,
// and the item is still served.
func TestItemGetCarriesTheKlusterEvidence(t *testing.T) {
	t.Parallel()
	ended := time.Date(2026, 11, 13, 14, 0, 0, 0, time.UTC)
	record := kluster.Record{
		Commit: moveKlusterC2, Outcome: kluster.OutcomePassed, AskedBy: "agent-S-0001", EndedAt: ended,
		ChecksCommit: moveKlusterC2, ChecksOutcome: kluster.OutcomePassed, ChecksLog: "checks.log",
	}
	for _, on := range []bool{true, false} {
		t.Run(fmt.Sprintf("the action on %v", on), func(t *testing.T) {
			t.Parallel()
			git := &moveKlusterGit{head: moveKlusterC2}
			f := setupWith(t, func(o *Options) { o.Runner, o.HostAction = git, moveKlusterActions(on) })
			git.story = f.story.ID
			f.repo.Manifest.Kluster = &manifest.Kluster{Deploy: []string{"scripts/kluster-deploy.sh"}}
			moveKlusterRecord(t, projectRoot(f.repo), f.story.ID, record)
			if got, failed := f.call(t, "item_get", map[string]any{"id": f.task.ID}); failed != "" || got["kluster"] != nil || got["kluster_error"] != nil {
				t.Errorf("a task carries kluster evidence: %v %s", got, failed)
			}
			got := itemGetKluster(t, f, f.story.ID)
			if !on {
				if got.Kluster != nil || got.KlusterError != "" {
					t.Errorf("with the action off item_get carries kluster evidence: %+v %q", got.Kluster, got.KlusterError)
				}
				return
			}
			e := got.Kluster
			switch {
			case got.KlusterError != "":
				t.Fatalf("kluster_error: %s", got.KlusterError)
			case e == nil:
				t.Fatal("deployed and checked at the head, item_get carries no kluster evidence")
			case !e.Applies || !e.Passed || e.Head != moveKlusterC2 || e.Commands == nil:
				t.Errorf("kluster = %+v", e)
			case e.Deploy == nil || e.Deploy.Commit != moveKlusterC2 || e.Deploy.Outcome != kluster.OutcomePassed || e.Deploy.AskedBy != "agent-S-0001" || !e.Deploy.EndedAt.Equal(ended) || !e.Deploy.PassedAtHead:
				t.Errorf("kluster.deploy = %+v", e.Deploy)
			case e.Checks == nil || e.Checks.Commit != moveKlusterC2 || e.Checks.Outcome != kluster.OutcomePassed || e.Checks.Log != "checks.log" || !e.Checks.PassedAtHead:
				t.Errorf("kluster.checks = %+v", e.Checks)
			}
		})
	}
	t.Run("a record it cannot read", func(t *testing.T) {
		t.Parallel()
		git := &moveKlusterGit{head: moveKlusterC2}
		f := setupWith(t, func(o *Options) { o.Runner, o.HostAction = git, moveKlusterActions(true) })
		git.story = f.story.ID
		f.repo.Manifest.Kluster = &manifest.Kluster{Deploy: []string{"scripts/kluster-deploy.sh"}}
		ns, err := kluster.StoryNamespace(f.story.ID)
		if err != nil {
			t.Fatal(err)
		}
		path := kluster.RecordPath(projectRoot(f.repo), ns)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
			t.Fatal(err)
		}
		got := itemGetKluster(t, f, f.story.ID)
		if got.ID != f.story.ID || got.Kluster != nil || !strings.Contains(got.KlusterError, "read "+f.story.ID+"'s kluster evidence") {
			t.Errorf("item_get with a corrupt record: %+v %q", got.Kluster, got.KlusterError)
		}
	})
}

// itemGetKluster is item_get of id, with its kluster evidence decoded.
func itemGetKluster(t *testing.T, f *fixture, id string) ItemOut {
	t.Helper()
	res, err := f.cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "item_get", Arguments: map[string]any{"id": id}})
	if err != nil || res.IsError {
		t.Fatalf("item_get %s: %v %+v", id, err, res)
	}
	data, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	var out ItemOut
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestDocumentsAndResources(t *testing.T) {
	t.Parallel()
	f := setup(t)
	doc, _ := f.call(t, "doc_get", map[string]any{"path": "design/system/plan.md"})
	if doc["front_matter"] != "title: Plan\n" && !strings.Contains(doc["front_matter"].(string), "title: Plan") {
		t.Errorf("front matter: %v", doc)
	}
	if !strings.Contains(doc["body"].(string), "## Shape") {
		t.Errorf("body: %v", doc)
	}
	part, failed := f.call(t, "doc_get", map[string]any{"path": "design/system/plan.md", "heading": "shape"})
	if failed != "" || part["heading"] != "Shape" || part["body"] != "## Shape\ntext\n" || part["line"] != float64(7) || !strings.Contains(part["front_matter"].(string), "title: Plan") {
		t.Errorf("doc_get with a heading: %v %s", part, failed)
	}
	if _, failed := f.call(t, "doc_get", map[string]any{"path": "design/system/plan.md", "heading": "Size"}); !strings.Contains(failed, `its headings are: "Plan", "Shape"`) {
		t.Errorf("an unknown heading: %q", failed)
	}
	for _, bad := range []string{"secret.md", "../outside.md", "design/system/plan.txt", "/etc/passwd", "design/../secret.md"} {
		if _, failed := f.call(t, "doc_get", map[string]any{"path": bad}); failed == "" {
			t.Errorf("%s must be refused", bad)
		}
	}
	found, failed := f.call(t, "doc_search", map[string]any{"query": "the shape"})
	hits, _ := found["hits"].([]any)
	if failed != "" || found["query"] != "the shape" || len(hits) != 1 {
		t.Fatalf("doc_search: %v %s", found, failed)
	}
	if h := hits[0].(map[string]any); h["path"] != "design/system/plan.md" || h["heading"] != "Shape" || h["lines"] != "text" || h["title"] != "Plan" {
		t.Errorf("hit: %v", h)
	}
	if _, failed := f.call(t, "doc_search", map[string]any{"query": "the a"}); !strings.Contains(failed, "no words to rank by") {
		t.Errorf("a query of stopwords: %q", failed)
	}
	res, err := f.cs.ReadResource(context.Background(), &mcp.ReadResourceParams{URI: "flai://design/system/plan.md"})
	if err != nil || len(res.Contents) != 1 || !strings.Contains(res.Contents[0].Text, "# Plan") {
		t.Fatalf("resource: %v %v", res, err)
	}
	if _, err := f.cs.ReadResource(context.Background(), &mcp.ReadResourceParams{URI: "flai://design/../secret.md"}); err == nil {
		t.Error("a resource outside the folder must not be served")
	}
}

// The round trip the story exists for: an idle agent holds wait_for_events,
// the designer replies (through the same package the CLI and dashboard use),
// the wait returns within a second, and the inbox shows the thread.
func TestDesignerReplyReachesAWaitingAgent(t *testing.T) {
	t.Parallel()
	f := setupWith(t, holdLong)
	th, err := threads.New(f.repo, threads.NewOptions{Title: "Ready for review?", On: f.story.ID, Author: "claude", Text: "I think it is.", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	if out, _ := f.call(t, "inbox", map[string]any{}); out["awaiting_you"].(float64) != 0 {
		t.Fatalf("my own thread awaits the designer, not me: %v", out)
	}
	done := f.callHeld(t, "wait_for_events", map[string]any{"timeout_seconds": heldSeconds})
	start := time.Now()
	if _, err := threads.Reply(f.repo, th.ID, "alex", "Not yet: add the docs.", t0.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	select {
	case w := <-done:
		elapsed := time.Since(start)
		changed, _ := w.out["changed"].([]any)
		if w.failed != "" || w.out["timed_out"] == true || len(changed) == 0 || !strings.Contains(changed[0].(string), "wip/threads/"+th.ID) {
			t.Fatalf("wait: %v %s", w.out, w.failed)
		}
		if elapsed > 1500*time.Millisecond {
			t.Errorf("the agent should hear within a second of the reply, took %v", elapsed)
		}
	case <-time.After(heldWait + 10*time.Second):
		t.Fatal("wait_for_events never returned")
	}
	out, _ := f.call(t, "inbox", map[string]any{"story": f.story.ID})
	first := out["threads"].([]any)[0].(map[string]any)
	if out["awaiting_you"].(float64) != 1 || first["last_by"] != "alex" || first["last_entry"] != "Not yet: add the docs." {
		t.Errorf("inbox after the reply: %v", out)
	}
	// nothing changes: the wait ends on the (capped) timeout
	quiet, _ := f.call(t, "wait_for_events", map[string]any{"timeout_seconds": 1})
	if quiet["timed_out"] != true || len(quiet["changed"].([]any)) != 0 {
		t.Errorf("quiet wait: %v", quiet)
	}
}

// S-0285 (I-0083): wait_for_events does not see a sub-agent finish, so its
// description says what it is for (a thread awaiting the designer) and how a
// story's agent waits for a sub-agent instead, in a project and across a
// folder alike.
func TestWaitForEventsSaysItDoesNotSeeASubAgentFinish(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	makeProject(t, filepath.Join(root, "alpha"), "alpha")
	for name, cs := range map[string]*mcp.ClientSession{"a project": setup(t).cs, "a folder": folderSetup(t, root).cs} {
		res, err := cs.ListTools(context.Background(), nil)
		if err != nil {
			t.Fatal(err)
		}
		var desc string
		for _, tool := range res.Tools {
			if tool.Name == "wait_for_events" {
				desc = tool.Description
			}
		}
		if desc == "" {
			t.Fatalf("%s: no wait_for_events", name)
		}
		for _, want := range []string{
			"the designer's answer on a thread awaiting them",
			"It does not see a sub-agent finish",
			"run_in_background set to false",
			"returns the sub-agent's result as the tool's result",
			"flai guard refuses a story's agent this call while a sub-agent of its session runs and no thread on its story is open",
		} {
			if !strings.Contains(desc, want) {
				t.Errorf("%s: wait_for_events's description lacks %q: %s", name, want, desc)
			}
		}
		if strings.Contains(desc, "Hold this when idle to react to the designer within a second") {
			t.Errorf("%s: the old sentence, which reads as for any wait, is still there: %s", name, desc)
		}
	}
}

// A story with no tasks moves to ready and in-progress through item_move and
// is refused at review: the pulling agent writes the tasks (ADR-0021).
func TestStoryWithoutTasksMovesUntilReview(t *testing.T) {
	t.Parallel()
	f := setup(t)
	s, err := f.repo.Create(workitem.NewOptions{Type: workitem.Story, Title: "No tasks", Parent: f.story.Parent, Owner: "alex", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(s.Path)
	_ = os.WriteFile(s.Path, []byte(strings.Replace(string(data), "## Acceptance criteria\n", "## Acceptance criteria\n- [ ] works\n", 1)), 0o644)
	for _, to := range []string{"ready", "in-progress"} {
		if out, failed := f.call(t, "item_move", map[string]any{"id": s.ID, "to": to}); failed != "" || out["status"] != to {
			t.Fatalf("move story without tasks to %s: %v %s", to, out, failed)
		}
	}
	if _, failed := f.call(t, "item_move", map[string]any{"id": s.ID, "to": "review"}); !strings.Contains(failed, "needs at least one task before it goes to review") {
		t.Errorf("review without tasks should be refused with the rule: %q", failed)
	}
}

// readyStory creates a story with its criterion ticked, so that a test may
// move it to review (S-0969), and moves it to ready as the designer at the
// given time. It touches a path of its own unless touches
// are given, so that no open story holds it (S-0128).
func (f *fixture) readyStory(t *testing.T, title string, at time.Time, touches ...string) *workitem.Item {
	t.Helper()
	if touches == nil {
		touches = []string{"docs/" + strings.ToLower(strings.ReplaceAll(title, " ", "-"))}
	}
	s, err := f.repo.Create(workitem.NewOptions{Type: workitem.Story, Title: title, Parent: f.story.Parent, Owner: "alex", Touches: touches, Now: at})
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(s.Path)
	_ = os.WriteFile(s.Path, []byte(strings.Replace(string(data), "## Acceptance criteria\n", "## Acceptance criteria\n- [x] works\n", 1)), 0o644)
	s, _ = f.repo.Get(s.ID)
	if _, err := f.repo.Transition(s, workitem.Ready, "alex", "", at); err != nil {
		t.Fatal(err)
	}
	return s
}

func changeSummaries(out map[string]any, key string) (got []string) {
	for _, e := range out[key].([]any) {
		got = append(got, e.(map[string]any)["summary"].(string))
	}
	return got
}

// S-0058: the designer moves a story to ready between two calls; the agent
// was not waiting, and still hears of it, once, and sees it as ready work
// until it is pulled.
func TestInboxReportsReadyWorkAndWhatOthersChanged(t *testing.T) {
	t.Parallel()
	f := setup(t)
	first, _ := f.call(t, "inbox", map[string]any{})
	if len(first["ready"].([]any)) != 0 || first["can_pull"] != true {
		t.Fatalf("nothing is ready yet: %v", first)
	}

	*f.clock = t0.Add(10 * time.Minute)
	s := f.readyStory(t, "Made ready meanwhile", t0.Add(5*time.Minute))
	out, _ := f.call(t, "inbox", map[string]any{})
	ready := out["ready"].([]any)
	if len(ready) != 1 || ready[0].(map[string]any)["id"] != s.ID {
		t.Fatalf("ready: %v", out["ready"])
	}
	if got := changeSummaries(out, "changes"); len(got) != 1 || got[0] != s.ID+" Made ready meanwhile moved to ready by alex" {
		t.Errorf("changes: %v", got)
	}

	again, _ := f.call(t, "inbox", map[string]any{})
	if len(again["changes"].([]any)) != 0 {
		t.Errorf("a change is reported once: %v", again["changes"])
	}
	if len(again["ready"].([]any)) != 1 {
		t.Errorf("ready work is state and stays listed: %v", again["ready"])
	}

	// the agent pulls it: its own move is not news to it, and the story is no longer ready
	*f.clock = t0.Add(11 * time.Minute)
	if _, failed := f.call(t, "item_move", map[string]any{"id": s.ID, "to": "in-progress"}); failed != "" {
		t.Fatal(failed)
	}
	*f.clock = t0.Add(12 * time.Minute)
	after, _ := f.call(t, "inbox", map[string]any{})
	if len(after["changes"].([]any)) != 0 || len(after["ready"].([]any)) != 0 {
		t.Errorf("own move echoed, or story still ready: %v", after)
	}
	// two stories in progress against the default limit of two
	if after["can_pull"] != false {
		t.Errorf("can_pull should follow the in-progress limit: %v", after["can_pull"])
	}
	if _, err := os.Stat(filepath.Join(f.repo.CacheDir(), "mcp", "claude.json")); err != nil {
		t.Errorf("the cursor lives under .flai-cache/mcp: %v", err)
	}
}

func TestWaitForEventsReturnsWhatIsAlreadyBehindTheCursor(t *testing.T) {
	t.Parallel()
	f := setup(t)
	if _, failed := f.call(t, "inbox", map[string]any{}); failed != "" { // the agent looks, then goes away
		t.Fatal(failed)
	}
	*f.clock = t0.Add(10 * time.Minute)
	s := f.readyStory(t, "While nobody waited", t0.Add(5*time.Minute))
	start := time.Now()
	out, failed := f.call(t, "wait_for_events", map[string]any{"timeout_seconds": 3})
	if failed != "" || out["timed_out"] == true || time.Since(start) > 2*time.Second {
		t.Fatalf("a change behind the cursor returns at once: %v %s after %s", out, failed, time.Since(start))
	}
	if got := changeSummaries(out, "events"); len(got) != 1 || !strings.Contains(got[0], s.ID) || !strings.Contains(got[0], "moved to ready by alex") {
		t.Errorf("events: %v", got)
	}
}

func TestWaitForEventsReportsAnEventWhileHeld(t *testing.T) {
	t.Parallel()
	f := setupWith(t, holdLong)
	if _, failed := f.call(t, "inbox", map[string]any{}); failed != "" {
		t.Fatal(failed)
	}
	*f.clock = t0.Add(10 * time.Minute)
	done := f.callHeld(t, "wait_for_events", map[string]any{"timeout_seconds": heldSeconds})
	it, _ := f.repo.Get(f.story.ID)
	// stamped with the very second the cursor stands at: the boundary case
	if err := workitem.BlockItem(it, "waiting on the designer", t0.Add(10*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := f.repo.Save(it); err != nil {
		t.Fatal(err)
	}
	var w toolAnswer
	select {
	case w = <-done:
	case <-time.After(heldWait + 10*time.Second):
		t.Fatal("wait_for_events never returned")
	}
	out, failed := w.out, w.failed
	if failed != "" || out["timed_out"] == true {
		t.Fatalf("held wait: %v %s", out, failed)
	}
	if got := changeSummaries(out, "events"); len(got) != 1 || !strings.Contains(got[0], "was blocked: waiting on the designer") {
		t.Errorf("events: %v", got)
	}
	if len(out["changed"].([]any)) == 0 {
		t.Errorf("the changed paths are still reported: %v", out)
	}
}

// I-0345: while a task file holds only PLACEHOLDER, as an agent's Write left
// one for about 20 seconds, wait_for_events answers rather than fail with
// "no front matter": a wait made while the file stays holds, its catch-up
// before the hold listing the items past it, and the catch-up on its wake
// reports a story's change made meanwhile. The wake on the half-write itself
// is TestWaitForEventsAnswersPastAnUnreadableTaskFile's (I-0344).
func TestWaitForEventsAnswersWhileATaskFileHoldsOnlyAPlaceholder(t *testing.T) {
	t.Parallel()
	f := setupWith(t, holdLong)
	if _, failed := f.call(t, "inbox", map[string]any{}); failed != "" {
		t.Fatal(failed)
	}
	*f.clock = t0.Add(10 * time.Minute)
	halfWrite(t, f.task.Path)
	done := f.callHeld(t, "wait_for_events", map[string]any{"timeout_seconds": heldSeconds})
	it, err := f.repo.Get(f.story.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := workitem.BlockItem(it, "waiting on the designer", t0.Add(10*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := f.repo.Save(it); err != nil {
		t.Fatal(err)
	}
	var w toolAnswer
	select {
	case w = <-done:
	case <-time.After(heldWait + 10*time.Second):
		t.Fatal("wait_for_events never returned")
	}
	if w.failed != "" || w.out["timed_out"] == true {
		t.Fatalf("a change while the placeholder stays: %v %s", w.out, w.failed)
	}
	if got := changeSummaries(w.out, "events"); len(got) != 1 || !strings.Contains(got[0], f.story.ID+" ") || !strings.Contains(got[0], "was blocked: waiting on the designer") {
		t.Errorf("events: %v", got)
	}
	if data, err := os.ReadFile(f.task.Path); err != nil || string(data) != "PLACEHOLDER" {
		t.Errorf("the placeholder stayed throughout: %q %v", data, err)
	}
}

// I-0059: wait_for_events holds for the timeout asked, up to 30 minutes,
// and for a minute when none is asked.
func TestWaitForEventsHoldsUpToTheLongestWait(t *testing.T) {
	t.Parallel()
	d := newDeadlines()
	f := setupWith(t, func(o *Options) { o.MaxWait, o.After = 0, d.after })
	if _, failed := f.call(t, "inbox", map[string]any{}); failed != "" {
		t.Fatal(failed)
	}
	*f.clock = t0.Add(10 * time.Minute)
	checkHolds(t, d, func(args map[string]any) map[string]any {
		out, failed := f.call(t, "wait_for_events", args)
		if failed != "" {
			t.Errorf("wait_for_events: %s", failed)
		}
		return out
	}, time.Minute)
}

func TestBoardToolMatchesTheSharedView(t *testing.T) {
	t.Parallel()
	f := setup(t)
	s := f.readyStory(t, "On the board", t0)
	out, failed := f.call(t, "board", map[string]any{})
	if failed != "" {
		t.Fatal(failed)
	}
	cols := out["columns"].(map[string]any)
	if len(cols["ready"].([]any)) != 1 || cols["ready"].([]any)[0].(map[string]any)["id"] != s.ID || len(cols["in-progress"].([]any)) != 1 {
		t.Errorf("columns: %v", cols)
	}
	if out["wip_limits"] == nil || out["order"] == nil || out["breaches"] == nil {
		t.Errorf("limits, order, and breaches belong to the view: %v", out)
	}
	all, _ := f.call(t, "board", map[string]any{"all": true})
	count := func(cols map[string]any) (n int) {
		for _, c := range cols {
			n += len(c.([]any))
		}
		return n
	}
	if n := count(all["columns"].(map[string]any)) - count(cols); n < 2 {
		t.Errorf("all adds the epic and the task: %d", n)
	}
}

// S-0128: the board and inbox mark a ready story whose claim overlaps an
// open story's as held, with the reason; the fixture's story is in progress
// and touches flai/internal/mcpserver.
func TestBoardAndInboxMarkHeldStories(t *testing.T) {
	t.Parallel()
	f := setup(t)
	held := f.readyStory(t, "Overlaps", t0, "flai/internal")
	free := f.readyStory(t, "Elsewhere", t0)
	bare := f.readyStory(t, "Declares nothing", t0, []string{}...)
	want := map[string]string{
		held.ID: "held (overlap): touches flai/internal, which holds flai/internal/mcpserver that " + f.story.ID + " (in progress) touches; starts when " + f.story.ID + " moves to review, is cancelled, or is sent back",
		free.ID: "",
		bare.ID: "held (no-touches): declares no touches, so it may change what " + f.story.ID + " (in progress) changes; starts when it declares touches that overlap no story's in progress, or when " + f.story.ID + " moves to review, is cancelled, or is sent back",
	}
	check := func(what string, cards []any) {
		t.Helper()
		if len(cards) != 3 {
			t.Fatalf("%s: %v", what, cards)
		}
		for _, c := range cards {
			card := c.(map[string]any)
			got := ""
			if h, ok := card["held"].(map[string]any); ok {
				got = h["reason"].(string)
			}
			if id := card["id"].(string); got != want[id] {
				t.Errorf("%s: %s held %q, want %q", what, id, got, want[id])
			}
		}
	}
	board, _ := f.call(t, "board", map[string]any{})
	check("board", board["columns"].(map[string]any)["ready"].([]any))
	inbox, _ := f.call(t, "inbox", map[string]any{})
	check("inbox", inbox["ready"].([]any))
}

func TestPullOrderChangeIsReportedOnlyWhenPrioritiesChange(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		before, after []string
		want          bool
	}{
		{[]string{"S-1", "S-2"}, []string{"S-1", "S-2", "S-3"}, false}, // a story became ready
		{[]string{"S-1", "S-2"}, []string{"S-2"}, false},               // one was started
		{[]string{"S-1", "S-2", "S-3"}, []string{"S-3", "S-1"}, true},  // S-3 now comes first
		{nil, []string{"S-1"}, false},
	} {
		if got := workitem.Reordered(c.before, c.after); got != c.want {
			t.Errorf("Reordered(%v, %v) = %v, want %v", c.before, c.after, got, c.want)
		}
	}
	f := setup(t)
	a := f.readyStory(t, "A", t0)
	b := f.readyStory(t, "B", t0)
	if _, failed := f.call(t, "inbox", map[string]any{}); failed != "" {
		t.Fatal(failed)
	}
	board, _ := f.repo.LoadBoard()
	board.Order = []string{b.ID, a.ID}
	if err := board.Save("2026-09-18"); err != nil {
		t.Fatal(err)
	}
	*f.clock = t0.Add(10 * time.Minute)
	out, _ := f.call(t, "inbox", map[string]any{})
	if got := changeSummaries(out, "changes"); len(got) != 1 || got[0] != "the pull order is now "+b.ID+", "+a.ID {
		t.Errorf("changes: %v", got)
	}
	if ready := out["ready"].([]any); ready[0].(map[string]any)["id"] != b.ID {
		t.Errorf("ready follows the new order: %v", ready)
	}
}

// S-0061: the first look of a new agent on a busy repository was 209 changes
// and 68 KB. A look is capped, the newest kept and the rest counted, a first
// look leaves task transitions out, and the cursor passes all of it.
func TestAFirstLookIsBoundedAndLeavesTasksOut(t *testing.T) {
	t.Parallel()
	// what the fixture alone holds for a first look: its own story and epic
	quiet, _ := setup(t).call(t, "inbox", map[string]any{})
	already := len(quiet["changes"].([]any))

	f := setup(t)
	// a busy day before the agent's first call: more story changes than the
	// cap, and task transitions among them
	for i := 0; i < maxEvents+7; i++ {
		f.readyStory(t, fmt.Sprintf("Busy %02d", i), t0.Add(time.Duration(i+1)*time.Minute))
	}
	task, err := f.repo.Create(workitem.NewOptions{Type: workitem.Task, Title: "A task moved today", Parent: f.story.ID, Owner: "alex", Now: t0.Add(2 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.repo.Transition(task, workitem.Ready, "alex", "", t0.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	*f.clock = t0.Add(3 * time.Hour)

	first, _ := f.call(t, "inbox", map[string]any{})
	changes := first["changes"].([]any)
	if len(changes) != maxEvents {
		t.Fatalf("a look reports at most %d changes, got %d", maxEvents, len(changes))
	}
	if got := first["changes_omitted"]; got != float64(7+already) {
		t.Errorf("the older ones are counted: changes_omitted = %v, want %d", got, 7+already)
	}
	for _, c := range changes {
		if c.(map[string]any)["type"] == "task" {
			t.Errorf("a first look leaves task transitions out: %v", c)
		}
	}
	summaries := changeSummaries(first, "changes")
	if !strings.Contains(summaries[0], "Busy 07") || !strings.Contains(summaries[len(summaries)-1], fmt.Sprintf("Busy %02d", maxEvents+6)) {
		t.Errorf("the newest are kept, oldest first: %q … %q", summaries[0], summaries[len(summaries)-1])
	}
	if ready := first["ready"].([]any); len(ready) != maxEvents+7 {
		t.Errorf("ready work is state and is not capped: %d", len(ready))
	}

	again, _ := f.call(t, "inbox", map[string]any{})
	if len(again["changes"].([]any)) != 0 || again["changes_omitted"] != float64(0) {
		t.Errorf("nothing left out or filtered comes back: %v omitted %v", again["changes"], again["changes_omitted"])
	}
}

// With a cursor, task transitions are news again, and the cap still holds,
// for wait_for_events as for inbox.
func TestALaterLookReportsTasksAndIsStillCapped(t *testing.T) {
	t.Parallel()
	f := setup(t)
	if _, failed := f.call(t, "inbox", map[string]any{}); failed != "" {
		t.Fatal(failed)
	}
	*f.clock = t0.Add(10 * time.Minute)
	task, err := f.repo.Create(workitem.NewOptions{Type: workitem.Task, Title: "Moved while away", Parent: f.story.ID, Owner: "alex", Now: t0.Add(5 * time.Minute)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.repo.Transition(task, workitem.Ready, "alex", "", t0.Add(5*time.Minute)); err != nil {
		t.Fatal(err)
	}
	out, _ := f.call(t, "inbox", map[string]any{})
	if got := changeSummaries(out, "changes"); len(got) != 1 || !strings.Contains(got[0], "Moved while away moved to ready") {
		t.Errorf("a task transition is reported once the agent has a cursor: %v", got)
	}

	for i := 0; i < maxEvents+3; i++ {
		f.readyStory(t, fmt.Sprintf("Later %02d", i), t0.Add(time.Duration(20+i)*time.Minute))
	}
	*f.clock = t0.Add(5 * time.Hour)
	held, _ := f.call(t, "wait_for_events", map[string]any{"timeout_seconds": 1})
	if n := len(held["events"].([]any)); n != maxEvents {
		t.Fatalf("wait_for_events is capped too: %d", n)
	}
	if held["events_omitted"] != float64(3) {
		t.Errorf("events_omitted = %v, want 3", held["events_omitted"])
	}
	after, _ := f.call(t, "inbox", map[string]any{})
	if len(after["changes"].([]any)) != 0 {
		t.Errorf("the omitted ones do not come back: %v", after["changes"])
	}
}

// S-0085: an agent is told when someone else edits an item, and what of it
// changed; its own edits are not news to it; a waiting agent wakes for it.
func TestAnEditBySomeoneElseReachesTheAgent(t *testing.T) {
	t.Parallel()
	f := setupWith(t, holdLong)
	if out, _ := f.call(t, "inbox", map[string]any{}); out == nil {
		t.Fatal("first look")
	}
	at := f.clock.Add(30 * time.Second)
	*f.clock = f.clock.Add(time.Minute)
	itemedit.Record(f.repo, itemedit.Notice{At: at.Format(workitem.TimeFormat), By: "alex", ID: f.story.ID, Type: workitem.Story, Title: "Story, renamed", Changed: []string{"title", "criteria"}})
	itemedit.Record(f.repo, itemedit.Notice{At: at.Format(workitem.TimeFormat), By: "claude", ID: f.story.ID, Type: workitem.Story, Title: "Story, renamed", Changed: []string{"notes"}})
	out, _ := f.call(t, "inbox", map[string]any{})
	changes := out["changes"].([]any)
	if len(changes) != 1 {
		t.Fatalf("the designer's edit and not my own: %v", changes)
	}
	c := changes[0].(map[string]any)
	if c["kind"] != "edited" || c["id"] != f.story.ID || c["by"] != "alex" || c["to"] != "title,criteria" || !strings.Contains(c["summary"].(string), "was edited by alex: title, criteria") {
		t.Errorf("the change: %v", c)
	}
	if again, _ := f.call(t, "inbox", map[string]any{}); len(again["changes"].([]any)) != 0 {
		t.Errorf("told once: %v", again["changes"])
	}

	// a waiting agent wakes for the notice itself
	// the clock moves before the wait starts, not under it: the server reads it
	*f.clock = f.clock.Add(time.Minute)
	// a notice is stamped when it is written, which is after the waiting agent's look, here
	// within the same second: the cursor's keys, not its time, tell it is news
	stamp := f.clock.Format(workitem.TimeFormat)
	done := f.callHeld(t, "wait_for_events", map[string]any{"timeout_seconds": heldSeconds})
	itemedit.Record(f.repo, itemedit.Notice{At: stamp, By: "alex", ID: f.story.ID, Type: workitem.Story, Title: "Story, renamed", Changed: []string{"touches"}})
	select {
	case a := <-done:
		w := a.out
		if a.failed != "" {
			t.Fatalf("wait_for_events: %s", a.failed)
		}
		events := w["events"].([]any)
		if w["timed_out"] == true || len(events) != 1 || events[0].(map[string]any)["to"] != "touches" {
			t.Errorf("wait: %v", w)
		}
		for _, p := range w["changed"].([]any) {
			if strings.Contains(p.(string), ".flai-cache") {
				t.Errorf("the notices wake the agent and are not shown to it as a path: %v", w["changed"])
			}
		}
	case <-time.After(heldWait + 10*time.Second):
		t.Fatal("wait_for_events never returned")
	}
}

// S-0132: an open story whose claim covers what an accepted story changed is
// told which paths changed, once, whoever accepted; a waiting agent wakes for
// it, and the log is not shown to it as a path.
func TestAnOverlapAtAcceptanceReachesTheAgent(t *testing.T) {
	t.Parallel()
	f := setupWith(t, holdLong)
	if out, _ := f.call(t, "inbox", map[string]any{}); out == nil {
		t.Fatal("first look")
	}
	at := f.clock.Add(30 * time.Second)
	*f.clock = f.clock.Add(time.Minute)
	itemedit.RecordOverlap(f.repo, itemedit.Overlap{At: at.Format(workitem.TimeFormat), By: "alex", ID: f.story.ID, Title: "Open", Accepted: "S-0099", Paths: []string{"flai/cmd/a.go", "docs/b.md"}})
	out, _ := f.call(t, "inbox", map[string]any{})
	changes := out["changes"].([]any)
	if len(changes) != 1 {
		t.Fatalf("one overlap: %v", changes)
	}
	c := changes[0].(map[string]any)
	if c["kind"] != "overlapped" || c["id"] != f.story.ID || c["cause"] != "S-0099" || c["to"] != "flai/cmd/a.go,docs/b.md" {
		t.Errorf("the change: %v", c)
	}
	if s := c["summary"].(string); !strings.Contains(s, "S-0099 was accepted by alex and changed flai/cmd/a.go, docs/b.md") || !strings.Contains(s, "flai stream sync "+f.story.ID) {
		t.Errorf("summary: %s", s)
	}
	if again, _ := f.call(t, "inbox", map[string]any{}); len(again["changes"].([]any)) != 0 {
		t.Errorf("told once: %v", again["changes"])
	}

	*f.clock = f.clock.Add(time.Minute)
	stamp := f.clock.Format(workitem.TimeFormat)
	done := f.callHeld(t, "wait_for_events", map[string]any{"timeout_seconds": heldSeconds})
	itemedit.RecordOverlap(f.repo, itemedit.Overlap{At: stamp, By: "alex", ID: f.story.ID, Title: "Open", Accepted: "S-0098", Paths: []string{"flai/cmd/c.go"}})
	select {
	case a := <-done:
		w := a.out
		if a.failed != "" {
			t.Fatalf("wait_for_events: %s", a.failed)
		}
		events := w["events"].([]any)
		if w["timed_out"] == true || len(events) != 1 || events[0].(map[string]any)["cause"] != "S-0098" {
			t.Errorf("wait: %v", w)
		}
		for _, p := range w["changed"].([]any) {
			if strings.Contains(p.(string), ".flai-cache") {
				t.Errorf("the log wakes the agent and is not shown to it as a path: %v", w["changed"])
			}
		}
	case <-time.After(heldWait + 10*time.Second):
		t.Fatal("wait_for_events never returned")
	}
}

// ADR-0401 §4: flai serve's sync notice on the agent's story reaches it in
// its inbox as a change of kind synced, and wakes wait_for_events, the log
// not shown to it as a path.
func TestASyncNoticeReachesTheAgentAndWakesWaitForEvents(t *testing.T) {
	t.Parallel()
	f := setupWith(t, holdLong)
	if out, _ := f.call(t, "inbox", map[string]any{}); out == nil {
		t.Fatal("first look")
	}
	at := f.clock.Add(30 * time.Second)
	*f.clock = f.clock.Add(time.Minute)
	n := itemedit.SyncNotice{At: at.Format(workitem.TimeFormat), By: "flai", ID: f.story.ID, Title: "Open", Main: "main", Head: "0123456789abcdef",
		Paths: []string{"flai/cmd/a.go"}, Outcome: itemedit.SyncNotRun, Why: "its worktree has uncommitted changes: notes.txt"}
	itemedit.RecordSync(f.repo, n)
	out, _ := f.call(t, "inbox", map[string]any{})
	changes := out["changes"].([]any)
	if len(changes) != 1 {
		t.Fatalf("one sync notice: %v", changes)
	}
	if c := changes[0].(map[string]any); c["kind"] != "synced" || c["id"] != f.story.ID || c["cause"] != n.Head || c["summary"] != n.Summary() {
		t.Errorf("the change: %v", c)
	}

	*f.clock = f.clock.Add(time.Minute)
	done := f.callHeld(t, "wait_for_events", map[string]any{"timeout_seconds": heldSeconds})
	n.At, n.Head, n.Outcome, n.Why, n.Onto = f.clock.Format(workitem.TimeFormat), "fedcba9876543210", itemedit.SyncClean, "", "fedcba9876543210"
	itemedit.RecordSync(f.repo, n)
	select {
	case a := <-done:
		w := a.out
		if a.failed != "" {
			t.Fatalf("wait_for_events: %s", a.failed)
		}
		events := w["events"].([]any)
		if w["timed_out"] == true || len(events) != 1 || events[0].(map[string]any)["cause"] != "fedcba9876543210" {
			t.Errorf("wait: %v", w)
		}
		for _, p := range w["changed"].([]any) {
			if strings.Contains(p.(string), ".flai-cache") {
				t.Errorf("the log wakes the agent and is not shown to it as a path: %v", w["changed"])
			}
		}
	case <-time.After(heldWait + 10*time.Second):
		t.Fatal("wait_for_events never returned")
	}
}

// ADR-0211 §4: an event flai serve or flai accept appends to the log wakes a
// waiting agent, arrives with its fields, and the log is not shown to it as a
// path.
// The event log is created before its first line is written, so a poll of
// wait_for_events between the two sees a new empty file: that wake answers
// nothing and the wait goes on, so the event that follows is what it
// answers with, not an empty answer that neither timed out nor changed.
func TestAnEmptyEventLogDoesNotWakeWaitForEventsBeforeItsEvent(t *testing.T) {
	t.Parallel()
	f := setupWith(t, holdLong)
	if out, _ := f.call(t, "inbox", map[string]any{}); out == nil {
		t.Fatal("first look")
	}
	*f.clock = f.clock.Add(time.Minute)
	stamp := f.clock.Format(workitem.TimeFormat)
	done := f.callHeld(t, "wait_for_events", map[string]any{"timeout_seconds": heldSeconds})
	path := inbox.EventsPath(f.repo)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	time.Sleep(300 * time.Millisecond)
	e := inbox.ReadyEmptyEvent(1, 3, 5, "flai serve")
	e.At = stamp
	if err := inbox.AppendEvent(f.repo, e); err != nil {
		t.Fatal(err)
	}
	select {
	case a := <-done:
		w := a.out
		if a.failed != "" {
			t.Fatalf("wait_for_events: %s", a.failed)
		}
		events := w["events"].([]any)
		if w["timed_out"] == true || len(events) != 1 {
			t.Fatalf("wait: %v", w)
		}
		if got := events[0].(map[string]any); got["kind"] != inbox.ReadyEmpty {
			t.Errorf("the event: %v", got)
		}
	case <-time.After(heldWait + 10*time.Second):
		t.Fatal("wait_for_events never returned")
	}
}

func TestALoggedEventWakesWaitForEvents(t *testing.T) {
	t.Parallel()
	f := setupWith(t, holdLong)
	if out, _ := f.call(t, "inbox", map[string]any{}); out == nil {
		t.Fatal("first look")
	}
	*f.clock = f.clock.Add(time.Minute)
	stamp := f.clock.Format(workitem.TimeFormat)
	done := f.callHeld(t, "wait_for_events", map[string]any{"timeout_seconds": heldSeconds})
	e := inbox.ReadyEmptyEvent(1, 3, 5, "flai serve")
	e.At = stamp
	if err := inbox.AppendEvent(f.repo, e); err != nil {
		t.Fatal(err)
	}
	select {
	case a := <-done:
		w := a.out
		if a.failed != "" {
			t.Fatalf("wait_for_events: %s", a.failed)
		}
		events := w["events"].([]any)
		if w["timed_out"] == true || len(events) != 1 {
			t.Fatalf("wait: %v", w)
		}
		got := events[0].(map[string]any)
		fields, _ := got["fields"].(map[string]any)
		if got["kind"] != inbox.ReadyEmpty || got["to"] != "1" || fields[inbox.FieldRoom] != "3" || fields[inbox.FieldLimit] != "5" || !strings.Contains(got["summary"].(string), "the ready column holds 1 story") {
			t.Errorf("the event: %v", got)
		}
		for _, p := range w["changed"].([]any) {
			if strings.Contains(p.(string), ".flai-cache") {
				t.Errorf("the log wakes the agent and is not shown to it as a path: %v", w["changed"])
			}
		}
	case <-time.After(heldWait + 10*time.Second):
		t.Fatal("wait_for_events never returned")
	}
}

// An eventKindCase writes one of the kinds ADR-0211 adds the way its writer
// does, and says what the tools must report of it.
type eventKindCase struct {
	name string
	kind string
	role string // the server's role: the orchestrator's sees threads awaiting the operator
	// write writes the event at at, about story, and answers the ID it is reported on
	write func(t *testing.T, repo *workitem.Repo, story string, at time.Time) string
	// wrong says what is wrong with the event reported on id about story, or nothing
	wrong func(e map[string]any, id, story string) string
}

// eventKindCases are the kinds flai serve and flai accept log, through
// inbox.AppendEvent and their constructors, with an agent event for each to
// by another agent than the reader (S-0532), and the thread kind, through the
// threads package: one awaiting the agent, one awaiting the operator for the
// orchestrator. Each write is a new event, so that a second look hears it.
var eventKindCases = []eventKindCase{
	{
		name: "planned", kind: inbox.Planned,
		write: func(t *testing.T, repo *workitem.Repo, story string, at time.Time) string {
			appendAt(t, repo, inbox.PlannedEvent(story, workitem.Story, "Story", "planner-"+story, []string{"T-0101", "T-0102"}), at)
			return story
		},
		wrong: func(e map[string]any, id, story string) string {
			if e["type"] != workitem.Story || e["to"] != "T-0101,T-0102" || e["by"] != "planner-"+story || !strings.Contains(e["summary"].(string), "was planned by planner-"+story+": wrote T-0101, T-0102. A story's agent may let it pass") {
				return "the item planned, the IDs written, and the planner"
			}
			return ""
		},
	},
	{
		name: "ready-empty", kind: inbox.ReadyEmpty,
		write: func(t *testing.T, repo *workitem.Repo, _ string, at time.Time) string {
			appendAt(t, repo, inbox.ReadyEmptyEvent(1, 3, 5, "flai serve"), at)
			return "board"
		},
		wrong: func(e map[string]any, _, _ string) string {
			fields, _ := e["fields"].(map[string]any)
			if e["to"] != "1" || e["by"] != "flai serve" || fields[inbox.FieldRoom] != "3" || fields[inbox.FieldLimit] != "5" || !strings.Contains(e["summary"].(string), "the ready column holds 1 story, below the in-progress room of 3 (limit 5)") {
				return "the ready count, the room, and the limit"
			}
			return ""
		},
	},
	{
		name: "release-due", kind: inbox.ReleaseDue,
		write: func(t *testing.T, repo *workitem.Repo, story string, at time.Time) string {
			appendAt(t, repo, inbox.ReleaseDueEvent(story, "Story", "alex", "not met: 1 story pending", "met: 2 stories pending"), at)
			return story
		},
		wrong: func(e map[string]any, _, _ string) string {
			fields, _ := e["fields"].(map[string]any)
			if e["type"] != workitem.Story || e["by"] != "alex" || fields[inbox.FieldBefore] != "not met: 1 story pending" || fields[inbox.FieldAfter] != "met: 2 stories pending" || !strings.Contains(e["summary"].(string), "changed what flai release --evaluate answers") {
				return "the story accepted, the acceptor, and both answers"
			}
			return ""
		},
	},
	{
		name: "agent started", kind: inbox.Agent,
		write: func(t *testing.T, repo *workitem.Repo, story string, at time.Time) string {
			appendAt(t, repo, inbox.AgentEvent(story, workitem.Story, "Story", inbox.AgentStarted, "agent-"+story, conventions.RoleStory, "auto-restart 1 of 3"), at)
			return story
		},
		wrong: func(e map[string]any, _, story string) string {
			return agentEventWrong(e, workitem.Story, inbox.AgentStarted, "agent-"+story, conventions.RoleStory, "auto-restart 1 of 3", story+" Story's agent agent-"+story+" started: auto-restart 1 of 3")
		},
	},
	{
		name: "agent ended", kind: inbox.Agent,
		write: func(t *testing.T, repo *workitem.Repo, story string, at time.Time) string {
			appendAt(t, repo, inbox.AgentEvent(story, workitem.Story, "Story", inbox.AgentEnded, "planner-"+story, conventions.RolePlan, "exit 0"), at)
			return story
		},
		wrong: func(e map[string]any, _, story string) string {
			return agentEventWrong(e, workitem.Story, inbox.AgentEnded, "planner-"+story, conventions.RolePlan, "exit 0", story+" Story's planner planner-"+story+" ended: exit 0")
		},
	},
	{
		name: "agent failed", kind: inbox.Agent,
		write: func(t *testing.T, repo *workitem.Repo, story string, at time.Time) string {
			appendAt(t, repo, inbox.AgentEvent(story, workitem.Story, "Story", inbox.AgentFailed, "agent-"+story, conventions.RoleStory, "usage limit, resets at 18:00"), at)
			return story
		},
		wrong: func(e map[string]any, _, story string) string {
			return agentEventWrong(e, workitem.Story, inbox.AgentFailed, "agent-"+story, conventions.RoleStory, "usage limit, resets at 18:00", story+" Story's agent agent-"+story+" failed: usage limit, resets at 18:00")
		},
	},
	{
		name: "agent stopped", kind: inbox.Agent,
		write: func(t *testing.T, repo *workitem.Repo, _ string, at time.Time) string {
			appendAt(t, repo, inbox.AgentEvent("orchestrator", inbox.RoleType, "orchestrator", inbox.AgentStopped, "orchestrator", conventions.RoleOrchestrate, "stopped by the operator"), at)
			return "orchestrator"
		},
		wrong: func(e map[string]any, _, _ string) string {
			return agentEventWrong(e, inbox.RoleType, inbox.AgentStopped, "orchestrator", conventions.RoleOrchestrate, "stopped by the operator", "the orchestrator's run was stopped: stopped by the operator")
		},
	},
	{
		name: "thread awaiting the agent", kind: inbox.Thread,
		write: func(t *testing.T, repo *workitem.Repo, story string, at time.Time) string {
			th, err := threads.New(repo, threads.NewOptions{Title: "Which way?", On: story, Author: "claude", Text: "A or B?", Now: at})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := threads.Reply(repo, th.ID, "alex", "B.", at); err != nil {
				t.Fatal(err)
			}
			return th.ID
		},
		wrong: func(e map[string]any, _, story string) string {
			fields, _ := e["fields"].(map[string]any)
			if e["to"] != "you" || e["by"] != "alex" || e["cause"] != story || fields[inbox.FieldAwaits] != "claude" || fields[inbox.FieldOn] != story || !strings.Contains(e["summary"].(string), "awaits you: alex wrote on "+story) {
				return "the thread, its story, the reply's author, and the agent it awaits"
			}
			return ""
		},
	},
	{
		name: "thread awaiting the operator", kind: inbox.Thread, role: guard.RoleOrchestrate,
		write: func(t *testing.T, repo *workitem.Repo, story string, at time.Time) string {
			th, err := threads.New(repo, threads.NewOptions{Title: "Plan this?", On: story, Author: "planner-" + story, Text: "Split it?", Now: at})
			if err != nil {
				t.Fatal(err)
			}
			return th.ID
		},
		wrong: func(e map[string]any, _, story string) string {
			fields, _ := e["fields"].(map[string]any)
			if e["to"] != "operator" || e["by"] != "planner-"+story || e["cause"] != story || fields[inbox.FieldAwaits] != "operator" || fields[inbox.FieldOn] != story || !strings.Contains(e["summary"].(string), "awaits the operator") {
				return "the thread, its story, its author, and the operator it awaits"
			}
			return ""
		},
	},
}

// agentEventWrong says what is wrong with the agent event e, which should be
// of type typ, come to to, by by, with fields role and why, and say summary,
// or nothing.
func agentEventWrong(e map[string]any, typ, to, by, role, why, summary string) string {
	fields, _ := e["fields"].(map[string]any)
	if e["type"] != typ || e["to"] != to || e["by"] != by || fields[inbox.FieldRole] != role || fields[inbox.FieldWhy] != why || !strings.Contains(e["summary"].(string), summary+". A story's agent may let it pass") {
		return "the item or role, what the run came to, its agent, its role and why, and the words " + summary
	}
	return ""
}

// agentEventCases are the eventKindCases of kind agent, one for each to.
func agentEventCases() []eventKindCase {
	var out []eventKindCase
	for _, c := range eventKindCases {
		if c.kind == inbox.Agent {
			out = append(out, c)
		}
	}
	return out
}

// S-0532: an agent event appended while wait_for_events is held wakes it and
// is reported once, with its fields, for each to; the inbox after it does not
// report it again.
func TestAnAgentEventIsReportedOnceWhileWaitForEventsIsHeld(t *testing.T) {
	t.Parallel()
	for _, c := range agentEventCases() {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			f := setupWith(t, holdLong)
			if _, failed := f.call(t, "inbox", map[string]any{}); failed != "" {
				t.Fatal(failed)
			}
			*f.clock = f.clock.Add(time.Minute)
			done := f.callHeld(t, "wait_for_events", map[string]any{"timeout_seconds": heldSeconds})
			id := c.write(t, f.repo, f.story.ID, *f.clock)
			select {
			case a := <-done:
				w := a.out
				if a.failed != "" {
					t.Fatalf("wait_for_events: %s", a.failed)
				}
				if w["timed_out"] == true {
					t.Fatalf("the event wakes the wait: %v", w)
				}
				e, wrong := ofKind(eventsOf("wait_for_events", w), inbox.Agent)
				if wrong == "" && e["id"] != id {
					wrong = "the event is on " + id
				}
				if wrong == "" {
					wrong = c.wrong(e, id, f.story.ID)
				}
				if wrong != "" {
					t.Errorf("wait_for_events: %s: %v", wrong, w)
				}
			case <-time.After(heldWait + 10*time.Second):
				t.Fatal("wait_for_events never returned")
			}
			out, failed := f.call(t, "inbox", map[string]any{})
			if failed != "" {
				t.Fatal(failed)
			}
			if _, wrong := ofKind(eventsOf("inbox", out), inbox.Agent); !strings.Contains(wrong, "got 0") {
				t.Errorf("the inbox does not report it again: %v", out)
			}
		})
	}
}

// S-0532: an agent is not told of its own runs' events, through either tool,
// but is told of another agent's beside them.
func TestAnAgentIsNotToldOfItsOwnRuns(t *testing.T) {
	t.Parallel()
	f := setup(t) // the server's agent is claude
	if _, failed := f.call(t, "inbox", map[string]any{}); failed != "" {
		t.Fatal(failed)
	}
	for _, tool := range []string{"wait_for_events", "inbox"} {
		*f.clock = f.clock.Add(time.Minute)
		appendAt(t, f.repo, inbox.AgentEvent(f.story.ID, workitem.Story, "Story", inbox.AgentFailed, "claude", conventions.RoleStory, "exit 1"), *f.clock)
		appendAt(t, f.repo, inbox.AgentEvent(f.story.ID, workitem.Story, "Story", inbox.AgentStarted, "agent-S-0099", conventions.RoleStory, ""), *f.clock)
		out, failed := f.call(t, tool, map[string]any{})
		if failed != "" {
			t.Fatal(failed)
		}
		e, wrong := ofKind(eventsOf(tool, out), inbox.Agent)
		if wrong == "" && (e["by"] != "agent-S-0099" || e["to"] != inbox.AgentStarted) {
			wrong = "the other agent's run, not its own"
		}
		if wrong != "" {
			t.Errorf("%s: %s: %v", tool, wrong, out)
		}
	}
}

// appendAt appends e to the event log as its writer does, stamped at, the
// server's now, where a writer leaves the stamp to AppendEvent.
func appendAt(t *testing.T, repo *workitem.Repo, e inbox.LoggedEvent, at time.Time) {
	t.Helper()
	e.At = at.Format(workitem.TimeFormat)
	if err := inbox.AppendEvent(repo, e); err != nil {
		t.Fatal(err)
	}
}

// ofKind is the one event of kind among events, or what is wrong.
func ofKind(events []any, kind string) (map[string]any, string) {
	var got []map[string]any
	for _, e := range events {
		if m := e.(map[string]any); m["kind"] == kind {
			got = append(got, m)
		}
	}
	if len(got) != 1 {
		return nil, fmt.Sprintf("one event of kind %s, got %d among %v", kind, len(got), events)
	}
	return got[0], ""
}

// eventsOf are the events a tool answered: wait_for_events's events, or the
// inbox's changes.
func eventsOf(tool string, out map[string]any) []any {
	if tool == "inbox" {
		events, _ := out["changes"].([]any)
		return events
	}
	events, _ := out["events"].([]any)
	return events
}

// ADR-0211: each kind flai serve, flai accept, and the threads add is read
// back through wait_for_events and through inbox, with its fields.
func TestTheNewEventKindsReachWaitForEventsAndInbox(t *testing.T) {
	t.Parallel()
	for _, c := range eventKindCases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			f := setupWith(t, asRole(c.role))
			if _, failed := f.call(t, "inbox", map[string]any{}); failed != "" {
				t.Fatal(failed)
			}
			for _, tool := range []string{"wait_for_events", "inbox"} {
				*f.clock = f.clock.Add(time.Minute)
				id := c.write(t, f.repo, f.story.ID, *f.clock)
				out, failed := f.call(t, tool, map[string]any{})
				if failed != "" {
					t.Fatal(failed)
				}
				e, wrong := ofKind(eventsOf(tool, out), c.kind)
				if wrong == "" && e["id"] != id {
					wrong = "the event is on " + id
				}
				if wrong == "" {
					wrong = c.wrong(e, id, f.story.ID)
				}
				if wrong != "" {
					t.Errorf("%s: %s: %v", tool, wrong, out)
				}
			}
		})
	}
}

// ADR-0211: the instructions and the inbox's and wait_for_events's
// descriptions name each kind it adds and its fields, in both modes.
func TestTheNewEventKindsAreDescribed(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	makeProject(t, filepath.Join(root, "alpha"), "alpha")
	wants := []string{"kind planned", "kind ready-empty", "fields room", "kind release-due", "fields before and after", "kind agent", "started, ended", "failed", "or stopped", "type role", "fields role", "and why", "without reading the serve journal", "not told of your own runs", "a story's agent may let them pass", "kind thread means a thread now awaits you, or, in the orchestrator's role, the operator", "awaits (your agent name, or operator) and on", "the condition to, written {to: <state>}, qualifies moved", "to-review and to-backlog are its aliases (ADR-0304)", "draft-changed qualifies edited, and awaits-orchestrator and awaits-delegate thread"}
	for name, cs := range map[string]*mcp.ClientSession{"project": setup(t).cs, "folder": folderSetup(t, root).cs} {
		texts := map[string]string{"instructions": cs.InitializeResult().Instructions}
		res, err := cs.ListTools(context.Background(), nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, tool := range res.Tools {
			if tool.Name == "inbox" || tool.Name == "wait_for_events" {
				texts[tool.Name] = tool.Description
			}
		}
		if len(texts) != 3 {
			t.Fatalf("the %s server lacks inbox or wait_for_events: %v", name, texts)
		}
		for what, text := range texts {
			for _, want := range wants {
				if !strings.Contains(text, want) {
					t.Errorf("the %s %s do not say %q: %s", name, what, want, text)
				}
			}
		}
	}
}

// An overlap's summary names at most maxPaths paths; to has them all.
func TestAnOverlapSummaryBoundsItsPaths(t *testing.T) {
	t.Parallel()
	var paths []string
	for i := 0; i < maxPaths+3; i++ {
		paths = append(paths, fmt.Sprintf("p/%d.go", i))
	}
	s := describe(workitem.Change{ID: "S-0002", Title: "Open", Kind: Overlapped, Cause: "S-0001", To: strings.Join(paths, ","), By: "alex"})
	if !strings.Contains(s, "and 3 more") || strings.Contains(s, "p/10.go") {
		t.Errorf("summary: %s", s)
	}
}

// S-0220, ADR-0090: thread_reply posts a recommendation citing a source,
// which leaves the thread's status as it was and shows as pending in
// thread_get and the inbox; a source that names no file, or a heading not in
// it, is refused. A caller that is not the orchestrator logs nothing.
func TestAThreadReplyRecommendsCitingASource(t *testing.T) {
	t.Parallel()
	logged := 0
	f := setupWith(t, func(o *Options) {
		o.Activities = func(context.Context, string, string, string, []string, string) (ActivityLogged, error) {
			logged++
			return ActivityLogged{}, nil
		}
	})
	th, err := threads.New(f.repo, threads.NewOptions{Title: "Which first?", On: f.story.ID, Author: "alex", Text: "The CLI or the dashboard?", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	for source, want := range map[string]string{
		"#Shape":                     "names no file",
		"design/system/nope.md":      "design/system/nope.md does not exist",
		"design/system/plan.md#Nope": `heading "Nope" is not in design/system/plan.md`,
	} {
		if _, failed := f.call(t, "thread_reply", map[string]any{"id": th.ID, "text": "The CLI.", "recommendation": true, "source": source}); !strings.Contains(failed, want) {
			t.Errorf("source %q: %q, want it refused with %q", source, failed, want)
		}
	}
	out, failed := f.call(t, "thread_reply", map[string]any{"id": th.ID, "text": "The CLI, as the plan says.", "recommendation": true, "source": "design/system/plan.md#Shape"})
	if failed != "" {
		t.Fatal(failed)
	}
	entries := out["entry_list"].([]any)
	last := entries[len(entries)-1].(map[string]any)
	pending, _ := out["pending_recommendation"].(map[string]any)
	if out["status"] != "open" || last["recommendation"] != true || last["author"] != "claude" || pending["author"] != "claude" {
		t.Errorf("a recommendation leaves the thread open and pending: %v", out)
	}
	if src, _ := last["source"].(map[string]any); src["path"] != "design/system/plan.md" || src["heading"] != "Shape" {
		t.Errorf("source: %v", last["source"])
	}
	inbox, _ := f.call(t, "inbox", map[string]any{"all": true})
	if sum := inbox["threads"].([]any)[0].(map[string]any); sum["status"] != "open" || sum["pending_recommendation"] == nil {
		t.Errorf("the inbox carries the pending recommendation: %v", sum)
	}
	if back, _ := threads.Get(f.repo, th.ID); back.Status != "open" {
		t.Errorf("status on disk: %s", back.Status)
	}
	if logged != 0 {
		t.Errorf("a story's agent's reply was logged %d times; only the orchestrator's is", logged)
	}
}

// S-1031 criterion 3, ADR-0402 § 2: thread_get returns the actions an entry
// of flai's own carries, and the entry's words, which a story's agent acts on,
// as flai wrote them, without the flai-actions block.
func TestThreadGetReturnsAnEntrysActionsBesideItsWords(t *testing.T) {
	t.Parallel()
	f := setup(t)
	words := "Your branch conflicts with main. Settle each file, git add it, and run flai stream sync, or git rebase --abort."
	th, err := threads.New(f.repo, threads.NewOptions{Title: "Sent back", On: f.story.ID, Author: "flai", Text: words,
		Actions: []actions.Action{actions.RebaseAndResolve(f.story.ID)}, Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	out, failed := f.call(t, "thread_get", map[string]any{"id": th.ID})
	if failed != "" {
		t.Fatal(failed)
	}
	entries := out["entry_list"].([]any)
	e := entries[0].(map[string]any)
	if e["text"] != words || strings.Contains(e["text"].(string), "flai-actions") {
		t.Errorf("the entry's words: %q", e["text"])
	}
	as, _ := e["actions"].([]any)
	if len(as) != 1 {
		t.Fatalf("actions: %v", e)
	}
	a := as[0].(map[string]any)
	params, _ := a["params"].(map[string]any)
	follow, _ := a["follow"].(map[string]any)
	if a["method"] != "accept.resolve" || a["label"] != "Rebase and resolve" || params["id"] != f.story.ID || follow["kind"] != "resolve" || follow["story"] != f.story.ID {
		t.Errorf("action: %v", a)
	}
}

// ADR-0194, S-0430 criterion 4: a recommendation may cite a digest entry,
// the answer the operator gave last time, by its path; the source is
// recorded as that path.
func TestAThreadReplyMayCiteADigestEntry(t *testing.T) {
	t.Parallel()
	f := setup(t)
	entry := "design/digest/D-0001-split.md"
	p := filepath.Join(f.repo.Root, filepath.FromSlash(entry))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("---\nid: D-0001\ntitle: Split a story over five days\nkind: answer\nsources: [TH-0099]\ntopics: [planning]\npaths: []\ndate: 2026-09-01\nstatus: active\nabsorbed_by: \"\"\nasked_again: []\ncited: []\n---\n\n# D-0001 Split a story over five days\n\nSplit it.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	th, err := threads.New(f.repo, threads.NewOptions{Title: "Split a story over five days?", On: f.story.ID, Author: "agent-S-0001", Text: "Should I split it?", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	out, failed := f.call(t, "thread_reply", map[string]any{"id": th.ID, "text": "Split it, as the operator answered in D-0001.", "recommendation": true, "source": entry})
	if failed != "" {
		t.Fatal(failed)
	}
	entries := out["entry_list"].([]any)
	last := entries[len(entries)-1].(map[string]any)
	if src, _ := last["source"].(map[string]any); src["path"] != entry || (src["heading"] != nil && src["heading"] != "") || last["recommendation"] != true {
		t.Errorf("source: %v", last)
	}
}

// ADR-0206: thread_reply's operator_only marks a recommendation for the
// operator alone, which shows on the entry and the pending recommendation;
// without recommendation it is refused, writing nothing.
func TestAThreadReplyMarksARecommendationForTheOperatorAlone(t *testing.T) {
	t.Parallel()
	f := setup(t)
	th, err := threads.New(f.repo, threads.NewOptions{Title: "Buy a second host?", On: f.story.ID, Author: "agent-S-0001", Text: "Should I?", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	if _, failed := f.call(t, "thread_reply", map[string]any{"id": th.ID, "text": "Buy it.", "operator_only": true}); !strings.Contains(failed, "only a recommendation") {
		t.Errorf("operator_only without recommendation: %q", failed)
	}
	if back, _ := threads.Get(f.repo, th.ID); len(back.Entries()) != 1 {
		t.Errorf("the refused reply wrote:\n%s", back.Body)
	}
	out, failed := f.call(t, "thread_reply", map[string]any{"id": th.ID, "text": "Buy it.", "recommendation": true, "operator_only": true, "source": "design/system/plan.md#Shape"})
	if failed != "" {
		t.Fatal(failed)
	}
	entries := out["entry_list"].([]any)
	last := entries[len(entries)-1].(map[string]any)
	pending, _ := out["pending_recommendation"].(map[string]any)
	if last["operator_only"] != true || last["recommendation"] != true || pending["operator_only"] != true {
		t.Errorf("marked for the operator alone: %v", out)
	}
	if src, _ := last["source"].(map[string]any); src["path"] != "design/system/plan.md" || !strings.Contains(last["text"].(string), "For the operator alone: flai serve does not confirm this") {
		t.Errorf("entry: %v", last)
	}
	if _, ok := entries[0].(map[string]any)["operator_only"]; ok {
		t.Errorf("an unmarked entry has no operator_only: %v", entries[0])
	}
}

// ADR-0345, I-0441: thread_open's operator_only ends the opening entry with
// the opener's paragraph, and the thread reads back as opened for the
// operator alone; without it the entry has no such paragraph.
func TestAThreadOpenMarksTheThreadForTheOperatorAlone(t *testing.T) {
	t.Parallel()
	f := setup(t)
	const mark = "For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after."
	for _, marked := range []bool{true, false} {
		in := map[string]any{"on": f.story.ID, "title": "Analysis agent", "text": "Set analysis.agent back to claude-code in system-flow.yaml."}
		if marked {
			in["operator_only"] = true
		}
		out, failed := f.call(t, "thread_open", in)
		if failed != "" {
			t.Fatal(failed)
		}
		th, err := threads.Get(f.repo, out["id"].(string))
		if err != nil {
			t.Fatal(err)
		}
		es := th.Entries()
		if len(es) != 1 || strings.Contains(es[0].Text, mark) != marked || th.OpenedForOperatorAlone() != marked {
			t.Errorf("operator_only %v: opened for the operator alone %v:\n%s", marked, th.OpenedForOperatorAlone(), th.Body)
		}
	}
}

// ADR-0433 § 6: thread_open's needs_credential ends the opening entry with the
// mark's paragraph, and thread_get gives the mark as data; with ask_waiver it
// is refused.
func TestAThreadOpenMarksTheThreadAsNeedingACredential(t *testing.T) {
	t.Parallel()
	f := setup(t)
	in := map[string]any{"on": f.story.ID, "title": "A token", "text": "Create one.", "needs_credential": true}
	out, failed := f.call(t, "thread_open", in)
	if failed != "" {
		t.Fatal(failed)
	}
	out, failed = f.call(t, "thread_get", map[string]any{"id": out["id"]})
	if failed != "" {
		t.Fatal(failed)
	}
	text := out["entry_list"].([]any)[0].(map[string]any)["text"]
	if want := "Create one.\n\nNeeds a credential: the operator answers this thread, and the credential itself is never written on it."; out["needs_credential"] != true || text != want {
		t.Errorf("the mark is not read back: %v", out)
	}
	in["ask_waiver"] = []int{1}
	if _, failed = f.call(t, "thread_open", in); !strings.Contains(failed, "needs no credential") {
		t.Errorf("with ask_waiver: %q", failed)
	}
}

// S-1075, ADR-0408: thread_open's ask_waiver names the criteria the thread
// asks to waive, refused when one is not there to waive; thread_get says what
// became of each; and thread_resolve by the opener needs a reason while one is
// neither ticked nor waived.
func TestAThreadOpenNamesTheCriteriaItAsksToWaive(t *testing.T) {
	t.Parallel()
	f := setup(t)
	write := func(old, with string) {
		t.Helper()
		data, err := os.ReadFile(f.story.Path)
		if err != nil || !strings.Contains(string(data), old) {
			t.Fatalf("the fixture's story lacks %q: %v", old, err)
		}
		if err := os.WriteFile(f.story.Path, []byte(strings.Replace(string(data), old, with, 1)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("- [x] works\n", "- [x] works\n- [ ] seen by hand\n")
	open := func(ns ...int) (map[string]any, string) {
		return f.call(t, "thread_open", map[string]any{"on": f.story.ID, "title": "Waive it?", "text": "Only the host shows it.", "ask_waiver": ns})
	}
	for n, want := range map[int]string{1: "is ticked", 3: "no acceptance criterion 3"} {
		if _, failed := open(n); !strings.Contains(failed, want) {
			t.Errorf("ask_waiver %d: %q, want it refused with %q", n, failed, want)
		}
	}
	if all, err := threads.List(f.repo); err != nil || len(all) != 0 {
		t.Fatalf("a refused ask opened a thread: %d, %v", len(all), err)
	}

	type waiverAsk struct {
		Ask *struct {
			Story    string `json:"story"`
			Criteria []struct {
				N      int              `json:"n"`
				Text   string           `json:"text"`
				Ticked bool             `json:"ticked"`
				Waived *workitem.Waiver `json:"waived"`
			} `json:"criteria"`
			Unsettled []int `json:"unsettled"`
		} `json:"waiver_ask"`
	}
	read := func(out map[string]any) (v waiverAsk) {
		t.Helper()
		data, _ := json.Marshal(out)
		if err := json.Unmarshal(data, &v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	out, failed := open(2)
	if failed != "" {
		t.Fatal(failed)
	}
	id := out["id"].(string)
	if ask := read(out).Ask; ask == nil || ask.Story != f.story.ID || len(ask.Criteria) != 1 || ask.Criteria[0].N != 2 || ask.Criteria[0].Text != "seen by hand" || ask.Criteria[0].Waived != nil || !slices.Equal(ask.Unsettled, []int{2}) {
		t.Errorf("thread_open's waiver_ask: %+v", ask)
	}
	if th, err := threads.Get(f.repo, id); err != nil || !th.OpenedForOperatorAlone() {
		t.Errorf("the thread is not the operator's alone: %v", err)
	}
	if _, failed := f.call(t, "thread_resolve", map[string]any{"id": id}); !strings.Contains(failed, "criterion 2 is neither ticked nor waived") {
		t.Errorf("thread_resolve without a reason: %q", failed)
	}

	write("\ntags:", "\nwaivers:\n  - criterion: seen by hand\n    reason: only the host shows it\n    by: alex\n    at: 2026-12-28T20:00:00Z\ntags:")
	out, failed = f.call(t, "thread_get", map[string]any{"id": id})
	if ask := read(out).Ask; failed != "" || ask == nil || len(ask.Unsettled) != 0 || ask.Criteria[0].Waived == nil || ask.Criteria[0].Waived.Reason != "only the host shows it" {
		t.Errorf("thread_get once it is waived: %q %+v", failed, ask)
	}
	if _, failed := f.call(t, "thread_resolve", map[string]any{"id": id}); failed != "" {
		t.Errorf("thread_resolve once it is waived: %q", failed)
	}

	write("\n- [ ] seen by hand\n", "\n- [ ] seen by hand\n- [ ] heard too\n")
	out, failed = open(3)
	if failed != "" {
		t.Fatal(failed)
	}
	if _, failed := f.call(t, "thread_resolve", map[string]any{"id": out["id"], "reason": "I verified it after all."}); failed != "" {
		t.Errorf("thread_resolve with a reason: %q", failed)
	}

	out, failed = f.call(t, "thread_open", map[string]any{"on": f.story.ID, "title": "Which way?", "text": "?"})
	if _, has := out["waiver_ask"]; failed != "" || has {
		t.Errorf("a thread that asks no waiver: %q %v", failed, out)
	}
}

// S-0220: the orchestrator's thread_reply is logged in its activity
// document, saying whether it recommended or answered and what it cited,
// with the thread's story as its item.
func TestTheOrchestratorsThreadRepliesAreLoggedWithTheirSource(t *testing.T) {
	t.Parallel()
	type call struct{ kind, summary, items, by string }
	var got []call
	f := setupWith(t, func(o *Options) {
		o.Role = guard.RoleOrchestrate
		o.Agent = "orchestrator"
		o.Activities = func(_ context.Context, _, kind, summary string, items []string, by string) (ActivityLogged, error) {
			got = append(got, call{kind, summary, strings.Join(items, ","), by})
			return ActivityLogged{}, nil
		}
	})
	onStory, err := threads.New(f.repo, threads.NewOptions{Title: "Which first?", On: f.story.ID, Author: "alex", Text: "The CLI or the dashboard?", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	onDoc, err := threads.New(f.repo, threads.NewOptions{Title: "Is the shape final?", On: "design/system/plan.md", Author: "alex", Text: "Asking.", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	if out, failed := f.call(t, "thread_reply", map[string]any{"id": onStory.ID, "text": "The CLI.", "recommendation": true, "source": "design/system/plan.md#Shape"}); failed != "" || out["status"] != "open" {
		t.Fatalf("recommend: %v %s", out, failed)
	}
	if out, failed := f.call(t, "thread_reply", map[string]any{"id": onDoc.ID, "text": "Yes.", "source": "design/system/plan.md"}); failed != "" || out["status"] != "answered" {
		t.Fatalf("answer: %v %s", out, failed)
	}
	want := []call{
		{"orchestrator", "Recommended an answer on " + onStory.ID + ", citing design/system/plan.md § Shape", f.story.ID, "orchestrator"},
		{"orchestrator", "Answered " + onDoc.ID + ", citing design/system/plan.md", "", "orchestrator"},
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("logged\n  %+v\nwant\n  %+v", got, want)
	}
}

// ownersServer is the fixture's server as the operator's own agent runs it:
// the manifest's owner is alex, and the server's agent is agent, logging to
// logs. Its slow threshold is an hour, so that a call a loaded host makes
// slow logs no "request answered" event and logs holds only the warnings the
// tests look for (I-0329).
func ownersServer(t *testing.T, agent string, logs *bytes.Buffer, with ...func(*Options)) *fixture {
	t.Helper()
	return setupWith(t, func(o *Options) {
		o.Repo.Manifest.Owner = "alex"
		o.Agent = agent
		o.Logger = slog.New(slog.NewJSONHandler(logs, nil))
		o.Slow = time.Hour
		for _, w := range with {
			w(o)
		}
	})
}

// I-0329: under host load a thread_reply took longer than perf.Slow()'s
// 500ms, the owners' server logged it as slow, and the tests that assert it
// logged nothing failed. The owners' server takes its threshold from
// Options.Slow, an hour, never from perf.Slow(), which FLAI_SLOW_REQUEST
// can make as short as a nanosecond, so it logs none of its calls.
func TestTheOwnersServerLogsNoSlowCall(t *testing.T) {
	t.Parallel()
	var logs bytes.Buffer
	var slow time.Duration
	f := ownersServer(t, "alex", &logs, func(o *Options) { slow = o.Slow })
	if slow < time.Hour {
		t.Fatalf("the owners' server is slow after %s, so a loaded host's call logs", slow)
	}
	th, err := threads.New(f.repo, threads.NewOptions{Title: "Which library?", On: f.story.ID, Author: "claude", Text: "SDK or hand-rolled?", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	if _, failed := f.call(t, "thread_reply", map[string]any{"id": th.ID, "text": "The official Go SDK."}); failed != "" {
		t.Fatal(failed)
	}
	if logs.Len() != 0 {
		t.Errorf("logged:\n%s", logs.String())
	}
}

// digestEntries is the names of the files in the fixture's digest folder.
func (f *fixture) digestEntries(t *testing.T) []string {
	t.Helper()
	files, err := os.ReadDir(filepath.Join(f.repo.Root, "design/digest"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	var out []string
	for _, e := range files {
		out = append(out, e.Name())
	}
	return out
}

// S-0433 criteria 1 and 2: the operator's reply through thread_reply on a
// thread an agent opened is written as a digest entry at once, which the
// result names; a later answer updates that entry.
func TestAnOperatorsReplyBecomesADigestEntry(t *testing.T) {
	t.Parallel()
	var logs bytes.Buffer
	f := ownersServer(t, "alex", &logs)
	th, err := threads.New(f.repo, threads.NewOptions{Title: "Which library?", On: f.story.ID, Author: "claude", Text: "SDK or hand-rolled?", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	out, failed := f.call(t, "thread_reply", map[string]any{"id": th.ID, "text": "The official Go SDK."})
	if failed != "" {
		t.Fatal(failed)
	}
	got, _ := out["digest"].(map[string]any)
	files := f.digestEntries(t)
	if len(files) != 1 || got["id"] != "D-0001" || got["path"] != "design/digest/"+files[0] || got["action"] != "written" || got["warning"] != nil {
		t.Fatalf("digest %v, files %v", out["digest"], files)
	}
	if out["status"] != "answered" || len(out["entry_list"].([]any)) != 2 {
		t.Errorf("the reply is the thread as before: %v", out)
	}
	*f.clock = f.clock.Add(time.Minute)
	out, failed = f.call(t, "thread_reply", map[string]any{"id": th.ID, "text": "With its streaming transport."})
	if failed != "" {
		t.Fatal(failed)
	}
	if got, _ := out["digest"].(map[string]any); got["id"] != "D-0001" || got["action"] != "updated" || len(f.digestEntries(t)) != 1 {
		t.Errorf("a later answer: %v, files %v", out["digest"], f.digestEntries(t))
	}
	if logs.Len() != 0 {
		t.Errorf("logged:\n%s", logs.String())
	}
}

// S-0433 criterion 1: an agent's reply, and the operator's reply on the
// operator's own thread, write no entry, and the result has no digest.
func TestOnlyTheOperatorsAnswerBecomesADigestEntry(t *testing.T) {
	t.Parallel()
	// the operator opens the thread: claude answers it, or alex replies on
	// their own
	for _, agent := range []string{"claude", "alex"} {
		var logs bytes.Buffer
		f := ownersServer(t, agent, &logs)
		th, err := threads.New(f.repo, threads.NewOptions{Title: "Which library?", On: f.story.ID, Author: "alex", Text: "SDK or hand-rolled?", Now: t0})
		if err != nil {
			t.Fatal(err)
		}
		out, failed := f.call(t, "thread_reply", map[string]any{"id": th.ID, "text": "The official Go SDK."})
		if failed != "" {
			t.Fatal(failed)
		}
		if _, ok := out["digest"]; ok || len(f.digestEntries(t)) != 0 {
			t.Errorf("%s's reply: digest %v, files %v", agent, out["digest"], f.digestEntries(t))
		}
	}
}

// S-0433 criteria 4 and 5: an operator's answer with a secret's shape is
// saved on the thread and written to no entry; the result's digest carries
// the warning, which is logged at warn with the thread.
func TestAnOperatorsAnswerThatCannotBeWrittenOnlyWarns(t *testing.T) {
	t.Parallel()
	var logs bytes.Buffer
	f := ownersServer(t, "alex", &logs)
	th, err := threads.New(f.repo, threads.NewOptions{Title: "Which key?", On: f.story.ID, Author: "claude", Text: "Which key do I use?", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	out, failed := f.call(t, "thread_reply", map[string]any{"id": th.ID, "text": "The key is AKIAIOSFODNN7EXAMPLE."})
	if failed != "" {
		t.Fatal(failed)
	}
	got, _ := out["digest"].(map[string]any)
	warning, _ := got["warning"].(string)
	if !strings.Contains(warning, "digest.secret") || got["id"] != nil || len(f.digestEntries(t)) != 0 {
		t.Fatalf("digest %v, files %v", out["digest"], f.digestEntries(t))
	}
	if back, _ := threads.Get(f.repo, th.ID); len(back.Entries()) != 2 || back.Status != "answered" {
		t.Errorf("the answer is saved: %+v", back)
	}
	var event map[string]any
	if err := json.Unmarshal(logs.Bytes(), &event); err != nil {
		t.Fatalf("one event, got %q: %v", logs.String(), err)
	}
	if event["level"] != "WARN" || event["thread"] != th.ID || event["warning"] != warning {
		t.Errorf("logged %v", event)
	}
}

// endFixture is the server of an agent flai serve started with FLAI_STORY
// set to story, as it starts a story's agent (S-0272), and role as FLAI_ROLE,
// which flai mcp passes in Options; the test passes its deadlines. An empty
// story is a session without FLAI_STORY, as a hand-run agent's is.
func endFixture(t *testing.T, story, role string) (*fixture, *deadlines) {
	t.Helper()
	// the fixture's story is the first story of its repository, S-0001, and
	// the server trims the story it is given
	return endSetup(t, func(o *Options) { o.Story, o.Role = story, role })
}

// endSetup is the server with its options changed by with, holding its
// waits to the deadlines the test passes.
func endSetup(t *testing.T, with ...func(*Options)) (*fixture, *deadlines) {
	t.Helper()
	d := newDeadlines()
	f := setupWith(t, func(o *Options) {
		o.After = d.after
		for _, w := range with {
			w(o)
		}
	})
	if f.story.ID != "S-0001" {
		t.Fatalf("the fixture's story is %s, not S-0001", f.story.ID)
	}
	return f, d
}

// storysAgentStory is FLAI_STORY as flai serve sets it for the fixture's
// story's agent, untrimmed.
const storysAgentStory = " S-0001\n"

// storysAgent is endFixture for the fixture's story's agent, with no role.
func storysAgent(t *testing.T) (*fixture, *deadlines) {
	t.Helper()
	return endFixture(t, storysAgentStory, "")
}

// ask opens a thread on id as the agent and sets the agent's cursor after
// it, so that a wait starts with nothing behind the cursor.
func (f *fixture) ask(t *testing.T, id string) *threads.Thread {
	t.Helper()
	th, err := threads.New(f.repo, threads.NewOptions{Title: "Which way?", On: id, Author: "claude", Text: "A or B?", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	if _, failed := f.call(t, "inbox", map[string]any{}); failed != "" {
		t.Fatal(failed)
	}
	return th
}

// endsAtOnce calls wait_for_events and wants it to answer end without
// holding: no deadline is armed.
func (f *fixture) endsAtOnce(t *testing.T, d *deadlines) map[string]any {
	t.Helper()
	start := time.Now()
	out, failed := f.call(t, "wait_for_events", map[string]any{"timeout_seconds": 1800})
	if failed != "" {
		t.Fatal(failed)
	}
	if out["end"] != true || out["timed_out"] == true || time.Since(start) > 2*time.Second {
		t.Fatalf("a story's agent with only its question pending ends at once: %v after %s", out, time.Since(start))
	}
	select {
	case got := <-d.armed:
		t.Errorf("a wait told to end armed a deadline of %s", got)
	default:
	}
	return out
}

// holds calls wait_for_events and wants it to hold until its time passes,
// with end false and no why.
func (f *fixture) holds(t *testing.T, d *deadlines) {
	t.Helper()
	done := make(chan map[string]any, 1)
	go func() {
		out, _ := f.call(t, "wait_for_events", map[string]any{"timeout_seconds": 60})
		done <- out
	}()
	select {
	case <-d.armed:
	case out := <-done:
		t.Fatalf("the wait should hold, answered at once: %v", out)
	case <-time.After(5 * time.Second):
		t.Fatal("the wait never armed a deadline")
	}
	d.advance(time.Minute)
	select {
	case out := <-done:
		if out["timed_out"] != true || out["end"] != false || out["why"] != nil {
			t.Errorf("a held wait times out with end false: %v", out)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the wait never answered once its time passed")
	}
}

// S-0272: a story's agent whose story has its question open to the designer
// and no task in progress is told to end, with why naming the thread, at
// once rather than held: flai serve starts it again on the answer.
func TestWaitForEventsEndsAStorysAgentWithOnlyItsQuestionPending(t *testing.T) {
	t.Parallel()
	f, d := storysAgent(t)
	th := f.ask(t, f.story.ID)
	out := f.endsAtOnce(t, d)
	why, _ := out["why"].(string)
	if !strings.Contains(why, th.ID) || !strings.Contains(why, f.story.ID) || !strings.Contains(why, "no task in progress") {
		t.Errorf("why names the story, the thread, and the reason: %q", why)
	}
	if events, ok := out["events"].([]any); !ok || len(events) != 0 {
		t.Errorf("events is an empty list: %v", out["events"])
	}
	// the tool and the server's instructions say so
	res, err := f.cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range res.Tools {
		if tool.Name == "wait_for_events" && !strings.Contains(tool.Description, "flai serve starts it again when the question is answered") {
			t.Errorf("wait_for_events's description does not say when it ends: %s", tool.Description)
		}
	}
	if in := f.cs.InitializeResult().Instructions; !strings.Contains(in, "gets end and why from wait_for_events") {
		t.Errorf("the instructions do not say when wait_for_events ends: %s", in)
	}
}

// Events already behind the cursor come with end, so none is lost.
func TestWaitForEventsReportsWhatIsBehindTheCursorWithEnd(t *testing.T) {
	t.Parallel()
	f, d := storysAgent(t)
	f.ask(t, f.story.ID)
	*f.clock = t0.Add(10 * time.Minute)
	s := f.readyStory(t, "While it asked", t0.Add(5*time.Minute))
	out := f.endsAtOnce(t, d)
	if got := changeSummaries(out, "events"); len(got) != 1 || !strings.Contains(got[0], s.ID) {
		t.Errorf("events behind the cursor come with end: %v", got)
	}
}

// A question on one of the story's tasks counts, as serve counts it.
func TestWaitForEventsEndsOnAQuestionOnAStorysTask(t *testing.T) {
	t.Parallel()
	f, d := storysAgent(t)
	th := f.ask(t, f.task.ID)
	if why, _ := f.endsAtOnce(t, d)["why"].(string); !strings.Contains(why, th.ID) {
		t.Errorf("why names the thread on the task: %q", why)
	}
}

// A recommendation on the agent's question awaits the operator's
// confirmation and is no answer yet (ADR-0090): the agent still ends.
func TestWaitForEventsEndsWhileARecommendationAwaitsConfirmation(t *testing.T) {
	t.Parallel()
	f, d := storysAgent(t)
	th := f.ask(t, f.story.ID)
	if _, err := threads.ReplyWith(f.repo, th.ID, "orchestrator", "B.", t0.Add(time.Minute), threads.Marks{Recommendation: true}); err != nil {
		t.Fatal(err)
	}
	if why, _ := f.endsAtOnce(t, d)["why"].(string); !strings.Contains(why, th.ID) {
		t.Errorf("why names the thread: %q", why)
	}
}

// With a task of the story in progress the agent has work in hand: it holds.
func TestWaitForEventsHoldsAStorysAgentWithATaskInProgress(t *testing.T) {
	t.Parallel()
	f, d := storysAgent(t)
	for _, to := range []string{workitem.Ready, workitem.InProgress} {
		task, _ := f.repo.Get(f.task.ID)
		if _, err := f.repo.Transition(task, to, "claude", "", t0); err != nil {
			t.Fatal(err)
		}
	}
	f.ask(t, f.story.ID)
	f.holds(t, d)
}

// An answered question awaits nothing: the agent is told of the answer once,
// as a thread change (ADR-0211 §5), rather than told to end, then holds, and
// so does it once the thread is resolved.
func TestWaitForEventsHoldsOnceTheQuestionIsAnswered(t *testing.T) {
	t.Parallel()
	f, d := storysAgent(t)
	th := f.ask(t, f.story.ID)
	if _, err := threads.Reply(f.repo, th.ID, "alex", "B.", t0.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	out, failed := f.call(t, "wait_for_events", map[string]any{"timeout_seconds": 60})
	if failed != "" {
		t.Fatal(failed)
	}
	if out["end"] == true || !strings.Contains(fmt.Sprint(out["events"]), th.ID) {
		t.Fatalf("the answer comes once, as a thread event, without end: %v", out)
	}
	f.holds(t, d)
	if _, err := threads.Resolve(f.repo, th.ID, "alex", "B it is", t0.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	f.holds(t, d)
}

// Without FLAI_STORY (a hand-run agent) wait_for_events holds as before,
// whatever its threads; with a role (the planner, the orchestrator, the
// analyzer) too.
func TestWaitForEventsHoldsOutsideAStorysAgent(t *testing.T) {
	t.Parallel()
	for name, env := range map[string][2]string{"no FLAI_STORY": {"", ""}, "a role": {"S-0001", "plan"}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f, d := endFixture(t, env[0], env[1])
			f.ask(t, f.story.ID)
			f.holds(t, d)
		})
	}
}

// otherInProgress makes a second story of the fixture's epic, in progress,
// for the fixture's story to converse with.
func (f *fixture) otherInProgress(t *testing.T) *workitem.Item {
	t.Helper()
	epic, err := f.repo.Get(f.story.Parent)
	if err != nil {
		t.Fatal(err)
	}
	return storyOfEpic(t, f.repo, epic, "Other", nil, workitem.Ready, workitem.InProgress)
}

// send starts a conversation from one story to another, by the fixture's
// agent for its own story and by agent-S-nnnn for another, and sets the
// agent's cursor after it, so that a wait starts with nothing behind it.
func (f *fixture) send(t *testing.T, from, to string) *messages.Conversation {
	t.Helper()
	author := "agent-" + from
	if from == f.story.ID {
		author = "claude"
	}
	c, err := messages.Send(f.repo, messages.SendOptions{From: from, To: to, Author: author, Text: "Will you leave plan.md to me?", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	if _, failed := f.call(t, "inbox", map[string]any{}); failed != "" {
		t.Fatal(failed)
	}
	return c
}

// S-0335: a story's agent whose story's message awaits the other story's
// reply, and no task in progress, is told to end, with why naming the
// conversation and the story it waits on: flai serve starts it again on the
// reply or a new message to its story. The reply, when it comes, is an event
// and keeps the hold, so it is never swallowed by an end.
func TestWaitForEventsEndsAStorysAgentAwaitingAnotherStorysReply(t *testing.T) {
	t.Parallel()
	f, d := storysAgent(t)
	other := f.otherInProgress(t)
	c := f.send(t, f.story.ID, other.ID)
	why, _ := f.endsAtOnce(t, d)["why"].(string)
	want := f.story.ID + " has " + c.ID + " awaiting " + other.ID + "'s agent and no task in progress"
	if !strings.HasPrefix(why, want) || !strings.HasSuffix(why, "flai serve starts you again when it is answered or a new message to "+f.story.ID+" comes") {
		t.Errorf("why names the story, the conversation, the story it waits on, and when serve starts it again: %q", why)
	}
	if strings.Contains(why, "designer") {
		t.Errorf("why names no thread when none is open: %q", why)
	}

	*f.clock = t0.Add(10 * time.Minute)
	if _, err := messages.Reply(f.repo, c.ID, other.ID, "agent-"+other.ID, "Yes.", t0.Add(5*time.Minute)); err != nil {
		t.Fatal(err)
	}
	out, failed := f.call(t, "wait_for_events", map[string]any{"timeout_seconds": 60})
	if failed != "" {
		t.Fatal(failed)
	}
	if got := messageEvents(out); out["end"] != false || len(got) != 1 || got[0]["id"] != c.ID {
		t.Errorf("the reply comes as an event without end: %v", out)
	}
}

// A settled conversation awaits neither story (ADR-0154): alone, it does
// not end the wait, and beside a question to the designer, why names only
// the question.
func TestWaitForEventsCountsNoSettledConversationAsAwaitingAReply(t *testing.T) {
	t.Parallel()
	f, d := storysAgent(t)
	other := f.otherInProgress(t)
	c := f.send(t, f.story.ID, other.ID)
	if _, err := messages.ReplyWith(f.repo, c.ID, other.ID, "agent-"+other.ID, "Agreed.", t0.Add(time.Minute), messages.Marks{Settled: true}); err != nil {
		t.Fatal(err)
	}
	*f.clock = t0.Add(10 * time.Minute)
	if _, failed := f.call(t, "inbox", map[string]any{}); failed != "" {
		t.Fatal(failed)
	}
	f.holds(t, d)

	th := f.ask(t, f.story.ID)
	why, _ := f.endsAtOnce(t, d)["why"].(string)
	if want := f.story.ID + " has " + th.ID + " open to the designer and no task in progress"; !strings.HasPrefix(why, want) {
		t.Errorf("why names the thread alone:\n  %q\nwant it to start\n  %q", why, want)
	}
}

// A question to the designer and a message awaiting another story: why
// names both.
func TestWaitForEventsEndsOnAThreadAndAConversation(t *testing.T) {
	t.Parallel()
	f, d := storysAgent(t)
	other := f.otherInProgress(t)
	th := f.ask(t, f.story.ID)
	c := f.send(t, f.story.ID, other.ID)
	why, _ := f.endsAtOnce(t, d)["why"].(string)
	if want := f.story.ID + " has " + th.ID + " open to the designer and " + c.ID + " awaiting " + other.ID + "'s agent and no task in progress"; !strings.HasPrefix(why, want) {
		t.Errorf("why names the thread and the conversation:\n  %q\nwant it to start\n  %q", why, want)
	}
}

// With a task of the story in progress the agent has work in hand: it holds
// while its message awaits the other story.
func TestWaitForEventsHoldsAStorysAgentAwaitingAReplyWithATaskInProgress(t *testing.T) {
	t.Parallel()
	f, d := storysAgent(t)
	for _, to := range []string{workitem.Ready, workitem.InProgress} {
		task, _ := f.repo.Get(f.task.ID)
		if _, err := f.repo.Transition(task, to, "claude", "", t0); err != nil {
			t.Fatal(err)
		}
	}
	other := f.otherInProgress(t)
	f.send(t, f.story.ID, other.ID)
	f.holds(t, d)
}

// Without FLAI_STORY, or with a role, a conversation awaiting the other
// story does not end the wait either.
func TestWaitForEventsHoldsOutsideAStorysAgentAwaitingAReply(t *testing.T) {
	t.Parallel()
	for name, env := range map[string][2]string{"no FLAI_STORY": {"", ""}, "a role": {"S-0001", "plan"}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f, d := endFixture(t, env[0], env[1])
			other := f.otherInProgress(t)
			f.send(t, f.story.ID, other.ID)
			f.holds(t, d)
		})
	}
}

// A message to the story awaiting its own reply is work it owes: the agent
// holds, whatever else awaits others, and ends once it has replied.
func TestWaitForEventsHoldsWhileTheStoryOwesAReply(t *testing.T) {
	t.Parallel()
	f, d := storysAgent(t)
	other := f.otherInProgress(t)
	f.ask(t, f.story.ID)
	mine := f.send(t, f.story.ID, other.ID)
	owed := f.send(t, other.ID, f.story.ID)
	f.holds(t, d)
	if _, err := messages.Reply(f.repo, owed.ID, f.story.ID, "claude", "Yes.", t0); err != nil {
		t.Fatal(err)
	}
	why, _ := f.endsAtOnce(t, d)["why"].(string)
	if !strings.Contains(why, mine.ID+" awaiting "+other.ID+"'s agent, "+owed.ID+" awaiting "+other.ID+"'s agent") {
		t.Errorf("once replied, why names both conversations: %q", why)
	}
}

// notify writes a task-done notice from one story to another, as send
// writes a message, and sets the agent's cursor after it.
func (f *fixture) notify(t *testing.T, from, to string) *messages.Conversation {
	t.Helper()
	author := "agent-" + from
	if from == f.story.ID {
		author = "claude"
	}
	c, err := messages.Notify(f.repo, messages.SendOptions{From: from, To: to, Author: author, Text: "T-0001 of " + from + " changed plan.md.", About: []string{"design/system/plan.md"}, Now: t0, Notice: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, failed := f.call(t, "inbox", map[string]any{}); failed != "" {
		t.Fatal(failed)
	}
	return c
}

// ADR-0347, I-0452: a conversation whose newest entry is the story's own
// notice awaits no reply on its side, so alone it does not end the wait; a
// message of the story's own after it, or one behind it still unanswered,
// awaits the other story's reply and ends it.
func TestWaitForEventsEndsNoStorysAgentOnItsOwnNotice(t *testing.T) {
	t.Parallel()
	f, d := storysAgent(t)
	other := f.otherInProgress(t)
	c := f.notify(t, f.story.ID, other.ID)
	f.holds(t, d)
	if _, err := messages.Reply(f.repo, c.ID, f.story.ID, "claude", "Will you leave plan.md to me?", t0); err != nil {
		t.Fatal(err)
	}
	why, _ := f.endsAtOnce(t, d)["why"].(string)
	if want := f.story.ID + " has " + c.ID + " awaiting " + other.ID + "'s agent and no task in progress"; !strings.HasPrefix(why, want) {
		t.Errorf("its message after its notice awaits the other story:\n  %q\nwant it to start\n  %q", why, want)
	}

	f, d = storysAgent(t)
	other = f.otherInProgress(t)
	mine := f.send(t, f.story.ID, other.ID)
	if c := f.notify(t, f.story.ID, other.ID); c.ID != mine.ID {
		t.Fatalf("the notice went on %s, not on the open %s", c.ID, mine.ID)
	}
	why, _ = f.endsAtOnce(t, d)["why"].(string)
	if want := f.story.ID + " has " + mine.ID + " awaiting " + other.ID + "'s agent and no task in progress"; !strings.HasPrefix(why, want) {
		t.Errorf("its unanswered message behind its notice awaits the other story:\n  %q\nwant it to start\n  %q", why, want)
	}
}

// ADR-0347: on the told story's side a notice still awaits its reply, a
// message it owes: its agent holds beside its own question to the designer.
func TestWaitForEventsHoldsWhileTheStoryOwesAReplyToANotice(t *testing.T) {
	t.Parallel()
	f, d := storysAgent(t)
	other := f.otherInProgress(t)
	f.ask(t, f.story.ID)
	f.notify(t, other.ID, f.story.ID)
	f.holds(t, d)
}

// headRunner answers git rev-parse with head, as for a story branch whose
// head is head, and git for-each-ref with each of branches at head, and runs
// no other git.
type headRunner struct {
	noGitRunner
	head     string
	branches *[]string
}

func (r headRunner) Run(dir, name string, args ...string) (string, error) {
	if name == "git" && len(args) > 0 && args[0] == "rev-parse" {
		return r.head + "\n", nil
	}
	if name == "git" && len(args) > 0 && args[0] == "for-each-ref" && r.branches != nil {
		var lines []string
		for _, b := range *r.branches {
			lines = append(lines, "refs/heads/"+b+"\t\t\t\tcommit\t"+r.head)
		}
		return strings.Join(lines, "\n"), nil
	}
	return r.noGitRunner.Run(dir, name, args...)
}

// S-0398, ADR-0173: the board carries the merge queue as flai queue gives
// it: the eligible stories in order, the reasons of the others, and the
// batch and its step. Under pull-request acceptance the queue is off, with
// the reason, and lists no story.
func TestBoardToolCarriesTheMergeQueue(t *testing.T) {
	t.Parallel()
	const head = "0123456789abcdef0123456789abcdef01234567"
	var branches []string
	runner := headRunner{head: head, branches: &branches}
	f := setupWith(t, func(o *Options) { o.Runner = runner })
	toReview := func(s *workitem.Item, at time.Time) {
		t.Helper()
		if _, err := f.repo.Create(workitem.NewOptions{Type: workitem.Task, Title: "Do it", Parent: s.ID, Owner: "alex", Now: at}); err != nil {
			t.Fatal(err)
		}
		for i, st := range []string{workitem.InProgress, workitem.Review} {
			got, err := f.repo.Get(s.ID)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := f.repo.Transition(got, st, "alex", "", at.Add(time.Duration(i)*time.Minute)); err != nil {
				t.Fatal(err)
			}
		}
	}
	ready := f.readyStory(t, "Ready to land", t0)
	branches = append(branches, "story/"+ready.ID)
	toReview(ready, t0.Add(time.Hour))
	half := f.readyStory(t, "Half done", t0)
	toReview(half, t0.Add(2*time.Hour))
	body, err := os.ReadFile(half.Path)
	if err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(half.Path, []byte(strings.ReplaceAll(string(body), "- [x] works", "- [ ] works")), 0o644)
	if err := verify.SaveReport(f.repo, verify.Report{Story: ready.ID, Commit: head, Passed: true}); err != nil {
		t.Fatal(err)
	}
	state := mergequeue.StatePath(f.repo.CacheDir())
	_ = os.MkdirAll(filepath.Dir(state), 0o755)
	_ = os.WriteFile(state, []byte(`{"enqueued":[],"batch":{"stories":["`+ready.ID+`"],"step":"verify"},"outcomes":[]}`), 0o644)

	out, failed := f.call(t, "board", map[string]any{})
	if failed != "" {
		t.Fatal(failed)
	}
	q, err := mergequeue.Compute(runner, f.repo)
	if err != nil {
		t.Fatal(err)
	}
	var want any
	data, _ := json.Marshal(q)
	_ = json.Unmarshal(data, &want)
	if !reflect.DeepEqual(out["queue"], want) {
		t.Errorf("board's queue:\n%v\nwant flai queue's:\n%v", out["queue"], want)
	}
	if len(q.Eligible) != 1 || q.Eligible[0].Story != ready.ID || len(q.Ineligible) != 1 || q.Ineligible[0].Story != half.ID ||
		q.Batch == nil || q.Batch.Step != "verify" {
		t.Errorf("the fixture's queue: %+v", q)
	}
	var kinds []string
	for _, r := range q.Ineligible[0].Reasons {
		kinds = append(kinds, r.Kind)
	}
	if got := strings.Join(kinds, " "); got != "verify_missing criteria_unticked" {
		t.Errorf("reasons: %s", got)
	}
	if out["columns"] == nil || out["order"] == nil {
		t.Errorf("the board stays the board: %v", out)
	}

	f.repo.Manifest.Acceptance.Mode = "pull-request"
	out, failed = f.call(t, "board", map[string]any{})
	off, _ := out["queue"].(map[string]any)
	if failed != "" || off["off"] != true || off["off_reason"] != mergequeue.OffUnderPullRequest || len(off["eligible"].([]any)) != 0 || off["batch"] != nil {
		t.Errorf("under pull-request: %s %v", failed, out["queue"])
	}
}

// mcpOtherWorkflow is a board unlike the baseline, as workitem's tests have
// it: review is renamed acceptance-review, keeping review as its alias, and
// testing, of kind active, sits between in-progress and it (ADR-0301 §6).
const mcpOtherWorkflow = `---
title: Board
updated: 2026-11-14
status: active
states:
  - {name: backlog, kind: queue, initial: true, order: true}
  - {name: ready, kind: queue, order: true, limit: true}
  - {name: in-progress, kind: active, limit: true}
  - {name: testing, kind: active, limit: true}
  - {name: acceptance-review, kind: waiting, limit: true, aliases: [review]}
  - {name: done, kind: accepted}
  - {name: cancelled, kind: cancelled}
transitions:
  - {from: backlog, to: ready, effects: [commit]}
  - {from: ready, to: in-progress, effects: [pull]}
  - {from: in-progress, to: testing}
  - {from: testing, to: acceptance-review}
  - {from: acceptance-review, to: done, types: [epic, story], by: [acceptance], effects: [accept]}
  - {from: acceptance-review, to: done, types: [task]}
  - {from: in-progress, to: done, types: [task]}
  - {from: acceptance-review, to: in-progress, effects: [send-back]}
  - {from: in-progress, to: ready}
  - {from: ready, to: backlog}
  - {from: [backlog, ready, in-progress, testing], to: cancelled, effects: [cancel]}
  - {from: acceptance-review, to: cancelled, by: [cascade], effects: [cancel]}
  - {from: cancelled, to: backlog, effects: [reopen]}
---
`

// mcpRepoWithWorkflow is an Options change that has the server's project run
// the workflow file text in place of the baseline (ADR-0301), set before the
// server is made: setupWith(t, mcpRepoWithWorkflow(t, text)).
func mcpRepoWithWorkflow(t *testing.T, text string) func(*Options) {
	t.Helper()
	w, p := workflow.Parse("design/workflows/board.md", text)
	if p != nil {
		t.Fatalf("the test's workflow does not parse: %s", p)
	}
	return func(o *Options) { o.Repo.Workflow = &w }
}

// S-0746: item_move follows the project's workflow: it moves a story through
// testing, a state the baseline lacks, and into acceptance-review by the
// alias review, recording the state's own name; who_touches counts the story
// as open in both; and the move to done is refused in today's words.
func TestItemMoveFollowsTheProjectsWorkflow(t *testing.T) {
	t.Parallel()
	f := setupWith(t, mcpRepoWithWorkflow(t, mcpOtherWorkflow))
	for _, to := range []string{"ready", "in-progress", "done"} {
		if _, failed := f.call(t, "item_move", map[string]any{"id": f.task.ID, "to": to}); failed != "" {
			t.Fatalf("task to %s: %s", to, failed)
		}
	}
	if _, failed := f.call(t, "item_move", map[string]any{"id": f.story.ID, "to": "done"}); !strings.Contains(failed, "is a story: moving it to done is acceptance, which only the operator does") {
		t.Errorf("a story in progress to done: %q", failed)
	}
	for _, c := range []struct{ to, status string }{{"testing", "testing"}, {"review", "acceptance-review"}} {
		out, failed := f.call(t, "item_move", map[string]any{"id": f.story.ID, "to": c.to})
		if failed != "" || out["status"] != c.status {
			t.Fatalf("story to %s: %v %s", c.to, out, failed)
		}
		who, _ := f.call(t, "who_touches", map[string]any{"path": "flai/internal/mcpserver/server.go"})
		if items := who["items"].([]any); len(items) != 1 || items[0].(map[string]any)["id"] != f.story.ID {
			t.Errorf("who_touches with the story in %s: %v", c.status, who)
		}
	}
	if story, _ := f.repo.Get(f.story.ID); story.Transitions[len(story.Transitions)-1].To != "acceptance-review" {
		t.Errorf("a move by an alias records the state's name: %+v", story.Transitions)
	}
	_, failed := f.call(t, "item_move", map[string]any{"id": f.story.ID, "to": "done"})
	if want := f.story.ID + " is a story: moving it to done is acceptance, which only the operator does (flai accept, or the dashboard); move it to review and say what is ready"; failed != want {
		t.Errorf("a story in acceptance-review to done: %q, want %q", failed, want)
	}
	if _, failed := f.call(t, "item_move", map[string]any{"id": f.story.Parent, "to": "done"}); !strings.Contains(failed, "is an epic: moving it to done is acceptance, which only the operator does") {
		t.Errorf("an epic to done: %q", failed)
	}
	if story, _ := f.repo.Get(f.story.ID); story.Status != "acceptance-review" {
		t.Errorf("a refused move changes nothing: %s", story.Status)
	}
}

// S-0746: item_move refuses a transition whose by leaves its caller out,
// naming the transition and who may make it, and changes nothing: the
// story's agent a move only the operator makes, and a strategic role one
// only the story's agent makes.
func TestItemMoveRefusesATransitionItsCallerMayNotMake(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, by string
		as       func(*Options)
		want     string
	}{
		{"the story's agent", "operator", nil, ": only the operator may move an item from in-progress to testing: ask the operator to make it"},
		{"the orchestrator", "agent", asRole(guard.RoleOrchestrate), ": only the story's agent may move an item from in-progress to testing: ask the story's agent to make it"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			text := strings.Replace(mcpOtherWorkflow, "{from: in-progress, to: testing}", "{from: in-progress, to: testing, by: ["+c.by+"]}", 1)
			with := []func(*Options){mcpRepoWithWorkflow(t, text)}
			if c.as != nil {
				with = append(with, c.as)
			}
			f := setupWith(t, func(o *Options) {
				for _, w := range with {
					w(o)
				}
			})
			_, failed := f.call(t, "item_move", map[string]any{"id": f.story.ID, "to": "testing"})
			if failed != f.story.ID+c.want {
				t.Errorf("got %q, want %q", failed, f.story.ID+c.want)
			}
			if story, _ := f.repo.Get(f.story.ID); story.Status != workitem.InProgress {
				t.Errorf("a refused move changes nothing: %s", story.Status)
			}
		})
	}
}

// S-0810, ADR-0312: item_move checks the story's kluster namespace where
// the move's transition names kluster-verified, at the rule's severity, and
// nowhere else: no longer on every move into a state of kind waiting. A
// cluster that is not there, or its host action off, never holds a story
// (ADR-0312 §5).
func TestItemMoveChecksTheKlusterNamespaceWhereTheTransitionNamesIt(t *testing.T) {
	t.Parallel()
	warned := strings.Replace(mcpOtherWorkflow, "{from: testing, to: acceptance-review}", "{from: testing, to: acceptance-review, rules: [kluster-verified]}", 1)
	refused := strings.Replace(mcpOtherWorkflow, "{from: in-progress, to: testing}", "{from: in-progress, to: testing, rules: [{rule: kluster-verified, severity: refuse}]}", 1)
	for _, c := range []struct {
		name, workflow string
		cluster, on    bool
		warnsAt        string // the state whose move warns of the namespace, empty for none
		refused        bool   // the move to testing is refused
	}{
		{"no transition names it", mcpOtherWorkflow, true, true, "", false},
		{"the move to acceptance-review names it", warned, true, true, "acceptance-review", false},
		{"the move to testing refuses without it", refused, true, true, "", true},
		{"no cluster configured", refused, false, true, "", false},
		{"the kluster host action off", refused, true, false, "", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			git := &moveKlusterGit{head: moveKlusterC2}
			flow := mcpRepoWithWorkflow(t, c.workflow)
			f := setupWith(t, func(o *Options) {
				flow(o)
				o.Runner, o.HostAction = git, moveKlusterActions(c.on)
			})
			id := f.story.ID
			git.story = id
			if c.cluster {
				f.repo.Manifest.Kluster = &manifest.Kluster{Deploy: []string{"scripts/kluster-deploy.sh"}}
			}
			ns, _ := kluster.StoryNamespace(id)
			for _, to := range []string{"testing", "acceptance-review"} {
				out, failed := f.call(t, "item_move", map[string]any{"id": id, "to": to})
				if to == "testing" && c.refused {
					want := "rule: " + id + "'s namespace " + ns + " is not deployed at the head " + moveKlusterC2[:12] + ": no deploy of it is recorded; deploy it at the head with flai kluster deploy " + id + " --job, or the MCP tool kluster_deploy"
					if !strings.HasPrefix(failed, want) || !strings.HasSuffix(failed, ", then move it again (ADR-0312)") {
						t.Errorf("the move to testing must be refused with %q: %v %q", want, out, failed)
					}
					if it, _ := f.repo.Get(id); it.Status != workitem.InProgress {
						t.Errorf("a refused move changes nothing: %s", it.Status)
					}
					return
				}
				if failed != "" || out["status"] != to {
					t.Fatalf("the move to %s must go through: %v %s", to, out, failed)
				}
				var namespace []string
				for _, w := range moveKlusterStrings(out["warnings"]) {
					if strings.Contains(w, "namespace") {
						namespace = append(namespace, w)
					}
				}
				if warns := to == c.warnsAt; warns != (len(namespace) == 1 && strings.Contains(namespace[0], "The move is made all the same")) || !warns && len(namespace) != 0 {
					t.Errorf("the move to %s: %q, want a warning of the namespace: %v", to, namespace, warns)
				}
			}
		})
	}
}
