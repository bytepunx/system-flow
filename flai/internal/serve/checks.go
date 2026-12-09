package serve

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/atomicfile"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/kluster"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Running checks for a story in review (S-0082, ADR-0029): the operator's
// named commands, as ChecksConfig.At resolves them at the commit the run
// checks (ADR-0353), run in order in the story's worktree,
// stopping at the first failure. One run per story of a project at a time,
// kept under the project (Checks). A run's process, and everything it
// spawned, is reachable to cancel: Detach gives each one its own process
// group, so TerminateGroup and, if it does not answer, KillGroup reach the
// whole tree, not only the direct child.

// CheckStep is one named command's own record within a run.
type CheckStep struct {
	Name    string `json:"name"`
	Command string `json:"command"` // argv[0]'s base name, not the full command
	Started string `json:"started,omitempty"`
	Ended   string `json:"ended,omitempty"`
	Exit    *int   `json:"exit,omitempty"`
}

// ChecksRun is one run of every configured check for one story.
type ChecksRun struct {
	Story   string      `json:"story"`
	Root    string      `json:"root"`
	Running bool        `json:"running"`
	PID     int         `json:"pid,omitempty"`     // of the step now running
	Current string      `json:"current,omitempty"` // its name
	Steps   []CheckStep `json:"steps"`
	// Outcome is passed, failed, timed-out, cancelled, or interrupted, once
	// Running is false: interrupted when flai serve's own stop cut the run
	// (ADR-0335 §2), cancelled for an operator's cancel.
	Outcome string `json:"outcome,omitempty"`
	Started string `json:"started"`
	Ended   string `json:"ended,omitempty"`
	Log     string `json:"log,omitempty"`
	// AskedBy is who asked for the run: the story's agent that asked flai
	// serve, flai serve for the review pass, or empty for a run from a shell
	// or the dashboard (ADR-0292 §6).
	AskedBy string `json:"asked_by,omitempty"`
	// Namespace and Commit are the kluster namespace the run ran against and
	// the commit it was deployed at, as its variables name them; empty for a
	// run with no namespace.
	Namespace string `json:"namespace,omitempty"`
	Commit    string `json:"commit,omitempty"`
}

// Checks is where one project's checks runs are kept (S-0884): each story's
// state, <story>.json, its cancel file, <story>.cancel, and the log of each
// run, <story>-<UTC stamp>.log, in the folder .flai-cache/checks of the
// project's main checkout, so that two projects one flai serve serves, each
// with a story of the same ID, run, read, and cancel their own runs. Nothing
// of a checks run is written under flai serve's own folder.
type Checks struct{ root string }

// ChecksOf is the checks runs of the project whose main checkout is root.
func ChecksOf(root string) Checks { return Checks{root: root} }

// Dir is the folder the project's checks runs are kept in.
func (c Checks) Dir() string { return filepath.Join(c.root, ".flai-cache", "checks") }

func (c Checks) statePath(story string) string  { return filepath.Join(c.Dir(), story+".json") }
func (c Checks) cancelPath(story string) string { return filepath.Join(c.Dir(), story+".cancel") }

// mkdir makes the project's checks folder, saying what to fix when it cannot.
func (c Checks) mkdir() error {
	if err := os.MkdirAll(c.Dir(), 0o700); err != nil {
		return fmt.Errorf("make the project's checks folder %s: %w; check that the project's .flai-cache is writable", c.Dir(), err)
	}
	return nil
}

// State reads the last known state of a story's checks, if any run has
// ever started in the project.
func (c Checks) State(story string) (ChecksRun, bool) {
	data, err := os.ReadFile(c.statePath(story))
	if err != nil {
		return ChecksRun{}, false
	}
	var run ChecksRun
	if json.Unmarshal(data, &run) != nil {
		return ChecksRun{}, false
	}
	return run, true
}

