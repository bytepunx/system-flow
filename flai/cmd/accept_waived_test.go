package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// guideCriteria are S-0001's acceptance criteria below: the first ticked, as
// orchestratedStoryInReview has it, and the second, which nobody verified,
// left unticked for the operator to waive.
const guideCriteria = "- [x] the feature ships\n- [ ] the guide says so\n"

// guideHeld is what holds the operator's acceptance of S-0001, on the baseline
// and from the lane, while its second criterion is neither ticked nor waived.
const guideHeld = "S-0001 has unchecked acceptance criteria"

// addGuideCriterion gives S-0001, in review in the project at root, its
// second criterion of guideCriteria, unticked, and clears what says flai
// serve started this session, since the operator alone waives it.
func addGuideCriterion(t *testing.T, root string) {
	t.Helper()
	noAgentEnv(t)
	file := filepath.Join(root, "wip/kanban/stories/S-0001-ship-it.md")
	s := read(t, file)
	with := strings.Replace(s, "- [x] the feature ships\n", guideCriteria, 1)
	if with == s {
		t.Fatalf("S-0001 has no criterion to add another after:\n%s", s)
	}
	if err := os.WriteFile(file, []byte(with), 0o644); err != nil {
		t.Fatal(err)
	}
}

// waiveGuide waives S-0001's second criterion as the operator, with flai
// criteria waive, and unwaiveGuide ends the waiver.
func waiveGuide(t *testing.T, root string) {
	t.Helper()
	if out, errOut, code := runIn(t, root, "criteria", "waive", "S-0001", "2", "--reason", "the guide is another story's", "--by", "alex"); code != 0 {
		t.Fatalf("flai criteria waive: %d %s\n%s", code, errOut, out)
	}
}

func unwaiveGuide(t *testing.T, root string) {
	t.Helper()
	if out, errOut, code := runIn(t, root, "criteria", "unwaive", "S-0001", "2", "--by", "alex"); code != 0 {
		t.Fatalf("flai criteria unwaive: %d %s\n%s", code, errOut, out)
	}
}

// waivableLaneProject is approveLaneProject with guideCriteria on S-0001, in
// review, and the sub-project cli, last released at 1.0.0, in main's
// manifest, so that what lands under cli is pending a release. It answers the
// root and the head of story/S-0001.
func waivableLaneProject(t *testing.T) (root, head string) {
	t.Helper()
	root, _ = acceptSuitesProject(t, false, false)
	commitOnMain(t, root, "system-flow.yaml", read(t, filepath.Join(root, "system-flow.yaml"))+"projects:\n  - name: cli\n    path: cli\n    kind: go\n", "chore: the sub-project cli")
	gitIn(t, root, "tag", "-a", "cli/v1.0.0", "-m", "cli 1.0.0")
	base := commitOnMain(t, root, "design/workflows/board.md", laneBoardFile, "chore: the validating lane")
	head = rebaseS0001(t, root)
	storeS0001SuitesVerify(t, root, head, base, []string{"behavior", "integration"})
	addGuideCriterion(t, root)
	return root, head
}

// approveAndValidateGuide has the operator approve S-0001 with flai accept in
// review, moves it into validating as flai serve does, and records its state
// job passed at head.
func approveAndValidateGuide(t *testing.T, root, head string) {
	t.Helper()
	out, errOut, code := runInAt(t, root, laneEntry.Add(-time.Hour), "accept", "S-0001", "--by", "alex")
	if code != 0 || !strings.HasPrefix(out, "approved S-0001 for the validating lane validating at position 1 as alex") {
		t.Fatalf("flai accept in review must approve a story with its open criterion waived: %d %s\n%s", code, errOut, out)
	}
	repo := openProject(t, root)
	it, err := repo.Get("S-0001")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Transition(it, "validating", "flai", "", laneEntry); err != nil {
		t.Fatalf("the lane must pull a story with its open criterion waived: %v", err)
	}
	writeLaneJob(t, root, head, nil)
}

