package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/buildinfo"
	"github.com/bytepunx/system-flow/flai/internal/check"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/taskdone"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// flai task done closes a task in one call through taskdone.Run (ADR-0107,
// ADR-0128) and prints what each step did.

func newTaskDoneCmd(a *app) *cobra.Command {
	var message, logEntry string
	c := &cobra.Command{
		Use:   "done <task> [-m \"<message>\"]",
		Short: "Close a task in one call: commit, tell overlapping stories, sync, move to done, log, widen and narrow touches, check, and read the inbox",
		Long: `Close a task in one call (ADR-0107). flai finds the task's story and works
in the story's worktree. The steps run in this order, and the first that
fails stops the run; the steps after it are not done.

1. Commit (ADR-0128): of the paths changed in the story's worktree, those the
   task's touches cover and those no other open task of the story covers are
   committed with -m, and nothing else in the worktree is staged or
   committed. A path only another open task covers is left uncommitted for
   that task's close and listed as left; it is not a failure. -m is needed
   only when there is something to commit; nothing to commit is not a
   failure.
2. Tell: a message to each other story in progress or in review whose claim
   covers a path the commit changed, the shared paths included, about those
   paths, naming the task, the commit, and its subject; on the conversation
   open between the two stories, or a new one. A message that cannot be sent
   is logged and stops nothing.
3. Sync: flai stream sync for the story. It rebases the branch onto the main
   branch, trial-merges it with the other open story branches, and lists
   what it changed outside the story's touches. A refusal or a stop on
   conflicts stops the run, save a refusal for the paths left alone: the
   run goes on, and the close that leaves none syncs the branch.
4. Move: the task to done, under flai move's rules, with any story or epic
   that follows it. A task already done is not moved again, so the call can
   be repeated after a stop.
5. Log: an entry in the story's narrative: --log when given, else the
   message's subject line, else "Closed T-nnnn: <title>".
6. Touches: the paths the commit changed that the story's branch still
   changes against the main branch, and the task's touches, or the story's,
   do not cover, are added to each, as flai touches records them
   (ADR-0144). A committed path the branch no longer changes, reverted to
   the main branch's version, is listed as unchanged and not added. A path
   left is never added. Then, with a commit or without, each of the task's
   touches that names a file the branch does not change against the main
   branch is removed from the task's touches, and from the story's when no
   other open task names it, and listed as narrowed; a sub-project's name or
   tag, a folder in the worktree, and a path under wip are kept (ADR-0284).
7. Check: flai check --strict scoped to the story. A finding in the story
   stops the run; a finding outside it is a note. Every finding is listed,
   but only the first 10 notes; the rest are counted in check.notes_omitted,
   and flai check --story lists them all (ADR-0198).
8. Inbox: the agent's inbox, as the MCP tool inbox answers it, but listing
   only the threads on the story and its tasks; the threads on other items
   are counted, and the MCP tool inbox or flai thread list lists them
   (ADR-0179). It lists too, as answered, each thread the story's agent
   opened on the story or its tasks that is answered: its newest entry,
   past flai's own notices, is a plain entry by someone other than the
   opener, or a confirmation of a recommendation by the operator or by flai
   serve's timeout, and the agent has written nothing since. Each comes with
   the line to resolve it, printed as "inbox: TH-nnnn is answered by ...":
   once the answer is carried out, resolve it with flai thread resolve and a
   reason naming the answer and what was done; the story's move to review
   resolves those left (ADR-0403). The 40,000-byte fit never cuts them.

The agent is FLAI_AGENT and the session FLAI_SESSION.

After a sync's stop, resolve each conflicting path in the worktree, git add
it, and call flai task done again: while the rebase of the story's branch
waits on a stop resolved and staged, the commit step commits nothing and the
sync step continues the rebase (ADR-0294). The commit step refuses a stop
not resolved and staged, with a path unmerged, a staged file holding a
conflict marker, or a tracked file changed and not staged, naming the paths,
and a rebase the sync cannot continue, which git rebase --abort clears. git
rebase --abort undoes the rebase instead.

Running the task's tests with flai test, fixing what they find, and ticking
criteria with flai criteria tick stay the agent's. Close a fix by calling
flai task done again: it commits the fix, syncs, and checks.

The output is a line for each step that ran, with the paths left after the
commit's, then the inbox. --json prints the result as the MCP tool
task_done answers it, the paths left as left, the threads on other items
counted in inbox.threads_omitted. The result is at most 40,000 bytes of
JSON (ADR-0179): the inbox's oldest changes are left out first, counted in
changes_omitted, then each listed thread's last entry is shortened, counted
in entries_shortened; flai thread show reads them whole.

Exit codes: 0 when every step ran, 3 when the sync stopped the run, 4 when
the check did, and 1 when another step did or the run could not start.

A story or an epic is refused: a story goes to review with flai move
S-nnnn review after its close-out, and an epic follows its stories.

While this flai is older than the newest flai release in the project's
history and that release raised the task-done rules number, which flai
version --json prints as task_done_rules, or the major version, the close is
refused and nothing changes (ADR-0180); a release that kept the number only
warns, in the inbox. A release from before the number refuses a flai a minor
version behind it (ADR-0142).`,
		Example: `  flai task done T-0021 -m "feat: [S-0004] T-0021 the parser reads tables"
  flai task done T-0021 -m "fix: [S-0004] what the tests found" --log "fixed the empty table case"
  flai task done T-0021 -m "docs: [S-0004] the guide" --json
  flai task done T-0021 --log "nothing left to commit"`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := refuseNotATask(args[0]); err != nil {
				return err
			}
			repo, err := a.project()
			if err != nil {
				return err
			}
			// the MCP tool task_done runs taskdone.Run on the host itself,
			// so only the shell's call in a container is refused (I-0272)
			if err := a.refuseSyncInStoryContainer(repo, "flai task done"); err != nil {
				return err
			}
			agent, session := agentIdentity()
			res, err := taskdone.Run(cmd.Context(), taskdone.Options{
				Repo: repo, Runner: a.runner, Task: args[0], Message: message, LogEntry: logEntry,
				Agent: agent, Session: session, Now: a.now, Version: buildinfo.Version, Logger: a.logger(),
				Job: os.Getenv(closeout.JobEnv), MergerCanRun: func() (bool, string) { return a.mergerCanRun(repo) },
			})
			if err != nil {
				return err
			}
			if a.jsonOut {
				if err := a.printJSON(res); err != nil {
					return err
				}
			} else {
				a.printTaskDone(repo.Flow(), res)
			}
			if code := res.ExitCode(); code != 0 {
				return &exitError{code: code, msg: fmt.Sprintf("%s stopped at the %s step: %s", res.Task, res.Stopped, res.Error)}
			}
			return nil
		},
	}
	c.Flags().StringVarP(&message, "message", "m", "", "the commit message, needed only when there is something to commit; its subject line is the log entry unless --log is given")
	c.Flags().StringVar(&logEntry, "log", "", "the narrative log entry, in place of the message's subject line")
	return c
}

