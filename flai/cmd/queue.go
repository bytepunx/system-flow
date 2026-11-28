package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/mcpserver"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/preview"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// queueActions reads the host actions that gate a story's eligibility for
// the merge queue of the project whose main checkout is root, from the
// configuration this flai reads: the kluster host action, and the checks
// host action while it is on (ADR-0254 §5a).
func (a *app) queueActions(root string) (mergequeue.Actions, error) {
	k, err := a.hostActionOn(hostapi.ActionKluster, root)
	if err != nil || !k {
		return mergequeue.Actions{}, err
	}
	c, err := a.hostActionOn(hostapi.ActionChecks, root)
	return mergequeue.Actions{Kluster: true, Checks: c}, err
}

func newQueueCmd(a *app) *cobra.Command {
	c := &cobra.Command{
		Use:   "queue",
		Short: "List the stories in review the merge queue would batch, and why each other would not",
		Long: `List the stories in review that the merge queue would batch, in the order
they last entered review: the last flai verify passed at the head of the
story's branch, every acceptance criterion is ticked, no thread on the story
or its tasks is open, and no path is recorded as undoing main's change
(ADR-0155). Each other story in review follows, with every reason it is not
eligible. Then the batch under verification, its step, the suites it and its
bisection run (all, those verify_at.batch of the workflow file lists, or
none; ADR-0312), and its result, and each story's last outcome, from the
queue's state in .flai-cache/merge-queue; first, when the queue is held, who
held it and when.

The listing verifies, merges, and moves nothing (ADR-0173). flai queue add
and remove enqueue a story and take it out, and flai queue hold and resume
stop the queue building batches and let it again; flai accept takes the
story it accepts out of the queue. Under acceptance.mode pull-request the
queue does not run, because the forge's required checks gate each story
(ADR-0169), and no story is listed.`,
		Example: `  flai queue
  flai queue --json
  flai queue add S-0042
  flai queue hold`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := a.project()
			if err != nil {
				return err
			}
			act, err := a.queueActions(mainRootOf(repo))
			if err != nil {
				return err
			}
			q, err := mergequeue.ComputeWith(a.runner, repo, a.now(), act)
			if err != nil {
				return err
			}
			if a.jsonOut {
				return a.printJSON(q)
			}
			printQueue(a.out, q)
			return nil
		},
	}
	c.AddCommand(newQueueAddCmd(a), newQueueRemoveCmd(a), newQueueHoldCmd(a), newQueueResumeCmd(a))
	return c
}

