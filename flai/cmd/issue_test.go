package cmd

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/issues"
	"github.com/bytepunx/system-flow/flai/internal/proc"
	"github.com/bytepunx/system-flow/flai/internal/serve"
	"github.com/bytepunx/system-flow/flai/internal/usage"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

func TestIssueRecordingStoryOrder(t *testing.T) {
	t.Parallel()
	env := func(vars map[string]string) func(string) string {
		return func(k string) string { return vars[k] }
	}
	branch := func(b string) func() string { return func() string { return b } }
	for _, c := range []struct {
		name, flag string
		env        map[string]string
		branch     string
		want       string
	}{
		{"flag first", "S-0001", map[string]string{"FLAI_STORY": "S-0002", "FLAI_AGENT": "agent-S-0003"}, "story/S-0004", "S-0001"},
		{"then FLAI_STORY", "", map[string]string{"FLAI_STORY": "S-0002", "FLAI_AGENT": "agent-S-0003"}, "story/S-0004", "S-0002"},
		{"then FLAI_AGENT", "", map[string]string{"FLAI_AGENT": "agent-S-0003"}, "story/S-0004", "S-0003"},
		{"an agent not of the form agent-S-nnnn names none", "", map[string]string{"FLAI_AGENT": "tester"}, "story/S-0004", "S-0004"},
		{"then the branch", "", nil, "story/S-0004", "S-0004"},
		{"outside any story", "", map[string]string{"FLAI_AGENT": "tester"}, "main", ""},
		{"no git", "", nil, "", ""},
	} {
		if got := recordingStory(c.flag, env(c.env), branch(c.branch)); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

// issueProject is a project for the issue commands, with no story named by
// the environment.
func issueProject(t *testing.T) string {
	t.Helper()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	_ = os.WriteFile(filepath.Join(root, ".gitignore"), []byte(".flai-cache/\n"), 0o644)
	_ = os.MkdirAll(filepath.Join(root, "design", "conventions"), 0o755)
	_ = os.WriteFile(filepath.Join(root, "design", "conventions", "README.md"), []byte("# c\n"), 0o644)
	return root
}

func TestIssueListStory(t *testing.T) {
	root := issueProject(t)
	for _, args := range [][]string{
		{"issue", "new", "Lint on the host is v1", "--class", "efficiency", "--story", "S-0007"},
		{"issue", "new", "Fixture was ignored", "--class", "defect"},
		{"issue", "bump", "I-0002", "--story", "S-0008"},
	} {
		if _, errOut, code := runIn(t, root, args...); code != 0 {
			t.Fatalf("%v: %d %s", args, code, errOut)
		}
	}
	t.Setenv("FLAI_STORY", "S-0007")
	if _, errOut, code := runIn(t, root, "issue", "bump", "I-0002"); code != 0 {
		t.Fatalf("bump under FLAI_STORY: %d %s", code, errOut)
	}
	t.Setenv("FLAI_STORY", "")

	out, _, _ := runIn(t, root, "issue", "list", "--story", "S-0008")
	if !strings.Contains(out, "I-0002") || strings.Contains(out, "I-0001") {
		t.Errorf("list --story S-0008 should give only I-0002:\n%s", out)
	}
	out, _, _ = runIn(t, root, "issue", "list", "--story", "S-7")
	if !strings.Contains(out, "I-0001") || !strings.Contains(out, "I-0002") {
		t.Errorf("list --story S-7 should give both, the ID in any padding:\n%s", out)
	}

	if out, errOut, code := runIn(t, root, "issue", "story", "I-0001"); code != 0 {
		t.Fatalf("issue story: %d %s %s", code, out, errOut)
	}
	out, _, code := runIn(t, root, "issue", "list", "--json")
	var list []map[string]any
	if code != 0 || json.Unmarshal([]byte(out), &list) != nil || len(list) != 2 {
		t.Fatalf("list --json: %s", out)
	}
	stories := func(v any) string {
		var s []string
		for _, x := range v.([]any) {
			s = append(s, x.(string))
		}
		return strings.Join(s, ",")
	}
	if list[0]["id"] != "I-0001" || list[0]["count"].(float64) != 1 || stories(list[0]["stories"]) != "S-0007" || list[0]["story"] != "S-0001" {
		t.Errorf("I-0001 in list --json: %v", list[0])
	}
	if list[1]["id"] != "I-0002" || stories(list[1]["stories"]) != "S-0008,S-0007" || list[1]["story"] != "" {
		t.Errorf("I-0002 in list --json: %v", list[1])
	}
	out, _, _ = runIn(t, root, "issue", "list", "--story", "S-0008", "--json")
	if json.Unmarshal([]byte(out), &list) != nil || len(list) != 1 || list[0]["id"] != "I-0002" {
		t.Errorf("list --story --json: %s", out)
	}
	out, _, _ = runIn(t, root, "issue", "list", "--story", "S-0099", "--json")
	if strings.TrimSpace(out) != "[]" {
		t.Errorf("list --story with none should be an empty array: %s", out)
	}
}

// S-0424: flai issue list --report lists the open issues an instance names
// the report, closed ones too with --all, after a line naming it; latest is
// the report named for the newest day, of those the last written; --json
// gives the report and the issues. A path that is no analysis report, and
// latest with none written, are refused.
func TestIssueListReport(t *testing.T) {
	t.Parallel()
	root := issueProject(t)
	if _, errOut, code := runIn(t, root, "issue", "list", "--report", "latest"); code == 0 || !strings.Contains(errOut, "--report latest: no analysis report under design/analysis/") {
		t.Errorf("latest with no report: %d %s", code, errOut)
	}
	const older, newer = "design/analysis/2026-10-06-bottlenecks.md", "design/analysis/2026-10-13-all.md"
	for _, args := range [][]string{
		{"issue", "new", "Review waits a day", "--class", "efficiency", "--report", older},
		{"issue", "new", "Lint is slow", "--class", "efficiency", "--report", newer},
		{"issue", "new", "Fixture was ignored", "--class", "defect", "--report", newer},
		{"issue", "new", "Tests flake", "--class", "defect"},
		{"issue", "close", "I-0003", "--reason", "fixed"},
	} {
		if _, errOut, code := runIn(t, root, args...); code != 0 {
			t.Fatalf("%v: %d %s", args, code, errOut)
		}
	}
	analysisDir := filepath.Join(root, "design", "analysis")
	_ = os.MkdirAll(analysisDir, 0o755)
	_ = os.WriteFile(filepath.Join(analysisDir, "README.md"), []byte("# analysis\n"), 0o644)
	_ = os.WriteFile(filepath.Join(analysisDir, "notes.txt"), []byte("not a report\n"), 0o644)
	for _, name := range []string{"2026-10-13-all.md", "2026-10-06-bottlenecks.md"} { // the older day written last
		if err := os.WriteFile(filepath.Join(analysisDir, name), []byte("# Report\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	ids := func(out string) string {
		var got []string
		for _, line := range strings.Split(strings.TrimSpace(out), "\n")[1:] {
			got = append(got, strings.Fields(line)[0])
		}
		return strings.Join(got, ",")
	}
	for _, c := range []struct {
		args       []string
		report, is string
	}{
		{[]string{"--report", older}, older, "I-0001"},
		{[]string{"--report", filepath.Join(root, older)}, older, "I-0001"},
		{[]string{"--report", "latest"}, newer, "I-0002"},
		{[]string{"--report", "latest", "--all"}, newer, "I-0002,I-0003"},
	} {
		out, errOut, code := runIn(t, root, append([]string{"issue", "list"}, c.args...)...)
		if code != 0 || !strings.HasPrefix(out, "Report: "+c.report+"\n") || ids(out) != c.is {
			t.Errorf("list %v: %d %q %s, want the report %s and %s", c.args, code, out, errOut, c.report, c.is)
		}
	}

	out, errOut, code := runIn(t, root, "issue", "list", "--report", "latest", "--json")
	var got struct {
		Report string           `json:"report"`
		Issues []map[string]any `json:"issues"`
	}
	if code != 0 || json.Unmarshal([]byte(out), &got) != nil || got.Report != newer || len(got.Issues) != 1 || got.Issues[0]["id"] != "I-0002" || got.Issues[0]["status"] != "open" {
		t.Errorf("list --report latest --json: %d %s %s", code, out, errOut)
	}

	// a later report the same day, written last, is the latest, and names no issue
	later := filepath.Join(analysisDir, "2026-10-13-risk.md")
	_ = os.WriteFile(later, []byte("# Report\n"), 0o644)
	future := time.Now().Add(time.Hour)
	_ = os.Chtimes(later, future, future)
	out, _, _ = runIn(t, root, "issue", "list", "--report", "latest", "--json")
	if json.Unmarshal([]byte(out), &got) != nil || got.Report != "design/analysis/2026-10-13-risk.md" || got.Issues == nil || len(got.Issues) != 0 {
		t.Errorf("the same day's last written report: %s", out)
	}

	for _, report := range []string{"design/issues/summary.md", "design/analysis/README.md", "design/analysis/notes.txt", "../2026-10-06-bottlenecks.md"} {
		if _, errOut, code := runIn(t, root, "issue", "list", "--report", report); code == 0 || !strings.Contains(errOut, "is not an analysis report") {
			t.Errorf("--report %s should be refused: %d %s", report, code, errOut)
		}
	}
}

func TestIssueStory(t *testing.T) {
	t.Parallel()
	root := issueProject(t)
	for _, args := range [][]string{
		{"issue", "new", "Fixture was ignored", "--class", "defect", "--cost", "20m"},
		{"issue", "bump", "I-0001", "--cost", "20m"},
		{"issue", "new", "Lint on the host is v1", "--class", "efficiency"},
		{"issue", "new", "Go not on PATH", "--class", "blocker"},
		{"epic", "new", "Upkeep"},
	} {
		if _, errOut, code := runIn(t, root, args...); code != 0 {
			t.Fatalf("%v: %d %s", args, code, errOut)
		}
	}
	summary := readIssueFile(t, root, "summary.md")
	out, errOut, code := runIn(t, root, "issue", "story", "I-0001")
	if code != 0 || out != "S-0001 Fixture was ignored\n  wip/kanban/stories/S-0001-fixture-was-ignored.md\n" {
		t.Fatalf("issue story I-0001: %d %q %s", code, out, errOut)
	}
	out, errOut, code = runIn(t, root, "issue", "story", "I-0002", "--epic", "E-0001", "--json")
	var made map[string]any
	if code != 0 || json.Unmarshal([]byte(out), &made) != nil {
		t.Fatalf("issue story I-0002 --json: %d %s %s", code, out, errOut)
	}
	want := map[string]any{"id": "S-0002", "title": "Lint on the host is v1", "nature": "improvement", "path": "wip/kanban/stories/S-0002-lint-on-the-host-is-v1.md", "issue": "I-0002", "draft": true, "committed": false}
	for k, v := range want {
		if made[k] != v {
			t.Errorf("issue story --json %s = %v, want %v", k, made[k], v)
		}
	}
	if _, ok := made["cost_of_delay"]; ok {
		t.Errorf("an issue with no cost gives no cost of delay: %v", made["cost_of_delay"])
	}
	for file, nature := range map[string]string{"S-0001-fixture-was-ignored.md": "remediation", "S-0002-lint-on-the-host-is-v1.md": "improvement"} {
		data, _ := os.ReadFile(filepath.Join(root, "wip", "kanban", "stories", file))
		if !strings.Contains(string(data), "\nnature: "+nature+"\n") || !strings.Contains(string(data), "\nstatus: backlog\n") || !strings.Contains(string(data), "\ndraft: true\n") {
			t.Errorf("%s should be a draft %s story in backlog:\n%s", file, nature, data)
		}
	}
	// S-0203: the issue's cost and count give the story's time lost per
	// cycle, set by flai and explained in its Notes
	data, _ := os.ReadFile(filepath.Join(root, "wip", "kanban", "stories", "S-0001-fixture-was-ignored.md"))
	for _, want := range []string{"\n    time_lost_per_cycle: 40m\n    by: flai\n", "time_lost_per_cycle 40m: 20m per occurrence × 2 occurrences ÷ 1 cycle of 168h"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("S-0001 should carry %q:\n%s", want, data)
		}
	}
	if data, _ := os.ReadFile(filepath.Join(root, "wip", "kanban", "stories", "S-0002-lint-on-the-host-is-v1.md")); strings.Contains(string(data), "cost_of_delay") {
		t.Errorf("an issue with no cost gives no cost of delay:\n%s", data)
	}
	epic, _ := os.ReadFile(filepath.Join(root, "wip", "kanban", "epics", "E-0001-upkeep.md"))
	if !strings.Contains(string(epic), "S-0002") {
		t.Errorf("the epic should link the story made under it:\n%s", epic)
	}
	for f, id := range map[string]string{"I-0001-fixture-was-ignored.md": "S-0001", "I-0002-lint-on-the-host-is-v1.md": "S-0002"} {
		if data := readIssueFile(t, root, f); !strings.Contains(string(data), "## Remediation\n\nStory "+id+" remediates this issue, created from it at 2026-09-15T21:00:00Z.\n") {
			t.Errorf("the issue's Remediation section should name %s:\n%s", id, data)
		}
	}
	if string(summary) != string(readIssueFile(t, root, "summary.md")) {
		t.Error("issue story should not change design/issues/summary.md")
	}

	storyFiles := func() int {
		m, _ := filepath.Glob(filepath.Join(root, "wip", "kanban", "stories", "*.md"))
		return len(m)
	}
	_, errOut, code = runIn(t, root, "issue", "story", "I-0001")
	if code == 0 || !strings.Contains(errOut, "already linked by open story S-0001") || storyFiles() != 2 {
		t.Errorf("an issue an open story links should be refused, naming it: %d %s", code, errOut)
	}
	if _, errOut, code := runIn(t, root, "issue", "close", "I-0003", "--reason", "fixed"); code != 0 {
		t.Fatalf("close: %s", errOut)
	}
	before, _ := os.ReadFile(filepath.Join(root, "design", "issues", "I-0003-go-not-on-path.md"))
	_, errOut, code = runIn(t, root, "issue", "story", "I-0003")
	after, _ := os.ReadFile(filepath.Join(root, "design", "issues", "I-0003-go-not-on-path.md"))
	if code == 0 || !strings.Contains(errOut, "I-0003 is closed") || storyFiles() != 2 || string(before) != string(after) {
		t.Errorf("a closed issue should be refused with nothing changed: %d %s", code, errOut)
	}
}

// The dashboard makes a story from an issue as it makes any item: as the
// manifest's owner, committed on its own with its trailer, and with it the
// issue that now names it (S-0203). An issue in another story's worktree is
// named there and committed on that story's branch, never in the main
// checkout (I-0456).
func TestIssueStoryAutocommit(t *testing.T) {
	t.Parallel()
	root := bodyProject(t)
	if _, errOut, code := runIn(t, root, "issue", "new", "Fixture was ignored", "--class", "defect"); code != 0 {
		t.Fatalf("issue new: %s", errOut)
	}
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "the issue")
	out, errOut, code := runIn(t, root, "issue", "story", "I-0001", "--epic", "E-0001", "--owner", "olive", "--autocommit", "--trailer", "Created-with: flaiover", "--json")
	var made struct {
		ID, Path, Commit string
		Committed        bool
	}
	if code != 0 || json.Unmarshal([]byte(out), &made) != nil {
		t.Fatalf("issue story --autocommit: %d %s %s", code, out, errOut)
	}
	if made.ID != "S-0001" || !made.Committed || made.Commit == "" {
		t.Errorf("the story should be made and committed: %+v", made)
	}
	if data, _ := os.ReadFile(filepath.Join(root, made.Path)); !strings.Contains(string(data), "\nowner: olive\n") {
		t.Errorf("the story should be owned by --owner:\n%s", data)
	}
	show := gitIn(t, root, "show", "--stat", "--format=%s|%b", "HEAD")
	if !strings.HasPrefix(show, "chore: [S-0001] create story: Fixture was ignored|Created-with: flaiover") {
		t.Errorf("commit: %s", show)
	}
	if !strings.Contains(show, "S-0001-fixture-was-ignored.md") || !strings.Contains(show, "E-0001-workbench.md") || !strings.Contains(show, "I-0001-fixture-was-ignored.md") || !strings.Contains(show, "3 files changed") {
		t.Errorf("the commit should hold the story, its epic, and the issue only: %s", show)
	}
	if data := readIssueFile(t, root, "I-0001-fixture-was-ignored.md"); !strings.Contains(string(data), "Story S-0001 remediates this issue") {
		t.Errorf("the committed issue should name the story:\n%s", data)
	}
	if st := strings.TrimSpace(gitIn(t, root, "status", "--porcelain")); st != "" {
		t.Errorf("nothing should be left uncommitted: %q", st)
	}

	wt := branchIssueWorktree(t, root)
	out, errOut, code = runIn(t, root, "issue", "story", "I-0002", "--story", "S-0005", "--autocommit", "--json")
	if code != 0 || json.Unmarshal([]byte(out), &made) != nil || made.ID != "S-0006" || !made.Committed {
		t.Fatalf("issue story --story --autocommit: %d %s %s", code, out, errOut)
	}
	if show := gitIn(t, root, "show", "--stat", "--format=%s", "HEAD"); !strings.Contains(show, "S-0006-only-on-the-branch.md") || !strings.Contains(show, "1 file changed") {
		t.Errorf("the commit should hold the story only, not the worktree's issue: %s", show)
	}
	if data := readIssueFile(t, wt, "I-0002-only-on-the-branch.md"); !strings.Contains(string(data), "Story S-0006 remediates this issue") {
		t.Errorf("the worktree's issue should name the story:\n%s", data)
	}
	if st := gitIn(t, wt, "status", "--porcelain"); st != "" {
		t.Errorf("nothing should be left uncommitted in the worktree: %q", st)
	}
	if st := strings.TrimSpace(gitIn(t, root, "status", "--porcelain")); st != "" {
		t.Errorf("nothing should be left uncommitted in the main checkout: %q", st)
	}
}

// S-0227: the story made from an issue an analyzer was charged to carries
// the analyzer's entry, as do its epic, and with --autocommit both are
// committed with it; the issue keeps its entry. A story made from an issue
// with no usage has none.
func TestIssueStoryCarriesTheIssuesStrategicUsage(t *testing.T) {
	t.Parallel()
	root := bodyProject(t)
	for _, title := range []string{"Review waits a day", "Fixture was ignored"} {
		if _, errOut, code := runIn(t, root, "issue", "new", title, "--class", "efficiency"); code != 0 {
			t.Fatalf("issue new: %s", errOut)
		}
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	models := []usage.Model{{Model: "claude-opus-5-5", Input: 1, Output: 200, CacheRead: 5000, CacheWrite: 300, Cost: 0.42}}
	if _, err := issues.ChargeStrategic(repo, "I-0001", workitem.ActivityAnalyzer, &usage.Usage{Seconds: 723, Models: models}); err != nil {
		t.Fatal(err)
	}
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "the issues")

	if _, errOut, code := runIn(t, root, "issue", "story", "I-0001", "--epic", "E-0001", "--autocommit"); code != 0 {
		t.Fatalf("issue story: %s", errOut)
	}
	if st := strings.TrimSpace(gitIn(t, root, "status", "--porcelain")); st != "" {
		t.Errorf("the charged story and epic should be committed with the story: %q", st)
	}
	for _, id := range []string{"S-0001", "E-0001"} {
		it, err := repo.Get(id)
		if err != nil {
			t.Fatal(err)
		}
		if u := it.Usage; u == nil || len(u.Strategic) != 1 || u.Strategic[0].Kind != workitem.ActivityAnalyzer || u.Strategic[0].Seconds != 723 || !u.Strategic[0].Estimated ||
			len(u.Strategic[0].Models) != 1 || u.Strategic[0].Models[0] != models[0] {
			t.Errorf("%s should carry the issue's analyzer entry: %+v", id, it.Usage)
		}
	}
	if story, _ := repo.Get("S-0001"); !strings.Contains(story.Body, "Strategic usage carried over from I-0001: analyzer 12m3s, 0.4200 USD.") {
		t.Errorf("the story's Notes should say what it carries:\n%s", story.Body)
	}
	is, err := issues.Get(repo, "I-0001")
	if err != nil {
		t.Fatal(err)
	}
	if u := is.Usage; u == nil || len(u.Strategic) != 1 || u.Strategic[0].Seconds != 723 || u.Strategic[0].Cost() != 0.42 {
		t.Errorf("the issue should keep its entry: %+v", is.Usage)
	}

	if _, errOut, code := runIn(t, root, "issue", "story", "I-0002"); code != 0 {
		t.Fatalf("issue story I-0002: %s", errOut)
	}
	data, _ := os.ReadFile(filepath.Join(root, "wip", "kanban", "stories", "S-0002-fixture-was-ignored.md"))
	if strings.Contains(string(data), "usage") || strings.Contains(string(data), "Strategic usage") {
		t.Errorf("a story made from an issue with no usage has none:\n%s", data)
	}
}

func readIssueFile(t *testing.T, root, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, "design", "issues", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// A story's issues are committed on its branch, so until it is accepted
// they are in its worktree and not in the main checkout: --story reads them
// there and names the story there, and the story made from one goes to wip/
// in the main checkout.
func TestIssueStoryWorktree(t *testing.T) {
	t.Parallel()
	root := bodyProject(t)
	if _, errOut, code := runIn(t, root, "issue", "new", "On main", "--class", "efficiency", "--story", "S-0004"); code != 0 {
		t.Fatalf("issue new in the root: %s", errOut)
	}
	// the worktree holds main's issues as of its last sync, and its own
	wt := branchIssueWorktree(t, root)

	out, _, _ := runIn(t, root, "issue", "list", "--story", "S-5")
	if !strings.Contains(out, "Only on the branch") || strings.Contains(out, "On main") {
		t.Errorf("list --story should read the story's worktree:\n%s", out)
	}
	out, _, _ = runIn(t, root, "issue", "list")
	if !strings.Contains(out, "On main") || strings.Contains(out, "Only on the branch") {
		t.Errorf("list without --story should read the root:\n%s", out)
	}
	out, _, _ = runIn(t, root, "issue", "list", "--story", "S-0006")
	if strings.TrimSpace(out) != "" {
		t.Errorf("a story with no worktree reads the root, where none names it:\n%s", out)
	}

	if _, errOut, code := runIn(t, root, "issue", "story", "I-0002"); code == 0 || !strings.Contains(errOut, "I-0002 not found") {
		t.Errorf("without --story the issue is read from the root, which has no I-0002: %d %s", code, errOut)
	}
	out, errOut, code := runIn(t, root, "issue", "story", "I-0002", "--story", "S-5")
	if code != 0 || out != "S-0006 Only on the branch\n  wip/kanban/stories/S-0006-only-on-the-branch.md\ncommit: "+gitIn(t, wt, "rev-parse", "HEAD")[:12]+
		" docs: [S-0005] link I-0002 Only on the branch to S-0006, made from it\ntouches: nothing to add\n" {
		t.Fatalf("issue story --story: %d %q %s", code, out, errOut)
	}
	if _, err := os.Stat(filepath.Join(wt, "wip", "kanban", "stories", "S-0006-only-on-the-branch.md")); err == nil {
		t.Error("the story should be made in the main checkout's wip, not the worktree's")
	}
	if data := readIssueFile(t, wt, "I-0002-only-on-the-branch.md"); !strings.Contains(string(data), "Story S-0006 remediates this issue") {
		t.Errorf("the issue in the worktree should name the story:\n%s", data)
	}
	if _, err := os.Stat(filepath.Join(root, "design", "issues", "I-0002-only-on-the-branch.md")); err == nil {
		t.Error("the worktree's issue should not be written to the main checkout")
	}
	out, _, _ = runIn(t, root, "issue", "list", "--story", "S-0005", "--json")
	var list []map[string]any
	if json.Unmarshal([]byte(out), &list) != nil || len(list) != 1 || list[0]["title"] != "Only on the branch" || list[0]["story"] != "S-0006" {
		t.Errorf("list --story --json should give the worktree's issue, linked by S-0006: %s", out)
	}
	_, errOut, code = runIn(t, root, "issue", "story", "I-0002", "--story", "S-0005")
	if code == 0 || !strings.Contains(errOut, "already linked by open story S-0006") {
		t.Errorf("the worktree's issue, now linked, should be refused: %d %s", code, errOut)
	}
}

// branchIssueWorktree gives the project at root, which holds I-0001, an
// in-progress story S-0005 with its worktree, which it returns, and commits
// I-0002 "Only on the branch" on its branch. Both checkouts are clean.
func branchIssueWorktree(t *testing.T, root string) string {
	t.Helper()
	storyIn(t, root, "S-0005", "in-progress")
	writeIn(t, root, "design/conventions/README.md", "# c\n")
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "the recording story")
	wt := filepath.Join(root, ".flai-cache", "worktrees", "S-0005")
	gitIn(t, root, "worktree", "add", "-q", "-b", "story/S-0005", wt, "main")
	if _, errOut, code := runIn(t, wt, "issue", "new", "Only on the branch", "--class", "defect", "--story", "S-0005", "--commit"); code != 0 {
		t.Fatalf("issue new in the worktree: %s", errOut)
	}
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "its touches")
	return wt
}

// I-0456: flai issue story --story commits the issue that names the new
// story, and summary.md, on the recording story's branch, so that story's
// worktree is as clean as it was; what else the worktree holds uncommitted
// stays so, and --json gives the commit.
func TestIssueStoryCommitsTheIssueOnTheRecordingStorysBranch(t *testing.T) {
	t.Parallel()
	root := bodyProject(t)
	if _, errOut, code := runIn(t, root, "issue", "new", "On main", "--class", "efficiency"); code != 0 {
		t.Fatalf("issue new in the root: %s", errOut)
	}
	wt := branchIssueWorktree(t, root)
	writeIn(t, wt, "scratch.md", "not the command's\n")
	before := gitIn(t, wt, "rev-list", "--count", "main..HEAD")

	out, errOut, code := runIn(t, root, "issue", "story", "I-0002", "--story", "S-0005", "--trailer", "Co-Authored-By: t <t@t>", "--json")
	var made struct {
		ID           string
		Committed    bool
		IssueCommit  struct{ Hash, Subject string } `json:"issue_commit"`
		CommitFailed string                         `json:"issue_commit_error"`
	}
	if code != 0 || json.Unmarshal([]byte(out), &made) != nil {
		t.Fatalf("issue story --story: %d %s %s", code, out, errOut)
	}
	subject := "docs: [S-0005] link I-0002 Only on the branch to " + made.ID + ", made from it"
	if made.Committed || made.CommitFailed != "" || made.IssueCommit.Subject != subject || made.IssueCommit.Hash != gitIn(t, wt, "rev-parse", "HEAD") {
		t.Errorf("the issue should be committed, and the story left: %s", out)
	}
	if got := gitIn(t, wt, "log", "-1", "--format=%B"); got != subject+"\n\nCo-Authored-By: t <t@t>" {
		t.Errorf("the commit's message: %q", got)
	}
	if before != "1" || gitIn(t, wt, "rev-list", "--count", "main..HEAD") != "2" {
		t.Errorf("one commit should be added to the story's branch: %s", gitIn(t, wt, "log", "--oneline", "main..HEAD"))
	}
	for _, f := range committedFiles(t, wt) {
		if f != "design/issues/I-0002-only-on-the-branch.md" && f != "design/issues/summary.md" {
			t.Errorf("the commit should hold the issue and the summary only: %s", f)
		}
	}
	if st := gitIn(t, wt, "status", "--porcelain"); st != "?? scratch.md" {
		t.Errorf("the worktree should hold only its other file uncommitted: %q", st)
	}
	if st := gitIn(t, root, "status", "--porcelain"); st != "?? wip/kanban/stories/"+made.ID+"-only-on-the-branch.md" {
		t.Errorf("the main checkout should hold only the new story uncommitted: %q", st)
	}
}

// I-0456: with a rebase unfinished in the recording story's worktree, or a
// job of flai serve's running in it, flai issue story --story is refused,
// saying so, and writes nothing in either checkout.
func TestIssueStoryIsRefusedDuringARebaseOrAJob(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		begin func(t *testing.T, root, wt string)
		want  string
	}{
		"rebase": {func(t *testing.T, _, wt string) {
			if err := os.MkdirAll(gitIn(t, wt, "rev-parse", "--path-format=absolute", "--git-path", "rebase-merge"), 0o755); err != nil {
				t.Fatal(err)
			}
		}, "a rebase is unfinished in "},
		"job": {func(t *testing.T, root, _ string) {
			dir := closeout.Dir(filepath.Join(root, ".flai-cache"))
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := closeout.WriteJob(dir, closeout.Job{ID: "S-0005-20261208T090000Z", Story: "S-0005", By: "agent-S-0005", Started: time.Now(),
				ServePID: os.Getpid(), ServeStart: proc.Started(os.Getpid())}); err != nil {
				t.Fatal(err)
			}
		}, "S-0005's close-out job S-0005-20261208T090000Z runs in its worktree"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			root := bodyProject(t)
			if _, errOut, code := runIn(t, root, "issue", "new", "On main", "--class", "efficiency"); code != 0 {
				t.Fatalf("issue new in the root: %s", errOut)
			}
			wt := branchIssueWorktree(t, root)
			head := gitIn(t, wt, "rev-parse", "HEAD")
			c.begin(t, root, wt)
			_, errOut, code := runIn(t, root, "issue", "story", "I-0002", "--story", "S-0005", "--autocommit")
			if code == 0 || !strings.Contains(errOut, c.want) || !strings.Contains(errOut, "nothing was written") {
				t.Errorf("not refused: %d %s", code, errOut)
			}
			if got := gitIn(t, wt, "rev-parse", "HEAD"); got != head {
				t.Errorf("the branch moved from %s to %s", head, got)
			}
			for _, dir := range []string{root, wt} {
				if st := gitIn(t, dir, "status", "--porcelain"); st != "" {
					t.Errorf("a refusal should write nothing in %s: %q", dir, st)
				}
			}
		})
	}
}

