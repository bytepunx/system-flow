package mcpserver

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/itemedit"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/sendback"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// S-0103: stories are created and edited over MCP with their agent: the
// project's default filled in, what is given winning, and an edit that
// replaces or removes it; a stale hash is refused, not overwritten. An agent
// that names a provider is refused by both, naming the harness setting, and
// an empty provider is none (ADR-0369).
func TestItemNewAndEditCarryTheAgent(t *testing.T) {
	t.Parallel()
	f := setupWith(t, onHost(t))
	f.repo.Manifest.Agent = &manifest.Agent{Harness: "claude-code", Model: "claude-opus-5-5", Config: map[string]string{"effort": "high"}}
	if _, failed := f.call(t, "item_new", map[string]any{"type": "story", "title": "Through a gateway", "agent": map[string]any{"provider": "litellm"}}); !strings.Contains(failed, "agent.provider litellm: an agent's provider is retired (ADR-0369)") ||
		!strings.Contains(failed, "flai serve agent harness <name> --api <api> --base-url <url> --key-env <variable>") {
		t.Errorf("item_new with a provider: %q", failed)
	}
	if items, _ := f.repo.List(false); slices.ContainsFunc(items, func(it *workitem.Item) bool { return it.Title == "Through a gateway" }) {
		t.Error("a refused item_new creates nothing")
	}

	out, failed := f.call(t, "item_new", map[string]any{"type": "story", "title": "From an agent", "agent": map[string]any{"model": "claude-sonnet-5", "provider": ""}, "body": "## Goal\n\nSomething.\n\n## Acceptance criteria\n- [ ] it works\n\n## Tasks\n\n## Notes\n"})
	if failed != "" {
		t.Fatal(failed)
	}
	id := out["id"].(string)
	agent := out["agent"].(map[string]any)
	if agent["harness"] != "claude-code" || agent["model"] != "claude-sonnet-5" || agent["provider"] != nil || agent["config"].(map[string]any)["effort"] != "high" {
		t.Errorf("created with: %v", agent)
	}
	if !strings.Contains(out["body"].(string), "Something.") {
		t.Errorf("body: %v", out["body"])
	}

	got, _ := f.call(t, "item_get", map[string]any{"id": id})
	hash := got["hash"].(string)
	if got["default_agent"].(map[string]any)["model"] != "claude-opus-5-5" || len(hash) != 64 {
		t.Errorf("item_get: %v", got)
	}
	if _, failed := f.call(t, "item_edit", map[string]any{"id": id, "hash": hash, "agent": map[string]any{"harness": "opencode", "provider": "openrouter"}}); !strings.Contains(failed, "agent.provider openrouter: an agent's provider is retired (ADR-0369)") ||
		!strings.Contains(failed, "flai serve agent harness opencode --api <api>") {
		t.Errorf("item_edit with a provider: %q", failed)
	}
	ed, failed := f.call(t, "item_edit", map[string]any{"id": id, "hash": hash, "agent": map[string]any{"harness": "opencode", "model": "gpt-5.1", "provider": ""}})
	if failed != "" || strings.Join(toStrings(ed["changed"]), ",") != "agent" {
		t.Fatalf("replace: %v %s", ed, failed)
	}
	got, _ = f.call(t, "item_get", map[string]any{"id": id})
	if a := got["agent"].(map[string]any); a["harness"] != "opencode" || a["provider"] != nil || a["config"] != nil {
		t.Errorf("replaced exactly: %v", a)
	}
	if _, failed := f.call(t, "item_edit", map[string]any{"id": id, "hash": hash, "title": "Stale"}); !strings.Contains(failed, "changed") {
		t.Errorf("a stale hash: %q", failed)
	}
	if ed, failed := f.call(t, "item_edit", map[string]any{"id": id, "clear_agent": true}); failed != "" || strings.Join(toStrings(ed["changed"]), ",") != "agent" {
		t.Errorf("clear: %v %s", ed, failed)
	}
	if got, _ := f.call(t, "item_get", map[string]any{"id": id}); got["agent"] != nil {
		t.Errorf("cleared: %v", got["agent"])
	}
	if _, failed := f.call(t, "item_edit", map[string]any{"id": id}); !strings.Contains(failed, "nothing to change") {
		t.Errorf("empty edit: %q", failed)
	}
	if _, failed := f.call(t, "item_new", map[string]any{"type": "epic", "title": "E", "agent": map[string]any{"model": "x"}}); !strings.Contains(failed, "only a story carries an agent") {
		t.Errorf("an epic's agent: %q", failed)
	}
}

func toStrings(v any) []string {
	var out []string
	for _, x := range v.([]any) {
		out = append(out, x.(string))
	}
	return out
}

// S-0130: item_edit sets a story's after:, which item_get shows, refuses a
// story that does not exist, and an empty list removes it.
func TestItemEditSetsAndClearsAfter(t *testing.T) {
	t.Parallel()
	f := setup(t)
	later := f.readyStory(t, "Later", t0)
	ed, failed := f.call(t, "item_edit", map[string]any{"id": later.ID, "after": []string{f.story.ID}})
	if failed != "" || strings.Join(toStrings(ed["changed"]), ",") != "after" {
		t.Fatalf("set: %v %s", ed, failed)
	}
	if got, _ := f.call(t, "item_get", map[string]any{"id": later.ID}); strings.Join(toStrings(got["after"]), ",") != f.story.ID {
		t.Errorf("item_get: %v", got["after"])
	}
	if _, failed := f.call(t, "item_edit", map[string]any{"id": later.ID, "after": []string{"S-0999"}}); !strings.Contains(failed, "S-0999, which does not exist") {
		t.Errorf("a missing story: %q", failed)
	}
	if ed, failed := f.call(t, "item_edit", map[string]any{"id": later.ID, "after": []string{}}); failed != "" || strings.Join(toStrings(ed["changed"]), ",") != "after" {
		t.Errorf("clear: %v %s", ed, failed)
	}
	if got, _ := f.call(t, "item_get", map[string]any{"id": later.ID}); got["after"] != nil {
		t.Errorf("cleared: %v", got["after"])
	}
}

// S-0176: item_new and item_edit set a task's after, the tasks of its own
// story it waits for. A creation or an edit whose entry names no task, a task
// of another story, or forms a cycle is refused with the check's finding, and
// a refused creation leaves nothing; item_new sets a story's after too.
func TestItemNewAndEditSetATasksAfter(t *testing.T) {
	t.Parallel()
	f := setup(t)
	out, failed := f.call(t, "item_new", map[string]any{"type": "task", "title": "Second", "parent": f.story.ID, "after": []string{"t-1"}})
	if failed != "" || strings.Join(toStrings(out["after"]), ",") != f.task.ID {
		t.Fatalf("new task: %v %s", out, failed)
	}
	second := out["id"].(string)
	if _, failed := f.call(t, "item_new", map[string]any{"type": "task", "title": "Bad", "parent": f.story.ID, "after": []string{"T-0009"}}); !strings.Contains(failed, "task.after: after names T-0009, which does not exist") {
		t.Errorf("a task that does not exist: %q", failed)
	}
	if _, err := f.repo.Get("T-0003"); err == nil {
		t.Error("a refused creation leaves nothing behind")
	}
	other := f.readyStory(t, "Other", t0)
	out, failed = f.call(t, "item_new", map[string]any{"type": "task", "title": "Elsewhere", "parent": other.ID})
	if failed != "" {
		t.Fatal(failed)
	}
	elsewhere := out["id"].(string)
	if _, failed := f.call(t, "item_new", map[string]any{"type": "task", "title": "Bad", "parent": f.story.ID, "after": []string{elsewhere}}); !strings.Contains(failed, "a task of "+other.ID) {
		t.Errorf("a task of another story: %q", failed)
	}
	if _, failed := f.call(t, "item_new", map[string]any{"type": "task", "title": "Bad", "parent": f.story.ID, "after": []string{other.ID}}); !strings.Contains(failed, "name tasks of the same story") {
		t.Errorf("a story in a task's after: %q", failed)
	}

	if _, failed := f.call(t, "item_edit", map[string]any{"id": f.task.ID, "after": []string{second}}); !strings.Contains(failed, "after forms a cycle, "+f.task.ID+" waits for "+second+" waits for "+f.task.ID) {
		t.Errorf("a cycle: %q", failed)
	}
	if ed, failed := f.call(t, "item_edit", map[string]any{"id": second, "after": []string{}}); failed != "" || strings.Join(toStrings(ed["changed"]), ",") != "after" {
		t.Errorf("clear: %v %s", ed, failed)
	}
	if ed, failed := f.call(t, "item_edit", map[string]any{"id": f.task.ID, "after": []string{second}}); failed != "" || strings.Join(toStrings(ed["changed"]), ",") != "after" {
		t.Errorf("set: %v %s", ed, failed)
	}
	if got, _ := f.call(t, "item_get", map[string]any{"id": f.task.ID}); strings.Join(toStrings(got["after"]), ",") != second || got["plan"] != nil {
		t.Errorf("item_get: %v %v", got["after"], got["plan"])
	}
	// the story's plan: the first task waits for the second, which waits for none
	got, _ := f.call(t, "item_get", map[string]any{"id": f.story.ID})
	plan, _ := got["plan"].(map[string]any)
	if tasks, _ := plan["tasks"].([]any); len(tasks) != 2 || tasks[0].(map[string]any)["state"] != "waiting" || strings.Join(toStrings(tasks[0].(map[string]any)["waiting_for"]), ",") != second {
		t.Errorf("item_get's plan: %v", plan)
	}
	if layers, _ := plan["layers"].([]any); len(layers) != 2 || strings.Join(toStrings(layers[0]), ",") != second || strings.Join(toStrings(layers[1]), ",") != f.task.ID {
		t.Errorf("item_get's layers: %v", plan["layers"])
	}

	out, failed = f.call(t, "item_new", map[string]any{"type": "story", "title": "Later", "after": []string{other.ID}})
	if failed != "" || strings.Join(toStrings(out["after"]), ",") != other.ID {
		t.Errorf("new story: %v %s", out, failed)
	}
}

