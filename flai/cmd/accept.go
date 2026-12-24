package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/issues"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/mcpserver"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/messages"
	"github.com/bytepunx/system-flow/flai/internal/preview"
	"github.com/bytepunx/system-flow/flai/internal/release"
	"github.com/bytepunx/system-flow/flai/internal/sendback"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/upgrade"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// acceptOptions are shared by `flai accept` and `flai move <story> done`:
// there is one way for a story to become done, and it is acceptance (S-0046).
type acceptOptions struct {
	by       string
	trailers []string
	dryRun   bool
	// verified and evidence are the orchestrator's (ADR-0093): the commit its
	// verifier passed, and the file holding its evidence, "-" for stdin.
	verified string
	evidence string
	stdin    func() io.Reader // the command's standard input, for --evidence -
	// batch is the merge queue batch whose verification the acceptance
	// takes, as flai serve lands the story from it (ADR-0176).
	batch string
	// lane is the validating lane's state job whose verification the
	// acceptance takes, as flai serve lands the story it passed (ADR-0394).
	lane string
	// withoutQueueTiers is the operator's override: accept while the merge
	// queue batches though the tiers marked queue did not run at the story's
	// head (ADR-0221).
	withoutQueueTiers bool
	// withoutKluster is the operator's override: accept while the kluster
	// host action is on though the story's namespace was not deployed, or
	// its checks did not pass, at its head (ADR-0254 §5a).
	withoutKluster bool
}

func newAcceptCmd(a *app) *cobra.Command {
	var o acceptOptions
	var resolve bool
	c := &cobra.Command{
		Use:   "accept <id>",
		Short: "Accept an item: merge its branch, move to done, archive, commit",
		Long: `The operator's acceptance step as one command, per
design/conventions/work-management.md and git.md:

  0. rebase the story branch and fast-forward it into the main branch
  1. move the item to done (its rules apply: children closed, criteria checked);
     a story's epic follows it, to done when it was the epic's last open story
  2. flai archive for the item and its children and narrative, and for an
     epic that followed its story to done, the epic and its cancelled stories;
     every thread still open or answered on what is archived is resolved,
     as "<id> was accepted", by whoever accepts (I-0073), and every
     conversation still open of a story archived is closed, as "<id> was
     accepted", or "<id> was archived" for an epic's cancelled story (ADR-0120)
  3. write the issues summary and the ADR index again from the files the
     main checkout then holds, putting back each that changes only its
     updated line (ADR-0363), and git commit the work item, the archive, the
     threads, the conversations, and those generated files; while another
     git process holds the index lock, git add
     and git commit are run again, for about nine seconds in all, and the
     lock is never removed
  4. tell every story in progress or in review whose touches cover a path
     the merge changed which paths those are, for its agent's MCP inbox

The main checkout's uncommitted and untracked files under the manifest's
wip folder, its design folder, and the shared paths of claims.shared are the
shared set, flai's own work between landings, which every acceptance commits,
by hand, from the dashboard, --by orchestrator, --batch, and --lane alike
(ADR-0248):
with step 3's commit when the story's change, main...story/<id>, would
overwrite none of them, and otherwise, before step 0's rebase, in a commit of
their own on the main branch, "chore: [<id>] commit the main checkout's wip
and design before accepting", lint-fixed first, so that the rebase settles
each such path by its own rules; a commit that fails refuses the acceptance
before anything is merged. Every other uncommitted file is the operator's,
and every acceptance leaves it as it is, out of the lint fix and out of its
commits. The acceptance is refused, before anything is merged, only while the
story's change would overwrite one of them, as the blocker dirty_main, naming
the files and the command that sets them aside; the merge queue's landing
holds such a story back instead. --yes, by hand from the shell, includes
those files in step 3's commit; the dashboard offers no choice. --dry-run
never refuses for them: it lists the shared set as shared_uncommitted and
the rest as uncommitted, with or without --yes.

Under acceptance.mode: pull-request (ADR-0170), step 0 merges no branch on
this machine. Once the pull request's checks and reviews pass (ADR-0169), it
refuses, naming them, while the main branch has commits not on origin's main
that change paths outside the wip folder; merges the story's pull request on
the forge by acceptance.merge_method, at the head the checks passed at, and
deletes the story's branch on origin; fetches main and brings the main branch
up to origin's, rebasing its unpublished wip commits onto it in a temporary
worktree and moving it with git reset --keep, which keeps uncommitted edits;
and removes the story's worktree and branch. The merge is made here when the
forge's token can be read here, while the forge host action is on;
otherwise flai serve on the host makes it, and flai accept waits for its
answer (the dashboard's acceptance never hands it over). A pull request
merged on the forge already is accepted with no second merge, and a merge the
forge refuses stops the acceptance, with its reason, before anything changes
here. Steps 1 to 4 are as under local acceptance.

Acceptance computes no release, creates no tag, and pushes nothing (S-0087):
that is a deliberate step of its own, run when the operator chooses to
publish what has accumulated on main, not tied to any one item. See flai
release --pending. A story's acceptance evaluates the release policy before
step 1 and again after step 3's commit, as flai release --evaluate does, and
when the answer changed, met or not or the figures it reads, appends one
release-due event with both answers to .flai-cache/events.jsonl, which the
inbox reports (ADR-0211); an evaluation that fails is only warned of.

flai move <story> done from review runs exactly this. An item that is already
done but was never archived (an older flai, a hand edit) is completed from
step 0 without a second transition. An item that is done and archived while
its archived file is not committed is one whose commit failed: the error
kept git's output and named this command. It is completed by resolving the
threads and closing the conversations left open on what it archived, as
step 2 does, and from step 3, committing what the main checkout holds under
the usual subject, and step 4 tells the open stories the paths the story's
commits changed. A done, archived item whose file is committed is refused as
already done.
The orchestrator completes either only when it made the move to done
itself; one anyone else made is the operator's to complete, and the refusal
names who made it (ADR-0189). --dry-run changes nothing.

A story whose branch changes a path Claude Code protects (a .claude folder,
.mcp.json, and the others of ADR-0106) is accepted by its operator only: the
story's owner or the project's owner, or anyone but the orchestrator when
neither is named. Anyone else is refused, before anything is merged, with the
files named; --dry-run lists them.

Markdown flai accept commits passes the project's lint (S-0367): the fix
command of each test tier that has one runs over what the main checkout has
not committed before anything changes and again before step 3's commit, and
step 0's rebase runs it over what the story branch changes. When a tier's
check still fails on those files, the acceptance is refused with each file,
line, and error, before anything changes or before the merge; correct them
and accept again. A main-checkout file outside wip that the story's change
does not touch refuses nothing: the acceptance leaves it uncommitted, out of
its commits, and names it as lint_left and at warn (ADR-0328). --dry-run
runs neither. With --json that refusal exits 4 and prints {"refused":
{"id", "reason", "findings"}}, each finding with its tier, checkout (main,
or story with the story's ID), path, line, column, level, rule, alias, and
message, as markdownlint-cli2 gives them (S-0378).

--by orchestrator is the orchestrator's acceptance (ADR-0093), refused unless
orchestration.permissions.accept_reviews is on; under FLAI_ROLE=orchestrate no
other acceptance is allowed. It is refused, before anything is merged, unless
--verified names the story branch's head, every acceptance criterion is
ticked, every file the branch changes is under the story's touches and on no
path Claude Code protects, no thread on the story or its tasks is open, and
--evidence, a Verdict: line and one item "- <n>: <files>" per criterion,
names a changed file for each of them. For a formula's instance, whose
branch may change nothing, each item is "- <n>: T-nnnn done" instead,
naming the done task of the criterion's step (S-0422, ADR-0239), or
"- <n>: T-nnnn skipped" for a step a stop skipped, naming its task that
flai formula stop cancelled, with the stopping step's task done (ADR-0271).
While the kluster host action is on and the manifest's kluster: block names
a deploy, an item may be "- <n>: kluster deploy and checks passed at
<commit>", or "kluster deploy passed" with the checks host action off,
which stands when the story's namespace passed there at the branch's head,
the commit --verified names, as kluster.AtHead judges it (ADR-0292, S-0662).
An instance whose branch is gone is accepted when --verified names the
commit its close-out passed at and that commit is on the main branch; any
other story with no branch is the operator's.
It commits the shared set and leaves the main checkout's other uncommitted
files as every acceptance does (above), never with --yes, and is refused only
while the story's change would overwrite one of them; --dry-run lists that as
the blocker dirty_main among its orchestrator_blockers, naming the files and
the command that sets them aside (ADR-0189, ADR-0248).
The evidence is written, with the commit, under ### Accepted by the
orchestrator in the story's Notes. With --dry-run the evidence is optional.
While the merge-queue host action is on and the queue batches (accept_reviews
on, under local acceptance), --by orchestrator is refused, naming the queue,
but as the queue's landing or with --dry-run: the orchestrator enqueues the
story instead, with flai queue add <id> --by orchestrator --verified <commit>
--evidence <file> or the MCP tool queue_add, and the queue lands it (S-0403).

When the acceptance's rebase of the story branch stops on conflicts that the
merge of the issue files, the ADR index, the issue summary, and the shared
markdown files does not settle, whoever accepts, by hand, from the dashboard,
or as the orchestrator, it aborts the rebase, so the branch and the main
branch are as they were, moves the story back to in-progress as flai with the
paths in the reason, opens one thread on the story naming them and the
branch, which flai serve starts the story's agent on, and exits saying the
story was sent back: the agent resolves them, never the operator. With --json
it exits 4 and prints {"refused": {"id", "reason", "sent_back", "branch",
"base", "conflicts", "thread"}}. The merge queue's landing, --batch, keeps its
own send back (ADR-0176, ADR-0248).

--batch <id> is the merge queue's landing (ADR-0176): flai serve runs it for
each story of a batch that passed, in queue order, as whoever enqueued the
story. It takes the batch's verification in place of the story head's own:
the verified commit is the story's rebased head in the batch. It is refused,
before anything is merged, unless the queue's batch is the one named, is not
dropped, and lets the story land, the story is the next of it to land, the
story's branch is still at the head the batch rebased a copy of, and the main
branch is where the batch's landing left it. With --by orchestrator it needs
no --verified, which it is refused beside, and no --evidence; the batch and
its verified commit are written under ### Accepted by the orchestrator, with
the evidence when given, else the evidence the orchestrator enqueued the
story with and, as Enqueued verified, the commit its verifier checked then;
a story enqueued without them lands with the batch's verification alone.
The story is recorded as landed in the queue's state, and the batch kept,
where an acceptance without --batch takes the story out of the queue and
drops the batch that holds it. Under acceptance.mode: pull-request, which has
no merge queue, it is refused, and under FLAI_ROLE=orchestrate too: the
orchestrator never lands a story by hand.

--lane <job> is the validating lane's landing (ADR-0394): flai serve runs it
for a story whose state job, job, passed in the lane, as whoever approved the
story. It takes the job's verification in place of the story head's own: the
verified commit is the head the job rebased the story's branch to and
verified. It is refused, before anything is merged, unless the story is in
the lane, a state the acceptance leaves from after the one it is approved
in, whose runs start a state job; job is its latest state job, run for its
entry into that state, and passed; its branch is still at the head the job
verified; and the main branch is where the job verified it, or has moved
since only by paths verify_behind_main passes over, as that gate judges them
for the suites the job ran (ADR-0395). It is gated on neither queue_tiers,
verify_behind_main, nor verify_suites. With --by orchestrator it needs no
--verified, which it is refused beside, and no --evidence; the job and its
verified commit are written under ### Accepted by the orchestrator, with the
evidence when given, else the evidence the orchestrator approved the story
with. A story only the operator accepts, one whose branch changes the
workflow file or a path Claude Code protects, lands only as the operator.
The story leaves the merge queue's approvals recorded as landed. It is
refused beside --batch, with --without-queue-tiers or --without-kluster, and
under FLAI_ROLE=orchestrate.

With the validating lane in the workflow, an acceptance of a story in the
state before it, review on the template, is its approval and lands nothing
(ADR-0394 §3): by hand, from the dashboard, by flai move <id> done, and
--by orchestrator alike, it enqueues the story as flai queue add does, and
says so, and flai serve pulls it into the lane in the order approved,
verifies it there over main, and lands it with --lane as its approver. The
merge-queue host action and merge_queue.batch_max play no part. The
orchestrator's approval needs --verified and --evidence and is held by its
acceptance's conditions, as flai queue add --by orchestrator is, so a story
only the operator accepts is refused to it (ADR-0394 §4). A story approved
already is answered so, changing nothing; with --json, queue adds lane.
While flai queue hold holds the lane's pull, the approval is refused, and so
are --without-queue-tiers and --without-kluster: the operator lands a story
by hand by moving it into the lane and accepting it there. The operator's
approval does not wait for flai verify to finish: a story with none yet, one
running, one from before its branch's head, or one that left out a suite is
approved, and the lane pulls it once a flai verify passed at its head. One
that failed is refused (ADR-0399). --dry-run approves nothing and previews
the approval: with --json, approves names the lane, blockers lists what holds
the approval, and approval_waits what the lane would wait for. No kluster,
verify_behind_main, or suite blocker is among them, since the lane settles
those; the orchestrator's previews its approval's conditions. A story in the
lane already lands as above.

While the merge-queue host action is on and the queue batches
(accept_reviews on, under local acceptance) and is not held, the operator's
acceptance of a story in review lands nothing (S-0552): it enqueues the story
as flai queue add <id> --by <by> does, and says so, and the queue lands it,
as whoever enqueued it, once its batch passes. Nothing is merged, moved, or
archived, and no batch is dropped; a story enqueued already, or in the batch
under way, is answered so, changing nothing, and a refusal of the enqueue
(a story not eligible for the queue) is the acceptance's. With --json it
prints the story's id and status and, under queue, enqueued (whether this
acceptance enqueued it), batch (the batch under way holding it), position,
by, and at. --dry-run and --without-queue-tiers are not enqueued: the first
previews the acceptance by hand, and the second lands the story by hand,
outside the queue, taking it out of the queue and dropping the batch that
holds it, as below. While the queue is held, an acceptance is
as below too.

While the queue batches, the queue's batch runs the tiers the manifest marks
queue, which flai verify and the close-out leave to it, so a story accepted
by hand would land without them (ADR-0221, I-0203). An acceptance that would
land the story by hand, neither the orchestrator's nor the queue's landing
(while the queue is held, or as --dry-run previews), is
then refused, before anything is merged, until the story's last flai verify passed
at its branch's head with every tier marked queue that it selects: none left
queued and none failed. The refusal names the tiers and flai verify <id>
--all, which reuses the tiers the last run passed at the same patch and runs
the rest; enqueueing the story with flai queue add <id> lets the batch run
them instead. --dry-run lists it as the blocker queue_tiers, with --json under
queue_tiers_blocker, and queue_tiers and queue_tiers_why say which tiers did
not run and why. --without-queue-tiers lands the story anyway and writes,
with the commit, the tiers that did not run, or why when no report at its
head names them, who accepted, and when under ### Accepted without the queue
tiers in its Notes. It is refused with --by orchestrator and with --batch, and
changes nothing while the queue does not batch or the tiers ran.

A story's verify covers the main branch it ran over, not the one it would
land on (ADR-0291, I-0229): every acceptance of a story with a branch but the
merge queue's landing, by hand, from the dashboard, and --by orchestrator
alike, is refused, before anything is merged, while the paths the main branch
brought in since the story's last passing flai verify, but for the wip paths
its branch does not change, overlap the story's change set and select a tier
that verify ran (ADR-0303). A path overlaps when the story changes it, when it
is in a Go package the story changes, when it is a Go file that imports one,
or when a Go file the story changes imports its package; a verify that
recorded no changed paths counts every path. The refusal is the blocker
verify_behind_main, naming the tiers, how many of main's paths overlap, and
the first of them; --dry-run lists it, with --json under verify_behind_main_blocker, and
stale_tiers names the tiers. Ask for the story's close-out again, with the
MCP tool verify or flai verify <id> --job, which syncs the branch onto the
main branch and runs again only the tiers its new paths send back, and
accept it once that passes. No flag overrides it, and neither --batch nor
--lane is held by it: the batch ran every tier over the main branch it lands
on, and the lane's state job judges main's moves since by the same rule.

queue_tiers and verify_behind_main judge only the tiers of the suites the
verify: of the transition with the accept effect in design/workflows/board.md
lists, every suite on the baseline (ADR-0312 §3): a tier of another suite
neither holds the story nor sends it back. While that verify: lists suites,
an acceptance that verify_behind_main gates is refused too while the story's
last flai verify did not run one of them, as the blocker verify_suites,
naming the suites and flai verify <id> --job, which runs them; --dry-run
lists it, with --json under verify_suites_blocker, and suites_not_run names
the suites. An acceptance that enqueues the story lands nothing, and the
merge queue holds the story, not eligible as verify_suites, until a flai
verify runs them: --dry-run lists that as left to the merge queue, with
--json under suites_not_run_queued.

While the kluster host action is on for the project and its system-flow.yaml
has a kluster: block, a change the cluster has not run is not shipped
(ADR-0254 §5a): every acceptance of a story with a branch, by hand, from the
dashboard, --by orchestrator, --batch, and --lane alike, is refused, before
anything is merged, until its namespace's record under .flai-cache/kluster
says its deploy passed at the head of story/<id> and, while the checks host
action is on, that the checks run against it passed there too. The refusal is the
blocker kluster, naming the namespace's last job, its commit, and its
outcome; --dry-run lists it, with --json under kluster_blocker, among the
orchestrator_blockers for --by orchestrator, and kluster_why says why.
--without-kluster lands the story anyway, on the operator's word, by hand
outside the merge queue, and writes, with the commit, why the gate held it,
who accepted, and when under ### Accepted without the kluster gate in its
Notes. It is refused with --by orchestrator and with --batch, and changes
nothing while the action is off or the gate passes.

--resolve accepts nothing (ADR-0313, S-0804): it is the request that flai
serve rebase a story in review onto the main branch and close it
out again, with no agent. It runs the preview --dry-run runs and, when that
lists a blocker, asks flai serve for a rebase and resolve job and answers at
once with the job; it moves nothing and opens no thread. The job rebases the
story's branch onto the main branch as flai stream sync does, then runs the
story's close-out at the rebased head, all of its output in the job's log. A
clean rebase and a passing close-out leave the story in review, ready to
accept. Only a rebase that stops on conflicts, which the job aborts, or a
step of the close-out that fails sends the story back to in-progress, with
the send-back thread of ADR-0248 naming the paths, or the step, its findings,
and the log, which flai serve starts the story's agent on. A request while a
job of the story runs answers that job and starts nothing. With --json it
prints {"id", "job", "started", "running", "log", "reason"}. A story not in
review, one nothing holds, and a request flai serve does not take or refuses
are refused with exit 4, with --json as {"refused": {"id", "reason"}}. It is
refused with --dry-run, --yes, --batch, and the flags of an acceptance. It is
the operator's, and the orchestrator's with --by orchestrator or under
FLAI_ROLE=orchestrate only while orchestration.permissions.accept_reviews is
on and only for a story its last flai verify did not pass at its branch's
head, or whose preview lists verify_behind_main; any other blocker leaves the
story the operator's, refused with exit 4 naming the blockers (ADR-0331).`,
		Example: `  flai accept S-031 --by alex
  flai accept S-031 --by alex --dry-run
  flai accept S-031 --by orchestrator --verified 4f1c2a9 --dry-run
  flai accept S-031 --by orchestrator --verified 4f1c2a9 --evidence evidence.md
  flai accept S-031 --by orchestrator --batch 20261019-041200
  flai accept S-031 --by alex --lane S-031-20261218T200000Z
  flai accept S-031 --by alex --without-queue-tiers
  flai accept S-031 --by alex --without-kluster
  flai accept S-031 --by alex --resolve`,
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
			if resolve {
				return a.resolveAccept(cmd, repo, it, o)
			}
			res, err := a.acceptItem(repo, it, o)
			if err != nil {
				return a.acceptRefusal(err)
			}
			return a.printAccept(res)
		},
	}
	addAcceptFlags(c, &o)
	c.Flags().BoolVar(&o.dryRun, "dry-run", false, "show what would block acceptance and change nothing")
	c.Flags().StringVar(&o.batch, "batch", "", "the merge queue batch whose verification the acceptance takes, as flai serve lands it (ADR-0176)")
	c.Flags().StringVar(&o.lane, "lane", "", "the validating lane's state job whose verification the acceptance takes, as flai serve lands the story it passed (ADR-0394)")
	c.Flags().BoolVar(&resolve, "resolve", false, "accept nothing: ask flai serve to rebase a review story its acceptance blockers hold onto the main branch and close it out, sending it back to its agent only on conflicts or a failed step (S-0804)")
	return c
}

