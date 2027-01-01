package threads_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/ask"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// The path of a prompt is read from the words package ask writes, so this
// opens real ones: a change of those words fails here.
func TestThePathOfAPromptThatAskOpens(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "system-flow.yaml"), []byte("version: 1\nname: t\nkey: t\nowner: alex\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{"wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents", "wip/archive"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 9, 18, 17, 0, 0, 0, time.UTC)
	story, err := repo.Create(workitem.NewOptions{Type: workitem.Story, Title: "S", Owner: "sam", Now: now})
	if err != nil {
		t.Fatal(err)
	}
	asker := ask.Asker{Repo: repo, Now: func() time.Time { return now }}
	for path, refusal := range map[string]string{
		".claude/settings.json":             "",
		".claude/a  b/`c` d?.md":            "",
		".claude/agents/delegate.md":        "can define the delegate",
		".claude/agents/a\tb/delegate.md":   "can define the delegate",
		".opencode/agents/`x/delegate.md":   "can define the delegate",
		"/w/a b/.claude/agents/delegate.md": "can define the delegate",
	} {
		asker.Hold(context.Background(), ask.Request{Story: story.ID, Owner: "sam", Agent: "agent-" + story.ID, Tool: "Write", Path: path, Why: "The path is protected.", Change: "```text\n{}\n```\n"}, 0)
		all, err := threads.For(repo, story.ID)
		if err != nil || len(all) == 0 {
			t.Fatalf("%q: no thread: %v", path, err)
		}
		err = threads.CheckDecide(repo, all[len(all)-1].ID, threads.DecideOptions{Permission: threads.PermissionAllow, Verdict: "v", Reason: "r"})
		if refusal == "" && err != nil || refusal != "" && (err == nil || !strings.Contains(err.Error(), refusal)) {
			t.Errorf("%q: %v, want %q", path, err, refusal)
		}
	}
}
