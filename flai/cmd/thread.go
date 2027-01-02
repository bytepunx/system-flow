package cmd

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/digest"
	"github.com/bytepunx/system-flow/flai/internal/itemedit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// threadAuthor is --by, else FLAI_AGENT when an agent's session sets it, else
// the config author. agentIdentity is not asked: it answers "agent" when
// FLAI_AGENT is unset, which would write the operator's own entries as an
// agent's, and permission_prompt would never take them as the owner's answer
// (S-0369).
func (a *app) threadAuthor(by string) string {
	if by != "" {
		return by
	}
	if agent := os.Getenv("FLAI_AGENT"); agent != "" {
		return agent
	}
	return a.author()
}

func newThreadCmd(a *app) *cobra.Command {
	c := &cobra.Command{
		Use:   "thread",
		Short: "Threads between the designer and agents, anchored to documents and items (wip/threads)",
	}
	c.AddCommand(newThreadNewCmd(a), newThreadReplyCmd(a), newThreadConfirmCmd(a), newThreadDecideCmd(a), newThreadOverruleCmd(a), newThreadResolveCmd(a), newThreadListCmd(a), newThreadShowCmd(a))
	return c
}

func (a *app) afterThread(repo *workitem.Repo, th *threads.Thread) error {
	if story := threads.StoryOf(repo, th); story != "" {
		return threads.MirrorNarrative(repo, story)
	}
	return nil
}

// digestAnswer writes the digest entry for the operator's answer the thread
// was just saved with, or adds it to the entry citing the thread (S-0433),
// and logs at warn why it wrote none when it could not: the answer is saved
// either way, and the next flai digest seed or curator run takes it in. It is
// nil when the thread's newest entry is no answer of the operator's.
func (a *app) digestAnswer(repo *workitem.Repo, th *threads.Thread) *digest.AnswerEntry {
	e := digest.OnAnswer(repo, a.runner, th)
	if e != nil && e.Warning != "" {
		a.logger().Warn("operator's answer not written to the digest", "component", "digest", "thread", th.ID, "detail", e.Warning)
	}
	return e
}

// printAnswered prints a thread reply or confirm saved: the thread, with
// --json its view and under digest the entry its answer became, and the
// entry written or updated as a line of its own otherwise.
func (a *app) printAnswered(repo *workitem.Repo, th *threads.Thread, e *digest.AnswerEntry) error {
	if a.jsonOut {
		view := a.threadView(repo, th)
		if e != nil {
			view["digest"] = e
		}
		return a.printJSON(view)
	}
	fmt.Fprintf(a.out, "%s is %s (%d entries)\n", th.ID, th.Status, len(th.Entries()))
	if e == nil || e.Warning != "" {
		return nil
	}
	verb := "wrote"
	if e.Action == digest.ActionUpdated {
		verb = "updated"
	}
	fmt.Fprintf(a.out, "  digest: %s %s (%s)\n", verb, e.ID, e.Path)
	return nil
}

