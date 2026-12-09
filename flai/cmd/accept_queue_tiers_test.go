package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/preview"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// storeS0001Report stores S-0001's last flai verify report in the project at
// root: run at commit, passed, with the tier test passed and the tier
// integration, marked queue, in the state given.
func storeS0001Report(t *testing.T, root, commit string, integration verify.State) {
	t.Helper()
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	rep := verify.Report{Story: "S-0001", Commit: commit, Passed: true, Steps: []verify.Step{
		{Name: "check", State: verify.Passed},
		{Name: "test", Tier: true, State: verify.Passed},
		{Name: "integration", Tier: true, State: integration},
	}}
	if err := verify.SaveReport(repo, rep); err != nil {
		t.Fatal(err)
	}
}

// queueTiersRefusal is the start of the refusal of S-0001's acceptance by
// hand while the merge queue batches and its tiers marked queue did not run
// at its head (ADR-0221).
const queueTiersRefusal = "S-0001 cannot be accepted yet: S-0001's tiers marked queue have not run at its head: "

// I-0203, ADR-0221: while the merge queue batches, the operator's acceptance
// of a story whose close-out left integration to the queue at its branch's
// head is refused, naming integration and flai verify --all, before anything
// is merged; --dry-run lists it as the blocker queue_tiers. Once a report at
// its head ran every tier, it is accepted.
func TestAHandAcceptanceWaitsForTheQueueTiersWhileTheQueueBatches(t *testing.T) {
	t.Parallel()
	root, head := orchestratedStoryInReview(t, true)
	mergeQueueOn(t, root)
	// held, so the hand acceptance lands rather than enqueues (S-0552)
	writeQueueState(t, root, mergequeue.State{Held: true})
	storeS0001Report(t, root, head, verify.Queued)
	mainBefore := gitIn(t, root, "rev-parse", "main")

	_, errOut, code := runIn(t, root, "accept", "S-0001", "--by", "alex")
	want := queueTiersRefusal + "its last flai verify did not run tier integration, marked queue; while the merge queue batches, a hand acceptance waits for them: run flai verify S-0001 --all"
	if code == 0 || !strings.Contains(errOut, want) || !strings.Contains(errOut, "flai queue add S-0001") || !strings.Contains(errOut, "--without-queue-tiers (ADR-0221)") {
		t.Fatalf("a hand acceptance without integration at the head must be refused with %q: %d\n%s", want, code, errOut)
	}
	assertNothingAccepted(t, root, mainBefore)

	out, errOut, code := runIn(t, root, "accept", "S-0001", "--by", "alex", "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("flai accept --dry-run: %d %s\n%s", code, errOut, out)
	}
	var res accepted
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if b := res.QueueTiersBlocker; b == nil || b.Code != preview.BlockQueueTiers || len(res.QueueTiers) != 1 || res.QueueTiers[0] != "integration" || len(res.Blockers) != 1 || res.Blockers[0] != b.Message {
		t.Errorf("--dry-run must list the blocker queue_tiers naming integration: %+v %q %q", res.QueueTiersBlocker, res.QueueTiers, res.Blockers)
	}
	assertNothingAccepted(t, root, mainBefore)

	storeS0001Report(t, root, head, verify.Passed)
	if out, errOut, code := runIn(t, root, "accept", "S-0001", "--by", "alex"); code != 0 {
		t.Fatalf("with integration passed at the head the story is accepted: %d %s\n%s", code, errOut, out)
	}
	if story := acceptedS0001(t, root); !story.Archived || story.Status != workitem.Done || strings.Contains(story.Body, "### Accepted without the queue tiers") {
		t.Errorf("the story is accepted with no override in its Notes: %s %v\n%s", story.Status, story.Archived, story.Body)
	}
}

// ADR-0221: a report at a commit other than the branch's head, and no report
// at all, refuse the hand acceptance too, saying why.
func TestAHandAcceptanceWaitsForAReportAtTheStorysHead(t *testing.T) {
	t.Parallel()
	root, head := orchestratedStoryInReview(t, true)
	mergeQueueOn(t, root)
	// held, so the hand acceptance lands rather than enqueues (S-0552)
	writeQueueState(t, root, mergequeue.State{Held: true})
	mainBefore := gitIn(t, root, "rev-parse", "main")

	if _, errOut, code := runIn(t, root, "accept", "S-0001", "--by", "alex"); code == 0 || !strings.Contains(errOut, queueTiersRefusal+"no flai verify has run on it;") {
		t.Errorf("with no report the hand acceptance must be refused: %d\n%s", code, errOut)
	}
	storeS0001Report(t, root, mainBefore, verify.Passed)
	want := queueTiersRefusal + "its last flai verify ran at " + mainBefore[:7] + ", not at its head " + head[:7] + ";"
	if _, errOut, code := runIn(t, root, "accept", "S-0001", "--by", "alex"); code == 0 || !strings.Contains(errOut, want) {
		t.Errorf("a report at an older commit must refuse the hand acceptance with %q: %d\n%s", want, code, errOut)
	}
	assertNothingAccepted(t, root, mainBefore)
}

