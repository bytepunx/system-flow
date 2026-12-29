package cmd

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/kluster"
	"github.com/bytepunx/system-flow/flai/internal/preview"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// S-0221, ADR-0093: with accept_reviews on, the orchestrator accepts a story
// in review whose criteria are ticked, whose diff stays within its touches,
// with no thread open, at the head its verifier passed, and with evidence
// naming a changed file for every criterion. The done transition is its own,
// and its evidence is in the story's Notes in the acceptance commit.
func TestTheOrchestratorAcceptsAStoryItCanVouchFor(t *testing.T) {
	t.Parallel()
	root, head := orchestratedStoryInReview(t, true)
	evidence := "Verdict: pass, tests and lint clean\n- 1: `cli/feature.go`"

	out, errOut, code := runStdin(t, root, evidence+"\n", "accept", "S-0001", "--by", "orchestrator", "--verified", head, "--evidence", "-", "--json")
	if code != 0 {
		t.Fatalf("the orchestrator's acceptance: %d %s\n%s", code, errOut, out)
	}
	var res preview.Acceptance
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if res.Status != workitem.Done || !res.Merged || res.By != "orchestrator" || res.Verified != head || res.Evidence == nil || res.Evidence.Verdict != "pass, tests and lint clean" || res.Evidence.Text != evidence {
		t.Errorf("--json must carry the acceptance, the commit verified, and the evidence: %+v", res)
	}

	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	items, err := repo.List(true)
	if err != nil {
		t.Fatal(err)
	}
	var story *workitem.Item
	for _, it := range items {
		if it.ID == "S-0001" {
			story = it
		}
	}
	if story == nil || !story.Archived {
		t.Fatalf("the accepted story is archived: %+v", story)
	}
	last := story.Transitions[len(story.Transitions)-1]
	if last.To != workitem.Done || last.By != "orchestrator" {
		t.Errorf("the done transition is the orchestrator's: %+v", last)
	}
	section := "## Notes\n\n### Accepted by the orchestrator\n\n- Verified: " + head + "\n- At: 2026-09-19T02:00:00Z\n\n" + evidence + "\n"
	if !strings.Contains(story.Body, section) {
		t.Errorf("the Notes must carry the commit and the evidence:\n%s\nwant\n%s", story.Body, section)
	}
	committed := gitIn(t, root, "show", "HEAD:"+filepath.ToSlash(mustRel(t, root, story.Path)))
	if !strings.Contains(committed, "### Accepted by the orchestrator") || !strings.Contains(gitIn(t, root, "log", "-1", "--format=%s"), "chore: [S-0001] accept and archive") {
		t.Errorf("the evidence must be in the acceptance commit:\n%s", committed)
	}
	if !strings.Contains(gitIn(t, root, "show", "main:cli/feature.go"), "package cli") {
		t.Error("the story branch is merged")
	}
}

// A thread open on the story stops the orchestrator, whatever it verified:
// the refusal names the thread, and nothing is merged.
func TestTheOrchestratorDoesNotAcceptAStoryWithAThreadOpen(t *testing.T) {
	t.Parallel()
	root, head := orchestratedStoryInReview(t, true)
	if _, errOut, code := runIn(t, root, "thread", "new", "--on", "S-0001", "--by", "alex", "Is the flag right?", "Say which."); code != 0 {
		t.Fatal(errOut)
	}
	mainBefore := gitIn(t, root, "rev-parse", "main")

	_, errOut, code := runIn(t, root, "accept", "S-0001", "--by", "orchestrator", "--verified", head, "--evidence", evidenceFile(t, "Verdict: pass\n- 1: `cli/feature.go`\n"))
	if code == 0 {
		t.Fatal("a story with a thread open must not be accepted by the orchestrator")
	}
	if !strings.Contains(errOut, "S-0001 cannot be accepted yet") || !strings.Contains(errOut, "thread TH-0001 on S-0001 is open, not resolved: Is the flag right?") {
		t.Errorf("the refusal must name the thread:\n%s", errOut)
	}
	assertNothingAccepted(t, root, mainBefore)
}

