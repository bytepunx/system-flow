package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/atomicfile"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/kluster"
)

// klusterWaitForTests is the kluster tools' wait in these tests.
var klusterWaitForTests = kluster.Wait{Take: 3 * time.Second, Answer: 3 * time.Second, Poll: 5 * time.Millisecond}

// klusterFixture is setup for the agent of the fixture's story, S-0001, with
// the kluster tools' waits shortened and the options changed by with when it
// is not nil.
func klusterFixture(t *testing.T, with func(*Options)) *fixture {
	t.Helper()
	return setupWith(t, func(o *Options) {
		o.Story, o.KlusterWait = "S-0001", klusterWaitForTests
		if with != nil {
			with(o)
		}
	})
}

// standIn runs a stand-in for flai serve until its test ends: it looks for a
// request with take every 2ms, sends the one it took on the channel, and
// hands it to serve. The channel is closed when no request came within five
// seconds or before t ended, and when take failed, which t reports. t does
// not end before the stand-in has: its cleanup stops the wait for a request
// nobody made, and waits for serve to return, so that serve's writes and
// errors never outlive t (I-0541).
func standIn[R any](t *testing.T, take func() (R, bool, error), serve func(R)) <-chan R {
	t.Helper()
	got, stop, ended := make(chan R, 1), make(chan struct{}), make(chan struct{})
	go func() {
		defer close(ended)
		deadline := time.After(5 * time.Second)
		for {
			req, ok, err := take()
			if err != nil {
				t.Errorf("take the request: %v", err)
				close(got)
				return
			}
			if ok {
				got <- req
				serve(req)
				return
			}
			select {
			case <-stop:
				close(got)
				return
			case <-deadline:
				close(got)
				return
			case <-time.After(2 * time.Millisecond):
			}
		}
	}()
	t.Cleanup(func() {
		close(stop)
		<-ended
	})
	return got
}

// takeKluster stands in for flai serve: it takes story's request of kind in
// the project at root, writes jobs[0] as the story's job state, answers with
// what answer makes of the request, and writes each later job state 30ms
// after the one before. The request arrives on the channel, which is closed
// when none came within five seconds. It ends before t does, as standIn says.
func takeKluster(t *testing.T, root, story, kind string, answer func(kluster.Request) kluster.Answer, jobs ...kluster.AskedJob) <-chan kluster.Request {
	t.Helper()
	r := kluster.HostRequests(root)
	return standIn(t, func() (kluster.Request, bool, error) { return r.Take(story, kind) }, func(req kluster.Request) {
		if len(jobs) > 0 {
			if err := r.WriteAskedJob(jobs[0]); err != nil {
				t.Errorf("the job state: %v", err)
			}
		}
		if err := r.WriteAnswer(answer(req)); err != nil {
			t.Errorf("the answer: %v", err)
		}
		for _, j := range jobs[min(1, len(jobs)):] {
			time.Sleep(30 * time.Millisecond)
			if err := r.WriteAskedJob(j); err != nil {
				t.Errorf("the job state: %v", err)
			}
		}
	})
}

// klusterQueuedAt is when the jobs of these tests were queued.
var klusterQueuedAt = time.Date(2026, 11, 13, 7, 33, 53, 0, time.UTC)

// askedKlusterJob is S-0001's job of kind, running once started, and ended with
// outcome once outcome is not empty.
func askedKlusterJob(kind string, started bool, outcome string) kluster.AskedJob {
	j := kluster.AskedJob{ID: kluster.JobID("S-0001", kind, klusterQueuedAt), Kind: kind, Story: "S-0001", By: "claude", QueuedAt: klusterQueuedAt}
	if started {
		j.StartedAt = klusterQueuedAt.Add(time.Second)
	}
	if outcome != "" {
		j.EndedAt, j.Outcome, j.Commit = klusterQueuedAt.Add(time.Minute), outcome, "0123456789abcdef0123456789abcdef01234567"
	}
	return j
}

// standInCase is one of the helpers that stand in for flai serve: start starts
// it on root and answers whether its request came, ask writes the request it
// waits for, and wrote says what it has not written, "" once it wrote its
// answer and, for takeKluster, its last job state.
type standInCase struct {
	name  string
	start func(t *testing.T, root string) (requested func() bool)
	ask   func(root string) error
	wrote func(root string) string
}