// S-0135: item_new and item_edit set a story's or epic's topics, item_get
// shows them, a task is refused them, and an empty list removes them.
func TestItemNewAndEditCarryTopics(t *testing.T) {
	t.Parallel()
	f := setup(t)
	out, failed := f.call(t, "item_new", map[string]any{"type": "epic", "title": "Logs", "topics": []string{"logging"}})
	if failed != "" || strings.Join(toStrings(out["topics"]), ",") != "logging" {
		t.Fatalf("new epic: %v %s", out, failed)
	}
	ed, failed := f.call(t, "item_edit", map[string]any{"id": f.story.ID, "topics": []string{"release", "logging"}})
	if failed != "" || strings.Join(toStrings(ed["changed"]), ",") != "topics" {
		t.Fatalf("set: %v %s", ed, failed)
	}
	if got, _ := f.call(t, "item_get", map[string]any{"id": f.story.ID}); strings.Join(toStrings(got["topics"]), ",") != "release,logging" {
		t.Errorf("item_get: %v", got["topics"])
	}
	if _, failed := f.call(t, "item_edit", map[string]any{"id": f.story.ID, "topics": []string{"not one"}}); !strings.Contains(failed, "one word") {
		t.Errorf("two words: %q", failed)
	}
	if _, failed := f.call(t, "item_new", map[string]any{"type": "task", "title": "T", "parent": f.story.ID, "topics": []string{"logging"}}); !strings.Contains(failed, "stories and epics") {
		t.Errorf("a task's topics: %q", failed)
	}
	if ed, failed := f.call(t, "item_edit", map[string]any{"id": f.story.ID, "topics": []string{}}); failed != "" || strings.Join(toStrings(ed["changed"]), ",") != "topics" {
		t.Errorf("clear: %v %s", ed, failed)
	}
	if got, _ := f.call(t, "item_get", map[string]any{"id": f.story.ID}); got["topics"] != nil {
		t.Errorf("cleared: %v", got["topics"])
	}
}

// I-0071: item_edit and item_new take a touch that starts with a dot, which
// item_get shows, and refuse one that leaves the repository.
func TestItemEditAndNewTakeATouchStartingWithADot(t *testing.T) {
	t.Parallel()
	f := setup(t)
	ed, failed := f.call(t, "item_edit", map[string]any{"id": f.story.ID, "touches": []string{".claude/agents/planner.md"}})
	if failed != "" || strings.Join(toStrings(ed["changed"]), ",") != "touches" {
		t.Fatalf("set: %v %s", ed, failed)
	}
	if got, _ := f.call(t, "item_get", map[string]any{"id": f.story.ID}); strings.Join(toStrings(got["touches"]), ",") != ".claude/agents/planner.md" {
		t.Errorf("item_get: %v", got["touches"])
	}
	if _, failed := f.call(t, "item_edit", map[string]any{"id": f.story.ID, "touches": []string{"../x"}}); !strings.Contains(failed, "give a repository path or component name") {
		t.Errorf("a touch outside the repository: %q", failed)
	}
	out, failed := f.call(t, "item_new", map[string]any{"type": "task", "title": "Dotted", "parent": f.story.ID, "touches": []string{".github/workflows/"}})
	if failed != "" || strings.Join(toStrings(out["touches"]), ",") != ".github/workflows" {
		t.Errorf("new task: %v %s", out, failed)
	}
	if _, failed := f.call(t, "item_new", map[string]any{"type": "task", "title": "Outside", "parent": f.story.ID, "touches": []string{"a/../../b"}}); !strings.Contains(failed, "climbs out of the repository") {
		t.Errorf("a new task outside the repository: %q", failed)
	}
}

// S-0468: item_new and item_edit refuse a task a folder of the tree holding
// files, writing nothing, with the folder, its file count, and what to do
// instead as the tool's error; a file is taken (ADR-0188).
func TestItemNewAndEditRefuseATaskAFolderTouch(t *testing.T) {
	t.Parallel()
	f := setup(t)
	const refusal = "touch design/system is a folder holding 1 file: a task takes no folder touch (ADR-0188); name the files the task changes, or leave the folder to the story's touches with a ### Planning note"
	if _, failed := f.call(t, "item_new", map[string]any{"type": "task", "title": "Folder", "parent": f.story.ID, "touches": []string{"design/system"}}); !strings.Contains(failed, "T-0002's "+refusal) {
		t.Errorf("item_new: %q", failed)
	}
	if items, err := f.repo.List(false); err != nil || len(items) != 3 {
		t.Errorf("item_new wrote nothing: %d items, %v", len(items), err)
	}
	before, err := os.ReadFile(f.task.Path)
	if err != nil {
		t.Fatal(err)
	}
	if _, failed := f.call(t, "item_edit", map[string]any{"id": f.task.ID, "touches": []string{"design/system/plan.md", "design/system"}}); !strings.Contains(failed, f.task.ID+"'s "+refusal) {
		t.Errorf("item_edit: %q", failed)
	}
	if after, _ := os.ReadFile(f.task.Path); string(after) != string(before) {
		t.Errorf("item_edit wrote nothing:\n%s", after)
	}
	if ed, failed := f.call(t, "item_edit", map[string]any{"id": f.task.ID, "touches": []string{"design/system/plan.md"}}); failed != "" || strings.Join(toStrings(ed["changed"]), ",") != "touches" {
		t.Errorf("a file is taken: %v %s", ed, failed)
	}
}

// S-0468: item_new and item_edit by an agent named planner-S-0001 refuse a
// story a folder touch its Planning note does not name, writing nothing,
// with the folder, its file count, and the note that admits it as the
// tool's error; the note in the body given, or in the same call's body,
// admits it, and a file is taken with the template's body (ADR-0188).
func TestItemNewAndEditHoldThePlannersStoryFolderTouchToItsNote(t *testing.T) {
	t.Parallel()
	f := setupWith(t, func(o *Options) { o.Agent = "planner-S-0001" })
	const goal = "## Goal\n\nHold the planner's folder touches to a note.\n\n## Acceptance criteria\n\n- [ ] A folder touch needs its note.\n\n## Tasks\n\n## Notes\n\n"
	const note = "### Planning\n\n`design/system` because each design change adds a file there.\n"
	const refusal = "touch design/system is a folder holding 1 file: the planner's folder touch on a story needs the story's Planning note to name it (ADR-0188); name the files the story changes, or name design/system under ### Planning in the story's Notes with why files may be added there"
	story := func(touches []string, body string) map[string]any {
		return map[string]any{"type": "story", "title": "Planned", "parent": "E-0001", "draft": true, "touches": touches, "body": body}
	}
	if _, failed := f.call(t, "item_new", story([]string{"design/system"}, goal+"None.\n")); !strings.Contains(failed, "S-0002's "+refusal) {
		t.Errorf("item_new without the note: %q", failed)
	}
	if _, failed := f.call(t, "item_new", map[string]any{"type": "story", "title": "Template", "draft": true, "touches": []string{"design/system"}}); !strings.Contains(failed, "S-0002's "+refusal) {
		t.Errorf("item_new with the template's body: %q", failed)
	}
	if items, err := f.repo.List(false); err != nil || len(items) != 3 {
		t.Errorf("item_new wrote nothing: %d items, %v", len(items), err)
	}
	if _, failed := f.call(t, "item_new", map[string]any{"type": "story", "title": "Template", "draft": true, "touches": []string{"design/system/plan.md"}}); failed != "" {
		t.Errorf("a file is taken with the template's body: %s", failed)
	}
	if got, failed := f.call(t, "item_new", story([]string{"design/system"}, goal+note)); failed != "" || got["id"] != "S-0003" {
		t.Errorf("the note admits the folder: %v %s", got, failed)
	}

	before, err := os.ReadFile(f.story.Path)
	if err != nil {
		t.Fatal(err)
	}
	if _, failed := f.call(t, "item_edit", map[string]any{"id": f.story.ID, "touches": []string{"flai/internal/mcpserver", "design/system"}}); !strings.Contains(failed, f.story.ID+"'s "+refusal) {
		t.Errorf("item_edit without the note: %q", failed)
	}
	if after, _ := os.ReadFile(f.story.Path); string(after) != string(before) {
		t.Errorf("item_edit wrote nothing:\n%s", after)
	}
	it, err := f.repo.Get(f.story.ID)
	if err != nil {
		t.Fatal(err)
	}
	body := it.Body[strings.Index(it.Body, "\n## ")+1:] // below the heading
	body = strings.TrimSpace(body) + "\n\n" + note
	if ed, failed := f.call(t, "item_edit", map[string]any{"id": f.story.ID, "body": body, "touches": []string{"flai/internal/mcpserver", "design/system"}}); failed != "" || !slices.Contains(toStrings(ed["changed"]), "touches") {
		t.Errorf("the note in the same call admits the folder: %v %s", ed, failed)
	}
}

