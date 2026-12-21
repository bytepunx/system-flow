package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// approveLaneProject is acceptSuitesProject, permit as given, with
// laneBoardFile committed on main and story/S-0001 rebased onto it, S-0001
// still in review, the state before the lane, and its passing flai verify of
// both suites at the rebased head over main; it answers the root and the
// rebased head.
func approveLaneProject(t *testing.T, permit bool) (root, head string) {
	t.Helper()
	root, _ = acceptSuitesProject(t, permit, false)
	base := commitOnMain(t, root, "design/workflows/board.md", laneBoardFile, "chore: the validating lane")
	head = rebaseS0001(t, root)
	storeS0001SuitesVerify(t, root, head, base, []string{"behavior", "integration"})
	return root, head
}

// assertApprovedOnly fails unless main is still at mainBefore, S-0001 is
// still in review and not archived, and the merge queue holds one approval,
// S-0001's, by by, verified and evidence as given.
func assertApprovedOnly(t *testing.T, root, mainBefore, by, verified, evidence string) {
	t.Helper()
	assertNothingAccepted(t, root, mainBefore)
	st := readQueueState(t, root)
	if len(st.Enqueued) != 1 || len(st.Outcomes) != 0 {
		t.Fatalf("the acceptance must keep one approval and land nothing: %+v", st)
	}
	if e := st.Enqueued[0]; e.Story != "S-0001" || e.By != by || !e.At.Equal(landedAt) || e.Verified != verified || e.Evidence != evidence {
		t.Errorf("the approval is %+v, want S-0001 by %s at %s, verified %q, evidence %q", e, by, landedAt, verified, evidence)
	}
}

// S-1012, ADR-0394 §3: in a project whose workflow has the validating lane,
// the operator's acceptance of a story in review, by flai accept and by flai
// move done alike, is its approval: it keeps one in the merge queue's state,
// says so, and lands nothing, with the merge-queue host action on or off. A
// second acceptance is answered as approved already, changing nothing, and
// --json gives the lane under queue.
func TestTheOperatorsAcceptanceInReviewApprovesItForTheLane(t *testing.T) {
	t.Parallel()
	for name, args := range map[string][]string{
		"flai accept":    {"accept", "S-0001", "--by", "alex"},
		"flai move done": {"move", "S-0001", "done", "--by", "alex"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			root, _ := approveLaneProject(t, false)
			if name == "flai accept" {
				mergeQueueOn(t, root)
			}
			mainBefore := gitIn(t, root, "rev-parse", "main")
			out, errOut, code := runInAt(t, root, landedAt, args...)
			if code != 0 {
				t.Fatalf("flai %v: %d %s\n%s", args, code, errOut, out)
			}
			if want := "approved S-0001 for the validating lane validating at position 1 as alex, and it stays in review: flai serve pulls it into validating in the order approved"; !strings.HasPrefix(out, want) {
				t.Errorf("the answer must say the story was approved, %q:\n%s", want, out)
			}
			assertApprovedOnly(t, root, mainBefore, "alex", "", "")

			js, errOut, code := runInAt(t, root, landedAt, append(args, "--json")...)
			var again accepted
			if code != 0 || json.Unmarshal([]byte(js), &again) != nil {
				t.Fatalf("flai %v --json: %d %s\n%s", args, code, errOut, js)
			}
			if q := again.Queue; q == nil || q.Enqueued || q.Lane != "validating" || q.Position != 1 || q.By != "alex" {
				t.Errorf("a second acceptance must find the approval kept: %+v", q)
			}
			assertApprovedOnly(t, root, mainBefore, "alex", "", "")
		})
	}
}