// storyIn writes a story in the given state to the project at root.
func storyIn(t *testing.T, root, id, status string) {
	t.Helper()
	writeIn(t, root, "wip/kanban/stories/"+id+"-story.md", "---\nid: "+id+"\ntype: story\nnature: feature\ntitle: Story\nstatus: "+status+
		"\nowner: agent\ncreated: 2026-12-01T09:00:00Z\nupdated: 2026-12-01T09:00:00Z\ntransitions: []\ntags: []\n---\n\n# "+id+
		" Story\n\n## Goal\ng\n\n## Acceptance criteria\n- [ ] works\n\n## Tasks\n\n## Notes\n")
}

// I-0449: an issue a story in progress committed on its branch, absent from
// main, is listed by flai issue list --open-stories with the story that
// recorded it and its state, and not by a plain flai issue list. An issue
// main holds is listed once, from main, even when the branch changed it; one
// whose ID main uses for another issue is listed apart; a story in review
// counts; a story with no worktree is left out.
func TestIssueListOpenStories(t *testing.T) {
	t.Parallel()
	root := issueProject(t)
	storyIn(t, root, "S-0005", "in-progress")
	storyIn(t, root, "S-0006", "review")
	storyIn(t, root, "S-0007", "in-progress")
	if _, errOut, code := runIn(t, root, "issue", "new", "On main", "--class", "defect", "--story", "S-0007"); code != 0 {
		t.Fatalf("issue new in the root: %s", errOut)
	}
	// each worktree holds main's issues as of its last sync, and its own
	branch := func(story string, args ...[]string) {
		t.Helper()
		wt := filepath.Join(root, ".flai-cache", "worktrees", story)
		_ = os.MkdirAll(filepath.Join(wt, "design", "issues"), 0o755)
		for _, f := range []string{"system-flow.yaml", "design/issues/I-0001-on-main.md"} {
			data, _ := os.ReadFile(filepath.Join(root, f))
			_ = os.WriteFile(filepath.Join(wt, f), data, 0o644)
		}
		for _, a := range args {
			if _, errOut, code := runIn(t, wt, a...); code != 0 {
				t.Fatalf("%v in %s's worktree: %s", a, story, errOut)
			}
		}
	}
	branch("S-0005",
		[]string{"issue", "bump", "I-0001", "--story", "S-0005"},
		[]string{"issue", "new", "Harness fails every second run", "--class", "defect", "--story", "S-0005"})
	branch("S-0006",
		[]string{"issue", "new", "Found in review", "--class", "defect", "--story", "S-0006"},
		[]string{"issue", "new", "Fixed on the branch", "--class", "defect", "--story", "S-0006"},
		[]string{"issue", "close", "I-0003", "--reason", "fixed"})
	if _, errOut, code := runIn(t, root, "issue", "new", "Second on main", "--class", "defect"); code != 0 {
		t.Fatalf("issue new in the root: %s", errOut)
	}

	type row struct {
		ID         string `json:"id"`
		Title      string `json:"title"`
		Count      int    `json:"count"`
		RecordedBy *struct {
			Story string `json:"story"`
			State string `json:"state"`
		} `json:"recorded_by"`
	}
	rows := func(args ...string) string {
		t.Helper()
		out, errOut, code := runIn(t, root, append([]string{"issue", "list", "--json"}, args...)...)
		var list []row
		if code != 0 || json.Unmarshal([]byte(out), &list) != nil {
			t.Fatalf("list --json %v: %d %s %s", args, code, out, errOut)
		}
		var s []string
		for _, r := range list {
			by := "main"
			if r.RecordedBy != nil {
				by = r.RecordedBy.Story + " " + r.RecordedBy.State
			}
			s = append(s, fmt.Sprintf("%s %s %d %s", r.ID, r.Title, r.Count, by))
		}
		return strings.Join(s, "; ")
	}
	if got, want := rows(), "I-0001 On main 1 main; I-0002 Second on main 1 main"; got != want {
		t.Errorf("a plain list reads main alone:\n got %s\nwant %s", got, want)
	}
	want := "I-0001 On main 1 main; I-0002 Second on main 1 main; I-0002 Harness fails every second run 1 S-0005 in-progress; I-0002 Found in review 1 S-0006 review"
	if got := rows("--open-stories"); got != want {
		t.Errorf("list --open-stories --json:\n got %s\nwant %s", got, want)
	}
	if got, want := rows("--open-stories", "--all"), want+"; I-0003 Fixed on the branch 1 S-0006 review"; got != want {
		t.Errorf("list --open-stories --all --json:\n got %s\nwant %s", got, want)
	}
	if out, _, _ := runIn(t, root, "issue", "list", "--json"); strings.Contains(out, "recorded_by") {
		t.Errorf("main's rows carry no recorded_by: %s", out)
	}

	out, errOut, code := runIn(t, root, "issue", "list", "--open-stories")
	if code != 0 || strings.Count(out, "On main") != 1 || strings.Contains(out, "Fixed on the branch") ||
		!strings.Contains(out, "Harness fails every second run  (recorded by S-0005, in progress, on its branch until accepted)\n") ||
		!strings.Contains(out, "Found in review  (recorded by S-0006, review, on its branch until accepted)\n") {
		t.Errorf("list --open-stories: %d %s %s", code, out, errOut)
	}
	for _, args := range [][]string{{"--story", "S-0005"}, {"--report", "latest"}} {
		_, errOut, code := runIn(t, root, append([]string{"issue", "list", "--open-stories"}, args...)...)
		if code == 0 || !strings.Contains(errOut, "--open-stories lists every story's issues, so it is refused with --story or --report") {
			t.Errorf("--open-stories with %v should be refused: %d %s", args, code, errOut)
		}
	}
}