// refuseNotATask refuses a story's or an epic's ID with the command that
// moves it on instead.
func refuseNotATask(id string) error {
	id = workitem.CanonicalID(id)
	switch workitem.TypeOfID(id) {
	case workitem.Story:
		return fmt.Errorf("%s is a story; flai task done closes a task (T-nnnn). Close each of its tasks with flai task done, then move the story with flai move %s review after its close-out", id, id)
	case workitem.Epic:
		return fmt.Errorf("%s is an epic; flai task done closes a task (T-nnnn). An epic follows its stories: close their tasks with flai task done", id)
	}
	return nil
}

// printTaskDone prints a line for each step res ran, the step it stopped at
// with why, and the inbox; a synced branch's state reads as wf, the project's
// workflow, names it.
func (a *app) printTaskDone(wf workflow.Workflow, res taskdone.Result) {
	w := a.out
	if c := res.Commit; c != nil {
		fmt.Fprintf(w, "commit: %s %s\n", short(c.Hash), c.Subject)
	} else if res.Stopped != taskdone.StepCommit {
		fmt.Fprintln(w, "commit: nothing to commit")
	}
	if len(res.Left) > 0 {
		fmt.Fprintf(w, "left for the other open tasks: %s\n", strings.Join(res.Left, ", "))
	}
	for _, t := range res.Told {
		fmt.Fprintf(w, "told: %s (%s) of %s\n", t.Story, t.Conversation, strings.Join(t.Paths, ", "))
	}
	if s := res.Sync; s != nil {
		switch {
		case s.Synced:
			fmt.Fprintln(w, "sync: "+rebasedLine(*s))
			printSyncChecksOn(w, wf, &workitem.Item{ID: res.Story}, *s)
		case s.Stopped == storygit.StopUncommitted && res.Stopped != taskdone.StepSync:
			// refused for the paths left alone, which stops nothing (ADR-0128)
			fmt.Fprintf(w, "sync: %s was not synced: %s\n", s.Branch, s.Continue)
		case s.Stopped != "":
			fmt.Fprint(w, "sync: "+syncStoppedFrom(*s).Report())
		}
	}
	if m := res.Move; m != nil {
		if m.Skipped {
			fmt.Fprintf(w, "move: %s was done already; not moved again\n", m.ID)
		} else {
			fmt.Fprintf(w, "move: %s → %s\n", m.ID, m.State)
		}
		for i := range m.Followed {
			a.printFollowed(&m.Followed[i])
		}
		for _, warn := range m.Warnings {
			fmt.Fprintf(w, "  warning: %s\n", warn)
		}
	}
	if l := res.Log; l != nil {
		fmt.Fprintf(w, "log: %s at %s: %s\n", l.Stream, l.At, l.Entry)
	}
	if t := res.Touches; t != nil {
		if len(t.Task)+len(t.Story)+len(t.Narrowed.Task) == 0 {
			fmt.Fprintln(w, "touches: nothing to add or remove")
		}
		if len(t.Task) > 0 {
			fmt.Fprintf(w, "touches: added to %s: %s\n", res.Task, strings.Join(t.Task, ", "))
		}
		if len(t.Story) > 0 {
			fmt.Fprintf(w, "touches: added to %s: %s\n", res.Story, strings.Join(t.Story, ", "))
		}
		if len(t.Unchanged) > 0 {
			base := "the main branch"
			if res.Sync != nil && res.Sync.Base != "" {
				base = res.Sync.Base
			}
			fmt.Fprintf(w, "touches: not added, unchanged against %s: %s\n", base, strings.Join(t.Unchanged, ", "))
		}
		if len(t.Narrowed.Task) > 0 {
			fmt.Fprintf(w, "touches: removed from %s, not changed by the branch: %s\n", res.Task, strings.Join(t.Narrowed.Task, ", "))
		}
		if len(t.Narrowed.Story) > 0 {
			fmt.Fprintf(w, "touches: removed from %s, no other open task names them: %s\n", res.Story, strings.Join(t.Narrowed.Story, ", "))
		}
		printOverlapping(w, t.Overlaps)
	}
	if c := res.Check; c != nil {
		printTaskDoneCheck(w, res.Story, c)
	}
	if res.Stopped != "" {
		fmt.Fprintf(w, "stopped at %s: %s\n", res.Stopped, res.Error)
	}
	if in := res.Inbox; in != nil {
		printTaskDoneInbox(w, in)
	}
}