// S-0199: item_new makes a story a draft, which item_get shows, and refuses a
// draft of anything else; item_move refuses a draft story to ready, since
// finalizing is the operator's, and so does item_edit's draft false.
func TestADraftStoryIsMadeButNotFinalizedByAnAgent(t *testing.T) {
	t.Parallel()
	f := setup(t)
	out, failed := f.call(t, "item_new", map[string]any{"type": "story", "title": "Drafted", "draft": true, "body": "## Goal\n\nx\n\n## Acceptance criteria\n- [ ] it works\n\n## Tasks\n\n## Notes\n"})
	if failed != "" || out["draft"] != true {
		t.Fatalf("new draft: %v %s", out, failed)
	}
	id := out["id"].(string)
	for typ, parent := range map[string]string{"epic": "", "task": f.story.ID} {
		if _, failed := f.call(t, "item_new", map[string]any{"type": typ, "title": "Not a story", "parent": parent, "draft": true}); !strings.Contains(failed, "only a story is a draft") {
			t.Errorf("a draft %s: %q", typ, failed)
		}
	}
	if _, failed := f.call(t, "item_move", map[string]any{"id": id, "to": "ready"}); !strings.Contains(failed, id+" is a draft") || !strings.Contains(failed, "operator's") {
		t.Errorf("a draft to ready: %q", failed)
	}
	if _, failed := f.call(t, "item_edit", map[string]any{"id": id, "draft": false}); !strings.Contains(failed, "operator's") {
		t.Errorf("finalized by an agent: %q", failed)
	}
	if got, _ := f.call(t, "item_get", map[string]any{"id": id}); got["status"] != "backlog" || got["draft"] != true {
		t.Errorf("still a backlog draft: %v %v", got["status"], got["draft"])
	}
	plain, failed := f.call(t, "item_new", map[string]any{"type": "story", "title": "Plain"})
	if failed != "" || plain["draft"] != nil {
		t.Fatalf("new story: %v %s", plain, failed)
	}
	if ed, failed := f.call(t, "item_edit", map[string]any{"id": plain["id"], "draft": true}); failed != "" || strings.Join(toStrings(ed["changed"]), ",") != "draft" {
		t.Errorf("made a draft: %v %s", ed, failed)
	}
	if _, failed := f.call(t, "item_edit", map[string]any{"id": f.story.ID, "draft": true}); !strings.Contains(failed, "only a story in the backlog") {
		t.Errorf("an in-progress story made a draft: %q", failed)
	}
}

// S-0209: item_new with a body is checked as flai story new --body-stdin is,
// so a story the planner writes passes flai check --strict and the markdown
// lint before it is kept. One that leaves out a section, or that the lint
// rejects, is refused with the findings and leaves nothing: no file, and its
// epic as it was. A clean one is kept and listed in its epic.
func TestItemNewWithABodyIsChecked(t *testing.T) {
	t.Parallel()
	f := setup(t)
	f.lintAsThisProjectDoes(t)
	epic, err := f.repo.Get(f.story.Parent)
	if err != nil {
		t.Fatal(err)
	}
	epicWas, _ := os.ReadFile(epic.Path)
	stories := func() string {
		entries, _ := os.ReadDir(filepath.Join(f.repo.Root, "wip/kanban/stories"))
		names := make([]string, len(entries))
		for i, e := range entries {
			names[i] = e.Name()
		}
		return strings.Join(names, " ")
	}
	storiesWere := stories()
	for name, c := range map[string]struct{ body, want string }{
		"a missing section": {"## Goal\n\nx\n\n## Acceptance criteria\n\n- [ ] it works\n\n## Notes\n", `item.heading: body is missing the "## Tasks" section`},
		"a lint finding":    {"## Goal\n\nx\n\n#### Too deep\n\n## Acceptance criteria\n\n- [ ] it works\n\n## Tasks\n\n## Notes\n", "markdown.MD001"},
	} {
		_, failed := f.call(t, "item_new", map[string]any{"type": "story", "title": "Planned", "parent": epic.ID, "draft": true, "body": c.body})
		if !strings.Contains(failed, c.want) || !strings.Contains(failed, "nothing was created") {
			t.Errorf("%s: refused with %q", name, failed)
		}
		if got := stories(); got != storiesWere {
			t.Errorf("%s: a refused story leaves nothing: %s", name, got)
		}
		if got, _ := os.ReadFile(epic.Path); string(got) != string(epicWas) {
			t.Errorf("%s: the epic changed:\n%s", name, got)
		}
	}
	out, failed := f.call(t, "item_new", map[string]any{"type": "story", "title": "Planned", "parent": epic.ID, "draft": true, "body": "## Goal\n\nx\n\n## Acceptance criteria\n\n- [ ] it works\n\n## Tasks\n\n## Notes\n"})
	if failed != "" {
		t.Fatalf("a clean story: %s", failed)
	}
	if got, _ := os.ReadFile(epic.Path); !strings.Contains(string(got), out["id"].(string)) {
		t.Errorf("the epic lists the kept story:\n%s", got)
	}
}

