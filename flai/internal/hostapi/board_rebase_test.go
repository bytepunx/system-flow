package hostapi

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/checksstate"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/kluster"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// rebaseLab is a harbour project whose cache dir takes the job records and
// logs of the stories on a board made up for the test.
type rebaseLab struct {
	t       *testing.T
	repo    *workitem.Repo
	dir     string
	started time.Time
}

func newRebaseLab(t *testing.T) *rebaseLab {
	t.Helper()
	repo, err := workitem.Open(harbour(t).Root)
	if err != nil {
		t.Fatal(err)
	}
	dir := closeout.Dir(repo.CacheDir())
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return &rebaseLab{t: t, repo: repo, dir: dir, started: time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC)}
}

func (l *rebaseLab) at(s int) time.Time { return l.started.Add(time.Duration(s) * time.Second) }

// job writes j, of story, with its id and start.
func (l *rebaseLab) job(story string, j closeout.Job) {
	l.t.Helper()
	j.ID, j.Story, j.By, j.Started = story+"-20261203T090000Z", story, "flai", l.started
	if err := closeout.WriteJob(l.dir, j); err != nil {
		l.t.Fatal(err)
	}
}

// log writes story's close-out and resolve job log.
func (l *rebaseLab) log(story string, lines ...string) {
	l.t.Helper()
	if err := os.WriteFile(closeout.LogPath(l.repo.CacheDir(), story), []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		l.t.Fatal(err)
	}
}

// thread opens a send-back thread, resolved when resolved, and returns its id.
func (l *rebaseLab) thread(resolved bool) string {
	l.t.Helper()
	th, err := threads.New(l.repo, threads.NewOptions{On: "S-0001", Title: "Acceptance sent back: S-0001", Author: "flai", Text: "settle it", Now: l.started})
	if err != nil {
		l.t.Fatal(err)
	}
	if resolved {
		if _, err := threads.Resolve(l.repo, th.ID, "flai", "back in review", l.at(60)); err != nil {
			l.t.Fatal(err)
		}
	}
	return th.ID
}