// standInCases are the two helpers of this package that stand in for flai
// serve.
func standInCases() []standInCase {
	running, ended := askedKlusterJob(kluster.KindDeploy, true, ""), askedKlusterJob(kluster.KindDeploy, true, kluster.OutcomeFailed)
	return []standInCase{
		{
			name: "takeKluster",
			start: func(t *testing.T, root string) func() bool {
				got := takeKluster(t, root, "S-0001", kluster.KindDeploy, func(r kluster.Request) kluster.Answer {
					return kluster.Answer{Job: running.ID, Kind: r.Kind, Story: r.Story, Started: true}
				}, running, running, ended)
				return func() bool { _, ok := <-got; return ok }
			},
			ask: func(root string) error {
				return kluster.HostRequests(root).WriteNew(kluster.Request{Story: "S-0001", Kind: kluster.KindDeploy, By: "claude", At: klusterQueuedAt})
			},
			wrote: func(root string) string {
				if _, err := os.Stat(kluster.RequestFile(root, "S-0001", kluster.KindDeploy, kluster.AnswerSuffix)); err != nil {
					return fmt.Sprintf("no answer: %v", err)
				}
				if j, ok, err := kluster.ReadAskedJob(root, "S-0001"); err != nil || !ok || !j.Ended() {
					return fmt.Sprintf("the last job state is not the ended one: %+v %v %v", j, ok, err)
				}
				return ""
			},
		},
		{
			name: "takeCloseOut",
			start: func(t *testing.T, root string) func() bool {
				got := takeCloseOut(t, root, "S-0001", func(r closeout.Request) closeout.Answer {
					// long enough that a test that does not wait ends first
					time.Sleep(30 * time.Millisecond)
					return closeout.Answer{Job: r.Story + "-20261031T090000Z", Story: r.Story, Started: true}
				})
				return func() bool { _, ok := <-got; return ok }
			},
			ask: func(root string) error {
				data, err := json.Marshal(closeout.Request{Story: "S-0001", At: klusterQueuedAt})
				if err != nil {
					return err
				}
				if err := os.MkdirAll(closeout.Dir(root), 0o755); err != nil {
					return err
				}
				return atomicfile.WriteFile(closeout.File(closeout.Dir(root), "S-0001", closeout.RequestSuffix), data, 0o644)
			},
			wrote: func(root string) string {
				if _, err := os.Stat(closeout.File(closeout.Dir(root), "S-0001", closeout.AnswerSuffix)); err != nil {
					return fmt.Sprintf("no answer: %v", err)
				}
				return ""
			},
		},
	}
}

// I-0541: a helper that stands in for flai serve ends before the test that
// started it, having written its answer and every job state, though the test
// returns as soon as its request is taken. One left running reported its
// errors on a test that had ended, which panics the test binary.
func TestFlaiServeStandInsEndBeforeTheirTest(t *testing.T) {
	t.Parallel()
	for _, c := range standInCases() {
		root := t.TempDir() // outlives the subtest, so what the helper wrote can be read
		t.Run(c.name, func(t *testing.T) {
			requested := c.start(t, root)
			if err := c.ask(root); err != nil {
				t.Fatal(err)
			}
			if !requested() {
				t.Fatal("the request was not taken")
			}
		})
		if missing := c.wrote(root); missing != "" {
			t.Errorf("%s was still running when its test ended: %s", c.name, missing)
		}
	}
}

// I-0541: a helper whose request never comes stops waiting for it when its
// test ends, not five seconds after it started, and closes its channel.
func TestFlaiServeStandInsStopWaitingWhenTheirTestEnds(t *testing.T) {
	t.Parallel()
	for _, c := range standInCases() {
		var requested func() bool
		began := time.Now()
		t.Run(c.name, func(t *testing.T) { requested = c.start(t, t.TempDir()) })
		if requested() {
			t.Errorf("%s took a request nobody made", c.name)
		}
		if took := time.Since(began); took > 3*time.Second {
			t.Errorf("%s stopped waiting %s after its test ended, not with it", c.name, took)
		}
	}
}