func newThreadNewCmd(a *app) *cobra.Command {
	var on, heading, by string
	var operatorOnly, needsCredential bool
	var askWaiver []int
	var askAcceptance bool
	c := &cobra.Command{
		Use:   "new \"<title>\" \"<text>\"",
		Short: "Open a thread on a document, a heading in it, or a work item",
		Long: `Opens a thread on a repository path, a heading in it, or a work item, with the text as its first entry.

A work item that is done, cancelled, or archived is refused, named by its ID or its file's path (ADR-0365): nobody works it, so nobody would read the thread. Open it on a document or an open story instead. A reply that would reopen a resolved thread on one is refused too.

--operator-only marks the thread for the operator alone (ADR-0345): its answer is an act only the operator can carry out, such as an operator's setting in system-flow.yaml, a settings page, or anything outside the repository. It ends the first entry with the paragraph "For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.", and flai serve never confirms a recommendation on the thread in the operator's absence. Leave it off for a question that asks for a decision an agent then carries out.

--needs-credential marks the thread as one whose question needs a credential (ADR-0433). A question needs a credential when answering it means giving, creating, renewing, revoking, or widening a key, a token, a password, or a login, and using one the project already has is no such question. It ends the first entry with the paragraph "Needs a credential: the operator answers this thread, and the credential itself is never written on it.", and neither the delegate nor flai serve's timeout answers the thread, which waits for the operator. Say what is needed and where it is to be kept, never the credential itself. It is refused with --ask-waiver, since a waiver needs no credential.

--ask-waiver 2,3 names the acceptance criteria of the story --on names that the thread asks the operator to waive, by the numbers flai criteria list prints (ADR-0408). The thread keeps their words in asks_waiver, is marked for the operator alone as with --operator-only, and says in flai thread show and at its resolve what became of each. A thread not on a story, and a number that names no criterion, a ticked one, or one already waived, is refused, and no thread is opened. The operator waives, with flai criteria waive or on the dashboard, or the delegate does with flai thread decide --waive.

--ask-acceptance asks the delegate to agree to the acceptance of the story --on names, whose branch changes a protected path (ADR-0433). Only the orchestrator asks, in its own session and with --by orchestrator, for a story in review. The request is refused, naming what is off, while the delegate's host action, roles.delegate.permissions.protected_paths, or orchestration.permissions.accept_reviews is off: the acceptance is then the operator's, so ask them on a thread without the flag. It is refused as well for a branch that changes no protected path, and for one only the operator accepts, which changes the board's workflow file, what defines the delegate, or its settings. No thread is opened then. In a role's container, open it with the MCP tool thread_open and ask_acceptance. flai thread show says what became of the request.`,
		Example: `  flai thread new --on design/system/flaiover-dashboard.md --heading "Workbench (E-0006)" "Should threads mirror into docs?" "Question text"
  flai thread new --on S-0038 "Anchor format" "Do we need line anchors?"
  flai thread new --on S-0864 --operator-only "Analysis agent" "Set analysis.agent back to claude-code in system-flow.yaml."
  flai thread new --on S-1120 --needs-credential "A token for the registry" "Create a token that may push images, and keep it in the forge's secret REGISTRY_TOKEN."
  flai thread new --on S-1056 --ask-waiver 2,3 "Waive criteria 2 and 3?" "No button can carry these two steps: ..."
  flai thread new --on S-1120 --ask-acceptance --by orchestrator "May S-1120 land?" "It changes .claude/settings.json: ..."`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := a.project()
			if err != nil {
				return err
			}
			th, err := a.openThread(repo, threads.NewOptions{Title: args[0], Text: args[1], On: on, Heading: heading, Author: a.threadAuthor(by), Now: a.now(), OperatorOnly: operatorOnly, NeedsCredential: needsCredential, AskWaiver: askWaiver}, askAcceptance)
			if err != nil {
				return err
			}
			if err := a.afterThread(repo, th); err != nil {
				return err
			}
			if a.jsonOut {
				return a.printJSON(a.threadView(repo, th))
			}
			fmt.Fprintf(a.out, "%s %s\n  on %s\n  %s\n", th.ID, th.Title, describeAnchor(th.Anchor), relPath(repo.MainRoot, th.Path))
			a.printWaiverAsk(repo, th)
			a.printAcceptanceAsk(repo, th)
			return nil
		},
	}
	c.Flags().StringVar(&on, "on", "", "repository path or item ID the thread is about")
	c.Flags().StringVar(&heading, "heading", "", "heading in the document (must exist)")
	c.Flags().StringVar(&by, "by", "", "author (default: FLAI_AGENT, then config author)")
	c.Flags().BoolVar(&operatorOnly, "operator-only", false, "the thread's answer is an act only the operator can carry out, such as an operator's setting in system-flow.yaml, a settings page, or anything outside the repository, so flai serve never confirms a recommendation on it after orchestration.permissions.confirm_after (ADR-0345)")
	c.Flags().BoolVar(&needsCredential, "needs-credential", false, "the question needs a credential, so only the operator answers the thread, and neither the delegate nor flai serve's timeout does: a question needs a credential when answering it means giving, creating, renewing, revoking, or widening a key, a token, a password, or a login, and using one the project already has is no such question (ADR-0433)")
	c.Flags().IntSliceVar(&askWaiver, "ask-waiver", nil, "the numbers of the acceptance criteria, of the story --on names, that the thread asks the operator to waive, such as 2,3; marks the thread for the operator alone (ADR-0408)")
	c.Flags().BoolVar(&askAcceptance, "ask-acceptance", false, "the orchestrator's alone: ask the delegate to agree to the acceptance of the story --on names, in review, whose branch changes a protected path (ADR-0433)")
	_ = c.MarkFlagRequired("on")
	return c
}