func newQueueAddCmd(a *app) *cobra.Command {
	var by, verified, evidence string
	var keepRemovals, reasons []string
	c := &cobra.Command{
		Use:   "add <story>",
		Short: "Enqueue a story in review that is eligible for the merge queue",
		Long: `Enqueue a story in review in the merge queue, recorded with who enqueued it
(--by, else FLAI_AGENT, else the config's author) and when. The queue lands
each story as the one who enqueued it (ADR-0173).

Refused, and nothing changes, for a story not in review, for one not
eligible, naming every reason flai queue gives, and under acceptance.mode
pull-request, where the queue does not run. A story enqueued already keeps
its place and who enqueued it, and nothing changes.

The orchestrator enqueues a story it has verified in place of accepting it,
with --by orchestrator, while orchestration.permissions.accept_reviews is on
(ADR-0093). It gives --verified, the commit its verifier checked, and
--evidence, a file holding its evidence (- reads standard input): a Verdict:
line and one item "- <n>: <files>" per criterion, without headings. Both are
recorded with the story, and the queue lands it as the orchestrator with that
evidence. The enqueue is refused as flai accept --by orchestrator refuses the
orchestrator's acceptance: while accept_reviews is off, without either, with
evidence that cannot be read, and unless --verified is the head of the
story's branch, every criterion is ticked, every changed file is under the
story's touches, no thread on the story or its tasks is open, the evidence
names a changed file for every criterion, and the branch changes no path
Claude Code protects.

While orchestration.permissions.keep_removals is on beside accept_reviews,
the orchestrator's enqueue also keeps the removal of main's lines at a path
the story's undone record holds, with --keep-removal <path> (repeatable) and
--reason "<why>": one --reason per --keep-removal in order, or one for them
all, each on one line, as flai accept takes them (ADR-0322). Each keep is
refused, and nothing changes, while keep_removals is off, for a path the
story's narrative, wip/agents/<id>.md in the main checkout, does not name
under ## Decisions, and for a path the record does not hold. The queue
records the keeps with the story, leaves each kept path out of the story's
undone_main reason, so that a story whose every recorded path is kept is
eligible, and lands it with flai accept --batch keeping them, which writes
each under ### Removals kept in its Notes as kept by orchestrator. A path
the record gains after the enqueue is not kept.

--verified, --evidence, --keep-removal, and --reason are refused without
--by orchestrator, and under FLAI_ROLE=orchestrate any --by but orchestrator
is. The MCP tool queue_add enqueues the same way.`,
		Example: `  flai queue add S-0042
  flai queue add S-0042 --json
  flai queue add S-0042 --by orchestrator --verified 4f1c2a9 --evidence evidence.md
  flai queue add S-0042 --by orchestrator --verified 4f1c2a9 --evidence - < evidence.md
  flai queue add S-0042 --by orchestrator --verified 4f1c2a9 --evidence evidence.md --keep-removal docs/guide.md --reason "its narrative records the rewrite"`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			orchestrator := workitem.IsOrchestrator(by)
			switch {
			case os.Getenv("FLAI_ROLE") == guard.RoleOrchestrate && !orchestrator:
				given := "no --by"
				if by != "" {
					given = "--by " + by
				}
				return fmt.Errorf("rule: the orchestrator enqueues a story only as itself, so give --by %s, not %s (ADR-0093)", workitem.ActivityOrchestrator, given)
			case !orchestrator && (verified != "" || evidence != ""):
				return fmt.Errorf("rule: --verified and --evidence are the orchestrator's enqueue: give them with --by %s, or leave them out", workitem.ActivityOrchestrator)
			case !orchestrator && (len(keepRemovals) > 0 || len(reasons) > 0):
				return fmt.Errorf("rule: --keep-removal and --reason are the orchestrator's enqueue, while keep_removals is on: give them with --by %s, or leave them out and keep the removal with flai accept %s --keep-removal <path> --reason \"<why>\" (ADR-0322)", workitem.ActivityOrchestrator, workitem.CanonicalID(args[0]))
			}
			repo, err := a.project()
			if err != nil {
				return err
			}
			var ch mergequeue.Change
			if orchestrator {
				text := ""
				if evidence != "" {
					if text, err = a.readEvidence(acceptOptions{evidence: evidence, stdin: cmd.InOrStdin}); err != nil {
						return err
					}
				}
				var keep []preview.KeptRemoval
				if keep, err = keptRemovals(workitem.CanonicalID(args[0]), acceptOptions{keepRemovals: keepRemovals, reasons: reasons}); err != nil {
					return err
				}
				ch, err = mcpserver.EnqueueByOrchestrator(a.runner, repo, args[0], verified, text, keep, a.now(), a.logger())
			} else {
				ch, err = mergequeue.Add(a.runner, repo, args[0], a.movedBy(by), a.now())
			}
			if err != nil {
				return err
			}
			return a.printQueueChange(ch)
		},
	}
	c.Flags().StringVar(&by, "by", "", "who enqueues (default FLAI_AGENT, else the config's author); orchestrator for the orchestrator's enqueue under accept_reviews")
	c.Flags().StringVar(&verified, "verified", "", "with --by orchestrator: the commit its verifier checked, the story branch's head")
	c.Flags().StringVar(&evidence, "evidence", "", "with --by orchestrator: file holding its evidence, a Verdict: line and - <n>: <files> per criterion (- reads standard input)")
	c.Flags().StringArrayVar(&keepRemovals, "keep-removal", nil, "with --by orchestrator, while keep_removals is on: keep the branch's removal of the main branch's lines at this recorded path, which its narrative names under ## Decisions, with --reason (repeatable, ADR-0322)")
	c.Flags().StringArrayVar(&reasons, "reason", nil, "with --keep-removal: why the removal is kept, one per --keep-removal in order or one for all (repeatable)")
	return c
}

func newQueueRemoveCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "remove <story>",
		Short: "Take a story out of the merge queue",
		Long: `Take a story out of the merge queue. The batch under verification that holds
it is marked dropped, so that the queue does not land a story no one has
enqueued. Refused for a story not enqueued.`,
		Example: `  flai queue remove S-0042`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := a.project()
			if err != nil {
				return err
			}
			ch, err := mergequeue.Remove(repo, args[0], a.movedBy(""), a.now())
			if err != nil {
				return err
			}
			return a.printQueueChange(ch)
		},
	}
}

func newQueueHoldCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "hold",
		Short: "Hold the merge queue: it builds no batch until resumed",
		Long: `Hold the merge queue, recorded with who held it (FLAI_AGENT, else the
config's author) and when: it builds no batch until flai queue resume. The
stories enqueued keep their places. A queue held already keeps who held it
first, and nothing changes.`,
		Example: `  flai queue hold`,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := a.project()
			if err != nil {
				return err
			}
			ch, err := mergequeue.Hold(repo, a.movedBy(""), a.now())
			if err != nil {
				return err
			}
			return a.printQueueChange(ch)
		},
	}
}

func newQueueResumeCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "resume",
		Short: "Resume a held merge queue",
		Long: `Resume a held merge queue, so that it builds batches again. Who resumed it
and when are printed and logged. A queue not held is left as it is.`,
		Example: `  flai queue resume`,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := a.project()
			if err != nil {
				return err
			}
			ch, err := mergequeue.Resume(repo, a.movedBy(""), a.now())
			if err != nil {
				return err
			}
			return a.printQueueChange(ch)
		},
	}
}

// printQueueChange logs a change that wrote the queue's state and writes it
// as JSON under --json, else as a line saying what changed, or that nothing
// did and why.
func (a *app) printQueueChange(ch mergequeue.Change) error {
	if ch.Changed {
		a.logger().Info("merge queue changed", "component", "mergequeue", "action", ch.Action, "story", ch.Story, "by", ch.By)
	}
	if a.jsonOut {
		return a.printJSON(ch)
	}
	at := ch.At.Format(time.RFC3339)
	st := ch.State
	switch ch.Action {
	case mergequeue.ActionAdd:
		if e, ok := st.EnqueuedAs(ch.Story); ok && !ch.Changed {
			fmt.Fprintf(a.out, "%s is enqueued already, by %s at %s; nothing changed\n", ch.Story, e.By, e.At.UTC().Format(time.RFC3339))
			return nil
		}
		fmt.Fprintf(a.out, "%s enqueued by %s at %s, %d in the queue\n", ch.Story, ch.By, at, len(st.Enqueued))
	case mergequeue.ActionRemove:
		line := fmt.Sprintf("%s removed from the merge queue by %s at %s", ch.Story, ch.By, at)
		if st.HoldsStory(ch.Story) && st.Batch.Dropped != nil {
			line += "; the batch that holds it is dropped"
		}
		fmt.Fprintln(a.out, line)
	case mergequeue.ActionHold:
		if !ch.Changed {
			fmt.Fprintf(a.out, "merge queue held already, by %s at %s; nothing changed\n", st.HeldBy, st.HeldAt.UTC().Format(time.RFC3339))
			return nil
		}
		fmt.Fprintf(a.out, "merge queue held by %s at %s: it builds no batch until flai queue resume\n", ch.By, at)
	case mergequeue.ActionResume:
		if !ch.Changed {
			fmt.Fprintln(a.out, "merge queue is not held; nothing changed")
			return nil
		}
		fmt.Fprintf(a.out, "merge queue resumed by %s at %s\n", ch.By, at)
	}
	return nil
}

// printQueue writes q as text: the operator's hold and the preflight's,
// with each finding, the eligible stories in order, each other story in
// review with its reasons, the batch, the window the next batch fills in, in
// place of "batch: none" when there is no batch, and the outcomes; or, when
// the queue is off, the one line saying why.
func printQueue(w io.Writer, q mergequeue.Queue) {
	if q.Off {
		fmt.Fprintf(w, "merge queue off under acceptance.mode %s: %s\n", q.Mode, q.OffReason)
		return
	}
	if q.Held {
		fmt.Fprintf(w, "held by %s at %s: no batch is built until flai queue resume\n", q.HeldBy, q.HeldAt.UTC().Format(time.RFC3339))
	}
	if h := q.Preflight; h != nil {
		until := "until the main checkout is clean of these"
		if h.FlaiBehind != nil {
			until = "until a look finds the main checkout clean of these, such as once the release below is installed"
		}
		line := fmt.Sprintf("held by the preflight since %s: no batch is built %s, and the queue resumes on its own", h.Since.UTC().Format(time.RFC3339), until)
		if h.Thread != "" {
			line += "; thread " + h.Thread
		}
		fmt.Fprintln(w, line)
		for _, f := range h.Findings {
			fmt.Fprintf(w, "  %s\n", preflightLine(f))
		}
		if b := h.FlaiBehind; b != nil {
			fmt.Fprintf(w, "  the installed flai may be what finds these: %s\n", b.Message)
			if b.Newest != "" {
				fmt.Fprintf(w, "  the newest flai release in main is %s\n", b.Newest)
			}
			fmt.Fprintf(w, "  why main's flai did not settle it: %s\n", b.Why)
		}
	}
	if len(q.Eligible) == 0 && len(q.Ineligible) == 0 {
		fmt.Fprintln(w, "no story is in review")
	} else {
		fmt.Fprintf(w, "eligible (%d)\n", len(q.Eligible))
		if len(q.Eligible) == 0 {
			fmt.Fprintln(w, "  -")
		}
		for i, e := range q.Eligible {
			fmt.Fprintf(w, "  %d. %s\n", i+1, queueLine(e))
		}
		fmt.Fprintf(w, "not eligible (%d)\n", len(q.Ineligible))
		if len(q.Ineligible) == 0 {
			fmt.Fprintln(w, "  -")
		}
		for _, e := range q.Ineligible {
			fmt.Fprintf(w, "  %s\n", queueLine(e))
			for _, r := range e.Reasons {
				fmt.Fprintf(w, "       %s: %s\n", r.Kind, r.Text)
			}
		}
	}
	if q.Batch != nil || q.Window == nil {
		printBatch(w, q.Batch)
	}
	if win := q.Window; win != nil {
		fmt.Fprintf(w, "batch fills until %s: %d of %d stories (%s)\n", win.Ends.UTC().Format("15:04:05Z"), len(win.Stories), win.BatchMax, strings.Join(win.Stories, ", "))
	}
	if len(q.Outcomes) > 0 {
		fmt.Fprintln(w, "outcomes")
		for _, o := range q.Outcomes {
			line := fmt.Sprintf("  %-6s %s %s", o.Story, o.Outcome, o.At.UTC().Format(time.RFC3339))
			if o.Detail != "" {
				line += ": " + o.Detail
			}
			fmt.Fprintln(w, line)
		}
	}
}

