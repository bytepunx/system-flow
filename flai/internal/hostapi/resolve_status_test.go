package hostapi

import (
	"context"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// S-0804: resolve.status answers the story's last close-out or rebase and
// resolve job from .flai-cache/verify/jobs, whatever the host actions say,
// in flai serve's process: the story alone while it has had none; the job's
// fields, running, and the step, tier, and steps its log's progress lines
// say while it runs, with where the log is; and how it ended once it ended,
// with no tier. It runs nothing and records nothing, and is asked of a
// story only.
func TestResolveStatusAnswersTheStorysLastJobAndItsProgress(t *testing.T) {
	p := withDocs(t)
	var journal []Entry
	host := Host{Enabled: func(string, string) bool { return false }, Record: func(e Entry) { journal = append(journal, e) }}
	rec := &recorder{}
	call := func(params string) (Written, *channel.Error) {
		t.Helper()
		res, e := writeMethods(rec.run, time.Now, host)["resolve.status"](context.Background(), p, json.RawMessage(params))
		w, _ := res.(Written)
		return w, e
	}
	type answered struct {
		ID  string `json:"id"`
		Job *struct {
			ID        string                  `json:"id"`
			Kind      string                  `json:"kind"`
			By        string                  `json:"by"`
			Started   time.Time               `json:"started"`
			Ended     time.Time               `json:"ended"`
			Verdict   string                  `json:"verdict"`
			StoppedAt string                  `json:"stopped_at"`
			Outcome   string                  `json:"outcome"`
			Thread    string                  `json:"thread"`
			Conflicts []string                `json:"conflicts"`
			Reason    string                  `json:"reason"`
			Running   bool                    `json:"running"`
			Step      string                  `json:"step"`
			Tier      string                  `json:"tier"`
			Steps     []closeout.StepProgress `json:"steps"`
			Log       string                  `json:"log"`
		} `json:"job"`
	}
	decoded := func(w Written) answered {
		t.Helper()
		var a answered
		if err := json.Unmarshal(w.Data, &a); err != nil {
			t.Fatalf("answer %s: %v", w.Data, err)
		}
		return a
	}

	if w, e := call(`{"id":"S-0001"}`); e != nil || string(w.Data) != `{"id":"S-0001"}` {
		t.Errorf("no job: %s %+v", w.Data, e)
	}
	if _, e := call(`{"id":"T-0001"}`); e == nil || !strings.Contains(e.Message, "not a story") {
		t.Errorf("a task must be refused: %+v", e)
	}

	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	cache := repo.CacheDir()
	dir := closeout.Dir(cache)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	started := time.Date(2026, 11, 16, 9, 0, 0, 0, time.UTC)
	at := func(s int) time.Time { return started.Add(time.Duration(s) * time.Second) }
	job := closeout.Job{ID: "S-0001-20261116T090000Z", Story: "S-0001", Kind: closeout.KindResolve, By: "olive", Started: started}
	if err := closeout.WriteJob(dir, job); err != nil {
		t.Fatal(err)
	}
	log := strings.Join([]string{
		closeout.StartedLine(closeout.SourceResolve, "S-0001", closeout.LineStep, closeout.StepRebase, at(0)),
		"Successfully rebased and updated refs/heads/story/S-0001.",
		closeout.EndedLine(closeout.SourceResolve, "S-0001", closeout.LineStep, "passed", closeout.StepRebase, at(2)),
		closeout.StartedLine(closeout.SourceResolve, "S-0001", closeout.LineStep, closeout.StepCloseOut, at(3)),
		"close-out: flai verify S-0001 --json",
		closeout.StartedLine(closeout.SourceVerify, "S-0001", closeout.LineTier, "unit", at(5)),
	}, "\n") + "\n"
	if err := os.WriteFile(closeout.LogPath(cache, "S-0001"), []byte(log), 0o644); err != nil {
		t.Fatal(err)
	}

	w, e := call(`{"id":"S-1"}`)
	if e != nil {
		t.Fatalf("a running job: %+v", e)
	}
	a := decoded(w)
	j := a.Job
	if a.ID != "S-0001" || j == nil || j.ID != job.ID || j.Kind != closeout.KindResolve || j.By != "olive" || !j.Started.Equal(started) || !j.Ended.IsZero() || !j.Running {
		t.Fatalf("the running job: %s", w.Data)
	}
	if j.Step != closeout.StepVerify || j.Tier != "unit" || j.Log != closeout.LogPath(cache, "S-0001") {
		t.Errorf("step %q, tier %q, log %q: %s", j.Step, j.Tier, j.Log, w.Data)
	}
	want := []closeout.StepProgress{
		{Name: closeout.StepRebase, Kind: closeout.LineStep, Source: closeout.SourceResolve, Started: at(0), Ended: at(2), Outcome: "passed"},
		{Name: closeout.StepCloseOut, Kind: closeout.LineStep, Source: closeout.SourceResolve, Started: at(3)},
		{Name: "unit", Kind: closeout.LineTier, Source: closeout.SourceVerify, Started: at(5)},
	}
	if len(j.Steps) != len(want) {
		t.Fatalf("steps %+v, want %+v", j.Steps, want)
	}
	for i := range want {
		if g := j.Steps[i]; g.Name != want[i].Name || g.Kind != want[i].Kind || g.Source != want[i].Source || !g.Started.Equal(want[i].Started) || !g.Ended.Equal(want[i].Ended) || g.Outcome != want[i].Outcome {
			t.Errorf("step %d: %+v, want %+v", i, g, want[i])
		}
	}

	// the job ended: the close-out stopped at unit and the story was sent back
	f, err := os.OpenFile(closeout.LogPath(cache, "S-0001"), os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.WriteString(closeout.EndedLine(closeout.SourceVerify, "S-0001", closeout.LineTier, "failed", "unit", at(9)) + "\n" +
		closeout.EndedLine(closeout.SourceResolve, "S-0001", closeout.LineStep, "failed", closeout.StepCloseOut, at(10)) + "\n")
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		t.Fatal(err)
	}
	job.Ended, job.Verdict, job.StoppedAt = at(10), closeout.VerdictStopped, "unit"
	job.Outcome, job.Thread, job.Reason = closeout.OutcomeSentBack, "TH-0007", "rebase and resolve job S-0001-20261116T090000Z: story/S-0001's close-out stopped at unit"
	if err := closeout.WriteJob(dir, job); err != nil {
		t.Fatal(err)
	}
	w, e = call(`{"id":"S-0001"}`)
	if e != nil {
		t.Fatalf("an ended job: %+v", e)
	}
	j = decoded(w).Job
	if j == nil || j.Running || !j.Ended.Equal(at(10)) || j.Verdict != closeout.VerdictStopped || j.StoppedAt != "unit" || j.Outcome != closeout.OutcomeSentBack || j.Thread != "TH-0007" || j.Reason != job.Reason || j.Tier != "" || len(j.Steps) != 3 || j.Steps[2].Outcome != "failed" {
		t.Errorf("the ended job: %s", w.Data)
	}

	if len(rec.runs) != 0 || len(journal) != 0 {
		t.Errorf("a read ran %d commands and journalled %+v", len(rec.runs), journal)
	}
}

// S-0814: resolve.status answers the job a state's runs started (S-0810,
// ADR-0312 §4, §5) from its record and its log: the state it runs for and
// its entry, the step it is on, each step's start, end, outcome, and reason,
// a skipped cluster step's with why, the log's path for log.read, and how it
// ended, passed, sent back with its thread, or interrupted. A state job that
// skipped every step does not stand in for the Rebase and resolve job,
// which answers as before, its step as its log says. The state is a
// project's own, integration, which resolve.status takes as the record
// names it.
func TestResolveStatusAnswersAStatesRunsJob(t *testing.T) {
	p := withDocs(t)
	var journal []Entry
	host := Host{Enabled: func(string, string) bool { return false }, Record: func(e Entry) { journal = append(journal, e) }}
	rec := &recorder{}
	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	cache := repo.CacheDir()
	dir := closeout.Dir(cache)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	statePath := closeout.File(dir, "S-0001", closeout.StateLogSuffix)
	entry := time.Date(2026, 11, 27, 8, 59, 0, 0, time.UTC)
	started := entry.Add(time.Minute)
	at := func(s int) time.Time { return started.Add(time.Duration(s) * time.Second) }
	stateJob := func() closeout.Job {
		return closeout.Job{ID: "S-0001-20261127T090000Z", Story: "S-0001", Kind: closeout.KindState, By: "flai", Started: started, State: "integration", Entry: entry}
	}
	step := func(kind, name string) closeout.StateStep { return closeout.StateStep{Kind: kind, Name: name} }
	ran := func(s closeout.StateStep, from, to int, outcome, reason string) closeout.StateStep {
		s.Started, s.Ended, s.Outcome, s.Reason = at(from), at(to), outcome, reason
		return s
	}
	begun := func(s closeout.StateStep, from int) closeout.StateStep {
		s.Started = at(from)
		return s
	}
	skipped := func(s closeout.StateStep, to int, reason string) closeout.StateStep {
		s.Ended, s.Outcome, s.Reason = at(to), closeout.StepSkipped, reason
		return s
	}
	rebase := step(closeout.StateStepRebase, closeout.StepRebase)
	suite := step(closeout.StateStepSuite, "integration")
	deploy := step(closeout.StateStepKluster, workflow.KlusterDeploy)
	checks := step(closeout.StateStepKluster, workflow.KlusterChecks)
	rebased := ran(rebase, 0, 2, closeout.StepPassed, "rebased story/S-0001 onto main")
	passedSuite := ran(suite, 3, 5, closeout.StepPassed, "")
	// the progress lines the job writes of its own steps, and flai verify of
	// the suite's tiers
	stepLine := func(s closeout.StateStep) []string {
		var out []string
		if !s.Started.IsZero() {
			out = append(out, closeout.StartedLine(closeout.SourceState, "S-0001", closeout.LineStep, s.Label(), s.Started))
		}
		if !s.Ended.IsZero() {
			out = append(out, closeout.EndedLine(closeout.SourceState, "S-0001", closeout.LineStep, s.Outcome, s.Label(), s.Ended))
		}
		return out
	}
	logOf := func(steps ...closeout.StateStep) string {
		var lines []string
		for _, s := range steps {
			lines = append(lines, stepLine(s)...)
		}
		return strings.Join(lines, "\n") + "\n"
	}
	ask := func(name string, job closeout.Job, log string) (resolveJobState, map[string]any) {
		t.Helper()
		if err := closeout.WriteJob(dir, job); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(statePath, []byte(log), 0o644); err != nil {
			t.Fatal(err)
		}
		res, e := writeMethods(rec.run, time.Now, host)["resolve.status"](context.Background(), p, json.RawMessage(`{"id":"S-1"}`))
		if e != nil {
			t.Fatalf("%s: %+v", name, e)
		}
		w, _ := res.(Written)
		var a resolveStatusAnswer
		var keys struct {
			Job map[string]any `json:"job"`
		}
		if err := json.Unmarshal(w.Data, &a); err != nil {
			t.Fatalf("%s: answer %s: %v", name, w.Data, err)
		}
		if err := json.Unmarshal(w.Data, &keys); err != nil {
			t.Fatalf("%s: answer %s: %v", name, w.Data, err)
		}
		if a.ID != "S-0001" || a.Job == nil {
			t.Fatalf("%s: no job answered: %s", name, w.Data)
		}
		return *a.Job, keys.Job
	}
	sameSteps := func(name string, got, want []closeout.StateStep) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("%s: state steps %+v, want %+v", name, got, want)
		}
		for i := range want {
			g, w := got[i], want[i]
			if g.Kind != w.Kind || g.Name != w.Name || !g.Started.Equal(w.Started) || !g.Ended.Equal(w.Ended) || g.Outcome != w.Outcome || g.Reason != w.Reason {
				t.Errorf("%s: state step %d: %+v, want %+v", name, i, g, w)
			}
		}
	}
	theJob := func(name string, j resolveJobState) {
		t.Helper()
		if j.ID != "S-0001-20261127T090000Z" || j.Kind != closeout.KindState || j.State != "integration" || !j.Entry.Equal(entry) || !j.Started.Equal(started) || j.Log != statePath {
			t.Errorf("%s: job %+v", name, j)
		}
	}

	// running: the rebase passed, the suite runs a tier, the cluster's steps wait
	job := stateJob()
	job.StateSteps = []closeout.StateStep{rebased, begun(suite, 3), deploy, checks}
	log := logOf(job.StateSteps...) + closeout.StartedLine(closeout.SourceVerify, "S-0001", closeout.LineTier, "go-test", at(4)) + "\n"
	j, keys := ask("running", job, log)
	theJob("running", j)
	if !j.Running || !j.Ended.IsZero() || j.Step != "suite integration" || j.Tier != "go-test" || j.Verdict != "" || j.Outcome != "" {
		t.Errorf("running: running %v, step %q, tier %q, verdict %q, outcome %q", j.Running, j.Step, j.Tier, j.Verdict, j.Outcome)
	}
	sameSteps("running", j.StateSteps, job.StateSteps)
	if n := len(j.Steps); n != 3 || j.Steps[2].Name != "go-test" || j.Steps[2].Source != closeout.SourceVerify || !j.Steps[1].Ended.IsZero() {
		t.Errorf("running: the log's steps %+v", j.Steps)
	}
	for _, k := range []string{"state", "entry", "state_steps", "step", "tier", "steps", "log", "running"} {
		if _, ok := keys[k]; !ok {
			t.Errorf("running: the answer has no %q: %v", k, keys)
		}
	}

	// waiting: its deploy step waits for the kluster pass's deploy at its
	// head, held by an upgrade (ADR-0358 §1), which the review page names
	job = stateJob()
	job.Head = "90fea69000000000000000000000000000000000"
	job.StateSteps = []closeout.StateStep{rebased, passedSuite, begun(deploy, 6), checks}
	job.WaitsOn = &closeout.JobWait{Kind: closeout.WaitKlusterDeploy, Story: "S-0001", Commit: job.Head, Since: at(6), Held: "1.168.0"}
	j, keys = ask("waiting", job, logOf(job.StateSteps...))
	theJob("waiting", j)
	if !j.Running || j.Step != "kluster deploy" || j.Outcome != "" {
		t.Errorf("waiting: running %v, step %q, outcome %q", j.Running, j.Step, j.Outcome)
	}
	waits, _ := keys["waits_on"].(map[string]any)
	for k, want := range map[string]string{"kind": "kluster deploy", "story": "S-0001", "commit": job.Head, "since": "2026-11-27T09:00:06Z", "held": "1.168.0"} {
		if waits[k] != want {
			t.Errorf("waiting: waits_on %q is %v, want %q: %v", k, waits[k], want, keys)
		}
	}

	// the branch moved off the head it waited at: it ended there as head
	// moved (ADR-0358 §3), with its reason, and waits on nothing
	code := 1
	job.WaitsOn = nil
	job.StateSteps = []closeout.StateStep{rebased, passedSuite, skipped(deploy, 8, "story/S-0001 moved"), checks}
	job.Ended, job.ExitCode, job.Verdict, job.StoppedAt = at(8), &code, closeout.VerdictStopped, "kluster deploy"
	job.Outcome, job.Reason = closeout.OutcomeMoved, "story/S-0001 moved; flai moved nothing"
	j, keys = ask("head moved", job, logOf(job.StateSteps...))
	theJob("head moved", j)
	if j.Running || j.Verdict != closeout.VerdictStopped || j.StoppedAt != "kluster deploy" || j.Outcome != "head moved" || j.Thread != "" || j.Reason != job.Reason {
		t.Errorf("head moved: %+v", j)
	}
	if _, ok := keys["waits_on"]; ok {
		t.Errorf("head moved: an ended job waits: %v", keys)
	}

	// passed: every step passed, the story stays in its state
	job = stateJob()
	job.StateSteps = []closeout.StateStep{rebased, passedSuite, ran(deploy, 6, 8, closeout.StepPassed, "deployed"), ran(checks, 9, 11, closeout.StepPassed, "checks passed")}
	code = 0
	job.Ended, job.ExitCode, job.Verdict, job.Outcome, job.Reason = at(12), &code, closeout.VerdictPassed, closeout.OutcomeStayedInState, "every step of integration's job that ran passed"
	j, keys = ask("passed", job, logOf(job.StateSteps...))
	theJob("passed", j)
	if j.Running || !j.Ended.Equal(at(12)) || j.Step != "" || j.Tier != "" || j.Verdict != closeout.VerdictPassed || j.Outcome != closeout.OutcomeStayedInState || j.Thread != "" || j.Reason != job.Reason {
		t.Errorf("passed: %+v", j)
	}
	sameSteps("passed", j.StateSteps, job.StateSteps)
	if _, ok := keys["thread"]; ok {
		t.Errorf("passed: a thread with nothing sent back: %v", keys)
	}

	// sent back: the suite failed, the cluster's steps after it were skipped,
	// and the state's send-back transition opened its thread
	job = stateJob()
	failedSuite := ran(suite, 3, 7, closeout.StepFailed, "flai verify S-0001 --all --suite integration exited 1")
	job.StateSteps = []closeout.StateStep{rebased, failedSuite, skipped(deploy, 7, "suite integration failed before it"), skipped(checks, 7, "suite integration failed before it")}
	code = 1
	job.Ended, job.ExitCode, job.Verdict, job.StoppedAt = at(8), &code, closeout.VerdictStopped, "suite integration"
	job.Outcome, job.Thread, job.Reason = closeout.OutcomeSentBack, "TH-0009", "state job S-0001-20261127T090000Z on entering integration: suite integration failed"
	j, _ = ask("sent back", job, logOf(job.StateSteps...))
	theJob("sent back", j)
	if j.Running || j.Step != "suite integration" || j.StoppedAt != "suite integration" || j.Outcome != closeout.OutcomeSentBack || j.Thread != "TH-0009" || j.Reason != job.Reason {
		t.Errorf("sent back: %+v", j)
	}
	sameSteps("sent back", j.StateSteps, job.StateSteps)

	// interrupted: flai serve stopped while the deploy step waited
	job = stateJob()
	job.StateSteps = []closeout.StateStep{rebased, passedSuite, begun(deploy, 6), checks}
	code = -1
	job.Ended, job.ExitCode, job.Verdict = at(9), &code, closeout.VerdictInterrupted
	j, _ = ask("interrupted", job, logOf(job.StateSteps...))
	theJob("interrupted", j)
	if j.Running || !j.Ended.Equal(at(9)) || j.Verdict != closeout.VerdictInterrupted || j.Step != "kluster deploy" || j.Tier != "" || j.Outcome != "" || j.Thread != "" {
		t.Errorf("interrupted: %+v", j)
	}
	sameSteps("interrupted", j.StateSteps, job.StateSteps)

	// the cluster's steps skipped, for each reason S-0810 records, and the
	// checks after a skipped deploy; the job passed
	for _, why := range []struct{ name, reason string }{
		{"no kluster block", "the manifest has no kluster: block, so flai serve's kluster pass deploys nothing and runs no checks"},
		{"no deploy command", "the manifest's kluster: block names no deploy command, so deploys are not set up yet and flai serve's kluster pass deploys nothing"},
		{"the host action off", "the kluster host action is off for this project, so flai serve's kluster pass deploys nothing: turning it on with flai serve enable kluster is the operator's"},
		{"no agent namespace", "S-0001 is in integration, a state of the active kind, with no namespace, and kluster.agent_namespaces is 0, so no story there holds one"},
	} {
		name := "skipped, " + why.name
		job = stateJob()
		job.StateSteps = []closeout.StateStep{rebased, passedSuite, skipped(deploy, 5, why.reason), skipped(checks, 5, "kluster deploy is skipped before it: "+why.reason)}
		code = 0
		job.Ended, job.ExitCode, job.Verdict, job.Outcome = at(6), &code, closeout.VerdictPassed, closeout.OutcomeStayedInState
		j, keys = ask(name, job, logOf(job.StateSteps...))
		theJob(name, j)
		if j.Running || j.Step != "" || j.Verdict != closeout.VerdictPassed || j.Outcome != closeout.OutcomeStayedInState {
			t.Errorf("%s: %+v", name, j)
		}
		sameSteps(name, j.StateSteps, job.StateSteps)
		if n := len(j.Steps); n != 4 || j.Steps[2].Name != "kluster deploy" || j.Steps[2].Outcome != closeout.StepSkipped || !j.Steps[2].Started.IsZero() {
			t.Errorf("%s: the log's steps %+v", name, j.Steps)
		}
		recorded, _ := keys["state_steps"].([]any)
		if len(recorded) != 4 {
			t.Fatalf("%s: state_steps %v", name, keys["state_steps"])
		}
		if s, _ := recorded[2].(map[string]any); s["reason"] != why.reason || s["outcome"] != closeout.StepSkipped || s["started"] != nil {
			t.Errorf("%s: the skipped deploy as answered: %v", name, recorded[2])
		}
	}

	// a Rebase and resolve job, then a state job on a later entry that skipped
	// every step: the Rebase and resolve job answers, its step as its log says
	code = 1
	resolve := closeout.Job{ID: "S-0001-20261127T091000Z", Story: "S-0001", Kind: closeout.KindResolve, By: "olive", Started: at(600),
		Ended: at(660), ExitCode: &code, Verdict: closeout.VerdictStopped, StoppedAt: "unit", Outcome: closeout.OutcomeSentBack, Thread: "TH-0010"}
	if err := closeout.WriteJob(dir, resolve); err != nil {
		t.Fatal(err)
	}
	resolveLog := strings.Join([]string{
		closeout.StartedLine(closeout.SourceResolve, "S-0001", closeout.LineStep, closeout.StepCloseOut, at(601)),
		"close-out: flai verify S-0001 --json",
		closeout.EndedLine(closeout.SourceResolve, "S-0001", closeout.LineStep, closeout.StepFailed, closeout.StepCloseOut, at(660)),
	}, "\n") + "\n"
	if err := os.WriteFile(closeout.LogPath(cache, "S-0001"), []byte(resolveLog), 0o644); err != nil {
		t.Fatal(err)
	}
	job = stateJob()
	job.ID, job.Started, job.Entry = "S-0001-20261127T092000Z", at(1200), at(1199)
	nothing := "no step after it runs, so the branch is not rebased"
	job.StateSteps = []closeout.StateStep{skipped(rebase, 1200, nothing), skipped(deploy, 1200, "the manifest has no kluster: block, so flai serve's kluster pass deploys nothing and runs no checks")}
	code = 0
	job.Ended, job.ExitCode, job.Verdict, job.Outcome = at(1200), &code, closeout.VerdictPassed, closeout.OutcomeStayedInState
	j, keys = ask("resolve", job, "")
	if j.ID != resolve.ID || j.Kind != closeout.KindResolve || j.Step != closeout.StepVerify || j.StoppedAt != "unit" || j.Outcome != closeout.OutcomeSentBack || j.Thread != "TH-0010" || j.Log != closeout.LogPath(cache, "S-0001") || j.Running {
		t.Errorf("the Rebase and resolve job: %+v", j)
	}
	for _, k := range []string{"state", "entry", "state_steps"} {
		if _, ok := keys[k]; ok {
			t.Errorf("the Rebase and resolve job has %q: %v", k, keys)
		}
	}

	if len(rec.runs) != 0 || len(journal) != 0 {
		t.Errorf("a read ran %d commands and journalled %+v", len(rec.runs), journal)
	}
}

