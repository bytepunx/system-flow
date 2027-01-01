//go:build !windows

package serve

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/tierrun"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// tierManifest is the lab's manifest with a manual gateway tier, scheduled
// as %s gives it.
const tierManifest = `version: 1
name: t
key: t
layout:
  design: design
  docs: docs
  wip: wip
tests:
  - name: gateway
    command: [scripts/gateway-smoke.sh]
    manual: true
test_schedules:
  gateway: %q
`

// tierScheduleLab is an agentLab whose manual gateway tier is scheduled,
// with a tier scheduler whose clock the test sets, the manual-tests action
// on or off as on says, and a fake flai test that keeps the run's record and
// log as flai test does, passing or failing as fail says.
type tierScheduleLab struct {
	*agentLab
	s     *tierScheduler
	clock time.Time
	on    bool
	fail  bool

	runMu sync.Mutex
	runs  []formulaRun
}

// newTierScheduleLab is a tierScheduleLab whose gateway tier is scheduled
// spec, with manual-tests on.
func newTierScheduleLab(t *testing.T, spec string) *tierScheduleLab {
	t.Helper()
	lab := &tierScheduleLab{agentLab: newAgentLab(t), on: true}
	lab.cfg.Enabled = false
	lab.schedule(spec)
	lab.s = lab.scheduler()
	return lab
}

// scheduler is a tier scheduler on the lab's project, as flai serve makes
// one when it starts.
func (lab *tierScheduleLab) scheduler() *tierScheduler {
	o := lab.o
	o.Now = func() time.Time { return lab.clock }
	o.Host.Enabled = func(action, root string) bool {
		return lab.on && action == hostapi.ActionManualTests && root == lab.root
	}
	s := newTierScheduler(o, Entry{Key: "t", Name: "t", Root: lab.root}, lab.l)
	s.exe = func() (string, error) { return "/opt/flai/bin/flai", nil }
	s.run = func(_ context.Context, dir string, env []string, name string, args ...string) ([]byte, []byte, error) {
		lab.runMu.Lock()
		lab.runs = append(lab.runs, formulaRun{dir: dir, env: env, name: name, args: args})
		lab.runMu.Unlock()
		lab.kept(lab.clock, !lab.fail)
		if lab.fail {
			return nil, nil, errors.New("exit status 1")
		}
		return nil, nil, nil
	}
	return s
}

// schedule writes the lab's manifest with the gateway tier scheduled spec.
func (lab *tierScheduleLab) schedule(spec string) {
	lab.t.Helper()
	if err := os.WriteFile(filepath.Join(lab.root, manifest.File), fmt.Appendf(nil, tierManifest, spec), 0o644); err != nil {
		lab.t.Fatal(err)
	}
}

// kept keeps a run of the gateway tier that started at, passed or failed, as
// flai test gateway does: its log as last.log, and its record as last.json.
func (lab *tierScheduleLab) kept(at time.Time, passed bool) {
	lab.t.Helper()
	tier := verify.TierResult{Name: "gateway", Command: []string{"scripts/gateway-smoke.sh"}, State: verify.Passed, Log: tierrun.RelDir("gateway") + "/last.log"}
	if !passed {
		tier.State = verify.Failed
		tier.Findings = []verify.Finding{
			{Name: "TestGatewayOpenRouter", Message: "402 Payment Required: the key has no credit\nmore detail"},
			{Name: "TestGatewayLiteLLM", Message: "402 Payment Required"},
			{Name: "third", Message: "third finding"},
			{Name: "fourth", Message: "fourth finding"},
		}
	}
	if err := os.MkdirAll(tierrun.Dir(lab.root, "gateway"), 0o755); err != nil {
		lab.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tierrun.Dir(lab.root, "gateway"), "last.log"), []byte("the whole output\n"), 0o644); err != nil {
		lab.t.Fatal(err)
	}
	rec := tierrun.Record{Result: verify.Result{Passed: passed, Tiers: []verify.TierResult{tier}}, StartedAt: at, EndedAt: at.Add(time.Minute)}
	if err := tierrun.Write(lab.root, "gateway", rec); err != nil {
		lab.t.Fatal(err)
	}
}

// lookAt has s look at t and waits for the runs it started to end.
func (lab *tierScheduleLab) lookAt(s *tierScheduler, t time.Time) {
	lab.clock = t
	s.look(context.Background())
	s.wait()
}

// ran is how many runs the fake flai test made.
func (lab *tierScheduleLab) ran() int {
	lab.runMu.Lock()
	defer lab.runMu.Unlock()
	return len(lab.runs)
}

// tierEntries are the journal's entries under manual-tests.
func (lab *tierScheduleLab) tierEntries() []hostapi.Entry {
	var out []hostapi.Entry
	for _, e := range lab.entries() {
		if e.Action == hostapi.ActionManualTests {
			out = append(out, e)
		}
	}
	return out
}