func newThreadReplyCmd(a *app) *cobra.Command {
	var by, source string
	var recommend, operatorOnly bool
	c := &cobra.Command{
		Use:   "reply <id> \"<text>\"",
		Short: "Add an entry; answered when someone other than the opener replies, unless it is a recommendation",
		Long: `Adds an entry to a thread. A reply from anyone but the opener marks the thread answered, and one from the opener marks it open.

With --recommend the entry is a recommendation (ADR-0090): its heading says (recommendation), the status stays as it was, and the thread awaits the operator, who makes it the answer with flai thread confirm or answers otherwise. A recommendation is refused on a resolved thread and from the thread's opener. On a permission thread, Allow <tool> <path>?, it begins with allow or refuse, since the owner's confirmation of it answers with that word, and any other is refused (ADR-0420).

--operator-only, with --recommend, marks a recommendation on money, a host change, or an act only the operator can carry out as the operator's alone (ADR-0206, ADR-0345): it writes the paragraph "For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after." above the source line, and flai serve never confirms it in the operator's absence.

--source cites what the reply rests on: a file in the repository, or an item ID, and after # a heading in it. Both must exist. It is written as the entry's last line, Source: <path> § <heading>.

An answer by the operator (the manifest's owner) on a thread someone else opened becomes a digest entry at once, or is added to the entry citing the thread, and the output names it under digest (S-0433).`,
		Example: `  flai thread reply TH-0012 "Nine metres."
  flai thread reply TH-0012 --recommend --source "design/system/overview.md#Delivery sequence" "Build the CLI first, as the delivery sequence says."
  flai thread reply TH-0013 --recommend --operator-only "Buy the second host."`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if operatorOnly && !recommend {
				return fmt.Errorf("--operator-only marks a recommendation for the operator alone: give --recommend with it")
			}
			repo, err := a.project()
			if err != nil {
				return err
			}
			src, err := threads.ParseSource(source)
			if err != nil {
				return err
			}
			th, err := threads.ReplyWith(repo, args[0], a.threadAuthor(by), args[1], a.now(), threads.Marks{Recommendation: recommend, OperatorOnly: operatorOnly, Source: src})
			if err != nil {
				return err
			}
			entry := a.digestAnswer(repo, th)
			if err := a.afterThread(repo, th); err != nil {
				return err
			}
			if err := a.printAnswered(repo, th, entry); err != nil {
				return err
			}
			if recommend && !a.jsonOut {
				fmt.Fprintf(a.out, "  the recommendation awaits the operator: flai thread confirm %s\n", th.ID)
			}
			return nil
		},
	}
	c.Flags().StringVar(&by, "by", "", "author (default: FLAI_AGENT, then config author)")
	c.Flags().BoolVar(&recommend, "recommend", false, "post a recommendation: the status stays and the thread awaits the operator's confirmation (ADR-0090)")
	c.Flags().BoolVar(&operatorOnly, "operator-only", false, "with --recommend: the recommendation, on money, a host change, or an act only the operator can carry out, is the operator's alone, and flai serve never confirms it after orchestration.permissions.confirm_after (ADR-0206, ADR-0345)")
	c.Flags().StringVar(&source, "source", "", "what the reply rests on, <path>[#<heading>]: a file in the repository and a heading in it")
	return c
}