// printBatch writes the batch under verification, its step, and the suites
// it runs (ADR-0312 §6), and, once it has them, its result, why it was
// dropped, the story its landing waits on main at (ADR-0234), and the
// stories its landing holds back with the files that hold them (ADR-0178).
func printBatch(w io.Writer, b *mergequeue.Batch) {
	if b == nil {
		fmt.Fprintln(w, "batch: none")
		return
	}
	line := fmt.Sprintf("batch: %s, step %s", strings.Join(b.Stories, ", "), b.Step)
	if b.Suites != nil {
		line += ", suites " + batchSuites(b.Suites)
	}
	fmt.Fprintln(w, line)
	if r := b.Result; r != nil {
		line := "  result: passed"
		if !r.Passed {
			line = "  result: failed"
			if r.StoppedAt != "" {
				line += " at " + r.StoppedAt
			}
		}
		line += ", finished " + r.FinishedAt.UTC().Format(time.RFC3339)
		if r.Summary != "" {
			line += ": " + r.Summary
		}
		fmt.Fprintln(w, line)
	}
	if d := b.Dropped; d != nil {
		fmt.Fprintf(w, "  dropped by %s at %s: %s\n", d.By, d.At.UTC().Format(time.RFC3339), d.Reason)
	}
	if s := b.Stalled; s != nil {
		fmt.Fprintf(w, "  landing waits on main at %s since %s: %s\n", s.Story, s.At.UTC().Format(time.RFC3339), s.Reason)
	}
	if l := b.Landing; l != nil {
		for _, h := range l.HeldBack {
			fmt.Fprintf(w, "  held back: %s, by the main checkout's uncommitted %s; free it: %s\n", h.Story, strings.Join(h.Paths, ", "), mergequeue.FreeCommand(h.Paths))
		}
	}
}

// batchSuites is the suites a batch runs on one line: all, the suites the
// workflow's verify_at.batch lists, or none for a batch that runs no suite.
func batchSuites(suites []string) string {
	if len(suites) == 0 {
		return "none"
	}
	return strings.Join(suites, ", ")
}

// preflightLine is a finding of the preflight on one line: its file and line,
// its rule, its message, and what found it.
func preflightLine(f verify.FileFinding) string {
	line := f.Path
	if f.Line > 0 {
		line += fmt.Sprintf(":%d", f.Line)
	}
	if f.Rule != "" {
		line += " " + f.Rule
	}
	if f.Message != "" {
		line += ": " + f.Message
	}
	return line + " (" + f.Tier + ")"
}

// queueLine is a story in review on one line: its ID, title, when it last
// entered review, and whether it is enqueued.
func queueLine(e mergequeue.Entry) string {
	line := fmt.Sprintf("%-6s %-46s in review since %s", e.Story, truncate(e.Title, 46), e.EnteredReview.UTC().Format(time.RFC3339))
	if e.Enqueued {
		line += " enqueued"
	}
	return line
}