// addAcceptFlags registers the flags acceptance shares with move.
func addAcceptFlags(c *cobra.Command, o *acceptOptions) {
	if c.Flags().Lookup("by") == nil {
		c.Flags().StringVar(&o.by, "by", "", "who accepted (default: config author)")
	}
	c.Flags().StringArrayVar(&o.trailers, "trailer", nil, "line appended to the commit message (repeatable)")
	c.Flags().StringVar(&o.verified, "verified", "", "with --by orchestrator: the commit its verifier passed, the story branch's head")
	c.Flags().StringVar(&o.evidence, "evidence", "", "with --by orchestrator: file holding its evidence, a Verdict: line and - <n>: <files> per criterion, or - <n>: T-nnnn done for a formula's instance (- reads standard input)")
	c.Flags().BoolVar(&o.withoutQueueTiers, "without-queue-tiers", false, "as the operator: accept while the merge queue batches though the tiers marked queue did not run at the story's head, recorded in its Notes (ADR-0221)")
	c.Flags().BoolVar(&o.withoutKluster, "without-kluster", false, "as the operator: accept while the kluster host action is on though the story's namespace was not deployed, or its checks did not pass, at its head, recorded in its Notes (ADR-0254)")
	o.stdin = c.InOrStdin
}

// accepted is what flai accept did, or under DryRun would do: the preview's
// acceptance, the conversations it closes (ADR-0120), and the sub-projects'
// installs it ran (ADR-0185).
type accepted struct {
	*preview.Acceptance
	// ClosedMessages are the conversations still open of the stories the
	// acceptance archives, which it closes, or under DryRun would.
	ClosedMessages []string `json:"closed_messages,omitempty"`
	// closing names each of ClosedMessages with the story it was open with,
	// for the text output.
	closing []string
	// wip is the manifest's wip folder with a trailing slash, for the text
	// output, which names the shared set's files outside it alone.
	wip string
	// Installs are the sub-projects' install commands the acceptance ran in
	// the main checkout after its commit (ADR-0185).
	Installs []verify.InstallRun `json:"installs,omitempty"`
	// Queue is where the merge queue holds the story when the operator's
	// acceptance enqueued it, or found it enqueued already, in place of
	// landing it, while the queue batches and is not held (S-0552); nil for
	// an acceptance that lands the story.
	Queue *acceptQueued `json:"queue,omitempty"`
	// linted are the main checkout's files whose lint the acceptance's first
	// fix passed, which the fixes before its commits pass over while they are
	// unchanged (S-0609).
	linted lintedFiles
	// flow is the project's workflow, whose accepted kind says whether the
	// epic that followed the story was archived with it, for the text output.
	flow workflow.Workflow
}

// acceptQueued is the merge queue's hold on a story the operator accepted
// while the queue batches and is not held (S-0552): nothing is merged, moved,
// or dropped, and the queue lands the story once its batch passes.
type acceptQueued struct {
	// Enqueued says this acceptance enqueued the story; false when it was
	// enqueued already, or in the batch under way, and nothing changed.
	Enqueued bool `json:"enqueued"`
	// Batch is the ID of the batch under way that holds the story, when one
	// does, and not dropped.
	Batch string `json:"batch,omitempty"`
	// Position is the story's place in the queue, from 1; 0 when it is not
	// in the queue's list.
	Position int `json:"position,omitempty"`
	// By and At are who enqueued the story and when, in UTC.
	By string    `json:"by,omitempty"`
	At time.Time `json:"at,omitzero"`
	// Lane is the workflow's validating lane when the enqueue is the story's
	// approval, which flai serve pulls into the lane and lands from it in the
	// order approved (ADR-0394 §3); "" for the merge queue's batch.
	Lane string `json:"lane,omitempty"`
	// Waits is what the lane waits for before it pulls the story this
	// acceptance approved: its flai verify not finished at the head of its
	// branch (ADR-0399).
	Waits []string `json:"waits,omitempty"`
	// approve is the state the approved story waits in, before Lane, for
	// the text output.
	approve string
}

// queuesInstead reports whether the acceptance of it with o, given opts, is
// the operator's that the merge queue takes in place of a landing by hand
// (S-0552): a story in the state w's acceptance leaves from, not as a dry run,
// whose opts enqueue it, as the preview reads them (opts.Enqueues, ADR-0308):
// while the queue batches and is not held, accepted by neither the
// orchestrator nor the queue's landing, and without --without-queue-tiers or
// --without-kluster, which land it by hand, outside the queue, as before: the queue's landing waits for the story's deploy, which
// --without-kluster lands it without (ADR-0254 §5a).
func queuesInstead(w workflow.Workflow, it *workitem.Item, o acceptOptions, opts preview.AcceptOptions) bool {
	accepts := workitem.Accepts(w, it.Type, it.Status, workitem.AcceptTarget(w, it.Type))
	return it.Type == workitem.Story && accepts && !o.dryRun && opts.Enqueues()
}