// writeState replaces the state of run's story in one step, so that a
// reader sees the old state or the new, never a partial one; only the run
// itself writes it.
func (c Checks) writeState(run ChecksRun) error {
	if err := c.mkdir(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(run, "", "  ")
	if err != nil {
		return err
	}
	path := c.statePath(run.Story)
	if err := atomicfile.WriteFile(path, append(data, '\n'), 0o600); err != nil {
		return fmt.Errorf("record the checks run of %s at %s: %w; check that the project's .flai-cache is writable", run.Story, path, err)
	}
	return nil
}

// Cancel asks a story's active run to stop: it touches a sentinel file the
// run itself watches for and kills its own current step on (below), then
// waits up to grace for the state file to say it is no longer running. It
// never signals a process directly: only the run's own process, which alone
// writes this story's state, ever does that, so there is nothing here for
// two processes to race over.
func (c Checks) Cancel(story string, grace time.Duration, sleep func(time.Duration)) error {
	run, ok := c.State(story)
	if !ok || !run.Running {
		return fmt.Errorf("no checks run is active for %s", story)
	}
	if err := c.mkdir(); err != nil {
		return err
	}
	if err := os.WriteFile(c.cancelPath(story), nil, 0o600); err != nil {
		return fmt.Errorf("ask the checks run of %s to stop at %s: %w; check that the project's .flai-cache is writable", story, c.cancelPath(story), err)
	}
	deadline := time.Now().Add(grace)
	for time.Now().Before(deadline) {
		if run, ok := c.State(story); ok && !run.Running {
			return nil
		}
		sleep(50 * time.Millisecond)
	}
	return fmt.Errorf("%s did not stop within %s; flai checks status %s says whether it has since", story, grace, story)
}

// Run runs every configured command in order, in the worktree, for story,
// refusing if a run is already active for it in the project. It blocks until
// the sequence ends, is cancelled, or cfg.Timeout passes, writing the state
// file as it goes so any process asking (flai checks status, flai checks
// tail, a concurrent cancel) sees it live, not only once this returns.
func (c Checks) Run(story, worktree string, cfg ChecksConfig, now func() time.Time) (ChecksRun, error) {
	return c.RunWith(context.Background(), story, worktree, cfg, nil, now)
}

// RunWith is Run with env added to each check's environment, over flai's
// own, such as a kluster namespace's variables (S-0579, ADR-0254 §8), and
// cut short when ctx ends: interrupted when flai serve's stop ended it,
// kluster.Stopped, else cancelled (checksCut). With no env each check gets
// flai's environment as it is.
func (c Checks) RunWith(ctx context.Context, story, worktree string, cfg ChecksConfig, env []string, now func() time.Time) (ChecksRun, error) {
	return c.RunIn(ctx, story, worktree, cfg, env, nil, now)
}

// RunIn is RunWith with each check run in the story's container, in, when
// in is not nil, as ChecksContainer gives it for a story whose agent runs on
// the container harness (ADR-0274, I-0295): no check's program runs on the
// host then, and a container that cannot run fails the check. With in nil
// each check runs on the host, in the worktree, as RunWith runs it.
func (c Checks) RunIn(ctx context.Context, story, worktree string, cfg ChecksConfig, env []string, in *CheckContainer, now func() time.Time) (ChecksRun, error) {
	return c.RunAs(ctx, "", story, worktree, cfg, env, in, now)
}

// RunAs is RunIn for by, who asked for the run, as its AskedBy keeps it. It
// refuses with cfg.Refused when that is set, before it looks at the commands.
func (c Checks) RunAs(ctx context.Context, by, story, worktree string, cfg ChecksConfig, env []string, in *CheckContainer, now func() time.Time) (ChecksRun, error) {
	if existing, ok := c.State(story); ok && existing.Running && Alive(existing.PID) {
		return ChecksRun{}, fmt.Errorf("a checks run for %s is already active (pid %d); flai checks status %s says more", story, existing.PID, story)
	}
	if cfg.Refused != "" {
		return ChecksRun{}, errors.New(cfg.Refused)
	}
	if len(cfg.Commands) == 0 {
		return ChecksRun{}, fmt.Errorf("no checks are named for this project; flai serve checks set, or checks: in the manifest")
	}
	if _, err := os.Stat(worktree); err != nil {
		return ChecksRun{}, fmt.Errorf("%s has no worktree at %s; open one with flai stream open %s", story, worktree, story)
	}
	cancelFile := c.cancelPath(story)
	_ = os.Remove(cancelFile) // a stale one from a run that ended on its own

	if err := c.mkdir(); err != nil {
		return ChecksRun{}, err
	}
	logPath := filepath.Join(c.Dir(), fmt.Sprintf("%s-%s.log", story, now().UTC().Format("20060102T150405Z")))
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return ChecksRun{}, fmt.Errorf("open the checks log of %s at %s: %w; check that the project's .flai-cache is writable", story, logPath, err)
	}
	defer func() { _ = logFile.Close() }()

	started := now().UTC()
	run := ChecksRun{Story: story, Root: c.root, Running: true, Started: started.Format(time.RFC3339), Log: logPath, AskedBy: by,
		Namespace: envValue(env, "FLAI_KLUSTER_NAMESPACE"), Commit: envValue(env, "FLAI_KLUSTER_COMMIT")}
	if err := c.writeState(run); err != nil {
		return ChecksRun{}, err
	}

	if run.Namespace != "" {
		fmt.Fprintf(logFile, "=== against the kluster namespace %s ===\n", run.Namespace)
	}
	if cfg.From != "" {
		fmt.Fprintf(logFile, "=== %s ===\n", cfg.From)
	}

	outcome := "passed"
	commands := cfg.Commands
	if in != nil {
		fmt.Fprintf(logFile, "=== in %s's container ===\n", story)
		// The wait for the image job is not the checks' own time, so it is
		// outside their timeout; a cancel ends it as it ends a check.
		var killedBy string
		if in, killedBy = in.ready(ctx, cancelFile, logFile); killedBy != "" {
			outcome, commands = killedBy, nil
		}
	}
	ctx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()
stepLoop:
	for i, nc := range commands {
		argv := Substitute(nc.Command, story, worktree)
		if len(argv) == 0 || strings.TrimSpace(argv[0]) == "" {
			outcome = "failed"
			run.Steps = append(run.Steps, CheckStep{Name: nc.Name, Started: now().UTC().Format(time.RFC3339), Ended: now().UTC().Format(time.RFC3339)})
			fmt.Fprintf(logFile, "=== %s: no program named ===\n", nc.Name)
			break
		}
		fmt.Fprintf(logFile, "=== %s: %s ===\n", nc.Name, strings.Join(argv, " "))
		step := CheckStep{Name: nc.Name, Command: filepath.Base(argv[0]), Started: now().UTC().Format(time.RFC3339)}
		onStart := func(pid int) {
			run.PID, run.Current = pid, nc.Name
			_ = c.writeState(run)
		}
		var exitCode *int
		var killedBy string
		var startErr error
		if in == nil {
			exitCode, killedBy, startErr = runOneCheck(ctx, cancelFile, worktree, argv, env, logFile, onStart, nil)
		} else {
			id := fmt.Sprintf("%s-%d", started.Format("20060102T150405Z"), i+1)
			exitCode, killedBy, startErr = in.run(ctx, cancelFile, c.root, story, id, worktree, argv, env, logFile, onStart)
		}
		step.Ended = now().UTC().Format(time.RFC3339)
		step.Exit = exitCode
		run.Steps = append(run.Steps, step)
		run.PID = 0
		switch {
		case startErr != nil:
			fmt.Fprintf(logFile, "=== %s: could not start: %s ===\n", nc.Name, startErr.Error())
			outcome = "failed"
			break stepLoop
		case killedBy != "":
			outcome = killedBy
			break stepLoop
		case exitCode == nil || *exitCode != 0:
			outcome = "failed"
			break stepLoop
		}
		_ = c.writeState(run)
	}

	run.Running, run.Current, run.PID = false, "", 0
	run.Outcome = outcome
	run.Ended = now().UTC().Format(time.RFC3339)
	_ = os.Remove(cancelFile)
	if err := c.writeState(run); err != nil {
		return run, err
	}
	return run, nil
}