// S-0867: board.get gives each story card in progress or in review the step
// of rebase and resolve it is on: a resolve job running its rebase,
// rebasing; running its close-out, closing out, with the tier running and
// the round; a state job running its rebase, rebasing; a story in progress
// sent back by its last resolve job on a thread still open, resolving
// conflicts when the rebase stopped on them, else fixing the tier it stopped
// at. A story with no job, one whose job passed, a close-out running, a
// send-back whose thread is resolved or whose story is back in review, a
// story in another state, and a task carry none.
func TestBoardRebaseGivesEachCardTheStepItIsOn(t *testing.T) {
	l := newRebaseLab(t)
	ended := func(j closeout.Job) closeout.Job {
		j.Ended, j.Verdict = l.at(30), closeout.VerdictStopped
		return j
	}
	resolve := closeout.KindResolve

	// in progress, sent back on conflicts, thread open
	l.job("S-0101", ended(closeout.Job{Kind: resolve, StoppedAt: closeout.StepRebase, Outcome: closeout.OutcomeSentBack, Thread: l.thread(false), Conflicts: []string{"quay.go"}}))
	// in progress, sent back at go-test, thread open
	l.job("S-0102", ended(closeout.Job{Kind: resolve, StoppedAt: "go-test", Outcome: closeout.OutcomeSentBack, Thread: l.thread(false)}))
	// in progress, sent back on conflicts, thread resolved
	l.job("S-0103", ended(closeout.Job{Kind: resolve, StoppedAt: closeout.StepRebase, Outcome: closeout.OutcomeSentBack, Thread: l.thread(true), Conflicts: []string{"quay.go"}}))
	// in review, rebasing
	l.job("S-0104", closeout.Job{Kind: resolve})
	l.log("S-0104", closeout.StartedLine(closeout.SourceResolve, "S-0104", closeout.LineStep, closeout.StepRebase, l.at(0)))
	// in review, closing out its second round of three, running unit
	l.job("S-0105", closeout.Job{Kind: resolve})
	l.log("S-0105",
		closeout.StartedLine(closeout.SourceResolve, "S-0105", closeout.LineStep, closeout.StepRebase, l.at(0)),
		closeout.EndedLine(closeout.SourceResolve, "S-0105", closeout.LineStep, "passed", closeout.StepRebase, l.at(2)),
		closeout.StartedLine(closeout.SourceResolve, "S-0105", closeout.LineStep, closeout.StepCloseOut, l.at(3)),
		"close-out: flai verify S-0105 --json",
		"close-out: main moved during the run; flai stream sync S-0105 (round 2 of 3)",
		"close-out: flai verify S-0105 --json",
		closeout.StartedLine(closeout.SourceVerify, "S-0105", closeout.LineTier, "unit", l.at(9)),
	)
	// in review, sent back on conflicts with its thread open, but back in review
	l.job("S-0106", ended(closeout.Job{Kind: resolve, StoppedAt: closeout.StepRebase, Outcome: closeout.OutcomeSentBack, Thread: l.thread(false), Conflicts: []string{"quay.go"}}))
	// in review, a state job running its rebase
	l.job("S-0107", closeout.Job{Kind: closeout.KindState, State: workitem.Review, Entry: l.started, StateSteps: []closeout.StateStep{
		{Kind: closeout.StateStepRebase, Name: closeout.StepRebase, Started: l.at(1)},
		{Kind: closeout.StateStepSuite, Name: "all"},
	}})
	// in review, a resolve job that passed
	l.job("S-0108", closeout.Job{Kind: resolve, Ended: l.at(30), Verdict: closeout.VerdictPassed, Outcome: closeout.OutcomeStayed})
	// in review, no job: S-0109
	// in review, a close-out running
	l.job("S-0110", closeout.Job{})
	l.log("S-0110", "close-out: flai verify S-0110 --json")
	// in review, a state job past its rebase, running its suites
	l.job("S-0112", closeout.Job{Kind: closeout.KindState, State: workitem.Review, Entry: l.started, StateSteps: []closeout.StateStep{
		{Kind: closeout.StateStepRebase, Name: closeout.StepRebase, Started: l.at(1), Ended: l.at(2), Outcome: closeout.StepPassed},
		{Kind: closeout.StateStepSuite, Name: "all", Started: l.at(3)},
	}})
	// done, with a resolve job running: not read
	l.job("S-0111", closeout.Job{Kind: resolve})

	story := func(id string) workitem.BoardCard { return workitem.BoardCard{ID: id, Type: workitem.Story} }
	v := workitem.BoardView{Columns: map[string][]workitem.BoardCard{
		workitem.InProgress: {story("S-0101"), story("S-0102"), story("S-0103"), {ID: "T-0101", Type: workitem.Task}},
		workitem.Review:     {story("S-0104"), story("S-0105"), story("S-0106"), story("S-0107"), story("S-0108"), story("S-0109"), story("S-0110"), story("S-0112")},
		workitem.Done:       {story("S-0111")},
	}}

	boardRebase(l.repo, &v)

	job := func(id string) string { return id + "-20261203T090000Z" }
	want := map[string]*workitem.CardRebase{
		"S-0101": {Step: workitem.RebaseResolvingConflicts, Job: job("S-0101")},
		"S-0102": {Step: workitem.RebaseFixing, Tier: "go-test", Job: job("S-0102")},
		"S-0104": {Step: workitem.RebaseRebasing, Job: job("S-0104")},
		"S-0105": {Step: workitem.RebaseClosingOut, Tier: "unit", Round: 2, Rounds: 3, Job: job("S-0105")},
		"S-0107": {Step: workitem.RebaseRebasing, Job: job("S-0107")},
	}
	for st, cards := range v.Columns {
		for _, c := range cards {
			w := want[c.ID]
			switch {
			case w == nil && c.Rebase != nil:
				t.Errorf("%s in %s has rebase %+v, want none", c.ID, st, *c.Rebase)
			case w != nil && (c.Rebase == nil || *c.Rebase != *w):
				t.Errorf("%s in %s has rebase %+v, want %+v", c.ID, st, c.Rebase, *w)
			}
		}
	}
}

