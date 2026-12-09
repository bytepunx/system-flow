package cmd

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/kluster"
	"github.com/bytepunx/system-flow/flai/internal/serve"
)

// flai checks: running the operator's named commands for a story in review,
// in the story's worktree, and reporting the outcome (S-0082, ADR-0029).

func newChecksCmd(a *app) *cobra.Command {
	c := &cobra.Command{
		Use:   "checks",
		Short: "Run, watch, and cancel checks for a story in review",
		Args:  cobra.NoArgs,
	}
	c.AddCommand(newChecksRunCmd(a), newChecksStatusCmd(a), newChecksCancelCmd(a), newChecksTailCmd(a))
	return c
}

func newChecksRunCmd(a *app) *cobra.Command {
	var job klusterJobFlags
	c := &cobra.Command{
		Use:   "run <story-id>",
		Short: "Run every named check, in order, in the story's worktree, or with --job ask flai serve to run them against the story's namespace",
		Long: `Runs each check named in flai serve checks set, or, when it names none, the
manifest's checks:, in order, in the story's worktree, stopping at the
first to fail. Bounded by the configured time limit (flai serve checks
timeout); flai checks cancel stops it early. This blocks until the run
ends, real minutes, not seconds; the outcome and duration stay with the
story (flai checks status) until it is accepted. A run, its state and its
log, is kept under the project's .flai-cache/checks, so flai checks status,
tail, and cancel read the run of the project they run in.

` + checksJobHelp,
		Example: `  flai checks run S-0578
  flai checks run S-0578 --job
  flai checks run S-0578 --job --wait 10m
  flai checks run S-0578 --job --wait 10m --json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if job.job || job.wait != 0 {
				return a.askKlusterJob(cmd, kluster.KindChecks, args[0], job)
			}
			return a.runChecksRun(args[0])
		},
	}
	addKlusterJobFlags(c, &job)
	return c
}

// checksJobHelp is the part of flai checks run's help that says what --job,
// --wait, and --json with them do (ADR-0292 §1, §2).
const checksJobHelp = `With --job it runs nothing here: it asks flai serve to run the checks
against the story's kluster namespace as it is deployed, at the story
branch's head, with the namespace's variables, as a job (ADR-0292), and is
how a story's agent asks for its own story alone: FLAI_STORY, else the story
in an agent name of the form agent-S-nnnn. A session with a story of its own
is refused another before anything is asked; with neither, as in the
operator's shell, the story given is asked for. On the host it writes a
request under .flai-cache/kluster/requests. In a story's container, where
the main checkout's .flai-cache/kluster is absent, it writes the request
under the story's agent cache folder,
.flai-cache/agents/S-nnnn/kluster-requests (ADR-0327). It waits at most ten
seconds for flai serve to take it, and prints the answer: the job's id and
the jobs ahead of it, and whether this request queued it or found a job of
the story already queued or running, which queues nothing again, and where
the log goes; or, for a
story in review, the record's checks run, its commit, outcome, and log, with
nothing queued. A refusal prints flai serve's reason and exits 1: while the
namespace is not deployed at the story branch's head with a deploy that
passed, saying to deploy it first with flai kluster deploy S-nnnn --job;
while the checks host action or the kluster host action is off; with no
checks named or no kluster.deploy set; with uncommitted changes in the
worktree; or for a story not in progress. A request no flai serve takes is
withdrawn, and flai says flai serve is not running and exits 1.

--wait <duration> (default 0, with --job only) then waits that long for the
run to end and prints its outcome (passed, failed, refused, or interrupted),
the commit checked, the namespace, each check's name, outcome, exit code,
and log, the run's log, the check it failed at with its exit code, and its
error; it exits 1 unless the run passed. It reads the run's state from the
folder it wrote the request in. A run that outlasts the wait is said to be
still queued or running, and flai exits 0: read it later with flai checks
status S-nnnn, or hold wait_for_events for its kluster event,
which reports the outcome, the failed check, its exit code, and the log.
Interrupting the wait exits 1 and leaves the run to flai serve.

--json with --job prints one object: answer, flai serve's answer (job, kind,
story, ahead, started, recorded, commit, outcome, log, and reason); and with
--wait, job, the job's state (id, kind, story, by, namespace, queued_at,
started_at, ended_at, commit, outcome, failed_step, exit_code, error, log,
and checks: its outcome, commit, log, and each check's name, outcome,
exit_code, and log), and ended, whether it ended within the wait.`

// printJobChecks writes the checks run a kluster job ran against its
// story's namespace: its outcome, the commit checked, its log, and each
// check's name, outcome, exit code, and log.
func printJobChecks(w io.Writer, r kluster.ChecksResult) {
	line := "  checks  " + r.Outcome
	if r.Commit != "" {
		line += " at " + short12(r.Commit)
	}
	if r.Log != "" {
		line += ", log " + r.Log
	}
	fmt.Fprintln(w, line)
	for _, c := range r.Checks {
		line := fmt.Sprintf("    %-8s %s", c.Name, c.Outcome)
		if c.ExitCode == nil {
			line += ", did not start"
		} else {
			line += fmt.Sprintf(", exit code %d", *c.ExitCode)
		}
		if c.Log != "" {
			line += ", log " + c.Log
		}
		fmt.Fprintln(w, line)
	}
}

func (a *app) runChecksRun(story string) error {
	if !serve.StoryID.MatchString(story) {
		return fmt.Errorf("%q is not a story's ID", story)
	}
	repo, err := a.project()
	if err != nil {
		return err
	}
	// a story deployed into its kluster namespace at its head is checked
	// against it, with the namespace's variables (S-0579, ADR-0254 §8)
	ns, env, err := serve.KlusterEnv(repo, story, a.runner, a.host().Enabled)
	if err != nil {
		return err
	}
	// the commands and timeout of the commit the run checks: the one its
	// namespace was deployed at, else the worktree's head (ADR-0353 §1)
	cfg, err := a.storyChecks(repo, story, serve.RunCommit(env))
	if err != nil {
		return err
	}
	if env != nil {
		fmt.Fprintf(a.errOut, "%s: checks run against its kluster namespace %s\n", story, ns)
	}
	// a story whose agent runs in a container is checked in it (ADR-0274)
	in := serve.ChecksContainer(repo, story, a.agentConfig(mainRootOf(repo)), a.runner)
	if in != nil {
		fmt.Fprintf(a.errOut, "%s: checks run in its agent's container\n", story)
	}
	worktree := repo.WorktreePath(story)
	run, err := serve.ChecksOf(mainRootOf(repo)).RunIn(context.Background(), story, worktree, cfg, env, in, a.now)
	if err != nil {
		return err
	}
	return a.printChecksRun(run)
}

func newChecksStatusCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "status <story-id>",
		Short: "The current or last run for a story: which check, pass or fail so far, outcome and duration once ended",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			checks, err := a.projectChecks()
			if err != nil {
				return err
			}
			run, ok := checks.State(args[0])
			if !ok {
				run = serve.ChecksRun{Story: args[0]}
			}
			return a.printChecksRun(run)
		},
	}
}

func newChecksCancelCmd(a *app) *cobra.Command {
	var grace int
	c := &cobra.Command{
		Use:   "cancel <story-id>",
		Short: "Stop an active run: terminate, then, if it has not gone, kill",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			checks, err := a.projectChecks()
			if err != nil {
				return err
			}
			d := time.Duration(grace) * time.Second
			if err := checks.Cancel(args[0], d, a.sleep); err != nil {
				return err
			}
			run, _ := checks.State(args[0])
			return a.printChecksRun(run)
		},
	}
	c.Flags().IntVar(&grace, "grace-seconds", 10, "how long to wait for the run to stop before giving up on reporting it (the kill itself has its own, shorter grace period)")
	return c
}

// projectChecks is the checks runs of the project flai runs in, kept under
// its main checkout's .flai-cache, so that a story ID another project shares
// never reaches this project's run (S-0884).
func (a *app) projectChecks() (serve.Checks, error) {
	repo, err := a.project()
	if err != nil {
		return serve.Checks{}, err
	}
	return serve.ChecksOf(mainRootOf(repo)), nil
}

func (a *app) printChecksRun(run serve.ChecksRun) error {
	if a.jsonOut {
		return a.printJSON(run)
	}
	if run.Started == "" {
		fmt.Fprintf(a.out, "%s: no checks have run\n", run.Story)
		return nil
	}
	if run.Running {
		fmt.Fprintf(a.out, "%s: running %s (pid %d), started %s\n", run.Story, run.Current, run.PID, run.Started)
	} else {
		fmt.Fprintf(a.out, "%s: %s, started %s, ended %s\n", run.Story, run.Outcome, run.Started, run.Ended)
	}
	for _, s := range run.Steps {
		state := "ok"
		if s.Exit == nil {
			state = "did not start"
		} else if *s.Exit != 0 {
			state = fmt.Sprintf("exit %d", *s.Exit)
		}
		fmt.Fprintf(a.out, "  %s (%s): %s\n", s.Name, s.Command, state)
	}
	return nil
}

func newChecksTailCmd(a *app) *cobra.Command {
	var from, wait int
	c := &cobra.Command{
		Use:   "tail <story-id>",
		Short: "New output since --from, waiting for more while the run is active",
		Long: `Reads the run's log from --from, an offset in bytes into the file (0 for the