// CheckContainer is where the checks of a story whose agent runs on the
// container harness run (ADR-0274): the container harness's host and the
// story's image, or Err, why its container cannot run, which fails each check
// rather than run it on the host. Docker stops a check's container when the
// check is cancelled or runs out of time; nil is the system's. A container
// flai serve's checks found their images missing or stale for waits, before
// its first check, for the image job that makes them (ADR-0295 §5): wait is
// that job, and again judges the image once more when it has passed.
type CheckContainer struct {
	Host   harness.Host
	Image  string
	Err    error
	Docker execx.Runner

	wait  *imageWait
	story string
	again func() *CheckContainer
}

// ChecksContainer is where story's checks run when its agent, resolved as flai
// serve starts it (ADR-0251, ADR-0261), runs on the container harness: its
// image, checked through docker as an agent's start checks it, or why it
// cannot run there, a missing image naming flai image ensure. It is nil for a
// story whose agent runs on any other harness, or that cannot be read, whose
// checks run on the host as before.
func ChecksContainer(repo *workitem.Repo, story string, cfg AgentConfig, docker execx.Runner) *CheckContainer {
	return checksContainerOf(repo, story, cfg, docker, nil, "")
}

// checksContainerOf is ChecksContainer for flai serve's checks, which, with
// jobs, ask jobs for the image job that makes the agent images the story's
// container finds missing or stale, under the project's key, rather than
// refuse a missing one; the container waits for it before its first check.
// With jobs nil it is ChecksContainer.
func checksContainerOf(repo *workitem.Repo, story string, cfg AgentConfig, docker execx.Runner, jobs *imageJobRunner, key string) *CheckContainer {
	it, err := repo.Get(story)
	if err != nil {
		return nil
	}
	agent := cfg.storyAgent(repo, it)
	if agent == nil || agent.Harness != harness.Container {
		return nil
	}
	root := mainCheckout(repo)
	made := func(host harness.Host, image string, err error) *CheckContainer {
		if err == nil && image == "" {
			err = fmt.Errorf("the container harness has no image for the inner harness %s of %s's agent: name one with flai serve agent harness container --image %s=<image>", innerOf(agent), story, innerOf(agent))
		}
		if err != nil {
			return checksContainerFailed(story, err, docker)
		}
		return &CheckContainer{Host: host, Image: image, Docker: docker}
	}
	host, image, wait, err := containerImageAsked(docker, jobs, key, root, cfg, agent)
	if err != nil || wait == nil {
		return made(host, image, err)
	}
	return &CheckContainer{Docker: docker, wait: wait, story: story, again: func() *CheckContainer {
		return made(containerImage(docker, root, cfg, agent))
	}}
}