func TestIssueCommands(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	_ = os.MkdirAll(filepath.Join(root, "design", "conventions"), 0o755)
	_ = os.WriteFile(filepath.Join(root, "design", "conventions", "README.md"), []byte("# c\n"), 0o644)
	out, errOut, code := runIn(t, root, "issue", "new", "Go not on PATH", "--class", "blocker", "--cost", "3m")
	if code != 0 || !strings.HasPrefix(out, "I-0001 Go not on PATH") {
		t.Fatalf("new: %d %s %s", code, out, errOut)
	}
	_, errOut, code = runIn(t, root, "issue", "new", "no class")
	if code == 0 || !strings.Contains(errOut, "class") {
		t.Fatalf("class required: %s", errOut)
	}
	out, _, code = runIn(t, root, "issue", "bump", "I-0001", "--cost", "5m", "--note", "again")
	if code != 0 || !strings.Contains(out, "count 2, avg cost 4m") {
		t.Fatalf("bump: %s", out)
	}
	sum, _ := os.ReadFile(filepath.Join(root, "design", "issues", "summary.md"))
	if !strings.Contains(string(sum), "| [I-0001](I-0001-go-not-on-path.md) | blocker | Go not on PATH | 2 | 4m | 8m |") {
		t.Errorf("summary after bump:\n%s", sum)
	}
	out, _, _ = runIn(t, root, "prime")
	if !strings.HasSuffix(strings.TrimSpace(out), "design/issues/summary.md") {
		t.Errorf("prime should end with the summary when issues are open:\n%s", out)
	}
	out, _, _ = runIn(t, root, "prime", "--cat")
	if !strings.Contains(out, "open issues\n===") || !strings.Contains(out, "[I-0001]") {
		t.Errorf("prime --cat should include the table:\n%s", out)
	}
	out, _, code = runIn(t, root, "issue", "list", "--json")
	var list []map[string]any
	if code != 0 || json.Unmarshal([]byte(out), &list) != nil || len(list) != 1 || list[0]["count"].(float64) != 2 {
		t.Fatalf("list json: %s", out)
	}
	out, _, code = runIn(t, root, "issue", "close", "I-0001", "--reason", "fixed")
	if code != 0 || !strings.Contains(out, "I-0001 closed") {
		t.Fatalf("close: %s", out)
	}
	out, _, _ = runIn(t, root, "issue", "summary")
	if strings.TrimSpace(out) != "no open issues" {
		t.Errorf("summary after close: %s", out)
	}
	out, _, _ = runIn(t, root, "prime")
	if strings.Contains(out, "summary.md") {
		t.Error("prime should not list the summary when nothing is open")
	}
	out, _, _ = runIn(t, root, "check")
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "issues.") {
			t.Errorf("check reports an issues finding after the commands: %s", line)
		}
	}
}

