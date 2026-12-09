package serve

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/checksstate"
	"github.com/bytepunx/system-flow/flai/internal/filelock"
	"github.com/bytepunx/system-flow/flai/internal/kluster"
)

// noteLine is a notification as one line: its method and its params in a fixed
// order, the outcome last when it has one.
func noteLine(n jobNote) string {
	keys := []string{"kind", "story", "namespace", "step"}
	if n.method == ChecksChanged {
		keys = []string{"story", "step"}
	}
	parts := []string{n.method}
	for _, k := range keys {
		parts = append(parts, k+"="+n.params[k])
	}
	if o, ok := n.params["outcome"]; ok {
		parts = append(parts, "outcome="+o)
	}
	return strings.Join(parts, " ")
}

// tellAcross is what the watch tells across looks, each compared with the
// one before, every notification naming the project p.
func tellAcross(t *testing.T, looks ...jobLook) []string {
	t.Helper()
	var lines []string
	for i := 1; i < len(looks); i++ {
		for _, n := range jobChanges("p", looks[i-1], looks[i]) {
			if n.params["project"] != "p" {
				t.Errorf("%s names the project %q, want p", noteLine(n), n.params["project"])
			}
			lines = append(lines, noteLine(n))
		}
	}
	return lines
}

func sameLines(t *testing.T, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("told:\n  %s\nwant:\n  %s", strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
}

var watchStart = time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)

func deployJob(kind, story, ns string) kluster.Job {
	return kluster.Job{Kind: kind, Story: story, Namespace: ns, StartedAt: watchStart, PID: 42}
}

func klusterAt(j kluster.Job, step string) jobLook {
	return jobLook{kluster: &klusterLook{job: j, step: step}}
}

// ADR-0357 §2: a deploy is told as it starts, as each step its record names
// starts, and once kluster.Running no longer names it, with its record's
// outcome.
func TestTheJobWatchTellsADeploysStartEachStepAndItsEndWithItsOutcome(t *testing.T) {
	t.Parallel()
	j := deployJob(kluster.KindDeploy, "S-0001", "s-0001")
	got := tellAcross(t,
		jobLook{},
		klusterAt(j, ""),
		klusterAt(j, "build-api"),
		klusterAt(j, "build-api"),
		klusterAt(j, "load"),
		klusterAt(j, "deploy"),
		jobLook{ended: kluster.OutcomeFailed},
	)
	sameLines(t, got, []string{
		"kluster kind=deploy story=S-0001 namespace=s-0001 step=started",
		"kluster kind=deploy story=S-0001 namespace=s-0001 step=build-api",
		"kluster kind=deploy story=S-0001 namespace=s-0001 step=load",
		"kluster kind=deploy story=S-0001 namespace=s-0001 step=deploy",
		"kluster kind=deploy story=S-0001 namespace=s-0001 step=ended outcome=failed",
	})
}

// ADR-0357 §2: a job first seen at a step is told as started and at that
// step; one job ending and the next starting between two looks is told as
// the one's end and the other's start; a promotion names no story.
func TestTheJobWatchTellsAJobThatFollowsAnotherAndAPromotion(t *testing.T) {
	t.Parallel()
	deploy := deployJob(kluster.KindDeploy, "S-0001", "s-0001")
	promote := deployJob("promote", "", "flow")
	promote.StartedAt = watchStart.Add(time.Minute)
	next := klusterAt(promote, "build")
	next.ended = kluster.OutcomePassed
	got := tellAcross(t, klusterAt(deploy, "deploy"), next)
	sameLines(t, got, []string{
		"kluster kind=deploy story=S-0001 namespace=s-0001 step=ended outcome=passed",
		"kluster kind=promote story= namespace=flow step=started",
		"kluster kind=promote story= namespace=flow step=build",
	})
}