start), and prints each new complete line as it is found. While the run is
still active it polls for up to --wait seconds for more before returning;
the answer's offset is where to --from next time. Meant to be called in a
loop for as long as the review page (or a shell) wants to keep watching.`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return a.runChecksTail(args[0], int64(from), time.Duration(wait)*time.Second)
		},
	}
	c.Flags().IntVar(&from, "from", 0, "byte offset into the log to read from")
	c.Flags().IntVar(&wait, "wait", 20, "seconds to wait for more output while the run is active")
	return c
}

func (a *app) runChecksTail(story string, from int64, wait time.Duration) error {
	checks, err := a.projectChecks()
	if err != nil {
		return err
	}
	deadline := a.now().Add(wait)
	for {
		run, _ := checks.State(story)
		next, err := a.tailOnce(run.Log, from)
		if err != nil {
			return err
		}
		from = next
		// with --wait 0 it answers at once, whatever the clock says
		if !run.Running || !a.now().Before(deadline) {
			if a.jsonOut {
				return a.printJSON(map[string]any{"offset": from, "running": run.Running, "outcome": run.Outcome})
			}
			fmt.Fprintf(a.errOut, "offset %d, running %v\n", from, run.Running)
			return nil
		}
		a.sleep(500 * time.Millisecond)
	}
}

// tailOnce prints, as log events (so a host action with progress: true
// streams them with no new transport, S-0081's lesson reused), every
// complete line found from offset to the end of the log, and returns the
// new offset: the start of whatever incomplete line, if any, is left.
func (a *app) tailOnce(logPath string, from int64) (int64, error) {
	if logPath == "" {
		return from, nil
	}
	f, err := os.Open(logPath)
	if err != nil {
		if os.IsNotExist(err) {
			return from, nil
		}
		return from, err
	}
	defer func() { _ = f.Close() }()
	if _, err := f.Seek(from, 0); err != nil {
		return from, err
	}
	r := bufio.NewReader(f)
	offset := from
	for {
		line, err := r.ReadString('\n')
		if line != "" && strings.HasSuffix(line, "\n") {
			a.logger().Info("line", "component", "checks", "text", strings.TrimSuffix(line, "\n"))
			offset += int64(len(line))
		}
		if err != nil {
			break // EOF, or an incomplete last line: leave offset before it
		}
	}
	return offset, nil
}