// I-0065: an issue another story recorded, committed on its branch or not
// yet committed in its worktree, holds its number, so a third story's issue
// takes the next one.
func TestIssueNewNumbersPastEveryStorysIssues(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("needs git")
	}
	root := bodyProject(t)
	writeIssue := func(dir, name string) {
		t.Helper()
		path := filepath.Join(dir, "design", "issues", name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("---\nid: "+name[:6]+"\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	worktree := func(story string) string {
		t.Helper()
		wt := filepath.Join(root, ".flai-cache", "worktrees", story)
		gitIn(t, root, "worktree", "add", "-q", "-b", "story/"+story, wt)
		return wt
	}
	writeIssue(root, "I-0001-on-main.md")
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "on main")

	one := worktree("S-0001")
	writeIssue(one, "I-0002-committed-on-its-branch.md")
	gitIn(t, one, "add", "-A")
	gitIn(t, one, "commit", "-q", "-m", "one")
	gitIn(t, root, "worktree", "remove", one)
	writeIssue(worktree("S-0002"), "I-0003-uncommitted-in-its-worktree.md")

	out, errOut, code := runIn(t, worktree("S-0003"), "issue", "new", "Third story's issue", "--class", "defect")
	if code != 0 || !strings.HasPrefix(out, "I-0004 Third story's issue\n") {
		t.Errorf("issue new in a third story's worktree should be I-0004: %d %q %s", code, out, errOut)
	}
}

