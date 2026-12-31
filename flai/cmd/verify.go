package cmd

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/buildinfo"
	"github.com/bytepunx/system-flow/flai/internal/check"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/kluster"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// exitVerifyUnusable is flai verify's exit status when it could not answer:
// a usage error, a story with no worktree, tiers the manifest does not
// declare validly, or a run stopped before it finished, kept apart from a
// failing step's 1, as flai test keeps them (S-0270).
const exitVerifyUnusable = 2

// verifyJobWait is how long flai verify --job waits for flai serve to take
// and answer its request: closeout's defaults, ten seconds each; a test
// shortens it.
var verifyJobWait = closeout.Wait{}

// newVerifyCmd runs a story's close-out steps and the tiers its branch
// selects in its worktree and answers one report (S-0270).
func newVerifyCmd(a *app) *cobra.Command {
	var record, last, syncOnly, asAcceptance, fresh, all, job bool
	var maxFindings int
	var message, over string
	var suites []string
	c := &cobra.Command{
		Use:   "verify <story>",
		Short: "Run a story's close-out steps and the tiers its branch selects, in its worktree, and answer one result",
		Long: `Verify a story before it goes to review, in its worktree under
.flai-cache/worktrees, from any checkout of the project. The steps run in
order, cheapest first, and the run stops at the first that fails; the steps
after it are not reached:

  rebase     no rebase is left unfinished in the worktree
  sync       the story's branch contains the main branch, but for commits
             that change only paths under flai's folders, the wip folder
             and the design folder's digest, analysis, and issues, that the
             branch does not change, which a note under the step names
             (ADR-0135, ADR-0342)
  narrative  the narrative's Current state and Next steps are written
  check      flai check --strict, scoped to the story, passes
  kluster    while the main checkout's system-flow.yaml has a kluster: block,
             the kluster host action is on, a deploy is named, and
             kluster.agent_namespaces is not 0, no deploy or checks run of
             the story's namespace failed at the branch's head, as its record
             says; it runs nothing, records what it read in the report, and
             --last prints it (ADR-0292 §6)
  <tier>     each test and lint tier of the worktree's system-flow.yaml that
             what the branch changed against the main branch selects, run
             with CLOSE_OUT_STORY set to the story and FLAI_ROLE=verify,
             whatever role ran flai verify, so a test that runs flai's
             writes is not refused as the orchestrator (S-0311); a tier
             that another selected tier covers is not run but listed as
             "skipped tier <name>: covered by <tier>", even after a step
             before it failed (S-0342)

The tiers are those of the suites the story's next moves need (ADR-0312
§2): the suites listed by the verify of each transition the workflow file,
design/workflows/board.md or the baseline flai carries, lets a story take
out of the state it is in. When one of them gives all, or none gives
verify, every suite's tiers run; a workflow file that gives none of verify,
runs, and verify_at reads as the baseline, whose move to review gives
verify: all, so a story in progress or in review runs every suite. When the
suites are not every suite, a line before the outcome names them, as
"suites <suite>, ...: those the moves out of the story's state need", and
--json carries them as suites. --all runs every suite's tiers.

While the merge queue can batch for the project, a tier the manifest marks
queue is left to the queue's batch, which runs it, and not run here: the
merge-queue host action is on for the project in the configuration this flai
reads, orchestration.permissions.accept_reviews is on, and acceptance is
local. Each such tier the branch selects is listed after the rest as
"queued tier <name>: left to the merge queue", the run passes without it, and
a tier that only it covers runs. A tier marked queue whose when matches one
of the story's touches, as its claim holds them (its own and its open
tasks'), or a path its branch changed runs here all the same, and the batch
runs it again: its line names the pattern and the touch or path that chose
it, as "passed tier <name> (<duration>): ran here, its when <pattern> matches
<touch or path>", and --json carries that as its step's ran_for (ADR-0233).
--all leaves no tier to the queue: every tier the branch selects runs,
of every suite (ADR-0174). When the branch selects a tier marked queue but the queue cannot
batch, a line before the notes and the outcome names those tiers and the
condition that is off, such as the host action off for the project in the
configuration this flai reads, and --json carries it as queue_off (S-0466).

When the story's last run was at the same head and base commit, and the
tiers, their commands, and those the branch selects are the same, the steps
before the tiers run again but each tier the last run passed or reused does
not, wherever it stands in their order: it is reported reused, with the time
of the run that ran it (S-0341, ADR-0342). The tiers the last run showed
failed, not reached, or queued run, in their order, and the answer lists
every tier in that order, reused or run; a tier reused after one that fails
stays reused.
After a clean rebase onto a newer main branch the head and base commit
differ, but when the branch's own change has the same patch id
(git patch-id --stable of its diff from the merge base, recorded only from a
worktree with nothing uncommitted; it leaves out the files flai writes again
at a sync, design/issues/summary.md, which differ after a rebase though the
branch's own change does not), the tiers are reused all the same, but for
each that the paths the main branch brought in between the two merge bases
select, leaving out those under flai's folders the branch does not change,
and each that covers one they select: those run again. A tier after one run
again is reused when the paths do not select it. A note under the first
reused tier, or under the first tier run again, says why (ADR-0156,
ADR-0342).
After new commits on the branch, when the head descends from the last run's
commit, the base commit is the same, neither run had anything uncommitted,
and the project's tiers are declared as they were, only the tiers whose paths
match a path changed between the two commits run again, a deleted file and
both names of a renamed one among them, and those that give no paths, each
with the command a full run gives it. The rest are reused, with the time of the run that ran them,
however many commits ago. A tier those paths select and whose covering tier
they do not runs by itself, and the covering one is reused. A note under each
tier run again names the paths that select it, and one under the first tier
reused the commit it is reused from; --json marks such a tier carried. A tier
the last run showed failed, not reached, or queued runs, as ever. A story in
a state whose entry runs something, as a lane that runs a suite, takes no
tier carried from an earlier commit, and --as-acceptance reuses none so
(ADR-0415). Any other change makes the run full; --fresh forces one.

flai verify commits nothing. The answer is a line for each step, its state
and duration, the failing step's first findings under it, at most --max
across the run, then the check's findings outside the story, which are notes
that do not fail it, and last a line as the close-out ends:
"verify: S-nnnn passed every step", or "verify: S-nnnn stopped at <step>
(<exit status or state>)", either followed by ", <tiers> left to the merge
queue" when tiers were left to it, and then by " (reused N tiers from
<time>)" when tiers were reused, the earliest run they come from. With
--json the answer is the report, with the story, the commit and base it was verified at
and the base's commit, the merge base and the branch's patch id, when it ran,
how long it took, passed, stopped_at, the
paths the branch changed, the suites it selected the tiers of when they are
not every suite, and each step's state, duration, and findings, a
reused tier's reused_from and whether it was carried, a skipped tier's covered_by, a tier left to the
merge queue as queued, the ran_for of a tier marked queue that ran here,
and the notes.

Each run's report is stored in the project's .flai-cache/verify, whether it
passes or not; --last prints the story's stored report and runs nothing, or
says there is none (null with --json), and exits 0 whatever it holds.

--sync-only runs the rebase and sync steps alone, prints and exits as a full
run does, and stores no report, so the stored one stays the last full run's.
The close-out's last check runs it after its commit. It is refused with
--last and with --record-issues.

--as-acceptance, with --sync-only, judges a branch whose sync step
finds it lacking commits of the main branch outside flai's folders as the
acceptance's verify_behind_main does, against the story's last passing
report at the worktree's head: the paths the main branch brought in since
that report's merge base, those that overlap its change set, and the tiers
of the suites the workflow's acceptance needs that they send back
(ADR-0303, ADR-0312 §3). When none is sent back the sync step passes, its
note saying the main branch moved, by how many paths, and that none sends
back a tier, and the last line is a pass. When tiers are sent back the sync
step stops, and the last line is "verify: S-nnnn stopped at sync (sends
back <tiers> for <paths>)", the tiers and the first overlapping paths. A
report that did not pass at the head, or a report or main branch that
cannot be read, stops it, naming why. The rebase step, and a stop at sync
for anything else, are as without it. A rebase and resolve job's last check
asks for it (ADR-0330). Without --sync-only, the sync step is as without it,
and a tier is reused across a rebase, with the branch's own change
unchanged, unless the paths the main branch brought in that overlap the
change set, by the same rule, select it, in place of every path it brought
in: a rebase that changed none of the story's code runs no tier again. A
rebase and resolve job's flai verify --record-issues asks for it (S-0867).
It is refused with --last and --job.

--suite <suite>, which may be given more than once, runs only the tiers of
those suites, a tier's suite key or, with none, its name, that the branch's
changes select, after the same steps before the tiers; a tier of a suite
named that only a tier of another suite covers runs itself, and no tier is
left to the merge queue. --suite all runs every suite, as no --suite does.
A suite no tier is in is refused, naming the suites there are. The
report names the suites, and is stored neither as the story's last result
nor in the record, so that a run of some suites never stands for the
close-out: --last still prints the last run of every suite. flai serve's job
for a state whose runs name suites runs it once per suite (ADR-0312 §4). It
is refused with --last, --sync-only, and --job.

--over <commit>, a commit of the main branch, has the sync step judge the
branch over that commit in place of the main branch's head: the branch must
contain it, and the trial merge with the main checkout's pending files is
onto it. A note under the step counts the commits the main branch has after
it, which the caller judges, and --json gives it as base_commit. While there
are such commits the result is stored nowhere, so that it never stands for
the close-out. Every other step is as without it. The state job of a validating lane passes the commit
its rebase ran over on each suite it runs, and judges the main branch's later
commits itself (ADR-0426). A commit git cannot read, or one the main branch
does not contain, is refused, as is --over with --last, --sync-only,
--as-acceptance, and --job.

--record-issues records the notes in design/issues of the story's worktree,
as flai check --story --record-issues does: each rule's notes in the open
issue whose title names the rule, once per story and notes. The close-out
commits them with the story.

Each run on a worktree with nothing uncommitted is kept in the record under
its commit as well. Unless --fresh, a run at a commit whose record holds a
passing verdict, with the worktree clean and the main branch at the
record's base commit or ahead of it only by commits the sync step passes
over, answers that verdict and runs nothing: its last line ends
"(answered from the record of <time> at <commit>; ran nothing)", and
--record-issues records nothing for it (ADR-0229).

--job runs nothing here: it asks flai serve for the story's close-out as a
job in its worktree, scripts/close-out.sh S-nnnn -m <message> where the
worktree has the script and flai verify --record-issues where it has none,
and prints the job's id as soon as flai serve takes the request; wait for
the job's verified event (wait_for_events), then read the result with
flai verify S-nnnn --last. A job of the story already running is answered
with its id, and a commit the record holds a passing verdict for is
answered from the record at once, starting no job. -m/--message is the
commit message the close-out commits with, and --all and --fresh go to the
job. A request flai serve does not take within ten seconds is withdrawn,
nothing runs for it, and the exit status is 2. When flai serve is not
running, or does not serve the project, run the close-out script, or
flai verify where the project has none, yourself (ADR-0229). When flai serve
runs for the project, the message names its process: ask again, and do not
run the close-out yourself (ADR-0430).

The exit status is 0 when every step passed, 1 when a step failed, and 2 when
flai verify could not answer: the story has no worktree, the manifest's tiers
are not valid, the notes could not be recorded, or the run was stopped before
it finished.`,
		Example: `  flai verify S-0270
  flai verify S-0270 --job -m "feat: [S-0270] what the story did"
  flai verify S-0270 --json
  flai verify S-0270 --record-issues
  flai verify S-0270 --fresh
  flai verify S-0270 --all
  flai verify S-0270 --suite behavior --suite smoke
  flai verify S-0270 --all --suite behavior --over 1a2b3c4
  flai verify S-0270 --last --json
  flai verify S-0270 --sync-only`,
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) != 1 {
				return &exitError{code: exitVerifyUnusable, msg: "name the story to verify: flai verify S-nnnn"}
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if maxFindings < 1 {
				return &exitError{code: exitVerifyUnusable, msg: fmt.Sprintf("--max %d is not a count of findings; give 1 or more", maxFindings)}
			}
			if last && record {
				return &exitError{code: exitVerifyUnusable, msg: "--last prints the stored result and runs nothing, so it records nothing; drop --record-issues, or --last to run the story again"}
			}
			if syncOnly && last {
				return &exitError{code: exitVerifyUnusable, msg: "--sync-only runs the rebase and sync steps and --last runs nothing; drop one of them"}
			}
			if asAcceptance && last {
				return &exitError{code: exitVerifyUnusable, msg: "--last prints the stored result and runs nothing, so it judges nothing as the acceptance does; drop --as-acceptance, or --last to run the story again"}
			}
			if syncOnly && record {
				return &exitError{code: exitVerifyUnusable, msg: "--sync-only runs no check, so it has no notes to record; drop --record-issues, or --sync-only to run every step"}
			}
			if msg := jobFlagsRefusal(job, last, syncOnly, record, message); msg != "" {
				return &exitError{code: exitVerifyUnusable, msg: msg}
			}
			if asAcceptance && job {
				return &exitError{code: exitVerifyUnusable, msg: "--job asks flai serve for the close-out, whose runs only a rebase and resolve job judges as the acceptance does; drop --as-acceptance, or --job to run here"}
			}
			named := suiteNames(suites)
			if msg := suiteFlagsRefusal(named, job, last, syncOnly); msg != "" {
				return &exitError{code: exitVerifyUnusable, msg: msg}
			}
			if cmd.Flags().Changed("over") {
				over = strings.TrimSpace(over)
				if msg := overFlagRefusal(over, job, last, syncOnly, asAcceptance); msg != "" {
					return &exitError{code: exitVerifyUnusable, msg: msg}
				}
			}
			repo, err := a.project()
			if err != nil {
				return &exitError{code: exitVerifyUnusable, msg: err.Error()}
			}
			// the story's worktree, its stored result, and wip/ are the main
			// checkout's; a worktree mounted alone has none of them (I-0219)
			if err := repo.RequireMain("flai verify"); err != nil {
				return &exitError{code: exitVerifyUnusable, msg: err.Error()}
			}
			if last {
				return a.printLastVerify(repo, args[0], maxFindings)
			}
			if job {
				return a.askCloseOut(cmd, repo, args[0], closeout.Request{Message: message, All: all, Fresh: fresh})
			}
			// the orchestrator's container reads no host action and lacks
			// the tiers' tools, so it asks flai serve (I-0256, ADR-0278)
			if !syncOnly {
				if cfg, ok := a.orchestratorInRoleContainer(repo); ok {
					return &exitError{code: exitVerifyUnusable, msg: roleContainerVerifyRefusal(cfg, args[0])}
				}
			}
			return a.verifyStory(cmd, repo, args[0], verifyOptions{record: record, syncOnly: syncOnly, asAcceptance: asAcceptance, fresh: fresh, all: all, max: maxFindings, suites: named, over: over})
		},
	}
	c.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return &exitError{code: exitVerifyUnusable, msg: err.Error()}
	})
	c.Flags().BoolVar(&record, "record-issues", false, "record the check's findings outside the story in design/issues of its worktree, once per story and findings")
	c.Flags().BoolVar(&fresh, "fresh", false, "force a full run: run every selected tier even when the last run at the same head, base, and tiers passed some")
	c.Flags().BoolVar(&all, "all", false, "leave no tier to the merge queue: run every tier the branch's changes select")
	c.Flags().BoolVar(&last, "last", false, "print the story's stored last result and run nothing")
	c.Flags().BoolVar(&syncOnly, "sync-only", false, "run only the rebase and sync steps, and store no result")
	c.Flags().BoolVar(&asAcceptance, "as-acceptance", false, "judge the main branch's new paths as the acceptance's verify_behind_main does: with --sync-only, pass a main branch that moved while they send back no tier, and name the tiers they send back; without it, reuse across a rebase every tier that the paths overlapping the story's change set do not select")
	c.Flags().IntVar(&maxFindings, "max", verify.DefaultMax, "the most findings to report across the run")
	c.Flags().BoolVar(&job, "job", false, "ask flai serve for the story's close-out as a job and print its id at once; wait for its verified event")
	c.Flags().StringVarP(&message, "message", "m", "", "with --job, the commit message the close-out commits with")
	c.Flags().StringArrayVar(&suites, "suite", nil, "run only the tiers of this suite, by a tier's suite or else its name, and store no result; repeat it for more, or give all for every suite")
	c.Flags().StringVar(&over, "over", "", "judge the branch over this commit of the main branch in place of its head: the caller judges the main branch's later commits, as a validating lane's state job does")
	return c
}

