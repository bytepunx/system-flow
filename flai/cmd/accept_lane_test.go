package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/preview"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/verifyrecord"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// laneBoardFile is the workflow file of the lane's projects below: the
// acceptance leaves from validating, a lane of the waiting kind after review,
// which flai serve moves a story into and whose runs name the suites behavior
// and integration (ADR-0394 §1).
const laneBoardFile = `---
title: Board
updated: 2026-12-18
status: active
states:
  - {name: backlog, kind: queue, initial: true, order: true}
  - {name: ready, kind: queue, order: true, limit: true}
  - {name: in-progress, kind: active, limit: true}
  - {name: review, kind: waiting, limit: true}
  - {name: validating, kind: waiting, limit: true, runs: {suites: [behavior, integration]}}
  - {name: done, kind: accepted}
  - {name: cancelled, kind: cancelled}
transitions:
  - {from: backlog, to: ready, effects: [commit], rules: [criteria-present, not-draft, after-done]}
  - {from: ready, to: in-progress, effects: [pull], rules: [not-blocked, not-held, task-after]}
  - {from: in-progress, to: review, rules: [has-task, no-open-question, clean-worktree, criteria-ticked]}
  - {from: review, to: validating, types: [story], by: [flai, operator], rules: [children-closed, criteria-ticked]}
  - {from: review, to: validating, types: [epic]}
  - {from: validating, to: done, types: [epic, story], by: [acceptance], effects: [accept], rules: [children-closed, criteria-ticked], verify: all}
  - {from: review, to: done, types: [task], rules: [children-closed]}
  - {from: in-progress, to: done, types: [task], rules: [children-closed]}
  - {from: review, to: in-progress, effects: [send-back], rules: [reason-given, not-blocked, task-after]}
  - {from: validating, to: in-progress, effects: [send-back], rules: [reason-given, not-blocked, task-after]}
  - {from: validating, to: review, types: [epic, story], rules: [reason-given]}
  - {from: in-progress, to: ready, rules: [criteria-present, not-draft, after-done]}
  - {from: ready, to: backlog}
  - {from: [backlog, ready, in-progress], to: cancelled, effects: [cancel], rules: [reason-given]}
  - {from: [review, validating], to: cancelled, by: [cascade], effects: [cancel], rules: [reason-given]}
  - {from: cancelled, to: backlog, effects: [reopen], rules: [parent-open]}
---

# Board
`

// laneJob is the state job laneProject records for S-0001's entry into the
// lane, and laneEntry when it entered.
const laneJob = "S-0001-20260916T081000Z"

var laneEntry = time.Date(2026, 9, 16, 8, 0, 0, 0, time.UTC)

// laneProject is acceptSuitesProject, permit as given, with laneBoardFile
// committed on main and story/S-0001 rebased onto it, S-0001 moved into
// validating by flai at laneEntry, its passing flai verify of both suites
// at the rebased head over main, and its state job laneJob passed there; it
// answers the root and the rebased head.
func laneProject(t *testing.T, permit bool) (root, head string) {
	t.Helper()
	root, _ = acceptSuitesProject(t, permit, false)
	base := commitOnMain(t, root, "design/workflows/board.md", laneBoardFile, "chore: the validating lane")
	head = rebaseS0001(t, root)
	repo := openProject(t, root)
	it, err := repo.Get("S-0001")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Transition(it, "validating", "flai", "", laneEntry); err != nil {
		t.Fatal(err)
	}
	storeS0001SuitesVerify(t, root, head, base, []string{"behavior", "integration"})
	writeLaneJob(t, root, head, nil)
	return root, head
}