// S-0867: board.get answers a card's rebase step as rebase, with its step,
// tier, and job, and leaves rebase out of a card on none.
func TestBoardGetAnswersTheRebaseStep(t *testing.T) {
	p := harbour(t)
	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	cranes, err := repo.Get("S-0002")
	if err != nil {
		t.Fatal(err)
	}
	for i, to := range []string{workitem.Ready, workitem.InProgress} {
		if _, err := repo.Transition(cranes, to, "olive", "", t0.Add(time.Duration(i+1)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	th, err := threads.New(repo, threads.NewOptions{On: "S-0002", Title: "Acceptance sent back: S-0002", Author: "flai", Text: "fix go-test", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	dir := closeout.Dir(repo.CacheDir())
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	job := closeout.Job{ID: "S-0002-20260920T080000Z", Story: "S-0002", Kind: closeout.KindResolve, By: "flai", Started: t0, Ended: t0.Add(time.Minute),
		Verdict: closeout.VerdictStopped, StoppedAt: "go-test", Outcome: closeout.OutcomeSentBack, Thread: th.ID}
	if err := closeout.WriteJob(dir, job); err != nil {
		t.Fatal(err)
	}

	var v struct {
		Columns map[string][]struct {
			ID     string
			Rebase *workitem.CardRebase `json:"rebase"`
		}
	}
	if err := call(t, p, "board.get", `{}`, &v); err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, col := range v.Columns {
		for _, c := range col {
			switch {
			case c.ID == "S-0002":
				seen++
				if c.Rebase == nil || *c.Rebase != (workitem.CardRebase{Step: workitem.RebaseFixing, Tier: "go-test", Job: job.ID}) {
					t.Errorf("S-0002's rebase %+v, want fixing go-test of %s", c.Rebase, job.ID)
				}
			case c.Rebase != nil:
				t.Errorf("%s has rebase %+v with no job", c.ID, *c.Rebase)
			}
		}
	}
	if seen != 1 {
		t.Errorf("S-0002 is on the board %d times, want once", seen)
	}
}

// S-0874: board.get gives each story card in progress or in review whose own
// close-out job runs that job and the tier it runs, no tier before its first.
// A close-out that ended, a story in rebase and resolve, which keeps its
// rebase step, and a story in another state carry none.
func TestBoardRebaseGivesARunningCloseOutItsJobAndTier(t *testing.T) {
	l := newRebaseLab(t)

	// in progress, a close-out running unit
	l.job("S-0201", closeout.Job{})
	l.log("S-0201",
		"close-out: flai verify S-0201 --json",
		closeout.StartedLine(closeout.SourceVerify, "S-0201", closeout.LineTier, "gofmt", l.at(1)),
		closeout.EndedLine(closeout.SourceVerify, "S-0201", closeout.LineTier, "passed", "gofmt", l.at(2)),
		closeout.StartedLine(closeout.SourceVerify, "S-0201", closeout.LineTier, "unit", l.at(3)),
	)
	// in review, a close-out running before its first tier
	l.job("S-0202", closeout.Job{})
	l.log("S-0202", "close-out: flai verify S-0202 --json")
	// in review, a close-out that ended
	l.job("S-0203", closeout.Job{Ended: l.at(30), Verdict: closeout.VerdictPassed})
	// in review, a rebase and resolve job closing out
	l.job("S-0204", closeout.Job{Kind: closeout.KindResolve})
	l.log("S-0204",
		closeout.StartedLine(closeout.SourceResolve, "S-0204", closeout.LineStep, closeout.StepRebase, l.at(0)),
		closeout.EndedLine(closeout.SourceResolve, "S-0204", closeout.LineStep, "passed", closeout.StepRebase, l.at(2)),
		closeout.StartedLine(closeout.SourceResolve, "S-0204", closeout.LineStep, closeout.StepCloseOut, l.at(3)),
		"close-out: flai verify S-0204 --json",
		closeout.StartedLine(closeout.SourceVerify, "S-0204", closeout.LineTier, "unit", l.at(4)),
	)
	// done, with a close-out running: not read
	l.job("S-0205", closeout.Job{})

	story := func(id string) workitem.BoardCard { return workitem.BoardCard{ID: id, Type: workitem.Story} }
	v := workitem.BoardView{Columns: map[string][]workitem.BoardCard{
		workitem.InProgress: {story("S-0201")},
		workitem.Review:     {story("S-0202"), story("S-0203"), story("S-0204")},
		workitem.Done:       {story("S-0205")},
	}}

	boardRebase(l.repo, &v)

	job := func(id string) string { return id + "-20261203T090000Z" }
	want := map[string]*workitem.CardCloseOut{
		"S-0201": {Job: job("S-0201"), Tier: "unit"},
		"S-0202": {Job: job("S-0202")},
	}
	for st, cards := range v.Columns {
		for _, c := range cards {
			w := want[c.ID]
			switch {
			case w == nil && c.CloseOut != nil:
				t.Errorf("%s in %s has closeout %+v, want none", c.ID, st, *c.CloseOut)
			case w != nil && (c.CloseOut == nil || *c.CloseOut != *w):
				t.Errorf("%s in %s has closeout %+v, want %+v", c.ID, st, c.CloseOut, *w)
			}
			if c.ID == "S-0204" && (c.Rebase == nil || c.Rebase.Step != workitem.RebaseClosingOut) {
				t.Errorf("S-0204 in %s has rebase %+v, want closing out", st, c.Rebase)
			}
		}
	}
}

// checks writes run as story's checks state in the lab's project.
func (l *rebaseLab) checks(story string, run checksstate.Run) {
	l.t.Helper()
	run.Story = story
	data, err := json.Marshal(run)
	if err != nil {
		l.t.Fatal(err)
	}
	if err := os.MkdirAll(checksstate.Dir(l.repo.Root), 0o700); err != nil {
		l.t.Fatal(err)
	}
	if err := os.WriteFile(checksstate.StatePath(l.repo.Root, story), data, 0o600); err != nil {
		l.t.Fatal(err)
	}
}

// deploy holds the project's kluster lock for a job of kind of story's
// namespace, started at the lab's start, whose record lists steps.
func (l *rebaseLab) deploy(kind, story string, steps ...kluster.Step) {
	l.t.Helper()
	ns, err := kluster.StoryNamespace(story)
	if err != nil {
		l.t.Fatal(err)
	}
	data, err := json.Marshal(kluster.Record{Story: story, Namespace: ns, StartedAt: l.started, Outcome: kluster.OutcomeRunning, Steps: steps})
	if err != nil {
		l.t.Fatal(err)
	}
	path := kluster.RecordPath(l.repo.Root, ns)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		l.t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		l.t.Fatal(err)
	}
	holdKlusterLock(l.t, l.repo.Root, kluster.Job{Kind: kind, Story: story, Namespace: ns, StartedAt: l.started, PID: os.Getpid()})
}

// endedPID is the PID of a process that has ended and been reaped.
func endedPID(t *testing.T) int {
	t.Helper()
	cmd := exec.Command("true")
	if err := cmd.Run(); err != nil {
		t.Skip("cannot run true: ", err)
	}
	return cmd.ProcessState.Pid()
}

// ADR-0357 §1: board.get gives each story card in progress or in review its
// namespace's running deploy, with the step its record says runs and the
// job's start, and its live checks run, with the check that runs and the
// run's start, both when both run. A checks state that says running for a
// process that died, a story with neither, and a story in another state
// carry neither; nor does any card while a teardown runs, and a deploy
// before its first step has no step.
func TestBoardRebaseGivesACardItsRunningDeployAndChecksRun(t *testing.T) {
	alive, dead := os.Getpid(), endedPID(t)
	started := "2026-12-03T09:00:00Z"
	step := func(name, outcome string) kluster.Step { return kluster.Step{Name: name, Outcome: outcome} }
	story := func(id string) workitem.BoardCard { return workitem.BoardCard{ID: id, Type: workitem.Story} }
	for _, tc := range []struct {
		name   string
		set    func(l *rebaseLab)
		deploy map[string]*workitem.CardJob
		checks map[string]*workitem.CardJob
	}{
		{
			name: "a deploy building and checks runs",
			set: func(l *rebaseLab) {
				l.deploy(kluster.KindDeploy, "S-0301", step("build-api", kluster.OutcomePassed), step("build-web", kluster.OutcomeRunning), step(kluster.StepLoad, kluster.OutcomePending))
				l.checks("S-0301", checksstate.Run{Running: true, Owner: alive, PID: alive, Current: "lint", Started: started})
				l.checks("S-0302", checksstate.Run{Running: true, Owner: alive, Started: started})
				l.checks("S-0303", checksstate.Run{Running: true, Owner: dead, PID: dead, Current: "unit", Started: started})
				l.checks("S-0305", checksstate.Run{Owner: alive, Outcome: "passed", Started: started})
				l.checks("S-0306", checksstate.Run{Running: true, Owner: alive, PID: alive, Current: "lint", Started: started})
			},
			deploy: map[string]*workitem.CardJob{"S-0301": {Step: "build-web", Started: started}},
			checks: map[string]*workitem.CardJob{"S-0301": {Step: "lint", Started: started}, "S-0302": {Started: started}},
		},
		{
			name: "a deploy before its first step",
			set: func(l *rebaseLab) {
				l.deploy(kluster.KindDeploy, "S-0302", step(kluster.StepBuild, kluster.OutcomePending), step(kluster.StepDeploy, kluster.OutcomePending))
			},
			deploy: map[string]*workitem.CardJob{"S-0302": {Started: started}},
		},
		{
			name: "a teardown",
			set: func(l *rebaseLab) {
				l.deploy(kluster.KindTeardown, "S-0301", step(kluster.StepTeardown, kluster.OutcomeRunning))
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := newRebaseLab(t)
			tc.set(l)
			v := workitem.BoardView{Columns: map[string][]workitem.BoardCard{
				workitem.InProgress: {story("S-0301"), story("S-0302"), {ID: "T-0301", Type: workitem.Task}},
				workitem.Review:     {story("S-0303"), story("S-0304"), story("S-0305")},
				workitem.Done:       {story("S-0306")},
			}}

			boardRebase(l.repo, &v)

			for st, cards := range v.Columns {
				for _, c := range cards {
					for field, pair := range map[string][2]*workitem.CardJob{"deploy": {c.Deploy, tc.deploy[c.ID]}, "checks": {c.Checks, tc.checks[c.ID]}} {
						got, want := pair[0], pair[1]
						switch {
						case want == nil && got != nil:
							t.Errorf("%s in %s has %s %+v, want none", c.ID, st, field, *got)
						case want != nil && (got == nil || *got != *want):
							t.Errorf("%s in %s has %s %+v, want %+v", c.ID, st, field, got, *want)
						}
					}
				}
			}
		})
	}
}