// tierThreads are the threads on the lab's system-flow.yaml.
func (lab *tierScheduleLab) tierThreads() []*threads.Thread {
	lab.t.Helper()
	repo, err := workitem.Open(lab.root)
	if err != nil {
		lab.t.Fatal(err)
	}
	all, err := threads.For(repo, manifest.File)
	if err != nil {
		lab.t.Fatal(err)
	}
	return all
}

// tierActOn answers the action of method that entry e carries, failing t
// when it carries none.
func tierActOn(t *testing.T, e threads.Entry, method string) actions.Action {
	t.Helper()
	for _, a := range e.Actions {
		if a.Method == method {
			return a
		}
	}
	t.Fatalf("the entry carries no %s action, only %+v:\n%s", method, e.Actions, e.Text)
	return actions.Action{}
}

// ADR-0391 § 3, § 5: a manual tier runs when its schedule comes round with
// manual-tests on, and not with it off, as flai test <tier> --json in the
// main checkout through this flai and in flai serve's environment, and its
// run is journalled under manual-tests; once its record is kept it does not
// run again before its next time.
func TestAManualTierRunsWhenItsScheduleComesRound(t *testing.T) {
	lab := newTierScheduleLab(t, "0 6 * * *")
	lab.lookAt(lab.s, time.Date(2026, 12, 1, 5, 0, 0, 0, time.UTC))
	if lab.ran() != 0 {
		t.Fatalf("ran %d times before its schedule came round", lab.ran())
	}
	lab.on = false
	lab.lookAt(lab.s, time.Date(2026, 12, 1, 7, 0, 0, 0, time.UTC))
	if lab.ran() != 0 {
		t.Fatalf("ran %d times with manual-tests off", lab.ran())
	}
	lab.on = true
	lab.lookAt(lab.s, time.Date(2026, 12, 1, 7, 0, 0, 0, time.UTC))
	if lab.ran() != 1 {
		t.Fatalf("ran %d times when its schedule came round, want once", lab.ran())
	}
	run := lab.runs[0]
	if run.dir != lab.root || run.name != "/opt/flai/bin/flai" || strings.Join(run.args, " ") != "test gateway --json" {
		t.Errorf("ran %s %v in %s, want this flai's test gateway --json in the main checkout", run.name, run.args, run.dir)
	}
	if !slices.Contains(run.env, "FLAI_AGENT="+queueAgent) {
		t.Errorf("the run is not in flai serve's environment: %v", run.env)
	}
	entries := lab.tierEntries()
	if len(entries) != 2 || entries[0].Outcome != "started" || entries[1].Outcome != "done" || entries[1].Verdict != "passed" ||
		entries[0].Method != tierMethod || entries[1].By != readyEmptyAuthor || !strings.Contains(entries[1].Detail, ".flai-cache/tests/gateway/last.log") {
		t.Errorf("journal %+v, want the run's start and its passing end under manual-tests, naming its log", entries)
	}
	lab.lookAt(lab.s, time.Date(2026, 12, 1, 23, 59, 0, 0, time.UTC))
	if lab.ran() != 1 {
		t.Errorf("ran %d times before its next time, want once", lab.ran())
	}
	lab.lookAt(lab.s, time.Date(2026, 12, 2, 6, 0, 0, 0, time.UTC))
	if lab.ran() != 2 {
		t.Errorf("ran %d times once its next time came, want twice", lab.ran())
	}
}

// ADR-0391 § 3: a tier whose last run started before a scheduled time that
// has passed, as while flai serve was down, runs at the first look, once
// however many times were missed.
func TestAMissedTimeOfAManualTierIsMadeUpOnce(t *testing.T) {
	lab := newTierScheduleLab(t, "daily")
	lab.kept(time.Date(2026, 11, 27, 0, 0, 30, 0, time.UTC), true)
	lab.lookAt(lab.s, time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)) // four midnights missed
	if lab.ran() != 1 {
		t.Fatalf("ran %d times for the times missed, want once", lab.ran())
	}
	rec, ok, err := tierrun.Last(lab.root, "gateway")
	if err != nil || !ok || !rec.StartedAt.Equal(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)) {
		t.Fatalf("the record read back is %+v %v %v, want the run made up", rec, ok, err)
	}
	lab.lookAt(lab.s, time.Date(2026, 12, 1, 12, 1, 0, 0, time.UTC))
	lab.lookAt(lab.scheduler(), time.Date(2026, 12, 1, 13, 0, 0, 0, time.UTC)) // and after a restart
	if lab.ran() != 1 {
		t.Errorf("ran %d times, want the missed times made up once", lab.ran())
	}
}