// writeLaneJob records S-0001's state job laneJob for its entry into
// validating at laneEntry, passed at head, as flai serve writes it; edit,
// when not nil, changes it first.
func writeLaneJob(t *testing.T, root, head string, edit func(*closeout.Job)) {
	t.Helper()
	code := 0
	j := closeout.Job{ID: laneJob, Story: "S-0001", Kind: closeout.KindState, By: "flai", State: "validating", Entry: laneEntry,
		Started: laneEntry.Add(10 * time.Minute), Ended: laneEntry.Add(25 * time.Minute), ExitCode: &code, Head: head, Commit: head,
		Verdict: closeout.VerdictPassed, Outcome: closeout.OutcomeStayedInState}
	if edit != nil {
		edit(&j)
	}
	dir := closeout.Dir(filepath.Join(root, ".flai-cache"))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := closeout.WriteJob(dir, j); err != nil {
		t.Fatal(err)
	}
}

// approveS0001 writes a queue state holding S-0001's approval by by, with
// the verified commit and the evidence given, as the lane's approval is the
// merge queue's enqueue (ADR-0394 choice 3).
func approveS0001(t *testing.T, root, by, verified, evidence string) {
	t.Helper()
	writeQueueState(t, root, mergequeue.State{Enqueued: []mergequeue.Enqueued{{Story: "S-0001", By: by, At: laneEntry.Add(-time.Hour), Verified: verified, Evidence: evidence}}})
}

// assertLaneLanded fails unless S-0001 is done and archived, by by, and out
// of the merge queue's approvals, landed by the lane's job as by.
func assertLaneLanded(t *testing.T, root, by string) {
	t.Helper()
	story := acceptedS0001(t, root)
	if last := story.Transitions[len(story.Transitions)-1]; !story.Archived || last.To != workitem.Done || last.By != by {
		t.Errorf("S-0001 must be done and archived by %s: archived %v, %+v", by, story.Archived, last)
	}
	st := readQueueState(t, root)
	detail := "landed by the validating lane's state job " + laneJob + " as " + by
	if o := st.Outcomes; len(st.Enqueued) != 0 || len(o) != 1 || o[0].Story != "S-0001" || o[0].Outcome != mergequeue.OutcomeLanded || o[0].Detail != detail {
		t.Errorf("the approval must be spent and the story recorded landed, %q: %+v %+v", detail, st.Enqueued, o)
	}
}

// assertNothingLanded fails unless main is still at mainBefore and S-0001 is
// still in validating, its approval kept.
func assertNothingLanded(t *testing.T, root, mainBefore string) {
	t.Helper()
	if got := gitIn(t, root, "rev-parse", "main"); got != mainBefore {
		t.Errorf("main moved from %s to %s", mainBefore, got)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "wip/kanban/stories/S-0001-ship-it.md")); !strings.Contains(string(b), "status: validating") {
		t.Error("a refused landing must leave the story in validating")
	}
	if st := readQueueState(t, root); len(st.Enqueued) != 1 || len(st.Outcomes) != 0 {
		t.Errorf("a refused landing must keep the approval: %+v", st)
	}
}

// S-1012 criterion 2, ADR-0394 § Decision 2: flai accept --lane lands a
// story its state job passed in the lane, as its approver, taking the job's
// head as the commit verified, over a main that moved since only by a wip
// path and a path outside the story's change set, with no verify_behind_main
// and no queue tiers; the approval is spent and the story recorded landed.
func TestALaneLandingTakesItsStateJobsVerification(t *testing.T) {
	t.Parallel()
	root, head := laneProject(t, false)
	approveS0001(t, root, "alex", "", "")
	commitOnMain(t, root, "wip/agents/replan.md", "# Replan\n", "chore: replan forecasts")
	commitOnMain(t, root, "docs/note.md", "# Note\n", "docs: a note")

	out, errOut, code := runInAt(t, root, landedAt, "accept", "S-0001", "--by", "alex", "--lane", laneJob, "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("flai accept --lane --dry-run: %d %s\n%s", code, errOut, out)
	}
	var dry accepted
	if err := json.Unmarshal([]byte(out), &dry); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if len(dry.Blockers) != 0 || dry.Verified != head || dry.Lane != laneJob || dry.VerifyBehindMainBlocker != nil || dry.QueueTiersBlocker != nil || dry.VerifySuitesBlocker != nil {
		t.Errorf("the preview of the lane's landing must be clear and verified at the job's head: %+v", dry.Acceptance)
	}

	out, errOut, code = runInAt(t, root, landedAt, "accept", "S-0001", "--by", "alex", "--lane", laneJob)
	if code != 0 {
		t.Fatalf("flai accept --lane: %d %s\n%s", code, errOut, out)
	}
	if want := "landed from the validating lane on state job " + laneJob + ", verified at " + head[:12] + "\n"; !strings.Contains(out, want) {
		t.Errorf("the output must name the job and its verified commit, %q:\n%s", want, out)
	}
	if got := gitIn(t, root, "show", "main:cli/feature.go"); got != "package cli" {
		t.Errorf("main must hold the story's change: %q", got)
	}
	assertLaneLanded(t, root, "alex")
}