// With accept_reviews off, flai refuses the orchestrator's acceptance itself,
// naming the permission, through flai accept and flai move alike.
func TestTheOrchestratorAcceptsOnlyUnderAcceptReviews(t *testing.T) {
	t.Parallel()
	root, head := orchestratedStoryInReview(t, false)
	mainBefore := gitIn(t, root, "rev-parse", "main")
	ev := evidenceFile(t, "Verdict: pass\n- 1: `cli/feature.go`\n")
	want := "the orchestrator accepts a story only with orchestration.permissions.accept_reviews, which is off: ask the operator with thread_open on S-0001"
	for _, args := range [][]string{
		{"accept", "S-0001", "--by", "orchestrator", "--verified", head, "--evidence", ev},
		{"accept", "S-0001", "--by", "orchestrator", "--verified", head, "--dry-run"},
		{"move", "S-0001", "done", "--by", "orchestrator", "--verified", head, "--evidence", ev},
	} {
		_, errOut, code := runIn(t, root, args...)
		if code == 0 || !strings.Contains(errOut, want) {
			t.Errorf("flai %v must be refused naming accept_reviews: %d\n%s", args, code, errOut)
		}
	}
	assertNothingAccepted(t, root, mainBefore)
}

// The orchestrator's dry run names each condition that fails: an unticked
// criterion, a file outside the touches, and a verified commit that is no
// longer the head.
func TestTheOrchestratorsDryRunNamesEachBlocker(t *testing.T) {
	t.Parallel()
	root, verified := orchestratedStoryInReview(t, true)
	story := filepath.Join(root, "wip/kanban/stories/S-0001-ship-it.md")
	b, _ := os.ReadFile(story)
	_ = os.WriteFile(story, []byte(strings.Replace(string(b), "- [x] the feature ships\n", "- [x] the feature ships\n- [ ] the guide says so\n", 1)), 0o644)
	wt := filepath.Join(root, ".flai-cache", "worktrees", "S-0001")
	_ = os.MkdirAll(filepath.Join(wt, "other"), 0o755)
	_ = os.WriteFile(filepath.Join(wt, "other", "x.go"), []byte("package other\n"), 0o644)
	gitIn(t, wt, "add", "-A")
	gitIn(t, wt, "commit", "-q", "-m", "feat: [S-0001] stray")
	head := gitIn(t, root, "rev-parse", "story/S-0001")
	mainBefore := gitIn(t, root, "rev-parse", "main")

	out, errOut, code := runIn(t, root, "accept", "S-0001", "--by", "orchestrator", "--verified", verified, "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("a dry run reports blockers rather than failing: %d %s", code, errOut)
	}
	var res preview.Acceptance
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	for code, want := range map[string]string{
		preview.BlockCriterionUnticked: "acceptance criterion 2 of S-0001 is unticked: the guide says so",
		preview.BlockOutsideTouches:    "story/S-0001 changes other/x.go, which is under none of the touches of S-0001",
		preview.BlockUnverified:        "--verified " + verified[:12] + " is not the head of story/S-0001, which is " + head[:12],
	} {
		found := false
		for _, b := range res.OrchestratorBlockers {
			found = found || (b.Code == code && strings.HasPrefix(b.Message, want))
		}
		if !found || !strings.Contains(strings.Join(res.Blockers, "\n"), want) {
			t.Errorf("the dry run must name %s, %q: %+v", code, want, res.OrchestratorBlockers)
		}
	}
	if text, _, _ := runIn(t, root, "accept", "S-0001", "--by", "orchestrator", "--verified", verified, "--dry-run"); !strings.Contains(text, "blocked: story/S-0001 changes other/x.go") {
		t.Errorf("the dry run's text must name each blocker:\n%s", text)
	}
	assertNothingAccepted(t, root, mainBefore)
}