// checksContainerFailed is the container of story's checks that cannot run,
// for err, which fails each check rather than run it on the host.
func checksContainerFailed(story string, err error, docker execx.Runner) *CheckContainer {
	return &CheckContainer{Err: fmt.Errorf("%s's agent runs in a container, so its checks run there and nothing runs on the host: %w", story, err), Docker: docker}
}

// containerImageAsked is containerImage for a close-out or the checks flai
// serve runs, which, with jobs, ask jobs for the image job that makes the
// images the container finds missing or stale, under the project's key and
// its main checkout's root, so that it joins the job a start of the project
// asked for, rather than refuse a missing one (ADR-0295 §5). It is then the
// job to wait for, after which the caller judges the image again with
// containerImage; with jobs nil, or no image to make, it is containerImage's
// host and image, or its refusal, naming flai image ensure. With the
// project's image job turned off (cfg.ImagesByHand, S-0759) it asks for none
// and refuses images missing or stale, naming flai image ensure and the
// setting (imageJudgement.byHand).
func containerImageAsked(docker execx.Runner, jobs *imageJobRunner, key, root string, cfg AgentConfig, agent *manifest.Agent) (harness.Host, string, *imageWait, error) {
	host, image, judged, err := containerImageJudged(docker, root, cfg, agent, false)
	switch {
	case err != nil:
		return harness.Host{}, "", nil, err
	case jobs != nil && len(judged.need) > 0 && cfg.ImagesByHand:
		return harness.Host{}, "", nil, judged.byHand(root, image)
	case jobs != nil && len(judged.need) > 0:
		j := jobs.request(imageNeed{Key: key, Root: root, Images: judged.need})
		return harness.Host{}, "", &imageWait{job: j, image: image, why: judged.why()}, nil
	case judged.missing != nil:
		return harness.Host{}, "", nil, judged.missing
	}
	return host, image, nil, nil
}

// ready is c once the image job it waits for, if any, has ended, writing the
// wait to out: c judged again when the job passed, and a container whose
// checks fail with the job's error, which names its cause, its step, and its
// log, when it failed. It stops waiting when ctx ends or the cancel file
// appears, and says so as the checks' outcome, cancelled or timed-out; the
// job goes on for the others that wait for it. flai serve's stop ends the
// wait interrupted.
func (c *CheckContainer) ready(ctx context.Context, cancelFile string, out io.Writer) (*CheckContainer, string) {
	if c.wait == nil {
		return c, ""
	}
	j := c.wait.job
	fmt.Fprintf(out, "=== %s: waiting for flai serve's image job %s, which makes them, its log %s ===\n", c.wait.why, j.ID(), j.Log())
	wctx, stop := context.WithCancel(ctx)
	defer stop()
	go func() {
		ticker := time.NewTicker(300 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-wctx.Done():
				return
			case <-ticker.C:
				if _, err := os.Stat(cancelFile); err == nil {
					stop()
					return
				}
			}
		}
	}()
	_, err := j.wait(wctx)
	var failed *ImageJobError
	switch {
	case err == nil:
		fmt.Fprintf(out, "=== the image job %s passed ===\n", j.ID())
		return c.again(), ""
	case errors.As(err, &failed):
		fmt.Fprintf(out, "=== the image job %s did not pass ===\n", j.ID())
		return checksContainerFailed(c.story, err, c.Docker), ""
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		fmt.Fprintf(out, "=== stopped waiting for the image job %s: %v ===\n", j.ID(), err)
		return c, "timed-out"
	case kluster.Stopped(ctx):
		fmt.Fprintf(out, "=== stopped waiting for the image job %s: %v ===\n", j.ID(), kluster.ErrServeStopped)
		return c, kluster.OutcomeInterrupted
	default:
		fmt.Fprintf(out, "=== stopped waiting for the image job %s: %v ===\n", j.ID(), err)
		return c, "cancelled"
	}
}