// ADR-0221: --without-queue-tiers lands the story anyway and writes the tiers
// that did not run, who accepted, and when in its Notes; with no report it
// writes why.
func TestWithoutQueueTiersLandsTheStoryAndRecordsItInItsNotes(t *testing.T) {
	t.Parallel()
	root, head := orchestratedStoryInReview(t, true)
	mergeQueueOn(t, root)
	storeS0001Report(t, root, head, verify.Queued)
	if out, errOut, code := runInAt(t, root, landedAt, "accept", "S-0001", "--by", "alex", "--without-queue-tiers"); code != 0 {
		t.Fatalf("--without-queue-tiers lands the story: %d %s\n%s", code, errOut, out)
	}
	section := "### Accepted without the queue tiers\n\n- Tiers: integration\n- By: alex\n- At: 2026-09-17T09:00:00Z\n"
	if story := acceptedS0001(t, root); !story.Archived || story.Status != workitem.Done || !strings.Contains(story.Body, "## Notes\n") || !strings.HasSuffix(story.Body, section) {
		t.Errorf("the archived story's Notes must end with\n%s\ngot %s %v\n%s", section, story.Status, story.Archived, story.Body)
	}

	none, _ := orchestratedStoryInReview(t, true)
	mergeQueueOn(t, none)
	if out, errOut, code := runInAt(t, none, landedAt, "move", "S-0001", "done", "--by", "alex", "--without-queue-tiers"); code != 0 {
		t.Fatalf("flai move done --without-queue-tiers lands the story: %d %s\n%s", code, errOut, out)
	}
	section = "### Accepted without the queue tiers\n\n- Why: no flai verify has run on it\n- By: alex\n- At: 2026-09-17T09:00:00Z\n"
	if story := acceptedS0001(t, none); !story.Archived || !strings.HasSuffix(story.Body, section) {
		t.Errorf("with no report the Notes must end with\n%s\ngot\n%s", section, story.Body)
	}
}

// ADR-0221: while the queue does not batch, a hand acceptance is as before,
// whatever the report left to the queue, and --without-queue-tiers writes
// nothing.
func TestAHandAcceptanceIsUnchangedWhileTheQueueDoesNotBatch(t *testing.T) {
	t.Parallel()
	root, head := orchestratedStoryInReview(t, true)
	mergeQueueOn(t, filepath.Join(t.TempDir(), "another"))
	storeS0001Report(t, root, head, verify.Queued)
	if out, errOut, code := runIn(t, root, "accept", "S-0001", "--by", "alex", "--without-queue-tiers"); code != 0 {
		t.Fatalf("with the queue off for the project the hand acceptance is unchanged: %d %s\n%s", code, errOut, out)
	}
	if story := acceptedS0001(t, root); !story.Archived || strings.Contains(story.Body, "### Accepted without the queue tiers") {
		t.Errorf("the story is accepted with nothing written for the override:\n%s", story.Body)
	}
}

// ADR-0221: --without-queue-tiers is the operator's alone, refused with --by
// orchestrator and with --batch before anything changes.
func TestWithoutQueueTiersIsRefusedForTheOrchestratorAndTheQueuesLanding(t *testing.T) {
	t.Parallel()
	root, head := orchestratedStoryInReview(t, true)
	mainBefore := gitIn(t, root, "rev-parse", "main")
	ev := evidenceFile(t, "Verdict: pass\n- 1: `cli/feature.go`\n")
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"accept", "S-0001", "--by", "orchestrator", "--verified", head, "--evidence", ev, "--without-queue-tiers"}, "rule: --without-queue-tiers is the operator's: the orchestrator never lands S-0001 without the tiers marked queue"},
		{[]string{"accept", "S-0001", "--by", "alex", "--batch", landingBatch, "--without-queue-tiers"}, "rule: --without-queue-tiers is the operator's acceptance by hand, and --batch " + landingBatch + " is the merge queue's landing"},
	} {
		if _, errOut, code := runIn(t, root, c.args...); code == 0 || !strings.Contains(errOut, c.want) {
			t.Errorf("flai %v must be refused with %q: %d\n%s", c.args, c.want, code, errOut)
		}
	}
	assertNothingAccepted(t, root, mainBefore)
}