// queueHeld reports whether the merge queue, which batches, is held, from its
// state, for the operator's acceptance of it with o and opts (ADR-0308). A
// state that cannot be read counts as held, so the preview's
// verify_behind_main gate never opens unread; for an acceptance that would
// enqueue the story it is the acceptance's error, as the enqueue's own read
// would be.
func queueHeld(repo *workitem.Repo, it *workitem.Item, o acceptOptions, opts preview.AcceptOptions) (bool, error) {
	st, err := mergequeue.ReadState(repo.CacheDir())
	if err == nil {
		return st.Held, nil
	}
	if queuesInstead(repo.Flow(), it, o, opts) {
		return true, enqueueUnread(it.ID, err)
	}
	return true, nil
}

// enqueueUnread is the error of the operator's acceptance of story id, which
// the merge queue lands while it batches, when the queue's state cannot be
// read for it.
func enqueueUnread(id string, err error) error {
	return fmt.Errorf("enqueue %s, which the merge queue lands while it batches, in place of accepting it by hand: %w", id, err)
}

// enqueueAccepted is the operator's acceptance of story it, by by, while the
// merge queue batches (S-0552): nil, so that the acceptance lands the story
// as before, while the queue is held; else the story's place in the queue,
// enqueued with mergequeue.Add when it was in neither the queue nor the
// batch under way, whose refusal is the acceptance's. Nothing is merged,
// moved, or dropped.
func (a *app) enqueueAccepted(repo *workitem.Repo, it *workitem.Item, by string) (*accepted, error) {
	st, err := mergequeue.ReadState(repo.CacheDir())
	if err != nil {
		return nil, enqueueUnread(it.ID, err)
	}
	if st.Held {
		return nil, nil
	}
	q := &acceptQueued{}
	if st.HoldsStory(it.ID) && st.Batch.Dropped == nil {
		q.Batch = st.Batch.ID
	}
	if _, ok := st.EnqueuedAs(it.ID); !ok && q.Batch == "" {
		ch, err := mergequeue.Add(a.runner, repo, it.ID, by, a.now())
		if err != nil {
			return nil, err
		}
		q.Enqueued, st = ch.Changed, ch.State
	}
	if e, ok := st.EnqueuedAs(it.ID); ok {
		q.By, q.At = e.By, e.At
		q.Position = slices.IndexFunc(st.Enqueued, func(x mergequeue.Enqueued) bool { return x.Story == e.Story }) + 1
	}
	a.acceptStep(it, "enqueued", it.ID+" left to the merge queue, which lands it once its batch passes")
	return &accepted{Acceptance: &preview.Acceptance{ID: it.ID, Status: it.Status}, Queue: q, flow: repo.Flow()}, nil
}

// laneApproval is the validating lane of w when the acceptance of it with o
// is its approval (ADR-0394 §3): it is a story waiting in the state before
// the lane, Lane.Approve, and the acceptance is neither the lane's landing,
// --lane, nor the merge queue's, --batch. A story in the lane already, and
// any story in a workflow with no lane, is not approved but landed, as
// before.
func laneApproval(w workflow.Workflow, it *workitem.Item, o acceptOptions) (workflow.Lane, bool) {
	if o.lane != "" || o.batch != "" || !preview.Approving(w, it) {
		return workflow.Lane{}, false
	}
	return w.Lane(it.Type)
}

// approvalMove reports whether moving story it to the state to in w is its
// acceptance as its approval (ADR-0394 §3): it waits in the state before the
// validating lane, and to is the state the acceptance reaches, done on the
// template, which no transition from there reaches, so that flai move
// <story> done approves it as flai accept does.
func approvalMove(w workflow.Workflow, it *workitem.Item, to string) bool {
	st, ok := w.State(to)
	return ok && preview.Approving(w, it) && st.Name == workitem.AcceptTarget(w, it.Type)
}

// approveAccepted is the acceptance of story it with o and opts, waiting in
// the state before the validating lane, as its approval (ADR-0394 §3, §4):
// the merge queue's enqueue of it, by o.by or the configured author, which
// flai serve pulls into the lane in the order approved and lands as its
// approver. The orchestrator's is enqueued with its --verified and
// --evidence, under its acceptance's conditions, as flai queue add --by
// orchestrator enqueues it, so a story only the operator accepts is refused
// to it. A story approved already is answered so, changing nothing. Nothing
// is merged, moved, or dropped. While flai queue hold holds the lane's pull
// it is refused, naming the operator's landing by hand.
func (a *app) approveAccepted(repo *workitem.Repo, it *workitem.Item, o acceptOptions, opts preview.AcceptOptions, lane workflow.Lane) (*accepted, error) {
	st, err := mergequeue.ReadState(repo.CacheDir())
	if err != nil {
		return nil, fmt.Errorf("approve %s for the validating lane %s, which is what its acceptance in %s is: %w", it.ID, lane.State, lane.Approve, err)
	}
	if st.Held {
		return nil, laneHeld(it.ID, lane, st)
	}
	q := &acceptQueued{Lane: lane.State, approve: lane.Approve}
	if _, ok := st.EnqueuedAs(it.ID); !ok {
		var ch mergequeue.Change
		if opts.Orchestrator {
			evidence := ""
			if opts.Evidence != nil {
				evidence = opts.Evidence.Text
			}
			ch, err = mcpserver.EnqueueByOrchestrator(a.runner, repo, it.ID, o.verified, evidence, a.now(), a.logger())
		} else {
			ch, err = mergequeue.Add(a.runner, repo, it.ID, orDefault(o.by, a.author()), a.now())
		}
		if err != nil {
			return nil, err
		}
		q.Enqueued, st = ch.Changed, ch.State
		for _, w := range ch.Waits {
			q.Waits = append(q.Waits, w.Text)
		}
	}
	if e, ok := st.EnqueuedAs(it.ID); ok {
		q.By, q.At = e.By, e.At
		q.Position = slices.IndexFunc(st.Enqueued, func(x mergequeue.Enqueued) bool { return x.Story == e.Story }) + 1
	}
	a.acceptStep(it, "approved", fmt.Sprintf("%s approved for the validating lane %s, which flai serve pulls it into and lands it from", it.ID, lane.State))
	return &accepted{Acceptance: &preview.Acceptance{ID: it.ID, Status: it.Status}, Queue: q, flow: repo.Flow()}, nil
}

// laneHeld is the refusal of an acceptance of story id, waiting in the state
// before the validating lane, while flai queue hold holds the lane's pull, as
// st records it (ADR-0394): an approval the lane would not pull is no
// acceptance, and the operator lands the story by hand from the lane.
func laneHeld(id string, lane workflow.Lane, st mergequeue.State) error {
	return fmt.Errorf("rule: %s", mergequeue.LaneHeldText(id, lane, st.HeldBy))
}

// acceptItem runs the acceptance flow for a story or an epic.
func (a *app) acceptItem(repo *workitem.Repo, it *workitem.Item, o acceptOptions) (*accepted, error) {
	opts, enqueued, err := a.acceptance(repo, it, o)
	if err != nil {
		return nil, err
	}
	// with the validating lane, an acceptance of a story in the state before
	// it is its approval, which the lane lands (ADR-0394 §3)
	if lane, ok := laneApproval(repo.Flow(), it, o); ok && !o.dryRun {
		return a.approveAccepted(repo, it, o, opts, lane)
	}
	// while the queue batches and is not held, it lands what the operator
	// accepts (S-0552)
	if queuesInstead(repo.Flow(), it, o, opts) {
		if acc, err := a.enqueueAccepted(repo, it, orDefault(o.by, a.author())); acc != nil || err != nil {
			return acc, err
		}
	}
	res, err := preview.AcceptWith(a.runner, repo, it, orDefault(o.by, a.author()), a.now(), a.logger(), opts)
	if err != nil {
		return nil, err
	}
	if opts.Orchestrator && res.Resumed && !workitem.IsOrchestrator(res.DoneBy) {
		return nil, notOrchestratorsToResume(it.ID, res)
	}
	acc := &accepted{Acceptance: res, wip: strings.TrimSuffix(repo.Manifest.Layout["wip"], "/") + "/", flow: repo.Flow()}
	messagesToClose(repo, it, acc)
	res.DryRun = o.dryRun
	if !o.dryRun {
		res.By = orDefault(o.by, a.author())
	}
	// every acceptance commits the shared set and leaves the rest as it is;
	// --yes, by hand from the shell, includes the rest in the acceptance
	// commit (ADR-0248)
	res.IncludesUncommitted = a.yes && o.batch == "" && o.lane == "" && !opts.Orchestrator
	// under pull-request acceptance the merge is made through the remote,
	// here or by flai serve, as the token can be read (ADR-0170)
	if res.Remote != nil {
		res.Remote.ThroughServe = !a.remoteRoute(repo).direct
	}
	if len(res.Blockers) > 0 && !o.dryRun {
		return nil, fmt.Errorf("%s cannot be accepted yet: %s", it.ID, strings.Join(res.Blockers, "; "))
	}
	if o.dryRun {
		return acc, nil
	}
	acc.ClosedMessages, acc.closing = nil, nil
	useGit, hasBranch := a.inGitWorkTree(repo.MainRoot), res.Branch != ""
	// what the acceptance commits from the main checkout passes the lint
	// its fix leaves, or nothing changes (S-0367, TH-0413)
	if useGit {
		if paths, ok := a.previewedToLint(it.ID, repo, res, leftUncommitted(res)); ok {
			linted, err := a.refuseUnfixedUncommitted(context.Background(), it, repo, res, paths)
			if err != nil {
				return nil, err
			}
			acc.linted = linted
		}
	}
	if res.CommitOnly {
		return a.finishCommit(repo, it, acc, o, a.answerRelease(repo, it, useGit))
	}

	// 0. bring the story branch into the main branch (ADR-0019): under
	// pull-request acceptance by merging its pull request on the forge and
	// bringing main up to origin's (ADR-0170); a resumed acceptance's merge
	// is behind it
	var changed []string // what the merge brought, for the stories still open
	switch {
	case it.Type != workitem.Story:
	case repo.Manifest.Acceptance.PullRequest():
		// the merge is made on the forge, so no rebase here would meet the
		// shared set: it goes with the acceptance commit (ADR-0248)
		if res.Remote != nil && useGit {
			if changed, err = a.acceptThroughRemote(context.Background(), repo, it, res); err != nil {
				return nil, err
			}
		}
	default:
		before := ""
		if hasBranch {
			// the shared set the story's change would overwrite goes on the
			// main branch first, so the rebase settles it (ADR-0248)
			if err := a.commitSharedBeforeMerge(repo, it, res, acc.linted); err != nil {
				return nil, err
			}
			before = a.headOf(repo.MainRoot)
		}
		merged, err := a.mergeStoryBranch(repo, it.ID)
		if err != nil {
			met := a.logAcceptConflict(repo, it.ID, err)
			// every acceptance that lands here sends a stop back to the
			// story's agent; the queue's landing keeps its own send back
			// (ADR-0248)
			if o.batch == "" {
				return nil, a.sendBackUnsettled(repo, it, res.By, err, met)
			}
			return nil, err
		}
		res.Merged = merged
		if merged {
			a.acceptStep(it, "merged", res.Branch+" rebased and fast-forwarded into the main branch")
			if before != "" {
				if changed, err = a.changedSince(repo.MainRoot, before); err != nil {
					a.logger().Warn("overlap notices not sent", "component", "accept", "item", it.ID, "err", err)
				}
			}
		}
	}
	// 0a. a story accepted by hand leaves the merge queue (ADR-0173); one
	// the queue lands is recorded landed, its batch kept (ADR-0176), and so
	// is one the validating lane lands (ADR-0394)
	if it.Type == workitem.Story {
		a.leaveQueue(repo, it.ID, o, res.By)
	}
	// 0b. what flai release --evaluate answers before the acceptance, after
	// the merge, which brings no acceptance of its own, nor, under
	// pull-request acceptance, the ones origin's main brought (ADR-0211)
	answered := a.answerRelease(repo, it, useGit)

	// 1. done (epics: walk through review if needed)
	from := it.Status
	done := func(items []*workitem.Item, board *workitem.Board) error {
		for _, st := range preview.StepsToAccept(repo.Flow(), it.Type, it.Status) {
			if _, err := repo.Move(it, st, workitem.MoveOptions{By: orDefault(o.by, a.author()), Now: a.now(), Items: items, Board: board}); err != nil {
				return err
			}
		}
		// the orchestrator's evidence goes into the acceptance commit with
		// the story (ADR-0093)
		if opts.Orchestrator {
			it.Body = withNotesSection(it.Body, orchestratorNotes(res, enqueued, a.now()))
		}
		// so does the operator's acceptance without the tiers marked queue
		// (ADR-0221)
		if opts.WithoutQueueTiers && res.QueueTiersWhy != "" {
			it.Body = withNotesSection(it.Body, withoutQueueTiersNotes(res, a.now()))
		}
		// and the operator's acceptance without the kluster gate (ADR-0254
		// §5a)
		if opts.WithoutKluster && res.KlusterWhy != "" {
			it.Body = withNotesSection(it.Body, withoutKlusterNotes(res, a.now()))
		}
		if err := repo.Save(it); err != nil {
			return err
		}
		_, err := repo.RollUp(it)
		return err
	}
	if !res.Resumed {
		if it.Type == workitem.Story {
			// a story moves on the board and the items read inside the board
			// lock, and the board, normalised, is written before the lock
			// goes, so an acceptance does not write back a board read before
			// another write (ADR-0306); the saves inside take only the items
			// lock, and the lock is let go before the epic follows
			err = repo.UpdateBoard(a.now().Format("2006-01-02"), func(b *workitem.Board, items []*workitem.Item) error {
				return done(items, b)
			})
		} else {
			// an epic's acceptance moves no story and writes no board, so it
			// reads no board and takes no board lock: a move reads the board
			// only for a story
			var items []*workitem.Item
			if items, err = repo.List(false); err == nil {
				err = done(items, nil)
			}
		}
		if err != nil {
			return nil, err
		}
	}
	res.Status = it.Status
	a.acceptStep(it, "done", it.ID+" moved to "+it.Status)
	// 1a. the story's epic follows it, to done with its last open story
	// (S-0200); the story's roll-up has already summed the epic's usage
	if it.Type == workitem.Story && !res.Resumed {
		if res.Epic, err = a.followAccepted(repo, it, from, orDefault(o.by, a.author())); err != nil {
			return nil, err
		}
	}
	// 2. archive
	items, _ := repo.List(false)
	ap, err := repo.PlanArchive(items, preview.ArchivedIn(repo.Flow(), items, it.ID, res.Epic))
	if err != nil {
		return nil, err
	}
	if err := repo.Archive(ap); err != nil {
		return nil, err
	}
	res.Archived = len(ap.Items)
	a.acceptStep(it, "archived", fmt.Sprintf("%d item(s) and the narrative archived", res.Archived))
	archived := make([]string, len(ap.Items))
	for i, x := range ap.Items {
		archived[i] = x.ID
	}
	if err := a.resolveAccepted(repo, it, res, archived, o.by); err != nil {
		return nil, err
	}
	if err := a.closeAccepted(repo, it, acc, archived, o.by); err != nil {
		return nil, err
	}
	if err := a.refreshIndex(repo); err != nil {
		return nil, err
	}
	if !useGit {
		return acc, nil
	}
	// 3. commit: the item, the archive, and nothing else. No release is
	// computed, no tag created, no push made (S-0087) — that is a publish, a
	// deliberate step of its own over everything accumulated on main, not
	// tied to any one item's acceptance. See flai release --pending.
	if err := a.commitAcceptance(repo, it, res, o.trailers, acc.linted); err != nil {
		return nil, err
	}
	// 3a. say so when the acceptance changed what flai release --evaluate
	// answers (ADR-0211)
	a.releaseDue(repo, it, answered, res.By)
	// 4. tell the stories still open what changed under their claim (S-0132)
	a.tellAccepted(repo, it, res, orDefault(o.by, a.author()), changed)
	// 5. bring the main checkout's installs up to what it changed (ADR-0185)
	acc.Installs = a.installAccepted(repo, it, changed)
	return acc, nil
}

