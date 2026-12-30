package cmd

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/mcpserver"
	"github.com/bytepunx/system-flow/flai/internal/sendback"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

func newMoveCmd(a *app) *cobra.Command {
	var reason, by string
	var dryRun bool
	var accept acceptOptions
	c := &cobra.Command{
		Use:   "move <id> <state>",
		Short: "Transition a work item, enforcing the workflow rules",
		Long: `Move an item to a new state. States: ` + strings.Join(workitem.States, ", ") + `.

Rules from design/system/workflow.md are enforced: a story needs acceptance
criteria before ready, and at least one task and no open question in its
narrative before review; children must be closed before done; cancelling or
sending review back needs --reason. WIP limit breaches warn, and so does a
story moved to ready while a story it names in after: is not done: it waits
there until that one is (ADR-0279).

A draft story, one an agent wrote (S-0199), is refused to ready until it is
finalized: flai edit --no-draft finalizes it, and so does this move with
--yes, which finalizes it as it goes to ready.

The orchestrator (FLAI_ROLE=orchestrate) moves to ready only a story that
flai promote --candidates lists, and only while the ready column is under its
WIP limit; any other move to ready it makes is refused with the reason
(S-0219).

An item also moves back one column: ready to backlog, in-progress to ready,
review to in-progress, cancelled to backlog, the last only while its parent
is not cancelled (ADR-0055). Done is final.

A story's move along the transition with the send-back effect, review to
in-progress on the baseline, by anyone but flai and the story's own agent
opens the send back's thread by flai with the reason, or writes on the one
still open (I-0397). flai serve starts the story's agent on it, and the
story's move back to review resolves it. --json returns its ID as
sent_back_thread.

The move to review also needs every thread on the story, on its tasks, or on
its narrative resolved, save those the move resolves itself, by the rule
no-open-question (ADR-0410). A thread open, or answered and not resolved,
refuses the move, naming each thread, its title, and whom it awaits, and so
does a thread file that cannot be read. A thread that awaits the operator
keeps the story in progress until they resolve it.

A story's move from in-progress to review, from a state of the active kind
to one of the waiting kind, resolves every answered thread its agent opened
on it or its tasks, all or none, with the reason "<answered by ...> and
carried out; resolved at S-nnnn's move to review" (ADR-0403). A thread is
answered when its newest entry, past flai's own notices, is a plain entry by
someone other than the opener, or a confirmation of a recommendation by the
operator or by flai serve's timeout. Threads its agent did not open, a
planner's or the operator's, threads with a recommendation pending, and
threads whose newest entry is the agent's own are left open. A resolve that
fails refuses the move and writes back the threads resolved before it; a
save that fails after them undoes the resolves. --json returns them as
resolved_threads, and the text output adds "resolved TH-..., answered
threads its agent opened on it".

The same move resolves each of flai's send back threads on the story that
asks its agent for a fix (ADR-0410): the acceptance's, the rebase and resolve
job's, a state job's, and one by hand; the forge's failed push or pull
request; the kluster's failed deploy or checks run; and the thread past the
agent's automatic restarts. The forge's failed check or requested change and
the merge queue's failing batch resolve only once the branch's head is not
the head that failed. A send back that repeats an earlier one awaits the
operator, and the move leaves it open.

The project's workflow says what a move is (ADR-0301): a story's move along
the transition with the accept effect is its acceptance, a move to a state of
the cancelled kind is a cancellation, and the transition's by says who may
make it. A move its by does not let the mover make is refused, naming the
transition, who may make it, and the command that does. The mover is a role
when FLAI_ROLE is set, a story's agent when FLAI_STORY is set or flai serve
started the session, and the operator otherwise.

Cancelling an epic cancels every open story under it and their open tasks;
cancelling a story cancels its open tasks (ADR-0028). Each thread open or
answered on the item, on what is cancelled with it, or on a task of theirs is
resolved, its last entry naming the cancellation (ADR-0365). The items are
listed first, with --dry-run the threads too, a terminal is asked unless
--yes is given, and --dry-run changes nothing. --json returns the threads as
resolved_threads. Branches, worktrees, and narratives are left as they are.

A story's epic follows it in the same write (ADR-0076): to ready with its
first ready story, to in-progress with its first started one, to review
with its last open one, and back only as far as no other story holds it;
cancelled stories do not count. The epic's move is printed under the
story's, and --json returns it as followed.

Moving a story from review to done is acceptance: it runs the same flow as
flai accept (merge the story branch, archive, commit), with the same flags.
It is refused as flai accept is: under --json, a refusal for lint the fix
left or a rebase it sent back exits 4 and prints {"refused": {...}}, the
same object. There is no other way for a story to
become done. When the story is its epic's last open one, the epic is accepted
and archived with it. Acceptance computes no release; see flai release
--pending.

While the merge-queue host action is on and the queue batches and is not
held, the operator's move of a story from review to done enqueues it in the
merge queue, as flai accept does (S-0552), and lands nothing: the story stays
in review until the queue lands it once its batch passes, and a story
enqueued already, or in the batch under way, is answered so, changing
nothing. --without-queue-tiers and --without-kluster land it by hand as
before, outside the queue; see flai accept --help.

While the kluster host action is on, the move of a story from review to done
is refused as flai accept refuses it, with the blocker kluster, until its
namespace was deployed at its head and, while the checks host action is on,
its checks passed there; --without-kluster lands it anyway on the operator's
word and records it in its Notes (ADR-0254).`,
		Example: `  flai move S-004 in-progress
  flai move T-021 done
  flai move S-005 ready --yes                            # a draft, finalized with the move
  flai move S-004 in-progress --reason "tests missing"   # from review
  flai move S-006 backlog                                # from ready, or from cancelled
  flai move S-009 cancelled --reason "superseded by S-012"
  flai move E-003 cancelled --reason "a different route" --dry-run`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := a.project()
			if err != nil {
				return err
			}
			it, err := repo.Get(args[0])
			if err != nil {
				return err
			}
			wf := repo.Flow()
			// a story's move along the transition with the accept effect is
			// its acceptance (ADR-0301 §3): on the baseline, review to done;
			// with the validating lane, a story's move to done from the state
			// before it is its acceptance too, which approves it (ADR-0394 §3)
			if it.Type == workitem.Story && (workitem.Accepts(wf, it.Type, it.Status, args[1]) || approvalMove(wf, it, args[1])) {
				accept.by = by
				accept.dryRun = accept.dryRun || dryRun
				res, err := a.acceptItem(repo, it, accept)
				if err != nil {
					// refused as flai accept refuses it: under --json, data and exit 4 (I-0145)
					return a.acceptRefusal(err)
				}
				return a.printAccept(res)
			}
			// the workflow's by says who may make the move (ADR-0301 §3); an
			// epic's move with the accept effect is its acceptance, as today
			m := workflow.Mover{Who: mover(), Acceptance: workitem.Accepts(wf, it.Type, it.Status, args[1])}
			if err := workitem.PermitMove(wf, it, args[1], m); err != nil {
				return err
			}
			if workitem.IsKind(wf, args[1], workflow.KindCancelled) {
				return a.cancelItem(repo, it, a.movedBy(by), reason, dryRun)
			}
			if dryRun {
				return fmt.Errorf("--dry-run previews a cancellation or an acceptance; other moves have nothing to preview")
			}
			// the orchestrator promotes a candidate alone, while ready has
			// room (S-0219): the move with the commit effect
			if commits(wf, it, args[1]) && os.Getenv("FLAI_ROLE") == guard.RoleOrchestrate {
				if err := repo.Promotable(it); err != nil {
					return fmt.Errorf("rule: %w", err)
				}
			}
			draft, from := it.Draft, it.Status
			// --yes is the operator's say that a draft story is finished (S-0199)
			// the kluster-verified rule reads what the story's namespace
			// shows at its head, and the rebased rule whether its branch
			// contains main, and the criteria-ticked rule whether each ticked
			// criterion's evidence holds at the head, where the transition
			// names them, and the no-open-question rule the threads on the
			// story, and a story's move to review resolves the answered
			// threads its agent opened and flai's send backs, as item_move
			// does (ADR-0292 §6, ADR-0312, S-1027, ADR-0403 §3, ADR-0404,
			// ADR-0410)
			movedBy, now := a.movedBy(by), a.now()
			res, err := repo.TransitionChecked(it, args[1], movedBy, reason, now, a.yes, a.moveChecks(repo, movedBy, now))
			if err != nil {
				return err
			}
			warnings := res.Warnings
			for _, w := range warnings {
				a.logger().Warn("workflow policy warning", "component", "workitem", "item", it.ID, "detail", w)
			}
			th, err := a.sendBackByHand(repo, it, from, movedBy, reason)
			if err != nil {
				return err
			}
			if a.jsonOut {
				out := map[string]any{"id": it.ID, "status": it.Status, "warnings": warnings, "finalized": draft && !it.Draft}
				if res.Followed != nil {
					out["followed"] = res.Followed
				}
				if th != nil {
					out["sent_back_thread"] = th.ID
				}
				if len(res.ResolvedThreads) > 0 {
					out["resolved_threads"] = res.ResolvedThreads
				}
				return a.printJSON(out)
			}
			fmt.Fprintf(a.out, "%s → %s\n", it.ID, it.Status)
			a.printFollowed(res.Followed)
			if len(res.ResolvedThreads) > 0 {
				fmt.Fprintf(a.out, "resolved %s, answered threads its agent opened on it\n", strings.Join(res.ResolvedThreads, ", "))
			}
			if th != nil {
				fmt.Fprintf(a.out, "  %s tells %s's agent why: flai serve starts the agent on it\n", th.ID, it.ID)
			}
			if draft && !it.Draft {
				fmt.Fprintf(a.out, "  %s is finalized: no longer a draft\n", it.ID)
			}
			if it.Type == workitem.Epic && workitem.IsKind(wf, it.Status, workflow.KindAccepted) {
				a.logger().Info("epic closed without an archive or a commit; flai accept does move, archive, and commit in one step", "component", "workitem", "item", it.ID)
			}
			return nil
		},
	}
	c.Flags().StringVar(&reason, "reason", "", "why (required for cancelled and review → in-progress)")
	c.Flags().BoolVar(&dryRun, "dry-run", false, "for a move to cancelled: list what would be cancelled with it and change nothing")
	c.Flags().StringVar(&by, "by", "", "who made the change (default: FLAI_AGENT when set, else the config author)")
	addAcceptFlags(c, &accept)
	return c
}