// ADR-0330 §6: resolve.status answers the round a close-out job and a
// Rebase and resolve job are on, the rounds they may run, and why each round
// after the first started, read from the job's log, while it runs and once
// it ended on that round; a job of one round says nothing of rounds.
func TestResolveStatusAnswersTheRoundsOfACloseOutAndAResolveJob(t *testing.T) {
	p := withDocs(t)
	host := Host{Enabled: func(string, string) bool { return false }, Record: func(Entry) {}}
	rec := &recorder{}
	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	cache := repo.CacheDir()
	dir := closeout.Dir(cache)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	type answered struct {
		Job *struct {
			Kind         string                 `json:"kind"`
			Running      bool                   `json:"running"`
			Step         string                 `json:"step"`
			Round        int                    `json:"round"`
			Rounds       int                    `json:"rounds"`
			RoundReasons []closeout.RoundReason `json:"round_reasons"`
		} `json:"job"`
	}
	ask := func(name string, job closeout.Job, log string) (answered, string) {
		t.Helper()
		if err := closeout.WriteJob(dir, job); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(closeout.LogPath(cache, "S-0001"), []byte(log), 0o644); err != nil {
			t.Fatal(err)
		}
		res, e := writeMethods(rec.run, time.Now, host)["resolve.status"](context.Background(), p, json.RawMessage(`{"id":"S-0001"}`))
		w, _ := res.(Written)
		var a answered
		if e != nil || json.Unmarshal(w.Data, &a) != nil || a.Job == nil {
			t.Fatalf("%s: %s %+v", name, w.Data, e)
		}
		return a, string(w.Data)
	}
	started := time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC)
	reasons := []closeout.RoundReason{
		{Round: 2, Why: "the branch is behind main"},
		{Round: 3, Why: "main moved during the run and sends back integration for flai/internal/verify/story.go"},
	}
	threeRounds := strings.Join([]string{
		"close-out: flai verify S-0001 --record-issues",
		"verify: S-0001 stopped at sync (failed)",
		"close-out: commit",
		"close-out: " + reasons[0].Why + "; flai stream sync S-0001 (round 2 of 3)",
		"close-out: flai verify S-0001 --record-issues",
		"verify: S-0001 passed every step",
		"close-out: flai verify S-0001 --sync-only",
		"verify: S-0001 stopped at sync (failed)",
		"close-out: " + reasons[1].Why + "; flai stream sync S-0001 (round 3 of 3)",
	}, "\n") + "\n"
	for _, kind := range []string{"", closeout.KindResolve} {
		job := closeout.Job{ID: "S-0001-20261128T090000Z", Story: "S-0001", Kind: kind, By: "olive", Started: started}
		a, data := ask("running "+kind, job, threeRounds)
		if j := a.Job; j.Kind != kind || !j.Running || j.Step != closeout.StepSync || j.Round != 3 || j.Rounds != 3 || !slices.Equal(j.RoundReasons, reasons) {
			t.Errorf("a running job of kind %q in its third round: %s", kind, data)
		}
		code := 1
		job.Ended, job.ExitCode, job.Verdict, job.StoppedAt = started.Add(time.Hour), &code, closeout.VerdictStopped, "unit"
		a, data = ask("ended "+kind, job, threeRounds+"close-out: flai verify S-0001 --record-issues\nclose-out: S-0001 stopped at flai verify in round 3 of 3 (exit 1)\n")
		if j := a.Job; j.Running || j.Step != closeout.StepVerify || j.Round != 3 || j.Rounds != 3 || !slices.Equal(j.RoundReasons, reasons) {
			t.Errorf("an ended job of kind %q keeps the round it ended on: %s", kind, data)
		}
		if _, data = ask("one round "+kind, job, "close-out: flai verify S-0001 --record-issues\n"); strings.Contains(data, `"round`) {
			t.Errorf("a job of kind %q of one round names rounds: %s", kind, data)
		}
	}
	if len(rec.runs) != 0 {
		t.Errorf("a read ran %d commands", len(rec.runs))
	}
}