// commitRetirementBoard commits on the main checkout at root the baseline
// workflow file with the verify of its move to review replaced by review
// and that of its acceptance by accept, and returns main's new head.
func commitRetirementBoard(t *testing.T, root, review, accept string) string {
	t.Helper()
	base, err := os.ReadFile(filepath.Join("..", "internal", "workflow", "baseline", "board.md"))
	if err != nil {
		t.Fatal(err)
	}
	const (
		reviewVerify = "    verify: {suites: all, severity: warn}\n"
		acceptVerify = "effects: [accept], rules: [children-closed, criteria-ticked], verify: all}"
	)
	for _, want := range []string{reviewVerify, acceptVerify} {
		if !strings.Contains(string(base), want) {
			t.Fatalf("the baseline workflow file no longer gives %q", want)
		}
	}
	file := strings.Replace(string(base), reviewVerify, "    verify: "+review+"\n", 1)
	file = strings.Replace(file, acceptVerify, strings.Replace(acceptVerify, "verify: all", "verify: "+accept, 1), 1)
	return commitOnMain(t, root, "design/workflows/board.md", file, "chore: the move to review and the acceptance verify")
}

// S-0917 (ADR-0359 §5): while the merge queue batches, a hand acceptance of
// a story whose close-out left integration, a queue tier that gives when, to
// the queue waits for it once the workflow file names suites but gives no
// verify.when, as it did; once a transition's verify gives when, the tier's
// queue and when are ignored, so queue_tiers holds nothing while the
// acceptance's verify gives no when, and judges integration again once that
// when names its suite.
func TestQueueTiersFollowTheRetirementOfQueueAndWhen(t *testing.T) {
	t.Parallel()
	root, _ := orchestratedStoryInReview(t, true)
	m, err := os.ReadFile(filepath.Join(root, "system-flow.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	tiers := "tests:\n" +
		"  - name: go-test\n    suite: behavior\n    command: [\"true\"]\n    paths: [\"cli/**\"]\n" +
		"  - name: integration\n    command: [\"true\"]\n    paths: [\"cli/**\"]\n    queue: true\n    when: [\"cli/**\"]\n"
	commitOnMain(t, root, "system-flow.yaml", string(m)+tiers, "chore: the tiers")
	commitOnMain(t, root, "go.mod", "module example.com/fixture\n", "chore: the Go module")
	mergeQueueOn(t, root)
	// held, so the hand acceptance lands rather than enqueues (S-0552)
	writeQueueState(t, root, mergequeue.State{Held: true})

	// at returns the --dry-run's acceptance once main commits the board.
	at := func(review, accept string) accepted {
		t.Helper()
		commitRetirementBoard(t, root, review, accept)
		storeS0001Report(t, root, rebaseS0001(t, root), verify.Queued)
		return dryRunAccept(t, root)
	}
	const when = `when: {integration: ["cli/**"]}`
	res := at("{suites: all, severity: warn}", "[behavior, integration]")
	if b := res.QueueTiersBlocker; b == nil || b.Code != preview.BlockQueueTiers || !slices.Equal(res.QueueTiers, []string{"integration"}) {
		t.Errorf("a file that names suites but gives no verify.when keeps integration's queue and when, so queue_tiers names it: %+v %q %q", b, res.QueueTiers, res.Blockers)
	}
	res = at("{suites: all, severity: warn, "+when+"}", "[behavior, integration]")
	if res.QueueTiersBlocker != nil || len(res.QueueTiers) > 0 || res.QueueTiersWhy != "" {
		t.Errorf("once a verify gives when, integration's queue and when are ignored, and the acceptance's verify gives none, so queue_tiers holds nothing: %+v %q %q", res.QueueTiersBlocker, res.QueueTiers, res.QueueTiersWhy)
	}
	res = at("{suites: all, severity: warn, "+when+"}", "{suites: [behavior, integration], "+when+"}")
	if b := res.QueueTiersBlocker; b == nil || b.Code != preview.BlockQueueTiers || !slices.Equal(res.QueueTiers, []string{"integration"}) {
		t.Errorf("the acceptance's verify.when names integration, so queue_tiers names it: %+v %q %q", b, res.QueueTiers, res.Blockers)
	}
}