// S-0660 criterion 1, ADR-0292 §1, §5: the tools are listed, saying what
// they answer and what to wait for; they ask flai serve as the session's
// agent for its own story, by default or named in any padding, and answer
// the job's id and the jobs ahead, or the job of the story found running.
func TestKlusterToolsAskFlaiServeForTheOwnStory(t *testing.T) {
	t.Parallel()
	f := klusterFixture(t, nil)
	res, err := f.cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	listed := 0
	for _, tool := range res.Tools {
		if tool.Name != "kluster_deploy" && tool.Name != "kluster_teardown" {
			continue
		}
		listed++
		for _, want := range []string{"Ask flai serve to", "as a job (ADR-0292)", "for its own story alone", "It answers at once", "ahead, the jobs of the queue before it",
			"wait_seconds, 0 to 45", "more than 45 is refused", "hold wait_for_events for the kluster event", "the failed step, its exit code, and the log",
			"for another story", "while the kluster host action is off", "with no kluster.deploy set", "over kluster.agent_namespaces", "uncommitted changes", "When flai serve is not running"} {
			if !strings.Contains(tool.Description, want) {
				t.Errorf("%s's description does not say %q: %s", tool.Name, want, tool.Description)
			}
		}
	}
	if listed != 2 {
		t.Fatalf("the tools kluster_deploy and kluster_teardown are not both listed: %d", listed)
	}

	root := projectRoot(f.repo)
	deploy := askedKlusterJob(kluster.KindDeploy, false, "")
	got := takeKluster(t, root, f.story.ID, kluster.KindDeploy, func(r kluster.Request) kluster.Answer {
		return kluster.Answer{Job: deploy.ID, Kind: r.Kind, Story: r.Story, Ahead: 2, Started: true, Log: "logs/s-0001"}
	}, deploy)
	out, failed := f.call(t, "kluster_deploy", map[string]any{})
	if failed != "" {
		t.Fatal(failed)
	}
	ans, _ := out["answer"].(map[string]any)
	if ans["job"] != deploy.ID || ans["kind"] != kluster.KindDeploy || ans["story"] != f.story.ID || ans["ahead"] != float64(2) || ans["started"] != true || ans["log"] != "logs/s-0001" || out["job"] != nil || out["ended"] != nil {
		t.Errorf("the job queued: %v", out)
	}
	if req := <-got; req.Story != f.story.ID || req.Kind != kluster.KindDeploy || req.By != "claude" {
		t.Errorf("the request flai serve read: %+v", req)
	}

	teardown := askedKlusterJob(kluster.KindTeardown, true, "")
	takeKluster(t, root, f.story.ID, kluster.KindTeardown, func(r kluster.Request) kluster.Answer {
		return kluster.Answer{Job: teardown.ID, Kind: r.Kind, Story: r.Story}
	}, teardown)
	out, failed = f.call(t, "kluster_teardown", map[string]any{"story": "s-1"})
	if failed != "" {
		t.Fatal(failed)
	}
	if ans, _ := out["answer"].(map[string]any); ans["job"] != teardown.ID || ans["started"] != false {
		t.Errorf("the job found running: %v", out)
	}
}