// ADR-0399, S-1026: the operator's --dry-run of a story in review previews
// its approval, naming the lane and approving nothing; a story whose flai
// verify is from before its branch's head is approved, saying what the lane
// waits for; and while the lane's pull is held the preview has the refusal
// the approval gives.
func TestTheOperatorsDryRunInReviewPreviewsItsApproval(t *testing.T) {
	t.Parallel()
	root, head := approveLaneProject(t, false)
	mainBefore := gitIn(t, root, "rev-parse", "main")
	if res := dryRunAccept(t, root); len(res.Blockers) != 0 || res.Approves != "validating" || len(res.ApprovalWaits) != 0 || res.Queue != nil {
		t.Errorf("the dry run must preview an approval nothing holds: %q, approves %q, waits %q, queue %+v", res.Blockers, res.Approves, res.ApprovalWaits, res.Queue)
	}
	out, errOut, code := runInAt(t, root, landedAt, "accept", "S-0001", "--by", "alex", "--dry-run")
	if want := "would approve S-0001 for the validating lane validating"; code != 0 || !strings.Contains(out, want) || strings.Contains(out, "would merge") {
		t.Errorf("the dry run's text must say %q and no merge: %d %s\n%s", want, code, errOut, out)
	}
	if _, err := os.Stat(mergequeue.StatePath(filepath.Join(root, ".flai-cache"))); err == nil {
		t.Error("a dry run must approve nothing")
	}

	writeQueueState(t, root, mergequeue.State{Held: true, HeldBy: "alex", HeldAt: landedAt})
	if res := dryRunAccept(t, root); len(res.Blockers) != 1 || !strings.HasPrefix(res.Blockers[0], "the validating lane's pull is held (flai queue hold by alex)") {
		t.Errorf("a held pull must block the previewed approval: %q", res.Blockers)
	}
	writeQueueState(t, root, mergequeue.State{})

	storeS0001SuitesVerify(t, root, mainBefore, mainBefore, []string{"behavior", "integration"})
	waits := "the last flai verify of S-0001 passed at " + mainBefore[:7]
	if res := dryRunAccept(t, root); len(res.Blockers) != 0 || len(res.ApprovalWaits) != 1 || !strings.HasPrefix(res.ApprovalWaits[0], waits) {
		t.Errorf("a verify from before the head %s must hold no approval: %q, waits %q", head, res.Blockers, res.ApprovalWaits)
	}
	out, errOut, code = runInAt(t, root, landedAt, "accept", "S-0001", "--by", "alex")
	if code != 0 || !strings.HasPrefix(out, "approved S-0001") || !strings.Contains(out, "the lane pulls it once this clears: "+waits) {
		t.Errorf("the approval must be kept, saying what the lane waits for: %d %s\n%s", code, errOut, out)
	}
	assertApprovedOnly(t, root, mainBefore, "alex", "", "")
}

// S-1012, ADR-0394 §4, ADR-0093: the orchestrator's acceptance of a story in
// review, with accept_reviews on, is its approval, kept with the commit its
// verifier passed and its evidence; its dry run previews it against its
// acceptance's conditions, approving nothing; without --verified it is
// refused, naming the commit and the evidence it needs.
func TestTheOrchestratorsAcceptanceInReviewApprovesItWithItsEvidence(t *testing.T) {
	t.Parallel()
	root, head := approveLaneProject(t, true)
	mainBefore := gitIn(t, root, "rev-parse", "main")
	evidence := "Verdict: pass, tests and lint clean\n- 1: `cli/feature.go`"
	ev := evidenceFile(t, evidence+"\n")

	js, errOut, code := runInAt(t, root, landedAt, "accept", "S-0001", "--by", "orchestrator", "--verified", head, "--evidence", ev, "--dry-run", "--json")
	var dry accepted
	if code != 0 || json.Unmarshal([]byte(js), &dry) != nil {
		t.Fatalf("the orchestrator's dry run of an approval: %d %s\n%s", code, errOut, js)
	}
	if len(dry.OrchestratorBlockers) != 0 || dry.Queue != nil {
		t.Errorf("the dry run must preview the approval's conditions met, approving nothing: %+v %+v", dry.OrchestratorBlockers, dry.Queue)
	}
	if _, err := os.Stat(mergequeue.StatePath(filepath.Join(root, ".flai-cache"))); err == nil {
		t.Error("a dry run must approve nothing")
	}

	_, errOut, code = runInAt(t, root, landedAt, "accept", "S-0001", "--by", "orchestrator", "--evidence", ev)
	if want := "rule: the orchestrator approves S-0001 for the validating lane validating only with the commit its verifier passed, the head of story/S-0001, and its evidence: give --verified <commit> and --evidence <file> (ADR-0093, ADR-0394 §4)"; code == 0 || !strings.Contains(errOut, want) {
		t.Errorf("an approval without --verified must be refused with %q: %d\n%s", want, code, errOut)
	}

	out, errOut, code := runInAt(t, root, landedAt, "accept", "S-0001", "--by", "orchestrator", "--verified", head, "--evidence", ev)
	if code != 0 || !strings.HasPrefix(out, "approved S-0001 for the validating lane validating at position 1 as orchestrator") {
		t.Fatalf("the orchestrator's approval: %d %s\n%s", code, errOut, out)
	}
	assertApprovedOnly(t, root, mainBefore, workitem.ActivityOrchestrator, head, evidence)
}