// S-0224: the analyzer files a finding with its impact and the report that
// found it; with --report an open issue of the same title is bumped, not
// duplicated, and --json says which; bump with --report links a report and
// updates the impact; anything bad is refused with nothing written.
func TestIssueNewAndBumpWithImpactAndReport(t *testing.T) {
	t.Parallel()
	root := issueProject(t)
	report := "design/analysis/2026-10-06-bottlenecks.md"
	issueFiles := func() []string {
		m, _ := filepath.Glob(filepath.Join(root, "design", "issues", "I-*.md"))
		return m
	}
	filed := func(args ...string) map[string]any {
		t.Helper()
		out, errOut, code := runIn(t, root, append([]string{"issue", "new"}, args...)...)
		var got map[string]any
		if code != 0 || json.Unmarshal([]byte(out), &got) != nil {
			t.Fatalf("issue new %v: %d %s %s", args, code, out, errOut)
		}
		return got
	}
	got := filed("Review waits a day", "--class", "efficiency", "--revenue-per-week", "1200", "--time-lost-per-cycle", "240m",
		"--evidence", "Twelve stories waited 18h on average.", "--report", report, "--story", "S-0224", "--json")
	if got["id"] != "I-0001" || got["outcome"] != "opened" || !strings.HasSuffix(got["path"].(string), "I-0001-review-waits-a-day.md") {
		t.Errorf("new --report --json: %v", got)
	}
	data := string(readIssueFile(t, root, "I-0001-review-waits-a-day.md"))
	for _, want := range []string{"Story: S-0224.\nReport: " + report + ".\nFirst occurrence.\n",
		"## Impact\nTwelve stories waited 18h on average.\n\n- revenue_per_week: 1200\n- time_lost_per_cycle: 4h\n\n## Remediation\n",
		"Found by the analysis in [2026-10-06-bottlenecks.md](../analysis/2026-10-06-bottlenecks.md).\n"} {
		if !strings.Contains(data, want) {
			t.Errorf("the issue should hold %q:\n%s", want, data)
		}
	}

	got = filed("Review waits a day", "--class", "efficiency", "--penalty-per-week", "300", "--report", "design/analysis/2026-10-13-all.md", "--json")
	if got["id"] != "I-0001" || got["outcome"] != "bumped" || got["count"].(float64) != 2 || len(issueFiles()) != 1 {
		t.Errorf("the same title with --report is bumped: %v %v", got, issueFiles())
	}
	out, errOut, code := runIn(t, root, "issue", "new", "Review waits a day", "--class", "efficiency", "--report", "design/analysis/2026-10-13-all.md")
	if code != 0 || out != "I-0001 Review waits a day\n  design/issues/I-0001-review-waits-a-day.md\n  already recorded from this report; nothing changed\n" {
		t.Errorf("the same report again: %d %q %s", code, out, errOut)
	}
	out, errOut, code = runIn(t, root, "issue", "new", "Review waits a day", "--class", "efficiency")
	if code != 0 || !strings.HasPrefix(out, "I-0002 Review waits a day\n") || strings.Contains(out, "opened") {
		t.Errorf("without --report the same title is a new issue, said as before: %d %q %s", code, out, errOut)
	}

	out, errOut, code = runIn(t, root, "issue", "bump", "I-0002", "--report", report, "--time-lost-per-cycle", "2h", "--evidence", "Seen in the same report.")
	if code != 0 || out != "I-0002 count 2, avg cost -\n" {
		t.Errorf("bump with --report: %d %q %s", code, out, errOut)
	}
	data = string(readIssueFile(t, root, "I-0002-review-waits-a-day.md"))
	for _, want := range []string{"Report: " + report + ".\nOccurred again.\n\n## Impact\nSeen in the same report.\n\n- time_lost_per_cycle: 2h\n\n## Remediation\n",
		"](../analysis/2026-10-06-bottlenecks.md).\n"} {
		if !strings.Contains(data, want) {
			t.Errorf("bump with --report should link the report and add the impact, %q:\n%s", want, data)
		}
	}

	before := map[string]string{}
	for _, f := range append(issueFiles(), filepath.Join(root, "design", "issues", "summary.md")) {
		b, _ := os.ReadFile(f)
		before[f] = string(b)
	}
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"issue", "new", "Bad", "--class", "defect", "--revenue-per-week", "lots"}, "not an amount of zero or more"},
		{[]string{"issue", "new", "Bad", "--class", "defect", "--penalty-per-week", "-1"}, "not an amount of zero or more"},
		{[]string{"issue", "new", "Bad", "--class", "defect", "--time-lost-per-cycle", "0"}, "not a duration longer than zero"},
		{[]string{"issue", "new", "Bad", "--class", "defect", "--report", "design/issues/summary.md"}, "not an analysis report"},
		{[]string{"issue", "new", "Review waits a day", "--class", "efficiency", "--report", report, "--time-lost-per-cycle", "soon"}, "not a duration"},
		{[]string{"issue", "bump", "I-0001", "--penalty-per-week", "x"}, "not an amount"},
		{[]string{"issue", "bump", "I-0001", "--time-lost-per-cycle", "-4h"}, "not a duration longer than zero"},
		{[]string{"issue", "bump", "I-0001", "--report", "design/analysis/notes.txt"}, "not an analysis report"},
	} {
		if _, errOut, code := runIn(t, root, c.args...); code == 0 || !strings.Contains(errOut, c.want) {
			t.Errorf("%v should be refused with %q: %d %s", c.args, c.want, code, errOut)
		}
	}
	if len(issueFiles()) != 2 {
		t.Errorf("a refusal wrote an issue: %v", issueFiles())
	}
	for f, b := range before {
		if after, _ := os.ReadFile(f); string(after) != b {
			t.Errorf("a refusal changed %s:\n%s", f, after)
		}
	}
}