// S-0660 criterion 3, ADR-0292 §1: another story than the session's own,
// FLAI_STORY or the story in an agent name of the form agent-S-nnnn, is
// refused before any request is written, as is a wait over 45 seconds; a
// session with no story of its own names one.
func TestKlusterToolsRefuseAnotherStory(t *testing.T) {
	t.Parallel()
	f := klusterFixture(t, nil)
	for _, c := range []struct {
		tool string
		args map[string]any
		want string
	}{
		{"kluster_deploy", map[string]any{"story": "S-0002"}, "this session works S-0001"},
		{"kluster_teardown", map[string]any{"story": "S-2"}, "nothing was asked for S-0002"},
		{"kluster_deploy", map[string]any{"wait_seconds": 46}, "wait_seconds 46 is not 0 to 45"},
		{"kluster_teardown", map[string]any{"wait_seconds": -1}, "wait_seconds -1 is not 0 to 45"},
	} {
		if _, failed := f.call(t, c.tool, c.args); !strings.Contains(failed, c.want) {
			t.Errorf("%s %v: %q, want %q", c.tool, c.args, failed, c.want)
		}
	}
	if _, err := os.Stat(kluster.RequestsDir(projectRoot(f.repo))); !os.IsNotExist(err) {
		t.Errorf("a refusal wrote a request: %v", err)
	}

	named := klusterFixture(t, func(o *Options) { o.Story, o.Agent = "", "agent-S-0001" })
	if _, failed := named.call(t, "kluster_deploy", map[string]any{"story": "S-0002"}); !strings.Contains(failed, "this session works S-0001") {
		t.Errorf("the story in the agent's name: %q", failed)
	}
	none := klusterFixture(t, func(o *Options) { o.Story = "" })
	if _, failed := none.call(t, "kluster_deploy", map[string]any{}); !strings.Contains(failed, "name the story whose kluster deploy to ask for") {
		t.Errorf("no story at all: %q", failed)
	}
}

// ADR-0292 §1: a refusal from flai serve is an error with its reason; a
// request no flai serve takes is withdrawn, and the call says so.
func TestKlusterToolsRefusedOrNotTaken(t *testing.T) {
	t.Parallel()
	f := klusterFixture(t, nil)
	reason := "S-0001 has uncommitted changes in its worktree: a.go; commit first"
	takeKluster(t, projectRoot(f.repo), f.story.ID, kluster.KindDeploy, func(r kluster.Request) kluster.Answer {
		return kluster.Answer{Kind: r.Kind, Story: r.Story, Reason: reason}
	})
	if _, failed := f.call(t, "kluster_deploy", map[string]any{}); failed != reason {
		t.Errorf("the refusal: %q", failed)
	}

	idle := klusterFixture(t, func(o *Options) {
		o.KlusterWait = kluster.Wait{Take: 50 * time.Millisecond, Poll: 5 * time.Millisecond}
	})
	if _, failed := idle.call(t, "kluster_teardown", map[string]any{}); !strings.Contains(failed, "flai serve is not running") {
		t.Errorf("no flai serve: %q", failed)
	}
	if _, err := os.Stat(kluster.RequestFile(projectRoot(idle.repo), idle.story.ID, kluster.KindTeardown, kluster.RequestSuffix)); !os.IsNotExist(err) {
		t.Errorf("the request was not withdrawn: %v", err)
	}
}

// ADR-0335 §4: a request flai serve holds until it has restarted on a newer
// flai is answered, held with its reason, not an error, by each kluster
// tool, and nothing is waited for even with wait_seconds; the descriptions
// say so.
func TestKlusterToolsAnswerAHeldRequest(t *testing.T) {
	t.Parallel()
	f := klusterFixture(t, nil)
	res, err := f.cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range res.Tools {
		if strings.HasPrefix(tool.Name, "kluster_") && !strings.Contains(tool.Description, "held true with a reason") {
			t.Errorf("%s's description does not say a request may be held: %s", tool.Name, tool.Description)
		}
	}
	why := "flai serve upgrades to flai 1.116.0 once the jobs it runs end, at most 45 minutes from now, so it holds S-0001's kluster deploy and queues it once it has restarted on it"
	for _, c := range []struct{ tool, kind string }{{"kluster_deploy", kluster.KindDeploy}, {"kluster_checks", kluster.KindChecks}, {"kluster_teardown", kluster.KindTeardown}} {
		takeKluster(t, projectRoot(f.repo), f.story.ID, c.kind, func(r kluster.Request) kluster.Answer {
			return kluster.Answer{Kind: r.Kind, Story: r.Story, Held: true, Reason: why}
		})
		out, failed := f.call(t, c.tool, map[string]any{"wait_seconds": 5})
		if failed != "" {
			t.Fatalf("%s: a held request failed: %s", c.tool, failed)
		}
		ans, _ := out["answer"].(map[string]any)
		if ans["held"] != true || ans["reason"] != why || ans["story"] != f.story.ID || ans["kind"] != c.kind || ans["job"] != nil || ans["started"] != false || out["job"] != nil || out["ended"] != nil {
			t.Errorf("%s: the held answer: %v", c.tool, out)
		}
	}
}