// The orchestrator's acceptance is refused without evidence, and with
// evidence that names no changed file for a criterion: a criterion it cannot
// check against the diff is never accepted.
func TestTheOrchestratorsAcceptanceNeedsEvidenceForEveryCriterion(t *testing.T) {
	t.Parallel()
	root, head := orchestratedStoryInReview(t, true)
	mainBefore := gitIn(t, root, "rev-parse", "main")

	_, errOut, code := runIn(t, root, "accept", "S-0001", "--by", "orchestrator", "--verified", head)
	if code == 0 || !strings.Contains(errOut, "the orchestrator's acceptance of S-0001 needs its evidence: --evidence <file> or -, a Verdict: line and one - <n>: <files> item per ticked criterion (ADR-0093)") {
		t.Errorf("an acceptance without evidence must be refused, saying what to give: %d\n%s", code, errOut)
	}
	unmet := evidenceFile(t, "Verdict: pass\n- 1: `cli/elsewhere.go`\n")
	_, errOut, code = runIn(t, root, "accept", "S-0001", "--by", "orchestrator", "--verified", head, "--evidence", unmet)
	if code == 0 || !strings.Contains(errOut, "the evidence for acceptance criterion 1 (the feature ships) names no file the branch changes (it names cli/elsewhere.go)") {
		t.Errorf("evidence naming no changed file must be refused: %d\n%s", code, errOut)
	}
	out, _, _ := runIn(t, root, "accept", "S-0001", "--by", "orchestrator", "--verified", head, "--evidence", unmet, "--dry-run", "--json")
	var res preview.Acceptance
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if len(res.OrchestratorBlockers) != 1 || res.OrchestratorBlockers[0].Code != preview.BlockCriterionUnevidenced {
		t.Errorf("the dry run must name the criterion unevidenced: %+v", res.OrchestratorBlockers)
	}
	_, errOut, code = runIn(t, root, "accept", "S-0001", "--by", "orchestrator", "--verified", head, "--evidence", evidenceFile(t, "- 1: `cli/feature.go`\n"))
	if code == 0 || !strings.Contains(errOut, "the evidence has no Verdict line") {
		t.Errorf("evidence without a verdict must be refused: %d\n%s", code, errOut)
	}
	assertNothingAccepted(t, root, mainBefore)
}

// Under FLAI_ROLE=orchestrate the orchestrator accepts only as itself, and
// --verified and --evidence belong to its acceptance alone.
func TestAnAcceptanceUnderTheOrchestratorsRoleIsItsOwn(t *testing.T) {
	root, head := orchestratedStoryInReview(t, true)
	mainBefore := gitIn(t, root, "rev-parse", "main")

	_, errOut, code := runIn(t, root, "accept", "S-0001", "--verified", head, "--by", "alex")
	if code == 0 || !strings.Contains(errOut, "--verified and --evidence are the orchestrator's acceptance: give them with --by orchestrator, or leave them out") {
		t.Errorf("--verified for another must be refused: %d\n%s", code, errOut)
	}
	t.Setenv("FLAI_ROLE", "orchestrate")
	for args, want := range map[string]string{
		"accept S-0001 --by alex":      "the orchestrator accepts a story only as itself, so give --by orchestrator, not --by alex (ADR-0093)",
		"accept S-0001 --dry-run":      "the orchestrator accepts a story only as itself, so give --by orchestrator, not no --by (ADR-0093)",
		"move S-0001 done --by alex":   "the orchestrator accepts a story only as itself, so give --by orchestrator, not --by alex (ADR-0093)",
		"move S-0001 done --by=olive2": "not --by olive2",
	} {
		_, errOut, code := runIn(t, root, strings.Fields(args)...)
		if code == 0 || !strings.Contains(errOut, want) {
			t.Errorf("flai %s under FLAI_ROLE=orchestrate must be refused with %q: %d\n%s", args, want, code, errOut)
		}
	}
	assertNothingAccepted(t, root, mainBefore)
}

// The orchestrator's section goes at the end of the Notes, wherever they
// are, and a body without Notes gains them.
func TestTheOrchestratorsSectionGoesAtTheEndOfTheNotes(t *testing.T) {
	t.Parallel()
	sec := "### Accepted by the orchestrator\n\nx\n"
	for body, want := range map[string]string{
		"## Goal\ng\n\n## Notes\n- a note\n":                "## Goal\ng\n\n## Notes\n- a note\n\n" + sec,
		"## Goal\ng\n\n## Notes\n- a note\n\n## Later\nl\n": "## Goal\ng\n\n## Notes\n- a note\n\n" + sec + "\n## Later\nl\n",
		"## Goal\ng\n": "## Goal\ng\n\n## Notes\n\n" + sec,
		"## Notes\n":   "## Notes\n\n" + sec,
	} {
		if got := withNotesSection(body, sec); got != want {
			t.Errorf("withNotesSection(%q):\n got %q\nwant %q", body, got, want)
		}
	}
}