// assertAcceptedWaived fails unless S-0001 is done and archived by by, its
// change on main, its second criterion still unticked and its waiver still
// beside it, in the archived file as committed, and flai check --strict finds
// nothing on the story. With the waiver taken out of the archived file the
// check reports story.unchecked, so that finding nothing is the waiver's.
func assertAcceptedWaived(t *testing.T, root, by string) {
	t.Helper()
	story := acceptedS0001(t, root)
	if last := story.Transitions[len(story.Transitions)-1]; !story.Archived || last.To != workitem.Done || last.By != by {
		t.Fatalf("S-0001 must be done and archived by %s: archived %v, %+v", by, story.Archived, last)
	}
	if got := gitIn(t, root, "show", "main:cli/feature.go"); got != "package cli" {
		t.Errorf("main must hold the story's change: %q", got)
	}
	const waiver = "waivers:\n  - criterion: the guide says so\n    reason: the guide is another story's\n    by: alex\n    at: 2026-09-15T21:00:00Z\n"
	committed := gitIn(t, root, "show", "main:"+filepath.ToSlash(mustRel(t, root, story.Path)))
	if !strings.Contains(committed, guideCriteria) || !strings.Contains(committed, waiver) {
		t.Errorf("the archived story must keep the box unticked and its waiver:\n%s", committed)
	}
	if found := findingsOnS0001(t, root); len(found) != 0 {
		t.Errorf("flai check --strict must find nothing on the story: %q", found)
	}

	kept := read(t, story.Path)
	if err := os.WriteFile(story.Path, []byte(strings.Replace(kept, waiver, "", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if found := findingsOnS0001(t, root); len(found) != 1 || !strings.HasPrefix(found[0], "error story.unchecked ") {
		t.Errorf("without its waiver the check must report story.unchecked alone: %q", found)
	}
	if err := os.WriteFile(story.Path, []byte(kept), 0o644); err != nil {
		t.Fatal(err)
	}
}

// findingsOnS0001 are flai check --strict's findings that name S-0001 by
// their path or their words, each as its level, rule, and message.
func findingsOnS0001(t *testing.T, root string) []string {
	t.Helper()
	out, errOut, _ := runInAt(t, root, landedAt, "check", "--strict", "--json")
	var res struct {
		Items    int `json:"items"`
		Findings []struct {
			Level   string `json:"level"`
			Rule    string `json:"rule"`
			Path    string `json:"path"`
			Message string `json:"message"`
		} `json:"findings"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil || res.Items == 0 {
		t.Fatalf("flai check --strict --json: %v, %d items\n%s\n%s", err, res.Items, errOut, out)
	}
	var on []string
	for _, f := range res.Findings {
		if strings.Contains(f.Path, "S-0001") || strings.Contains(f.Message, "S-0001") {
			on = append(on, f.Level+" "+f.Rule+" "+f.Message)
		}
	}
	return on
}

// assertRefusedWith fails unless flai args is refused, saying want.
func assertRefusedWith(t *testing.T, root, want string, args ...string) {
	t.Helper()
	if out, errOut, code := runInAt(t, root, landedAt, args...); code == 0 || !strings.Contains(errOut, want) {
		t.Errorf("flai %v must be refused with %q: %d %s\n%s", args, want, code, errOut, out)
	}
}

// S-1070 criteria 1 and 2, ADR-0406: with the validating lane, a story whose
// one unticked criterion the operator waived is approved in review, pulled
// into the lane, landed from it, and pending the next release, with no edit
// of the story between them.
func TestAWaivedStoryIsApprovedValidatedLandedAndPendingARelease(t *testing.T) {
	root, head := waivableLaneProject(t)
	waiveGuide(t, root)
	approveAndValidateGuide(t, root, head)
	if out, errOut, code := runInAt(t, root, landedAt, "accept", "S-0001", "--by", "alex", "--lane", laneJob); code != 0 {
		t.Fatalf("flai accept --lane: %d %s\n%s", code, errOut, out)
	}
	assertLaneLanded(t, root, "alex")
	assertAcceptedWaived(t, root, "alex")

	out, errOut, code := runInAt(t, root, landedAt, "release", "--pending", "--dry-run")
	if code != 0 || !strings.Contains(out, "S-0001") || !strings.Contains(out, "1.1.0") || !strings.Contains(out, "dry run: nothing changed") {
		t.Errorf("flai release --pending --dry-run must list the story in cli 1.1.0: %d %s\n%s", code, errOut, out)
	}
}

// S-1070 criteria 1 and 2, ADR-0406: on the baseline workflow, with no lane,
// flai accept lands the story in one step.
func TestAWaivedStoryIsAcceptedInOneStepOnTheBaseline(t *testing.T) {
	root, _ := orchestratedStoryInReview(t, false)
	addGuideCriterion(t, root)
	waiveGuide(t, root)
	if out, errOut, code := runInAt(t, root, landedAt, "accept", "S-0001", "--by", "alex"); code != 0 {
		t.Fatalf("flai accept: %d %s\n%s", code, errOut, out)
	}
	assertAcceptedWaived(t, root, "alex")
}

// S-1070 criteria 1 and 2, ADR-0406 §4: the orchestrator accepts the story
// with evidence for the ticked criterion alone.
func TestTheOrchestratorAcceptsAWaivedStoryOnItsTickedCriterionsEvidence(t *testing.T) {
	root, head := orchestratedStoryInReview(t, true)
	addGuideCriterion(t, root)
	waiveGuide(t, root)
	evidence := "Verdict: pass, tests and lint clean\n- 1: `cli/feature.go`"
	if out, errOut, code := runInAt(t, root, landedAt, "accept", "S-0001", "--by", "orchestrator", "--verified", head, "--evidence", evidenceFile(t, evidence+"\n")); code != 0 {
		t.Fatalf("the orchestrator's acceptance: %d %s\n%s", code, errOut, out)
	}
	if story := acceptedS0001(t, root); !strings.Contains(story.Body, "### Accepted by the orchestrator\n") || !strings.Contains(story.Body, evidence) {
		t.Errorf("the Notes must carry the evidence given:\n%s", story.Body)
	}
	assertAcceptedWaived(t, root, "orchestrator")
}

// S-1070 criterion 3, ADR-0406 §§1 and 5: a story with a criterion neither
// ticked nor waived is refused by the operator's acceptance on the baseline,
// by the orchestrator's, and by the approval for the lane, and so is one
// whose waiver was ended in review; nothing is merged, and the story stays in
// review.
func TestAnAcceptanceIsRefusedOnACriterionNeitherTickedNorWaived(t *testing.T) {
	baseline := func(permit bool) func(*testing.T) (string, string) {
		return func(t *testing.T) (string, string) {
			root, head := orchestratedStoryInReview(t, permit)
			addGuideCriterion(t, root)
			return root, head
		}
	}
	for name, c := range map[string]struct {
		project func(*testing.T) (root, head string)
		by      string
		want    string
	}{
		"the baseline":     {baseline(false), "alex", guideHeld},
		"the orchestrator": {baseline(true), "orchestrator", "acceptance criterion 2 of S-0001 is unticked: the guide says so"},
		"the lane":         {waivableLaneProject, "alex", "criteria_unticked: acceptance criterion 2 is unticked on S-0001"},
	} {
		t.Run(name, func(t *testing.T) {
			root, head := c.project(t)
			args := []string{"accept", "S-0001", "--by", c.by}
			if c.by == "orchestrator" {
				args = append(args, "--verified", head, "--evidence", evidenceFile(t, "Verdict: pass\n- 1: `cli/feature.go`\n- 2: `cli/feature.go`\n"))
			}
			mainBefore := gitIn(t, root, "rev-parse", "main")
			refused := func() {
				t.Helper()
				assertRefusedWith(t, root, c.want, args...)
				assertNothingAccepted(t, root, mainBefore)
				if st := readQueueState(t, root); len(st.Enqueued) != 0 {
					t.Errorf("a refused acceptance must keep no approval: %+v", st.Enqueued)
				}
			}
			refused()
			waiveGuide(t, root)
			unwaiveGuide(t, root)
			refused()
		})
	}
}

// S-1070 criterion 3, ADR-0406 §5: a waiver ended while the story waits in
// the lane holds its landing, though it was approved and its state job
// passed; nothing is merged, and the approval is kept. Waived again, the
// same landing goes through.
func TestALaneLandingIsRefusedOnceTheWaiverIsEnded(t *testing.T) {
	root, head := waivableLaneProject(t)
	waiveGuide(t, root)
	approveAndValidateGuide(t, root, head)
	unwaiveGuide(t, root)
	mainBefore := gitIn(t, root, "rev-parse", "main")
	landing := []string{"accept", "S-0001", "--by", "alex", "--lane", laneJob}
	assertRefusedWith(t, root, guideHeld, landing...)
	assertNothingLanded(t, root, mainBefore)

	waiveGuide(t, root)
	if out, errOut, code := runInAt(t, root, landedAt, landing...); code != 0 {
		t.Fatalf("flai accept --lane once waived again: %d %s\n%s", code, errOut, out)
	}
	assertLaneLanded(t, root, "alex")
}