// moveChecks answers the rules of a move made by by at now that read the host:
// the story's kluster, its branch, its evidence, and its threads.
func (a *app) moveChecks(repo *workitem.Repo, by string, now time.Time) workitem.MoveChecks {
	k := mcpserver.NewReviewKluster(a.runner, repo, a.hostActionOn)
	return workitem.MoveChecks{Kluster: k.Check, Rebase: verify.RebaseCheck(a.runner, repo), Evidence: verify.EvidenceCheck(a.runner, repo), ResolveAnswered: mcpserver.ResolveAnsweredAtReview(repo, by, now), OpenThreads: mcpserver.OpenThreadsAtReview(repo)}
}

// printFollowed names the move a story's epic made with it (S-0200).
func (a *app) printFollowed(f *workitem.Followed) {
	if f != nil {
		fmt.Fprintf(a.out, "  %s → %s, following %s\n", f.ID, f.To, f.Story)
	}
}

// sendBackByHand opens the thread of by's send back by hand of story it,
// moved from the state from, or writes on the one still open (I-0397), and
// returns it; nil when the move is no send back by hand or this flai runs in
// a session of the story's own agent, which FLAI_STORY names. The move is
// made already, so an error says so and how to tell the agent, and carries
// the operator's opening of that thread (ADR-0402 § 2).
func (a *app) sendBackByHand(repo *workitem.Repo, it *workitem.Item, from, by, reason string) (*threads.Thread, error) {
	if story := os.Getenv("FLAI_STORY"); story != "" && workitem.CanonicalID(story) == it.ID {
		return nil, nil
	}
	th, ok, err := sendback.ByHand(repo, repo.Flow(), it, from, it.Status, by, reason, a.now())
	if err != nil {
		title, text := sendback.ByHandTitle(by, it.ID, from, it.Status), sendback.ByHandText(by, it.ID, from, it.Status, reason)
		return nil, withActions(fmt.Errorf("%s moved to %s, but its send back's thread could not be opened: %w; tell its agent with flai thread new --on %s --by %s %q %q",
			it.ID, it.Status, err, it.ID, storygit.SentBackAuthor, title, text), actions.OpenThread(it.ID, title, text))
	}
	if !ok {
		return nil, nil
	}
	a.logger().Info("story sent back by hand", "component", "workitem", "item", it.ID, "by", by, "from", from, "to", it.Status, "thread", th.ID)
	return th, nil
}