// orchestratedStoryInReview makes a project, with accept_reviews on when
// permit is, whose story S-0001, touching cli and with its one criterion
// ticked, is in review with cli/feature.go committed on its branch, and
// returns the main checkout and the branch's head.
func orchestratedStoryInReview(t *testing.T, permit bool) (root, head string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root = tempProject(t)
	m := "version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"
	if permit {
		m += "orchestration:\n  permissions:\n    accept_reviews: true\n"
	}
	_ = os.WriteFile(filepath.Join(root, "system-flow.yaml"), []byte(m), 0o644)
	for _, d := range []string{"wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents", "wip/archive", "design", "cli"} {
		_ = os.MkdirAll(filepath.Join(root, d), 0o755)
		_ = os.WriteFile(filepath.Join(root, d, ".gitkeep"), nil, 0o644)
	}
	_ = os.WriteFile(filepath.Join(root, ".gitignore"), []byte(".flai-cache/\n"), 0o644)
	gitIn(t, root, "init", "-q", "-b", "main")
	gitIn(t, root, "config", "user.email", "t@t")
	gitIn(t, root, "config", "user.name", "t")
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "init")
	for _, args := range [][]string{{"epic", "new", "Epic"}, {"story", "new", "Ship it", "--epic", "E-0001", "--touches", "cli"}} {
		if _, errOut, code := runIn(t, root, args...); code != 0 {
			t.Fatal(errOut)
		}
	}
	storyFile := filepath.Join(root, "wip/kanban/stories/S-0001-ship-it.md")
	s, _ := os.ReadFile(storyFile)
	_ = os.WriteFile(storyFile, []byte(strings.Replace(string(s), "## Acceptance criteria\n- [ ]\n", "## Acceptance criteria\n- [x] the feature ships\n", 1)), 0o644)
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
	_ = os.WriteFile(filepath.Join(wt, "cli", "feature.go"), []byte("package cli\n"), 0o644)
	gitIn(t, wt, "add", "-A")
	gitIn(t, wt, "commit", "-q", "-m", "feat: [S-0001] ship it")
	if _, errOut, code := runIn(t, root, "move", "S-0001", "review"); code != 0 {
		t.Fatal(errOut)
	}
	return root, gitIn(t, root, "rev-parse", "story/S-0001")
}

// evidenceFile writes text to a file outside the project and returns its path.
func evidenceFile(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "evidence.md")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// assertNothingAccepted fails unless main is still at mainBefore and S-0001
// is still in review with its branch.
func assertNothingAccepted(t *testing.T, root, mainBefore string) {
	t.Helper()
	if got := gitIn(t, root, "rev-parse", "main"); got != mainBefore {
		t.Errorf("main moved from %s to %s", mainBefore, got)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "wip/kanban/stories/S-0001-ship-it.md")); !strings.Contains(string(b), "status: review") {
		t.Error("a refused acceptance must leave the story in review")
	}
	if gitIn(t, root, "branch", "--list", "story/S-0001") == "" {
		t.Error("a refused acceptance must keep the story branch")
	}
}

// mustRel is path relative to root.
func mustRel(t *testing.T, root, path string) string {
	t.Helper()
	rel, err := filepath.Rel(root, path)
	if err != nil {
		t.Fatal(err)
	}
	return rel
}