func newThreadConfirmCmd(a *app) *cobra.Command {
	var by string
	c := &cobra.Command{
		Use:   "confirm <id>",
		Short: "Make the pending recommendation the answer: an entry citing its source, and the thread answered",
		Long: `Makes the thread's pending recommendation the answer (ADR-0090). It adds an entry by you, "Confirmed the recommendation of <time> <author>.", citing the recommendation's source, and marks the thread answered.

A recommendation is pending while the thread is not resolved and it is the newest entry by someone other than the opener. Confirm is refused when none is pending, and to the recommendation's own author.

A confirmation by the operator (the manifest's owner) on a thread someone else opened becomes a digest entry at once, holding the recommendation's text, and the output names it under digest (S-0433).`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := a.project()
			if err != nil {
				return err
			}
			th, err := threads.Confirm(repo, args[0], a.threadAuthor(by), a.now())
			if err != nil {
				return err
			}
			entry := a.digestAnswer(repo, th)
			if err := a.afterThread(repo, th); err != nil {
				return err
			}
			return a.printAnswered(repo, th, entry)
		},
	}
	c.Flags().StringVar(&by, "by", "", "who confirms it (default: FLAI_AGENT, then config author)")
	return c
}

func newThreadResolveCmd(a *app) *cobra.Command {
	var by, reason string
	var finished, dryRun bool
	c := &cobra.Command{
		Use:   "resolve <id> | resolve --finished",
		Short: "Close a thread, or every thread left open on a finished item",
		Long: `Closes a thread, with a dated entry "Resolved: <reason>", or "Resolved." without --reason.

On a thread that asks the operator to waive acceptance criteria (flai thread new --ask-waiver, ADR-0408) the entry says first which of them are waived, by whom and when, and which are neither ticked nor waived. While one is neither, and nobody has answered since the thread's opener last wrote, the resolve needs --reason: without it nothing is written and it exits 4, with --json as {"refused": {"id", "reason", "actions"}}, whose action waives those criteria. Waive them with flai criteria waive first, or say with --reason what the agent is to do instead. A resolve never waives.

--finished takes no thread ID: it resolves every thread open or answered on a finished item (ADR-0377), which nobody works, so nobody reads the thread. A thread's item is the one its anchor names, by its ID, its file's path, or a story's narrative, live or archived, else the story its story field names, as on a thread flai moved to system-flow.yaml. An epic or a story is finished when it is done, cancelled, or archived; a task when it is cancelled or archived, or when its story is finished. A task done while its story is still open is not: the story's acceptance resolves its threads then.

Each thread is resolved with the words flai accept, a cancellation, and flai archive use: "Resolved: <id> was archived" when the item's file is in the archive, "<id> was accepted" when it is done, and "<id> was cancelled" when it is cancelled. On a task whose story finished, <id> is the story. The narratives of their stories are mirrored. flai check's threads.archived names the same threads. --dry-run names what it would resolve, each with its item and reason, and writes nothing. --json gives the threads in resolved_threads, with each one's item, state, and reason under threads, and dry_run.`,
		Example: `  flai thread resolve TH-0012 --reason "Settled in ADR-0090."
  flai thread resolve --finished --dry-run
  flai thread resolve --finished`,
		Args: func(cmd *cobra.Command, args []string) error {
			if finished {
				if len(args) > 0 {
					return fmt.Errorf("--finished resolves every thread left open on a finished item and takes no thread ID: give flai thread resolve %s or flai thread resolve --finished", args[0])
				}
				if reason != "" {
					return fmt.Errorf("--finished gives each thread the reason its item finished: leave out --reason")
				}
				return nil
			}
			if dryRun {
				return fmt.Errorf("--dry-run previews --finished: give it with --finished")
			}
			return cobra.ExactArgs(1)(cmd, args)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := a.project()
			if err != nil {
				return err
			}
			if finished {
				return a.resolveFinished(repo, a.threadAuthor(by), dryRun)
			}
			th, err := threads.Resolve(repo, args[0], a.threadAuthor(by), reason, a.now())
			var unsettled *threads.UnsettledWaiverError
			if errors.As(err, &unsettled) {
				return a.unsettledWaiverRefused(unsettled)
			}
			if err != nil {
				return err
			}
			if err := a.afterThread(repo, th); err != nil {
				return err
			}
			if a.jsonOut {
				return a.printJSON(a.threadView(repo, th))
			}
			fmt.Fprintf(a.out, "%s resolved\n", th.ID)
			a.printWaiverAsk(repo, th)
			a.printAcceptanceAsk(repo, th)
			return nil
		},
	}
	c.Flags().StringVar(&by, "by", "", "who resolves it (default: FLAI_AGENT, then config author)")
	c.Flags().StringVar(&reason, "reason", "", "what settled it")
	c.Flags().BoolVar(&finished, "finished", false, "resolve every thread open or answered on a done, cancelled, or archived item, or on a task whose story is, instead of one thread (ADR-0377)")
	c.Flags().BoolVar(&dryRun, "dry-run", false, "with --finished: name the threads it would resolve and write nothing")
	return c
}