// ADR-0394 choice 4, ADR-0093 §4, ADR-0176: the orchestrator's landing from
// the lane needs no --verified nor --evidence; its Notes name the job's head
// and the job, the commit it approved the story at, and the evidence it
// approved the story with, or the evidence given.
func TestTheOrchestratorsLaneLandingWritesItsEvidence(t *testing.T) {
	t.Parallel()
	approved := "Verdict: pass, tests and lint clean\n- 1: `cli/feature.go`"
	given := "Verdict: pass at the lane's head\n- 1: `cli/feature.go`"
	for _, ev := range []string{"", given} {
		root, head := laneProject(t, true)
		approveS0001(t, root, "orchestrator", head, approved)
		args := []string{"accept", "S-0001", "--by", "orchestrator", "--lane", laneJob}
		if ev != "" {
			args = append(args, "--evidence", evidenceFile(t, ev+"\n"))
		}
		if out, errOut, code := runInAt(t, root, landedAt, args...); code != 0 {
			t.Fatalf("the orchestrator's landing, evidence %q: %d %s\n%s", ev, code, errOut, out)
		}
		section := "## Notes\n\n### Accepted by the orchestrator\n\n- Verified: " + head + "\n- Lane: " + laneJob + "\n"
		written := ev
		if ev == "" {
			section += "- Enqueued verified: " + head + "\n"
			written = approved
		}
		section += "- At: 2026-09-17T09:00:00Z\n\n" + written + "\n"
		if story := acceptedS0001(t, root); !strings.HasSuffix(story.Body, section) {
			t.Errorf("the Notes must end with the job's head, the job, and the evidence:\n%s\nwant\n%s", story.Body, section)
		}
		assertLaneLanded(t, root, "orchestrator")
	}
}