// ADR-0357 §2: a teardown is told as it starts, at its one step, and at its
// end, with no outcome once a teardown that passed removed its record.
func TestTheJobWatchTellsATeardown(t *testing.T) {
	t.Parallel()
	j := deployJob(kluster.KindTeardown, "S-0002", "s-0002")
	got := tellAcross(t, jobLook{}, klusterAt(j, kluster.StepTeardown), jobLook{})
	sameLines(t, got, []string{
		"kluster kind=teardown story=S-0002 namespace=s-0002 step=started",
		"kluster kind=teardown story=S-0002 namespace=s-0002 step=teardown",
		"kluster kind=teardown story=S-0002 namespace=s-0002 step=ended",
	})
}

// ADR-0357 §1, §2: the step a job runs is the one its own record says runs;
// a deploy's record from before the job is not its own, and a teardown runs
// its one step. The outcome at its end is its record's, interrupted for a
// record or a teardown's step left running, and none once no record of it
// remains.
func TestTheJobWatchReadsAJobsStepAndOutcomeFromItsOwnRecord(t *testing.T) {
	t.Parallel()
	deploy := deployJob(kluster.KindDeploy, "S-0001", "s-0001")
	teardown := deployJob(kluster.KindTeardown, "S-0001", "s-0001")
	own := watchStart.Add(time.Second)
	old := watchStart.Add(-time.Hour)
	step := func(name, outcome string) kluster.Step { return kluster.Step{Name: name, Outcome: outcome} }
	for _, tc := range []struct {
		name          string
		job           kluster.Job
		rec           kluster.Record
		ok            bool
		step, outcome string
	}{
		{"a deploy at its load", deploy, kluster.Record{StartedAt: own, Outcome: kluster.OutcomeRunning, Steps: []kluster.Step{step("build", "passed"), step("load", "running"), step("deploy", "pending")}}, true, "load", kluster.OutcomeInterrupted},
		{"a deploy that passed", deploy, kluster.Record{StartedAt: own, Outcome: kluster.OutcomePassed, Steps: []kluster.Step{step("build", "passed")}}, true, "", kluster.OutcomePassed},
		{"a deploy that failed", deploy, kluster.Record{StartedAt: own, Outcome: kluster.OutcomeFailed}, true, "", kluster.OutcomeFailed},
		{"a deploy before its record", deploy, kluster.Record{StartedAt: old, Outcome: kluster.OutcomeRunning, Steps: []kluster.Step{step("load", "running")}}, true, "", ""},
		{"a deploy with no record", deploy, kluster.Record{}, false, "", ""},
		{"a teardown at its step", teardown, kluster.Record{StartedAt: old, Outcome: kluster.OutcomePassed, Steps: []kluster.Step{step("build", "running"), step("teardown", "running")}}, true, "teardown", kluster.OutcomeInterrupted},
		{"a teardown that failed", teardown, kluster.Record{StartedAt: old, Outcome: kluster.OutcomeFailed, Steps: []kluster.Step{step("teardown", "failed")}}, true, "", kluster.OutcomeFailed},
		{"a teardown that never reached its step", teardown, kluster.Record{StartedAt: old, Outcome: kluster.OutcomePassed, Steps: []kluster.Step{step("deploy", "passed")}}, true, "", ""},
	} {
		if got := runningStep(tc.job, tc.rec, tc.ok); got != tc.step {
			t.Errorf("%s: step %q, want %q", tc.name, got, tc.step)
		}
		if got := endedOutcome(tc.job, tc.rec, tc.ok); got != tc.outcome {
			t.Errorf("%s: outcome %q, want %q", tc.name, got, tc.outcome)
		}
	}
}

func checksLookAt(story string, l checksLook) jobLook {
	return jobLook{checks: map[string]checksLook{story: l}}
}