// unsettledWaiverRefused is flai thread resolve's refusal of a thread whose
// waiver is not settled (ADR-0408): under --json the words the dashboard
// shows and the action that waives, and otherwise the commands that settle it
// from a shell. Either way it exits 4.
func (a *app) unsettledWaiverRefused(e *threads.UnsettledWaiverError) error {
	reason := e.Error()
	if !a.jsonOut {
		ns := make([]string, len(e.Ask.Unsettled))
		for i, n := range e.Ask.Unsettled {
			ns[i] = strconv.Itoa(n)
		}
		reason += fmt.Sprintf(": flai criteria waive %s %s --reason \"<why>\", or flai thread resolve %s --reason \"<what to do instead>\"", e.Ask.Story, strings.Join(ns, " "), e.Thread)
	}
	return a.resolveRefused(e.Thread, reason, e.Actions()...)
}

// printWaiverAsk prints what the thread asks the operator to waive, each
// criterion with what became of it, and nothing for a thread that asks none.
func (a *app) printWaiverAsk(repo *workitem.Repo, th *threads.Thread) {
	ask := th.WaiverAsk(repo)
	if ask == nil {
		return
	}
	fmt.Fprintf(a.out, "  asks the operator to waive, of %s:\n", ask.Story)
	if ask.Error != "" {
		fmt.Fprintf(a.out, "    what became of them could not be read: %s\n", ask.Error)
	}
	for _, c := range ask.Criteria {
		n, state := strconv.Itoa(c.N), "neither ticked nor waived"
		switch {
		case ask.Error != "":
			n, state = "-", "unknown"
		case c.N == 0:
			n, state = "-", "reworded or removed since"
		case c.Ticked:
			state = "ticked"
		case c.Waived != nil:
			state = itemedit.WaivedBy(*c.Waived)
		}
		fmt.Fprintf(a.out, "    %s %s (%s)\n", n, c.Text, state)
	}
}

// resolveFinished is flai thread resolve --finished: it resolves every thread
// left open or answered on a finished item, as by, or under dryRun names them.
func (a *app) resolveFinished(repo *workitem.Repo, by string, dryRun bool) error {
	left, err := threads.OnFinished(repo)
	if err != nil {
		return fmt.Errorf("read the threads left open on finished items: %w", err)
	}
	ids := make([]string, 0, len(left))
	if dryRun {
		for _, l := range left {
			ids = append(ids, l.Thread)
		}
	} else {
		ids, err = threads.ResolveFinished(repo, by, a.now())
		if err != nil {
			return fmt.Errorf("resolve the threads left open on finished items: %w", err)
		}
		done := map[string]bool{}
		for _, id := range ids {
			done[id] = true
		}
		kept := left[:0]
		for _, l := range left {
			if done[l.Thread] {
				kept = append(kept, l)
			}
		}
		left = kept
	}
	if a.jsonOut {
		return a.printJSON(map[string]any{"resolved_threads": ids, "threads": left, "dry_run": dryRun})
	}
	if len(left) == 0 {
		fmt.Fprintln(a.out, "no thread is left open on a finished item")
		return nil
	}
	verb := "resolved"
	if dryRun {
		verb = "would resolve"
	}
	for _, l := range left {
		fmt.Fprintf(a.out, "%s %s, %s on %s: %s\n", verb, l.Thread, l.Status, l.Item, l.Reason)
	}
	return nil
}