// leaveQueue takes story, which by accepted with o, out of the merge queue
// in the main checkout's .flai-cache and records its outcome: by hand,
// marking dropped the batch that holds it; as the landing of merge queue
// batch o.batch, recording it landed there and keeping the batch (ADR-0176);
// as the validating lane's landing on state job o.lane, recording it landed
// by that job, its approval spent (ADR-0394). The story is merged by then, so
// a state that cannot be written is warned of, and the acceptance goes on.
func (a *app) leaveQueue(repo *workitem.Repo, story string, o acceptOptions, by string) {
	var err error
	switch {
	case o.batch != "":
		_, err = mergequeue.Landed(repo.CacheDir(), story, o.batch, by, a.now())
	case o.lane != "":
		_, err = mergequeue.Update(repo.CacheDir(), func(s *mergequeue.State) error {
			s.Dequeue(story)
			s.RecordOutcome(mergequeue.Outcome{Story: story, Outcome: mergequeue.OutcomeLanded, At: a.now(), Detail: fmt.Sprintf("landed by the validating lane's state job %s as %s", o.lane, by)})
			return nil
		})
	default:
		_, err = mergequeue.AcceptedByHand(repo.CacheDir(), story, by, a.now())
	}
	if err != nil {
		a.logger().Warn("accepted story not taken out of the merge queue", "component", "accept", "item", story, "batch", o.batch, "lane", o.lane, "err", err)
	}
}

// notOrchestratorsToResume is the refusal of the orchestrator's acceptance of
// id, done already, whose move to done someone else made: finishing it is the
// operator's, and the refusal names who made it (ADR-0189).
func notOrchestratorsToResume(id string, res *preview.Acceptance) error {
	left := "is done but was never archived"
	if res.CommitOnly {
		left = "is done and archived but its acceptance was never committed"
	}
	who := res.DoneBy
	if who == "" {
		who = "no one its transitions name"
	}
	return fmt.Errorf("rule: %s %s, and %s moved it to done; the orchestrator finishes only an acceptance it made itself, so the operator completes this acceptance with flai accept %s (ADR-0189)", id, left, who, id)
}

// logAcceptConflict writes a line of the conflict log (S-0337) when err is
// the acceptance's own rebase of story's branch stopped on conflicts, with
// the files flai resolves itself left out of its paths and the main branch's
// head (S-0922), and answers it; nil when there is none: a rebase found in
// progress, any other refusal, or a stop on files flai resolves alone.
func (a *app) logAcceptConflict(repo *workitem.Repo, story string, err error) *storygit.Conflict {
	var stop *syncStopped
	if !errors.As(err, &stop) || !stop.RebaseInProgress || stop.Found {
		return nil
	}
	c := storygit.Conflict{At: a.now(), Story: story, Where: storygit.WhereAccept, Paths: stop.Conflicts, Main: a.headOf(repo.MainRoot)}
	logged, ok := storygit.RecordConflict(repo.CacheDir(), c, issues.SyncFiles(repo, story, a.runner, a.now), a.logger())
	if !ok {
		return nil
	}
	return &logged
}

// sentBack is an acceptance of a story it sent back to in-progress over a
// rebase it could not settle (ADR-0248): its text, and for flai accept
// --json, which prints it as {"refused": {...}} and exits 4, the branch, the
// paths, and the thread its agent is told on.
type sentBack struct {
	ID        string   `json:"id"`
	Reason    string   `json:"reason"`
	SentBack  bool     `json:"sent_back"`
	Branch    string   `json:"branch"`
	Base      string   `json:"base"`
	Conflicts []string `json:"conflicts"`
	Thread    string   `json:"thread"`
	// Merge is the story's rebase merge the acceptance handed its stop to,
	// which waits in the story's worktree for the merger (ADR-0400 §5).
	Merge *storygit.MergeReport `json:"merge,omitempty"`
}

// Error is the send back's text.
func (e *sentBack) Error() string { return e.Reason }

// sendBackUnsettled answers the acceptance of story it, by by, after err
// (ADR-0248). When err is the acceptance's own rebase of the story's branch,
// stopped on conflicts the merge steps did not settle, it aborts the rebase,
// which leaves the branch and the main branch as they were, moves the story
// back to in-progress as flai with a reason naming the paths, and opens one
// thread on it naming them and the branch, for flai serve to start its agent
// on, and commits what the move and the thread wrote to the main checkout on
// the main branch, by path, a commit that fails only warned of (S-0922); the
// answer is a *sentBack saying so. While the merger can run, it does not
// abort that rebase, which stopped in the story's worktree: it records the
// stop as the story's rebase merge and leaves the rebase waiting there for
// the merger, on the story's branch, and the reason and the thread say so,
// in place of naming the abort (ADR-0400 §5); a stop it cannot record is
// aborted as before. A rebase the sync found already in
// progress in the worktree, which the acceptance did not start, is left as it
// is and the story sent back the same way, for its agent to finish or abort:
// no acceptance tells the operator to resolve one. When met, the conflict
// log's line of the stop, repeats an earlier send back of the story over the
// same paths with only flai's commits on the main branch between, the thread
// asks the operator too (sendback.Escalate, S-0922). Any other err is
// answered as it is.
func (a *app) sendBackUnsettled(repo *workitem.Repo, it *workitem.Item, by string, err error, met *storygit.Conflict) error {
	var stop *syncStopped
	if !errors.As(err, &stop) || !stop.RebaseInProgress {
		return err
	}
	branch, who, back := storyBranch(it.ID), acceptanceBy(it.ID, by), sendback.Target(repo.Flow(), it)
	stopped := fmt.Sprintf("the rebase of %s onto %s stopped", branch, stop.Base)
	if stop.Found {
		stopped = fmt.Sprintf("a rebase of %s was already in progress in %s", branch, stop.Worktree)
	}
	if len(stop.Conflicts) > 0 {
		stopped += " on conflicts in " + workitem.Shorten(stop.Conflicts, 10)
	}
	did := "it aborted the rebase"
	var merge *upgrade.RebaseMerge
	if !stop.Found {
		merge = a.handAcceptStop(repo, it.ID, by, stop)
	}
	switch {
	case stop.Found:
		did = "it left that rebase as it found it"
	case merge != nil:
		did = fmt.Sprintf("the merger has the conflicts: %s; the rebase waits in %s", merge.Waits(), stop.Worktree)
	default:
		if aerr := storygit.AbortRebase(a.runner, repo.WorktreePath(it.ID), branch); aerr != nil {
			return fmt.Errorf("%w; %s could not send %s back to %s, since %w", err, who, it.ID, back, aerr)
		}
	}
	reason := fmt.Sprintf("%s, which %s cannot settle, so %s; its agent settles it in the worktree and syncs it with flai stream sync %s", stopped, who, did, it.ID)
	if merge != nil {
		reason = fmt.Sprintf("%s, which %s cannot settle, so %s; once every file is approved, its agent continues it with flai stream sync %s and closes out again (ADR-0400)", stopped, who, did, it.ID)
	}
	// what the send back writes is committed on the main branch, so that the
	// agent's sync rebases onto what the next acceptance sees (S-0922)
	writes := sendback.Begin(a.runner, repo, it.ID)
	if _, merr := repo.Transition(it, back, storygit.SentBackAuthor, reason, a.now()); merr != nil {
		return fmt.Errorf("%s, and %s could not move %s back to %s: %w; the operator moves it with flai move %s %s --reason %q", stopped, who, it.ID, back, merr, it.ID, back, reason)
	}
	th, terr := a.openSentBack(repo, it.ID, branch, who, stop, merge)
	if terr != nil {
		writes.Commit(a.logger(), it.Path)
		return fmt.Errorf("%s was sent back to %s: %s, and %s; but its thread could not be opened: %w; tell its agent with flai thread new --on %s", it.ID, back, stopped, did, terr, it.ID)
	}
	a.logger().Info("story sent back from its acceptance", "component", "accept", "item", it.ID, "by", by, "branch", branch, "paths", stop.Conflicts, "found", stop.Found, "thread", th.ID)
	// a stop the merger has is the merger's to settle, not the operator's
	repeats := ""
	if merge == nil {
		repeats = a.escalateRepeat(repo, th.ID, met)
	}
	writes.Commit(a.logger(), it.Path, th.Path)
	state := fmt.Sprintf("flai aborted the rebase, so %s and %s are as they were", branch, stop.Base)
	if stop.Found {
		state = fmt.Sprintf("flai left the rebase in %s as it found it", stop.Worktree)
	}
	sb := &sentBack{
		ID: it.ID, SentBack: true, Branch: branch, Base: stop.Base, Conflicts: nonNil(stop.Conflicts), Thread: th.ID,
		Reason: fmt.Sprintf("%s was sent back to %s: %s, which %s cannot settle; %s, and its agent resolves them on %s (ADR-0248)%s",
			it.ID, back, stopped, who, state, th.ID, repeats),
	}
	if merge != nil {
		sb.Merge = merge.Report(true)
		sb.Reason = fmt.Sprintf("%s was sent back to %s: %s, which %s cannot settle; the merger has them: %s; the rebase waits in %s, and once every file is approved its agent continues it with flai stream sync %s and closes out again, told on %s (ADR-0400)",
			it.ID, back, stopped, who, merge.Waits(), stop.Worktree, it.ID, th.ID)
	}
	return sb
}

