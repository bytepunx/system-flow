package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/issues"
	"github.com/bytepunx/system-flow/flai/internal/mdlint"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/storystart"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// pullsFrom reports whether a story in status is one the pull starts: w has
// a transition out of status for a story that gives the pull effect.
func pullsFrom(w workflow.Workflow, status string) bool {
	for _, t := range w.From(workitem.Story, status) {
		if t.HasEffect(workflow.EffectPull) {
			return true
		}
	}
	return false
}

func newStreamCmd(a *app) *cobra.Command {
	c := &cobra.Command{
		Use:   "stream",
		Short: "Open and append to agent narratives in wip/agents",
		Long: `A stream is the narrative for one story. Set FLAI_AGENT and FLAI_SESSION
so entries record who wrote them.`,
	}
	c.AddCommand(newStreamDiffCmd(a), newStreamOpenCmd(a), newStreamLogCmd(a), newStreamStateCmd(a), newStreamSyncCmd(a), newStreamAnswerCmd(a))
	return c
}

func newStreamOpenCmd(a *app) *cobra.Command {
	var noBranch bool
	c := &cobra.Command{
		Use:   "open <story-id>",
		Short: "Create the narrative for a story and check out its branch in a worktree",
		Long: `Creates wip/agents/<story-id>.md from the template and, in a git repository,
the branch story/<story-id> from the main branch, checked out in a worktree
under .flai-cache/worktrees/<story-id> (ADR-0019). Work there; wip/ stays in
the main checkout. Run flai stream sync at every task transition. The
narrative records the host that opened it.

A story in ready is started first, as flai story start starts it (ADR-0153):
it is moved to in-progress as FLAI_AGENT, its epic following, unless the
board holds it (its claim overlaps a story in progress or in review, or it
names in after: a story that is not done), when it is refused with exit 4 and
nothing changes. A story in any other state is opened as it is, unmoved.
--json prints stream, path, branch, worktree, reopened, from, and moved, true
when it moved the story.

A story whose narrative exists and whose worktree does not, such as one begun
on another host (ADR-0064), is reopened: the narrative is kept, with this
host, agent, and session recorded, and story/<story-id> is checked out from
this clone's branch, else fetched from the remote (origin) when it has one,
else created from the main branch. It is refused when the worktree exists
too.

The dashboard's Open the narrative runs the same command in the main
checkout through the host API's stream.open, for a story in progress or in
review only: the item page of such a story with no narrative draws it, and
so do the refusals and close-out answers for a story with no worktree. No
host action gates it.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := a.project()
			if err != nil {
				return err
			}
			story, err := repo.Get(args[0])
			if err != nil {
				return err
			}
			agent, session := agentIdentity()
			opt := workitem.StreamOptions{Agent: agent, Session: session, Host: workitem.ThisHost(), Now: a.now()}
			var moved *workitem.MoveResult
			if story.Type == workitem.Story && pullsFrom(repo.Flow(), story.Status) {
				if moved, err = storystart.Begin(repo, story, agent, opt.Now, a.logger()); err != nil {
					var refused *storystart.Refused
					if errors.As(err, &refused) {
						return &exitError{code: exitDocRefused, msg: refused.Error()}
					}
					return err
				}
			}
			n, reopen, opened, err := a.openStream(repo, story, opt, noBranch)
			if err != nil {
				var exists *workitem.StreamExistsError
				if moved != nil && errors.As(err, &exists) {
					// A story sent back to ready keeps its narrative and
					// worktree: moved, it is worked there again.
					// The dashboard's step is the start of the story's
					// agent, which takes it up in its worktree: story.start
					// starts only a ready story (B19, ADR-0402).
					return withActions(fmt.Errorf("%s is in progress, and its narrative and worktree exist already: take it up in %s with flai prime --story %s", story.ID, relPath(repo.MainRoot, repo.WorktreePath(story.ID)), story.ID), actions.StartAgent(story.ID))
				}
				if moved != nil {
					// Moved, the story is in progress, so the dashboard's
					// step is stream.open, which finishes opening it as
					// flai stream open does (B19, ADR-0402).
					return withActions(fmt.Errorf("%s is in progress, but its stream was not opened: %w; finish it with flai stream open %s", story.ID, err, story.ID), actions.OpenNarrative(story.ID))
				}
				return err
			}
			branch, wt, from := opened.Branch, opened.Worktree, opened.From
			if a.jsonOut {
				return a.printJSON(map[string]any{"stream": n.Stream, "path": n.Path, "branch": branch, "worktree": wt, "reopened": reopen, "from": from, "moved": moved != nil})
			}
			if moved != nil {
				fmt.Fprintf(a.out, "%s → %s\n", story.ID, story.Status)
				a.printFollowed(moved.Followed)
				for _, warn := range moved.Warnings {
					fmt.Fprintf(a.out, "  warning: %s\n", warn)
				}
			}
			if reopen {
				fmt.Fprintf(a.out, "reopened %s\n", relPath(repo.Root, n.Path))
			} else {
				fmt.Fprintf(a.out, "opened %s\n", relPath(repo.Root, n.Path))
			}
			if branch != "" {
				said := ""
				if reopen {
					said = fromSays(from)
				}
				fmt.Fprintf(a.out, "branch %s%s checked out at %s; work there and run flai stream sync %s at each task transition\n", branch, said, relPath(repo.MainRoot, wt), story.ID)
			}
			return nil
		},
	}
	c.Flags().BoolVar(&noBranch, "no-branch", false, "narrative only; no branch or worktree")
	return c
}

// openStream opens story's narrative, or takes up the one it has when canReopen
// allows, writes the stream index again, and checks its branch out in a
// worktree unless noBranch.
func (a *app) openStream(repo *workitem.Repo, story *workitem.Item, opt workitem.StreamOptions, noBranch bool) (*workitem.Narrative, bool, storygit.Opened, error) {
	n, err := repo.OpenStream(story, opt)
	var exists *workitem.StreamExistsError
	reopen := errors.As(err, &exists)
	if reopen {
		if !a.canReopen(repo, story.ID, noBranch) {
			return nil, false, storygit.Opened{}, err
		}
		opt.Agent = os.Getenv("FLAI_AGENT")
		n, err = repo.ReopenStream(story, opt)
	}
	if err != nil {
		return nil, false, storygit.Opened{}, err
	}
	if err := a.refreshIndex(repo); err != nil {
		return nil, false, storygit.Opened{}, err
	}
	var opened storygit.Opened
	if !noBranch {
		if opened, err = a.openStoryBranch(repo, story.ID, reopen); err != nil {
			return nil, false, storygit.Opened{}, fmt.Errorf("narrative opened but the branch was not: %w", err)
		}
	}
	return n, reopen, opened, nil
}

// canReopen reports whether stream open may take up story's existing
// narrative: only to check out a worktree it does not have (ADR-0064). A
// folder git does not know as a worktree, as a crash during a start leaves it
// (I-0137), is none; storygit.Open makes it again or says why not.
func (a *app) canReopen(repo *workitem.Repo, story string, noBranch bool) bool {
	if noBranch || !a.inGitWorkTree(repo.MainRoot) {
		return false
	}
	wt := repo.WorktreePath(story)
	if _, err := os.Stat(wt); err != nil {
		return os.IsNotExist(err)
	}
	return !storygit.IsWorktree(a.runner, wt)
}

// fromSays says where a reopened story's branch came from, when it did not
// come from this clone.
func fromSays(from string) string {
	switch from {
	case "", storygit.FromLocal:
		return ""
	case storygit.FromMain:
		return " (new, from the main branch)"
	}
	return " (fetched from " + from + ")"
}

func newStreamSyncCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "sync <story-id>",
		Short: "Rebase the story branch onto the main branch in its worktree",
		Long: `Rebases story/<story-id> onto the branch checked out in the main checkout,
inside its worktree (ADR-0069). It never stashes: a worktree with uncommitted
changes is refused, touching nothing, and each uncommitted path is named, so
commit each task on the story branch before you sync.

While another job of the story's runs in its worktree, a close-out, a rebase
and resolve, or a state job of flai serve's, it is refused before any git
call, touching nothing, and exits non-zero: a rebase would change the files
the job's tiers read and lose its run (I-0424). The refusal names the job, its
kind, and its log; wait for the job's verified event, or for it to end, then
sync again and ask for the close-out again. A sync the job runs itself, whose
FLAI_JOB names it, is not refused, nor is one beside a job whose flai serve has
ended or that a flai serve too old to set FLAI_JOB started (ADR-0346).

Conflicts stop the rebase inside the worktree. Each conflicting path is listed
on a line of its own, with how to continue (resolve each path, git add it, and
sync again) and how to abort (git rebase --abort in the worktree, which puts
the branch back as it was before the sync). It exits non-zero; with --json it
prints uncommitted, conflicts, rebase_in_progress, continue, and abort, with
ok false.

Run again on a worktree whose rebase of the story branch waits on a stop you
resolved and staged, sync continues that rebase (ADR-0294): it settles each
later stop as its own rebase does, and runs every step below that follows a
clean rebase, against the main branch's commit the rebase was onto; a commit
the main branch gained since is taken by the next sync. The report says it continued the rebase; with --json, resumed is true.
A stop not resolved and staged, with a path still unmerged, a staged file
holding a conflict marker, or a tracked file changed and not staged, is
refused, touching nothing, naming those paths; so is a rebase that is not the
story branch's own, or whose state does not record where it started, which
git rebase --abort and a fresh sync clear.

While the merger can run for the project (flai serve runs, the rebase-merge
host action is on, and roles.merger.agent is not off), a stop on conflicts
the sync cannot settle goes to the merger instead (ADR-0400): the sync records
it as the story's rebase merge, which flai upgrade status --story S-nnnn
shows, leaves the rebase waiting, and reports that the merger has it, with
its round and the files that wait, on a line that begins "The merger has
it: ". Leave the conflicting paths alone: the merger settles each block, and
the operator one it leaves open. Run while a file of the merge is not
approved, the sync refuses, naming the files that wait; once every file is
approved, it stages them, continues the rebase, says so, and finishes the
merge, and a later stop of the same rebase opens the merge's next round. A
merge left open with no rebase waiting, as after git rebase --abort, is
finished by the next sync. While the merger cannot run, the stop is yours as
above, and the report says why on a line that begins "The merger does not
have it: ". With --json, merge names the merge (story, round, recorded,
files, pending, status), merge_finished how a merge the sync finished ended,
and merger_off why the merger did not take the stop.

A stop whose only conflicting paths are generated files, which today are
design/issues/summary.md and the ADR index, design/adrs/README.md, and issue
files under design/issues, does not wait for you (ADR-0098, ADR-0126,
ADR-0228). Sync merges each issue file from the stop's three versions by its
instances, keeping the instances both sides added and adding up the count,
then writes summary.md again from the issue files and the ADR index again
from the ADR files in the worktree at that stop, git adds them, and continues
the rebase, until the rebase finishes or stops on another path. An issue file
both sides changed some other way, its title or description, say, is not
merged: the stop is left for you. A stop where other paths conflict too is
left for you, and lists them all, the generated files included; once the
others are resolved, flai issue summary and flai adr index run in the
worktree write them. flai accept syncs the same way, but refuses a rebase
already in progress rather than continue it.

Once the rebase is clean, an import that the main branch and the branch both
added once with the same text, in the same script of a .ts, .js, or .svelte
file, is taken out where the branch put it, and that is committed on the branch
as "fix: [S-nnnn] take out the import main added too" (ADR-0437). flai accept
does the same. An import whose text differs, or that either side held already,
is left alone. A file it could not settle is left as the rebase made it, which
is logged, and the sync stands. The report names each file changed; with
--json, imports lists them.

Then each open issue the branch added whose title an open
issue on the main branch has too is folded into that issue: its instances,
count, and cost move into it, the branch's file is deleted, summary.md is
written again, and the fold is committed on the branch as
"docs: [S-nnnn] fold I-x into I-y". flai accept folds the same way. The report
names each issue file merged and each issue folded; with
--json, merged lists the files and folded each fold's from and into.

Then it runs the fix command of each test tier in system-flow.yaml (fix_command)
over the files the branch changes against the main branch, deleted ones left
out, so that what the rebase brought into them is fixed with them, and commits
what the fixes rewrote on the branch as "chore: [S-nnnn] fix the lint of the
files the branch changes, after the sync". flai accept fixes the same way. A
fix that fails is logged and the sync stands. The report names the files
fixed; with --json, fixed lists them.

Then, when the rebase brought in from the main branch a path that a
sub-project's install paths in system-flow.yaml match, it runs that
sub-project's install command in its folder in the worktree, output on
standard error, and names each run, or for one that failed the command to run
by hand and where, without failing the sync; with --json, installs lists each
run's project, command, ok, and error (ADR-0354).

After a clean rebase it trial-merges the branch with the branch of every other
story in progress or in review (git merge-tree --write-tree, git 2.38 or
newer), writing nothing to any worktree, and lists each branch it conflicts
with and the conflicting paths. A pair's conflicts are the paths both branches
changed since they left the main branch, not what the main branch brought
since: a path where main has since changed what a branch behind it did is
that story's own rebase to settle (I-0064). Generated files, issue files, and
the ADR index are left out, so a pair whose only conflicts are summary.md,
issue files, and design/adrs/README.md counts as clean (ADR-0157). A conflict
is told to both
stories in their conversation, not a thread (ADR-0121): flai messages the other
story from the one that synced, about the conflicting paths, and sync names
the pair's conversation. A later sync with the same paths adds nothing, and one
that finds the pair merging cleanly again, or the other story no longer open,
closes the conversation. The two agents agree who changes what; either asks the
operator with flai message escalate only when they do not agree. A conflict
thread an older flai opened is still resolved the same way, and no sync opens
one. With --json each branch names its conversation, and thread names an old
conflict thread it resolved. It also lists the paths the branch changed since
the main branch that the story's touches, and its open tasks', do not cover,
so that they are widened with flai touches.

A clean rebase stands as git made it: where the rebased branch removes lines
the main branch added since the branch left it, as when a revert of the
story's own change is replayed cleanly over main's identical change, the
branch's content is the story's, and the sync says nothing of it (ADR-0339).

In a story's agent container, where the main checkout's .git is read-only, it
refuses before any git call: the MCP tool task_done syncs on the host, and
so does the MCP tool verify's close-out.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := a.project()
			if err != nil {
				return err
			}
			if err := repo.RequireMain("flai stream sync"); err != nil {
				return err
			}
			if err := a.refuseSyncInStoryContainer(repo, "flai stream sync"); err != nil {
				return err
			}
			it, err := repo.Get(args[0])
			if err != nil {
				return err
			}
			agent, _ := agentIdentity()
			res, err := storygit.Sync(storygit.SyncOptions{Runner: a.runner, Repo: repo, Story: it, Now: a.now(), Files: issues.SyncFiles(repo, it.ID, a.runner, a.now), Fix: a.checkoutFix(cmd.Context()),
				Install: verify.SyncInstall(cmd.Context(), verify.OS{}, a.errOut, a.logger()), Job: os.Getenv(closeout.JobEnv), Merger: a.syncMerger(repo, it.ID, agent), Log: a.logger()})
			// conflicts is null here unless the rebase waits, as it always was
			if err != nil {
				if a.jsonOut {
					_ = a.printJSON(map[string]any{"story": it.ID, "branch": res.Branch, "base": res.Base, "conflicts": nil, "ok": false})
				}
				return err
			}
			if !res.Synced {
				stop := syncStoppedFrom(res)
				if a.jsonOut {
					_ = a.printJSON(map[string]any{"story": it.ID, "branch": res.Branch, "base": res.Base, "worktree": res.Worktree, "ok": false,
						"uncommitted": res.Uncommitted, "conflicts": res.Conflicts, "rebase_in_progress": res.RebaseInProgress(),
						"rebase_error": res.RebaseError, "continue": res.Continue, "abort": res.Abort, "abort_unsafe": res.AbortUnsafe,
						"merge": res.Merge, "merge_finished": res.MergeFinished, "merger_off": res.MergerOff})
				} else {
					fmt.Fprint(a.out, stop.Report())
				}
				return stop
			}
			if a.jsonOut {
				return a.printJSON(map[string]any{"story": it.ID, "branch": res.Branch, "base": res.Base, "conflicts": nil, "ok": true, "resumed": res.Resumed, "merge_finished": res.MergeFinished,
					"merged": res.Merged, "regenerated_at_head": res.RegeneratedAtHead, "changelogs": res.Changelogs, "imports": res.Imports, "folded": res.Folded, "fixed": res.Fixed, "installs": res.Installs,
					"branches": res.Branches, "trial_merge_skipped": res.TrialMergeSkipped, "trial_merge_failed": res.TrialMergeFailed, "outside_touches": res.Outside})
			}
			fmt.Fprintln(a.out, rebasedLine(res))
			printSyncChecksOn(a.out, repo.Flow(), it, res)
			return nil
		},
	}
}

func newStreamLogCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "log <story-id> \"<entry>\"",
		Short: "Append a timestamped entry to a story's narrative log",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := a.project()
			if err != nil {
				return err
			}
			agent, session := agentIdentity()
			n, err := repo.LogStream(args[0], args[1], workitem.StreamOptions{Agent: agent, Session: session, Now: a.now()})
			if err != nil {
				return err
			}
			if err := a.refreshIndex(repo); err != nil {
				return err
			}
			if a.jsonOut {
				return a.printJSON(map[string]string{"stream": n.Stream, "updated": n.Updated})
			}
			fmt.Fprintf(a.out, "logged to %s at %s\n", n.Stream, n.Updated)
			return nil
		},
	}
}

func newStreamStateCmd(a *app) *cobra.Command {
	var current, next, context string
	var decisions, questions []string
	c := &cobra.Command{
		Use:   "state <story-id> [--current \"<text>\"] [--next \"<text>\"] [--context \"<text>\"] [--decision \"<text>\"]... [--question \"<text>\"]...",
		Short: "Write a story's narrative's Current state, Next steps, Context, Decisions, and Open questions",
		Long: `Replaces what is under the story's narrative's ## Current state with the
--current text, what is under ## Next steps with the --next text, and what is
under ## Context with the --context text. Each --decision appends one bullet
under ## Decisions, and each --question one bullet dated today under ## Open
questions, above the block that mirrors threads, which stays as it is; both may
be given more than once, and append again whatever the section holds. A
question so written holds the move to review until it is answered, as a
hand-written one does: answer it with flai stream answer. Any flag may be left
out, and its section is left as it was; giving none of the five is an error.
A value of - reads --current, --next, or --context from standard input, so
text of several lines needs no quoting; only one of them may be -.

This is how an agent whose wip/ is read-only, in a container, records its
narrative's sections, through the same write as the MCP tool stream_state.
Every other section of the narrative is left as it was, and nothing is
appended to its log: write the log with flai stream log. The narrative's
updated stamp, agent, and session are written as flai stream log writes them,
and wip/agents/index.md is written again. The same --current, --next, or
--context text again writes nothing.

A story not in progress or in review is refused, as is one with no narrative,
and text the project's markdown lint rejects; each refusal exits 4 and writes
nothing, and with --json prints {"refused": {...}}. A text holding a # or ##
heading, which would end its section, is an error.`,
		Example: `  flai stream state S-0271 --current "T-1055 is done; T-1056 is next."
  flai stream state S-0271 --next - < next-steps.md
  flai stream state S-0271 --current "Reviewing." --next "1. Answer the review." --json
  flai stream state S-0271 --context - < context.md
  flai stream state S-0271 --decision "Kept the old flag: two callers use it." --decision "T-3 waits for T-2."
  flai stream state S-0271 --question "Should the port be configurable?"`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			given := false
			for _, name := range []string{"current", "next", "context", "decision", "question"} {
				given = given || cmd.Flags().Changed(name)
			}
			if !given {
				return fmt.Errorf("give --current, --next, --context, --decision, or --question: the text to write under ## Current state, ## Next steps, or ## Context, or a bullet to append under ## Decisions or ## Open questions")
			}
			stdin := 0
			for _, text := range []string{current, next, context} {
				if text == "-" {
					stdin++
				}
			}
			if stdin > 1 {
				return fmt.Errorf("only one of --current, --next, and --context can be read from standard input; give the others as text")
			}
			for _, text := range []*string{&current, &next, &context} {
				if *text == "-" {
					data, err := io.ReadAll(cmd.InOrStdin())
					if err != nil {
						return err
					}
					*text = string(data)
				}
			}
			repo, err := a.project()
			if err != nil {
				return err
			}
			agent, session := agentIdentity()
			text := workitem.StreamText{Current: current, Next: next, Context: context, Decisions: decisions, Questions: questions}
			res, err := repo.WriteStreamState(args[0], text, workitem.StreamOptions{Agent: agent, Session: session, Now: a.now()})
			if refused := streamRefusal(repo.MainRoot, err); refused != nil {
				if a.jsonOut {
					_ = a.printJSON(map[string]any{"refused": refused})
				}
				return &exitError{code: exitDocRefused, msg: err.Error()}
			}
			if err != nil {
				return err
			}
			res.Path = relPath(repo.MainRoot, res.Path)
			if a.jsonOut {
				return a.printJSON(res)
			}
			sections := joinAnd(res.Written)
			if !res.Changed {
				fmt.Fprintf(a.out, "%s: unchanged; %s already holds the %s given\n", res.Stream, res.Path, sections)
				return nil
			}
			fmt.Fprintf(a.out, "%s: wrote %s in %s at %s\n", res.Stream, sections, res.Path, res.Updated)
			return nil
		},
	}
	c.Flags().StringVar(&current, "current", "", "the text for ## Current state, or - to read it from standard input")
	c.Flags().StringVar(&next, "next", "", "the text for ## Next steps, or - to read it from standard input")
	c.Flags().StringVar(&context, "context", "", "the text for ## Context, or - to read it from standard input")
	c.Flags().StringArrayVar(&decisions, "decision", nil, "a bullet to append under ## Decisions; may be given more than once")
	c.Flags().StringArrayVar(&questions, "question", nil, "a bullet, dated today, to append under ## Open questions, above the threads block; may be given more than once")
	return c
}