// mergeQueueOn turns the merge-queue host action on for the projects at
// roots in t's configuration.
func mergeQueueOn(t *testing.T, roots ...string) {
	t.Helper()
	cfg, err := json.Marshal(map[string]any{"host_actions": map[string][]string{"merge-queue": roots}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configOf(t), cfg, 0o644); err != nil {
		t.Fatal(err)
	}
}

// S-0403 criterion 2: while the merge-queue host action is on and the queue
// batches, the orchestrator's acceptance is refused, by flai accept and flai
// move alike, naming the queue and how to enqueue instead; its dry run still
// previews. With the action off for the project it accepts as before.
func TestTheOrchestratorEnqueuesRatherThanAcceptsWhileTheQueueRuns(t *testing.T) {
	t.Parallel()
	root, head := orchestratedStoryInReview(t, true)
	mergeQueueOn(t, root)
	mainBefore := gitIn(t, root, "rev-parse", "main")
	ev := evidenceFile(t, "Verdict: pass\n- 1: `cli/feature.go`\n")
	want := "rule: the merge-queue host action is on and the queue batches, so the merge queue lands S-0001, not the orchestrator: enqueue S-0001 with flai queue add S-0001 --by orchestrator --verified <commit> --evidence <file>, or the MCP tool queue_add"
	for _, args := range [][]string{
		{"accept", "S-0001", "--by", "orchestrator", "--verified", head, "--evidence", ev},
		{"move", "S-0001", "done", "--by", "orchestrator", "--verified", head, "--evidence", ev},
	} {
		if _, errOut, code := runIn(t, root, args...); code == 0 || !strings.Contains(errOut, want) {
			t.Errorf("flai %v must be refused naming the queue and queue_add: %d\n%s", args, code, errOut)
		}
	}
	if out, errOut, code := runIn(t, root, "accept", "S-0001", "--by", "orchestrator", "--verified", head, "--evidence", ev, "--dry-run"); code != 0 {
		t.Errorf("the orchestrator's dry run previews while the queue runs: %d %s\n%s", code, errOut, out)
	}
	assertNothingAccepted(t, root, mainBefore)

	mergeQueueOn(t, filepath.Join(t.TempDir(), "another"))
	if out, errOut, code := runIn(t, root, "accept", "S-0001", "--by", "orchestrator", "--verified", head, "--evidence", ev); code != 0 {
		t.Fatalf("with the queue off for the project the orchestrator accepts: %d %s\n%s", code, errOut, out)
	}
	if last := acceptedS0001(t, root).Transitions; last[len(last)-1].To != workitem.Done {
		t.Errorf("the story is done: %+v", last)
	}
}

// S-0403 criterion 2: under FLAI_ROLE=orchestrate --batch is refused, before
// anything changes, whatever the queue: the orchestrator never lands a story
// by hand.
func TestTheOrchestratorNeverLandsAStoryByHand(t *testing.T) {
	root, head := orchestratedStoryInReview(t, true)
	mergeQueueOn(t, root)
	landingState(t, root, head, "orchestrator", nil)
	mainBefore := gitIn(t, root, "rev-parse", "main")
	t.Setenv("FLAI_ROLE", "orchestrate")
	want := "rule: --batch " + landingBatch + " is the merge queue's landing, which flai serve runs, and the orchestrator never lands a story by hand: enqueue S-0001 with flai queue add S-0001 --by orchestrator"
	for _, args := range [][]string{
		{"accept", "S-0001", "--by", "orchestrator", "--batch", landingBatch},
		{"accept", "S-0001", "--batch", landingBatch, "--dry-run"},
	} {
		if _, errOut, code := runInAt(t, root, landedAt, args...); code == 0 || !strings.Contains(errOut, want) {
			t.Errorf("flai %v under FLAI_ROLE=orchestrate must be refused with %q: %d\n%s", args, want, code, errOut)
		}
	}
	assertNothingAccepted(t, root, mainBefore)
	if st := readQueueState(t, root); len(st.Enqueued) != 1 || len(st.Batch.Landing.Landed) != 0 {
		t.Errorf("a refused landing leaves the queue as it was: %+v", st)
	}
}

// S-0403 criterion 2: the queue's landing of a story the orchestrator
// enqueued with its evidence goes through while the queue runs, and writes
// that evidence, and the commit its verifier checked, under ### Accepted by
// the orchestrator in the story's Notes.
func TestTheQueuesLandingWritesTheEvidenceTheOrchestratorEnqueuedWith(t *testing.T) {
	t.Parallel()
	root, head := orchestratedStoryInReview(t, true)
	mergeQueueOn(t, root)
	rebased := landingState(t, root, head, "orchestrator", nil)
	evidence := "Verdict: pass, tests and lint clean\n- 1: `cli/feature.go`"
	st := readQueueState(t, root)
	st.Enqueued[0].Verified, st.Enqueued[0].Evidence = head[:12], evidence
	writeQueueState(t, root, st)

	out, errOut, code := runInAt(t, root, landedAt, "accept", "S-0001", "--by", "orchestrator", "--batch", landingBatch, "--json")
	if code != 0 {
		t.Fatalf("the queue's landing while the queue runs: %d %s\n%s", code, errOut, out)
	}
	var res accepted
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if res.Evidence == nil || res.Evidence.Text != evidence || res.Verified != rebased {
		t.Errorf("--json must carry the enqueued evidence and the batch's verified commit: %+v", res.Acceptance)
	}
	section := "## Notes\n\n### Accepted by the orchestrator\n\n- Verified: " + rebased + "\n- Batch: " + landingBatch + "\n- Enqueued verified: " + head[:12] + "\n- At: 2026-09-17T09:00:00Z\n\n" + evidence + "\n"
	if story := acceptedS0001(t, root); !story.Archived || !strings.HasSuffix(story.Body, section) {
		t.Errorf("the Notes must end with the batch's verification and the enqueued evidence:\n%s\nwant\n%s", story.Body, section)
	}
	assertLanded(t, root, "orchestrator")
}

// roleCacheConfig makes the configuration a role's container gives its flai,
// <root>/.flai-cache/agents/<role>/flai/config.json, holding no host action,
// the configuration of t's commands (I-0256).
func roleCacheConfig(t *testing.T, root, role string) {
	t.Helper()
	path := filepath.Join(root, ".flai-cache", "agents", role, "flai", "config.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	useConfig(t, path)
}

// I-0256, ADR-0278 §5: the orchestrator's flai in its container reads its
// configuration from the role's cache folder, where no host action is on,
// so it would land a story by hand while the merge queue batches on the
// host. Run so, flai accept, its dry run, and flai move to done refuse before
// anything changes, naming the MCP tools accept and verify. On the host,
// with its configuration outside the role's cache, it accepts as before.
func TestTheOrchestratorInARolesContainerRefusesToAcceptByHand(t *testing.T) {
	root, head := orchestratedStoryInReview(t, true)
	mergeQueueOn(t, root) // on the host, the merge queue batches for the project
	mainBefore := gitIn(t, root, "rev-parse", "main")
	roleCacheConfig(t, root, "orchestrate")
	t.Setenv("FLAI_ROLE", "orchestrate")
	ev := evidenceFile(t, "Verdict: pass\n- 1: `cli/feature.go`\n")
	for _, args := range [][]string{
		{"accept", "S-0001", "--by", "orchestrator", "--verified", head, "--evidence", ev},
		{"accept", "S-0001", "--by", "orchestrator", "--verified", head, "--dry-run"},
		{"move", "S-0001", "done", "--by", "orchestrator", "--verified", head, "--evidence", ev},
	} {
		_, errOut, code := runIn(t, root, args...)
		if code == 0 {
			t.Errorf("flai %v in the orchestrator's container must be refused, not run with no host action on", args)
		}
		for _, want := range []string{"the host's actions cannot be read in a role's container", "the MCP tool accept", "the MCP tool verify", "ADR-0278"} {
			if !strings.Contains(errOut, want) {
				t.Errorf("flai %v: the refusal must say %q:\n%s", args, want, errOut)
			}
		}
	}
	assertNothingAccepted(t, root, mainBefore)

	// on the host, with the queue off for the project, it accepts
	useConfig(t, filepath.Join(t.TempDir(), "host.json"))
	if out, errOut, code := runIn(t, root, "accept", "S-0001", "--by", "orchestrator", "--verified", head, "--evidence", ev); code != 0 {
		t.Fatalf("the orchestrator on the host accepts: %d %s\n%s", code, errOut, out)
	}
	if last := acceptedS0001(t, root).Transitions; last[len(last)-1].To != workitem.Done {
		t.Errorf("the story is done: %+v", last)
	}
}

// acceptKlusterEvidence is the orchestrator's evidence for S-0001's one
// criterion naming its kluster record at commit, as a file.
func acceptKlusterEvidence(t *testing.T, commit string) (text, path string) {
	t.Helper()
	text = "Verdict: pass\n- 1: kluster deploy and checks passed at " + commit + " — the feature answers on s-0001"
	return text, evidenceFile(t, text+"\n")
}

// acceptKlusterPassedAt writes S-0001's record of a deploy and a checks run
// that passed at commit.
func acceptKlusterPassedAt(t *testing.T, root, commit string) {
	t.Helper()
	writeS0001Deploy(t, root, kluster.Record{Commit: commit, Outcome: kluster.OutcomePassed, ChecksCommit: commit, ChecksOutcome: kluster.OutcomePassed})
}

// S-0662, ADR-0292 §6: in a kluster project the orchestrator's evidence for a
// criterion may name the story's kluster record in place of changed files;
// with the deploy and the checks run passed at the head it verified, flai
// lands the story and writes that evidence in its Notes. The refusal of an
// acceptance without evidence names the form.
func TestTheOrchestratorAcceptsOnTheKlusterRecordAtTheVerifiedHead(t *testing.T) {
	t.Parallel()
	root, head := klusterStoryInReview(t)
	klusterOn(t, root, true)
	acceptKlusterPassedAt(t, root, head)
	_, errOut, code := runIn(t, root, "accept", "S-0001", "--by", "orchestrator", "--verified", head)
	if code == 0 || !strings.Contains(errOut, "a Verdict: line and one - <n>: <files> item per ticked criterion, or - <n>: kluster deploy and checks passed at <commit> for one its namespace's deploy and checks at the verified head show (ADR-0093)") {
		t.Errorf("an acceptance without evidence in a kluster project must name the kluster form: %d\n%s", code, errOut)
	}
	evidence, file := acceptKlusterEvidence(t, head[:12])
	if out, errOut, code := runIn(t, root, "accept", "S-0001", "--by", "orchestrator", "--verified", head, "--evidence", file); code != 0 {
		t.Fatalf("the orchestrator's acceptance on the kluster record: %d %s\n%s", code, errOut, out)
	}
	if story := acceptedS0001(t, root); !story.Archived || story.Status != workitem.Done || !strings.Contains(story.Body, evidence) {
		t.Errorf("the story is accepted with the evidence in its Notes: %s %v\n%s", story.Status, story.Archived, story.Body)
	}
}

// S-0662: an item naming the kluster record is refused, before anything is
// merged, when it names a commit that is neither the record's nor at the
// head, and when the kluster host action is off, each naming the criterion
// and what the record says.
func TestTheOrchestratorRefusesAKlusterRecordThatDoesNotMatch(t *testing.T) {
	t.Parallel()
	root, head := klusterStoryInReview(t)
	klusterOn(t, root, true)
	acceptKlusterPassedAt(t, root, head)
	mainBefore := gitIn(t, root, "rev-parse", "main")
	older := gitIn(t, root, "rev-parse", "story/S-0001~1")
	_, file := acceptKlusterEvidence(t, older[:12])
	_, errOut, code := runIn(t, root, "accept", "S-0001", "--by", "orchestrator", "--verified", head, "--evidence", file)
	want := "the evidence for acceptance criterion 1 (the feature ships) names the kluster record at " + older[:12] + ", but " + older[:12] + " is not the commit of the record's deploy, " + head[:12] + ", nor at the head " + head[:12] + ": "
	if code == 0 || !strings.Contains(errOut, want) || !strings.Contains(errOut, "cli/feature.go") {
		t.Errorf("a kluster item at another commit must be refused, naming the criterion and the record: %d\n%s", code, errOut)
	}
	assertNothingAccepted(t, root, mainBefore)

	useConfig(t, filepath.Join(t.TempDir(), "off.json"))
	_, file = acceptKlusterEvidence(t, head[:12])
	_, errOut, code = runIn(t, root, "accept", "S-0001", "--by", "orchestrator", "--verified", head, "--evidence", file)
	if code == 0 || !strings.Contains(errOut, "names the kluster record at "+head[:12]+", but no kluster evidence applies to S-0001: the kluster host action is off for this project, so name the changed files that meet it") {
		t.Errorf("a kluster item with the action off must be refused, saying why: %d\n%s", code, errOut)
	}
	assertNothingAccepted(t, root, mainBefore)
}