// suiteNames are the suites flai verify's --suite flags name, each trimmed,
// once each, in the order given: nil, every suite, when none is given or one
// is all (ADR-0312).
func suiteNames(flags []string) []string {
	var out []string
	for _, f := range flags {
		name := strings.TrimSpace(f)
		if name == "all" {
			return nil
		}
		if !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

// suiteFlagsRefusal is why --suite, naming suites, cannot go with the other
// flags given; "" when it can.
func suiteFlagsRefusal(suites []string, job, last, syncOnly bool) string {
	switch {
	case suites == nil:
		return ""
	case slices.Contains(suites, ""):
		return "--suite names no suite; give a suite's name, or all for every suite"
	case job:
		return "--job asks flai serve for the whole close-out, every suite, and --suite runs some suites here; drop one of them"
	case last:
		return "--last prints the stored result and runs nothing, and --suite runs some suites; drop one of them"
	case syncOnly:
		return "--sync-only runs only the rebase and sync steps, no tier, and --suite runs the tiers of some suites; drop one of them"
	}
	return ""
}

// overFlagRefusal is why --over, naming the commit over, cannot go with the
// other flags given; "" when it can.
func overFlagRefusal(over string, job, last, syncOnly, asAcceptance bool) string {
	switch {
	case over == "":
		return "--over names no commit; give the commit of the main branch the story's branch was rebased over"
	case job:
		return "--job asks flai serve for the close-out, which judges the branch over the main branch's head, and --over judges it over another commit here; drop one of them"
	case last:
		return "--last prints the stored result and runs nothing, so it judges the branch over no commit; drop --over, or --last to run the story again"
	case syncOnly:
		return "--sync-only is a close-out's last check, which judges the branch over the main branch's head, and --over judges it over another commit; drop one of them"
	case asAcceptance:
		return "--as-acceptance judges here what the main branch brought in, and --over leaves the commits after it to the caller; drop one of them"
	}
	return ""
}

// verifyOptions are flai verify's flags for a run.
type verifyOptions struct {
	record bool
	// syncOnly runs only the rebase and sync steps and stores no report
	// (ADR-0135).
	syncOnly bool
	// asAcceptance judges, with syncOnly, a main branch the branch lacks as
	// the acceptance's verify_behind_main does (ADR-0330), and, without it,
	// what main brought in across a rebase by the same rule (S-0867).
	asAcceptance bool
	// fresh runs every selected tier, reusing none from the last run.
	fresh bool
	// all leaves no tier to the merge queue (ADR-0174) and selects every
	// suite's tiers, not only those the moves out of the story's state need
	// (ADR-0312 §2).
	all bool
	max int
	// suites are the suites --suite names, whose tiers alone run, the report
	// stored nowhere; nil runs every suite (ADR-0312).
	suites []string
	// over is the commit of the main branch the sync step judges the branch
	// over; "" is the main branch's head (ADR-0426).
	over string
}

// verifyRecorded is flai verify --json with --record-issues: the report,
// and the issues its notes were recorded in, with the report's actions.
type verifyRecorded struct {
	verify.Report
	Recorded []recordedIssue  `json:"recorded"`
	Actions  []actions.Action `json:"actions,omitempty"`
}

// verifyReported is flai verify --json's report with the actions that let
// the merge queue take the tiers its queue_off says ran here (B18, ADR-0402),
// printed in place of the report alone while there are any.
type verifyReported struct {
	verify.Report
	Actions []actions.Action `json:"actions,omitempty"`
}

// verifyStory runs verify.Verify for the story in its worktree, or with
// --sync-only verify.SyncOnly, records its notes when asked, prints the
// report, and answers the exit status.
func (a *app) verifyStory(cmd *cobra.Command, repo *workitem.Repo, story string, o verifyOptions) error {
	id, worktree, err := storyWorktree(repo, story)
	if err != nil {
		return withActions(&exitError{code: exitVerifyUnusable, msg: err.Error()}, errorActions(err)...)
	}
	// queueActs turn the merge queue on, when what keeps it from batching
	// is a host action the dashboard can turn on
	var queueActs []actions.Action
	opts := verify.StoryOptions{
		Story: id, Project: repo, Worktree: worktree, Git: a.runner, Fresh: o.fresh, AsAcceptance: o.asAcceptance, Over: o.over,
		RunOptions: verify.RunOptions{Max: o.max, Now: a.now},
	}
	if o.suites != nil {
		opts.Suites, opts.NoStore = o.suites, true
	}
	if !o.all && !o.syncOnly && o.suites == nil {
		// the report says why, when the queue cannot batch, so that a
		// configuration without the host action is seen (S-0466)
		opts.QueueOff, queueActs = a.queueOffWith(mainRootOf(repo))
		opts.LeaveToQueue = opts.QueueOff == ""
		// the suites the moves out of the story's state need (ADR-0312 §2)
		if opts.Suites, err = verify.StorySuites(repo, id); err != nil {
			return &exitError{code: exitVerifyUnusable, msg: err.Error()}
		}
	}
	if !o.syncOnly {
		opts.KlusterOn, opts.ChecksOn = a.verifyKlusterActions(mainRootOf(repo))
	}
	if os.Getenv(closeout.ProgressEnv) == "1" {
		a.reportVerifyProgress(&opts)
	}
	var rep verify.Report
	stopped := false
	if o.syncOnly {
		rep, err = verify.SyncOnly(opts)
	} else {
		if opts.Tiers, err = verify.CheckoutTiersFor(worktree, a.runner, buildinfo.Version); err != nil {
			return &exitError{code: exitVerifyUnusable, msg: fmt.Sprintf("verify %s: %v", id, err)}
		}
		for _, suite := range o.suites {
			if err := verify.CheckSuite(opts.Tiers, suite); err != nil {
				return &exitError{code: exitVerifyUnusable, msg: fmt.Sprintf("verify %s: %v", id, err)}
			}
		}
		ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		rep, err = verify.Verify(ctx, opts)
		stopped = err != nil && ctx.Err() != nil
	}
	if err != nil && rep.Story == "" {
		return &exitError{code: exitVerifyUnusable, msg: err.Error()}
	}
	a.logger().Debug("story verified", "component", "cmd", "story", rep.Story, "steps", len(rep.Steps), "notes", len(rep.Notes), "passed", rep.Passed)
	var recorded []recordedIssue
	// a verdict from the record ran nothing now, and its notes were recorded
	// when it ran, by the close-out that ran it
	if o.record && !rep.FromRecord {
		// recordErr, not err, which keeps the run's error for the stopped and
		// failed cases below (I-0430)
		var recordErr error
		if recorded, recordErr = a.recordNotes(worktree, rep); recordErr != nil {
			return &exitError{code: exitVerifyUnusable, msg: recordErr.Error()}
		}
	}
	if rep.QueueOff == "" {
		// no tier ran here for the queue's sake, so there is nothing to turn on
		queueActs = nil
	}
	if a.jsonOut {
		var v any = rep
		switch {
		case o.record:
			v = verifyRecorded{Report: rep, Recorded: recorded, Actions: queueActs}
		case len(queueActs) > 0:
			v = verifyReported{Report: rep, Actions: queueActs}
		}
		if err := a.printJSON(v); err != nil {
			return err
		}
	} else {
		fmt.Fprint(a.out, verifyText(rep, recorded, stopped, o.max))
	}
	switch {
	case stopped:
		return &exitError{code: exitVerifyUnusable, msg: "the run was stopped before it finished: " + err.Error()}
	case err != nil:
		return &exitError{code: exitVerifyUnusable, msg: err.Error()}
	case !rep.Passed:
		return &exitError{code: 1}
	}
	return nil
}

// reportVerifyProgress sets opts' hooks to write a progress line to stderr
// as each step and tier of the story's run starts and ends, in the shape
// closeout reads from a job's log (S-0804), stamped with the app's clock.
// The lines are written one at a time, whole, whichever goroutine a hook is
// called from. Stdout, whose last line the close-out script reads, is left
// as it is.
func (a *app) reportVerifyProgress(opts *verify.StoryOptions) {
	story := opts.Story
	var mu sync.Mutex
	write := func(line string) {
		mu.Lock()
		defer mu.Unlock()
		fmt.Fprintln(a.errOut, line)
	}
	opts.StepStarted = func(name string) {
		write(closeout.StartedLine(closeout.SourceVerify, story, closeout.LineStep, name, a.now()))
	}
	opts.Started = func(name string) {
		write(closeout.StartedLine(closeout.SourceVerify, story, closeout.LineTier, name, a.now()))
	}
	opts.Ended = func(step verify.Step) {
		kind := closeout.LineStep
		if step.Tier {
			kind = closeout.LineTier
		}
		write(closeout.EndedLine(closeout.SourceVerify, story, kind, string(step.State), step.Name, a.now()))
	}
}

// verifyKlusterActions reports whether the kluster host action is on for the
// project whose main checkout is root, and the checks host action, in the
// configuration this flai reads, for the kluster step (ADR-0292 §6). A
// configuration that cannot be read is warned of and turns both off, which
// the step passes, as queueOff turns the merge queue off for it.
func (a *app) verifyKlusterActions(root string) (klusterOn, checksOn bool) {
	klusterOn, err := a.hostActionOn(hostapi.ActionKluster, root)
	if err == nil && klusterOn {
		checksOn, err = a.hostActionOn(hostapi.ActionChecks, root)
	}
	if err != nil {
		a.logger().Warn("configuration unreadable, so the kluster step reads no namespace", "component", "verify", "err", err.Error())
		return false, false
	}
	return klusterOn, checksOn
}

// storyWorktree is the story's canonical ID and its worktree under
// .flai-cache/worktrees, refusing an item that is not a story and a story
// that has none, the latter with Open the narrative beside the command the
// story's agent runs (B17, ADR-0402).
func storyWorktree(repo *workitem.Repo, story string) (id, worktree string, err error) {
	it, err := repo.Get(story)
	if err != nil {
		return "", "", fmt.Errorf("verify %s: %w; name a story of this project", story, err)
	}
	if it.Type != workitem.Story {
		return "", "", fmt.Errorf("verify %s: it is a %s; name a story (S-nnnn)", it.ID, it.Type)
	}
	worktree = repo.WorktreePath(it.ID)
	if st, err := os.Stat(worktree); err != nil || !st.IsDir() {
		return "", "", withActions(fmt.Errorf("verify %s: it has no worktree at %s; open it with flai stream open %s, then verify it", it.ID, worktree, it.ID), actions.OpenNarrative(it.ID))
	}
	return it.ID, worktree, nil
}

// recordNotes records the report's notes in design/issues of the story's
// worktree through flai check's recorder, as the check's findings outside
// the story they are.
func (a *app) recordNotes(worktree string, rep verify.Report) ([]recordedIssue, error) {
	wt, err := workitem.Open(worktree)
	if err != nil {
		return nil, fmt.Errorf("record the notes outside %s: open its worktree %s: %w", rep.Story, worktree, err)
	}
	res := &check.Result{Findings: make([]check.Finding, 0, len(rep.Notes))}
	for _, n := range rep.Notes {
		res.Findings = append(res.Findings, check.Finding{Level: n.Level, Rule: n.Rule, Path: n.Path, Line: n.Line, Message: n.Message, Outside: true})
	}
	return a.recordOutside(wt, res, rep.Story)
}

// printLastVerify prints the story's stored last report, or that it has
// none, and answers success whatever the report holds. The report is read
// against the head of the story's branch: after the verdict a line says when
// it is from before the head moved, and another names the close-out job
// running at another commit than the report's; --json carries them as moved
// and running, and with no report, but a job running, the story and the job
// alone (I-0384). A head, or a job's state, that cannot be read is taken as
// none, with a warning.
func (a *app) printLastVerify(repo *workitem.Repo, story string, maxNotes int) error {
	id := story
	if it, err := repo.Get(story); err == nil {
		id = it.ID
	}
	head, headErr := kluster.StoryHead(a.runner, repo.MainRoot, id)
	rep, ok, err := verify.LastReportAt(repo, id, head)
	if err != nil {
		// LastReportAt fails on the report or on the job; the report alone says which
		var repErr error
		if rep, ok, repErr = verify.LastReport(repo, id); repErr != nil {
			return &exitError{code: exitVerifyUnusable, msg: repErr.Error()}
		}
		a.logger().Warn("close-out job unreadable, so none is named as running", "component", "verify", "story", id, "err", err.Error())
		rep.Moved = ok && head != "" && rep.Commit != head
	}
	if ok && headErr != nil {
		a.logger().Warn("branch head unreadable, so the report is not judged against it", "component", "verify", "story", id, "err", headErr.Error())
	}
	if a.jsonOut {
		switch {
		case ok:
			return a.printJSON(rep)
		case rep.Running != nil:
			return a.printJSON(lastRunningOnly{Story: rep.Story, Running: rep.Running})
		}
		return a.printJSON(nil)
	}
	if !ok {
		if rep.Running != nil {
			fmt.Fprintf(a.out, "verify: %s has no stored result yet\n", id)
			fmt.Fprint(a.out, lastMovedText(rep, head))
			return nil
		}
		fmt.Fprintf(a.out, "verify: %s has no stored result; run flai verify %s\n", id, id)
		return nil
	}
	fmt.Fprintf(a.out, "last verified %s at %s against %s\n", rep.RanAt.Format(time.RFC3339), shortCommit(rep.Commit), rep.Base)
	fmt.Fprint(a.out, verifyText(rep, nil, false, maxNotes))
	fmt.Fprint(a.out, lastMovedText(rep, head))
	if rep.Kluster != nil {
		fmt.Fprint(a.out, verifyKlusterText(*rep.Kluster))
	}
	return nil
}

// lastRunningOnly is flai verify --last --json for a story with no stored
// result while its close-out job runs: the story and the job (I-0384).
type lastRunningOnly struct {
	Story   string             `json:"story"`
	Running *closeout.Progress `json:"running"`
}

// lastMovedText is what flai verify --last prints after the verdict of a
// report read against head, the head of the story's branch (I-0384): a line
// naming both commits when the report is from before the head moved, and a
// line naming the close-out job running at another commit, where, at which
// step, and since when; "" when neither applies.
func lastMovedText(rep verify.Report, head string) string {
	var b strings.Builder
	if rep.Moved {
		fmt.Fprintf(&b, "from before the head moved: this report is at %s, the head of %s is %s\n", shortCommit(rep.Commit), storygit.Branch(rep.Story), shortCommit(head))
	}
	if p := rep.Running; p != nil {
		b.WriteString("close-out running: job " + p.ID)
		if at := cmp.Or(p.Head, head); at != "" {
			b.WriteString(" at " + shortCommit(at))
		}
		if p.Step != "" {
			b.WriteString(", at its step " + p.Step)
		}
		b.WriteString(", since " + p.Started.UTC().Format(time.RFC3339) + "\n")
	}
	return b.String()
}

// verifyKlusterText is the kluster part of a stored report as flai verify
// --last prints it after the verdict: a line saying what was deployed and
// checked at the head, or why not, then the deploy's line, its commit,
// outcome, who asked, when it ended, and whether it is at the head, and the
// checks run's, its commit, outcome, log, and the same.
func verifyKlusterText(e kluster.Evidence) string {
	var b strings.Builder
	b.WriteString("kluster: " + e.Summary() + "\n")
	if d := e.Deploy; d != nil {
		fmt.Fprintf(&b, "    %s at %s: %s", d.Job, shortCommit(d.Commit), d.Said)
		if d.ExitCode != 0 {
			fmt.Fprintf(&b, " (exit %d)", d.ExitCode)
		}
		asked := "asked in a shell"
		if d.AskedBy != "" {
			asked = "asked by " + d.AskedBy
		}
		b.WriteString(", " + asked)
		if !d.EndedAt.IsZero() {
			b.WriteString(", ended " + d.EndedAt.UTC().Format(time.RFC3339))
		}
		for _, s := range d.Steps {
			if s.Name == d.FailedStep && s.Log != "" {
				b.WriteString(", log " + s.Log)
			}
		}
		b.WriteString(", " + verifyKlusterHeadText(d.Head) + "\n")
	} else {
		b.WriteString("    deploy: none recorded\n")
	}
	switch c := e.Checks; {
	case c != nil:
		fmt.Fprintf(&b, "    checks at %s: %s", shortCommit(c.Commit), c.Outcome)
		if c.Log != "" {
			b.WriteString(", log " + c.Log)
		}
		b.WriteString(", " + verifyKlusterHeadText(c.Head) + "\n")
	case e.ChecksOn:
		b.WriteString("    checks: none ended since the deploy\n")
	default:
		b.WriteString("    checks: none ended; the checks host action is off\n")
	}
	return b.String()
}

// verifyKlusterHeadText says how a record's commit stands to the head: at
// it, at it but for changes under the design, docs, and wip folders, or not,
// and why.
func verifyKlusterHeadText(j kluster.HeadJudgement) string {
	switch {
	case j.Exact:
		return "at the head"
	case j.AtHead:
		return "at the head " + shortCommit(j.Head) + " but for changes under the design, docs, and wip folders"
	}
	return "not at the head: " + j.Why
}

// verifyText is the report as flai verify prints it: a line for each step,
// its state, name, and duration, a tier's name after "tier", a reused tier's
// time of the run it comes from in place of its duration, a skipped tier's
// line naming the tier that covers it in place of a duration, after the
// duration of a tier marked queue that ran here why it was not left to the
// merge queue (ADR-0233), a passing step's
// note and the failing step's findings indented under it, then the suites the
// run selected the tiers of when they are not every suite (ADR-0312 §2), why
// the tiers marked queue ran here when the merge queue cannot batch
// (S-0466), at most maxNotes of the notes outside the story, the issues they
// were recorded in,
// and last the outcome as the close-out's last line has it.
func verifyText(rep verify.Report, recorded []recordedIssue, stopped bool, maxNotes int) string {
	var b strings.Builder
	for _, s := range rep.Steps {
		name := s.Name
		if s.Tier {
			name = "tier " + s.Name
		}
		ranFor := ""
		if s.RanFor != "" {
			ranFor = ": ran here, " + s.RanFor
		}
		switch {
		case s.State == verify.NotReached:
			fmt.Fprintf(&b, "%s %s\n", s.State, name)
		case s.State == verify.Skipped:
			fmt.Fprintf(&b, "%s %s: covered by %s\n", s.State, name, s.CoveredBy)
		case s.State == verify.Queued:
			fmt.Fprintf(&b, "%s %s: left to the merge queue\n", s.State, name)
		case s.State == verify.Reused && s.ReusedFrom != nil:
			fmt.Fprintf(&b, "%s %s (from %s)%s\n", s.State, name, s.ReusedFrom.UTC().Format(time.RFC3339), ranFor)
		default:
			fmt.Fprintf(&b, "%s %s (%s)%s\n", s.State, name, s.Duration, ranFor)
		}
		if s.Note != "" {
			b.WriteString("    " + strings.Join(strings.Fields(s.Note), " ") + "\n")
		}
		b.WriteString(verify.StepFindings(s, "    "))
	}
	if rep.Suites != nil {
		fmt.Fprintf(&b, "suites %s: those the moves out of the story's state need\n", strings.Join(rep.Suites, ", "))
	}
	if rep.QueueOff != "" {
		b.WriteString(strings.Join(strings.Fields(rep.QueueOff), " ") + "\n")
	}
	if len(rep.Notes) > 0 {
		fmt.Fprintf(&b, "outside %s, notes that do not fail it:\n", rep.Story)
		for _, n := range rep.Notes[:min(maxNotes, len(rep.Notes))] {
			b.WriteString("    " + noteText(n) + "\n")
		}
		if left := len(rep.Notes) - maxNotes; left > 0 {
			fmt.Fprintf(&b, "    … %d more notes left out\n", left)
		}
	}
	for _, r := range recorded {
		fmt.Fprintf(&b, "recorded %s outside %s in %s (%s)\n", r.Rule, rep.Story, r.Issue, r.describe())
	}
	b.WriteString(verifyOutcome(rep, stopped) + "\n")
	return b.String()
}

// noteText is a note as flai check prints a finding: path:line: level:
// rule: message, the message on one line.
func noteText(n verify.Note) string {
	loc := ""
	if n.Path != "" {
		loc = n.Path + ":" + strconv.Itoa(n.Line) + ": "
	}
	return loc + n.Level + ": " + n.Rule + ": " + strings.Join(strings.Fields(n.Message), " ")
}

// verifyOutcome is the report's last line, in the close-out's form: the
// story passed every step, or the step it stopped at and why, then the tiers
// it left to the merge queue, if any, the tiers it reused and the earliest
// run they come from, if any, which the close-out reads from the line's end,
// and last, for a verdict from the record, that it came from the record, when
// that run was, and that nothing ran (ADR-0229).
func verifyOutcome(rep verify.Report, stopped bool) string {
	line := verifyResult(rep, stopped) + queuedText(rep) + reusedText(rep)
	if text := rep.RecordText(); text != "" {
		line += " (" + text + ")"
	}
	return line
}

// queuedText is ", <tiers> left to the merge queue" for a report that left
// tiers to the queue, named in the order it lists them (ADR-0174); "" for
// one that left none.
func queuedText(rep verify.Report) string {
	var names []string
	for _, s := range rep.Steps {
		if s.State == verify.Queued {
			names = append(names, s.Name)
		}
	}
	switch len(names) {
	case 0:
		return ""
	case 1:
		return ", " + names[0] + " left to the merge queue"
	}
	return ", " + strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1] + " left to the merge queue"
}

// queueBatches reports whether the merge queue can batch for the project
// whose main checkout is root, as flai serve builds a batch (ADR-0174): the
// merge-queue host action is on for it in the configuration this flai reads,
// and the main checkout's manifest lets the queue run. A configuration that
// is missing turns nothing on and is not created; one or a manifest that
// cannot be read is warned of and turns nothing on, so every tier runs.
func (a *app) queueBatches(root string) bool {
	return a.queueOff(root) == ""
}

// queueOff is why the merge queue cannot batch for the project whose main
// checkout is root, the condition queueBatches finds off and what turns it
// on, so that flai verify can say why it runs the tiers marked queue
// (S-0466); "" while the queue can batch.
func (a *app) queueOff(root string) string {
	why, _ := a.queueOffWith(root)
	return why
}

// queueOffWith is queueOff's why, with the actions that let the queue batch
// when a button can: Turn on for the merge-queue host action while it is off
// (B18, ADR-0402). The rest carry none: a configuration or project that
// cannot be read is fixed on the host, pull-request acceptance and
// accept_reviews are the project's choices, and the validating lane is the
// workflow's design, under which the approvals NoBatchInLane names are the
// queue's own to offer (mergequeue.NoBatchActions), not a step of the story
// verified.
func (a *app) queueOffWith(root string) (string, []actions.Action) {
	path := config.ResolvePath(a.configPath)
	on, err := a.hostActionOn(hostapi.ActionMergeQueue, root)
	if err != nil {
		a.logger().Warn("configuration unreadable, so no tier is left to the merge queue", "component", "verify", "err", err.Error())
		return fmt.Sprintf("the configuration %s cannot be read: %v", path, err), nil
	}
	if !on {
		return fmt.Sprintf("the %s host action is off for %s in the configuration %s; turn it on there with %s in a shell on the host, or run flai with --config naming the configuration flai serve reads", hostapi.ActionMergeQueue, root, path, hostapi.EnableCommand(hostapi.ActionMergeQueue)),
			[]actions.Action{actions.TurnOn(hostapi.ActionMergeQueue)}
	}
	repo, err := workitem.Open(root)
	if err != nil {
		a.logger().Warn("project unreadable, so no tier is left to the merge queue", "component", "verify", "root", root, "err", err.Error())
		return fmt.Sprintf("the project at %s cannot be read: %v", root, err), nil
	}
	switch {
	case repo.Manifest.Acceptance.PullRequest():
		return "acceptance.mode is pull-request, under which the merge queue does not run (ADR-0173)", nil
	case !mergequeue.Batches(true, repo.Manifest, workflow.Baseline()):
		return "orchestration.permissions.accept_reviews is off in the main checkout's system-flow.yaml", nil
	}
	if lane, ok := repo.Flow().Lane(workflow.TypeStory); ok {
		return mergequeue.NoBatchInLane(lane), nil
	}
	return "", nil
}

// orchestratorInRoleContainer reports whether this flai runs as the
// orchestrator with the configuration it reads, --config or FLAI_CONFIG,
// inside the project's role cache folders, <main checkout>/.flai-cache/agents,
// as a role's container gives it (ADR-0247), and that configuration's path.
// No host action can be read there: hostActionOn would find every one off,
// so the orchestrator's acceptance and a verify that runs tiers refuse in
// place of acting on that (I-0256, ADR-0278).
func (a *app) orchestratorInRoleContainer(repo *workitem.Repo) (string, bool) {
	if os.Getenv("FLAI_ROLE") != guard.RoleOrchestrate {
		return "", false
	}
	return a.configInAgentCache(repo, "")
}

// storyInContainer reports whether this flai runs in a story's agent
// container: FLAI_STORY names the story, and the configuration it reads lies
// in that story's cache folder, <main checkout>/.flai-cache/agents/<story>, as
// the container gives it (harness.ContainerCache), and that story. The main
// checkout's .git is mounted read-only there (ADR-0246), though its
// system-flow.yaml is mounted too (ADR-0253), so Repo.RequireMain lets
// commands through that write to it (I-0272).
func (a *app) storyInContainer(repo *workitem.Repo) (string, bool) {
	story := os.Getenv("FLAI_STORY")
	if story == "" {
		return "", false
	}
	_, ok := a.configInAgentCache(repo, story)
	return story, ok
}

// configInAgentCache returns the configuration this flai reads, --config or
// FLAI_CONFIG, and whether it lies in the cache folder that the container of
// subject, a story's ID or a role, mounts under the main checkout's
// .flai-cache/agents, or in any of those folders when subject is empty.
func (a *app) configInAgentCache(repo *workitem.Repo, subject string) (string, bool) {
	path := config.ResolvePath(a.configPath)
	return path, pathWithin(filepath.Join(repo.CacheDir(), "agents", subject), path)
}

// refuseSyncInStoryContainer is the refusal of what, flai stream sync or
// flai task done, in a story's agent container, before any git call: its
// rebase and trial merge write to the main checkout's .git, which is
// read-only there, and the MCP tools task_done and verify sync on the host
// instead (I-0272, ADR-0274). Nil outside such a container.
func (a *app) refuseSyncInStoryContainer(repo *workitem.Repo, what string) error {
	story, ok := a.storyInContainer(repo)
	if !ok {
		return nil
	}
	return fmt.Errorf("rule: %s cannot run in %s's agent container: the main checkout's .git is mounted read-only there (ADR-0246), so no rebase or trial merge can be written; close the task with the MCP tool task_done, which closes a task and syncs on the host, or run the story's close-out with the MCP tool verify, which syncs on the host (ADR-0274)", what, story)
}

// pathWithin reports whether path lies below dir, as each is named or with
// the symbolic links of both resolved: git answers a main checkout's resolved
// path, and the other path may be named through a link, as below macOS's
// /var (S-0928).
func pathWithin(dir, path string) bool {
	if namedWithin(dir, path) {
		return true
	}
	realDir, dirErr := filepath.EvalSymlinks(dir)
	realPath, pathErr := filepath.EvalSymlinks(path)
	return dirErr == nil && pathErr == nil && namedWithin(realDir, realPath)
}

// namedWithin reports whether path lies below dir, both made absolute and
// clean, so that neither a sibling sharing dir's prefix nor a path that
// climbs out with .. counts.
func namedWithin(dir, path string) bool {
	d, err := filepath.Abs(dir)
	if err != nil {
		return false
	}
	p, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(d, p)
	if err != nil {
		return false
	}
	return rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

// roleContainerVerifyRefusal is flai verify's refusal to run story's tiers
// as the orchestrator in a role's container, whose configuration is cfg.
func roleContainerVerifyRefusal(cfg, story string) string {
	return fmt.Sprintf("the host's actions cannot be read in a role's container (its configuration is %s), so flai verify %s cannot tell which tiers the merge queue runs, and the container lacks the tiers' tools: ask flai serve for the close-out with the MCP tool verify, or flai verify %s --job, read the verdict with flai verify %s --last, and accept with the MCP tool accept, which runs on the host (ADR-0278)", cfg, story, story, story)
}

// hostActionOn reports whether a host action is on for the project at root
// in the configuration this flai reads, without creating it: a missing one
// turns nothing on.
func (a *app) hostActionOn(action, root string) (bool, error) {
	path := config.ResolvePath(a.configPath)
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read the configuration %s: %w", path, err)
	}
	cfg, err := config.Parse(data)
	if err != nil {
		return false, fmt.Errorf("parse the configuration %s: %w; fix it, or run with --config naming another", path, err)
	}
	return cfg.ActionEnabled(action, root), nil
}

// verifyResult is the last line's outcome: the story passed every step, or
// the step it stopped at and why, for a sync step that judged main as the
// acceptance does the tiers it sends back and for which paths (ADR-0330).
func verifyResult(rep verify.Report, stopped bool) string {
	if rep.Passed && !stopped {
		return fmt.Sprintf("verify: %s passed every step", rep.Story)
	}
	step, reason := rep.StoppedAt, "failed"
	if step == verify.StepSync && rep.SentBack != "" && !stopped {
		return fmt.Sprintf("verify: %s stopped at %s (%s)", rep.Story, step, rep.SentBack)
	}
	for _, s := range rep.Steps {
		if s.Name != rep.StoppedAt {
			continue
		}
		if s.ExitCode != nil && *s.ExitCode != 0 {
			reason = "exit " + strconv.Itoa(*s.ExitCode)
		}
		break
	}
	if stopped {
		reason = "interrupted"
	}
	if step == "" {
		step = "an unfinished step"
	}
	return fmt.Sprintf("verify: %s stopped at %s (%s)", rep.Story, step, reason)
}

// reusedText is " (reused N tiers from <time>)" for a report that reused
// tiers, the time the earliest run they come from began, in UTC; "" for one
// that ran every tier it reached.
func reusedText(rep verify.Report) string {
	n, from := rep.Reused()
	if n == 0 {
		return ""
	}
	tiers := "tiers"
	if n == 1 {
		tiers = "tier"
	}
	if from.IsZero() {
		return fmt.Sprintf(" (reused %d %s)", n, tiers)
	}
	return fmt.Sprintf(" (reused %d %s from %s)", n, tiers, from.UTC().Format(time.RFC3339))
}

// shortCommit is a commit's first seven characters, as git abbreviates it.
func shortCommit(commit string) string {
	if len(commit) > 7 {
		return commit[:7]
	}
	return commit
}

// jobFlagsRefusal is why flai verify's flags cannot go together with --job,
// or -m/--message without it; "" when they can.
func jobFlagsRefusal(job, last, syncOnly, record bool, message string) string {
	switch {
	case !job && message != "":
		return "--message is the commit message of the close-out job, so it goes with --job; add --job, or drop --message"
	case job && last:
		return "--job asks flai serve for a close-out and --last prints the stored result; drop one of them"
	case job && syncOnly:
		return "--job asks flai serve for the whole close-out and --sync-only runs only the rebase and sync steps here; drop one of them"
	case job && record:
		return "--job's close-out records the notes outside the story itself; drop --record-issues"
	}
	return ""
}

// askCloseOut asks flai serve for the story's close-out as a job (ADR-0229)
// and prints its answer: the job it started, or the one of the story that
// runs, with where to wait and read; the verdict the record holds, as a
// verify that passed or stopped answers it; why flai serve holds it until it
// has restarted, as a job started (ADR-0320); or why it ran nothing, as an
// unusable verify.
func (a *app) askCloseOut(cmd *cobra.Command, repo *workitem.Repo, story string, req closeout.Request) error {
	id, _, err := storyWorktree(repo, story)
	if err != nil {
		return withActions(&exitError{code: exitVerifyUnusable, msg: err.Error()}, errorActions(err)...)
	}
	req.Story, req.By = id, a.writer()
	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ans, err := closeout.Ask(ctx, repo.CacheDir(), req, a.servingWait(repo, verifyJobWait))
	if err != nil {
		var busy *closeout.ServeBusyError
		if errors.Is(err, context.Canceled) || errors.Is(err, closeout.ErrServeNotTaking) || errors.As(err, &busy) {
			return &exitError{code: exitVerifyUnusable, msg: err.Error()}
		}
		return &exitError{code: exitVerifyUnusable, msg: fmt.Sprintf("ask flai serve for %s's close-out: %v", id, err)}
	}
	a.logger().Debug("close-out asked", "component", "cmd", "story", id, "job_id", ans.Job, "started", ans.Started, "recorded", ans.Recorded, "held", ans.Held, "refused", ans.Refused())
	if a.jsonOut {
		if err := a.printJSON(ans); err != nil {
			return err
		}
	} else if !ans.Refused() {
		fmt.Fprintln(a.out, closeOutAnswerText(ans))
	}
	switch {
	case ans.Refused():
		msg := ans.Reason
		if a.jsonOut {
			msg = ""
		}
		// the JSON answer printed above carries ans.Actions already; the
		// fatal event of the words carries them too
		return withActions(&exitError{code: exitVerifyUnusable, msg: msg}, ans.Actions...)
	case ans.Recorded && ans.Verdict != closeout.VerdictPassed:
		return &exitError{code: 1}
	}
	return nil
}

// servingWait is w, told whether flai serve runs for repo's project when it
// did not take a close-out request in time.
func (a *app) servingWait(repo *workitem.Repo, w closeout.Wait) closeout.Wait {
	root := mainRootOf(repo)
	w.Serving = func() (int, bool) { return a.serves(root) }
	return w
}

// serves says whether flai serve runs on this host for the project whose main
// checkout is root, and its PID, by the state beside the configuration this
// command reads.
func (a *app) serves(root string) (pid int, ok bool) {
	return a.serveDir().Serves(root, a.now())
}

// closeOutAnswerText is flai serve's answer to a close-out request as flai
// verify --job prints it: the job it started or found running, what to wait
// for, and where its output is; the verdict the record holds; or why it
// holds the request until it has restarted.
func closeOutAnswerText(ans closeout.Answer) string {
	if ans.Held {
		return ans.Reason
	}
	if ans.Recorded {
		verdict := ans.Verdict
		if ans.StoppedAt != "" {
			verdict += " at " + ans.StoppedAt
		}
		return fmt.Sprintf("%s %s from the record of %s at %s; ran nothing", ans.Story, verdict, ans.RanAt.UTC().Format(time.RFC3339), shortCommit(ans.Commit))
	}
	state := "started"
	if ans.Running() {
		state = "is already running"
	}
	return fmt.Sprintf("close-out job %s %s for %s: wait for its verified event (wait_for_events), then read it with flai verify %s --last; its output is in %s", ans.Job, state, ans.Story, ans.Story, ans.Log)
}