// S-1012, ADR-0394 §4, ADR-0301 §7: a story whose branch changes the
// workflow file is the operator's alone, so the orchestrator's approval of
// it is refused, naming the file, and keeps nothing.
func TestABoardChangingStoryIsRefusedToTheOrchestratorsApproval(t *testing.T) {
	t.Parallel()
	root, _ := approveLaneProject(t, true)
	wt := filepath.Join(root, ".flai-cache", "worktrees", "S-0001")
	if err := os.WriteFile(filepath.Join(wt, "design", "workflows", "board.md"), []byte(laneBoardFile+"\nThe lane, reworded.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, wt, "add", "-A")
	gitIn(t, wt, "commit", "-q", "-m", "feat: [S-0001] reword the board")
	head := strings.TrimSpace(gitIn(t, root, "rev-parse", "story/S-0001"))
	storeS0001SuitesVerify(t, root, head, gitIn(t, root, "rev-parse", "main"), []string{"behavior", "integration"})
	mainBefore := gitIn(t, root, "rev-parse", "main")

	_, errOut, code := runInAt(t, root, landedAt, "accept", "S-0001", "--by", "orchestrator", "--verified", head, "--evidence", evidenceFile(t, "Verdict: pass\n- 1: `cli/feature.go`\n"))
	if want := "workflow_file: story/S-0001 changes the workflow file design/workflows/board.md, which is code the operator runs, so only the operator"; code == 0 || !strings.Contains(errOut, want) {
		t.Errorf("the orchestrator's approval of a board-changing story must be refused with %q: %d\n%s", want, code, errOut)
	}
	assertNothingAccepted(t, root, mainBefore)
	if _, err := os.Stat(mergequeue.StatePath(filepath.Join(root, ".flai-cache"))); err == nil {
		t.Errorf("a refused approval must keep nothing: %+v", readQueueState(t, root).Enqueued)
	}
}

// S-1012, ADR-0394: while flai queue hold holds the lane's pull, every
// acceptance of a story in review, the operator's by flai accept and flai
// move done and the orchestrator's, is refused, naming the move into the
// lane and flai accept there; so are --without-queue-tiers and
// --without-kluster, which would land it by hand from review.
func TestAnAcceptanceInReviewIsRefusedWhileTheLanesPullIsHeld(t *testing.T) {
	t.Parallel()
	root, head := approveLaneProject(t, true)
	writeQueueState(t, root, mergequeue.State{Held: true, HeldBy: "alex", HeldAt: landedAt})
	mainBefore := gitIn(t, root, "rev-parse", "main")
	ev := evidenceFile(t, "Verdict: pass\n- 1: `cli/feature.go`\n")
	held := "rule: the validating lane's pull is held (flai queue hold by alex), so S-0001's acceptance in review, which is its approval, is refused: to land it by hand, the operator moves it into the lane with flai move S-0001 validating and accepts it there with flai accept S-0001; flai queue resume lets the lane pull approved stories again (ADR-0394)"
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"accept", "S-0001", "--by", "alex"}, held},
		{[]string{"move", "S-0001", "done", "--by", "alex"}, held},
		{[]string{"accept", "S-0001", "--by", "orchestrator", "--verified", head, "--evidence", ev}, held},
		{[]string{"accept", "S-0001", "--by", "alex", "--without-kluster"}, "rule: --without-kluster lands S-0001 by hand, and with the validating lane validating a story lands from the lane alone: its acceptance in review is its approval, which the lane lands. To land it by hand, hold the lane's pull with flai queue hold, move it into the lane with flai move S-0001 validating, and accept it there with flai accept S-0001 --without-kluster (ADR-0394)"},
		{[]string{"accept", "S-0001", "--by", "alex", "--without-queue-tiers"}, "rule: --without-queue-tiers lands S-0001 by hand, and with the validating lane validating a story lands from the lane alone"},
	} {
		if _, errOut, code := runInAt(t, root, landedAt, c.args...); code == 0 || !strings.Contains(errOut, c.want) {
			t.Errorf("flai %v must be refused with %q: %d\n%s", c.args, c.want, code, errOut)
		}
	}
	assertNothingAccepted(t, root, mainBefore)
	if st := readQueueState(t, root); len(st.Enqueued) != 0 || !st.Held {
		t.Errorf("a refused acceptance must leave the held queue as it was: %+v", st)
	}
}

