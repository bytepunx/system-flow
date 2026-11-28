package cmd

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// rewritten is the path main added a sentence to that the story branch
// rewrites, as S-0811 rewrote design/system/workflow.md in I-0415.
const rewritten = "design/system/workflow.md"

// keepEvidence is the orchestrator's evidence for the story
// rewritingStoryInReview makes.
const keepEvidence = "Verdict: pass\n- 1: `" + rewritten + "`\n"

// I-0415, ADR-0322 §1-3, §6: with accept_reviews and keep_removals on, the
// orchestrator keeps the removal of main's sentence that the story branch
// rewrote with other words, a path its narrative names under ## Decisions:
// the acceptance lands the rewrite and records the keep as the orchestrator's
// under ### Removals kept in the story's Notes.
func TestTheOrchestratorKeepsARewriteItsNarrativeNames(t *testing.T) {
	t.Parallel()
	root, head := rewritingStoryInReview(t, true, true, "- The story rewrites main's sentence in "+rewritten+", which named the publish as still to come.")
	if acc := dryRunUndone(t, root, "accept", "S-0001", "--dry-run", "--json"); len(acc.UndoesMain) != 1 || acc.UndoesMain[0].Path != rewritten || strings.Join(acc.UndoesMain[0].Lines, "|") != "Nothing else reads the keys yet." {
		t.Fatalf("the record must hold main's rewritten sentence, as I-0415's did: %+v", acc.UndoesMain)
	}
	if _, errOut, code := runStdin(t, root, keepEvidence, "accept", "S-0001", "--by", "orchestrator", "--verified", head, "--evidence", "-"); code == 0 || !strings.Contains(errOut, "story/S-0001 undoes the main branch's change to "+rewritten) {
		t.Errorf("without a keep the orchestrator's acceptance must be refused for the undone path: %d %s", code, errOut)
	}

	out, errOut, code := runStdin(t, root, keepEvidence, "accept", "S-0001", "--by", "orchestrator", "--verified", head, "--evidence", "-",
		"--keep-removal", rewritten, "--reason", "the story's narrative records the rewrite under Decisions")
	if code != 0 {
		t.Fatalf("the orchestrator must keep a removal its narrative names: %d %s", code, errOut)
	}
	if !strings.Contains(out, "kept the removal of the main branch's lines at "+rewritten) {
		t.Errorf("the acceptance must say what it kept:\n%s", out)
	}
	if got := gitIn(t, root, "show", "main:"+rewritten); got != "# Workflow\n\nThe publish reads the keys." {
		t.Errorf("main must take the story's rewrite: %q", got)
	}
	story := archivedStory(t, root)
	if want := "### Removals kept\n\n- `" + rewritten + "`, kept by orchestrator at "; !strings.Contains(story, want) || !strings.Contains(story, ": the story's narrative records the rewrite under Decisions\n") {
		t.Errorf("the story's Notes must record the orchestrator's keep:\n%s", story)
	}
}

// ADR-0322 §1: the orchestrator's keep needs keep_removals and
// accept_reviews both; with either off it is refused, a dry run's too,
// naming the permission that is off, and nothing is merged.
func TestTheOrchestratorKeepsOnlyUnderBothPermissions(t *testing.T) {
	t.Parallel()
	decisions := "- The story rewrites " + rewritten + "."
	for _, c := range []struct {
		keep, accept bool
		want         []string
	}{
		{false, true, []string{"orchestration.permissions.keep_removals, which is off", "ADR-0155's rule holds", "keeps the removal with flai accept S-0001 --keep-removal <path>"}},
		{true, false, []string{"orchestration.permissions.accept_reviews, which is off", "its --keep-removal needs accept_reviews beside keep_removals (ADR-0322)"}},
	} {
		root, head := rewritingStoryInReview(t, c.keep, c.accept, decisions)
		mainBefore := gitIn(t, root, "rev-parse", "main")
		for _, dry := range []bool{true, false} {
			args := []string{"accept", "S-0001", "--by", "orchestrator", "--verified", head, "--evidence", "-", "--keep-removal", rewritten, "--reason", "rewritten"}
			if dry {
				args = append(args, "--dry-run")
			}
			_, errOut, code := runStdin(t, root, keepEvidence, args...)
			for _, w := range c.want {
				if code == 0 || !strings.Contains(errOut, w) {
					t.Errorf("keep_removals %v, accept_reviews %v: flai %v must be refused with %q: %d %s", c.keep, c.accept, args, w, code, errOut)
				}
			}
		}
		keptNothing(t, root, mainBefore)
	}
}