// mover is who this flai's caller is to a transition's by (ADR-0301 §3): a
// strategic role when FLAI_ROLE names one, a story's agent in a session flai
// serve started or one that names its story, else the operator.
func mover() string {
	switch {
	case os.Getenv("FLAI_ROLE") != "":
		return workflow.MoverRole
	case os.Getenv(guard.StartedByEnv) == guard.StartedByServe, os.Getenv("FLAI_STORY") != "":
		return workflow.MoverAgent
	}
	return workflow.MoverOperator
}

// commits reports whether moving it to the state to takes it along a
// transition with the commit effect in wf: on the baseline, backlog to ready.
func commits(wf workflow.Workflow, it *workitem.Item, to string) bool {
	t, ok := wf.Find(it.Type, it.Status, to)
	return ok && t.HasEffect(workflow.EffectCommit)
}

// movedBy is who a transition is recorded as made by: --by, else FLAI_AGENT
// when an agent's session sets it, else the config author. An agent's moves
// must carry its name so that they are not reported back to it as the
// designer's (S-0058). Acceptance keeps the config author: it is the
// operator's act whoever types the command.
func (a *app) movedBy(by string) string {
	if by != "" {
		return by
	}
	if agent := os.Getenv("FLAI_AGENT"); agent != "" {
		return agent
	}
	return a.author()
}