// S-0275: flai issue new, bump, and close --commit, in a story's worktree,
// each commit the issue's file and summary.md, and nothing else, on the
// story's branch with the story's prefix and widen the story's touches in
// the main checkout to them, in text and in JSON.
func TestIssueCommandsCommitOnTheStoryBranch(t *testing.T) {
	t.Parallel()
	root, wt := storyCommitProject(t)
	const title = "Lint cache is shared between worktrees"

	out, errOut, code := runIn(t, wt, "issue", "new", title, "--class", "defect", "--cost", "10m", "--commit", "--trailer", "Co-Authored-By: T <t@t>")
	if code != 0 {
		t.Fatalf("issue new --commit: %d %s %s", code, out, errOut)
	}
	file := "design/issues/I-0001-lint-cache-is-shared-between-worktrees.md"
	subject := "docs: [S-0001] record I-0001 " + title
	for _, want := range []string{
		"I-0001 " + title + "\n",
		"commit: " + short(gitIn(t, wt, "rev-parse", "HEAD")) + " " + subject + "\n",
		"touches: added to S-0001: " + file + ", design/issues/summary.md\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	if got := storyCommits(t, wt); len(got) != 1 || got[0] != subject {
		t.Errorf("one commit on story/S-0001: %q", got)
	}
	if got := strings.Join(committedFiles(t, wt), ","); got != file+",design/issues/summary.md" {
		t.Errorf("the commit holds the issue and the summary only: %s", got)
	}
	if msg := gitIn(t, wt, "log", "-1", "--format=%B"); !strings.HasSuffix(msg, "\n\nCo-Authored-By: T <t@t>") {
		t.Errorf("the trailer ends the message: %q", msg)
	}
	leftAlone(t, wt)
	if got := strings.Join(storyTouches(t, root), ","); got != file+",design/issues/summary.md" {
		t.Errorf("S-0001's touches in the main checkout: %s", got)
	}

	type committed struct {
		ID           string   `json:"id"`
		Count        int      `json:"count"`
		Status       string   `json:"status"`
		Outcome      *string  `json:"outcome"`
		TouchesAdded []string `json:"touches_added"`
		Commit       *struct {
			Hash, Subject string
			Paths         []string
		} `json:"commit"`
	}
	for _, c := range []struct {
		args         []string
		verb, status string
		count, made  int
	}{
		{[]string{"issue", "bump", "I-0001", "--cost", "20m", "--commit", "--json"}, "bump", "open", 2, 2},
		{[]string{"issue", "close", "I-0001", "--reason", "fixed by S-0001", "--commit", "--json"}, "close", "closed", 2, 3},
	} {
		out, errOut, code := runIn(t, wt, c.args...)
		if code != 0 {
			t.Fatalf("%v: %d %s %s", c.args, code, out, errOut)
		}
		var res committed
		if err := json.Unmarshal([]byte(out), &res); err != nil {
			t.Fatalf("%v: %v\n%s", c.args, err, out)
		}
		want := "docs: [S-0001] " + c.verb + " I-0001 " + title
		if res.ID != "I-0001" || res.Count != c.count || res.Status != c.status || res.Outcome != nil || res.Commit == nil || res.Commit.Subject != want ||
			res.Commit.Hash != gitIn(t, wt, "rev-parse", "HEAD") || strings.Join(res.Commit.Paths, ",") != file+",design/issues/summary.md" {
			t.Errorf("%v: %s", c.args, out)
		}
		if res.TouchesAdded == nil || len(res.TouchesAdded) != 0 {
			t.Errorf("%v: the touches cover the issue already, so touches_added is []: %s", c.args, out)
		}
		if got := storyCommits(t, wt); len(got) != c.made || got[0] != want {
			t.Errorf("%v: commits on story/S-0001: %q", c.args, got)
		}
	}
	leftAlone(t, wt)

	// without --commit the JSON is as it was, and nothing is committed
	out, _, code = runIn(t, wt, "issue", "new", "Another", "--class", "defect", "--json")
	if code != 0 || strings.Contains(out, "touches_added") || strings.Contains(out, `"commit"`) || len(storyCommits(t, wt)) != 3 {
		t.Errorf("issue new without --commit: %d %s", code, out)
	}
}

// S-0275: flai issue new, bump, and close --autocommit, as the dashboard's
// host channel runs them in the main checkout, each commit the issue's file
// and summary.md on their own with the trailers, in text and in JSON, and
// --commit with --autocommit is refused with nothing written.
func TestIssueCommandsAutocommitInTheMainCheckout(t *testing.T) {
	t.Parallel()
	root := bodyProject(t)
	const title = "The board is slow to load"
	const trailer = "Co-Authored-By: flaiover <flaiover@localhost>"
	file := "design/issues/I-0001-the-board-is-slow-to-load.md"
	committedHere := func(subject string) {
		t.Helper()
		if msg := gitIn(t, root, "log", "-1", "--format=%B"); msg != subject+"\n\n"+trailer {
			t.Errorf("the commit's message: %q, want %q and the trailer", msg, subject)
		}
		if got := gitIn(t, root, "show", "--name-only", "--format=", "HEAD"); got != file+"\ndesign/issues/summary.md" {
			t.Errorf("the commit should hold the issue and the summary only: %q", got)
		}
		if st := gitIn(t, root, "status", "--porcelain"); st != "" {
			t.Errorf("nothing should be left uncommitted: %q", st)
		}
	}

	out, errOut, code := runIn(t, root, "issue", "new", title, "--class", "efficiency", "--story", "S-0005", "--autocommit", "--trailer", trailer)
	if code != 0 || out != "I-0001 "+title+"\n  "+file+"\n  committed "+gitIn(t, root, "rev-parse", "--short", "HEAD")+"\n" {
		t.Fatalf("issue new --autocommit: %d %q %s", code, out, errOut)
	}
	committedHere("docs: record I-0001 " + title)

	type autocommitted struct {
		ID          string  `json:"id"`
		Count       int     `json:"count"`
		Status      string  `json:"status"`
		Outcome     *string `json:"outcome"`
		Committed   bool    `json:"committed"`
		Commit      string  `json:"commit"`
		CommitError *string `json:"commit_error"`
	}
	for _, c := range []struct {
		args         []string
		verb, status string
		count        int
	}{
		{[]string{"issue", "bump", "I-0001", "--story", "S-0005", "--note", "again", "--autocommit", "--trailer", trailer, "--json"}, "bump", "open", 2},
		{[]string{"issue", "close", "I-0001", "--reason", "fixed by S-0005", "--autocommit", "--trailer", trailer, "--json"}, "close", "closed", 2},
	} {
		out, errOut, code := runIn(t, root, c.args...)
		var res autocommitted
		if code != 0 || json.Unmarshal([]byte(out), &res) != nil {
			t.Fatalf("%v: %d %s %s", c.args, code, out, errOut)
		}
		if res.ID != "I-0001" || res.Count != c.count || res.Status != c.status || res.Outcome != nil || !res.Committed ||
			res.Commit != gitIn(t, root, "rev-parse", "--short", "HEAD") || res.CommitError != nil {
			t.Errorf("%v: %s", c.args, out)
		}
		committedHere("docs: " + c.verb + " I-0001 " + title)
	}

	head := gitIn(t, root, "rev-parse", "HEAD")
	_, errOut, code = runIn(t, root, "issue", "new", "Both", "--class", "defect", "--story", "S-0005", "--commit", "--autocommit")
	if code == 0 || !strings.Contains(errOut, "--commit and --autocommit cannot be given together") {
		t.Errorf("--commit with --autocommit: %d %s", code, errOut)
	}
	if st := gitIn(t, root, "status", "--porcelain"); st != "" || gitIn(t, root, "rev-parse", "HEAD") != head {
		t.Errorf("a refused --commit --autocommit writes nothing: %q", st)
	}
}

