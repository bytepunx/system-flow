package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/kluster"
	"github.com/bytepunx/system-flow/flai/internal/serve"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// checksProject is a project with a git worktree for one story, whose head's
// system-flow.yaml a run reads for what the host's override leaves unset
// (ADR-0353), and, on the host's own config, one named check that always
// passes.
func checksProject(t *testing.T) (root, story string) {
	t.Helper()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root = tempProject(t)
	story = "S-0001"
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	checksWorktree(t, root, repo.WorktreePath(story), story)
	if _, _, code := runIn(t, root, "serve", "checks", "set", "--name", "ok", "--", "true"); code != 0 {
		t.Fatal("set")
	}
	return root, story
}

func TestChecksRunRefusesSomethingThatIsNotAStoryID(t *testing.T) {
	t.Parallel()
	root := tempProject(t)
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	if _, errOut, code := runIn(t, root, "checks", "run", "not-a-story"); code == 0 || !strings.Contains(errOut, "is not a story's ID") {
		t.Errorf("run: %d %s", code, errOut)
	}
}

func TestChecksStatusBeforeAnyRun(t *testing.T) {
	t.Parallel()
	root, story := checksProject(t)
	out, _, code := runIn(t, root, "checks", "status", story, "--json")
	if code != 0 {
		t.Fatalf("status: %s", out)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	if got["running"] != false || got["started"] != "" || got["outcome"] != nil {
		t.Errorf("nothing has run yet: %+v", got)
	}
}

func TestChecksRunEndToEndThroughTheCLI(t *testing.T) {
	t.Parallel()
	root, story := checksProject(t)
	out, errOut, code := runIn(t, root, "checks", "run", story, "--json")
	if code != 0 {
		t.Fatalf("run: %d %s %s", code, out, errOut)
	}
	var run map[string]any
	if err := json.Unmarshal([]byte(out), &run); err != nil {
		t.Fatal(err)
	}
	if run["outcome"] != "passed" || run["running"] != false {
		t.Fatalf("run: %+v", run)
	}
	steps, ok := run["steps"].([]any)
	if !ok || len(steps) != 1 {
		t.Fatalf("steps: %+v", run["steps"])
	}

	// status now shows the same outcome, and tail can read the log from 0
	statusOut, _, code := runIn(t, root, "checks", "status", story, "--json")
	if code != 0 || !strings.Contains(statusOut, `"outcome": "passed"`) {
		t.Errorf("status after: %d %s", code, statusOut)
	}
	tailOut, tailErr, code := runIn(t, root, "checks", "tail", story, "--from", "0", "--wait", "0", "--json")
	if code != 0 {
		t.Fatalf("tail: %d %s %s", code, tailOut, tailErr)
	}
	var tailResult map[string]any
	if err := json.Unmarshal([]byte(tailOut), &tailResult); err != nil {
		t.Fatal(err)
	}
	if tailResult["running"] != false {
		t.Errorf("tail: %+v", tailResult)
	}
	if off, ok := tailResult["offset"].(float64); !ok || off <= 0 {
		t.Errorf("tail should have read something: %+v", tailResult)
	}

	// the run is kept under the project's .flai-cache/checks (S-0884)
	dir := filepath.Join(root, ".flai-cache", "checks")
	if log, _ := run["log"].(string); filepath.Dir(log) != dir || !strings.HasPrefix(filepath.Base(log), story+"-") {
		t.Errorf("the run's log is %q, want one in %s", run["log"], dir)
	}
	if _, err := os.Stat(filepath.Join(dir, story+".json")); err != nil {
		t.Errorf("the run's state is not in the project's .flai-cache/checks: %v", err)
	}

	// a second run is fine now that the first has ended
	if _, errOut, code := runIn(t, root, "checks", "run", story); code != 0 {
		t.Errorf("a second run once the first ended: %d %s", code, errOut)
	}
}

func TestChecksRunRefusesWithoutAWorktree(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	if _, _, code := runIn(t, root, "serve", "checks", "set", "--name", "ok", "--", "true"); code != 0 {
		t.Fatal("set")
	}
	if _, errOut, code := runIn(t, root, "checks", "run", "S-0099"); code == 0 || !strings.Contains(errOut, "no worktree") || !strings.Contains(errOut, "flai stream open S-0099") {
		t.Errorf("run without a worktree: %d %s", code, errOut)
	}
}

// twoProjectChecksProject is a project with a worktree directory for S-0001,
// with extra appended to its manifest, on the host configuration t already
// uses, so that two of them share one host.
func twoProjectChecksProject(t *testing.T, extra string) string {
	t.Helper()
	root := tempProject(t)
	if extra != "" {
		f, err := os.OpenFile(filepath.Join(root, "system-flow.yaml"), os.O_APPEND|os.O_WRONLY, 0)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.WriteString(extra); err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	checksWorktree(t, root, repo.WorktreePath("S-0001"), "S-0001")
	return root
}

// checksWorktree commits root's files on main and checks out story's branch
// from it at wt, as flai stream open does, so that a checks run reads
// system-flow.yaml at the head of the story's worktree (ADR-0353 §1).
func checksWorktree(t *testing.T, root, wt, story string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte(".flai-cache/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, root, "init", "-q", "-b", "main")
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "init")
	gitIn(t, root, "worktree", "add", "-q", "-b", "story/"+story, wt)
}

// S-0885 criterion 1, ADR-0341 §1, §2: two projects on one host, one with its
// own checks and timeout on the host and the other with its manifest's
// checks: and checks_timeout_minutes, each run their own commands within
// their own timeout, through flai checks run and through storyChecks, which
// resolves checksConfig, as the review and kluster passes read it
// (serve.Options.Checks, checksConfigOf), at the story's head (ADR-0353).
func TestTwoProjectsOnOneHostRunTheirOwnChecksWithinTheirOwnTimeout(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	own := twoProjectChecksProject(t, "")
	manifested := twoProjectChecksProject(t, "checks:\n  - name: theirs\n    command: [sh, -c, 'echo theirs ran']\nchecks_timeout_minutes: 7\n")
	for _, args := range [][]string{
		{"serve", "checks", "set", "--name", "own", "--", "sh", "-c", "echo own ran"},
		{"serve", "checks", "timeout", "3"},
	} {
		if _, errOut, code := runIn(t, own, args...); code != 0 {
			t.Fatalf("%v: %d %s", args, code, errOut)
		}
	}
	for _, root := range []string{own, manifested} {
		if _, errOut, code := runIn(t, root, "serve", "enable", "checks"); code != 0 {
			t.Fatalf("enable checks in %s: %d %s", root, code, errOut)
		}
	}

	a := &app{configPath: configOf(t), runner: execx.System{}}
	for root, want := range map[string]struct {
		name, ran, not string
		timeout        time.Duration
	}{
		own:        {name: "own", ran: "own ran", not: "theirs ran", timeout: 3 * time.Minute},
		manifested: {name: "theirs", ran: "theirs ran", not: "own ran", timeout: 7 * time.Minute},
	} {
		repo, err := workitem.Open(root)
		if err != nil {
			t.Fatal(err)
		}
		cc, err := a.storyChecks(repo, "S-0001", "")
		if err != nil || !cc.Enabled || len(cc.Commands) != 1 || cc.Commands[0].Name != want.name || cc.Timeout != want.timeout {
			t.Errorf("storyChecks of S-0001 in %s, as the review and kluster passes read it: %+v %v, want %s within %s", root, cc, err, want.name, want.timeout)
		}

		out, errOut, code := runIn(t, root, "checks", "run", "S-0001", "--json")
		if code != 0 {
			t.Fatalf("checks run in %s: %d %s %s", root, code, out, errOut)
		}
		var run serve.ChecksRun
		if err := json.Unmarshal([]byte(out), &run); err != nil {
			t.Fatal(err)
		}
		if run.Outcome != "passed" || len(run.Steps) != 1 || run.Steps[0].Name != want.name {
			t.Errorf("checks run in %s: %+v, want %s alone, passed", root, run, want.name)
		}
		log, err := os.ReadFile(run.Log)
		if err != nil || !strings.Contains(string(log), want.ran) || strings.Contains(string(log), want.not) {
			t.Errorf("the log of %s's run: %q %v, want %q and not %q", root, log, err, want.ran, want.not)
		}
	}
}

func TestChecksCancelRefusesWhenNothingIsRunning(t *testing.T) {
	t.Parallel()
	root, story := checksProject(t)
	if _, errOut, code := runIn(t, root, "checks", "cancel", story); code == 0 || !strings.Contains(errOut, "no checks run is active") {
		t.Errorf("cancel: %d %s", code, errOut)
	}
}

// checksOf is a project for flai checks to read a run in: its .gitignore
// lists .flai-cache/ (D-0402), and run, S-0007's run, is kept under its
// .flai-cache/checks with its log holding logText.
func checksOf(t *testing.T, run serve.ChecksRun, logText string) string {
	t.Helper()
	root := tempProject(t)
	dir := filepath.Join(root, ".flai-cache", "checks")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte(".flai-cache/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run.Story, run.Root, run.Log = "S-0007", root, filepath.Join(dir, "S-0007-20261207T100000Z.log")
	if err := os.WriteFile(run.Log, []byte(logText), 0o644); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(run)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "S-0007.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// S-0884: a checks run is kept under its project, so flai checks status,
// tail, and cancel in a project read that project's run of S-0007, never
// another's of the same story.
func TestChecksStatusTailAndCancelReadTheProjectsOwnRun(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	passed := checksOf(t, serve.ChecksRun{Outcome: "passed", Started: "2026-12-07T10:00:00Z", Ended: "2026-12-07T10:01:00Z"}, "passed's output\n")
	running := checksOf(t, serve.ChecksRun{Running: true, Current: "e2e", PID: 4242, Started: "2026-12-07T11:00:00Z"}, "running's output\n")

	for root, want := range map[string]string{
		passed:  "S-0007: passed, started 2026-12-07T10:00:00Z, ended 2026-12-07T10:01:00Z",
		running: "S-0007: running e2e (pid 4242), started 2026-12-07T11:00:00Z",
	} {
		if out, errOut, code := runIn(t, root, "checks", "status", "S-0007"); code != 0 || !strings.Contains(out, want) {
			t.Errorf("status in %s: %d %q %s, want %q", root, code, out, errOut, want)
		}
	}
	for root, logs := range map[string][2]string{passed: {"passed's output", "running's output"}, running: {"running's output", "passed's output"}} {
		_, errOut, code := runIn(t, root, "checks", "tail", "S-0007", "--from", "0", "--wait", "0")
		if code != 0 || !strings.Contains(errOut, logs[0]) || strings.Contains(errOut, logs[1]) {
			t.Errorf("tail in %s: %d %s, want its own log, %q", root, code, errOut, logs[0])
		}
	}

	// cancel asks the running project's run to stop, and refuses in the
	// project whose run has ended, asking nothing of the other's
	if _, errOut, code := runIn(t, passed, "checks", "cancel", "S-0007", "--grace-seconds", "0"); code == 0 || !strings.Contains(errOut, "no checks run is active for S-0007") {
		t.Errorf("cancel where the run ended: %d %s", code, errOut)
	}
	if _, errOut, code := runIn(t, running, "checks", "cancel", "S-0007", "--grace-seconds", "0"); code == 0 || !strings.Contains(errOut, "S-0007 did not stop within 0s") {
		t.Errorf("cancel where it runs, with no run there to stop it: %d %s", code, errOut)
	}
	if _, err := os.Stat(filepath.Join(running, ".flai-cache", "checks", "S-0007.cancel")); err != nil {
		t.Errorf("cancel did not ask the running project's run to stop: %v", err)
	}
	if _, err := os.Stat(filepath.Join(passed, ".flai-cache", "checks", "S-0007.cancel")); !os.IsNotExist(err) {
		t.Errorf("cancel asked the other project's run to stop: %v", err)
	}
}

// checksJob is S-0007's checks job, ended with outcome when it is not empty:
// in its namespace s-0007, with the checks unit and e2e, e2e failing with
// exit code 3 when outcome is failed.
func checksJob(root string, started bool, outcome string) kluster.AskedJob {
	j := askedJob(kluster.KindChecks, started, outcome)
	j.Namespace = "s-0007"
	if outcome == "" {
		return j
	}
	log := filepath.Join(root, ".flai-cache", "checks", "S-0007-20261207T100000Z.log")
	zero, three := 0, 3
	j.Log = log
	j.Checks = &kluster.ChecksResult{Outcome: outcome, Commit: klusterHead, Log: log, Checks: []kluster.Check{
		{Name: "unit", Outcome: kluster.OutcomePassed, ExitCode: &zero, Log: log},
		{Name: "e2e", Outcome: kluster.OutcomePassed, ExitCode: &zero, Log: log},
	}}
	if outcome == kluster.OutcomeFailed {
		j.Checks.Checks[1].Outcome, j.Checks.Checks[1].ExitCode = kluster.OutcomeFailed, &three
		j.FailedStep, j.ExitCode, j.Error = "e2e", &three, "the checks run against the namespace ended failed, at e2e"
	}
	return j
}

// queuedChecks is flai serve's answer that it queued the checks job.
func queuedChecks(job kluster.AskedJob, log string) func(kluster.Request) kluster.Answer {
	return func(r kluster.Request) kluster.Answer {
		return kluster.Answer{Job: job.ID, Kind: r.Kind, Story: r.Story, Ahead: 1, Started: true, Log: log}
	}
}

// S-0661 criterion 1, ADR-0292 §1: flai checks run --job runs nothing here:
// it asks flai serve for the checks of the session's own story and prints
// the job's id, the jobs ahead, where the log goes, and how to read it later.
func TestChecksRunJobAsksFlaiServe(t *testing.T) {
	root := jobProject(t)
	running := checksJob(root, false, "")
	dir := filepath.Join(root, ".flai-cache", "checks")
	got := serveKluster(t, root, "S-0007", kluster.KindChecks, queuedChecks(running, dir), running)
	out, errOut, code := runKluster(t, root, false, "", "checks", "run", "S-7", "--job")
	if code != 0 {
		t.Fatalf("checks run --job: %d %s %s", code, out, errOut)
	}
	for _, want := range []string{"kluster checks job " + running.ID + " queued for S-0007, 1 job ahead of it", "Wait for its kluster event (wait_for_events), or read it later with flai checks status S-0007", "its output goes to " + dir} {
		if !strings.Contains(out, want) {
			t.Errorf("checks run --job prints %q: %s", want, out)
		}
	}
	if req := <-got; req.Story != "S-0007" || req.Kind != kluster.KindChecks || req.By != "agent-S-0007" {
		t.Errorf("the request flai serve read: %+v", req)
	}
}

// S-0661 criterion 1, ADR-0292 §5: --wait prints a passing run's outcome,
// commit, namespace, and each check's name, outcome, exit code, and log, and
// exits 0; --json prints the answer, the job with its checks, and ended.
func TestChecksRunJobWaitsForAPassingRun(t *testing.T) {
	root := jobProject(t)
	running, passed := checksJob(root, true, ""), checksJob(root, true, kluster.OutcomePassed)
	log := passed.Log
	serveKluster(t, root, "S-0007", kluster.KindChecks, queuedChecks(running, ""), running, passed)
	out, errOut, code := runKluster(t, root, false, "", "checks", "run", "S-0007", "--job", "--wait", "5s")
	if code != 0 {
		t.Fatalf("a passing run exits 0: %d %s %s", code, out, errOut)
	}
	for _, want := range []string{"S-0007's checks job " + running.ID + ": passed", "commit  0123456789ab\n", "namespace s-0007\n", "checks  passed at 0123456789ab, log " + log,
		"unit     passed, exit code 0, log " + log, "e2e      passed, exit code 0, log " + log, "log     " + log} {
		if !strings.Contains(out, want) {
			t.Errorf("--wait prints %q: %s", want, out)
		}
	}

	serveKluster(t, root, "S-0007", kluster.KindChecks, queuedChecks(running, ""), running, passed)
	out, errOut, code = runKluster(t, root, false, "", "checks", "run", "S-0007", "--job", "--wait", "5s", "--json")
	var res struct {
		Answer kluster.Answer    `json:"answer"`
		Job    *kluster.AskedJob `json:"job"`
		Ended  *bool             `json:"ended"`
	}
	if code != 0 || json.Unmarshal([]byte(out), &res) != nil {
		t.Fatalf("--job --wait --json: %d %s %s", code, out, errOut)
	}
	if res.Answer.Job != running.ID || res.Ended == nil || !*res.Ended || res.Job == nil || res.Job.Checks == nil || len(res.Job.Checks.Checks) != 2 ||
		res.Job.Checks.Checks[1].Name != "e2e" || res.Job.Checks.Checks[1].Log != log || res.Job.Namespace != "s-0007" {
		t.Errorf("--json: %s", out)
	}
}

// S-0661 criterion 1: --wait prints a failing run's failed check, its exit
// code, its log, and the error, and exits 1.
func TestChecksRunJobWaitsForAFailingRun(t *testing.T) {
	root := jobProject(t)
	running, failed := checksJob(root, true, ""), checksJob(root, true, kluster.OutcomeFailed)
	log := failed.Log
	serveKluster(t, root, "S-0007", kluster.KindChecks, queuedChecks(running, ""), running, failed)
	out, errOut, code := runKluster(t, root, false, "", "checks", "run", "S-0007", "--job", "--wait", "5s")
	for _, want := range []string{"S-0007's checks job " + running.ID + ": failed", "checks  failed at 0123456789ab, log " + log, "unit     passed, exit code 0, log " + log,
		"e2e      failed, exit code 3, log " + log, "failed at e2e, exit code 3", "error   the checks run against the namespace ended failed, at e2e"} {
		if !strings.Contains(out, want) {
			t.Errorf("--wait prints %q: %s", want, out)
		}
	}
	if code == 0 {
		t.Errorf("a failed run exits 1: %s %s", out, errOut)
	}
}

// ADR-0335 §4: a checks request flai serve holds until it has restarted on a
// newer flai prints its reason and exits 0, waiting for nothing.
func TestChecksRunJobHeldPrintsWhyAndExitsZero(t *testing.T) {
	root := jobProject(t)
	why := "flai serve upgrades to flai 1.116.0 once the jobs it runs end, at most 45 minutes from now, so it holds S-0007's kluster checks and queues it once it has restarted on it"
	serveKluster(t, root, "S-0007", kluster.KindChecks, func(r kluster.Request) kluster.Answer {
		return kluster.Answer{Kind: r.Kind, Story: r.Story, Held: true, Reason: why}
	})
	out, errOut, code := runKluster(t, root, false, "", "checks", "run", "S-0007", "--job", "--wait", "5s")
	if code != 0 || out != why+"\n" {
		t.Errorf("checks run --job held: exit %d %q %s", code, out, errOut)
	}
}

// S-0661 criterion 2: a namespace not deployed at the story branch's head is
// refused with flai serve's reason, saying to deploy first, and exits 1, its
// answer with --json; so is an answer from the record that did not pass.
func TestChecksRunJobRefusedWhenNotDeployedAtTheHead(t *testing.T) {
	root := jobProject(t)
	reason := "S-0007's namespace s-0007 was deployed at 89abcdef0123, not at the story branch's head 0123456789ab, so S-0007's checks have nothing deployed at its head to run against and nothing is queued: deploy it first with flai kluster deploy S-0007 --job"
	refuse := func(r kluster.Request) kluster.Answer {
		return kluster.Answer{Kind: r.Kind, Story: r.Story, Reason: reason}
	}
	serveKluster(t, root, "S-0007", kluster.KindChecks, refuse)
	out, errOut, code := runKluster(t, root, false, "", "checks", "run", "S-0007", "--job", "--wait", "5s")
	if code == 0 || !strings.Contains(errOut, reason) || out != "" {
		t.Errorf("not deployed at the head: %d %q %s", code, out, errOut)
	}
	serveKluster(t, root, "S-0007", kluster.KindChecks, refuse)
	out, errOut, code = runKluster(t, root, false, "", "checks", "run", "S-0007", "--job", "--json")
	var res map[string]map[string]any
	if code == 0 || json.Unmarshal([]byte(out), &res) != nil || res["answer"]["reason"] != reason || res["answer"]["kind"] != kluster.KindChecks {
		t.Errorf("a refusal --json prints the answer and exits 1: %d %s %s", code, out, errOut)
	}

	serveKluster(t, root, "S-0007", kluster.KindChecks, func(r kluster.Request) kluster.Answer {
		return kluster.Answer{Kind: r.Kind, Story: r.Story, Recorded: true, Commit: klusterHead, Outcome: kluster.OutcomeFailed, Log: "checks/S-0007.log"}
	})
	out, errOut, code = runKluster(t, root, false, "", "checks", "run", "S-0007", "--job")
	if code == 0 || !strings.Contains(out, "S-0007's checks is answered from its namespace's record, which failed at 0123456789ab; nothing was queued") || !strings.Contains(out, "log     checks/S-0007.log") {
		t.Errorf("an answer from the record that failed: %d %s %s", code, out, errOut)
	}
}

// S-0661 criterion 1, ADR-0292 §1: a session with a story of its own is
// refused another story's checks before any request is written, and --wait
// goes with --job alone.
func TestChecksRunJobRefusesAnotherStory(t *testing.T) {
	root := jobProject(t)
	t.Setenv("FLAI_STORY", "S-0007")
	_, errOut, code := runKluster(t, root, false, "", "checks", "run", "S-0008", "--job")
	if code == 0 || !strings.Contains(errOut, "this session works S-0007") || !strings.Contains(errOut, "nothing was asked for S-0008") {
		t.Errorf("checks run --job for another story: %d %s", code, errOut)
	}
	_, errOut, code = runKluster(t, root, false, "", "checks", "run", "S-0007", "--wait", "1m")
	if code == 0 || !strings.Contains(errOut, "--wait waits for the job flai serve runs, so it goes with --job") {
		t.Errorf("--wait without --job: %d %s", code, errOut)
	}
	if _, err := os.Stat(kluster.RequestsDir(root)); !os.IsNotExist(err) {
		t.Errorf("a refusal wrote a request: %v", err)
	}
}

// S-0661 criterion 1, ADR-0292 §5: a run that outlasts --wait is said to be
// still running, with how to read it later, and exits 0.
func TestChecksRunJobWaitRunsOut(t *testing.T) {
	root := jobProject(t)
	running := checksJob(root, true, "")
	serveKluster(t, root, "S-0007", kluster.KindChecks, queuedChecks(running, ""), running)
	out, errOut, code := runKluster(t, root, false, "", "checks", "run", "S-0007", "--job", "--wait", "100ms")
	if code != 0 || !strings.Contains(out, "It is still running after 100ms: wait for its kluster event (wait_for_events), or read it later with flai checks status S-0007") {
		t.Errorf("a run that outlasts the wait: %d %s %s", code, out, errOut)
	}
}