func newBlockCmd(a *app) *cobra.Command {
	var reason, until string
	c := &cobra.Command{
		Use:   "block <id>",
		Short: "Open a blocked interval on an item",
		Long: `Open a blocked interval on an item, with the reason.

Without --until the item keeps its state, so a story in progress keeps its
lane, until flai unblock closes the block.

With --until a story waits for a date and gives up its lane (ADR-0418). A
story in progress moves back to ready in the same write, and a story in any
other open state stays where it is. The date is a UTC date, read as its
midnight, or an RFC 3339 time, and is written at the start of the reason.
flai serve closes the block at its first look on or after the date, and the
story then starts in pull order once a lane is free. flai unblock ends the
wait early, and is what ends it where flai serve does not run.

It refuses, and writes nothing, for a task or an epic, for a date that has
come already, for a story blocked already, and where the workflow does not let
the story move back to ready. The block flai serve itself writes while a
thread on the story awaits the operator is replaced; the thread stays open.

A story's agent commits its work and writes its narrative's state before it
blocks its story until a date, and then ends its session: a new one goes on
from the narrative once the date has come.`,
		Example: `  flai block T-021 --reason "waiting on X"
  flai block S-004 --until 2027-01-04 --reason "the weeks to measure end then"
  flai block S-004 --until 2027-01-04T09:00:00Z --reason "the limit resets"`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := a.project()
			if err != nil {
				return err
			}
			it, err := repo.Get(args[0])
			if err != nil {
				return err
			}
			if cmd.Flags().Changed("until") {
				return a.blockUntil(repo, it, until, reason)
			}
			if err := workitem.BlockItem(it, reason, a.now()); err != nil {
				return err
			}
			if err := repo.Save(it); err != nil {
				return err
			}
			if a.jsonOut {
				return a.printJSON(map[string]any{"id": it.ID, "blocked": true, "reason": reason})
			}
			fmt.Fprintf(a.out, "%s blocked: %s\n", it.ID, reason)
			return nil
		},
	}
	c.Flags().StringVar(&reason, "reason", "", "why the item is blocked")
	c.Flags().StringVar(&until, "until", "", "the date a story waits for, such as 2027-01-04 or an RFC 3339 time: it gives up its lane, and flai serve clears the block then")
	_ = c.MarkFlagRequired("reason")
	return c
}