// With dashboard.autocommit: false, --autocommit commits nothing: the issue
// is written, the text says nothing of a commit, and --json says committed
// false with no commit.
func TestIssueAutocommitOffCommitsNothing(t *testing.T) {
	t.Parallel()
	root := bodyProject(t)
	manifest := filepath.Join(root, "system-flow.yaml")
	m, _ := os.ReadFile(manifest)
	_ = os.WriteFile(manifest, append(m, []byte("dashboard:\n  autocommit: false\n")...), 0o644)
	gitIn(t, root, "commit", "-q", "-am", "autocommit off")
	head := gitIn(t, root, "rev-parse", "HEAD")

	out, errOut, code := runIn(t, root, "issue", "new", "Lint is slow", "--class", "efficiency", "--autocommit", "--trailer", "X: y")
	if code != 0 || out != "I-0001 Lint is slow\n  design/issues/I-0001-lint-is-slow.md\n" {
		t.Errorf("issue new --autocommit, autocommit off: %d %q %s", code, out, errOut)
	}
	out, errOut, code = runIn(t, root, "issue", "bump", "I-0001", "--autocommit", "--json")
	var res map[string]any
	if code != 0 || json.Unmarshal([]byte(out), &res) != nil || res["committed"] != false || res["commit"] != nil || res["commit_error"] != nil {
		t.Errorf("issue bump --autocommit --json, autocommit off: %d %s %s", code, out, errOut)
	}
	if gitIn(t, root, "rev-parse", "HEAD") != head {
		t.Error("dashboard.autocommit: false means no commit")
	}
	if data := readIssueFile(t, root, "I-0001-lint-is-slow.md"); !strings.Contains(string(data), "\ncount: 2\n") {
		t.Errorf("the issue should be written and bumped:\n%s", data)
	}
	if st := gitIn(t, root, "status", "--porcelain"); st != "?? design/" {
		t.Errorf("the issue and summary should be left uncommitted: %q", st)
	}
}

// S-0275: --commit outside a story's worktree is refused before anything is
// written, whether no story resolves or the story's branch is not the one
// checked out.
func TestIssueCommitRefusedOutsideTheStorysWorktree(t *testing.T) {
	t.Parallel()
	root, _ := storyCommitProject(t)
	head := gitIn(t, root, "rev-parse", "HEAD")
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"issue", "new", "X", "--class", "defect", "--commit"}, "no story resolves"},
		{[]string{"issue", "new", "X", "--class", "defect", "--commit", "--story", "S-0001"}, "has main checked out, not story/S-0001"},
		{[]string{"issue", "bump", "I-0001", "--commit", "--story", "S-0001"}, "has main checked out, not story/S-0001"},
		{[]string{"issue", "close", "I-0001", "--reason", "r", "--commit"}, "no story resolves"},
	} {
		_, errOut, code := runIn(t, root, c.args...)
		if code == 0 || !strings.Contains(errOut, c.want) || !strings.Contains(errOut, "nothing was written") {
			t.Errorf("%v: %d %s, want %q", c.args, code, errOut, c.want)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "design", "issues")); !os.IsNotExist(err) {
		t.Errorf("a refused --commit writes nothing: %v", err)
	}
	if st := gitIn(t, root, "status", "--porcelain"); st != "" || gitIn(t, root, "rev-parse", "HEAD") != head {
		t.Errorf("a refused --commit leaves the main checkout as it was: %q", st)
	}
}