// S-1012 criterion 2, ADR-0394 § Decision 2: flai accept --lane is refused,
// changing nothing, unless the job named is the story's latest, of its entry
// into the lane, and passed, the story's branch is at the head the job
// verified, and main moved since only by paths the gate passes over; and
// beside --verified, --batch, --without-queue-tiers, or --without-kluster.
// A dry run of a main that moved under the story lists the lane's reason,
// not verify_behind_main.
func TestALaneLandingIsRefusedUnlessItsJobVerifiedWhatLands(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		edit  func(*closeout.Job)
		move  func(t *testing.T, root string)
		extra []string
		want  string
	}{
		"another job":      {extra: []string{"--lane", "S-0001-20260916T070000Z"}, want: "state job S-0001-20260916T070000Z is not S-0001's latest: " + laneJob + " is"},
		"an earlier entry": {edit: func(j *closeout.Job) { j.Entry = laneEntry.Add(-time.Hour) }, want: "state job " + laneJob + " ran for S-0001's entry into validating at 2026-09-16T07:00:00Z, not for its entry into validating at 2026-09-16T08:00:00Z"},
		"a failed job": {edit: func(j *closeout.Job) {
			j.Verdict, j.StoppedAt, j.Outcome = closeout.VerdictStopped, "suite integration", closeout.OutcomeNotSentBack
		}, want: "state job " + laneJob + " of S-0001 did not pass (stopped at suite integration, not sent back)"},
		"branch moved": {move: func(t *testing.T, root string) {
			wt := filepath.Join(root, ".flai-cache", "worktrees", "S-0001")
			if err := os.WriteFile(filepath.Join(wt, "cli", "more.go"), []byte("package cli\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			gitIn(t, wt, "add", "-A")
			gitIn(t, wt, "commit", "-q", "-m", "feat: [S-0001] more")
		}, want: "the head state job " + laneJob + " rebased and verified; the branch moved since"},
		"main moved": {move: func(t *testing.T, root string) {
			commitOnMain(t, root, "cli/conditions.go", "package cli\n\nconst Condition = \"the new words\"\n", "feat: a condition")
		}, want: "main moved since state job " + laneJob + " verified S-0001 at"},
		"--verified beside it":  {extra: []string{"--by", "orchestrator", "--verified", "HEAD"}, want: "rule: --lane " + laneJob + " takes the validating lane's state job's verification of S-0001's rebased head in place of --verified's"},
		"--batch beside it":     {extra: []string{"--batch", landingBatch}, want: "rule: --batch " + landingBatch + " is the merge queue's landing and --lane " + laneJob + " the validating lane's: give one or the other"},
		"--without-queue-tiers": {extra: []string{"--without-queue-tiers"}, want: "rule: --without-queue-tiers is the operator's acceptance by hand, and --lane " + laneJob + " is the validating lane's landing"},
		"--without-kluster":     {extra: []string{"--without-kluster"}, want: "rule: --without-kluster is the operator's acceptance by hand, and --lane " + laneJob + " is the validating lane's landing"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			root, head := laneProject(t, true)
			approveS0001(t, root, "alex", "", "")
			if c.edit != nil {
				writeLaneJob(t, root, head, c.edit)
			}
			if c.move != nil {
				c.move(t, root)
			}
			mainBefore := gitIn(t, root, "rev-parse", "main")
			args := append([]string{"accept", "S-0001", "--by", "alex", "--lane", laneJob}, c.extra...)
			_, errOut, code := runInAt(t, root, landedAt, args...)
			if code == 0 || !strings.Contains(errOut, c.want) {
				t.Errorf("flai %v must be refused with %q: %d\n%s", args, c.want, code, errOut)
			}
			assertNothingLanded(t, root, mainBefore)
			if name != "main moved" {
				return
			}
			out, errOut, code := runInAt(t, root, landedAt, "accept", "S-0001", "--by", "alex", "--lane", laneJob, "--dry-run", "--json")
			var res accepted
			if code != 0 || json.Unmarshal([]byte(out), &res) != nil {
				t.Fatalf("flai accept --lane --dry-run: %d %s\n%s", code, errOut, out)
			}
			if res.VerifyBehindMainBlocker != nil || len(res.Blockers) != 1 || !strings.Contains(res.Blockers[0], "send back go-test, integration, which that verify ran: cli/conditions.go") {
				t.Errorf("the lane's own reason, by the gate's judgement, must be the one blocker, not verify_behind_main: %+v %q", res.VerifyBehindMainBlocker, res.Blockers)
			}
		})
	}
}