// S-1012, ADR-0394 §3: only a story waiting in the state before the lane is
// approved: one in the lane, the lane's landing (--lane), the queue's
// (--batch), and any story in a workflow with no lane land as before; and
// flai move <story> done from review is the approval's move only under the
// lane.
func TestOnlyAnAcceptanceOfAStoryBeforeTheLaneIsItsApproval(t *testing.T) {
	t.Parallel()
	lane, problem := workflow.Parse("design/workflows/board.md", laneBoardFile)
	if problem != nil {
		t.Fatal(problem)
	}
	review := &workitem.Item{ID: "S-0001", Type: workitem.Story, Status: workitem.Review}
	validating := &workitem.Item{ID: "S-0001", Type: workitem.Story, Status: "validating"}
	epic := &workitem.Item{ID: "E-0001", Type: workitem.Epic, Status: workitem.Review}
	for name, c := range map[string]struct {
		w    workflow.Workflow
		it   *workitem.Item
		o    acceptOptions
		want bool
	}{
		"a story in review":       {lane, review, acceptOptions{}, true},
		"the orchestrator's":      {lane, review, acceptOptions{by: "orchestrator"}, true},
		"a story in the lane":     {lane, validating, acceptOptions{}, false},
		"the lane's landing":      {lane, review, acceptOptions{lane: laneJob}, false},
		"the queue's landing":     {lane, review, acceptOptions{batch: landingBatch}, false},
		"an epic":                 {lane, epic, acceptOptions{}, false},
		"a workflow with no lane": {workflow.Baseline(), review, acceptOptions{}, false},
	} {
		got, ok := laneApproval(c.w, c.it, c.o)
		if ok != c.want || (ok && (got.State != "validating" || got.Approve != workitem.Review)) {
			t.Errorf("%s: laneApproval = %+v %v, want %v", name, got, ok, c.want)
		}
	}
	if !approvalMove(lane, review, workitem.Done) || approvalMove(lane, review, "validating") || approvalMove(lane, validating, workitem.Done) || approvalMove(workflow.Baseline(), review, workitem.Done) {
		t.Error("only a story's move to done from review under the lane is its approval's move")
	}
}