// S-0660 criterion 2, ADR-0292 §5: with wait_seconds the tool waits for the
// job's end and answers its state, outcome, commit, step, exit code, and log,
// with ended true; a job that outlasts the wait is answered running, with
// ended false.
func TestKlusterToolsWaitForTheEnd(t *testing.T) {
	t.Parallel()
	f := klusterFixture(t, nil)
	root := projectRoot(f.repo)
	running := askedKlusterJob(kluster.KindDeploy, true, "")
	failedJob := askedKlusterJob(kluster.KindDeploy, true, kluster.OutcomeFailed)
	code := 4
	failedJob.FailedStep, failedJob.ExitCode, failedJob.Log = "deploy", &code, "logs/s-0001/deploy.log"
	failedJob.Steps = []kluster.Step{{Name: "deploy", Outcome: kluster.OutcomeFailed, ExitCode: 4, Log: "logs/s-0001/deploy.log"}}
	answer := func(r kluster.Request) kluster.Answer {
		return kluster.Answer{Job: running.ID, Kind: r.Kind, Story: r.Story, Started: true}
	}
	takeKluster(t, root, f.story.ID, kluster.KindDeploy, answer, running, failedJob)
	out, failed := f.call(t, "kluster_deploy", map[string]any{"wait_seconds": 5})
	if failed != "" {
		t.Fatal(failed)
	}
	job, _ := out["job"].(map[string]any)
	steps, _ := job["steps"].([]any)
	if out["ended"] != true || job["id"] != running.ID || job["outcome"] != kluster.OutcomeFailed || job["failed_step"] != "deploy" || job["exit_code"] != float64(4) ||
		job["log"] != "logs/s-0001/deploy.log" || job["commit"] != failedJob.Commit || len(steps) != 1 {
		t.Errorf("the job waited for to its end: %v", out)
	}

	takeKluster(t, root, f.story.ID, kluster.KindDeploy, answer, running)
	out, failed = f.call(t, "kluster_deploy", map[string]any{"wait_seconds": 1})
	if failed != "" {
		t.Fatal(failed)
	}
	if job, _ := out["job"].(map[string]any); out["ended"] != false || job["id"] != running.ID || job["outcome"] != nil || job["started_at"] == nil {
		t.Errorf("a job that outlasts the wait: %v", out)
	}
}