// ADR-0394 choice 10: a story in a project whose workflow has no lane is
// never landed with --lane: it is refused, changing nothing, naming that its
// state is not the lane.
func TestALaneLandingIsRefusedForAStoryNotInTheLane(t *testing.T) {
	t.Parallel()
	root, head := orchestratedStoryInReview(t, false)
	writeLaneJob(t, root, head, func(j *closeout.Job) { j.State = workitem.Review })
	mainBefore := gitIn(t, root, "rev-parse", "main")
	_, errOut, code := runInAt(t, root, landedAt, "accept", "S-0001", "--by", "alex", "--lane", laneJob)
	if want := "S-0001 is review, which is not the validating lane, so it cannot land on state job " + laneJob; code == 0 || !strings.Contains(errOut, want) {
		t.Errorf("--lane in a project without the lane must be refused with %q: %d\n%s", want, code, errOut)
	}
	assertNothingAccepted(t, root, mainBefore)
}

// S-1078: under an acceptance that needs every suite, an acceptance by hand
// from the validating lane is refused as verify_suites, changing nothing,
// unless the suites the lane's runs names passed at the branch's head, in the
// state job of the story's entry into the lane or in its last flai verify.
// With no job, one running, failed, at another head, of an earlier entry, or
// unreadable it is refused, saying which; a report of both suites that did
// not pass, is of another commit, or holds a tier of one carried from an
// earlier commit (ADR-0415 §6) does not stand in for the job.
func TestAHandAcceptanceFromTheLaneNeedsTheLanesSuitesPassedAtTheHead(t *testing.T) {
	t.Parallel()
	jobFile := func(root string) string {
		return closeout.File(closeout.Dir(filepath.Join(root, ".flai-cache")), "S-0001", closeout.StateSuffix)
	}
	noJob := func(t *testing.T, root string) {
		if err := os.Remove(jobFile(root)); err != nil {
			t.Fatal(err)
		}
	}
	unreadableReport := func(t *testing.T, root string) {
		if err := os.WriteFile(verify.ReportPath(openProject(t, root), "S-0001"), []byte("{"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	report := func(commit string, passed bool, suites []string) func(*verify.Report) {
		return func(r *verify.Report) {
			r.Suites, r.Passed = suites, passed
			if commit != "" {
				r.Commit = commit
			}
			if !passed {
				r.StoppedAt, r.Steps[2].State = "integration", verify.Failed
			}
		}
	}
	other := strings.Repeat("a", 40)
	both := []string{"behavior", "integration"}
	carried := func(suite string) func(*verify.Report) {
		return func(r *verify.Report) {
			r.Suites = append([]string{"static"}, both...)
			for _, name := range r.Suites {
				r.SuiteRuns = append(r.SuiteRuns, verifyrecord.Suite{Name: name, Passed: true, Commit: r.Commit, Tiers: []verifyrecord.Tier{
					{Name: name, State: verifyrecord.Reused, Carried: name == suite}}})
			}
		}
	}
	// the entry an earlier run of every suite left, which the last run, of
	// behavior alone, did not replace
	keptCarried := func(r *verify.Report) {
		carried("integration")(r)
		r.Suites = []string{"behavior"}
	}
	for name, c := range map[string]struct {
		report func(*verify.Report)
		job    func(*closeout.Job)
		change func(t *testing.T, root string)
		// want is in the refusal; "" is an acceptance that lands
		want string
	}{
		"no state job":  {change: noJob, want: "it has had no state job"},
		"a job running": {job: func(j *closeout.Job) { j.Ended, j.ExitCode, j.Verdict, j.Outcome = time.Time{}, nil, "", "" }, want: "state job " + laneJob + " of S-0001 has not ended"},
		"a failed job": {job: func(j *closeout.Job) {
			j.Verdict, j.StoppedAt, j.Outcome = closeout.VerdictStopped, "suite integration", closeout.OutcomeNotSentBack
		}, want: "did not pass (stopped at suite integration, not sent back)"},
		"another head":     {job: func(j *closeout.Job) { j.Commit = other }, want: "state job " + laneJob + " verified aaaaaaaaaaaa, and story/S-0001 is at "},
		"an earlier entry": {job: func(j *closeout.Job) { j.Entry = laneEntry.Add(-time.Hour) }, want: "not for its entry into validating at 2026-09-16T08:00:00Z"},
		"an unreadable job": {change: func(t *testing.T, root string) {
			if err := os.WriteFile(jobFile(root), []byte("{"), 0o644); err != nil {
				t.Fatal(err)
			}
		}, want: "cannot read the close-out job at "},
		"an unreadable report and no job": {change: func(t *testing.T, root string) {
			noJob(t, root)
			unreadableReport(t, root)
		}, want: "it has had no state job"},
		"a tier of the lane's suite carried": {report: carried("integration"), change: noJob,
			want: "its last flai verify reused tiers of integration that passed at an earlier commit, and it has had no state job"},
		"a tier carried in a suite the last verify did not run": {report: keptCarried, change: noJob,
			want: "shows: it has had no state job"},
		"both suites passed at another commit":    {report: report(other, true, both), change: noJob, want: "it has had no state job"},
		"both suites run at the head, one failed": {report: report("", false, both), change: noJob, want: "it has had no state job"},
		"such a tier carried, the job passed":     {report: carried("integration")},
		"a tier of another suite carried":         {report: carried("static"), change: noJob},
		"the job passed at the head":              {},
		"the last verify ran both at the head":    {report: report("", true, both), change: noJob},
		"the last verify ran every suite there":   {report: report("", true, nil), change: noJob},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			root, head := laneProject(t, false)
			base := strings.TrimSpace(gitIn(t, root, "merge-base", "main", head))
			rep := verify.Report{Story: "S-0001", Commit: head, Base: "main", BaseCommit: base, MergeBase: base, Passed: true, Paths: []string{"cli/feature.go"}, Suites: []string{"behavior"}, Steps: []verify.Step{
				{Name: "check", State: verify.Passed},
				{Name: "go-test", Tier: true, State: verify.Passed},
				{Name: "integration", Tier: true, State: verify.Passed},
			}}
			if c.report != nil {
				c.report(&rep)
			}
			if err := verify.SaveReport(openProject(t, root), rep); err != nil {
				t.Fatal(err)
			}
			if c.job != nil {
				writeLaneJob(t, root, head, c.job)
			}
			if c.change != nil {
				c.change(t, root)
			}
			mainBefore := gitIn(t, root, "rev-parse", "main")
			out, errOut, code := runInAt(t, root, landedAt, "accept", "S-0001", "--by", "alex", "--dry-run", "--json")
			var dry accepted
			if code != 0 || json.Unmarshal([]byte(out), &dry) != nil {
				t.Fatalf("flai accept --dry-run: %d %s\n%s", code, errOut, out)
			}
			b := dry.VerifySuitesBlocker
			_, errOut, code = runInAt(t, root, landedAt, "accept", "S-0001", "--by", "alex")
			if c.want == "" {
				if b != nil || code != 0 {
					t.Errorf("the acceptance must land with no verify_suites: %+v, exit %d\n%s", b, code, errOut)
				}
				return
			}
			if strings.HasPrefix(name, "a tier ") && !slices.Equal(dry.SuitesNotRun, []string{"integration"}) {
				t.Errorf("suites_not_run is %q, want integration once", dry.SuitesNotRun)
			}
			if b == nil || b.Code != preview.BlockVerifySuites || !strings.Contains(b.Message, c.want) ||
				!strings.HasPrefix(b.Message, "S-0001 is accepted from validating only once behavior, integration passed at its branch's head") ||
				!strings.Contains(b.Message, "flai verify S-0001 --job") {
				t.Errorf("the dry run must hold it as verify_suites with %q: %+v", c.want, b)
			}
			if code == 0 || !strings.Contains(errOut, c.want) {
				t.Errorf("the acceptance must be refused with %q: %d\n%s", c.want, code, errOut)
			}
			if got := gitIn(t, root, "rev-parse", "main"); got != mainBefore {
				t.Errorf("a refused acceptance moved main from %s to %s", mainBefore, got)
			}
		})
	}
}