// ADR-0322 §2: the orchestrator keeps only a path the story's narrative
// names under ## Decisions; a section that does not name it, a narrative
// without the section, and no narrative refuse the keep, a dry run's too,
// naming the path, the narrative, and the section. The operator's keep
// needs no such entry.
func TestTheOrchestratorKeepsOnlyAPathTheNarrativeNamesUnderDecisions(t *testing.T) {
	t.Parallel()
	root, head := rewritingStoryInReview(t, true, true, "- The story rewrites docs/other.md.")
	mainBefore := gitIn(t, root, "rev-parse", "main")
	narrative := filepath.Join(root, "wip", "agents", "S-0001.md")
	refuse := func(why string, want ...string) {
		t.Helper()
		for _, dry := range []bool{true, false} {
			args := []string{"accept", "S-0001", "--by", "orchestrator", "--verified", head, "--evidence", "-", "--keep-removal", rewritten, "--reason", "rewritten"}
			if dry {
				args = append(args, "--dry-run")
			}
			_, errOut, code := runStdin(t, root, keepEvidence, args...)
			for _, w := range want {
				if code == 0 || !strings.Contains(errOut, w) {
					t.Errorf("%s: flai %v must be refused with %q: %d %s", why, args, w, code, errOut)
				}
			}
		}
	}
	named := "the orchestrator keeps the removal of the main branch's lines at " + rewritten + " only while the narrative of S-0001 names the path under ## Decisions, and wip/agents/S-0001.md "
	agent := "the story's agent records there, naming " + rewritten + ", that the removal is a deliberate rewrite"
	refuse("Decisions without the path", named+"does not name it under ## Decisions", agent)

	text, err := os.ReadFile(narrative)
	if err != nil {
		t.Fatal(err)
	}
	without := strings.Replace(string(text), "## Decisions\n", "## Choices\n", 1)
	if without == string(text) {
		t.Fatalf("the narrative has no ## Decisions:\n%s", text)
	}
	_ = os.WriteFile(narrative, []byte(without), 0o644)
	refuse("no Decisions section", named+"has no ## Decisions section", agent)

	_ = os.Remove(narrative)
	refuse("no narrative", named+"does not exist", agent)
	keptNothing(t, root, mainBefore)

	if _, errOut, code := runIn(t, root, "accept", "S-0001", "--keep-removal", rewritten, "--reason", "the operator's"); code != 0 {
		t.Errorf("the operator's keep needs no entry under ## Decisions: %d %s", code, errOut)
	}
}

// ADR-0322 §2-3: the orchestrator's dry run with the keep previews the
// acceptance with the path kept, its reason listed and no undoes_main
// blocker, so it learns before it acts.
func TestTheOrchestratorsDryRunPreviewsItsKeep(t *testing.T) {
	t.Parallel()
	root, head := rewritingStoryInReview(t, true, true, "- Rewrote `"+rewritten+"` on purpose.")
	mainBefore := gitIn(t, root, "rev-parse", "main")
	base := []string{"accept", "S-0001", "--by", "orchestrator", "--verified", head, "--evidence", "-", "--dry-run"}
	keep := []string{"--keep-removal", rewritten, "--reason", "rewritten on purpose"}

	js, errOut, code := runStdin(t, root, keepEvidence, append(base, "--json")...)
	if code != 0 || !strings.Contains(js, "undoes the main branch's change to "+rewritten) {
		t.Errorf("without the keep the dry run must name the undone path as a blocker: %d %s\n%s", code, errOut, js)
	}
	js, errOut, code = runStdin(t, root, keepEvidence, append(append(base, "--json"), keep...)...)
	if code != 0 {
		t.Fatalf("the dry run with the keep: %d %s", code, errOut)
	}
	acc := undoneOf(t, js)
	if len(acc.UndoesMain) != 1 || acc.UndoesMain[0].Path != rewritten || acc.UndoesMain[0].KeptReason != "rewritten on purpose" {
		t.Errorf("the dry run must list the path kept with its reason: %+v", acc.UndoesMain)
	}
	if len(acc.Blockers) != 0 {
		t.Errorf("a kept path is no blocker in the orchestrator's preview: %q", acc.Blockers)
	}
	text, errOut, code := runStdin(t, root, keepEvidence, append(base, keep...)...)
	if code != 0 || !strings.Contains(text, "would keep the removal of the main branch's lines at "+rewritten+": rewritten on purpose") {
		t.Errorf("the dry run's text must name the kept path: %d %s\n%s", code, errOut, text)
	}
	keptNothing(t, root, mainBefore)
}