// ADR-0357 §2: a checks run is told as it starts, as each check starts, and
// once its state no longer says running, with its outcome.
func TestTheJobWatchTellsAChecksRunsStartEachCheckAndItsEndWithItsOutcome(t *testing.T) {
	t.Parallel()
	const at = "2026-12-09T10:00:00Z"
	got := tellAcross(t,
		jobLook{},
		checksLookAt("S-0003", checksLook{live: true, started: at}),
		checksLookAt("S-0003", checksLook{live: true, started: at, current: "unit"}),
		checksLookAt("S-0003", checksLook{live: true, started: at, current: "unit"}),
		checksLookAt("S-0003", checksLook{live: true, started: at, current: "e2e"}),
		checksLookAt("S-0003", checksLook{started: at, outcome: "timed-out"}),
	)
	sameLines(t, got, []string{
		"checks story=S-0003 step=started",
		"checks story=S-0003 step=unit",
		"checks story=S-0003 step=e2e",
		"checks story=S-0003 step=ended outcome=timed-out",
	})
}

// ADR-0357 §2: a run whose process died with its state still running ends
// with no outcome; a run that started and ended between two looks is told
// as its start and its end; a new run in place of a live one ends the one
// with no outcome and starts the other.
func TestTheJobWatchTellsChecksRunsThatDiedRanBetweenLooksOrFollowed(t *testing.T) {
	t.Parallel()
	alive := checksLookOf(checksstate.Run{Running: true, Owner: os.Getpid(), Started: "a", Current: "lint"})
	dead := checksLookOf(checksstate.Run{Running: true, Started: "a", Current: "lint"})
	if !alive.live || dead.live || dead.outcome != "" {
		t.Fatalf("alive %+v, dead %+v", alive, dead)
	}
	sameLines(t, tellAcross(t, checksLookAt("S-0004", alive), checksLookAt("S-0004", dead)), []string{
		"checks story=S-0004 step=ended",
	})
	passed := checksLookOf(checksstate.Run{Started: "b", Outcome: "passed"})
	sameLines(t, tellAcross(t, checksLookAt("S-0004", dead), checksLookAt("S-0004", passed)), []string{
		"checks story=S-0004 step=started",
		"checks story=S-0004 step=ended outcome=passed",
	})
	followed := checksLookOf(checksstate.Run{Running: true, Owner: os.Getpid(), Started: "c"})
	sameLines(t, tellAcross(t, checksLookAt("S-0004", alive), checksLookAt("S-0004", followed)), []string{
		"checks story=S-0004 step=ended",
		"checks story=S-0004 step=started",
	})
	sameLines(t, tellAcross(t, checksLookAt("S-0004", passed), checksLookAt("S-0004", passed)), nil)
}

// watchLab is a project folder the job watch looks at, and what it told.
type watchLab struct {
	t     *testing.T
	root  string
	watch *jobWatch
	mu    sync.Mutex
	lines []string
}

func newWatchLab(t *testing.T) *watchLab {
	lab := &watchLab{t: t, root: t.TempDir()}
	lab.watch = newJobWatch(Entry{Key: "p", Root: lab.root}, &sync.WaitGroup{})
	lab.watch.notify = func(method string, params any) bool {
		lab.mu.Lock()
		defer lab.mu.Unlock()
		lab.lines = append(lab.lines, noteLine(jobNote{method: method, params: params.(map[string]string)}))
		return true
	}
	return lab
}

func (lab *watchLab) write(path string, v any) {
	lab.t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		lab.t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		lab.t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		lab.t.Fatal(err)
	}
}

// told takes what the watch told since the last take.
func (lab *watchLab) told() []string {
	lab.mu.Lock()
	defer lab.mu.Unlock()
	lines := lab.lines
	lab.lines = nil
	return lines
}