// ADR-0292 §5: a story's agent with its question open to the designer is not
// told to end while a kluster job of its story waits or runs, nor when the
// job's state cannot be read, since it waits for the job's kluster event;
// once the job ended, it is.
func TestWaitForEventsHoldsAStorysAgentWhileItsKlusterJobRuns(t *testing.T) {
	t.Parallel()
	f, d := storysAgent(t)
	f.ask(t, f.story.ID)
	root := projectRoot(f.repo)
	job := askedKlusterJob(kluster.KindDeploy, false, "")
	if err := kluster.WriteAskedJob(root, job); err != nil {
		t.Fatal(err)
	}
	f.holds(t, d)

	job.StartedAt = klusterQueuedAt.Add(time.Second)
	if err := kluster.WriteAskedJob(root, job); err != nil {
		t.Fatal(err)
	}
	f.holds(t, d)

	if err := os.WriteFile(kluster.JobFile(root, f.story.ID), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	f.holds(t, d)

	if err := kluster.WriteAskedJob(root, askedKlusterJob(kluster.KindDeploy, true, kluster.OutcomePassed)); err != nil {
		t.Fatal(err)
	}
	f.endsAtOnce(t, d)
}

// checksKlusterJob is S-0001's checks job in its namespace s-0001, ended with
// outcome when it is not empty, with the checks unit and e2e, e2e failing
// with exit code 3 when outcome is failed.
func checksKlusterJob(started bool, outcome string) kluster.AskedJob {
	j := askedKlusterJob(kluster.KindChecks, started, outcome)
	j.Namespace = "s-0001"
	if outcome == "" {
		return j
	}
	const log = "serve/checks/S-0001.log"
	zero, three := 0, 3
	j.Log = log
	j.Checks = &kluster.ChecksResult{Outcome: outcome, Commit: j.Commit, Log: log, Checks: []kluster.Check{
		{Name: "unit", Outcome: kluster.OutcomePassed, ExitCode: &zero, Log: log},
		{Name: "e2e", Outcome: kluster.OutcomePassed, ExitCode: &zero, Log: log},
	}}
	if outcome == kluster.OutcomeFailed {
		j.Checks.Checks[1].Outcome, j.Checks.Checks[1].ExitCode = kluster.OutcomeFailed, &three
		j.FailedStep, j.ExitCode, j.Error = "e2e", &three, "the checks run against the namespace ended failed, at e2e"
	}
	return j
}

// jobChecks is the checks of the job in a kluster tool's answer, each as its
// name, outcome, exit code, and log, joined by spaces.
func jobChecks(out map[string]any) []string {
	job, _ := out["job"].(map[string]any)
	checks, _ := job["checks"].(map[string]any)
	list, _ := checks["checks"].([]any)
	var got []string
	for _, c := range list {
		m, _ := c.(map[string]any)
		got = append(got, strings.Join([]string{fmt.Sprint(m["name"]), fmt.Sprint(m["outcome"]), fmt.Sprint(m["exit_code"]), fmt.Sprint(m["log"])}, " "))
	}
	return got
}

// S-0661 criteria 1 and 2, ADR-0292 §1, §5: kluster_checks is listed, saying
// what it answers, the refusals, deploying first among them, and what to wait
// for; it asks flai serve for the checks of the session's own story and
// answers the job's id, the jobs ahead, and where the log goes.
func TestKlusterChecksAsksFlaiServeForTheOwnStory(t *testing.T) {
	t.Parallel()
	f := klusterFixture(t, nil)
	res, err := f.cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	listed := false
	for _, tool := range res.Tools {
		if tool.Name != "kluster_checks" {
			continue
		}
		listed = true
		for _, want := range []string{"run the project's checks against the session's own story's kluster namespace", "at the story branch's head", "as flai checks run S-nnnn --job does", "for its own story alone",
			"It answers at once", "ahead, the jobs of the queue before it", "wait_seconds, 0 to 45", "more than 45 is refused", "each check's name, outcome, exit_code, and log",
			"hold wait_for_events for the kluster event", "not deployed at the story branch's head", "saying to deploy it first with kluster_deploy", "for another story",
			"while the checks host action is off", "no checks are named", "while the kluster host action is off", "uncommitted changes", "When flai serve is not running"} {
			if !strings.Contains(tool.Description, want) {
				t.Errorf("kluster_checks's description does not say %q: %s", want, tool.Description)
			}
		}
	}
	if !listed {
		t.Fatal("the tool kluster_checks is not listed")
	}

	running := checksKlusterJob(false, "")
	got := takeKluster(t, projectRoot(f.repo), f.story.ID, kluster.KindChecks, func(r kluster.Request) kluster.Answer {
		return kluster.Answer{Job: running.ID, Kind: r.Kind, Story: r.Story, Ahead: 1, Started: true, Log: "serve/checks"}
	}, running)
	out, failed := f.call(t, "kluster_checks", map[string]any{"story": "s-1"})
	if failed != "" {
		t.Fatal(failed)
	}
	ans, _ := out["answer"].(map[string]any)
	if ans["job"] != running.ID || ans["kind"] != kluster.KindChecks || ans["ahead"] != float64(1) || ans["started"] != true || ans["log"] != "serve/checks" || out["job"] != nil || out["ended"] != nil {
		t.Errorf("the checks queued: %v", out)
	}
	if req := <-got; req.Story != f.story.ID || req.Kind != kluster.KindChecks || req.By != "claude" {
		t.Errorf("the request flai serve read: %+v", req)
	}
}

// S-0661 criterion 1, ADR-0292 §5: with wait_seconds kluster_checks answers
// a passing run's job with each check's result and log, and a failing one's
// with the check it failed at, its exit code, and its log, ended true; a run
// that outlasts the wait is answered running, ended false.
func TestKlusterChecksWaitsForTheRun(t *testing.T) {
	t.Parallel()
	f := klusterFixture(t, nil)
	root := projectRoot(f.repo)
	running := checksKlusterJob(true, "")
	answer := func(r kluster.Request) kluster.Answer {
		return kluster.Answer{Job: running.ID, Kind: r.Kind, Story: r.Story, Started: true}
	}
	const log = "serve/checks/S-0001.log"

	takeKluster(t, root, f.story.ID, kluster.KindChecks, answer, running, checksKlusterJob(true, kluster.OutcomePassed))
	out, failed := f.call(t, "kluster_checks", map[string]any{"wait_seconds": 5})
	if failed != "" {
		t.Fatal(failed)
	}
	job, _ := out["job"].(map[string]any)
	if out["ended"] != true || job["outcome"] != kluster.OutcomePassed || job["namespace"] != "s-0001" || job["log"] != log ||
		strings.Join(jobChecks(out), "; ") != "unit passed 0 "+log+"; e2e passed 0 "+log {
		t.Errorf("a passing run: %v", out)
	}

	takeKluster(t, root, f.story.ID, kluster.KindChecks, answer, running, checksKlusterJob(true, kluster.OutcomeFailed))
	out, failed = f.call(t, "kluster_checks", map[string]any{"wait_seconds": 5})
	if failed != "" {
		t.Fatal(failed)
	}
	job, _ = out["job"].(map[string]any)
	if out["ended"] != true || job["outcome"] != kluster.OutcomeFailed || job["failed_step"] != "e2e" || job["exit_code"] != float64(3) || job["log"] != log ||
		!strings.Contains(fmt.Sprint(job["error"]), "ended failed, at e2e") || strings.Join(jobChecks(out), "; ") != "unit passed 0 "+log+"; e2e failed 3 "+log {
		t.Errorf("a failing run: %v", out)
	}

	takeKluster(t, root, f.story.ID, kluster.KindChecks, answer, running)
	out, failed = f.call(t, "kluster_checks", map[string]any{"wait_seconds": 1})
	if failed != "" {
		t.Fatal(failed)
	}
	if job, _ := out["job"].(map[string]any); out["ended"] != false || job["id"] != running.ID || job["outcome"] != nil || job["checks"] != nil {
		t.Errorf("a run that outlasts the wait: %v", out)
	}
}

// S-0661 criterion 2, ADR-0292 §1: flai serve's refusal of a namespace not
// deployed at the head is the call's error, saying to deploy first; another
// story than the session's own and a wait over 45 seconds are refused before
// any request is written.
func TestKlusterChecksRefusals(t *testing.T) {
	t.Parallel()
	f := klusterFixture(t, nil)
	for _, c := range []struct {
		args map[string]any
		want string
	}{
		{map[string]any{"story": "S-0002"}, "this session works S-0001"},
		{map[string]any{"story": "S-2"}, "own story's kluster checks alone"},
		{map[string]any{"wait_seconds": 46}, "wait_seconds 46 is not 0 to 45"},
	} {
		if _, failed := f.call(t, "kluster_checks", c.args); !strings.Contains(failed, c.want) {
			t.Errorf("kluster_checks %v: %q, want %q", c.args, failed, c.want)
		}
	}
	if _, err := os.Stat(kluster.RequestsDir(projectRoot(f.repo))); !os.IsNotExist(err) {
		t.Errorf("a refusal wrote a request: %v", err)
	}

	reason := "S-0001's namespace s-0001 was never deployed: it has no record, so S-0001's checks have nothing deployed at its head to run against and nothing is queued: deploy it first with flai kluster deploy S-0001 --job, or the tool kluster_deploy"
	takeKluster(t, projectRoot(f.repo), f.story.ID, kluster.KindChecks, func(r kluster.Request) kluster.Answer {
		return kluster.Answer{Kind: r.Kind, Story: r.Story, Reason: reason}
	})
	if _, failed := f.call(t, "kluster_checks", map[string]any{"wait_seconds": 5}); failed != reason {
		t.Errorf("not deployed at the head: %q", failed)
	}
}