// undoneOf reads js, flai accept --dry-run --json's answer.
func undoneOf(t *testing.T, js string) undoneAcceptance {
	t.Helper()
	var acc undoneAcceptance
	if err := json.Unmarshal([]byte(js), &acc); err != nil {
		t.Fatalf("%v: %s", err, js)
	}
	return acc
}

// keptNothing fails unless main is still at mainBefore with main's sentence,
// and S-0001 is in review with its branch.
func keptNothing(t *testing.T, root, mainBefore string) {
	t.Helper()
	if got := gitIn(t, root, "rev-parse", "main"); got != mainBefore {
		t.Errorf("main moved from %s to %s", mainBefore, got)
	}
	if got := gitIn(t, root, "show", "main:"+rewritten); !strings.Contains(got, "Nothing else reads the keys yet.") {
		t.Errorf("main must keep its sentence: %q", got)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "wip/kanban/stories/S-0001-rewrite-it.md")); !strings.Contains(string(b), "status: review") {
		t.Error("a refused acceptance must leave the story in review")
	}
	if gitIn(t, root, "branch", "--list", "story/S-0001") == "" {
		t.Error("a refused acceptance must keep the story branch")
	}
}

// archivedStory is the text of S-0001 in the archive.
func archivedStory(t *testing.T, root string) string {
	t.Helper()
	story, _ := filepath.Glob(filepath.Join(root, "wip", "archive", "*", "*", "S-0001-*.md"))
	if len(story) == 0 {
		story, _ = filepath.Glob(filepath.Join(root, "wip", "archive", "*", "S-0001-*.md"))
	}
	if len(story) != 1 {
		t.Fatalf("the archived story: %v", story)
	}
	body, err := os.ReadFile(story[0])
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

// rewritingStoryInReview makes a project, with keep_removals and
// accept_reviews on as keep and accept say and the merge queue off, whose
// story S-0001, touching design with its one criterion ticked, is in review,
// its narrative's ## Decisions holding decisions, and returns the main
// checkout and the branch's head. As in I-0415, main added the sentence
// "Nothing else reads the keys yet." to design/system/workflow.md, which the
// branch, synced over it, rewrites with other words, so the sync records the
// path as undone.
func rewritingStoryInReview(t *testing.T, keep, accept bool, decisions string) (root, head string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root = tempProject(t)
	m := "version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\norchestration:\n  permissions:\n"
	m += "    accept_reviews: " + map[bool]string{true: "true", false: "false"}[accept] + "\n"
	m += "    keep_removals: " + map[bool]string{true: "true", false: "false"}[keep] + "\n"
	_ = os.WriteFile(filepath.Join(root, "system-flow.yaml"), []byte(m), 0o644)
	for _, d := range []string{"wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents", "wip/archive", "design/system"} {
		_ = os.MkdirAll(filepath.Join(root, d), 0o755)
		_ = os.WriteFile(filepath.Join(root, d, ".gitkeep"), nil, 0o644)
	}
	_ = os.WriteFile(filepath.Join(root, rewritten), []byte("# Workflow\n"), 0o644)
	_ = os.WriteFile(filepath.Join(root, ".gitignore"), []byte(".flai-cache/\n"), 0o644)
	gitIn(t, root, "init", "-q", "-b", "main")
	gitIn(t, root, "config", "user.email", "t@t")
	gitIn(t, root, "config", "user.name", "t")
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "init")
	for _, args := range [][]string{{"epic", "new", "Epic"}, {"story", "new", "Rewrite it", "--epic", "E-0001", "--touches", "design"}} {
		if _, errOut, code := runIn(t, root, args...); code != 0 {
			t.Fatal(errOut)
		}
	}
	storyFile := filepath.Join(root, "wip/kanban/stories/S-0001-rewrite-it.md")
	s, _ := os.ReadFile(storyFile)
	_ = os.WriteFile(storyFile, []byte(strings.Replace(string(s), "## Acceptance criteria\n- [ ]\n", "## Acceptance criteria\n- [x] the publish is described\n", 1)), 0o644)
	for _, args := range [][]string{
		{"move", "S-0001", "ready"}, {"move", "S-0001", "in-progress"}, {"stream", "open", "S-0001"},
		{"task", "new", "Do it", "--story", "S-0001"},
		{"move", "T-0001", "ready"}, {"move", "T-0001", "in-progress"}, {"move", "T-0001", "done"},
	} {
		if _, errOut, code := runIn(t, root, args...); code != 0 {
			t.Fatalf("flai %v: %s", args, errOut)
		}
	}
	// the branch has main's sentence, then rewrites it; main adds the same
	// sentence, so the sync drops the branch's first commit and replays the
	// rewrite over main's line
	wt := filepath.Join(root, ".flai-cache", "worktrees", "S-0001")
	file := filepath.Join(wt, rewritten)
	_ = os.WriteFile(file, []byte("# Workflow\n\nNothing else reads the keys yet.\n"), 0o644)
	gitIn(t, wt, "commit", "-q", "-am", "feat: [S-0001] the keys")
	_ = os.WriteFile(file, []byte("# Workflow\n\nThe publish reads the keys.\n"), 0o644)
	gitIn(t, wt, "commit", "-q", "-am", "feat: [S-0001] the publish reads the keys")
	_ = os.WriteFile(filepath.Join(root, rewritten), []byte("# Workflow\n\nNothing else reads the keys yet.\n"), 0o644)
	gitIn(t, root, "commit", "-q", "-am", "feat: [S-0002] the keys")
	if _, errOut, code := runIn(t, root, "stream", "sync", "S-0001"); code != 0 {
		t.Fatalf("flai stream sync: %s", errOut)
	}
	if got, _ := os.ReadFile(file); string(got) != "# Workflow\n\nThe publish reads the keys.\n" {
		t.Fatalf("the sync did not replay the rewrite over main's sentence: %q", got)
	}
	narrative := filepath.Join(root, "wip", "agents", "S-0001.md")
	text, err := os.ReadFile(narrative)
	if err != nil || !strings.Contains(string(text), "## Decisions\n") {
		t.Fatalf("the narrative must have ## Decisions: %v\n%s", err, text)
	}
	_ = os.WriteFile(narrative, []byte(strings.Replace(string(text), "## Decisions\n", "## Decisions\n\n"+decisions+"\n", 1)), 0o644)
	if _, errOut, code := runIn(t, root, "move", "S-0001", "review"); code != 0 {
		t.Fatal(errOut)
	}
	return root, gitIn(t, root, "rev-parse", "story/S-0001")
}