// ADR-0357 §2: the watch reads the kluster job that holds the project's lock,
// its record's step, and each story's checks state; its first look tells
// nothing of what already runs, and its later looks tell what changed.
func TestTheJobWatchReadsTheProjectsJobAndChecksAndItsFirstLookTellsNothing(t *testing.T) {
	t.Parallel()
	lab := newWatchLab(t)
	dir := kluster.Dir(lab.root)
	unlock, err := filelock.Lock(filepath.Join(dir, "job.lock"), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	j := deployJob(kluster.KindDeploy, "S-0005", "s-0005")
	lab.write(filepath.Join(dir, "job.json"), j)
	rec := kluster.Record{Story: "S-0005", Namespace: "s-0005", StartedAt: watchStart.Add(time.Second), Outcome: kluster.OutcomeRunning,
		Steps: []kluster.Step{{Name: "build", Outcome: kluster.OutcomeRunning}, {Name: "deploy", Outcome: kluster.OutcomePending}}}
	lab.write(kluster.RecordPath(lab.root, "s-0005"), rec)
	run := checksstate.Run{Story: "S-0005", Running: true, Owner: os.Getpid(), Started: "2026-12-09T10:00:00Z", Current: "lint"}
	lab.write(checksstate.StatePath(lab.root, "S-0005"), run)

	lab.watch.look()
	if got := lab.told(); len(got) != 0 {
		t.Fatalf("the first look told %q", got)
	}
	if l := lab.watch.last; l.kluster == nil || l.kluster.step != "build" || !l.checks["S-0005"].live {
		t.Fatalf("the first look read %+v", l)
	}

	rec.Steps[0].Outcome, rec.Steps[1].Outcome = kluster.OutcomePassed, kluster.OutcomeRunning
	lab.write(kluster.RecordPath(lab.root, "s-0005"), rec)
	run.Current = "unit"
	lab.write(checksstate.StatePath(lab.root, "S-0005"), run)
	lab.watch.look()
	sameLines(t, lab.told(), []string{
		"kluster kind=deploy story=S-0005 namespace=s-0005 step=deploy",
		"checks story=S-0005 step=unit",
	})

	rec.Steps[1].Outcome, rec.Outcome = kluster.OutcomePassed, kluster.OutcomePassed
	lab.write(kluster.RecordPath(lab.root, "s-0005"), rec)
	unlock()
	run.Running, run.Current, run.Outcome = false, "", "failed"
	lab.write(checksstate.StatePath(lab.root, "S-0005"), run)
	lab.watch.look()
	sameLines(t, lab.told(), []string{
		"kluster kind=deploy story=S-0005 namespace=s-0005 step=ended outcome=passed",
		"checks story=S-0005 step=ended outcome=failed",
	})
}

// ADR-0357 Consequences: a checks state whose file kept its modification
// time and size is not read again; a state whose file changed is.
func TestTheJobWatchReadsAChecksStateAgainOnlyOnceItsFileChanged(t *testing.T) {
	t.Parallel()
	lab := newWatchLab(t)
	path := checksstate.StatePath(lab.root, "S-0006")
	run := checksstate.Run{Story: "S-0006", Running: true, Owner: os.Getpid(), Started: "2026-12-09T10:00:00Z", Current: "lint"}
	lab.write(path, run)
	lab.watch.look()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	// the same size and time, but words no read would take for a run that
	// moved on: the watch must keep what it read
	moved := run
	moved.Current = "unit"
	lab.write(path, moved)
	if err := os.Chtimes(path, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	lab.watch.look()
	if got := lab.told(); len(got) != 0 {
		t.Fatalf("the watch read a state whose file did not change, and told %q", got)
	}

	moved.Current = "e2e-long"
	lab.write(path, moved)
	lab.watch.look()
	sameLines(t, lab.told(), []string{"checks story=S-0006 step=e2e-long"})
}

// ADR-0357 §2: with no dashboard to tell, the watch neither looks nor
// starts.
func TestTheJobWatchWithNoDashboardDoesNothing(t *testing.T) {
	t.Parallel()
	lab := newWatchLab(t)
	lab.watch.notify = nil
	lab.write(checksstate.StatePath(lab.root, "S-0007"), checksstate.Run{Running: true, Owner: os.Getpid(), Started: "a"})
	lab.watch.look()
	lab.watch.start(t.Context())
	lab.watch.wg.Wait()
	if lab.watch.last != nil {
		t.Fatalf("the watch looked with no dashboard: %+v", lab.watch.last)
	}
}