// escalateRepeat asks the operator on the send back's thread id when met,
// the conflict log's line of the acceptance's stop, repeats an earlier send
// back of its story (sendback.Escalate, S-0922), and answers what the send
// back's words add for it; "" when met is nil or no repeat. One it cannot
// judge or write is warned of, and the send back stands.
func (a *app) escalateRepeat(repo *workitem.Repo, id string, met *storygit.Conflict) string {
	if met == nil {
		return ""
	}
	prev, err := sendback.Escalate(a.runner, repo, id, *met, a.now())
	if err != nil {
		a.logger().Warn("repeated send back not told to the operator", "component", "accept", "item", met.Story, "thread", id, "err", err.Error())
		return ""
	}
	if prev == nil {
		return ""
	}
	a.logger().Info("repeated send back told to the operator", "component", "accept", "item", met.Story, "thread", id, "paths", met.Paths, "earlier", prev.At, "earlier_main", prev.Main, "main", met.Main)
	return fmt.Sprintf("; it repeats the send back at %s over the same paths with only flai's commits on the main branch since, so %s awaits the operator, and flai serve leaves it open once %s is back in review",
		prev.At.UTC().Format(workitem.TimeFormat), id, met.Story)
}

// acceptanceBy names the acceptance of story by by, as the send back's words
// do: "the acceptance of S-nnnn by alex", or without by when no one is named.
func acceptanceBy(story, by string) string {
	if by == "" {
		return "the acceptance of " + story
	}
	return fmt.Sprintf("the acceptance of %s by %s", story, by)
}

// openSentBack opens the thread that tells story's agent of the send back of
// its branch by who over stop (ADR-0248), or adds the same words to the one
// still open from an earlier send back. The entry carries the operator's
// Rebase and resolve of story beside its words (ADR-0402).
func (a *app) openSentBack(repo *workitem.Repo, story, branch, who string, stop *syncStopped, merge *upgrade.RebaseMerge) (*threads.Thread, error) {
	text := sentBackText(story, branch, who, stop)
	if merge != nil {
		text = sentBackMergerText(story, branch, who, stop, merge)
	}
	return sendback.Thread(repo, story, storygit.SentBackTitle(branch, stop.Base, stop.Conflicts), text, a.now(), actions.RebaseAndResolve(story))
}

// sentBackText is what the send back's thread tells story's agent: what
// stopped, by whose acceptance, each path, and how the agent settles them
// and comes back to review; for a rebase the acceptance found already in
// progress, that it left it as it was and how to finish or abort it.
func sentBackText(story, branch, who string, stop *syncStopped) string {
	var b strings.Builder
	if stop.Found {
		fmt.Fprintf(&b, "%s found a rebase of `%s` already in progress in `%s`, which it did not start and left as it was", capitalize(who), branch, stop.Worktree)
	} else {
		fmt.Fprintf(&b, "%s rebased `%s` onto `%s`, and the rebase stopped on conflicts that the merge of the issue files, the ADR index, the issue summary, the shared markdown files, and the Go files whose sides only add declarations did not settle", capitalize(who), branch, stop.Base)
	}
	if len(stop.Conflicts) > 0 {
		b.WriteString(", in:\n\n")
		for _, p := range stop.Conflicts {
			fmt.Fprintf(&b, "- `%s`\n", p)
		}
		b.WriteString("\n")
	} else {
		b.WriteString(".\n\n")
	}
	if stop.Found {
		fmt.Fprintf(&b, "flai moved %s back to in-progress. "+
			"This thread is for %s's agent, which settles the conflicts; the operator does not. "+
			"In its worktree, resolve each path that still conflicts, `git add` it, and run `flai stream sync %s`, which continues the rebase, or run `git rebase --abort` and then `flai stream sync %s`; "+
			"then close out and move %s to review again. flai serve resolves this thread once %s is back in review. %s",
			story, story, story, story, story, story, sendback.RebaseAgain(story))
		return b.String()
	}
	fmt.Fprintf(&b, "flai aborted the rebase, so `%s` and `%s` are as they were, and moved %s back to in-progress. "+
		"This thread is for %s's agent, which settles the conflicts; the operator does not. "+
		"In its worktree, run `flai stream sync %s`, resolve each path it stops on, `git add` it, and run `flai stream sync %s` again, which continues the rebase; "+
		"then close out and move %s to review again. flai serve resolves this thread once %s is back in review. %s",
		branch, stop.Base, story, story, story, story, story, story, sendback.RebaseAgain(story))
	return b.String()
}

// capitalize is s with its first letter upper-cased, to open a sentence.
func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// finishCommit completes the acceptance of it, done and archived, whose
// commit failed (I-0100): steps 3 to 5 only, with no merge, no transition,
// and no archive, since those happened. answered is what flai release
// --evaluate answered before the commit, nil when it was not evaluated.
func (a *app) finishCommit(repo *workitem.Repo, it *workitem.Item, acc *accepted, o acceptOptions, answered *release.Evaluation) (*accepted, error) {
	res := acc.Acceptance
	// the threads and conversations the run that archived left open: an
	// older flai's, or one whose resolving or closing failed
	all, err := repo.List(true)
	if err != nil {
		return nil, err
	}
	archived := preview.ThreadItemsIn(repo.Flow(), all, it, res.Epic)
	if err := a.resolveAccepted(repo, it, res, archived, o.by); err != nil {
		return nil, err
	}
	if err := a.closeAccepted(repo, it, acc, archived, o.by); err != nil {
		return nil, err
	}
	if err := a.commitAcceptance(repo, it, res, o.trailers, acc.linted); err != nil {
		return nil, err
	}
	a.releaseDue(repo, it, answered, res.By)
	// The merge is behind this run, so what it changed cannot be read from
	// the head before it as step 0 reads it. The paths are taken from the
	// story's commits instead, outside the wip folder: what its branch
	// brought into the main branch.
	var changed []string
	if it.Type == workitem.Story {
		committed, err := storygit.Committed(a.runner, repo)
		if err != nil {
			a.logger().Warn("overlap notices not sent", "component", "accept", "item", it.ID, "err", err)
		}
		changed = committed[it.ID]
	}
	a.tellAccepted(repo, it, res, orDefault(o.by, a.author()), changed)
	acc.Installs = a.installAccepted(repo, it, changed)
	return acc, nil
}

// resolveAccepted is step 2a: it resolves the threads still open or answered
// on the items the acceptance of it archived, as by, with the acceptance as
// the reason, so that none is left open on an archived item (I-0073). The
// thread files go into the acceptance commit.
func (a *app) resolveAccepted(repo *workitem.Repo, it *workitem.Item, res *preview.Acceptance, archived []string, by string) error {
	resolved, err := threads.ResolveOnItems(repo, archived, orDefault(by, a.author()), it.ID+" was accepted", a.now())
	if err != nil {
		return fmt.Errorf("resolve the threads on what the acceptance of %s archived: %w\n%s, but not committed; once the thread above is fixed, run flai accept %s to resolve the threads left and commit", it.ID, err, acceptedState(it.ID, res), it.ID)
	}
	res.ResolvedThreads = resolved
	if len(resolved) > 0 {
		a.acceptStep(it, "threads", "resolved "+strings.Join(resolved, ", ")+", open or answered on what it archived")
	}
	return nil
}

// closeAccepted is step 2b: it closes the conversations still open of the
// stories the acceptance of it archived (ADR-0120), as by: the accepted
// story's as "<id> was accepted", and those of the cancelled stories of an
// epic archived with it as "<id> was archived", which is what happened to
// them. The files go into the acceptance commit.
func (a *app) closeAccepted(repo *workitem.Repo, it *workitem.Item, acc *accepted, archived []string, by string) error {
	by = orDefault(by, a.author())
	open, err := openConversations(repo, archived)
	var closed, rest []string
	if err == nil {
		closed, err = messages.CloseOn(repo, []string{it.ID}, by, "accepted", a.now())
	}
	if err == nil {
		rest, err = messages.CloseOn(repo, archived, by, "archived", a.now())
	}
	if err != nil {
		return fmt.Errorf("close the conversations of what the acceptance of %s archived: %w\n%s, but not committed; once the conversation above is fixed, run flai accept %s to close the conversations left and commit", it.ID, err, acceptedState(it.ID, acc.Acceptance), it.ID)
	}
	closed = append(closed, rest...)
	sort.Strings(closed)
	acc.ClosedMessages, acc.closing = closed, closingLines(among(open, closed), archived)
	if len(closed) > 0 {
		a.acceptStep(it, "messages", "closed "+strings.Join(closed, ", ")+", open on what it archived")
	}
	return nil
}

// messagesToClose sets on acc the conversations still open of the stories
// accepting it archives, which the acceptance closes (ADR-0120). One that
// cannot be read is a blocker, as a thread is: the acceptance would stop on
// it after archiving.
func messagesToClose(repo *workitem.Repo, it *workitem.Item, acc *accepted) {
	all, err := repo.List(true)
	if err != nil {
		acc.Blockers = append(acc.Blockers, fmt.Sprintf("cannot list the items to find the conversations accepting %s closes: %v", it.ID, err))
		return
	}
	ids := preview.ThreadItemsIn(repo.Flow(), all, it, acc.Epic)
	open, err := openConversations(repo, ids)
	if err != nil {
		acc.Blockers = append(acc.Blockers, fmt.Sprintf("cannot read the conversations of what accepting %s archives, which it closes: %v; fix the conversation file it names", it.ID, err))
		return
	}
	for _, c := range open {
		acc.ClosedMessages = append(acc.ClosedMessages, c.ID)
	}
	acc.closing = closingLines(open, ids)
}

// openConversations are the conversations still stored open that name one of
// ids, in ID order: those messages.CloseOn closes on the same IDs.
func openConversations(repo *workitem.Repo, ids []string) ([]*messages.Conversation, error) {
	leaving := canonicalSet(ids)
	all, err := messages.List(repo)
	if err != nil {
		return nil, err
	}
	var out []*messages.Conversation
	for _, c := range all {
		if c.Status != messages.StatusClosed && (leaving[workitem.CanonicalID(c.From)] || leaving[workitem.CanonicalID(c.To)]) {
			out = append(out, c)
		}
	}
	return out, nil
}

// closingLines names each conversation of convs as the text output does: its
// ID and the story of its two that is not among ids, the one it was open
// with, or both stories when both are.
func closingLines(convs []*messages.Conversation, ids []string) []string {
	leaving := canonicalSet(ids)
	var lines []string
	for _, c := range convs {
		from, to := leaving[workitem.CanonicalID(c.From)], leaving[workitem.CanonicalID(c.To)]
		switch {
		case from && to:
			lines = append(lines, c.ID+", open between "+c.From+" and "+c.To)
		case to:
			lines = append(lines, c.ID+", open with "+c.From)
		default:
			lines = append(lines, c.ID+", open with "+c.To)
		}
	}
	return lines
}

// among are the conversations of convs whose IDs ids lists.
func among(convs []*messages.Conversation, ids []string) []*messages.Conversation {
	var out []*messages.Conversation
	for _, c := range convs {
		if slices.Contains(ids, c.ID) {
			out = append(out, c)
		}
	}
	return out
}

// canonicalSet is ids in canonical form, as a set.
func canonicalSet(ids []string) map[string]bool {
	set := make(map[string]bool, len(ids))
	for _, id := range ids {
		set[workitem.CanonicalID(id)] = true
	}
	return set
}