// printTaskDoneCheck says whether the check passed, then each finding in
// the story and each note outside it, as flai check --story prints them.
func printTaskDoneCheck(w io.Writer, story string, c *taskdone.Check) {
	verdict := "passed"
	if !c.Passed {
		verdict = "failed with " + plural(len(c.Findings), "finding") + " in " + story
	}
	if notes := len(c.Notes) + c.NotesOmitted; notes > 0 {
		verdict += fmt.Sprintf("; %s outside %s, which do not fail it", plural(notes, "note"), story)
	}
	fmt.Fprintf(w, "check: %s\n", verdict)
	line := func(f check.Finding, suffix string) {
		fmt.Fprintf(w, "  %s:%d: %s: %s: %s%s\n", f.Path, f.Line, f.Level, f.Rule, f.Message, suffix)
	}
	for _, f := range c.Findings {
		line(f, "")
	}
	for _, f := range c.Notes {
		line(f, " (outside "+story+")")
	}
	if c.NotesOmitted > 0 {
		fmt.Fprintf(w, "  and %s more outside %s, left out: flai check --story %s lists them\n", plural(c.NotesOmitted, "note"), story, story)
	}
}

// printTaskDoneInbox summarises the inbox: the threads on the story awaiting
// the agent, the count of those awaiting it on other items, a line for each
// answered thread it opened that says to resolve it (S-1062), the stories
// ready to pull in pull order, and what others changed. It says nothing of the
// threads awaiting the operator, which the story-scoped inbox neither lists
// nor counts (ADR-0181).
func printTaskDoneInbox(w io.Writer, in *inbox.Inbox) {
	fmt.Fprintf(w, "inbox: %s awaiting %s\n", plural(in.AwaitingYou, "thread"), in.Agent)
	for _, t := range in.Threads {
		fmt.Fprintf(w, "  %s %s (awaiting %s, last by %s)\n", t.ID, t.Title, t.Awaiting, t.LastBy)
	}
	if in.ThreadsOmitted > 0 {
		fmt.Fprintf(w, "inbox: %s on other items: flai thread list lists them\n", plural(in.ThreadsOmitted, "thread"))
	}
	for _, a := range in.Answered {
		fmt.Fprintf(w, "inbox: %s\n", a.Line)
	}
	pull := "can pull: yes"
	if !in.CanPull {
		pull = "can pull: no"
		if in.PullHold != "" {
			pull += ", " + in.PullHold
		}
	}
	fmt.Fprintf(w, "inbox: %d ready to pull, in pull order (%s)\n", len(in.Ready), pull)
	for _, r := range in.Ready {
		fmt.Fprintf(w, "  %s %s\n", r.ID, r.Title)
	}
	changes := plural(len(in.Changes), "change")
	if in.Omitted > 0 {
		changes += fmt.Sprintf(" (%d older left out)", in.Omitted)
	}
	fmt.Fprintf(w, "inbox: %s since you last looked\n", changes)
	for _, e := range in.Changes {
		fmt.Fprintf(w, "  %s\n", e.Summary)
	}
	if o := in.FlaiOutdated; o != nil {
		fmt.Fprintf(w, "inbox: %s\n", o.Message)
	}
}