// lintAsThisProjectDoes gives the fixture the lint this project runs, in
// short: a front matter title is not a heading.
func (f *fixture) lintAsThisProjectDoes(t *testing.T) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(f.repo.Root, ".markdownlint.yaml"), []byte("default: true\nMD013: false\nMD025:\n  front_matter_title: \"\"\nMD041: false\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// S-0255: a task the planner writes over item_new with a body is checked as
// a story's is (S-0209). One the lint rejects, here a list indented one
// space, or that leaves out a section, is refused with the finding and
// leaves nothing: no task file, and its story as it was. One with its work,
// what done means, a nature, tags, touches, and after its sibling is kept as
// written and listed in its story.
func TestItemNewWithABodyChecksAStorysTask(t *testing.T) {
	t.Parallel()
	f := setup(t)
	f.lintAsThisProjectDoes(t)
	storyWas, _ := os.ReadFile(f.story.Path)
	tasks := func() string {
		entries, _ := os.ReadDir(filepath.Join(f.repo.Root, "wip/kanban/tasks"))
		names := make([]string, len(entries))
		for i, e := range entries {
			names[i] = e.Name()
		}
		return strings.Join(names, " ")
	}
	tasksWere := tasks()
	clean := "## Work\n\nTest the guard.\n\n## Done when\n\n- The test fails without the rule.\n\n## Notes\n\nNone.\n"
	task := func(body string) map[string]any {
		return map[string]any{"type": "task", "title": "Test the guard", "parent": f.story.ID, "nature": "improvement",
			"tags": []string{"planner"}, "touches": []string{"flai/internal/guard"}, "body": body}
	}
	// no after, so that it is the body alone that has the task checked
	for name, c := range map[string]struct{ body, want string }{
		"a lint finding":    {strings.ReplaceAll(clean, "\n- ", "\n - "), "markdown.MD007"},
		"a missing section": {"## Work\n\nTest the guard.\n\n## Notes\n\nNone.\n", `item.heading: body is missing the "## Done when" section`},
	} {
		_, failed := f.call(t, "item_new", task(c.body))
		if !strings.Contains(failed, c.want) || !strings.Contains(failed, "nothing was created") {
			t.Errorf("%s: refused with %q", name, failed)
		}
		if got := tasks(); got != tasksWere {
			t.Errorf("%s: a refused task leaves nothing: %s", name, got)
		}
		if got, _ := os.ReadFile(f.story.Path); string(got) != string(storyWas) {
			t.Errorf("%s: the story changed:\n%s", name, got)
		}
	}
	kept := task(clean)
	kept["after"] = []string{f.task.ID}
	out, failed := f.call(t, "item_new", kept)
	if failed != "" {
		t.Fatalf("a clean task: %s", failed)
	}
	id := out["id"].(string)
	if out["parent"] != f.story.ID || out["nature"] != "improvement" || strings.Join(toStrings(out["tags"]), ",") != "planner" ||
		strings.Join(toStrings(out["touches"]), ",") != "flai/internal/guard" || strings.Join(toStrings(out["after"]), ",") != f.task.ID {
		t.Errorf("kept as written: %v", out)
	}
	if !strings.Contains(out["body"].(string), "## Done when\n\n- The test fails without the rule.") {
		t.Errorf("the body is the planner's:\n%s", out["body"])
	}
	if got, _ := os.ReadFile(f.story.Path); !strings.Contains(string(got), id) {
		t.Errorf("the story lists the kept task:\n%s", got)
	}
}

// S-0199: item_edit sets, removes one key of, replaces, and clears a cost of
// delay and a forecast, each stamped with the agent and the time; a cost of
// delay's inputs and value each carry the stamp (ADR-0080).
func TestItemEditSetsAndClearsCostOfDelayAndForecast(t *testing.T) {
	t.Parallel()
	f := setup(t)
	at := f.clock.UTC().Format(workitem.TimeFormat)
	planning := func(key string) map[string]any {
		t.Helper()
		got, _ := f.call(t, "item_get", map[string]any{"id": f.story.ID})
		v, _ := got[key].(map[string]any)
		return v
	}
	edit := func(args map[string]any, want string) {
		t.Helper()
		args["id"] = f.story.ID
		ed, failed := f.call(t, "item_edit", args)
		if failed != "" || strings.Join(toStrings(ed["changed"]), ",") != want {
			t.Fatalf("%v: %v %s", args, ed, failed)
		}
	}

	edit(map[string]any{"cost_of_delay": map[string]any{"revenue_per_week": 1200.5, "penalty_per_week": 300, "time_lost_per_cycle": "4h", "value": 2000}}, "cost_of_delay")
	got, _ := f.call(t, "item_get", map[string]any{"id": f.story.ID})
	c := got["cost_of_delay"].(map[string]any)
	in := c["inputs"].(map[string]any)
	if in["revenue_per_week"] != 1200.5 || in["penalty_per_week"] != 300.0 || in["time_lost_per_cycle"] != "4h" || c["value"] != 2000.0 || c["by"] != "claude" || c["at"] != at || in["by"] != "claude" || in["at"] != at || got["currency"] != "USD" {
		t.Errorf("set: %v, currency %v", c, got["currency"])
	}
	edit(map[string]any{"cost_of_delay": map[string]any{"time_lost_per_cycle": ""}}, "cost_of_delay")
	if in := planning("cost_of_delay")["inputs"].(map[string]any); in["time_lost_per_cycle"] != nil || in["revenue_per_week"] != 1200.5 {
		t.Errorf("one key removed: %v", in)
	}
	// an amount is removed by replacing the block with the keys to keep
	edit(map[string]any{"clear_cost_of_delay": true, "cost_of_delay": map[string]any{"revenue_per_week": 1200.5}}, "cost_of_delay")
	// the inputs and the value are stamped apart (ADR-0080): with the value
	// gone, so is its stamp
	if c := planning("cost_of_delay"); c["value"] != nil || c["by"] != nil || c["at"] != nil || len(c["inputs"].(map[string]any)) != 3 || c["inputs"].(map[string]any)["by"] != "claude" {
		t.Errorf("replaced: %v", c)
	}
	if _, failed := f.call(t, "item_edit", map[string]any{"id": f.story.ID, "cost_of_delay": map[string]any{"time_lost_per_cycle": "soon"}}); !strings.Contains(failed, "not a Go duration") {
		t.Errorf("a bad duration: %q", failed)
	}
	edit(map[string]any{"clear_cost_of_delay": true}, "cost_of_delay")
	if c := planning("cost_of_delay"); c != nil {
		t.Errorf("cleared: %v", c)
	}

	edit(map[string]any{"forecast": map[string]any{"duration": "6h", "delivery": "2026-10-09T17:00:00Z", "basis": "three tasks like the last story's"}}, "forecast")
	if fc := planning("forecast"); fc["duration"] != "6h" || fc["delivery"] != "2026-10-09T17:00:00Z" || fc["basis"] != "three tasks like the last story's" || fc["by"] != "claude" || fc["at"] != at {
		t.Errorf("set: %v", fc)
	}
	edit(map[string]any{"forecast": map[string]any{"basis": ""}}, "forecast")
	if fc := planning("forecast"); fc["basis"] != nil || fc["duration"] != "6h" {
		t.Errorf("one key removed: %v", fc)
	}
	edit(map[string]any{"clear_forecast": true, "forecast": map[string]any{"delivery": "2026-10-10T09:00:00Z"}}, "forecast")
	if fc := planning("forecast"); fc["duration"] != nil || fc["delivery"] != "2026-10-10T09:00:00Z" {
		t.Errorf("replaced: %v", fc)
	}
	edit(map[string]any{"clear_forecast": true}, "forecast")
	if fc := planning("forecast"); fc != nil {
		t.Errorf("cleared: %v", fc)
	}
	if _, failed := f.call(t, "item_edit", map[string]any{"id": f.story.Parent, "forecast": map[string]any{"duration": "6h"}}); !strings.Contains(failed, "a forecast belongs to stories") {
		t.Errorf("an epic's forecast: %q", failed)
	}
	if ed, failed := f.call(t, "item_edit", map[string]any{"id": f.story.Parent, "cost_of_delay": map[string]any{"value": 500}}); failed != "" || strings.Join(toStrings(ed["changed"]), ",") != "cost_of_delay" {
		t.Errorf("an epic's cost of delay: %v %s", ed, failed)
	}
}

// I-0059: a task whose touches grow its story's claim into another story in
// progress names that story and the paths, through item_new and item_edit,
// and each of the two stories is told once, as an overlapped change caused by
// the other. A write that adds nothing inside another claim tells nobody.
func TestAWriteThatGrowsAClaimIntoAnotherTellsBothStories(t *testing.T) {
	t.Parallel()
	f := setup(t)
	other := f.readyStory(t, "Other", t0, "docs/other")
	if _, err := f.repo.Transition(other, workitem.InProgress, "alex", "", t0); err != nil {
		t.Fatal(err)
	}
	if out, _ := f.call(t, "inbox", map[string]any{}); out == nil {
		t.Fatal("first look")
	}
	overlapped := func() map[string]map[string]any {
		t.Helper()
		out, _ := f.call(t, "inbox", map[string]any{})
		got := map[string]map[string]any{}
		for _, c := range out["changes"].([]any) {
			c := c.(map[string]any)
			if c["kind"] != Overlapped {
				continue
			}
			if got[c["id"].(string)] != nil {
				t.Errorf("told twice: %v", c)
			}
			got[c["id"].(string)] = c
		}
		return got
	}
	toldBoth := func(paths string) {
		t.Helper()
		got := overlapped()
		mine, theirs := got[f.story.ID], got[other.ID]
		if len(got) != 2 || mine == nil || theirs == nil {
			t.Fatalf("one overlapped change for each story: %v", got)
		}
		if mine["cause"] != other.ID || theirs["cause"] != f.story.ID || mine["to"] != paths || theirs["to"] != paths || mine["by"] != "claude" {
			t.Errorf("the changes: %v / %v", mine, theirs)
		}
		want := f.story.ID + "'s claim grew to overlap " + other.ID + "'s on " + strings.ReplaceAll(paths, ",", ", ") + ", written by claude"
		if s := theirs["summary"].(string); !strings.Contains(s, want) || !strings.Contains(s, "agree with "+f.story.ID+"'s agent in the two stories' conversation (message_reply) who changes them first, before "+other.ID+" Other changes them") {
			t.Errorf("summary: %s", s)
		}
		if s := mine["summary"].(string); !strings.Contains(s, "agree with "+other.ID+"'s agent in the two stories' conversation") || strings.Contains(s, "accepted") {
			t.Errorf("summary: %s", s)
		}
		if again := overlapped(); len(again) != 0 {
			t.Errorf("told once: %v", again)
		}
	}
	reached := func(out map[string]any, paths ...string) {
		t.Helper()
		list, _ := out["overlaps"].([]any)
		if len(list) != 1 {
			t.Fatalf("overlaps: %v", out["overlaps"])
		}
		o := list[0].(map[string]any)
		if o["story"] != other.ID || o["title"] != "Other" || strings.Join(toStrings(o["paths"]), ",") != strings.Join(paths, ",") {
			t.Errorf("overlap: %v", o)
		}
	}

	*f.clock = f.clock.Add(time.Minute)
	out, failed := f.call(t, "item_new", map[string]any{"type": "task", "title": "Reach", "parent": f.story.ID, "touches": []string{"docs/other/a.md", "flai/internal/mcpserver/x.go"}})
	if failed != "" {
		t.Fatal(failed)
	}
	reached(out, "docs/other/a.md")
	toldBoth("docs/other/a.md")

	*f.clock = f.clock.Add(time.Minute)
	ed, failed := f.call(t, "item_edit", map[string]any{"id": f.task.ID, "touches": []string{"docs/other/b.md", "docs/other/a.md"}})
	if failed != "" {
		t.Fatal(failed)
	}
	reached(ed, "docs/other/b.md")
	toldBoth("docs/other/b.md")

	// the story itself, in progress, widened: the write stands
	*f.clock = f.clock.Add(time.Minute)
	ed, failed = f.call(t, "item_edit", map[string]any{"id": f.story.ID, "touches": []string{"flai/internal/mcpserver", "docs/other/c.md"}})
	if failed != "" {
		t.Fatal(failed)
	}
	reached(ed, "docs/other/c.md")
	toldBoth("docs/other/c.md")

	// paths already claimed, or outside every other claim, tell nobody
	*f.clock = f.clock.Add(time.Minute)
	for _, touches := range [][]string{{"docs/other/a.md"}, {"design/system/plan.md"}} {
		ed, failed = f.call(t, "item_edit", map[string]any{"id": f.task.ID, "touches": touches})
		if failed != "" || ed["overlaps"] != nil {
			t.Errorf("%v: %v %s", touches, ed, failed)
		}
	}
	out, failed = f.call(t, "item_new", map[string]any{"type": "task", "title": "Apart", "parent": f.story.ID, "touches": []string{"flai/cmd"}})
	if failed != "" || out["overlaps"] != nil {
		t.Errorf("apart: %v %s", out, failed)
	}
	if got := overlapped(); len(got) != 0 {
		t.Errorf("nothing grew into another claim: %v", got)
	}
}

// An overlap notice written at acceptance by a flai that predates grown
// claims (I-0059) still reports as an acceptance.
func TestAnOldOverlapNoticeReportsAsBefore(t *testing.T) {
	t.Parallel()
	f := setup(t)
	if out, _ := f.call(t, "inbox", map[string]any{}); out == nil {
		t.Fatal("first look")
	}
	*f.clock = f.clock.Add(time.Minute)
	line := `{"at":"` + f.clock.Format(workitem.TimeFormat) + `","by":"alex","id":"` + f.story.ID + `","title":"Open","accepted":"S-0099","paths":["flai/cmd/a.go"]}` + "\n"
	_ = os.MkdirAll(filepath.Dir(itemedit.OverlapsPath(f.repo)), 0o700)
	if err := os.WriteFile(itemedit.OverlapsPath(f.repo), []byte(line), 0o600); err != nil {
		t.Fatal(err)
	}
	out, _ := f.call(t, "inbox", map[string]any{})
	changes := out["changes"].([]any)
	if len(changes) != 1 {
		t.Fatalf("one overlap: %v", changes)
	}
	c := changes[0].(map[string]any)
	if c["kind"] != Overlapped || c["cause"] != "S-0099" || c["to"] != "flai/cmd/a.go" || c["summary"] != "S-0099 was accepted by alex and changed flai/cmd/a.go, which "+f.story.ID+" Open claims. Run flai stream sync "+f.story.ID+" and the tests before you go on" {
		t.Errorf("the change: %v", c)
	}
}

// orchestrated is a server whose caller is the orchestrator, as flai serve
// starts it, and a maker of stories in its backlog under the fixture's epic:
// each with a goal, a criterion, and the touches given, a draft when draft
// is true, and with a forecast and a cost of delay when planned is true,
// written as the operator would, since the orchestrator sets no value
// (S-0328).
func orchestrated(t *testing.T) (*fixture, func(title string, draft, planned bool, touches ...string) string) {
	t.Helper()
	f := setupWith(t, func(o *Options) { o.Agent, o.Role = "orchestrator", "orchestrate" })
	story := func(title string, draft, planned bool, touches ...string) string {
		t.Helper()
		args := map[string]any{"type": "story", "title": title, "parent": f.story.Parent, "draft": draft, "body": "## Goal\n\nx\n\n## Acceptance criteria\n- [ ] it works\n\n## Tasks\n\n## Notes\n"}
		if len(touches) > 0 {
			args["touches"] = touches
		}
		out, failed := f.call(t, "item_new", args)
		if failed != "" {
			t.Fatalf("%s: %s", title, failed)
		}
		id := out["id"].(string)
		if planned {
			it, err := f.repo.Get(id)
			if err != nil {
				t.Fatal(err)
			}
			value := 300.0
			it.CostOfDelay = &workitem.CostOfDelay{Value: &value, By: "alex", At: "2026-09-15T12:00:00Z"}
			it.Forecast = &workitem.Forecast{Duration: "2h", Delivery: "2026-09-20T12:00:00Z", By: "alex", At: "2026-09-15T12:00:00Z"}
			if err := f.repo.Save(it); err != nil {
				t.Fatalf("%s planned: %v", title, err)
			}
		}
		return id
	}
	return f, story
}

// S-0219: the orchestrator finalizes a draft with item_edit's draft false and
// nothing else, and only a complete one, which then names it as who
// finalized it; an incomplete one is refused naming what it lacks.
func TestTheOrchestratorFinalizesACompleteDraft(t *testing.T) {
	t.Parallel()
	f, story := orchestrated(t)
	complete := story("Complete", true, true, "docs")
	incomplete := story("Incomplete", true, false)
	if _, failed := f.call(t, "item_edit", map[string]any{"id": complete, "draft": false}); !strings.Contains(failed, "the orchestrator finalizes a draft only with orchestration.permissions.finalize_drafts, which is off") {
		t.Errorf("without finalize_drafts: %q", failed)
	}
	f.repo.Manifest.Orchestration.Permissions.FinalizeDrafts = true
	if _, failed := f.call(t, "item_edit", map[string]any{"id": complete, "draft": false, "title": "Renamed"}); !strings.Contains(failed, complete+": the orchestrator finalizes a draft with draft false and nothing else") {
		t.Errorf("with another change: %q", failed)
	}
	if _, failed := f.call(t, "item_edit", map[string]any{"id": incomplete, "draft": false}); !strings.Contains(failed, incomplete+" is not complete, so the orchestrator does not finalize it (flai promote --drafts): no touches; no forecast duration; no forecast delivery; no cost of delay value") {
		t.Errorf("an incomplete draft: %q", failed)
	}
	for _, id := range []string{complete, incomplete} {
		if it, _ := f.repo.Get(id); !it.Draft || it.Finalized != nil {
			t.Errorf("%s finalized by a refused call: %+v", id, it.Finalized)
		}
	}
	ed, failed := f.call(t, "item_edit", map[string]any{"id": complete, "draft": false})
	if failed != "" || strings.Join(toStrings(ed["changed"]), ",") != "draft" {
		t.Fatalf("a complete draft: %v %s", ed, failed)
	}
	it, _ := f.repo.Get(complete)
	if it.Draft || it.Finalized == nil || it.Finalized.By != "orchestrator" || it.Finalized.At != f.clock.UTC().Format(workitem.TimeFormat) {
		t.Errorf("finalized = %+v, want the orchestrator, now", it.Finalized)
	}
}

// S-0328, S-0523, ADR-0224: the orchestrator sets cost of delay inputs with
// item_edit, recorded as its own and the value left as it was (ADR-0080).
// With plan_backlog_stories alone it gives a backlog story its first inputs
// while neither it nor its epic has any, and is refused, naming
// set_cost_of_delay, the rest. With set_cost_of_delay it sets them on an
// epic or a story that is open, in any column and with inputs of its own or
// its epic's already. Without either, and under either a value, a removal,
// another field, a task, an archived item, and an item done or cancelled,
// each is refused, saying why, and changes nothing.
func TestTheOrchestratorSetsCostOfDelayInputsByItsPermissions(t *testing.T) {
	t.Parallel()
	f, story := orchestrated(t)
	at := func(title, status string) string {
		t.Helper()
		id := story(title, false, false)
		it, _ := f.repo.Get(id)
		it.Status = status
		it.Transitions = append(it.Transitions, workitem.Transition{To: status, At: f.clock.UTC().Format(workitem.TimeFormat), By: "alex"})
		if err := f.repo.Save(it); err != nil {
			t.Fatal(err)
		}
		return id
	}
	priceInputs := func(id string) {
		t.Helper()
		revenue := 100.0
		it, _ := f.repo.Get(id)
		if it.CostOfDelay == nil {
			it.CostOfDelay = &workitem.CostOfDelay{}
		}
		it.CostOfDelay.Inputs = &workitem.CostInputs{RevenuePerWeek: &revenue, By: "alex", At: "2026-09-15T12:00:00Z"}
		if err := f.repo.Save(it); err != nil {
			t.Fatal(err)
		}
	}
	bare := story("Bare", true, false)
	next := story("Next", false, false)
	priced := story("Priced", false, true)
	readied := at("Readied", workitem.Ready)
	done := at("Done", workitem.Done)
	cancelled := at("Cancelled", workitem.Cancelled)
	archived := at("Archived", workitem.Cancelled)
	items, _ := f.repo.List(false)
	plan, err := f.repo.PlanArchive(items, []string{archived})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.repo.Archive(plan); err != nil {
		t.Fatal(err)
	}
	priceInputs(priced)
	epic := f.story.Parent
	inputs := map[string]any{"revenue_per_week": 500, "time_lost_per_cycle": "4h"}
	permits := &f.repo.Manifest.Orchestration.Permissions
	for _, id := range []string{bare, epic} {
		if _, failed := f.call(t, "item_edit", map[string]any{"id": id, "cost_of_delay": inputs}); !strings.Contains(failed, "the orchestrator sets cost of delay inputs only with orchestration.permissions.set_cost_of_delay, or on a backlog story's first inputs with orchestration.permissions.plan_backlog_stories, which are off: ask the operator with thread_open on "+id) {
			t.Errorf("%s without either permission: %q", id, failed)
		}
	}

	only := ": the orchestrator sets cost of delay inputs and nothing else, and this edit gives "
	for _, p := range []manifest.Permissions{{PlanBacklogStories: true}, {SetCostOfDelay: true}} {
		*permits = p
		for _, c := range []struct {
			args map[string]any
			want string
		}{
			{map[string]any{"id": bare, "cost_of_delay": map[string]any{"revenue_per_week": 500, "value": 300}}, bare + only + "a value too"},
			{map[string]any{"id": bare, "cost_of_delay": map[string]any{"time_lost_per_cycle": ""}}, bare + only + "an empty time_lost_per_cycle, which removes it too"},
			{map[string]any{"id": bare, "cost_of_delay": inputs, "clear_cost_of_delay": true}, bare + only + "clear_cost_of_delay too"},
			{map[string]any{"id": bare, "cost_of_delay": inputs, "title": "Renamed"}, bare + only + "a field other than cost_of_delay too"},
			{map[string]any{"id": bare, "cost_of_delay": inputs, "draft": true}, bare + only + "a field other than cost_of_delay too"},
			{map[string]any{"id": f.task.ID, "cost_of_delay": inputs}, f.task.ID + " is a task: the orchestrator sets cost of delay inputs on an epic or a story, and no other item"},
			{map[string]any{"id": archived, "cost_of_delay": inputs}, archived + " is archived: the orchestrator sets cost of delay inputs on an open epic or story alone"},
			{map[string]any{"id": done, "cost_of_delay": inputs}, done + " is done: the orchestrator sets cost of delay inputs on an open epic or story alone, and none on one done or cancelled"},
			{map[string]any{"id": cancelled, "cost_of_delay": inputs}, cancelled + " is cancelled: the orchestrator sets cost of delay inputs on an open epic or story alone, and none on one done or cancelled"},
		} {
			if _, failed := f.call(t, "item_edit", c.args); !strings.Contains(failed, c.want) {
				t.Errorf("%+v %v: %q, want %q", p, c.args, failed, c.want)
			}
		}
	}
	if it, _ := f.repo.Get(bare); it.CostOfDelay != nil || it.Title != "Bare" {
		t.Fatalf("a refused edit changed %s: %+v %q", bare, it.CostOfDelay, it.Title)
	}
	for _, id := range []string{done, cancelled, archived, epic} {
		if it, _ := f.repo.Get(id); it.CostOfDelay != nil {
			t.Fatalf("a refused edit changed %s: %+v", id, it.CostOfDelay)
		}
	}
	set := func(id string) {
		t.Helper()
		ed, failed := f.call(t, "item_edit", map[string]any{"id": id, "cost_of_delay": inputs})
		if failed != "" || strings.Join(toStrings(ed["changed"]), ",") != "cost_of_delay" {
			t.Fatalf("inputs on %s: %v %s", id, ed, failed)
		}
		it, _ := f.repo.Get(id)
		if c := it.CostOfDelay; c == nil || c.Inputs == nil || c.Inputs.RevenuePerWeek == nil || *c.Inputs.RevenuePerWeek != 500 || c.Inputs.TimeLostPerCycle != "4h" || c.Inputs.By != "orchestrator" {
			t.Errorf("%s's inputs = %+v, want the orchestrator's", id, c)
		}
	}

	// plan_backlog_stories alone: a backlog story's first inputs, and no more
	*permits = manifest.Permissions{PlanBacklogStories: true}
	rest := ": with plan_backlog_stories the orchestrator gives a backlog story its first cost of delay inputs alone; the rest needs orchestration.permissions.set_cost_of_delay, which is off"
	narrow := []struct{ id, want string }{
		{epic, epic + " is an epic" + rest},
		{readied, readied + " is ready, not in the backlog" + rest},
		{f.story.ID, f.story.ID + " is in-progress, not in the backlog" + rest},
		{priced, priced + " has cost of delay inputs already" + rest},
	}
	for _, c := range narrow {
		if _, failed := f.call(t, "item_edit", map[string]any{"id": c.id, "cost_of_delay": inputs}); !strings.Contains(failed, c.want) {
			t.Errorf("%s under plan_backlog_stories: %q, want %q", c.id, failed, c.want)
		}
	}
	set(bare)
	if it, _ := f.repo.Get(bare); it.CostOfDelay.Value != nil {
		t.Errorf("%s has a value the orchestrator set: %+v", bare, it.CostOfDelay)
	}
	if _, failed := f.call(t, "item_edit", map[string]any{"id": bare, "cost_of_delay": map[string]any{"penalty_per_week": 50}}); !strings.Contains(failed, bare+" has cost of delay inputs already"+rest) {
		t.Errorf("a second set of inputs under plan_backlog_stories: %q", failed)
	}
	priceInputs(epic)
	if _, failed := f.call(t, "item_edit", map[string]any{"id": next, "cost_of_delay": inputs}); !strings.Contains(failed, next+"'s epic "+epic+" has cost of delay inputs"+rest) {
		t.Errorf("under an epic with inputs under plan_backlog_stories: %q", failed)
	}

	// I-0187: with set_cost_of_delay, stories whose epic has the operator's
	// inputs, past the backlog or with inputs of their own, and the epic
	// itself take them all the same
	*permits = manifest.Permissions{SetCostOfDelay: true}
	for _, id := range []string{next, readied, f.story.ID, priced, epic} {
		set(id)
	}
	if it, _ := f.repo.Get(priced); it.CostOfDelay.Value == nil || *it.CostOfDelay.Value != 300 || it.CostOfDelay.By != "alex" {
		t.Errorf("%s's value = %+v, want the operator's 300 as it was", priced, it.CostOfDelay)
	}
}

// S-0219: the orchestrator moves to ready only a story flai promote
// --candidates lists, and only while ready is under its WIP limit; a held
// story, a draft, and any other item are refused with the reason.
func TestTheOrchestratorPromotesACandidateWhileReadyHasRoom(t *testing.T) {
	t.Parallel()
	f, story := orchestrated(t)
	candidate := story("Candidate", false, true, "docs/a")
	next := story("Next", false, true, "docs/b")
	held := story("Held", false, true, "flai/internal/mcpserver/x")
	drafted := story("Drafted", true, true, "docs/c")
	unplanned := story("Unplanned", false, false, "docs/d")
	if _, failed := f.call(t, "item_move", map[string]any{"id": candidate, "to": "ready"}); !strings.Contains(failed, "the orchestrator moves a story to ready only with orchestration.permissions.promote_to_ready, which is off") {
		t.Errorf("without promote_to_ready: %q", failed)
	}
	f.repo.Manifest.Orchestration.Permissions.PromoteToReady = true
	for id, want := range map[string]string{
		held:      held + " is not a candidate to go to ready (flai promote --candidates): held (overlap)",
		drafted:   drafted + " is not a candidate to go to ready (flai promote --candidates): draft: finalize it first",
		unplanned: unplanned + " is not a candidate to go to ready (flai promote --candidates): no forecast duration; no cost of delay value",
		f.task.ID: f.task.ID + " is a task: the orchestrator moves a story to ready",
	} {
		if _, failed := f.call(t, "item_move", map[string]any{"id": id, "to": "ready"}); !strings.Contains(failed, want) {
			t.Errorf("%s: %q, want %q", id, failed, want)
		}
	}
	if out, failed := f.call(t, "item_move", map[string]any{"id": candidate, "to": "ready"}); failed != "" || out["status"] != "ready" {
		t.Fatalf("a candidate: %v %s", out, failed)
	}
	b, err := f.repo.LoadBoard()
	if err != nil {
		t.Fatal(err)
	}
	if err := b.SetLimit(workitem.Ready, 1); err != nil {
		t.Fatal(err)
	}
	if err := b.Save("2026-09-18"); err != nil {
		t.Fatal(err)
	}
	if _, failed := f.call(t, "item_move", map[string]any{"id": next, "to": "ready"}); !strings.Contains(failed, "the ready column is at its WIP limit (1 of 1): the orchestrator moves no story to ready until one leaves it") {
		t.Errorf("a candidate with ready full: %q", failed)
	}
	if it, _ := f.repo.Get(next); it.Status != workitem.Backlog {
		t.Errorf("%s moved: %s", next, it.Status)
	}
}

// itemMoveAnswered opens threads on the fixture's story, an hour before t0,
// each step a minute after the last, and returns every thread file's
// content by its path:
//
//   - TH-0001 replays TH-1620: agent-S-0001 asks, the orchestrator
//     recommends, alex confirms, and the agent does its work, writing
//     nothing on the thread.
//   - TH-0002: the agent asks, alex answers, and the agent asks again.
//   - TH-0003: planner-S-0001 asks and alex answers.
//   - TH-0004: the agent asks and the orchestrator's recommendation awaits
//     alex.
func itemMoveAnswered(t *testing.T, f *fixture) map[string]string {
	t.Helper()
	id := f.story.ID
	agent := "agent-" + id
	at := t0.Add(-time.Hour)
	next := func() time.Time { at = at.Add(time.Minute); return at }
	must := func(_ *threads.Thread, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, by := range []string{agent, agent, "planner-" + id, agent} {
		must(threads.New(f.repo, threads.NewOptions{Title: "Where does each row land", On: id, Author: by, Text: "Where?", Now: next()}))
	}
	must(threads.ReplyWith(f.repo, "TH-0001", "orchestrator", "In the inventory.", next(), threads.Marks{Recommendation: true}))
	must(threads.Confirm(f.repo, "TH-0001", "alex", next()))
	must(threads.Reply(f.repo, "TH-0002", "alex", "Here.", next()))
	must(threads.Reply(f.repo, "TH-0002", agent, "And the totals?", next()))
	must(threads.Reply(f.repo, "TH-0003", "alex", "Here.", next()))
	must(threads.ReplyWith(f.repo, "TH-0004", "orchestrator", "In the inventory.", next(), threads.Marks{Recommendation: true}))
	return itemMoveThreadFiles(t, f)
}

// itemMoveSettle resolves, by alex, each of ids, the threads of
// itemMoveAnswered that the move to review does not resolve and that would
// otherwise hold it (ADR-0410 §1), and returns every thread file's content
// by its path.
func itemMoveSettle(t *testing.T, f *fixture, ids ...string) map[string]string {
	t.Helper()
	for _, id := range ids {
		if _, err := threads.Resolve(f.repo, id, "alex", "Settled.", t0.Add(-time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	return itemMoveThreadFiles(t, f)
}

// itemMoveThreadFiles is every thread file's content in the fixture's
// project, by its path.
func itemMoveThreadFiles(t *testing.T, f *fixture) map[string]string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(threads.Dir(f.repo), "TH-*.md"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, m := range matches {
		data, err := os.ReadFile(m)
		if err != nil {
			t.Fatal(err)
		}
		out[m] = string(data)
	}
	return out
}

// itemMoveThreadsKept fails the test unless every thread file is byte for
// byte as was holds it, but for those named in except.
func itemMoveThreadsKept(t *testing.T, f *fixture, was map[string]string, except ...string) {
	t.Helper()
	now := itemMoveThreadFiles(t, f)
	if len(now) != len(was) {
		t.Errorf("%d thread files, want %d", len(now), len(was))
	}
	for path, data := range was {
		if slices.ContainsFunc(except, func(id string) bool { return strings.HasPrefix(filepath.Base(path), id+"-") }) {
			continue
		}
		if now[path] != data {
			t.Errorf("%s changed:\n--- was\n%s\n--- now\n%s", filepath.Base(path), data, now[path])
		}
	}
}

// itemMoveStatus is the fixture's story's state, as its file says.
func itemMoveStatus(t *testing.T, f *fixture) string {
	t.Helper()
	it, err := f.repo.Get(f.story.ID)
	if err != nil {
		t.Fatal(err)
	}
	return it.Status
}

// S-1062 criteria 3 and 5, ADR-0403 §3: item_move of the story to review
// resolves TH-0001, the replay of TH-1620, by the session's agent, with a
// reason that names the confirmation and the move, and names it in
// resolved_threads. The others, which would hold the move (ADR-0410 §1), are
// resolved before it, and it leaves them as they were.
func TestItemMoveToReviewResolvesTheAnsweredThreadsItsAgentOpened(t *testing.T) {
	t.Parallel()
	f := setup(t)
	itemMoveAnswered(t, f)
	was := itemMoveSettle(t, f, "TH-0002", "TH-0003", "TH-0004")
	out, failed := f.call(t, "item_move", map[string]any{"id": f.story.ID, "to": "review"})
	if failed != "" || out["status"] != "review" {
		t.Fatalf("the move to review must go through: %v %s", out, failed)
	}
	if got := moveKlusterStrings(out["resolved_threads"]); !slices.Equal(got, []string{"TH-0001"}) {
		t.Errorf("resolved_threads: %v, want [TH-0001]", got)
	}
	th, err := threads.Get(f.repo, "TH-0001")
	if err != nil {
		t.Fatal(err)
	}
	reason := "Resolved: answered by alex's confirmation at 2026-09-18T16:06:00Z of the recommendation by orchestrator at 2026-09-18T16:05:00Z and carried out; resolved at " + f.story.ID + "'s move to review"
	es := th.Entries()
	if last := es[len(es)-1]; th.Open() || last.Author != "claude" || last.Text != reason {
		t.Errorf("TH-0001: status %s, last entry by %s: %q; want resolved by claude: %q", th.Status, last.Author, last.Text, reason)
	}
	itemMoveThreadsKept(t, f, was, "TH-0001")
	n, err := os.ReadFile(f.repo.NarrativePath(f.story.ID))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(n), "TH-0001") {
		t.Errorf("the narrative's mirror must drop TH-0001:\n%s", n)
	}
}

// S-1062 criterion 5: item_move of the story to review that a rule refuses
// resolves nothing, and neither does a move other than to review: back to
// ready, and from there to in-progress again.
func TestItemMoveOtherThanTheMoveToReviewResolvesNoAnsweredThread(t *testing.T) {
	t.Parallel()
	t.Run("a move to review a rule refuses", func(t *testing.T) {
		t.Parallel()
		f := setup(t)
		data, err := os.ReadFile(f.story.Path)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f.story.Path, []byte(strings.Replace(string(data), "- [x] works", "- [ ] works", 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		itemMoveAnswered(t, f)
		was := itemMoveSettle(t, f, "TH-0002", "TH-0003", "TH-0004")
		if _, failed := f.call(t, "item_move", map[string]any{"id": f.story.ID, "to": "review"}); !strings.Contains(failed, "acceptance criterion 1 is neither ticked nor waived") {
			t.Fatalf("an unticked criterion must refuse the move: %s", failed)
		}
		if st := itemMoveStatus(t, f); st != workitem.InProgress {
			t.Errorf("the story is %s, want in-progress", st)
		}
		itemMoveThreadsKept(t, f, was)
	})
	t.Run("moves back to ready and on to in-progress", func(t *testing.T) {
		t.Parallel()
		f := setup(t)
		was := itemMoveAnswered(t, f)
		for _, to := range []string{workitem.Ready, workitem.InProgress} {
			out, failed := f.call(t, "item_move", map[string]any{"id": f.story.ID, "to": to})
			if failed != "" || out["resolved_threads"] != nil {
				t.Fatalf("the move to %s must go through and resolve nothing: %v %s", to, out, failed)
			}
		}
		itemMoveThreadsKept(t, f, was)
	})
}

// S-1062 criterion 5, ADR-0403 §3: a resolve that fails, the threads folder
// unwritable, refuses item_move to review naming the thread, and leaves the
// story in progress and every thread file as it was.
func TestItemMoveRefusesTheMoveToReviewWhenAResolveFails(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root writes into a folder without write permission")
	}
	f := setup(t)
	itemMoveAnswered(t, f)
	was := itemMoveSettle(t, f, "TH-0002", "TH-0003", "TH-0004")
	dir := threads.Dir(f.repo)
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	_, failed := f.call(t, "item_move", map[string]any{"id": f.story.ID, "to": "review"})
	for _, want := range []string{f.story.ID + " stays in-progress: resolve TH-0001, answered by alex's confirmation", "no thread was resolved: resolve it with flai thread resolve TH-0001"} {
		if !strings.Contains(failed, want) {
			t.Errorf("the move must be refused saying %q: %s", want, failed)
		}
	}
	if st := itemMoveStatus(t, f); st != workitem.InProgress {
		t.Errorf("the story is %s, want in-progress", st)
	}
	itemMoveThreadsKept(t, f, was)
}

// S-1067 criteria 1 and 5, ADR-0410 §1: item_move to review is refused while
// a thread on the story, on one of its tasks, or on its narrative is open, or
// answered and not resolved, naming each, its title, and whom it awaits, and
// passing over the one the move resolves itself; nothing is resolved and the
// story stays in progress.
func TestItemMoveToReviewRefusesWhileAThreadOnItIsNotResolved(t *testing.T) {
	t.Parallel()
	refusedOver := func(t *testing.T, f *fixture, was map[string]string, want ...string) {
		t.Helper()
		_, failed := f.call(t, "item_move", map[string]any{"id": f.story.ID, "to": "review"})
		for _, w := range want {
			if !strings.Contains(failed, w) {
				t.Errorf("the refusal must say %q: %q", w, failed)
			}
		}
		if st := itemMoveStatus(t, f); st != workitem.InProgress {
			t.Errorf("the story is %s, want in-progress", st)
		}
		itemMoveThreadsKept(t, f, was)
	}
	t.Run("the answered thread the move resolves is passed over, the others refuse it", func(t *testing.T) {
		t.Parallel()
		f := setup(t)
		was := itemMoveAnswered(t, f)
		id := f.story.ID
		refusedOver(t, f, was,
			"rule: "+id+" cannot go to review while threads on it, on its tasks, or on its narrative are not resolved: ",
			`TH-0002 "Where does each row land" awaits the operator; TH-0003 "Where does each row land" awaits `+id+`'s agent (agent-`+id+`); TH-0004 "Where does each row land" awaits the operator; `,
			"(ADR-0410)")
		_, failed := f.call(t, "item_move", map[string]any{"id": id, "to": "review"})
		if strings.Contains(failed, "TH-0001") {
			t.Errorf("TH-0001, which the move resolves, must not be named: %q", failed)
		}
	})
	t.Run("a thread on a task", func(t *testing.T) {
		t.Parallel()
		f := setup(t)
		if _, err := threads.New(f.repo, threads.NewOptions{Title: "Which table", On: f.task.ID, Author: "alex", Text: "Which?", Now: t0}); err != nil {
			t.Fatal(err)
		}
		refusedOver(t, f, itemMoveThreadFiles(t, f), `TH-0001 "Which table" awaits `+f.story.ID+`'s agent (agent-`+f.story.ID+`)`)
	})
	t.Run("a thread on its narrative", func(t *testing.T) {
		t.Parallel()
		f := setup(t)
		rel, err := filepath.Rel(f.repo.Root, f.repo.NarrativePath(f.story.ID))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := threads.New(f.repo, threads.NewOptions{Title: "Which log", On: filepath.ToSlash(rel), Author: "agent-" + f.story.ID, Text: "Which?", Now: t0}); err != nil {
			t.Fatal(err)
		}
		refusedOver(t, f, itemMoveThreadFiles(t, f), `TH-0001 "Which log" awaits the operator`)
	})
	t.Run("flai serve's thread for the operator alone", func(t *testing.T) {
		t.Parallel()
		f := setup(t)
		if _, err := threads.NewByFlai(f.repo, threads.NewOptions{Title: "A job waits on another job", On: f.story.ID, Author: "flai serve", Text: "It waits.", Now: t0, OperatorOnly: true}); err != nil {
			t.Fatal(err)
		}
		refusedOver(t, f, itemMoveThreadFiles(t, f), `TH-0001 "A job waits on another job" awaits the operator`)
	})
	t.Run("a thread file that cannot be read", func(t *testing.T) {
		t.Parallel()
		f := setup(t)
		bad := filepath.Join(threads.Dir(f.repo), "TH-0001-bad.md")
		if err := os.MkdirAll(filepath.Dir(bad), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(bad, []byte("no front matter\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		refusedOver(t, f, itemMoveThreadFiles(t, f), "rule: "+f.story.ID+" cannot go to review while the threads that may be on it cannot be read: ", bad)
	})
	t.Run("passes once each thread is resolved, resolving the one it resolves itself", func(t *testing.T) {
		t.Parallel()
		f := setup(t)
		itemMoveAnswered(t, f)
		itemMoveSettle(t, f, "TH-0002", "TH-0003", "TH-0004")
		out, failed := f.call(t, "item_move", map[string]any{"id": f.story.ID, "to": "review"})
		if failed != "" || out["status"] != "review" || !slices.Equal(moveKlusterStrings(out["resolved_threads"]), []string{"TH-0001"}) {
			t.Fatalf("the move must go through resolving TH-0001: %v %s", out, failed)
		}
	})
}

// S-1067 criterion 5, ADR-0410 §2: a send back's thread of flai's on the
// story does not hold its move back to review, which resolves it, by the
// session's agent, naming the move; one that repeats an earlier send back
// awaits the operator and refuses the move.
func TestItemMoveToReviewResolvesASendBacksThread(t *testing.T) {
	t.Parallel()
	t.Run("a send back", func(t *testing.T) {
		t.Parallel()
		f := setup(t)
		if _, err := sendback.Thread(f.repo, f.story.ID, storygit.SentBackPrefix+"fix the totals", "The totals are wrong.", t0); err != nil {
			t.Fatal(err)
		}
		out, failed := f.call(t, "item_move", map[string]any{"id": f.story.ID, "to": "review"})
		if failed != "" || out["status"] != "review" || !slices.Equal(moveKlusterStrings(out["resolved_threads"]), []string{"TH-0001"}) {
			t.Fatalf("the move must go through resolving TH-0001: %v %s", out, failed)
		}
		th, err := threads.Get(f.repo, "TH-0001")
		if err != nil {
			t.Fatal(err)
		}
		es := th.Entries()
		if last := es[len(es)-1]; th.Open() || last.Author != "claude" || !strings.Contains(last.Text, "resolved at "+f.story.ID+"'s move to review") {
			t.Errorf("TH-0001: status %s, last entry by %s: %q; want resolved by claude at the move", th.Status, last.Author, last.Text)
		}
	})
	t.Run("a repeated send back", func(t *testing.T) {
		t.Parallel()
		f := setup(t)
		if _, err := sendback.Thread(f.repo, f.story.ID, storygit.SentBackPrefix+"fix the totals", "The totals are wrong.", t0); err != nil {
			t.Fatal(err)
		}
		if _, err := threads.Reply(f.repo, "TH-0001", storygit.SentBackAuthor, sendback.RepeatLine+"\n\nOperator: settle it.", t0.Add(time.Minute)); err != nil {
			t.Fatal(err)
		}
		_, failed := f.call(t, "item_move", map[string]any{"id": f.story.ID, "to": "review"})
		if want := `TH-0001 "` + storygit.SentBackPrefix + `fix the totals" awaits the operator`; !strings.Contains(failed, want) {
			t.Errorf("the refusal must say %q: %q", want, failed)
		}
		if st := itemMoveStatus(t, f); st != workitem.InProgress {
			t.Errorf("the story is %s, want in-progress", st)
		}
	})
}

// S-1064 criteria 3 and 4, ADR-0404 §4: item_move to review refuses S-004
// while its ticked criterion's evidence names a commit off its branch or a
// file the branch no longer changes against main, naming the criterion and
// what to do, and moves it once the evidence holds at the head.
// Integration: it runs real git.
func TestItemMoveToReviewRefusesEvidenceThatNoLongerHoldsAtTheHead(t *testing.T) {
	t.Parallel()
	repo, wt := closeProject(t)
	f := closer(t, repo)
	writeIn(t, wt, "flai/x.go", "package x\n")
	gitIn(t, wt, "add", "-A")
	gitIn(t, wt, "commit", "-q", "-m", "S-004's change")
	head := gitIn(t, wt, "rev-parse", "HEAD")
	side := gitIn(t, repo.Root, "commit-tree", "main^{tree}", "-p", "main", "-m", "a side commit")
	if _, failed := f.call(t, "item_move", map[string]any{"id": "T-003", "to": "done"}); failed != "" {
		t.Fatal(failed)
	}
	// the fixture's answered thread on S-004, which alex opened, would hold
	// each move to review before the evidence is judged (ADR-0410 §1)
	if _, err := threads.Resolve(repo, "TH-0001", "alex", "Settled.", time.Now()); err != nil {
		t.Fatal(err)
	}
	evidence := func(commit, file string) {
		t.Helper()
		it, err := repo.Get("S-004")
		if err != nil {
			t.Fatal(err)
		}
		it.Body = strings.Replace(it.Body, "- [ ] works", "- [x] works", 1)
		it.Evidence = []workitem.Evidence{{Criterion: "works", Commit: commit, Files: []string{file}, Test: "go test ./x", By: "agent-S-004", At: "2026-08-31T11:00:00Z"}}
		if err := repo.Save(it); err != nil {
			t.Fatal(err)
		}
	}
	const stale = "S-004 cannot go to review while the evidence of a ticked acceptance criterion no longer holds at its branch's head: "
	for _, c := range []struct{ commit, file, why string }{
		{side, "flai/x.go", "criterion 1 names commit " + side[:7] + ", which is not story/S-004's head or an ancestor of it"},
		{head, "flai/gone.go", "criterion 1 names flai/gone.go, which story/S-004 no longer changes against the main branch"},
	} {
		evidence(c.commit, c.file)
		_, failed := f.call(t, "item_move", map[string]any{"id": "S-004", "to": "review"})
		if !strings.Contains(failed, stale+c.why) || !strings.Contains(failed, "tick it again with evidence from the head (criteria_tick with evidence") {
			t.Errorf("item_move must refuse saying %q: %s", c.why, failed)
		}
		if it, _ := repo.Get("S-004"); it.Status != workitem.InProgress {
			t.Errorf("a refused move changes nothing: %s", it.Status)
		}
	}
	evidence(head, "flai/x.go")
	if out, failed := f.call(t, "item_move", map[string]any{"id": "S-004", "to": "review"}); failed != "" || out["status"] != "review" {
		t.Errorf("evidence that holds at the head moves: %v %s", out, failed)
	}
}

// S-1064, ADR-0404 §3: item_edit is always an agent's, so a body that ticks a
// criterion is refused, naming criteria_tick, and writes nothing; one that
// keeps the ticks as they were is written.
func TestItemEditRefusesABodyThatTicks(t *testing.T) {
	t.Parallel()
	f := setup(t)
	out, failed := f.call(t, "item_new", map[string]any{"type": "story", "title": "Ticked by hand", "body": "## Goal\n\nSomething.\n\n## Acceptance criteria\n- [ ] it works\n\n## Tasks\n\n## Notes\n"})
	if failed != "" {
		t.Fatal(failed)
	}
	id := out["id"].(string)
	it, err := f.repo.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(it.Path)
	ticked := "## Goal\n\nSomething.\n\n## Acceptance criteria\n- [x] it works\n\n## Tasks\n\n## Notes\n"
	if _, failed := f.call(t, "item_edit", map[string]any{"id": id, "body": ticked}); !strings.Contains(failed, "leaves acceptance criterion 1 ticked") ||
		!strings.Contains(failed, "a tick carries evidence") || !strings.Contains(failed, "criteria_tick") {
		t.Errorf("a body that ticks: %q", failed)
	}
	if after, _ := os.ReadFile(it.Path); string(after) != string(before) {
		t.Errorf("the refused edit wrote the story:\n%s", after)
	}
	kept := "## Goal\n\nSomething else.\n\n## Acceptance criteria\n- [ ] it works\n\n## Tasks\n\n## Notes\n"
	if ed, failed := f.call(t, "item_edit", map[string]any{"id": id, "body": kept}); failed != "" || strings.Join(toStrings(ed["changed"]), ",") != "goal" {
		t.Errorf("a body that ticks nothing: %v %s", ed, failed)
	}
}

// onHost is a server's options with a host configuration flai can read, which
// lists for the project a harness named Careful, of type claude-code.
func onHost(t *testing.T) func(*Options) {
	return func(o *Options) {
		cfg := config.Default()
		agent, err := cfg.Agent.WithProject(o.Repo.Root, config.ProjectAgent{Harnesses: map[string]config.HarnessHost{"Careful": {Type: "claude-code"}}})
		if err != nil {
			t.Fatal(err)
		}
		cfg.Agent = agent
		o.HostConfig = func() (config.Config, bool) { return cfg, true }
	}
}

// ADR-0417 §§ 2, 3: item_new and item_edit refuse an agent with an option its
// harness refuses, the key first, and write nothing. item_new refuses the
// default's option too when an agent is given over it, and makes the story,
// with a warning in its answer, when none is. An edit that gives no agent is
// taken whatever the story holds, and so is any where the host cannot judge.
func TestItemNewAndEditRefuseAnAgentOptionItsHarnessRefuses(t *testing.T) {
	t.Parallel()
	read := true // whether the host's configuration can be read
	f := setupWith(t, func(o *Options) {
		onHost(t)(o)
		host := o.HostConfig
		o.HostConfig = func() (config.Config, bool) {
			if !read {
				return config.Config{}, false
			}
			return host()
		}
	})
	const says = "agent role explore config effort: claude-code takes no config for role explore; it takes a model"
	explore := map[string]any{"explore": map[string]any{"model": "claude-haiku-5-5", "config": map[string]any{"effort": "medium"}}}
	files := func() map[string]string {
		t.Helper()
		found, err := filepath.Glob(filepath.Join(f.repo.Root, "wip/kanban/stories/S-*.md"))
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]string{}
		for _, p := range found {
			data, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			out[p] = string(data)
		}
		return out
	}
	refused := func(want, tool string, args map[string]any) {
		t.Helper()
		before := files()
		if _, failed := f.call(t, tool, args); !strings.Contains(failed, want) {
			t.Errorf("%s %v: %q, want it refused saying %q", tool, args, failed, want)
		}
		if !maps.Equal(files(), before) {
			t.Errorf("%s %v: a refusal wrote a story", tool, args)
		}
	}
	taken := func(tool string, args map[string]any) map[string]any {
		t.Helper()
		out, failed := f.call(t, tool, args)
		if failed != "" {
			t.Errorf("%s %v: %s", tool, args, failed)
		}
		return out
	}
	story := func(agent map[string]any) map[string]any {
		args := map[string]any{"type": "story", "title": "Judged"}
		if agent != nil {
			args["agent"] = agent
		}
		return args
	}
	edit := func(key string, value any) map[string]any { return map[string]any{"id": f.story.ID, key: value} }

	refused(says+" (leave it out)", "item_new", story(map[string]any{"harness": "claude-code", "roles": explore}))
	refused(says+" (leave it out)", "item_new", story(map[string]any{"harness": "Careful", "roles": explore}))
	refused(says+" (leave it out: agent replaces the story's agent whole)", "item_edit", edit("agent", map[string]any{"harness": "claude-code", "roles": explore}))
	refused(says, "item_edit", edit("agent", map[string]any{"harness": "Careful", "roles": explore}))

	bad := &manifest.Agent{Harness: "claude-code", Roles: map[string]manifest.Role{"explore": {Model: "claude-haiku-5-5", Config: map[string]string{"effort": "medium"}}}}
	f.repo.Manifest.Agent = bad
	refused(says+" (it comes from the project's default agent, which the story copies: remove it there", "item_new", story(map[string]any{"model": "claude-sonnet-5"}))
	out := taken("item_new", story(nil))
	if w := toStrings(out["warnings"]); len(w) != 1 || !strings.Contains(w[0], "'s agent cannot start: "+says) {
		t.Errorf("a story made with the refused default is warned of: %v", out["warnings"])
	}
	if out := taken("item_new", map[string]any{"type": "epic", "title": "No agent"}); out["warnings"] != nil {
		t.Errorf("an epic is warned of: %v", out["warnings"])
	}
	f.repo.Manifest.Agent = nil

	// the story holds the option already
	it, err := f.repo.Get(f.story.ID)
	if err != nil {
		t.Fatal(err)
	}
	it.Agent = bad.Clone()
	if err := f.repo.Save(it); err != nil {
		t.Fatal(err)
	}
	refused(says, "item_edit", edit("agent", map[string]any{"harness": "claude-code", "model": "claude-sonnet-5", "roles": explore}))
	taken("item_edit", edit("tags", []string{"docs"}))
	taken("item_edit", edit("agent", map[string]any{"harness": "claude-code", "model": "claude-sonnet-5"}))
	taken("item_edit", edit("agent", map[string]any{"harness": "Elsewhere", "roles": explore}))
	taken("item_edit", edit("clear_agent", true))

	read = false
	taken("item_edit", edit("agent", map[string]any{"harness": "claude-code", "roles": explore}))
	if out := taken("item_new", story(map[string]any{"harness": "claude-code", "roles": explore})); out["warnings"] != nil {
		t.Errorf("warned of with no host configuration: %v", out["warnings"])
	}
}