// commitSharedBeforeMerge is the acceptance's commit of the shared set
// before the merge (ADR-0248): when the story's change, the main branch to
// its branch from the commit they share, would overwrite a file of
// res.SharedUncommitted, the main checkout's uncommitted files under wip,
// design, and the shared paths, it runs the lint fix over them and commits
// them all on the main branch under sharedSubject, so that the rebase
// settles each such path by its own rules in place of git refusing to
// overwrite it. The rest stays as it is, out of the fix and the commit, and
// so do atomicfile's temporary files, which a write in progress may rename
// away while git stages the set (I-0391). When the change would overwrite
// none, nothing is committed here: the shared set goes with the acceptance
// commit. A commit that fails refuses the acceptance, before anything is
// merged, with git's output and what to do.
func (a *app) commitSharedBeforeMerge(repo *workitem.Repo, it *workitem.Item, res *preview.Acceptance, linted lintedFiles) error {
	shared := withoutTemporary(res.SharedUncommitted)
	if len(shared) == 0 {
		return nil
	}
	main, err := storygit.MainBranch(a.runner, repo.MainRoot)
	if err != nil {
		return fmt.Errorf("find the main branch to see whether %s's change overwrites the main checkout's uncommitted files under wip and design: %w", it.ID, err)
	}
	overwritten, err := storygit.ChangedAmong(a.runner, repo.MainRoot, main, res.Branch, shared)
	if err != nil {
		return fmt.Errorf("cannot %w; nothing is merged, so fix that and run flai accept %s again", err, it.ID)
	}
	if len(overwritten) == 0 {
		return nil
	}
	// nothing has changed the checkout since the preview read it but the
	// preflight fix, which changes no file's place (S-0609)
	if paths, ok := a.previewedToLint(it.ID, repo, res, res.Uncommitted); ok {
		a.fixPaths(context.Background(), it.ID, repo.Root, paths, linted)
	}
	subject := sharedSubject(it.ID)
	if out, err := storygit.RunPastIndexLock(a.runner, repo.Root, sharedAddArgs(shared)...); err != nil {
		return notCommittedShared(it.ID, "stage", gitSaid(out, err))
	}
	if out, err := storygit.RunPastIndexLock(a.runner, repo.Root, "commit", "-q", "-m", subject); err != nil {
		return notCommittedShared(it.ID, "commit", gitSaid(out, err))
	}
	a.acceptStep(it, "committed-shared", fmt.Sprintf("%s: %s, which %s would overwrite, with the rest of the shared set", subject, strings.Join(overwritten, ", "), res.Branch))
	return nil
}

// sharedSubject is the subject of the commit of the main checkout's shared
// set an acceptance of id makes before the merge (ADR-0248).
func sharedSubject(id string) string {
	return fmt.Sprintf("chore: [%s] commit the main checkout's wip and design before accepting", id)
}

// notCommittedShared is the refusal of id's acceptance whose commit of the
// shared set before the merge failed at step, stage or commit, with what git
// said: nothing is merged, and the acceptance is run again once that is
// resolved.
func notCommittedShared(id, step, said string) error {
	return fmt.Errorf("%s the main checkout's uncommitted files under wip, design, and the shared paths before accepting %s: %s\nnothing is merged and the story stays in review; once git's error above is resolved, run flai accept %s again", step, id, said, id)
}

// commitAcceptance is step 3: it writes the generated files again in the
// main checkout from the files it is about to commit (ADR-0363), runs the
// lint fix over what the main checkout has not committed (S-0367), and
// commits everything there under the acceptance's subject, but the rest, the
// uncommitted files outside the shared set, which every acceptance leaves as
// they are unless --yes includes them (S-0402, ADR-0248), and atomicfile's
// temporary files, which another process's write may rename away while git
// stages the rest (I-0391). git add and git commit are run again while
// another git process holds the index lock (I-0100). A commit that fails
// even so says what the acceptance has done and how to finish it.
func (a *app) commitAcceptance(repo *workitem.Repo, it *workitem.Item, res *preview.Acceptance, trailers []string, linted lintedFiles) error {
	left := leftUncommitted(res)
	a.writeGeneratedAgain(repo, it)
	a.fixUncommitted(context.Background(), it.ID, repo.Root, left, linted)
	if _, err := storygit.RunPastIndexLock(a.runner, repo.Root, addArgs(left)...); err != nil {
		return notCommitted(it.ID, res, "not yet staged", err)
	}
	msg := acceptSubject(it.ID, preview.ArchivesEpic(repo.Flow(), res.Epic), res.Epic)
	for _, t := range trailers {
		msg += "\n\n" + t
	}
	if _, err := storygit.RunPastIndexLock(a.runner, repo.Root, "commit", "-q", "-m", msg); err != nil {
		return notCommitted(it.ID, res, "staged", err)
	}
	a.acceptStep(it, "committed", firstLine(msg))
	return nil
}

// writeGeneratedAgain writes the generated files, the issues summary and the
// ADR index, again in repo's main checkout from the files there, the merged
// branch's and the uncommitted shared set together, for the acceptance commit
// of it to carry those that differ from the head's (ADR-0363). One that
// cannot be written is logged and the acceptance goes on.
func (a *app) writeGeneratedAgain(repo *workitem.Repo, it *workitem.Item) {
	differ, err := storygit.WriteGeneratedAgain(a.runner, repo.Root, issues.FilesIn(repo, repo.Root, a.runner, a.now), "before the acceptance commit")
	if err != nil {
		a.logger().Warn("the generated files not written again before the acceptance commit", "component", "accept", "item", it.ID, "err", err)
	}
	if len(differ) > 0 {
		a.acceptStep(it, "regenerated", strings.Join(differ, ", ")+" written again from the files the acceptance commits")
	}
}

// answerRelease is what flai release --evaluate answers in the checkout of
// repo now, for the acceptance of it, a story, to tell afterwards whether it
// changed the answer (ADR-0211). It is nil, evaluating nothing, for an epic,
// whose acceptance adds no pending story, and outside git; and nil, warned
// of, when the evaluation fails, which never fails the acceptance.
func (a *app) answerRelease(repo *workitem.Repo, it *workitem.Item, useGit bool) *release.Evaluation {
	if it.Type != workitem.Story || !useGit {
		return nil
	}
	ev, err := release.EvaluateRepo(a.runner, repo.Root, repo.Manifest, repo)
	if err != nil {
		a.logger().Warn("release not evaluated, so no release-due event", "component", "accept", "item", it.ID, "err", err)
		return nil
	}
	return &ev
}

// releaseDue is step 3a: once the acceptance of it by by is committed, it
// evaluates the release again and, when the answer differs from before,
// appends one release-due event with both answers to the event log
// (ADR-0211). Nothing is evaluated when before is nil; an evaluation or an
// append that fails is warned of, and the acceptance stands as it is.
func (a *app) releaseDue(repo *workitem.Repo, it *workitem.Item, before *release.Evaluation, by string) {
	if before == nil {
		return
	}
	after := a.answerRelease(repo, it, true)
	if after == nil || before.SameAnswer(after) {
		return
	}
	e := inbox.ReleaseDueEvent(it.ID, it.Title, by, before.Answer(), after.Answer())
	if err := inbox.AppendEvent(repo, e); err != nil {
		a.logger().Warn("release-due event not logged", "component", "accept", "item", it.ID, "err", err)
		return
	}
	a.acceptStep(it, "release-due", "flai release --evaluate answered "+before.Answer()+" and now answers "+after.Answer())
}

// acceptSubject is the subject of the acceptance commit of id, naming the
// epic that followed it to done when archived says it did.
func acceptSubject(id string, archived bool, epic *workitem.Followed) string {
	subject := fmt.Sprintf("chore: [%s] accept and archive", id)
	if archived {
		subject += ", with " + epic.ID
	}
	return subject
}

// notCommitted is the error of an acceptance of id whose commit failed with
// err, git's whole output in it: what is done, where its changes are, and
// that flai accept finishes it.
func notCommitted(id string, res *preview.Acceptance, changes string, err error) error {
	return fmt.Errorf("commit the acceptance of %s: %w\n%s, and its changes are %s in the main checkout but not committed; once git's error above is resolved, run flai accept %s to commit them", id, err, acceptedState(id, res), changes, id)
}

// acceptedState says what the acceptance of id has done: done and archived,
// and its branch merged when it was.
func acceptedState(id string, res *preview.Acceptance) string {
	state := id + " is done and archived"
	if res.Merged {
		state = res.Branch + " is merged and " + state
	}
	return state
}

// tellAccepted is step 4: it tells the stories still open which of changed
// their claims cover (S-0132).
func (a *app) tellAccepted(repo *workitem.Repo, it *workitem.Item, res *preview.Acceptance, by string, changed []string) {
	res.Overlaps = a.tellOverlaps(repo, it, by, changed)
	if len(res.Overlaps) > 0 {
		ids := make([]string, len(res.Overlaps))
		for i, n := range res.Overlaps {
			ids[i] = n.ID
		}
		a.acceptStep(it, "told", "told "+strings.Join(ids, ", ")+" which changed paths their claims cover")
	}
}