// joinAnd joins names as a sentence lists them: "a", "a and b", "a, b, and c".
func joinAnd(names []string) string {
	switch len(names) {
	case 0:
		return ""
	case 1:
		return names[0]
	case 2:
		return names[0] + " and " + names[1]
	}
	return strings.Join(names[:len(names)-1], ", ") + ", and " + names[len(names)-1]
}

// streamRefusal is what flai stream state prints under "refused" when err is
// a refusal, or nil when it is not: the story's state with the reason, or the
// lint's findings with the narrative's path relative to root.
func streamRefusal(root string, err error) any {
	var refused *workitem.StreamRefusedError
	if errors.As(err, &refused) {
		return refused
	}
	var lint *mdlint.Error
	if errors.As(err, &lint) {
		return lintRefusal(root, lint)
	}
	return nil
}

// lintRefusal is what a command prints under "refused" when the project's
// markdown lint refused its write: the file's path relative to root, the
// reason, and each finding.
func lintRefusal(root string, lint *mdlint.Error) map[string]any {
	return map[string]any{"path": relPath(root, lint.Path), "reason": lint.Error(), "findings": lint.Findings}
}

func newStreamAnswerCmd(a *app) *cobra.Command {
	var by string
	c := &cobra.Command{
		Use:   "answer <story-id> \"<question>\" \"<answer>\"",
		Short: "Answer an open question in a story's narrative: it moves to Decisions",
		Long: `Removes the bullet matching <question> (exactly as it reads under ##
Open questions) and records it, with the answer, under ## Decisions
(design/system/agent-narrative.md: "Answered questions move to Decisions").
Refuses if no open question matches. This is for a hand-written question, a
freeform note an agent left with no answer/resolve of its own; a question
mirrored from a thread is answered with flai thread reply instead.`,
		Args: cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := a.project()
			if err != nil {
				return err
			}
			n, err := repo.AnswerOpenQuestion(args[0], args[1], args[2], a.threadAuthor(by), a.now())
			if err != nil {
				return err
			}
			if a.jsonOut {
				return a.printJSON(map[string]string{"stream": n.Stream, "updated": n.Updated})
			}
			fmt.Fprintf(a.out, "%s answered; moved to Decisions in %s\n", args[1], relPath(repo.MainRoot, n.Path))
			return nil
		},
	}
	c.Flags().StringVar(&by, "by", "", "who answered it (default: FLAI_AGENT, then config author)")
	return c
}