// upstreamProjects are two projects in git: one to run commands in, named
// harbour, and the system-flow project. flai serve serves the first and, with
// served, the second.
func upstreamProjects(t *testing.T, served bool) (here, upstream string) {
	t.Helper()
	here, upstream = bodyProject(t), bodyProject(t)
	for root, text := range map[string]string{
		here:     "version: 1\nname: harbour\nkey: h\nrepo: https://github.com/bytepunx/harbour\n",
		upstream: "version: 1\nname: system-flow\nkey: sf\nrepo: git@github.com:bytepunx/system-flow.git\n",
	} {
		if err := os.WriteFile(filepath.Join(root, "system-flow.yaml"), []byte(text+"layout:\n  design: design\n  docs: docs\n  wip: wip\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		gitIn(t, root, "commit", "-q", "-am", "name it")
	}
	register := func(key, root string) {
		if err := serve.DirFor(configOf(t)).Register(serve.Entry{Key: key, Name: key, Root: root, URL: "http://127.0.0.1:4242", KeyFile: filepath.Join(root, "k")}); err != nil {
			t.Fatal(err)
		}
	}
	register("h", here)
	if served {
		register("sf", upstream)
	}
	return here, upstream
}

// S-0978: --upstream files, bumps, and lists in the system-flow project from
// another project's checkout, names the project the occurrence came from,
// bumps the open issue of the same title, commits nothing, and writes nothing
// in the project it runs in.
func TestIssueUpstream(t *testing.T) {
	here, upstream := upstreamProjects(t, true)
	t.Setenv("FLAI_STORY", "S-0007") // the calling project's, so not named
	head := gitIn(t, upstream, "rev-parse", "HEAD")
	const title, file = "flaiover cannot rename a project", "I-0001-flaiover-cannot-rename-a-project.md"
	if _, errOut, code := runIn(t, here, "issue", "new", "Harbour's own", "--class", "defect", "--story", "S-0001"); code != 0 {
		t.Fatal(errOut)
	}
	own := gitIn(t, here, "status", "--porcelain", "-uall")

	out, errOut, code := runIn(t, here, "issue", "new", title, "--upstream", "--class", "efficiency", "--cost", "5m", "--note", "Asked for a rename; no page does it.")
	if want := "I-0001 " + title + "\n  design/issues/" + file + "\n  opened in the project system-flow, uncommitted in " + upstream + "\n"; code != 0 || out != want {
		t.Fatalf("issue new --upstream: %d %q %s, want %q", code, out, errOut, want)
	}
	if body := string(readIssueFile(t, upstream, file)); !strings.Contains(body, "\nProject: harbour.\nAsked for a rename; no page does it.\n") || strings.Contains(body, "Story:") {
		t.Errorf("the issue should name harbour and no story:\n%s", body)
	}

	type filed struct {
		ID      string `json:"id"`
		Count   int    `json:"count"`
		Outcome string `json:"outcome"`
		Project string `json:"project"`
		Root    string `json:"root"`
	}
	for i, args := range [][]string{
		{"issue", "new", title, "--upstream", "--class", "efficiency", "--note", "Asked again.", "--json"},
		{"issue", "bump", "I-0001", "--upstream", "--note", "And again.", "--json"},
	} {
		out, errOut, code := runIn(t, here, args...)
		var got filed
		if code != 0 || json.Unmarshal([]byte(out), &got) != nil {
			t.Fatalf("%v: %d %s %s", args, code, out, errOut)
		}
		if want := (filed{ID: "I-0001", Count: i + 2, Outcome: "bumped", Project: "system-flow", Root: upstream}); got != want {
			t.Errorf("%v: %+v, want %+v", args, got, want)
		}
	}
	if n := strings.Count(string(readIssueFile(t, upstream, file)), "\nProject: harbour.\n"); n != 3 {
		t.Errorf("%d instances name harbour, want 3", n)
	}
	if out, errOut, code := runIn(t, here, "issue", "list", "--upstream"); code != 0 || !strings.Contains(out, title) || strings.Contains(out, "Harbour's own") {
		t.Errorf("issue list --upstream: %d %s %s", code, out, errOut)
	}
	if st := gitIn(t, upstream, "status", "--porcelain", "-uall"); gitIn(t, upstream, "rev-parse", "HEAD") != head || st != "?? design/issues/"+file+"\n?? design/issues/summary.md" {
		t.Errorf("the issue and the summary should be left uncommitted in system-flow: %q", st)
	}
	if st := gitIn(t, here, "status", "--porcelain", "-uall"); st != own {
		t.Errorf("--upstream wrote in the project it ran in: %q, was %q", st, own)
	}

	// run in system-flow itself, served or not, it acts there
	if out, errOut, code := runIn(t, upstream, "issue", "new", title, "--upstream", "--class", "efficiency", "--note", "Met at home."); code != 0 || !strings.Contains(out, "bumped the open issue, count 4 in the project system-flow") {
		t.Errorf("issue new --upstream in system-flow: %d %s %s", code, out, errOut)
	}
}

// S-0978: what --upstream does not take is refused, and with no system-flow
// project served it fails saying so; neither writes in either project.
func TestIssueUpstreamRefused(t *testing.T) {
	here, upstream := upstreamProjects(t, true)
	alone, unserved := upstreamProjects(t, false)
	newIssue := func(more ...string) []string {
		return append([]string{"issue", "new", "A gap", "--upstream", "--class", "efficiency"}, more...)
	}
	for _, c := range []struct {
		root, want string
		args       []string
	}{
		{here, "--autocommit is refused with --upstream", newIssue("--note", "x", "--autocommit")},
		{here, "--commit is refused with --upstream", newIssue("--note", "x", "--commit")},
		{here, "--story is refused with --upstream", newIssue("--note", "x", "--story", "S-0001")},
		{here, "--report is refused with --upstream", newIssue("--note", "x", "--report", "design/analysis/a.md")},
		{here, "--autocommit is refused with --upstream", []string{"issue", "bump", "I-0001", "--upstream", "--note", "x", "--autocommit"}},
		{here, "--upstream needs --note", newIssue()},
		{here, "--upstream needs --note", []string{"issue", "bump", "I-0001", "--upstream"}},
		{here, "the issue holds a GitHub token", newIssue("--note", "it ran with ghp_"+strings.Repeat("a1B2", 9))},
		{alone, "no system-flow project is served on this host", newIssue("--note", "x")},
		{alone, "no system-flow project is served on this host", []string{"issue", "bump", "I-0001", "--upstream", "--note", "x"}},
		{alone, "no system-flow project is served on this host", []string{"issue", "list", "--upstream"}},
	} {
		if out, errOut, code := runIn(t, c.root, c.args...); code == 0 || out != "" || !strings.Contains(errOut, c.want) {
			t.Errorf("%v: %d %q %s, want %q", c.args, code, out, errOut, c.want)
		}
	}
	for _, root := range []string{here, upstream, alone, unserved} {
		if st := gitIn(t, root, "status", "--porcelain", "-uall"); st != "" {
			t.Errorf("a refused --upstream wrote in %s: %q", root, st)
		}
	}
}

// issueLintConfig is a markdownlint configuration the issues flai writes
// pass, with this repository's options.
const issueLintConfig = "default: true\nMD013: false\nMD022:\n  lines_below: 0\nMD024:\n  siblings_only: true\nMD025:\n  front_matter_title: \"\"\nMD032: false\nMD033: false\nMD041: false\nMD060: false\n"

// I-0605, I-0613 (S-1107): flai issue new, bump, and close refuse text the
// project's markdown lint rejects with exit 4, naming the rule and the line,
// give the refusal as refused under --json, and write nothing.
func TestIssueCommandsRefuseTextTheLintRejects(t *testing.T) {
	root := issueProject(t)
	if err := os.WriteFile(filepath.Join(root, ".markdownlint.yaml"), []byte(issueLintConfig), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, errOut, code := runIn(t, root, "issue", "new", "Slow lint", "--class", "defect"); code != 0 {
		t.Fatalf("issue new: %d %s", code, errOut)
	}
	refusedIssueWrites(t, root, root)
}

// refusedIssueWrites runs each of the three commands in dir, with args added,
// on text the lint rejects, in text and in JSON, on a project whose issues are
// in the checkout at root and hold I-0001, open. It checks the answers, and
// that the issues folder is as it was.
func refusedIssueWrites(t *testing.T, dir, root string, args ...string) {
	t.Helper()
	files := func() map[string]string {
		out := map[string]string{}
		for _, name := range issueFiles(t, root) {
			out[name] = string(readIssueFile(t, root, name))
		}
		return out
	}
	before := files()
	for _, c := range []struct {
		args []string
		rule string
	}{
		{[]string{"issue", "new", "Another", "--class", "defect", "--note", "only .markdownlint.* is read, not .markdownlint.* below"}, "MD037"},
		{[]string{"issue", "new", "See https://example.com for it", "--class", "defect", "--note", "clean"}, "MD034"},
		{[]string{"issue", "bump", "I-0001", "--note", "see www.example.com"}, "MD034"},
		{[]string{"issue", "close", "I-0001", "--reason", "fixed, says ops@example.com"}, "MD034"},
	} {
		if c.args[1] == "close" && slices.Contains(args, "--upstream") {
			continue // flai issue close has no --upstream
		}
		call := append(slices.Clone(c.args), args...)
		out, errOut, code := runIn(t, dir, call...)
		if code != 4 || out != "" || !regexp.MustCompile(`line \d+: `+c.rule+"/").MatchString(errOut) || !strings.Contains(errOut, "nothing was written") {
			t.Errorf("%v: exit %d, want 4 and %s with its line: %q %s", call, code, c.rule, out, errOut)
		}
		out, errOut, code = runIn(t, dir, append(call, "--json")...)
		var res struct {
			Refused struct {
				Path, Reason string
				Findings     []struct {
					Line int
					Rule string
				}
			}
		}
		if err := json.Unmarshal([]byte(out), &res); err != nil || code != 4 {
			t.Errorf("%v --json: exit %d %v\n%s%s", call, code, err, out, errOut)
			continue
		}
		if r := res.Refused; !strings.Contains(r.Path, "design/issues/I-") || !strings.Contains(r.Reason, c.rule) || len(r.Findings) == 0 || r.Findings[0].Rule != c.rule || r.Findings[0].Line < 1 {
			t.Errorf("%v --json: refused %+v", call, r)
		}
	}
	if after := files(); !maps.Equal(before, after) {
		t.Errorf("a refusal with %v changed design/issues:\n%v\nwas\n%v", args, after, before)
	}
}

// S-1107: a refused text commits nothing with --commit or --autocommit, and
// writes nothing in the system-flow project with --upstream.
func TestARefusedIssueCommitsNothing(t *testing.T) {
	t.Parallel()
	lint := func(root string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, ".markdownlint.yaml"), []byte(issueLintConfig), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	unmoved := func(dir string, write func()) {
		t.Helper()
		head, status := gitIn(t, dir, "rev-parse", "HEAD"), gitIn(t, dir, "status", "--porcelain", "-uall")
		write()
		if h, s := gitIn(t, dir, "rev-parse", "HEAD"), gitIn(t, dir, "status", "--porcelain", "-uall"); h != head || s != status {
			t.Errorf("a refusal changed the checkout: head %s, was %s; status %q, was %q", h, head, s, status)
		}
	}

	root, wt := storyCommitProject(t)
	lint(root)
	if _, errOut, code := runIn(t, wt, "issue", "new", "Slow lint", "--class", "defect", "--commit"); code != 0 {
		t.Fatalf("issue new --commit: %d %s", code, errOut)
	}
	touches := strings.Join(storyTouches(t, root), ",")
	unmoved(wt, func() { refusedIssueWrites(t, wt, wt, "--commit") })
	if got := strings.Join(storyTouches(t, root), ","); got != touches {
		t.Errorf("a refusal changed S-0001's touches: %s, was %s", got, touches)
	}

	alone := bodyProject(t)
	lint(alone)
	if _, errOut, code := runIn(t, alone, "issue", "new", "Slow lint", "--class", "defect", "--autocommit"); code != 0 {
		t.Fatalf("issue new --autocommit: %d %s", code, errOut)
	}
	unmoved(alone, func() { refusedIssueWrites(t, alone, alone, "--autocommit") })

	here, upstream := upstreamProjects(t, true)
	lint(upstream)
	if _, errOut, code := runIn(t, here, "issue", "new", "Slow lint", "--class", "defect", "--upstream", "--note", "first"); code != 0 {
		t.Fatalf("issue new --upstream: %d %s", code, errOut)
	}
	unmoved(upstream, func() { refusedIssueWrites(t, here, upstream, "--upstream") })
}