func newThreadListCmd(a *app) *cobra.Command {
	var on string
	var all bool
	c := &cobra.Command{
		Use:   "list",
		Short: "List threads; unresolved by default",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := a.project()
			if err != nil {
				return err
			}
			var list []*threads.Thread
			if on != "" {
				list, err = threads.For(repo, on)
			} else {
				list, err = threads.List(repo)
			}
			if err != nil {
				return err
			}
			var out []*threads.Thread
			for _, th := range list {
				if all || th.Open() {
					out = append(out, th)
				}
			}
			if a.jsonOut {
				rows := make([]map[string]any, 0, len(out))
				for _, th := range out {
					rows = append(rows, a.threadView(repo, th))
				}
				return a.printJSON(rows)
			}
			if len(out) == 0 {
				fmt.Fprintln(a.out, "no threads")
				return nil
			}
			for _, th := range out {
				fmt.Fprintf(a.out, "%-8s %-9s %-10s %s  [%s]\n", th.ID, th.Status, th.Updated[:10], th.Title, describeAnchor(th.Anchor))
			}
			return nil
		},
	}
	c.Flags().StringVar(&on, "on", "", "only threads on this path or item")
	c.Flags().BoolVar(&all, "all", false, "include resolved threads")
	return c
}

func newThreadShowCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "show <id>",
		Short: "Print a thread with its entries",
		Long: `Print a thread with its entries, each with its time, author, and text.

An entry of flai's own can carry actions, the steps it offers the operator,
which the dashboard draws as buttons (ADR-0402): each is printed after the
entry's text as "action: <label> (<method>)". With --json, each entry
carries its actions, each with its method, params, label, follow, and
confirm, as flai wrote them.

A thread that asks the operator to waive acceptance criteria (ADR-0408) has
each of them printed above its entries with what became of it: ticked,
waived by whom and why, reworded or removed since, or neither ticked nor
waived. With --json, they are under waiver_ask.

An entry by which the delegate left the thread to the operator is headed
(left), and a decision of its that names an act only they can carry out says
so beside its heading while that act waits for them (ADR-0433). With --json,
they are under left and waiting_act while they stand. The operator's entry
that reverses a decision is headed (overrule), and with --json it carries the
decision it reverses, the answer, and any preference as overrule.

A thread that asks the delegate to agree to the acceptance of a story
(ADR-0433) says above its entries what became of the request: no decision
yet, an agreement that stands, with its files, or one that does not and why.
With --json, it is under acceptance_ask, with the outcome in state.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := a.project()
			if err != nil {
				return err
			}
			th, err := threads.Get(repo, args[0])
			if err != nil {
				return err
			}
			if a.jsonOut {
				return a.printJSON(a.threadView(repo, th))
			}
			fmt.Fprintf(a.out, "%s %s\n  %s · on %s · %s\n", th.ID, th.Title, th.Status, describeAnchor(th.Anchor), strings.Join(th.Participants, ", "))
			if p := th.PendingRecommendation(); p != nil {
				fmt.Fprintf(a.out, "  the recommendation of %s %s awaits the operator: flai thread confirm %s\n", p.At, p.Author, th.ID)
			}
			a.printWaiverAsk(repo, th)
			a.printAcceptanceAsk(repo, th)
			waiting := th.WaitingAct(repo)
			for _, e := range th.Entries() {
				mark := ""
				switch {
				case e.Recommendation:
					mark = " (recommendation)"
				case e.Decision != nil:
					mark = " (decision)"
					if waiting != nil && e.At == waiting.At {
						mark += ", whose act waits for the operator"
					}
				case e.Leave != nil:
					mark = " (left)"
				case e.Overrule != nil:
					mark = " (overrule)"
				}
				fmt.Fprintf(a.out, "\n%s %s%s\n%s\n", e.At, e.Author, mark, e.Text)
				// the steps the entry offers the operator, which the
				// dashboard draws as buttons (ADR-0402 § 2)
				for _, act := range e.Actions {
					fmt.Fprintf(a.out, "  action: %s (%s)\n", act.Label, act.Method)
				}
			}
			return nil
		},
	}
}

func describeAnchor(an threads.Anchor) string {
	s := an.Path
	if an.Item != "" {
		s = an.Item + " (" + an.Path + ")"
	}
	if an.Heading != "" {
		s += " § " + an.Heading
	}
	return s
}

func threadJSON(repo *workitem.Repo, th *threads.Thread) map[string]any {
	return threads.View(repo, th)
}