// I-0415, ADR-0322 §5-6: the merge queue's landing of a story the
// orchestrator enqueued keeping a removal runs flai accept --batch with the
// keep, which lands the rewrite and writes the keep under ### Removals kept
// as the orchestrator's; a keep of a path the record no longer holds is left
// out rather than refused, so that the batch is not dropped for it, and
// without the keep the landing is refused for the undone path.
func TestTheQueuesLandingKeepsWhatTheOrchestratorEnqueuedKeeping(t *testing.T) {
	t.Parallel()
	root, head := rewritingStoryInReview(t, true, true, "- The story rewrites "+rewritten+", and once rewrote docs/other.md.")
	landingState(t, root, head, "orchestrator", nil)
	mainBefore := gitIn(t, root, "rev-parse", "main")
	if _, errOut, code := runInAt(t, root, landedAt, "accept", "S-0001", "--by", "orchestrator", "--batch", landingBatch); code == 0 || !strings.Contains(errOut, "story/S-0001 undoes the main branch's change to "+rewritten) {
		t.Fatalf("without the keep the landing must be refused for the undone path: %d %s", code, errOut)
	}
	keptNothing(t, root, mainBefore)

	out, errOut, code := runInAt(t, root, landedAt, "accept", "S-0001", "--by", "orchestrator", "--batch", landingBatch,
		"--keep-removal", rewritten, "--reason", "the story's narrative records the rewrite",
		"--keep-removal", "docs/other.md", "--reason", "no longer undone")
	if code != 0 {
		t.Fatalf("the orchestrator's landing with its keep: %d %s\n%s", code, errOut, out)
	}
	if got := gitIn(t, root, "show", "main:"+rewritten); got != "# Workflow\n\nThe publish reads the keys." {
		t.Errorf("main must take the story's rewrite: %q", got)
	}
	story := archivedStory(t, root)
	if want := "### Removals kept\n\n- `" + rewritten + "`, kept by orchestrator at "; !strings.Contains(story, want) || !strings.Contains(story, ": the story's narrative records the rewrite\n") {
		t.Errorf("the story's Notes must record the orchestrator's keep:\n%s", story)
	}
	if strings.Contains(story, "docs/other.md`, kept") {
		t.Errorf("a path the record does not hold is not written as kept:\n%s", story)
	}
	assertLanded(t, root, "orchestrator")
}