// ADR-0391 § 2, § 3: no scheduled run starts while a run of the tier holds
// its lock, whoever started it; one starts once it is let go.
func TestNoScheduledRunWhileOneOfTheTierIsUnderway(t *testing.T) {
	lab := newTierScheduleLab(t, "daily")
	lab.kept(time.Date(2026, 11, 30, 0, 0, 30, 0, time.UTC), true)
	release, err := tierrun.Lock(lab.root, "gateway")
	if err != nil {
		t.Fatal(err)
	}
	lab.lookAt(lab.s, time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	if lab.ran() != 0 {
		t.Errorf("ran %d times while a run held the tier's lock", lab.ran())
	}
	release()
	lab.lookAt(lab.s, time.Date(2026, 12, 1, 12, 1, 0, 0, time.UTC))
	if lab.ran() != 1 {
		t.Errorf("ran %d times once the lock was let go, want once", lab.ran())
	}
}

// ADR-0391 § 4: a failed scheduled run opens one thread to the operator on
// system-flow.yaml naming the tier, its first findings, and its log; a second
// failure, after a restart, adds none; and a run that passes, here one from
// a shell, resolves it at the next look. ADR-0402 § 2, § 3: the thread carries
// Run the tier for its tier, followed through run.status, and its words name
// the button, not a command to type.
func TestAFailedScheduledRunOpensOneThreadUntilARunPasses(t *testing.T) {
	lab := newTierScheduleLab(t, "daily")
	lab.kept(time.Date(2026, 11, 30, 0, 0, 30, 0, time.UTC), true)
	lab.fail = true
	lab.lookAt(lab.s, time.Date(2026, 12, 1, 0, 5, 0, 0, time.UTC))
	ths := lab.tierThreads()
	if len(ths) != 1 {
		t.Fatalf("%d threads on system-flow.yaml after a failed run, want 1", len(ths))
	}
	th := ths[0]
	opening := th.Entries()[0]
	text := opening.Text
	if th.Title != tierThreadTitle("gateway") || th.Opener() != readyEmptyAuthor || !th.OpenedForOperatorAlone() || !th.Open() {
		t.Errorf("the thread is %q by %q, for the operator alone %v, open %v", th.Title, th.Opener(), th.OpenedForOperatorAlone(), th.Open())
	}
	for _, want := range []string{"`gateway`", "TestGatewayOpenRouter: 402 Payment Required: the key has no credit", "TestGatewayLiteLLM", "third finding", "And 1 more.", ".flai-cache/tests/gateway/last.log", "**Run the tier**", "Ops › Tests"} {
		if !strings.Contains(text, want) {
			t.Errorf("the thread does not say %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "flai test") || strings.Contains(text, "in a shell") {
		t.Errorf("the thread names a command for the operator to type:\n%s", text)
	}
	act := tierActOn(t, opening, "test.run")
	if act.Params["tier"] != "gateway" || len(act.Params) != 1 || act.Label != "Run the tier" || act.Follow.Kind != actions.FollowRun {
		t.Errorf("the thread's test.run is %+v, want Run the tier for gateway, followed through run.status", act)
	}
	if strings.Contains(text, "fourth finding") || strings.Contains(text, "more detail") {
		t.Errorf("the thread quotes more than the first findings' first lines:\n%s", text)
	}
	if e := lab.tierEntries(); len(e) != 2 || e[1].Outcome != "failed" || e[1].Verdict != "failed" {
		t.Errorf("journal %+v, want the run's start and its failing end", e)
	}

	restarted := lab.scheduler()
	lab.lookAt(restarted, time.Date(2026, 12, 2, 0, 5, 0, 0, time.UTC))
	if lab.ran() != 2 {
		t.Fatalf("ran %d times, want the next day's run too", lab.ran())
	}
	if ths := lab.tierThreads(); len(ths) != 1 || !ths[0].Open() {
		t.Fatalf("%d threads after a second failure, want the one still open", len(ths))
	}

	lab.kept(time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC), true) // flai test gateway in a shell
	lab.lookAt(restarted, time.Date(2026, 12, 2, 9, 5, 0, 0, time.UTC))
	ths = lab.tierThreads()
	if len(ths) != 1 || ths[0].Open() {
		t.Fatalf("the thread is not resolved once a run passed: %d threads, open %v", len(ths), len(ths) == 1 && ths[0].Open())
	}
	if lab.ran() != 2 {
		t.Errorf("ran %d times, want no run for the pass from a shell", lab.ran())
	}
}

// ADR-0391 § 1, § 3: a test_schedules entry that is wrong is warned of once
// and runs nothing.
func TestAWrongTestScheduleIsWarnedOfOnceAndRunsNothing(t *testing.T) {
	lab := newTierScheduleLab(t, "not a schedule")
	lab.lookAt(lab.s, time.Date(2026, 12, 1, 5, 0, 0, 0, time.UTC))
	lab.lookAt(lab.s, time.Date(2026, 12, 2, 5, 0, 0, 0, time.UTC))
	if lab.ran() != 0 {
		t.Errorf("ran %d times on a schedule that does not parse", lab.ran())
	}
	if n := strings.Count(lab.logText(), `level=WARN msg="manual tier schedules not valid`); n != 1 {
		t.Errorf("warned %d times of the wrong entry, want once:\n%s", n, lab.logText())
	}
}