// blockUntil blocks story it until the date until (ADR-0418) and says what
// became of its lane and who clears the block.
func (a *app) blockUntil(repo *workitem.Repo, it *workitem.Item, until, why string) error {
	at, err := workitem.ParseUntil(until)
	if err != nil {
		return fmt.Errorf("--until: %w", err)
	}
	by, now, from := a.movedBy(""), a.now(), it.Status
	res, err := repo.BlockUntil(it, at, why, by, workflow.Mover{Who: mover()}, now, a.moveChecks(repo, by, now))
	if err != nil {
		return err
	}
	for _, w := range res.Warnings {
		a.logger().Warn("workflow policy warning", "component", "workitem", "item", it.ID, "detail", w)
	}
	reason, _ := it.OpenBlock()
	if a.jsonOut {
		out := map[string]any{"id": it.ID, "blocked": true, "reason": reason, "until": at.Format(workitem.TimeFormat), "status": it.Status}
		if res.Followed != nil {
			out["followed"] = res.Followed
		}
		return a.printJSON(out)
	}
	fmt.Fprintf(a.out, "%s blocked %s\n", it.ID, reason)
	if it.Status != from {
		fmt.Fprintf(a.out, "  %s → %s: its lane is free\n", it.ID, it.Status)
		a.printFollowed(res.Followed)
	}
	fmt.Fprintf(a.out, "  flai serve clears the block at that time; flai unblock %s ends the wait early\n", it.ID)
	if it.Status != from && mover() == workflow.MoverAgent {
		fmt.Fprintf(a.out, "  end your session now: flai serve starts an agent on %s again after the date\n", it.ID)
	}
	return nil
}

func newUnblockCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "unblock <id>",
		Short: "Close the open blocked interval on an item",
		Long:  "Close the open blocked interval on an item, at now. On a done or cancelled item, archived ones included, it closes an interval left open at the item's close (I-0347).",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := a.project()
			if err != nil {
				return err
			}
			it, err := repo.Get(args[0])
			if err != nil {
				return err
			}
			open := slices.IndexFunc(it.Blocked, func(b workitem.Block) bool { return b.Until == "" })
			if err := workitem.UnblockItem(it, a.now()); err != nil {
				return err
			}
			if err := repo.Save(it); err != nil {
				return err
			}
			until := it.Blocked[open].Until
			if a.jsonOut {
				return a.printJSON(map[string]any{"id": it.ID, "blocked": false, "until": until})
			}
			if it.Closed() {
				fmt.Fprintf(a.out, "%s unblocked at its close, %s\n", it.ID, until)
				return nil
			}
			fmt.Fprintf(a.out, "%s unblocked\n", it.ID)
			return nil
		},
	}
}
