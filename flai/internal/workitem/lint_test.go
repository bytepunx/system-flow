package workitem

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/mdlint"
)

const projectLint = "default: true\nMD013: false\nMD022:\n  lines_below: 0\nMD024:\n  siblings_only: true\nMD025:\n  front_matter_title: \"\"\nMD032: false\nMD041: false\n"

func lintProject(t *testing.T) *Repo {
	t.Helper()
	root := t.TempDir()
	_ = os.WriteFile(filepath.Join(root, "system-flow.yaml"), []byte("version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"), 0o644)
	_ = os.WriteFile(filepath.Join(root, ".markdownlint.yaml"), []byte(projectLint), 0o644)
	for _, d := range []string{"wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents", "wip/archive"} {
		_ = os.MkdirAll(filepath.Join(root, d), 0o755)
	}
	r, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestCleanTitle(t *testing.T) {
	for in, want := range map[string]string{
		"Fix the bug.":           "Fix the bug",
		"  Spaced   out  ":       "Spaced out",
		"Why does it fail?":      "Why does it fail?",
		"Ends badly!!":           "Ends badly",
		"Lists: a, b, and c;":    "Lists: a, b, and c",
		"全角。":                    "全角",
		"...":                    "",
		"S-0179 keeps its ID.  ": "S-0179 keeps its ID",
	} {
		if got := CleanTitle(in); got != want {
			t.Errorf("CleanTitle(%q) = %q, want %q", in, got, want)
		}
	}
}

// S-0179: what Create and LogStream write cannot bring markdown the
// project's lint rejects, and a title loses the punctuation MD026 rejects.
func TestWritesTheLintRejectsAreRefused(t *testing.T) {
	r := lintProject(t)
	now := time.Date(2026, 10, 1, 9, 0, 0, 0, time.UTC)
	it, err := r.Create(NewOptions{Type: Story, Title: "Ends with a period.", Owner: "alex", Now: now})
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(it.Path)
	if it.Title != "Ends with a period" || !strings.Contains(string(data), "\n# S-0001 Ends with a period\n") || !strings.Contains(string(data), "title: Ends with a period\n") {
		t.Errorf("title written with its period:\n%s", data)
	}

	_, err = r.Create(NewOptions{Type: Story, Title: "Bad body", Owner: "alex", Now: now, Body: "## Goal\n\nText\n## Acceptance criteria\n- [ ] x\n"})
	var le *mdlint.Error
	if !errors.As(err, &le) || len(le.Findings) != 1 || le.Findings[0].Rule != "MD022" || !strings.Contains(err.Error(), "wip/kanban/stories/S-0002-bad-body.md") {
		t.Fatalf("a body the lint rejects is refused with the rule and line: %v", err)
	}
	if m, _ := filepath.Glob(filepath.Join(r.WipDir(), "kanban/stories/S-0002-*")); len(m) != 0 {
		t.Errorf("nothing is written: %v", m)
	}

	if _, err := r.OpenStream(it, StreamOptions{Agent: "a", Now: now}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.LogStream(it.ID, "Started.", StreamOptions{Now: now}); err != nil {
		t.Fatalf("a clean entry is logged: %v", err)
	}
	was, _ := os.ReadFile(r.NarrativePath(it.ID))
	_, err = r.LogStream(it.ID, "Did a thing.\n\n**Looks like a heading**", StreamOptions{Now: now.Add(time.Second)})
	if !errors.As(err, &le) || le.Findings[0].Rule != "MD036" {
		t.Fatalf("an entry the lint rejects is refused: %v", err)
	}
	if got, _ := os.ReadFile(r.NarrativePath(it.ID)); string(got) != string(was) {
		t.Error("a refused entry leaves the narrative as it was")
	}

	// without a configuration nothing is linted
	_ = os.Remove(filepath.Join(r.Root, ".markdownlint.yaml"))
	if _, err := r.LogStream(it.ID, "Did a thing.\n\n**Looks like a heading**", StreamOptions{Now: now.Add(time.Second)}); err != nil {
		t.Errorf("no configuration, no lint: %v", err)
	}
}

// withRepoLint gives r's project this repository's markdownlint
// configuration, the one the template ships.
func withRepoLint(t *testing.T, r *Repo) {
	t.Helper()
	cfg, err := os.ReadFile(filepath.Join("..", "..", "..", ".markdownlint.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(r.Root, ".markdownlint.yaml"), cfg, 0o644); err != nil {
		t.Fatal(err)
	}
}

// I-0473: a task body that links [Keys](#keys) with no Keys heading, as a
// planner wrote one, is refused with MD051 and its line, writing nothing.
func TestTaskLinkingAMissingHeadingIsRefused(t *testing.T) {
	r := lintProject(t)
	withRepoLint(t, r)
	now := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	story, err := r.Create(NewOptions{Type: Story, Title: "Keys", Owner: "alex", Now: now})
	if err != nil {
		t.Fatal(err)
	}
	body := "## Goal\n\nWrite the keys the story lists under [Keys](#keys).\n"
	opts := NewOptions{Type: Task, Title: "Write the keys", Parent: story.ID, Owner: "alex", Now: now, Body: body}
	_, err = r.Create(opts)
	var le *mdlint.Error
	if !errors.As(err, &le) || len(le.Findings) != 1 || le.Findings[0].Rule != "MD051" {
		t.Fatalf("a task linking a heading it does not have: want MD051 refused, got %v", err)
	}
	if m, _ := filepath.Glob(filepath.Join(r.WipDir(), "kanban/tasks/*")); len(m) != 0 {
		t.Errorf("nothing is written: %v", m)
	}

	// the line refused is the link's in the task as flai would write it
	_ = os.Remove(filepath.Join(r.Root, ".markdownlint.yaml"))
	it, err := r.Create(opts)
	if err != nil {
		t.Fatalf("no configuration, no lint: %v", err)
	}
	data, _ := os.ReadFile(it.Path)
	line := 0
	for i, l := range strings.Split(string(data), "\n") {
		if strings.Contains(l, "[Keys](#keys)") {
			line = i + 1
		}
	}
	if line == 0 || le.Findings[0].Line != line || !strings.Contains(le.Error(), fmt.Sprintf("line %d: MD051", line)) {
		t.Errorf("refused at line %d, the link is at line %d: %v", le.Findings[0].Line, line, le)
	}
}

// I-0473: an activity entry whose summary quotes [Keys](#keys), as the
// orchestrator's did, is refused with MD051, leaving the activity document as
// it was; the summary with the link quoted, as flai serve now logs it, is
// logged.
func TestActivityQuotingALinkToAMissingHeadingIsRefused(t *testing.T) {
	r := lintProject(t)
	withRepoLint(t, r)
	first := ActivityEntry{At: activityAt, Summary: "Finalized S-0001.", Items: []string{"S-0001"}, Seconds: 30, Cost: 0.1}
	if _, err := r.AppendActivity(ActivityOrchestrator, first); err != nil {
		t.Fatal(err)
	}
	path := r.ActivityPath(ActivityOrchestrator)
	was, _ := os.ReadFile(path)

	summary := "Finalized T-0002: write the keys the story lists under [Keys](#keys)."
	e := ActivityEntry{At: activityAt.Add(time.Minute), Summary: summary, Items: []string{"T-0002"}, Seconds: 30, Cost: 0.1}
	_, err := r.AppendActivity(ActivityOrchestrator, e)
	var le *mdlint.Error
	if !errors.As(err, &le) || len(le.Findings) != 1 || le.Findings[0].Rule != "MD051" || !strings.Contains(err.Error(), "wip/agents/orchestrator.md") {
		t.Fatalf("an entry linking a heading the document does not have: want MD051 refused, got %v", err)
	}
	if got, _ := os.ReadFile(path); string(got) != string(was) {
		t.Errorf("a refused entry leaves the document as it was:\n%s", got)
	}

	e.Summary = mdlint.QuoteBareURLs(summary)
	if _, err := r.AppendActivity(ActivityOrchestrator, e); err != nil {
		t.Errorf("the summary with its link quoted is logged: %v", err)
	}
	if got, _ := os.ReadFile(path); !strings.Contains(string(got), "under `[Keys](#keys)`.") {
		t.Errorf("the quoted summary is not in the document:\n%s", got)
	}
}