// run runs one check, argv, in story's container named for id, with env's
// names passed to it and their values in the docker client's environment, as
// runOneCheck runs it on the host: the docker client in its own process
// group, ended when ctx ends or the cancel file appears, after docker stop
// has stopped its container by name (ADR-0058).
func (c *CheckContainer) run(ctx context.Context, cancelFile, root, story, id, worktree string, argv, env []string, out io.Writer, onStart func(pid int)) (*int, string, error) {
	if c.Err != nil {
		return nil, "", c.Err
	}
	var names []string
	for _, kv := range env {
		if name, _, _ := strings.Cut(kv, "="); !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	cc, err := harness.ContainerCommand(harness.CommandRun{Root: root, Story: story, Purpose: "check", ID: id, Image: c.Image, Env: names, Argv: argv}, c.Host)
	if err != nil {
		return nil, "", err
	}
	docker := c.Docker
	if docker == nil {
		docker = execx.System{}
	}
	stop := func() { _, _ = docker.Run(worktree, cc.Argv[0], "stop", cc.Name) }
	return runOneCheck(ctx, cancelFile, worktree, cc.Argv, append(slices.Clone(env), cc.Env...), out, onStart, stop)
}

// runOneCheck runs one command, with env over flai's environment when there
// is any, in its own process group so cancelling it reaches anything it
// spawned. It ends the process (terminate, then kill) the moment ctx ends (a
// time limit, or flai serve stopping, as checksCut tells them apart) or the
// cancel file appears (an operator's cancel), and says which, running stop
// first when there is one; otherwise it returns the exit code.
func runOneCheck(ctx context.Context, cancelFile, dir string, argv, env []string, out io.Writer, onStart func(pid int), stop func()) (exitCode *int, killedBy string, err error) {
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	cmd.Stdout, cmd.Stderr = out, out
	Detach(cmd)
	if err := cmd.Start(); err != nil {
		return nil, "", err
	}
	pid := cmd.Process.Pid
	onStart(pid)
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	ticker := time.NewTicker(300 * time.Millisecond)
	defer ticker.Stop()
watch:
	for {
		select {
		case waitErr := <-done:
			return exitCodeOf(waitErr), "", nil
		case <-ctx.Done():
			killedBy = checksCut(ctx)
			break watch
		case <-ticker.C:
			if _, statErr := os.Stat(cancelFile); statErr == nil {
				killedBy = "cancelled"
				break watch
			}
		}
	}
	if stop != nil {
		stop()
	}
	terminateThenKill(pid)
	return exitCodeOf(<-done), killedBy, nil
}

// checksCut is how a check whose context ended ends: interrupted when flai
// serve's own stop ended it, the cause its kluster pass's context gives
// (ADR-0335 §1); timed-out when the run's time ran out first; cancelled for
// any other cancel.
func checksCut(ctx context.Context) string {
	switch {
	case kluster.Stopped(ctx):
		return kluster.OutcomeInterrupted
	case errors.Is(ctx.Err(), context.Canceled):
		return "cancelled"
	}
	return "timed-out"
}

// terminateThenKill asks the process group to stop, and forces it if it
// has not gone within a short grace period.
func terminateThenKill(pid int) {
	_ = TerminateGroup(pid)
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if !Alive(pid) {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	_ = KillGroup(pid)
}

func exitCodeOf(err error) *int {
	code := 0
	var xe *exec.ExitError
	switch {
	case errors.As(err, &xe):
		code = xe.ExitCode()
	case err != nil:
		code = -1
	}
	return &code
}

// envValue is the value env, a list of NAME=value, gives name, the last
// when it gives it twice; empty when it gives none.
func envValue(env []string, name string) string {
	value := ""
	for _, kv := range env {
		if k, v, ok := strings.Cut(kv, "="); ok && k == name {
			value = v
		}
	}
	return value
}