// acceptance is what o adds to the acceptance preview of it, after refusing
// what o may not ask: under FLAI_ROLE=orchestrate an acceptance as anyone but
// the orchestrator, --verified or --evidence for anyone else, the
// orchestrator's acceptance while orchestration.permissions.accept_reviews is
// off, and its real run without evidence or with evidence that cannot be read
// (ADR-0093); --batch under pull-request acceptance, which has no merge
// queue, beside --verified, whose place it takes, or under
// FLAI_ROLE=orchestrate, since the orchestrator never lands a story by hand,
// while the orchestrator's landing from a batch needs no evidence (ADR-0176);
// --lane beside --batch or --verified, or under FLAI_ROLE=orchestrate, while
// the orchestrator's landing from the validating lane needs no evidence
// either (ADR-0394);
// the orchestrator's acceptance but as the queue's landing, a dry run, or the
// finishing of a story done already, while the merge queue batches, since it
// enqueues a story instead (S-0403); and --without-queue-tiers with
// --batch or by the orchestrator, whose acceptances the tiers marked queue
// do not gate (ADR-0221), and --without-kluster with either, the operator's alone
// (ADR-0254 §5a), and either with --lane. For the operator's acceptance it
// says whether the merge queue batches, so that the preview gates it on
// those tiers, and for every acceptance of a story whether the kluster and
// checks host actions are on,
// so that the preview gates it on the story's deploy. The finishing of a
// story done already needs no evidence, since the acceptance that moved it to
// done wrote its own
// (ADR-0189). For the queue's
// landing, or the lane's, of a story the orchestrator enqueued with its
// evidence, and no --evidence, it is also that enqueue, whose evidence the
// acceptance takes.
func (a *app) acceptance(repo *workitem.Repo, it *workitem.Item, o acceptOptions) (preview.AcceptOptions, mergequeue.Enqueued, error) {
	none := mergequeue.Enqueued{}
	// the orchestrator's container reads no host action, so it cannot tell
	// whether the merge queue lands the story (I-0256, ADR-0278)
	if cfg, ok := a.orchestratorInRoleContainer(repo); ok {
		return preview.AcceptOptions{}, none, fmt.Errorf("rule: the host's actions cannot be read in a role's container (its configuration is %s), so flai accept cannot tell whether the merge queue lands %s: verify it with the MCP tool verify, read the verdict with flai verify %s --last, and accept it with the MCP tool accept, which runs flai accept on the host (ADR-0278)", cfg, it.ID, it.ID)
	}
	orchestrator := workitem.IsOrchestrator(o.by)
	role := os.Getenv("FLAI_ROLE") == guard.RoleOrchestrate
	switch {
	case role && o.batch != "":
		return preview.AcceptOptions{}, none, fmt.Errorf("rule: --batch %s is the merge queue's landing, which flai serve runs, and the orchestrator never lands a story by hand: %s (ADR-0176)", o.batch, enqueueInstead(it.ID))
	case role && o.lane != "":
		return preview.AcceptOptions{}, none, fmt.Errorf("rule: --lane %s is the validating lane's landing, which flai serve runs, and the orchestrator never lands a story by hand: approve %s with flai queue add %s --by %s --verified <commit> --evidence <file>, or the MCP tool queue_add (ADR-0394)", o.lane, it.ID, it.ID, workitem.ActivityOrchestrator)
	case o.batch != "" && o.lane != "":
		return preview.AcceptOptions{}, none, fmt.Errorf("rule: --batch %s is the merge queue's landing and --lane %s the validating lane's: give one or the other (ADR-0394)", o.batch, o.lane)
	case role && !orchestrator:
		given := "no --by"
		if o.by != "" {
			given = "--by " + o.by
		}
		return preview.AcceptOptions{}, none, fmt.Errorf("rule: the orchestrator accepts a story only as itself, so give --by %s, not %s (ADR-0093)", workitem.ActivityOrchestrator, given)
	case o.batch != "" && repo.Manifest.Acceptance.PullRequest():
		return preview.AcceptOptions{}, none, fmt.Errorf("rule: --batch %s is the merge queue's landing, and %s; accept %s without --batch", o.batch, mergequeue.OffUnderPullRequest, it.ID)
	case o.batch != "" && o.verified != "":
		return preview.AcceptOptions{}, none, fmt.Errorf("rule: --batch %s takes the merge queue batch's verification of %s's rebased head in place of --verified's: give one or the other (ADR-0176)", o.batch, it.ID)
	case o.lane != "" && o.verified != "":
		return preview.AcceptOptions{}, none, fmt.Errorf("rule: --lane %s takes the validating lane's state job's verification of %s's rebased head in place of --verified's: give one or the other (ADR-0394)", o.lane, it.ID)
	case !orchestrator && (o.verified != "" || o.evidence != ""):
		return preview.AcceptOptions{}, none, fmt.Errorf("rule: --verified and --evidence are the orchestrator's acceptance: give them with --by %s, or leave them out", workitem.ActivityOrchestrator)
	case o.withoutQueueTiers && o.batch != "":
		return preview.AcceptOptions{}, none, fmt.Errorf("rule: --without-queue-tiers is the operator's acceptance by hand, and --batch %s is the merge queue's landing, whose batch ran every tier: give one or the other (ADR-0221)", o.batch)
	case o.withoutQueueTiers && o.lane != "":
		return preview.AcceptOptions{}, none, fmt.Errorf("rule: --without-queue-tiers is the operator's acceptance by hand, and --lane %s is the validating lane's landing, whose state job verified %s over the main it lands on: give one or the other (ADR-0394)", o.lane, it.ID)
	case o.withoutQueueTiers && orchestrator:
		return preview.AcceptOptions{}, none, fmt.Errorf("rule: --without-queue-tiers is the operator's: the orchestrator never lands %s without the tiers marked queue, and enqueues it instead while the queue batches; leave it out (ADR-0221)", it.ID)
	case o.withoutKluster && o.batch != "":
		return preview.AcceptOptions{}, none, fmt.Errorf("rule: --without-kluster is the operator's acceptance by hand, and --batch %s is the merge queue's landing, which waits for %s's deploy and checks at its head: give one or the other (ADR-0254)", o.batch, it.ID)
	case o.withoutKluster && o.lane != "":
		return preview.AcceptOptions{}, none, fmt.Errorf("rule: --without-kluster is the operator's acceptance by hand, and --lane %s is the validating lane's landing, which waits for %s's deploy and checks at its head: give one or the other (ADR-0394)", o.lane, it.ID)
	case o.withoutKluster && orchestrator:
		return preview.AcceptOptions{}, none, fmt.Errorf("rule: --without-kluster is the operator's: the orchestrator never lands %s before its namespace's deploy and checks pass at its head; leave it out, and the operator lands it with flai accept %s --without-kluster (ADR-0254)", it.ID, it.ID)
	}
	// with the validating lane, an acceptance of a story in the state before
	// it is its approval, and the story lands from the lane alone (ADR-0394
	// §3)
	lane, approves := laneApproval(repo.Flow(), it, o)
	if approves && !orchestrator && (o.withoutQueueTiers || o.withoutKluster) {
		flag := "--without-queue-tiers"
		if o.withoutKluster {
			flag = "--without-kluster"
		}
		return preview.AcceptOptions{}, none, fmt.Errorf("rule: %s lands %s by hand, and with the validating lane %s a story lands from the lane alone: its acceptance in %s is its approval, which the lane lands. To land it by hand, hold the lane's pull with flai queue hold, move it into the lane with flai move %s %s, and accept it there with flai accept %s %s (ADR-0394)", flag, it.ID, lane.State, lane.Approve, it.ID, lane.State, it.ID, flag)
	}
	klusterOn, checksOn, err := a.klusterGateOn(it, mainRootOf(repo))
	if err != nil {
		return preview.AcceptOptions{}, none, err
	}
	if !orchestrator {
		// neither the queue's landing nor the lane's is gated, so the queue
		// is not read for them
		batches := o.batch == "" && o.lane == "" && a.queueBatches(mainRootOf(repo))
		opts := preview.AcceptOptions{Batch: o.batch, Lane: o.lane, Approval: approves, QueueBatches: batches, WithoutQueueTiers: o.withoutQueueTiers,
			KlusterOn: klusterOn, ChecksOn: checksOn, WithoutKluster: o.withoutKluster}
		if batches {
			// the queue never lands a change to the workflow file, so the
			// operator lands it by hand (ADR-0301 §7)
			opts.LandsByHand = preview.ChangesWorkflowFile(a.runner, repo, it.ID)
			held, err := queueHeld(repo, it, o, opts)
			if err != nil {
				return preview.AcceptOptions{}, none, err
			}
			opts.QueueHeld = held
		}
		return opts, none, nil
	}
	if err := repo.OrchestratorPermits(manifest.PermitAcceptReviews, "accepts a story", it.ID); err != nil {
		return preview.AcceptOptions{}, none, fmt.Errorf("rule: %w", err)
	}
	// while the queue batches, it lands what the orchestrator would accept;
	// a dry run changes nothing and previews what an enqueue vouches for, and
	// a story done already, whose acceptance stopped, is never batched
	resume := workitem.IsKind(repo.Flow(), it.Status, workflow.KindAccepted)
	if o.batch == "" && o.lane == "" && !o.dryRun && !resume && a.queueBatches(mainRootOf(repo)) {
		return preview.AcceptOptions{}, none, fmt.Errorf("rule: the merge-queue host action is on and the queue batches, so the merge queue lands %s, not the orchestrator: %s, and flai serve lands it as the orchestrator once its batch passes (ADR-0176)", it.ID, enqueueInstead(it.ID))
	}
	// the orchestrator's approval, and its preview, are held by its
	// acceptance's conditions (ADR-0394 §4)
	opts := preview.AcceptOptions{Orchestrator: true, Verified: o.verified, Batch: o.batch, Lane: o.lane, KlusterOn: klusterOn, ChecksOn: checksOn, Approval: approves}
	if approves && !o.dryRun && o.verified == "" {
		return preview.AcceptOptions{}, none, fmt.Errorf("rule: the orchestrator approves %s for the validating lane %s only with the commit its verifier passed, the head of story/%s, and its evidence: give --verified <commit> and --evidence <file> (ADR-0093, ADR-0394 §4)", it.ID, lane.State, it.ID)
	}
	if o.evidence == "" {
		switch {
		case o.batch != "" || o.lane != "":
			// the queue's eligibility checked what the evidence would vouch
			// for before the batch was built (ADR-0176), or the lane pulled the
			// story (ADR-0394); the evidence the orchestrator enqueued, or
			// approved, the story with goes into its Notes
			return a.enqueuedEvidence(repo, it.ID, opts)
		case o.dryRun:
			return opts, none, nil
		case resume:
			// the acceptance that moved it to done wrote its evidence in
			// its Notes, and finishing it writes none (ADR-0189)
			return opts, none, nil
		}
		forms := "one - <n>: <files> item per criterion"
		switch k := repo.Manifest.Kluster; {
		case it.Formula != "":
			// a formula's instance is evidenced by its steps' tasks (S-0422)
			forms = "one - <n>: T-nnnn done item per criterion"
		case klusterOn && k != nil && len(k.Deploy) > 0:
			// the story's namespace shows a criterion met (S-0662)
			forms += ", or - <n>: kluster deploy and checks passed at <commit> for one its namespace's deploy and checks at the verified head show"
		}
		return preview.AcceptOptions{}, none, fmt.Errorf("rule: the orchestrator's acceptance of %s needs its evidence: --evidence <file> or -, a Verdict: line and %s (ADR-0093)", it.ID, forms)
	}
	text, err := a.readEvidence(o)
	if err != nil {
		return preview.AcceptOptions{}, none, err
	}
	if opts.Evidence, err = preview.ParseEvidence(text); err != nil {
		return preview.AcceptOptions{}, none, fmt.Errorf("rule: the orchestrator's evidence for %s cannot be read as ADR-0093 asks: %w", it.ID, err)
	}
	return opts, none, nil
}

// klusterGateOn reports whether the kluster host action is on for the project
// whose main checkout is root, and the checks host action, in the
// configuration this flai reads, for the kluster gate of story it's
// acceptance (ADR-0254 §5a); both are off for an item that is not a story,
// which the gate does not hold. A configuration that cannot be read refuses
// the acceptance, so that the gate never opens unread.
func (a *app) klusterGateOn(it *workitem.Item, root string) (klusterOn, checksOn bool, err error) {
	if it.Type != workitem.Story {
		return false, false, nil
	}
	if klusterOn, err = a.hostActionOn(hostapi.ActionKluster, root); err == nil && klusterOn {
		checksOn, err = a.hostActionOn(hostapi.ActionChecks, root)
	}
	if err != nil {
		return false, false, fmt.Errorf("rule: cannot tell whether the kluster host action holds %s until its namespace is deployed at its head: %w (ADR-0254)", it.ID, err)
	}
	return klusterOn, checksOn, nil
}

// enqueueInstead says how the orchestrator enqueues story id for the merge
// queue to land, in place of accepting or landing it itself (S-0403).
func enqueueInstead(id string) string {
	return fmt.Sprintf("enqueue %s with flai queue add %s --by %s --verified <commit> --evidence <file>, or the MCP tool queue_add", id, id, workitem.ActivityOrchestrator)
}

// enqueuedEvidence is opts with the evidence the orchestrator enqueued story
// id with in the merge queue's state (S-0403), for the queue's landing of
// it, and that enqueue; opts as they are, and no enqueue, when the story was
// enqueued without evidence, as before flai recorded it, or is not enqueued,
// which the landing's own checks refuse.
func (a *app) enqueuedEvidence(repo *workitem.Repo, id string, opts preview.AcceptOptions) (preview.AcceptOptions, mergequeue.Enqueued, error) {
	st, err := mergequeue.ReadState(repo.CacheDir())
	if err != nil {
		return preview.AcceptOptions{}, mergequeue.Enqueued{}, err
	}
	en, ok := st.EnqueuedAs(id)
	if !ok || en.Evidence == "" {
		return opts, mergequeue.Enqueued{}, nil
	}
	if opts.Evidence, err = preview.ParseEvidence(en.Evidence); err != nil {
		return preview.AcceptOptions{}, mergequeue.Enqueued{}, fmt.Errorf("rule: the evidence the orchestrator enqueued %s with cannot be read as ADR-0093 asks: %w; take it out with flai queue remove %s, and the orchestrator enqueues it again with queue_add", id, err, id)
	}
	return opts, en, nil
}

// readEvidence is the text of the orchestrator's evidence: --evidence's file,
// or standard input for "-". A heading in it is refused, since the text goes
// under a heading of its own in the story's Notes.
func (a *app) readEvidence(o acceptOptions) (string, error) {
	var data []byte
	var err error
	if o.evidence == "-" {
		data, err = io.ReadAll(o.stdin())
	} else {
		path := o.evidence
		if !filepath.IsAbs(path) && a.cwd != "" {
			path = filepath.Join(a.cwd, path)
		}
		data, err = os.ReadFile(path)
	}
	if err != nil {
		return "", fmt.Errorf("read the orchestrator's evidence from %s: %w; give a readable file, or - for standard input", o.evidence, err)
	}
	text := strings.TrimSpace(string(data))
	for i, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "#") {
			return "", fmt.Errorf("rule: line %d of the orchestrator's evidence is a heading (%s): write a Verdict: line and - <n>: <files> items without headings, since flai puts the evidence under ### Accepted by the orchestrator in the story's Notes", i+1, line)
		}
	}
	return text, nil
}

// orchestratorNotes is what the orchestrator's acceptance writes under the
// story's Notes (ADR-0093): the commit its verifier passed, or, as the merge
// queue's landing, the story's rebased head in the batch that verified it and
// the batch (ADR-0176), or, as the validating lane's, the head its state job
// verified and the job (ADR-0394), and the commit its verifier checked when
// it enqueued the story, as enqueued records it (S-0403); when; and its
// evidence as given or enqueued.
func orchestratorNotes(res *preview.Acceptance, enqueued mergequeue.Enqueued, now time.Time) string {
	var b strings.Builder
	fmt.Fprintf(&b, "### Accepted by the orchestrator\n\n- Verified: %s\n", res.Verified)
	if res.Batch != "" {
		fmt.Fprintf(&b, "- Batch: %s\n", res.Batch)
	}
	if res.Lane != "" {
		fmt.Fprintf(&b, "- Lane: %s\n", res.Lane)
	}
	if enqueued.Verified != "" {
		fmt.Fprintf(&b, "- Enqueued verified: %s\n", enqueued.Verified)
	}
	fmt.Fprintf(&b, "- At: %s\n", now.UTC().Format(time.RFC3339))
	if res.Evidence != nil {
		fmt.Fprintf(&b, "\n%s\n", res.Evidence.Text)
	}
	return b.String()
}

// acceptRefusal is err as acceptRefused gives it, and under --json, when err
// is the acceptance's send back of a rebase it could not settle, that
// refusal printed as {"refused": {...}} with exit 4, so the dashboard shows
// each path (ADR-0248).
func (a *app) acceptRefusal(err error) error {
	var s *sentBack
	switch {
	case !a.jsonOut:
		return a.acceptRefused(err)
	case errors.As(err, &s):
		_ = a.printJSON(map[string]any{"refused": s})
	default:
		return a.acceptRefused(err)
	}
	return &exitError{code: exitDocRefused, msg: err.Error()}
}

// withoutQueueTiersNotes is what the operator's acceptance with
// --without-queue-tiers writes under the story's Notes while the merge queue
// batches (ADR-0221): the tiers marked queue that did not run at its head, or
// why when no report at its head names them, who accepted, and when.
func withoutQueueTiersNotes(res *preview.Acceptance, now time.Time) string {
	var b strings.Builder
	b.WriteString("### Accepted without the queue tiers\n\n")
	if len(res.QueueTiers) > 0 {
		fmt.Fprintf(&b, "- Tiers: %s\n", strings.Join(res.QueueTiers, ", "))
	} else {
		fmt.Fprintf(&b, "- Why: %s\n", res.QueueTiersWhy)
	}
	fmt.Fprintf(&b, "- By: %s\n- At: %s\n", res.By, now.UTC().Format(time.RFC3339))
	return b.String()
}

// withoutKlusterNotes is what the operator's acceptance with --without-kluster
// writes under the story's Notes while the kluster host action is on
// (ADR-0254 §5a): why the gate held the story, its namespace's last job and
// that job's outcome, who accepted, and when.
func withoutKlusterNotes(res *preview.Acceptance, now time.Time) string {
	return fmt.Sprintf("### Accepted without the kluster gate\n\n- Why: %s\n- By: %s\n- At: %s\n", res.KlusterWhy, res.By, now.UTC().Format(time.RFC3339))
}

// withNotesSection is body with section appended to the end of its "## Notes"
// section, which is added at the end of body when it has none.
func withNotesSection(body, section string) string {
	const notes = "## Notes"
	start := -1
	if strings.HasPrefix(body, notes+"\n") {
		start = 0
	} else if i := strings.Index(body, "\n"+notes+"\n"); i >= 0 {
		start = i + 1
	}
	if start < 0 {
		return strings.TrimRight(body, "\n") + "\n\n" + notes + "\n\n" + section
	}
	end := len(body)
	if i := strings.Index(body[start+len(notes):], "\n## "); i >= 0 {
		end = start + len(notes) + i + 1
	}
	head, tail := strings.TrimRight(body[:end], "\n"), body[end:]
	if tail != "" {
		return head + "\n\n" + section + "\n" + tail
	}
	return head + "\n\n" + section
}

// followAccepted moves and saves the epic of story, accepted from from, the
// way its acceptance takes it, and says where it went; nil when it stays.
func (a *app) followAccepted(repo *workitem.Repo, story *workitem.Item, from, by string) (*workitem.Followed, error) {
	all, err := repo.List(true)
	if err != nil {
		return nil, err
	}
	epic, followed, err := repo.Follow(all, story, from, by, a.now(), true)
	if err != nil || followed == nil {
		return nil, err
	}
	if err := repo.Save(epic); err != nil {
		return nil, err
	}
	a.acceptStep(story, "epic", fmt.Sprintf("%s followed %s to %s", epic.ID, story.ID, epic.Status))
	return followed, nil
}

// acceptStep logs one completed step of an acceptance as an info event with
// stable fields, so a client such as the dashboard can show progress while
// the command runs (S-0041). The message is fixed; what varies is in fields.
func (a *app) acceptStep(it *workitem.Item, step, detail string) {
	a.logger().Info("acceptance step", "component", "accept", "item", it.ID, "step", step, "detail", detail)
}

func (a *app) printAccept(acc *accepted) error {
	if a.jsonOut {
		return a.printJSON(acc)
	}
	if acc.Queue != nil {
		fmt.Fprintln(a.out, queuedLine(acc.ID, acc.Queue))
		return nil
	}
	res := acc.Acceptance
	if res.DryRun {
		for _, b := range res.Blockers {
			fmt.Fprintf(a.out, "blocked: %s\n", b)
		}
		// the stale tiers of an acceptance that enqueues the story are the
		// batch's to run, not a blocker (ADR-0308)
		if res.StaleTiersQueued != "" {
			fmt.Fprintf(a.out, "left to the merge queue: %s\n", res.StaleTiersQueued)
		}
		// so are the suites its last verify did not run: the queue holds the
		// story until a verify runs them (ADR-0312 §3)
		if res.SuitesNotRunQueued != "" {
			fmt.Fprintf(a.out, "left to the merge queue: %s\n", res.SuitesNotRunQueued)
		}
		// a close-out running at the new head, after a sync, is not yet a
		// verify the preview can go by (I-0384)
		if res.VerifyRunningWhy != "" {
			fmt.Fprintf(a.out, "close-out running: %s\n", res.VerifyRunningWhy)
		}
		// what the blocked acceptance waits on, link by link (S-0923)
		for i, w := range res.Waits {
			if i == 0 {
				fmt.Fprintf(a.out, "waits on: %s\n", w.What)
				continue
			}
			fmt.Fprintf(a.out, "  which waits on: %s\n", w.What)
		}
		// wip is committed as a matter of course and goes unlisted; the
		// shared set's other files are named, as the operator may not expect
		// them in the commit
		if shared := outsideFolder(res.SharedUncommitted, acc.wip); len(shared) > 0 {
			when := "with the acceptance commit, as it commits wip"
			if res.Branch != "" && res.Remote == nil && !res.CommitOnly {
				when += ", or before the merge when " + res.Branch + " would overwrite one"
			}
			fmt.Fprintf(a.out, "uncommitted under design and the shared paths: %s; the acceptance commits them %s (ADR-0248)\n", workitem.Shorten(shared, 20), when)
		}
		if len(res.Uncommitted) > 0 {
			effect := "the acceptance leaves them as they are; it is refused only while the story's change would overwrite one, and --yes includes them in the acceptance commit (ADR-0248)"
			switch {
			case res.Batch != "":
				effect = "the merge queue's landing leaves them as they are, out of the acceptance commit (ADR-0178)"
			case res.Lane != "":
				effect = "the validating lane's landing leaves them as they are, out of the acceptance commit, and is refused only while the story's change would overwrite one (ADR-0248)"
			case res.Orchestrator:
				effect = "the orchestrator's acceptance leaves them as they are, out of the acceptance commit, and is refused only while its change would overwrite one (ADR-0248)"
			case res.IncludesUncommitted:
				effect = "--yes includes them in the acceptance commit"
			}
			fmt.Fprintf(a.out, "uncommitted outside wip, design, and the shared paths: %s; %s\n", strings.Join(res.Uncommitted, ", "), effect)
		}
		switch {
		case res.OperatorOnly != "" && len(res.Protected) > 0:
			fmt.Fprintf(a.out, "%s: %s\n", res.OperatorOnly, strings.Join(res.Protected, ", "))
		case res.OperatorOnly != "":
			fmt.Fprintln(a.out, res.OperatorOnly)
		}
		for _, w := range res.ApprovalWaits {
			fmt.Fprintf(a.out, "the lane would pull it once this clears: %s\n", w)
		}
		switch {
		case res.Approves != "":
			fmt.Fprintf(a.out, "would approve %s for the validating lane %s, which verifies it over main and lands it; the approval merges and moves nothing\n", res.ID, res.Approves)
		case res.Remote != nil:
			fmt.Fprintln(a.out, remotePlanLine(res))
		case res.Branch != "":
			fmt.Fprintf(a.out, "would merge %s into the main branch and remove its worktree\n", res.Branch)
		}
		if res.CommitOnly {
			fmt.Fprintf(a.out, "would commit the acceptance of %s, done and archived but not committed: %s\n", res.ID, acceptSubject(res.ID, preview.ArchivesEpic(acc.flow, res.Epic), res.Epic))
		} else if e := res.Epic; e != nil {
			fmt.Fprintf(a.out, "would also move %s %s from %s to %s, following %s", e.ID, e.Title, e.From, e.To, e.Story)
			if preview.ArchivesEpic(acc.flow, e) {
				fmt.Fprint(a.out, ", and archive it")
			}
			fmt.Fprintln(a.out)
		}
		if len(res.ResolvedThreads) > 0 {
			fmt.Fprintf(a.out, "would resolve %s, open or answered on what it archives\n", strings.Join(res.ResolvedThreads, ", "))
		}
		for _, line := range acc.closing {
			fmt.Fprintf(a.out, "would close %s\n", line)
		}
		fmt.Fprintln(a.out, "dry run: nothing changed")
		return nil
	}
	verb := "accepted"
	if res.Resumed {
		verb = "completed the acceptance of"
	}
	if res.CommitOnly {
		fmt.Fprintf(a.out, "%s %s: %s and archived already, committed", verb, res.ID, res.Status)
	} else {
		fmt.Fprintf(a.out, "%s %s: %s, %d items archived, committed", verb, res.ID, res.Status, res.Archived)
	}
	remote := res.Remote != nil && res.Remote.Outcome != ""
	switch {
	case remote:
		fmt.Fprintf(a.out, ", %s, %s removed", remoteMergedLine(res.Remote), res.Branch)
	case res.Merged:
		fmt.Fprintf(a.out, ", %s merged and removed", res.Branch)
	}
	fmt.Fprintln(a.out, "; nothing released yet, run flai release --pending to publish")
	if remote && !res.Remote.BranchDeleted && res.Remote.BranchReason != "" {
		fmt.Fprintf(a.out, "origin's %s not deleted: %s\n", res.Branch, res.Remote.BranchReason)
	}
	if res.Batch != "" {
		fmt.Fprintf(a.out, "landed from merge queue batch %s, verified at %s\n", res.Batch, short(res.Verified))
	}
	if res.Lane != "" {
		fmt.Fprintf(a.out, "landed from the validating lane on state job %s, verified at %s\n", res.Lane, short(res.Verified))
	}
	if res.Evidence != nil {
		fmt.Fprintf(a.out, "accepted by the orchestrator at %s; its evidence is under ### Accepted by the orchestrator in the Notes of %s\n", short(res.Verified), res.ID)
	}
	if e := res.Epic; e != nil {
		fmt.Fprintf(a.out, "%s followed it from %s to %s", e.ID, e.From, e.To)
		if preview.ArchivesEpic(acc.flow, e) {
			fmt.Fprint(a.out, ", archived")
		}
		fmt.Fprintln(a.out)
	}
	if len(res.ResolvedThreads) > 0 {
		fmt.Fprintf(a.out, "resolved %s, open or answered on what it archived\n", strings.Join(res.ResolvedThreads, ", "))
	}
	for _, line := range acc.closing {
		fmt.Fprintf(a.out, "closed %s\n", line)
	}
	for _, n := range res.Overlaps {
		fmt.Fprintf(a.out, "told %s it overlaps: %s\n", n.ID, strings.Join(n.Paths, ", "))
	}
	for _, r := range acc.Installs {
		if r.OK {
			fmt.Fprintf(a.out, "installed %s: %s\n", r.Project, storygit.CommandLine(r.Command))
		} else {
			fmt.Fprintln(a.out, r.FailedLine())
		}
	}
	return nil
}

// queuedLine is the text answer of the operator's acceptance of story id that
// the merge queue took in place of a landing by hand (S-0552), or, q.Lane
// set, of an acceptance that approved it for the validating lane (ADR-0394).
func queuedLine(id string, q *acceptQueued) string {
	const lands = "the merge queue batches, so it lands the story once its batch passes; nothing merged, moved, or dropped, and flai queue shows it (--without-queue-tiers lands it by hand now)"
	place := ""
	if q.Position > 0 {
		place = fmt.Sprintf(" at position %d", q.Position)
	}
	if q.Lane != "" {
		// the approval of a story waiting for the validating lane (ADR-0394 §3)
		lands := fmt.Sprintf("flai serve pulls it into %s in the order approved while the lane has room, verifies it there over main, and lands it as its approver; nothing merged or moved, flai queue shows it, and flai queue remove %s withdraws it", q.Lane, id)
		if q.Enqueued {
			line := fmt.Sprintf("approved %s for the validating lane %s%s as %s, and it stays in %s: %s", id, q.Lane, place, q.By, q.approve, lands)
			for _, w := range q.Waits {
				line += "\nthe lane pulls it once this clears: " + w
			}
			return line
		}
		return fmt.Sprintf("%s is approved for the validating lane %s already%s, by %s at %s, and stays in %s: %s", id, q.Lane, place, q.By, q.At.Format(time.RFC3339), q.approve, lands)
	}
	switch {
	case q.Batch != "":
		return fmt.Sprintf("%s is in merge queue batch %s, under way, and stays in review: %s", id, q.Batch, lands)
	case q.Enqueued:
		return fmt.Sprintf("enqueued %s in the merge queue%s as %s, and it stays in review: %s", id, place, q.By, lands)
	}
	return fmt.Sprintf("%s is enqueued in the merge queue already%s, by %s at %s, and stays in review: %s", id, place, q.By, q.At.Format(time.RFC3339), lands)
}

func firstLine(s string) string {
	for _, line := range strings.Split(s, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			return line
		}
	}
	return s
}
