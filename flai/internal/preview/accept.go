package preview

import (
	"fmt"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/conflictmark"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/experiment"
	"github.com/bytepunx/system-flow/flai/internal/forge"
	"github.com/bytepunx/system-flow/flai/internal/itemedit"
	"github.com/bytepunx/system-flow/flai/internal/kluster"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/protected"
	"github.com/bytepunx/system-flow/flai/internal/release"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Acceptance is what flai accept did, or under DryRun what it would do.
// Acceptance merges, moves to done, and archives; it computes no release, no
// tag, and no push (S-0087) — see flai release --pending for that, run when
// the operator chooses to publish what has accumulated on main.
type Acceptance struct {
	ID       string   `json:"id"`
	Status   string   `json:"status"`
	By       string   `json:"by,omitempty"` // who accepted it, as its done transition records; set by the real run
	DryRun   bool     `json:"dry_run,omitempty"`
	Resumed  bool     `json:"resumed,omitempty"` // the item was already done: never archived, or archived but never committed (CommitOnly)
	Branch   string   `json:"branch,omitempty"`
	Merged   bool     `json:"merged"`
	Archived int      `json:"archived"`
	Blockers []string `json:"blockers,omitempty"` // what would stop acceptance before it changes anything
	// Actions are the steps the blockers name that the dashboard can take
	// as buttons (ADR-0402), each once: the acceptance through the host for
	// a blocker that asks for a shell, the close-out and the enqueue for
	// queue_tiers, the deploy for kluster, Set the changes aside for
	// dirty_main, and what the merge queue's refusals name. A step only a shell takes, such as
	// --without-queue-tiers or --without-kluster, has none (ADR-0221,
	// ADR-0385 § 4).
	Actions []actions.Action `json:"actions,omitempty"`
	// CommitOnly says the item is done and archived but its acceptance
	// commit is missing: only the commit and the notices are left (I-0100).
	CommitOnly bool `json:"commit_only,omitempty"`
	// DoneBy is who moved a resumed item to done, as its last transition to
	// done records: the orchestrator finishes only an acceptance it made
	// itself (ADR-0189).
	DoneBy string `json:"done_by,omitempty"`
	// Orchestrator says the acceptance is the orchestrator's (ADR-0093).
	Orchestrator bool `json:"orchestrator,omitempty"`
	// SharedUncommitted are the main checkout's uncommitted and untracked
	// files in the shared set, under wip, design, and the shared paths
	// (ADR-0248): flai's own work between landings, which every acceptance
	// commits, with the acceptance commit, or in a commit of their own
	// before the merge when the story's change would overwrite one.
	SharedUncommitted []string `json:"shared_uncommitted,omitempty"`
	// Uncommitted are the main checkout's other uncommitted and untracked
	// files, the operator's, which every acceptance leaves as they are, out
	// of the lint fix and out of its commits (S-0402, ADR-0189, ADR-0248);
	// a dry run reports them so the operator knows (S-0051). The acceptance
	// is refused, as the blocker dirty_main, only while the story's change
	// would overwrite one of them.
	Uncommitted []string `json:"uncommitted,omitempty"`
	// IncludesUncommitted says the acceptance includes Uncommitted in the
	// acceptance commit after all: flai accept --yes, by hand from the shell,
	// never the orchestrator's nor the queue's landing (ADR-0248).
	IncludesUncommitted bool `json:"includes_uncommitted,omitempty"`
	// LintLeft are the main checkout's uncommitted files outside wip that
	// the story's change does not touch and whose lint the acceptance's fix
	// left (ADR-0328): moved from SharedUncommitted to Uncommitted, they stay
	// uncommitted, out of the lint fix and out of every commit, even under
	// IncludesUncommitted, in place of refusing the acceptance. A dry run,
	// which neither fixes nor checks, lists none.
	LintLeft []string `json:"lint_left,omitempty"`
	// WorktreeUncommitted are the uncommitted paths in the story's worktree.
	// They block acceptance: the branch is merged as it is committed, and
	// the worktree is removed with it (S-0140).
	WorktreeUncommitted []string `json:"worktree_uncommitted,omitempty"`
	// The open stories told which paths the merge changed under their claim
	// (S-0132).
	Overlaps []itemedit.Overlap `json:"overlaps,omitempty"`
	// Epic is the walk the story's epic takes with it: done, and archived
	// with it, when the story is the epic's last open one (S-0200).
	Epic *workitem.Followed `json:"epic,omitempty"`
	// OrchestratorBlockers are the conditions of an acceptance by the
	// orchestrator that fail (ADR-0093), each also in Blockers.
	OrchestratorBlockers []Blocker `json:"orchestrator_blockers,omitempty"`
	// Verified is the commit the orchestrator's verifier passed, resolved to
	// its full name, when it names one; for a landing, the story's rebased
	// head in the merge queue batch that verified it (ADR-0176), or the head
	// the validating lane's state job rebased and verified (ADR-0394).
	Verified string `json:"verified,omitempty"`
	// Batch is the merge queue batch the story lands from, whose
	// verification the acceptance takes, when it is the queue's landing
	// (ADR-0176).
	Batch string `json:"batch,omitempty"`
	// Lane is the validating lane's state job the story lands on, whose
	// verification the acceptance takes, when it is the lane's landing
	// (ADR-0394 § Decision 2).
	Lane string `json:"lane,omitempty"`
	// Approves is the workflow's validating lane when the acceptance
	// previewed is the operator's approval of a story waiting in the state
	// before it, which lands nothing: the lane pulls the story, verifies it,
	// and lands it (ADR-0394 §3); "" for an acceptance that lands. Blockers
	// are then what holds the approval, and ApprovalWaits what the lane
	// waits for before it pulls the approved story: its flai verify not
	// finished at the head of its branch, which holds no approval (ADR-0399).
	Approves      string   `json:"approves,omitempty"`
	ApprovalWaits []string `json:"approval_waits,omitempty"`
	// Evidence is the orchestrator's evidence, when given.
	Evidence *Evidence `json:"evidence,omitempty"`
	// Protected are the files the story's branch changes on a path Claude
	// Code protects, and OperatorOnly says, when there are any, that only the
	// operator accepts the story and who that is (ADR-0106).
	Protected    []string `json:"protected,omitempty"`
	OperatorOnly string   `json:"operator_only,omitempty"`
	// WorkflowFile is the project's workflow file, its path under the
	// design folder, when the story's branch changes it: only the operator
	// accepts the story then, never the orchestrator or the merge queue, and
	// OperatorOnly says so too (ADR-0301 §7).
	WorkflowFile string `json:"workflow_file,omitempty"`
	// ResolvedThreads are the threads still open or answered on what the
	// acceptance archives, which it resolves (I-0073), or under DryRun would.
	ResolvedThreads []string `json:"resolved_threads,omitempty"`
	// ForgeBlockers are the forge blockers under pull-request acceptance
	// (ADR-0169), each also in Blockers.
	ForgeBlockers []Blocker `json:"forge_blockers,omitempty"`
	// PullRequest is the URL of the story's pull request as flai serve kept
	// it, when it kept one.
	PullRequest string `json:"pull_request,omitempty"`
	// Remote is how the story's pull request is merged through the remote
	// under pull-request acceptance, in place of the local merge (ADR-0170);
	// nil under local acceptance.
	Remote *RemoteMerge `json:"remote,omitempty"`
	// QueueTiers are the tiers marked queue that the story's last flai
	// verify did not run at its branch's head, and QueueTiersWhy why they do
	// not count as run, while the merge queue batches (ADR-0221);
	// QueueTiersWhy is "" when they ran, and QueueTiers is empty when the
	// report is not at the head or there is none. QueueTiersBlocker is the
	// blocker they bring, also in Blockers, nil under the operator's
	// --without-queue-tiers.
	QueueTiers        []string `json:"queue_tiers,omitempty"`
	QueueTiersWhy     string   `json:"queue_tiers_why,omitempty"`
	QueueTiersBlocker *Blocker `json:"queue_tiers_blocker,omitempty"`
	// VerifyRunning is the story's close-out job, its id, start, head, and
	// step, while it runs at another commit than the story's last flai verify
	// report, as after a sync moved the story's head, whatever the blockers
	// are, and VerifyRunningWhy says so and that the preview is as of the last
	// finished report: the blockers stay as that report has them, since a
	// running job is not a verify that passed (I-0384). Nil and "" while no
	// job runs, or it runs at the report's commit.
	VerifyRunning    *closeout.Progress `json:"verify_running,omitempty"`
	VerifyRunningWhy string             `json:"verify_running_why,omitempty"`
	// KlusterWhy is why the kluster gate holds the story while the kluster
	// host action is on for the project and its manifest has a kluster:
	// block (ADR-0254 §5a): its namespace's last job and that job's outcome,
	// or what could not be read; "" when the gate passes or does not apply.
	// KlusterBlocker is the blocker it brings, also in Blockers, and for the
	// orchestrator's acceptance in OrchestratorBlockers; nil under the
	// operator's --without-kluster.
	KlusterWhy     string   `json:"kluster_why,omitempty"`
	KlusterBlocker *Blocker `json:"kluster_blocker,omitempty"`
	// StaleTiers are the tiers the story's last passing flai verify ran that
	// the paths the main branch brought in since and that overlap the story's
	// change set send back, and VerifyBehindMainBlocker the blocker
	// verify_behind_main they bring, also in Blockers, in every acceptance but
	// the merge queue's landing and one the queue takes (ADR-0291, ADR-0303,
	// ADR-0308); empty and nil when no such path selects one.
	StaleTiers              []string `json:"stale_tiers,omitempty"`
	VerifyBehindMainBlocker *Blocker `json:"verify_behind_main_blocker,omitempty"`
	// StaleTiersQueued is, for an acceptance that enqueues the story
	// (AcceptOptions.Enqueues), why its verify does not cover the main branch
	// and that the merge queue's batch runs every tier again over the main it
	// lands on, in place of the blocker (ADR-0291, ADR-0308); "" otherwise.
	StaleTiersQueued string `json:"stale_tiers_queued,omitempty"`
	// SuitesNotRun are the suites the acceptance needs, as the verify of the
	// workflow's transition with the accept effect lists them, that the
	// story's last flai verify did not select, and VerifySuitesBlocker the
	// blocker verify_suites they bring, also in Blockers, in every acceptance
	// verify_behind_main gates (ADR-0312 §3); empty and nil on the baseline,
	// whose acceptance needs every suite, and when the last run selected each
	// listed suite. In an acceptance by hand from the validating lane they are
	// the lane's suites that verify did not select, or of which it carried a
	// tier from an earlier commit (ADR-0415 §6). An acceptance that enqueues the story has
	// SuitesNotRunQueued in place of the blocker: it lands nothing, and the
	// merge queue holds the story, not eligible as verify_suites, as
	// StaleTiersQueued stands in for verify_behind_main (ADR-0308).
	SuitesNotRun        []string `json:"suites_not_run,omitempty"`
	VerifySuitesBlocker *Blocker `json:"verify_suites_blocker,omitempty"`
	SuitesNotRunQueued  string   `json:"suites_not_run_queued,omitempty"`
	// Resolvable is whether a rebase and resolve, flai accept --resolve, can
	// clear what holds the story, and Resolves the codes of what it clears, as
	// ResolveClears gives them: unverified, verify_behind_main, and
	// verify_suites. False and empty when nothing holds the story, or when only
	// what no rebase and close-out settles holds it (I-0438).
	Resolvable bool     `json:"resolvable,omitempty"`
	Resolves   []string `json:"resolves,omitempty"`
	// Waits is what a blocked acceptance waits on, link by link: the story's
	// running close-out, resolve, or state job, what that job waits on, and
	// what that waits on in turn, as far as the records go (S-0923). It is a
	// note beside the blockers, which it does not change; nil while nothing
	// blocks the acceptance or no job of the story runs.
	Waits []Wait `json:"waits,omitempty"`
}

// Wait is one link of what a blocked acceptance waits on (S-0923).
type Wait struct {
	// What is the link as one phrase.
	What string `json:"what"`
	// Kind is what the link is: the running job's kind, WaitCloseOut,
	// closeout.KindResolve, or closeout.KindState, for the first;
	// closeout.WaitKlusterDeploy or closeout.WaitKlusterChecks for what that
	// job waits on; and WaitKlusterRunning, WaitUpgrade, or WaitKlusterPass
	// for what that waits on.
	Kind string `json:"kind"`
	// Job is the running job's id, on the first link.
	Job string `json:"job,omitempty"`
	// Story and Commit are the story and the head the link is at.
	Story  string `json:"story,omitempty"`
	Commit string `json:"commit,omitempty"`
	// Since is when the link began: the job's start, its wait's, or the
	// running deploy's.
	Since time.Time `json:"since,omitzero"`
	// Release is the flai release whose upgrade holds the kluster pass's
	// jobs, on a WaitUpgrade link.
	Release string `json:"release,omitempty"`
}

// The kinds of a Wait that are not a job's kind nor what a job waits on
// (S-0923).
const (
	// WaitCloseOut is a running close-out job.
	WaitCloseOut = "close-out"
	// WaitKlusterRunning is the namespace's deploy at the awaited head,
	// running as its record says.
	WaitKlusterRunning = "kluster running"
	// WaitUpgrade is flai serve's upgrade, whose drain holds the kluster
	// pass's jobs.
	WaitUpgrade = "upgrade"
	// WaitKlusterPass is flai serve's kluster pass, which has recorded no
	// such deploy or checks run yet.
	WaitKlusterPass = "kluster pass"
)

// RemoteMerge is the merge of a story's pull request on the forge under
// pull-request acceptance (ADR-0170): what the preview read of it from the
// state flai serve kept, and, once the real run has made it, what the merge
// came to.
type RemoteMerge struct {
	// PullRequest is the pull request's number as flai serve kept it; 0 while
	// it kept none.
	PullRequest int `json:"pull_request,omitempty"`
	// Head is the head the forge gate passed at, the kept status's head
	// commit: a pull request whose head has moved since is not merged.
	Head string `json:"head,omitempty"`
	// Method is acceptance.merge_method, or its default.
	Method forge.MergeMethod `json:"method"`
	// AlreadyMerged is a pull request flai serve read as merged on the forge
	// already, which the acceptance accepts with no second merge.
	AlreadyMerged bool `json:"already_merged,omitempty"`
	// ThroughServe is a merge flai accept hands to flai serve on the host,
	// since the forge's token cannot be read in its own environment.
	ThroughServe bool `json:"through_serve,omitempty"`
	// Outcome is what the real run's merge came to: merged, or
	// already-merged; SHA is the commit the merge left at the head of
	// origin's main, empty for a pull request merged before.
	Outcome string `json:"outcome,omitempty"`
	SHA     string `json:"sha,omitempty"`
	// BranchDeleted is whether the story's branch was deleted on origin, and
	// BranchReason why not when it was not; the merge stands either way.
	BranchDeleted bool   `json:"branch_deleted,omitempty"`
	BranchReason  string `json:"branch_reason,omitempty"`
}

// Codes of the forge blockers an acceptance under pull-request acceptance
// adds (ADR-0169).
const (
	BlockPullRequestMissing = "pull_request_missing" // flai serve has kept no pull request for the story
	BlockForgeStale         = "forge_stale"          // the kept state was read at a commit other than the branch head
	BlockCheckFailing       = "check_failing"        // a required check failed
	BlockCheckPending       = "check_pending"        // a required check has not finished
	BlockChangesRequested   = "changes_requested"    // a reviewer's latest decisive review requests changes
	BlockApprovalsMissing   = "approvals_missing"    // fewer reviewers approve than the base branch requires
)

// BlockQueueTiers is the code of the blocker for a story whose tiers marked
// queue did not run at its branch's head while the merge queue batches
// (ADR-0221).
const BlockQueueTiers = "queue_tiers"

// BlockVerifyBehindMain is the code of the blocker of every acceptance but the
// merge queue's landing for a story whose last passing flai verify ran over a
// main that has since brought in paths overlapping its change set and sending
// back a tier it ran (ADR-0291, ADR-0303).
const BlockVerifyBehindMain = "verify_behind_main"

// BlockVerifySuites is the code of the blocker of every acceptance but the
// merge queue's landing for a story whose last flai verify did not run a suite
// the verify of the workflow's transition with the accept effect lists
// (ADR-0312 §3).
const BlockVerifySuites = "verify_suites"

// BlockKluster is the code of the blocker of every acceptance of a story,
// while the kluster host action is on, whose namespace was not deployed at
// its branch's head, or whose checks run against it there did not pass
// while the checks host action is on (ADR-0254 §5a).
const BlockKluster = "kluster"

// BlockDirtyMain is the code of the blocker of every acceptance but the
// merge queue's landing for a story whose change would overwrite a file the
// main checkout has not committed outside the shared set, wip, design, and
// the shared paths (ADR-0189, ADR-0248).
const BlockDirtyMain = "dirty_main"

// Accept is what accepting a story or an epic would do, worked out before
// the first change so that an item is never left half accepted: an item
// that cannot be accepted at all is an error, and everything that would
// stop the acceptance midway is a blocker. by is who accepts: the probe's
// transitions are made by them, and a story whose branch changes a path
// Claude Code protects (ADR-0106) or the workflow file (ADR-0301 §7) is
// refused unless they are its operator; log takes a warning about a worktree git cannot open.
func Accept(r execx.Runner, repo *workitem.Repo, it *workitem.Item, by string, now time.Time, log *slog.Logger) (*Acceptance, error) {
	return AcceptWith(r, repo, it, by, now, log, AcceptOptions{})
}

// AcceptWith is Accept with what the acceptance adds: under
// opts.Orchestrator, a blocker for each condition of ADR-0093 that fails,
// beside every blocker Accept reports, while a story already done is resumed
// without ADR-0093's conditions, which held when it was moved to done
// (ADR-0189); for every acceptance but the queue's landing, the blocker
// dirty_main for a change of the story's that would overwrite a file the
// main checkout has not committed outside the shared set, which every
// acceptance commits (ADR-0248). With opts.Batch, the
// queue's landing, a blocker for each reason the merge queue does not let the
// story land from that batch now, and the story's rebased head in the batch
// as the verified commit (ADR-0176). With opts.Lane, the validating lane's
// landing, a blocker for each reason the lane does not let the story land on
// that state job now, and the head the job verified as the verified commit;
// it is gated, as the queue's landing is, on neither queue_tiers,
// verify_behind_main, nor verify_suites, since the job verified the story
// over the main it lands on (ADR-0394 § Decision 2). Under pull-request
// acceptance, a story's acceptance, whoever accepts, also has a blocker for
// each forge condition of ADR-0169 that fails, read from the state flai serve
// keeps of its pull request. With opts.QueueBatches, a story's acceptance that
// is neither the orchestrator's nor the queue's landing has the blocker
// queue_tiers while its last flai verify did not run the tiers marked queue at
// its branch's head, which opts.WithoutQueueTiers lifts (ADR-0221). With
// opts.KlusterOn and a kluster: block in the manifest, every acceptance of a
// story, the operator's, the orchestrator's, and the queue's landing, has the
// blocker kluster until its namespace's deploy, and with opts.ChecksOn its
// checks run against it, passed at its branch's head, which
// opts.WithoutKluster lifts for the operator's alone (ADR-0254 §5a). Every
// acceptance but the queue's landing has the blocker verify_behind_main while
// main has brought in, since the story's last passing flai verify, paths that
// send back a tier it ran, save one the merge queue takes (opts.Enqueues),
// whose batch runs every tier again over the main it lands on (ADR-0291,
// ADR-0303, ADR-0308). queue_tiers and verify_behind_main judge only the
// tiers of the suites the verify of the workflow's acceptance lists, and the
// acceptances verify_behind_main gates, one that enqueues the story among
// them, have the blocker verify_suites while the story's last flai verify did
// not run one of those suites (ADR-0312 §3). A story's close-out job running
// at another commit than its last report is named beside the blockers, which
// it does not change (I-0384), and so, for a blocked acceptance, is the job of
// the story that runs and what it waits on (S-0923).
//
// With opts.Approval, the operator's acceptance of a story in the state
// before the validating lane is previewed as its approval, Approves
// (ADR-0399): none of queue_tiers, verify_behind_main, verify_suites, and
// kluster gates it, since the lane rebases the story, runs its suites and the
// cluster's steps, and lands it; approvalGate adds what refuses the approval;
// and it offers no rebase and resolve, which a story before the lane is
// refused.
func AcceptWith(r execx.Runner, repo *workitem.Repo, it *workitem.Item, by string, now time.Time, log *slog.Logger, opts AcceptOptions) (*Acceptance, error) {
	// Without git (a project that is not a repository) acceptance is the
	// transition and the archive; with git it also merges and commits.
	useGit := storygit.InWorkTree(r, repo.MainRoot)
	if it.Type == workitem.Task {
		return nil, fmt.Errorf("%s is a task; accept its story instead", it.ID)
	}
	res := &Acceptance{ID: it.ID, Status: it.Status, DryRun: true, Orchestrator: opts.Orchestrator}
	// the orchestrator's approval keeps its acceptance's conditions
	// (ADR-0394 §4)
	approves := approval(repo.Flow(), it, opts) && !opts.Orchestrator
	// the main checkout's git status is read once, for every question the
	// preview asks of it (S-0609)
	dirty := &mainStatus{r: r, root: repo.MainRoot}
	// the states are the workflow's: the acceptance is its transition with
	// the accept effect, and done is its accepted kind (ADR-0301 §2, §3)
	wf := repo.Flow()
	accepted := workitem.IsKind(wf, it.Status, workflow.KindAccepted)
	switch {
	case accepted && !it.Archived:
		// Done without acceptance: finish the job rather than refuse it.
		res.Resumed = true
	case accepted && useGit && dirty.has(it.Path):
		// Done and archived, its archived file not committed: its acceptance
		// commit failed (I-0100), so the commit is finished. The item's own
		// file decides, not the wip folder, where flai leaves other changes
		// uncommitted that an old item's subject must not take in.
		res.Resumed, res.CommitOnly = true, true
	case accepted || workitem.IsKind(wf, it.Status, workflow.KindCancelled):
		return nil, fmt.Errorf("%s is already %s", it.ID, it.Status)
	case it.Type == workitem.Story && !workitem.Accepts(wf, it.Type, it.Status, workitem.AcceptTarget(wf, it.Type)) && !approval(wf, it, opts):
		return nil, fmt.Errorf("%s is %s; a story is accepted from %s", it.ID, it.Status, workitem.AcceptSource(wf, it.Type))
	}
	if res.Resumed {
		res.DoneBy = doneBy(wf, it)
	}
	if useGit {
		// the shared set is committed, the rest left as it is (ADR-0248);
		// what git cannot read is a blocker, since the merge would meet it
		// unread
		if files, err := dirty.files(); err != nil {
			res.Blockers = append(res.Blockers, fmt.Sprintf("cannot %v", err))
		} else {
			for _, f := range files {
				if storygit.InSharedSet(repo.Manifest, f) {
					res.SharedUncommitted = append(res.SharedUncommitted, f)
				} else {
					res.Uncommitted = append(res.Uncommitted, f)
				}
			}
		}
		if _, err := r.Run(repo.MainRoot, "git", "var", "GIT_COMMITTER_IDENT"); err != nil {
			res.Blockers = append(res.Blockers, "git has no committer identity here; set user.name and user.email (git config), or restart the dashboard with flai dashboard so it passes yours into the container")
			res.addActions(actions.Accept(it.ID))
		}
	} else if _, err := os.Stat(filepath.Join(repo.MainRoot, ".git")); err == nil {
		res.Blockers = append(res.Blockers, "this is a git repository but git cannot be run here; accept from a shell with flai accept "+it.ID)
		res.addActions(actions.Accept(it.ID))
	}
	if res.CommitOnly {
		// The merge, the transition, and the archive are behind it, so
		// nothing they check applies; the commit names the epic it archived.
		res.Epic = archivedEpic(repo, it, dirty)
		threadsToResolve(repo, it, res)
		return res, nil
	}
	// The workflow's own rules for done (open tasks, unticked criteria) are
	// checked on a copy before the branch is merged: a story that cannot be
	// done must not have its branch merged and its worktree removed first,
	// which is what happened until S-0041 found it from the review page. The
	// acceptance's transition names the rules it passes (ADR-0301 §4).
	if !res.Resumed {
		if items, err := repo.List(false); err == nil {
			probe := *it
			probe.Transitions = append([]workitem.Transition(nil), it.Transitions...)
			walked := true
			for _, st := range StepsToAccept(wf, it.Type, it.Status) {
				if b := acceptRuleBlocker(wf, &probe, st, items); b != "" {
					res.Blockers = append(res.Blockers, b)
					walked = false
					break
				}
				if _, err := repo.Move(&probe, st, workitem.MoveOptions{By: by, Now: now, Items: items}); err != nil {
					res.Blockers = append(res.Blockers, strings.TrimPrefix(err.Error(), "rule: "))
					walked = false
					break
				}
			}
			if walked && it.Type == workitem.Story {
				res.Blockers = append(res.Blockers, epicAccepted(repo, res, &probe, it.Status, by, now)...)
			}
		}
	}
	// A nature with no release rule is refused here, before the merge.
	if _, err := release.LevelFor(it); err != nil {
		res.Blockers = append(res.Blockers, err.Error())
	}
	// An experiment is accepted only with its results document (ADR-0066).
	if experiment.Needs(it) {
		if b := resultsBlocker(r, repo, it, useGit); b != "" {
			res.Blockers = append(res.Blockers, b)
		}
	}
	// A story worktree git cannot open from here (I-0017): its links are
	// absolute host paths, and this process sees the repository somewhere
	// else. Say what to do instead of failing later with git's own error.
	if wt := repo.WorktreePath(it.ID); useGit && it.Type == workitem.Story {
		if _, err := os.Stat(wt); err == nil {
			if _, err := r.Run(wt, "git", "rev-parse", "--git-dir"); err != nil {
				log.Warn("story worktree cannot be opened by git", "component", "git", "worktree", rel(repo.MainRoot, wt), "err", err)
				res.Blockers = append(res.Blockers, fmt.Sprintf("git cannot open the story worktree %s from here: the paths git keeps for it do not exist in this environment, which happens when the dashboard sees the repository at a different path than the host does. Accept from a shell on the host with flai accept %s, or stop the dashboard and start it with flai dashboard, which mounts the repository at its host path", rel(repo.MainRoot, wt), it.ID))
				res.addActions(actions.Accept(it.ID))
			} else if dirty, err := repo.Uncommitted(it.ID); err == nil && len(dirty) > 0 {
				res.WorktreeUncommitted = dirty
				res.Blockers = append(res.Blockers, repo.UncommittedRule(it.ID, dirty, "accepting"))
			}
		}
	}
	if it.Type == workitem.Story && useGit && storygit.BranchExists(r, repo.MainRoot, storygit.Branch(it.ID)) {
		res.Branch = storygit.Branch(it.ID)
		// a conflict git-added unresolved is refused by the merge, so the
		// preview names it before Accept is pressed (S-0276)
		if b, err := ConflictMarkers(r, repo, it.ID); err != nil {
			res.Blockers = append(res.Blockers, fmt.Sprintf("cannot read %s for merge conflict markers: %v", res.Branch, err))
		} else if b != "" {
			res.Blockers = append(res.Blockers, b)
		}
		// a change to a path Claude Code protects takes effect for every
		// agent once merged, so only the operator accepts it (ADR-0106); so
		// does a change to the workflow file, which is code the operator runs
		// (ADR-0301 §7)
		if diff, err := storygit.StoryDiff(r, repo, it.ID); err != nil {
			res.Blockers = append(res.Blockers, fmt.Sprintf("cannot read what %s changes to check it for paths Claude Code protects: %v", res.Branch, err))
		} else {
			changed := changedPaths(diff)
			res.Protected = protected.Changed(changed)
			if wf := workflow.Rel(repo.Manifest.Layout["design"]); slices.Contains(changed, wf) {
				res.WorkflowFile = wf
			}
			operatorOnly(repo, it, by, opts, res)
		}
	}
	// the forge's checks and reviews gate every acceptance, the
	// orchestrator's included (ADR-0169)
	if it.Type == workitem.Story && repo.Manifest.Acceptance.PullRequest() && !res.Resumed {
		forgeGate(r, repo, it.ID, res)
	}
	// the story's last report is read once against its branch's head, for the
	// close-out running at another commit and the queue tiers (I-0384)
	var last lastVerify
	if it.Type == workitem.Story && res.Branch != "" && !res.Resumed {
		last = readLastVerify(r, repo, it.ID, res.Branch, log)
		res.VerifyRunning, res.VerifyRunningWhy = last.rep.Running, verifyRunningWhy(it.ID, last)
	}
	if approves {
		// the lane verifies the story before it lands it (ADR-0399)
		approvalGate(r, repo, it, res)
	} else {
		// while the merge queue batches, the operator's acceptance waits for
		// the tiers it leaves to the batch to run at the story's head
		// (ADR-0221)
		queueTiersGate(repo, it, res, opts, last)
		// a verify main has outrun since does not vouch for the head the
		// acceptance lands, whoever accepts but the queue (ADR-0291)
		verifyBehindMainGate(r, repo, it, res, opts)
		// a suite the acceptance needs that the last verify did not run does
		// not vouch for the story, whoever accepts but the queue (ADR-0312 §3)
		verifySuitesGate(repo, it, res, opts, last)
	}
	// the queue's landing takes the batch's verification of the story's
	// rebased head (ADR-0176), and the lane's landing its state job's
	// (ADR-0394); for the orchestrator, in place of its own
	var landing []string
	switch {
	case opts.Batch != "":
		res.Batch = opts.Batch
		landing = batchLanding(r, repo, it.ID, res)
	case opts.Lane != "":
		res.Lane = opts.Lane
		landing = laneLanding(r, repo, it, res)
	}
	if !opts.Orchestrator {
		res.Blockers = append(res.Blockers, landing...)
	}
	if opts.Orchestrator {
		res.Evidence = opts.Evidence
		// a story the orchestrator moved to done met its conditions then:
		// its acceptance is finished as the operator's resume finishes one
		// (ADR-0189)
		if !res.Resumed || it.Type != workitem.Story {
			res.OrchestratorBlockers, res.Verified = orchestratorBlockers(r, repo, it, opts, res.Protected, res.WorkflowFile, res.Verified, landing)
		}
	}
	// while the kluster host action is on, a change the cluster has not run
	// at the story's head is not shipped, whoever accepts it (ADR-0254 §5a);
	// the lane deploys and checks the story the operator approves
	if !approves {
		klusterGate(r, repo, it, res, opts)
	}
	// a file outside the shared set the story's change would overwrite
	// refuses every acceptance that merges here but the queue's landing,
	// which holds such a story back itself (ADR-0178, ADR-0248); the
	// orchestrator's dry run reads the code among its own blockers, and the
	// operator's approval is judged by approvalGate
	if res.Branch != "" && opts.Batch == "" && !approves {
		if b, acts := dirtyMainBlocker(r, repo, it.ID, res.Uncommitted); b != nil {
			if opts.Orchestrator {
				res.OrchestratorBlockers = append(res.OrchestratorBlockers, *b)
			} else {
				res.Blockers = append(res.Blockers, b.Message)
			}
			res.addActions(acts...)
		}
	}
	for _, b := range res.OrchestratorBlockers {
		res.Blockers = append(res.Blockers, b.Message)
	}
	// a blocked acceptance names the job of the story that runs and what it
	// waits on, as far as the records go (S-0923)
	if it.Type == workitem.Story && !res.Resumed && len(res.Blockers) > 0 {
		res.Waits = waitChain(repo, it.ID, log)
	}
	if approves {
		// an open thread refuses the approval, so it resolves none, and flai
		// serve rebases a story waiting for its approval on its own when main
		// overlaps it (ADR-0401 §1), so the approval offers no rebase and resolve
		return res, nil
	}
	// what a rebase and resolve clears, by the rule the orchestrator's
	// request is taken on (ADR-0331 §2, I-0438)
	res.Resolves = ResolveClears(last.head, last.rep, last.ok, res)
	res.Resolvable = len(res.Resolves) > 0
	threadsToResolve(repo, it, res)
	return res, nil
}

// VerifyPassedAt reports whether a story's last flai verify report rep, ok
// as verify.LastReport gives them, passed at head, the head of its branch;
// never when head is "".
func VerifyPassedAt(head string, rep verify.Report, ok bool) bool {
	return ok && rep.Passed && head != "" && rep.Commit == head
}

// ResolveClears is the codes of what holds a story's acceptance, whose
// preview is res, that a rebase and resolve clears, given the head of its
// branch and its last flai verify report rep, ok as verify.LastReport gives
// them: unverified while that verify did not pass at the head,
// verify_behind_main, and verify_suites, in that order, since the job rebases
// the branch onto the main branch and runs the close-out, with the suites the
// acceptance needs, at the rebased head (ADR-0313, ADR-0331 §2). Nil when
// nothing holds the story or it has no branch head: what else holds it, such
// as an unticked criterion, an open thread, or the kluster gate, no rebase
// and close-out settles (I-0438).
func ResolveClears(head string, rep verify.Report, ok bool, res *Acceptance) []string {
	if head == "" || len(res.Blockers) == 0 {
		return nil
	}
	var codes []string
	if !VerifyPassedAt(head, rep, ok) {
		codes = append(codes, BlockUnverified)
	}
	if res.VerifyBehindMainBlocker != nil {
		codes = append(codes, BlockVerifyBehindMain)
	}
	if res.VerifySuitesBlocker != nil {
		codes = append(codes, BlockVerifySuites)
	}
	return codes
}

// dirtyMainBlocker is the blocker dirty_main for story id when its change,
// its branch from the commit it shares with the main branch, would overwrite
// one of rest, the main checkout's uncommitted and untracked files outside
// the shared set, naming the files and the command that sets them aside,
// with DirtyMainActions for them; nil when it would overwrite none. The
// rest's other files stop nothing: the acceptance leaves them as they are,
// and the shared set is committed before the merge, so it is never among
// them (ADR-0189, ADR-0248). What git cannot read is the blocker too, with
// no action, since the merge would meet it unread.
func dirtyMainBlocker(r execx.Runner, repo *workitem.Repo, id string, rest []string) (*Blocker, []actions.Action) {
	if len(rest) == 0 {
		return nil, nil
	}
	branch := storygit.Branch(id)
	unread := func(err error) (*Blocker, []actions.Action) {
		return &Blocker{Code: BlockDirtyMain, Message: fmt.Sprintf("cannot read which uncommitted files of the main checkout %s would overwrite: %v; check that git can read the main checkout and %s (ADR-0248)", branch, err, branch)}, nil
	}
	main, err := storygit.MainBranch(r, repo.MainRoot)
	if err != nil {
		return unread(fmt.Errorf("find the main branch: %w", err))
	}
	paths, err := storygit.ChangedAmong(r, repo.MainRoot, main, branch, rest)
	if err != nil {
		return unread(err)
	}
	if len(paths) == 0 {
		return nil, nil
	}
	return &Blocker{Code: BlockDirtyMain, Message: DirtyMainMessage(id, paths)}, DirtyMainActions(id, paths)
}

// DirtyMainMessage is why story id cannot be accepted while its change would
// overwrite paths, files the main checkout has not committed outside the
// shared set, which every acceptance leaves as they are. A story's agent and
// the orchestrator read it as well as the operator, so it keeps the commands
// they run, git stash push of the paths and git stash apply to restore them,
// and names the operator's buttons by their labels: DirtyMainActions', and
// Restore the changes on the Main checkout page (ADR-0248, ADR-0402 § 3).
func DirtyMainMessage(id string, paths []string) string {
	return fmt.Sprintf("%s's change would overwrite %s, which the main checkout has not committed and the acceptance leaves as they are, so it is not accepted: commit them, or set them aside with %s or the operator's %s, which keeps them in a stash named for this hold, and accept again once they are clean; once %s is accepted, restore them from that stash, found by its name in git stash list, with git stash apply or the operator's %s on the page %s (ADR-0248)",
		id, strings.Join(paths, ", "), mergequeue.FreeCommand(paths), actions.SetChangesAsideLabel, id, actions.RestoreStashLabel, actions.MainCheckoutPage)
}

// DirtyMainActions are the steps DirtyMainMessage names for the operator on
// story id, held by paths, as actions: Set the changes aside of those paths.
func DirtyMainActions(id string, paths []string) []actions.Action {
	return mergequeue.HeldBackActions(id, paths)
}

// queueTiersGate sets on res the tiers marked queue that the last flai verify
// of story it did not run at the head of res.Branch, why, and, unless
// opts.WithoutQueueTiers, the blocker queue_tiers (ADR-0221). It gates only a
// story with a branch, not done already, while the merge queue batches
// (opts.QueueBatches), and neither the orchestrator's acceptance, which
// enqueues the story instead (S-0403), nor the queue's landing, whose batch
// ran every tier, nor the validating lane's, whose state job verified the
// story over the main it lands on (ADR-0394). last is the story's last
// report read against that head. It
// judges only the tiers of the suites the verify of the workflow's acceptance
// lists, and none when it lists none (ADR-0312 §3), the tiers of each suite
// that verify's when names judged as queue tiers (ADR-0359 §3).
func queueTiersGate(repo *workitem.Repo, it *workitem.Item, res *Acceptance, opts AcceptOptions, last lastVerify) {
	if it.Type != workitem.Story || res.Branch == "" || res.Resumed || opts.Orchestrator || opts.landsVerified() || !opts.QueueBatches {
		return
	}
	res.QueueTiers, res.QueueTiersWhy = queueTiersNotRun(repo, it.ID, res.Branch, last, workitem.AcceptSuites(repo.Flow(), it.Type), workitem.AcceptWhen(repo.Flow(), it.Type))
	if res.QueueTiersWhy == "" || opts.WithoutQueueTiers {
		return
	}
	b := QueueTiersBlocker(it.ID, res.QueueTiersWhy)
	res.QueueTiersBlocker = &b
	res.Blockers = append(res.Blockers, b.Message)
	res.addActions(QueueTiersActions(it.ID)...)
}

// queueTiersNotRun is verify.QueueTiersNotRunOf for the suites need names and
// story id's last report against the head of branch, as last read them, with
// the tiers its worktree's manifest declares, which its flai verify ran, or
// the main checkout's when it has no worktree, each tier that is not manual
// of a suite when names, the when of the acceptance's verify, given queue and
// its patterns (verify.WithWhen, ADR-0359 §3): a report not at the head names
// the close-out job running (I-0384). Nothing when need is nil, which needs
// no suite, or when the story's workflow file names suites and none of those
// tiers is a queue tier, one that gives when or one when names, the kinds
// still honoured there (ADR-0323 §2, ADR-0359 §5). A head, a report, or tiers
// that cannot be read is why, naming the error, so the gate never opens
// unread.
func queueTiersNotRun(repo *workitem.Repo, id, branch string, last lastVerify, need *workflow.Suites, when map[string][]string) ([]string, string) {
	if need == nil {
		return nil, ""
	}
	if last.headErr != nil {
		return nil, fmt.Sprintf("cannot read the head of %s: %v", branch, last.headErr)
	}
	if last.err != nil {
		return nil, fmt.Sprintf("cannot %v", last.err)
	}
	root := storyRoot(repo, id)
	tiers, err := verify.CheckoutTiers(root)
	if err != nil {
		return nil, fmt.Sprintf("cannot read the tiers of %s: %v", rel(repo.MainRoot, root), err)
	}
	tiers = verify.WithWhen(tiers, when)
	if !verify.QueueKeysHonoured(root) && !slices.ContainsFunc(tiers, func(t verify.Tier) bool { return t.Queue }) {
		// its workflow file names suites, which decide in place of a queue
		// without when, and no tier gives when nor is named by the
		// acceptance's (ADR-0323 §2, ADR-0359 §5)
		return nil, ""
	}
	return verify.QueueTiersNotRunOf(last.rep, last.ok, last.head, tiers, need)
}

// lastVerify is a story's last flai verify report read against the head of
// its branch, with the close-out job that runs at another commit than the
// report's (I-0384).
type lastVerify struct {
	// head is the branch's head, "" when headErr says why it cannot be read.
	head    string
	headErr error
	// rep and ok are verify.LastReportAt's, err why the report cannot be read.
	rep verify.Report
	ok  bool
	err error
}

// readLastVerify reads story id's last report against the head of branch,
// read once with git rev-parse. A close-out job whose state cannot be read is
// logged and taken as none, so that it moves no blocker: the report is read
// again without it.
func readLastVerify(r execx.Runner, repo *workitem.Repo, id, branch string, log *slog.Logger) lastVerify {
	var last lastVerify
	if head, err := r.Run(repo.MainRoot, "git", "rev-parse", "--verify", "--quiet", branch+"^{commit}"); err != nil {
		last.headErr = err
	} else {
		last.head = strings.TrimSpace(head)
	}
	last.rep, last.ok, last.err = verify.LastReportAt(repo, id, last.head)
	if last.err == nil {
		return last
	}
	// LastReportAt fails on the report or on the job; the report alone says which
	rep, ok, err := verify.LastReport(repo, id)
	if err != nil {
		last.err = err
		return last
	}
	log.Warn("cannot tell whether a close-out job runs", "component", "accept", "item", id, "err", last.err)
	last.rep, last.ok, last.err = rep, ok, nil
	last.rep.Moved = ok && last.head != "" && rep.Commit != last.head
	return last
}

// verifyRunningWhy says that story id's close-out job last found runs, at
// which commit and step, and that the preview is as of the last finished
// report, the one last read; "" when no job runs at another commit than the
// report's (I-0384).
func verifyRunningWhy(id string, last lastVerify) string {
	p := last.rep.Running
	if p == nil {
		return ""
	}
	s := "close-out job " + p.ID + " runs"
	switch {
	case p.Head != "" && p.Head != last.head && last.head != "":
		s += " at " + shortSHA(p.Head) + ", not at " + id + "'s head " + shortSHA(last.head)
	case p.Head != "" && p.Head != last.head:
		s += " at " + shortSHA(p.Head)
	case last.head != "":
		s += " at " + id + "'s head " + shortSHA(last.head)
	default:
		s += " on " + id
	}
	if p.Step != "" {
		s += ", at its step " + p.Step
	}
	if !last.ok {
		return s + "; no flai verify has finished on " + id + " yet, so this preview has no report to go by until the job ends (I-0384)"
	}
	return s + "; this preview is as of " + id + "'s last finished flai verify, at " + shortSHA(last.rep.Commit) + ", until the job ends (I-0384)"
}

// QueueTiersBlocker is why story id cannot be accepted by hand while the
// merge queue batches and its tiers marked queue did not run at its head, for
// the reason why gives, naming the ways out (ADR-0221).
func QueueTiersBlocker(id, why string) Blocker {
	return Blocker{Code: BlockQueueTiers, Message: fmt.Sprintf("%s's tiers marked queue have not run at its head: %s; while the merge queue batches, a hand acceptance waits for them: run flai verify %s --all, which reuses the tiers its last run passed at the same patch, enqueue it with flai queue add %s, or, as the operator in a shell, accept it with flai accept %s --without-queue-tiers (ADR-0221)", id, why, id, id, id)}
}

// QueueTiersActions are the steps QueueTiersBlocker names for story id that
// the dashboard can take: its close-out and its enqueue. The acceptance
// --without-queue-tiers stays in a shell (ADR-0221).
func QueueTiersActions(id string) []actions.Action {
	return []actions.Action{actions.CloseOut(id), actions.Enqueue(id)}
}

// verifyBehindMainGate sets on res the tiers story it's last passing flai verify
// ran that the main paths overlapping its change set, brought in since, send
// back, and the blocker verify_behind_main they bring (ADR-0291, ADR-0303). It
// gates a story with a branch, not done already, in every acceptance but the
// merge queue's landing, whose batch ran every tier over the main it lands on,
// the validating lane's, whose state job judges main's moves with the gate's
// own judgement (laneLanding, ADR-0394), and the operator's acceptance that
// enqueues the story (opts.Enqueues), whose
// batch will: that one has res.StaleTiersQueued in place of the blocker, for
// a why that is an error too, which the enqueue does not read (ADR-0308).
// The blocker is among the acceptance's blockers, not the orchestrator's own:
// the orchestrator's enqueue vouches with those alone, and the batch runs
// every tier. Only tiers of the suites the verify of the workflow's
// acceptance lists are sent back, and none when it lists none (ADR-0312 §3);
// while the queue batches (opts.QueueBatches), none of a suite that verify's
// when leaves to the batch for the story (ADR-0359 §2).
func verifyBehindMainGate(r execx.Runner, repo *workitem.Repo, it *workitem.Item, res *Acceptance, opts AcceptOptions) {
	if it.Type != workitem.Story || res.Branch == "" || res.Resumed || opts.landsVerified() {
		return
	}
	behind := verify.BehindMainWhen(r, repo, it.ID, workitem.AcceptSuites(repo.Flow(), it.Type), opts.QueueBatches)
	res.StaleTiers = behind.Stale
	why := behind.Why
	if why == "" {
		return
	}
	if opts.Enqueues() {
		res.StaleTiersQueued = fmt.Sprintf("%s's verify does not cover the main branch it would land on: %s; the acceptance enqueues it, and the merge queue's batch runs every tier again over the main it lands on (ADR-0291, ADR-0308)", it.ID, why)
		return
	}
	b := VerifyBehindMainBlocker(it.ID, why)
	res.VerifyBehindMainBlocker = &b
	res.Blockers = append(res.Blockers, b.Message)
}

// storyRoot is story id's worktree when it has one, else the main checkout.
func storyRoot(repo *workitem.Repo, id string) string {
	root := repo.WorktreePath(id)
	if _, err := os.Stat(root); err != nil {
		return repo.MainRoot
	}
	return root
}

// VerifyBehindMainBlocker is why story id cannot be accepted while the main branch
// has brought in, since its last passing flai verify, paths that overlap its
// change set and send back a tier that verify ran, for the reason why gives,
// naming the way out (ADR-0291, ADR-0303).
func VerifyBehindMainBlocker(id, why string) Blocker {
	return Blocker{Code: BlockVerifyBehindMain, Message: fmt.Sprintf("%s's verify does not cover the main branch it would land on: %s; ask for its close-out again, with the MCP tool verify or flai verify %s --job, which syncs story/%s onto the main branch and runs again only the tiers its new paths send back, and accept it once that passes (ADR-0291, ADR-0303)", id, why, id, id)}
}

// verifySuitesGate sets on res the suites the verify of the workflow's
// acceptance lists that story it's last flai verify, as last read it, did not
// select, and the blocker verify_suites they bring (ADR-0312 §3). It gates
// the acceptances verify_behind_main gates, a story with a branch, not done
// already, but for the merge queue's landing, whose batch verified it, and
// the validating lane's, whose state job did (ADR-0394). One
// that enqueues the story (opts.Enqueues) lands nothing: it has
// res.SuitesNotRunQueued in place of the blocker, since the merge queue holds
// the story, not eligible as verify_suites, until a flai verify runs the
// suites (ADR-0308). Under an acceptance that needs every suite it holds only
// a story in the validating lane, as laneSuitesGate says, so nothing on the
// baseline; with no verify on the acceptance it holds nothing. A report that cannot be
// read is the blocker too, so the gate never opens unread. The blocker is
// among the acceptance's blockers, as verify_behind_main's is. While the
// queue batches (opts.QueueBatches), a listed suite that verify's when leaves
// to the batch for the story, its claim and the paths its last flai verify
// changed matching none of its patterns, is not needed (ADR-0359 §2).
func verifySuitesGate(repo *workitem.Repo, it *workitem.Item, res *Acceptance, opts AcceptOptions, last lastVerify) {
	if it.Type != workitem.Story || res.Branch == "" || res.Resumed || opts.landsVerified() {
		return
	}
	need, left := repo.StoryAcceptSuites(it.ID, last.rep.Paths, opts.QueueBatches)
	if need != nil && need.All {
		laneSuitesGate(repo, it, res, opts, last)
		return
	}
	if need == nil || (len(need.Names) == 0 && len(left) > 0) {
		return
	}
	var b Blocker
	if last.err != nil {
		b = Blocker{Code: BlockVerifySuites, Message: fmt.Sprintf("cannot tell whether %s's last flai verify ran %s, which its acceptance needs: cannot %v (ADR-0312 §3)", it.ID, strings.Join(need.Names, ", "), last.err)}
	} else {
		res.SuitesNotRun = verify.SuitesNotRun(last.rep, last.ok, need)
		if len(res.SuitesNotRun) == 0 {
			return
		}
		if opts.Enqueues() {
			res.SuitesNotRunQueued = verify.SuitesNotRunText(it.ID, res.SuitesNotRun) + "; the acceptance enqueues it, and the merge queue holds it, not eligible as verify_suites, until a flai verify runs them (ADR-0308)"
			return
		}
		b = VerifySuitesBlocker(it.ID, res.SuitesNotRun)
	}
	res.VerifySuitesBlocker = &b
	res.Blockers = append(res.Blockers, b.Message)
}

// laneSuitesGate sets on res the blocker verify_suites of story it's
// acceptance by hand from the validating lane, whose verify needs every suite
// (S-1078): the suites the lane's runs names must have passed at the head of
// the story's branch, either in its last flai verify, as last read it, with no
// tier of them carried from an earlier commit (ADR-0415 §6), or in the state
// job of its entry into the lane. The move to review may name fewer
// suites, so without it a story moved into the lane by hand could be accepted
// with none of them run. A job or a report that cannot be read shows nothing, so
// the acceptance is held unless the other shows them passed; a head that cannot
// be read holds it always. It holds nothing outside the lane, in a lane whose
// runs names no suite, nor for an acceptance that enqueues the story, which the
// merge queue's batch verifies.
func laneSuitesGate(repo *workitem.Repo, it *workitem.Item, res *Acceptance, opts AcceptOptions, last lastVerify) {
	w := repo.Flow()
	if !inLane(w, it) || opts.Enqueues() {
		return
	}
	need := w.StateRuns(it.Status).Suites
	if need == nil {
		return
	}
	missing := verify.SuitesNotRun(last.rep, last.ok && last.err == nil, need)
	var carried []string
	if last.ok && last.err == nil {
		// the report keeps the entry of a suite its run did not select: that
		// suite is missing, not carried
		carried = slices.DeleteFunc(verify.SuitesCarried(last.rep, need), func(s string) bool { return slices.Contains(missing, s) })
	}
	ran := len(missing) == 0 && len(carried) == 0 && (!need.All || last.rep.Suites == nil)
	if ran && last.err == nil && last.ok && last.rep.Passed && last.head != "" && last.rep.Commit == last.head {
		return
	}
	why := laneJobUnverified(repo, it, last)
	if why == "" {
		return
	}
	if len(carried) > 0 {
		why = fmt.Sprintf("its last flai verify reused tiers of %s that passed at an earlier commit, and %s", strings.Join(carried, ", "), why)
	}
	what := "every suite"
	if !need.All {
		what = strings.Join(need.Names, ", ")
	}
	res.SuitesNotRun = slices.Concat(missing, carried)
	b := Blocker{Code: BlockVerifySuites, Message: fmt.Sprintf("%s is accepted from %s only once %s passed at its branch's head, which neither its last flai verify nor the state job of its entry into %s shows: %s; wait for that job, or ask for its close-out, with the MCP tool verify or flai verify %s --job, which runs every suite there, and accept it once that passes (ADR-0312 §3)", it.ID, it.Status, what, it.Status, why, it.ID)}
	res.VerifySuitesBlocker = &b
	res.Blockers = append(res.Blockers, b.Message)
}

// laneJobUnverified is why story it's latest state job did not verify the
// head of its branch, as last read it, in the validating lane it is in: it
// has had none, the job cannot be read, ran for another entry, has not ended,
// or did not pass (laneJobUnpassed), or it verified another commit; "" when
// it did.
func laneJobUnverified(repo *workitem.Repo, it *workitem.Item, last lastVerify) string {
	j, ok, err := closeout.ReadStateJob(repo.CacheDir(), it.ID)
	switch {
	case err != nil:
		return fmt.Sprintf("cannot %v", err)
	case !ok:
		return "it has had no state job"
	}
	if why := laneJobUnpassed(it, j, j.ID); why != "" {
		return why
	}
	switch {
	case last.head == "":
		return fmt.Sprintf("cannot read the head of %s: %v", storygit.Branch(it.ID), last.headErr)
	case j.Commit != last.head:
		return fmt.Sprintf("state job %s verified %s, and %s is at %s", j.ID, short(j.Commit), storygit.Branch(it.ID), short(last.head))
	}
	return ""
}

// VerifySuitesBlocker is why story id cannot be accepted while its last flai
// verify did not run suites, which the verify of the workflow's acceptance
// lists, naming them and the close-out that runs them (ADR-0312 §3).
func VerifySuitesBlocker(id string, suites []string) Blocker {
	return Blocker{Code: BlockVerifySuites, Message: verify.SuitesNotRunText(id, suites)}
}

// klusterGate sets on res why story it is not accepted yet while the kluster
// host action is on for the project (opts.KlusterOn) and its manifest has a
// kluster: block, and, unless opts.WithoutKluster lifts it for the operator's
// acceptance, the blocker kluster (ADR-0254 §5a): every acceptance waits for
// the story's namespace to be deployed at its branch's head and, while
// opts.ChecksOn, for the checks run against it to pass there. For the
// orchestrator's acceptance the blocker is among its own. It gates only a
// story with a branch, not done already: one with no branch merges no change
// to deploy.
func klusterGate(r execx.Runner, repo *workitem.Repo, it *workitem.Item, res *Acceptance, opts AcceptOptions) {
	if it.Type != workitem.Story || res.Branch == "" || res.Resumed || !opts.KlusterOn || repo.Manifest.Kluster == nil {
		return
	}
	res.KlusterWhy = klusterHeld(r, repo, it.ID, opts.ChecksOn)
	if res.KlusterWhy == "" || (opts.WithoutKluster && !opts.Orchestrator && !opts.landsVerified()) {
		return
	}
	b := KlusterBlocker(it.ID, res.KlusterWhy)
	res.KlusterBlocker = &b
	res.addActions(KlusterActions(it.ID)...)
	if opts.Orchestrator {
		res.OrchestratorBlockers = append(res.OrchestratorBlockers, b)
		return
	}
	res.Blockers = append(res.Blockers, b.Message)
}

// klusterHeld is why story id's namespace does not let it be accepted, as
// kluster.AcceptGate says it for the head of its branch in the main checkout,
// with checksOn, judging a record's commit at that head with r and the
// manifest's layout (ADR-0292 §3); "" when it does. A head, a record, or a
// diff that cannot be read is why, naming the error, so the gate never opens
// unread.
func klusterHeld(r execx.Runner, repo *workitem.Repo, id string, checksOn bool) string {
	head, err := kluster.StoryHead(r, repo.MainRoot, id)
	if err != nil {
		return fmt.Sprintf("cannot %v", err)
	}
	ok, why, err := kluster.AcceptGate(r, repo.MainRoot, repo.Manifest, id, head, checksOn)
	switch {
	case err != nil:
		return fmt.Sprintf("cannot tell whether its namespace was deployed at its head: %v", err)
	case ok:
		return ""
	}
	return why
}

// KlusterBlocker is why story id cannot be accepted while the kluster host
// action is on, for the reason why gives, naming the ways out (ADR-0254 §5a).
func KlusterBlocker(id, why string) Blocker {
	return Blocker{Code: BlockKluster, Message: fmt.Sprintf("the kluster host action is on, so %s is accepted only once its namespace was deployed at its head and, while the checks host action is on, the checks run against it passed there: %s; wait for flai serve to deploy it and run its checks, which flai kluster status shows, deploy it with flai kluster deploy %s in a shell on the host, or, as the operator in a shell, accept it with flai accept %s --without-kluster (ADR-0254)", id, why, id, id)}
}

// KlusterActions are the steps KlusterBlocker names for story id that the
// dashboard can take: its namespace's deploy. flai kluster status is a read,
// which the deploy's follow shows, and the acceptance --without-kluster
// stays in a shell (ADR-0385 § 4).
func KlusterActions(id string) []actions.Action {
	return []actions.Action{actions.Deploy(id)}
}

// addActions adds acts to the acceptance's actions, each once.
func (a *Acceptance) addActions(acts ...actions.Action) {
	a.Actions = actions.Union(a.Actions, acts)
}

// waitChain is what story id's running job waits on, link by link (S-0923):
// the job, its state job before its close-out or resolve job; what it waits
// on, as its record says, without the upgrade that holds it; and what that
// waits on in turn, the deploy of the story's namespace running at the
// awaited head as its record says, else the upgrade that holds the kluster
// pass's jobs, else the kluster pass that has recorded nothing yet. Nil while
// no job of the story runs. A job or a record that cannot be read ends the
// chain before it, logged, so that it moves no blocker.
func waitChain(repo *workitem.Repo, id string, log *slog.Logger) []Wait {
	j, ok := runningJob(repo.CacheDir(), id, log)
	if !ok {
		return nil
	}
	chain := []Wait{jobLink(j)}
	if j.WaitsOn == nil {
		return chain
	}
	w := *j.WaitsOn
	held := w.Held
	w.Held = ""
	chain = append(chain, Wait{What: w.Describe(), Kind: w.Kind, Story: w.Story, Commit: w.Commit, Since: w.Since})
	if l, ok := klusterLink(repo, w, held, log); ok {
		chain = append(chain, l)
	}
	return chain
}

// runningJob is story id's state job when it runs, else its close-out or
// resolve job when that runs, under cacheDir, and true; false when neither
// runs or the one that might cannot be read, which is logged.
func runningJob(cacheDir, id string, log *slog.Logger) (closeout.Job, bool) {
	for _, read := range []func(string, string) (closeout.Job, bool, error){closeout.ReadStateJob, closeout.ReadJob} {
		j, ok, err := read(cacheDir, id)
		if err != nil {
			log.Warn("cannot tell what a job of the story waits on", "component", "accept", "item", id, "err", err)
			continue
		}
		if ok && j.Running() {
			return j, true
		}
	}
	return closeout.Job{}, false
}

// jobLink is the first link of a wait chain, running job j: its story, kind,
// id, the state a state job runs for, and its head.
func jobLink(j closeout.Job) Wait {
	name, kind := "close-out job", WaitCloseOut
	switch j.Kind {
	case closeout.KindState:
		name, kind = "state job", closeout.KindState
	case closeout.KindResolve:
		name, kind = "resolve job", closeout.KindResolve
	}
	what := j.Story + "'s " + name + " " + j.ID
	if j.Kind == closeout.KindState && j.State != "" {
		what += " on entering " + j.State
	}
	if j.Head != "" {
		what += ", at " + short(j.Head)
	}
	return Wait{What: what, Kind: kind, Job: j.ID, Story: j.Story, Commit: j.Head, Since: j.Started}
}

// klusterLink is what w, a wait on the kluster pass's deploy or checks run,
// waits on: the deploy of its story's namespace when the namespace's record
// says it runs at w's head, else held, the flai release whose upgrade holds
// the kluster pass's jobs, when one does, else the kluster pass, which has
// recorded no such deploy or checks run yet; false for a wait on anything
// else, and for a record that cannot be read, which is logged.
func klusterLink(repo *workitem.Repo, w closeout.JobWait, held string, log *slog.Logger) (Wait, bool) {
	if w.Kind != closeout.WaitKlusterDeploy && w.Kind != closeout.WaitKlusterChecks {
		return Wait{}, false
	}
	ns, err := kluster.StoryNamespace(w.Story)
	if err != nil {
		log.Warn("cannot tell what a job's wait on the kluster pass waits on", "component", "accept", "item", w.Story, "err", err)
		return Wait{}, false
	}
	rec, ok, err := kluster.ReadRecord(repo.MainRoot, ns)
	if err != nil {
		log.Warn("cannot tell what a job's wait on the kluster pass waits on", "component", "accept", "item", w.Story, "err", err)
		return Wait{}, false
	}
	switch {
	case ok && rec.Outcome == kluster.OutcomeRunning && rec.Commit == w.Commit:
		what := fmt.Sprintf("the deploy of namespace %s at %s, running since %s", ns, short(w.Commit), rec.StartedAt.UTC().Format("15:04:05Z"))
		return Wait{What: what, Kind: WaitKlusterRunning, Story: w.Story, Commit: w.Commit, Since: rec.StartedAt}, true
	case held != "":
		what := "flai serve's upgrade to flai " + held + ", whose drain holds the kluster pass's jobs"
		return Wait{What: what, Kind: WaitUpgrade, Release: held}, true
	}
	run := "deploy"
	if w.Kind == closeout.WaitKlusterChecks {
		run = "checks run"
	}
	what := fmt.Sprintf("flai serve's kluster pass, which has recorded no %s of %s at %s yet", run, w.Story, short(w.Commit))
	return Wait{What: what, Kind: WaitKlusterPass, Story: w.Story, Commit: w.Commit}, true
}

// doneBy is who made it's last move to a state of w's accepted kind, as its
// transitions record it; "" when none records one.
func doneBy(w workflow.Workflow, it *workitem.Item) string {
	for i := len(it.Transitions) - 1; i >= 0; i-- {
		if workitem.IsKind(w, it.Transitions[i].To, workflow.KindAccepted) {
			return it.Transitions[i].By
		}
	}
	return ""
}

// batchLanding is every reason the merge queue does not let story id land
// now from res.Batch, as mergequeue.Landable gives them, a queue's state or
// main branch it cannot read among them, none when it may; when it may, it
// sets res.Verified to the story's rebased head in the batch, the commit the
// batch verified (ADR-0176).
func batchLanding(r execx.Runner, repo *workitem.Repo, id string, res *Acceptance) []string {
	head, reasons, acts, err := mergequeue.LandableActs(r, repo, id, res.Batch)
	switch {
	case err != nil:
		return []string{fmt.Sprintf("cannot check that %s may land from merge queue batch %s: %v", id, res.Batch, err)}
	case len(reasons) > 0:
		res.addActions(acts...)
		return reasons
	case head.Rebased == "":
		return []string{fmt.Sprintf("merge queue batch %s kept no rebased head for %s, so the commit it verified is not known; the batch must be built again from the main branch", res.Batch, id)}
	}
	res.Verified = head.Rebased
	return nil
}

// landsVerified reports whether the acceptance with o is a landing that takes
// a verification flai serve ran in place of the story head's own: the merge
// queue's, o.Batch (ADR-0176), or the validating lane's, o.Lane (ADR-0394).
func (o AcceptOptions) landsVerified() bool { return o.Batch != "" || o.Lane != "" }

// laneLanding is every reason the validating lane does not let story it land
// now on its state job res.Lane (ADR-0394 § Decision 2), none when it may:
// the story is not in the lane (inLane); the job is not its latest, was not
// run for its entry into the state it is in, or did not pass; the story's
// branch is not at the head the job rebased and verified; or the main branch
// moved since by paths the acceptance's gate does not pass over
// (LaneMainMoved). A job that cannot be read is a reason too. When it may, it
// sets res.Verified to the head the job verified.
func laneLanding(r execx.Runner, repo *workitem.Repo, it *workitem.Item, res *Acceptance) []string {
	job := res.Lane
	if !inLane(repo.Flow(), it) {
		return []string{fmt.Sprintf("%s is %s, which is not the validating lane, so it cannot land on state job %s: flai serve lands a story with --lane only from a state the acceptance leaves from, after the one it is approved in, whose runs start a state job on its entry (ADR-0394)", it.ID, it.Status, job)}
	}
	j, ok, err := closeout.ReadStateJob(repo.CacheDir(), it.ID)
	switch {
	case err != nil:
		return []string{fmt.Sprintf("cannot check that %s may land on state job %s: %v", it.ID, job, err)}
	case !ok:
		return []string{fmt.Sprintf("%s has had no state job, so state job %s did not verify it; flai serve lands it once the job of its entry into %s passes", it.ID, job, it.Status)}
	}
	if why := laneJobUnpassed(it, j, job); why != "" {
		return []string{why}
	}
	branch := storygit.Branch(it.ID)
	out, err := r.Run(repo.MainRoot, "git", "rev-parse", "--verify", "--quiet", branch+"^{commit}")
	head := strings.TrimSpace(out)
	switch {
	case j.Commit == "":
		return []string{fmt.Sprintf("state job %s kept no head of %s, so the commit it verified is not known; flai serve runs the job of its entry into %s again", job, branch, it.Status)}
	case err != nil || head == "":
		return []string{fmt.Sprintf("cannot read the head of %s to check that it is the head state job %s rebased and verified: %v; check that git can read the branch", branch, job, err)}
	case head != j.Commit:
		return []string{fmt.Sprintf("%s is at %s, not at %s, the head state job %s rebased and verified; the branch moved since, so %s lands once a job verifies its new head", branch, short(head), short(j.Commit), job, it.ID)}
	}
	if why := LaneMainMoved(r, repo, it, j); why != "" {
		return []string{why}
	}
	res.Verified = j.Commit
	return nil
}

// inLane reports whether story it is in the validating lane, read by its
// role (ADR-0394 choice 10): in a state the acceptance leaves from that is
// not the one it is approved in, and whose runs start a state job on its
// entry.
func inLane(w workflow.Workflow, it *workitem.Item) bool {
	return w.AwaitsAcceptance(it.Type, it.Status) && !w.AwaitsApproval(it.Type, it.Status) && w.StateRuns(it.Status) != nil
}

// Approving reports whether story it waits for its approval in the state
// before w's validating lane, Lane.Approve (ADR-0394 §3): there, an
// acceptance of it is its approval, which the lane lands, not a landing. It
// is false for an item that is not a story, in a workflow with no lane, and
// for a story in the lane or in any other state.
func Approving(w workflow.Workflow, it *workitem.Item) bool {
	if it.Type != workitem.Story {
		return false
	}
	lane, ok := w.Lane(it.Type)
	if !ok {
		return false
	}
	s, ok := w.State(it.Status)
	return ok && s.Name == lane.Approve
}

// approval reports whether the acceptance of it with opts is its approval,
// opts.Approval, of a story waiting in the state before w's validating lane,
// which the preview judges as an acceptance (ADR-0394 §3, §4).
func approval(w workflow.Workflow, it *workitem.Item, opts AcceptOptions) bool {
	return opts.Approval && Approving(w, it)
}

// approvalGate adds to res, the preview of the operator's approval of story
// it for the validating lane (ADR-0399), the lane, what refuses the approval
// as flai accept does, and what the lane waits for before it pulls the story:
// refused are a pull flai queue hold holds, pull-request acceptance, under
// which nothing is approved, and each reason the merge queue refuses the
// story for, but unticked criteria a workflow rule names already. A queue
// that cannot be read holds the approval, which would meet it unread.
func approvalGate(r execx.Runner, repo *workitem.Repo, it *workitem.Item, res *Acceptance) {
	lane, _ := repo.Flow().Lane(it.Type)
	res.Approves = lane.State
	q, err := mergequeue.Compute(r, repo)
	switch {
	case err != nil:
		res.Blockers = append(res.Blockers, fmt.Sprintf("cannot tell whether %s can be approved for the validating lane %s: %v", it.ID, lane.State, err))
		return
	case q.Off:
		res.Blockers = append(res.Blockers, fmt.Sprintf("%s cannot be approved for the validating lane %s: %s", it.ID, lane.State, q.OffReason))
		return
	case q.Held:
		res.Blockers = append(res.Blockers, mergequeue.LaneHeldText(it.ID, lane, q.HeldBy))
		res.addActions(mergequeue.LaneHeldActions(it.ID, lane)...)
	}
	named := slices.ContainsFunc(res.Blockers, func(b string) bool { return strings.Contains(b, "acceptance criteri") })
	refused, waits := q.ApprovalOf(it.ID)
	for _, reason := range refused {
		if reason.Kind == mergequeue.KindCriteriaUnticked && named {
			continue
		}
		res.Blockers = append(res.Blockers, reason.Text)
		res.addActions(reason.Actions...)
	}
	for _, reason := range waits {
		res.ApprovalWaits = append(res.ApprovalWaits, reason.Text)
	}
}

// laneJobUnpassed is why j, story it's latest state job, is not the state job
// named job, run for the story's entry into the state it is in, ended and
// passed; "" when it is.
func laneJobUnpassed(it *workitem.Item, j closeout.Job, job string) string {
	entry := it.EnteredAt().UTC()
	switch {
	case j.ID != job:
		return fmt.Sprintf("state job %s is not %s's latest: %s is, so %s lands on that one once it passes", job, it.ID, j.ID, it.ID)
	case j.State != it.Status || !j.Entry.Equal(entry):
		return fmt.Sprintf("state job %s ran for %s's entry into %s at %s, not for its entry into %s at %s, so it did not verify the story where it waits now; flai serve runs the job of this entry", job, it.ID, j.State, j.Entry.UTC().Format(time.RFC3339), it.Status, entry.Format(time.RFC3339))
	case j.Running():
		return fmt.Sprintf("state job %s of %s has not ended; flai serve lands the story once it passes", job, it.ID)
	case j.Verdict != closeout.VerdictPassed || j.Outcome != closeout.OutcomeStayedInState:
		ended := j.Verdict
		if j.StoppedAt != "" {
			ended += " at " + j.StoppedAt
		}
		if j.Outcome != "" {
			ended += ", " + j.Outcome
		}
		return fmt.Sprintf("state job %s of %s did not pass (%s), so nothing it verified lands", job, it.ID, ended)
	}
	return ""
}

// LaneMainMoved is why the main branch is neither where state job j verified
// story it nor moved since only by paths the acceptance's gate passes over,
// as LaneMainMove judges it; "" when it is either. flai serve reads it too,
// through LaneMainMove, to tell a landing main's move refuses, which
// restarts the story's job in the lane, from one refused for the story's
// own reason (ADR-0394 choices 6 and 7).
func LaneMainMoved(r execx.Runner, repo *workitem.Repo, it *workitem.Item, j closeout.Job) string {
	return LaneMainMove(r, repo, it, j).Why
}

// LaneMove is how the main branch moved since a validating lane's state job
// rebased a story over it, as LaneMainMove judges it.
type LaneMove struct {
	// Main is the main branch, From the commit the move was judged from, and
	// To the commit main is at; each "" when it was not read.
	Main, From, To string
	// Paths are the paths main brought in since From that overlap the
	// story's change set (verify.BehindMainResult.Overlap), in main's order.
	Paths []string
	// Why is why the move restarts the job, "" when it does not.
	Why string
}

// LaneMainMove judges the main branch's move since state job j rebased story
// it over it (ADR-0394 choice 6, ADR-0395): none when main is an ancestor of
// the head the job rebased the story to, or, while the job runs, of the
// commit its rebase ran over (j.Base); a move when what main brought in
// since j.Base, or since the merge base the story's last flai verify
// recorded when j has none, has paths that overlap the story's change set,
// or sends back a tier of the suites the job ran, or those the acceptance
// needs when it ran none, as verify.BehindMainSince, the gate
// verify_behind_main's own judgement, finds. Paths under flai's folders the
// branch does not change, and paths outside the change set, are passed over
// (ADR-0342 §4, ADR-0303). A main it cannot find, or a move it cannot judge,
// is a move, so the landing never goes on unread. The acceptance's lane
// landing and flai serve's state job and landing share it.
func LaneMainMove(r execx.Runner, repo *workitem.Repo, it *workitem.Item, j closeout.Job) LaneMove {
	main, err := storygit.MainBranch(r, repo.MainRoot)
	if err != nil {
		return LaneMove{Why: fmt.Sprintf("cannot find the main branch to check that it is where state job %s verified %s: %v; check out the main branch in the main checkout", j.ID, it.ID, err)}
	}
	m := LaneMove{Main: main}
	if out, err := r.Run(repo.MainRoot, "git", "rev-parse", "--verify", "--quiet", "refs/heads/"+main+"^{commit}"); err == nil {
		m.To = strings.TrimSpace(out)
	}
	at, verified := j.Commit, fmt.Sprintf("verified %s at %s over it", it.ID, short(j.Commit))
	if at == "" {
		at, verified = j.Base, fmt.Sprintf("rebased %s over it at %s", it.ID, short(j.Base))
	}
	if at != "" {
		if _, err := r.Run(repo.MainRoot, "git", "merge-base", "--is-ancestor", "refs/heads/"+main, at); err == nil {
			return m
		}
	}
	var need *workflow.Suites
	if runs := repo.Flow().StateRuns(j.State); runs != nil {
		need = runs.Suites
	}
	if need == nil {
		need = workitem.AcceptSuites(repo.Flow(), it.Type)
	}
	// with no suite to judge, the gate still reads the paths and their
	// overlap, sending back no tier
	judged := need
	if judged == nil {
		judged = &workflow.Suites{}
	}
	behind := verify.BehindMainSince(r, repo, it.ID, judged, j.Base)
	m.From, m.Paths = behind.From, behind.Overlap
	switch {
	case behind.Why != "":
		m.Why = fmt.Sprintf("%s moved since state job %s %s: %s; flai serve runs the job again at the new head of %s (ADR-0394 choice 6)", main, j.ID, verified, behind.Why, main)
	case need != nil && !behind.Reported:
		m.Why = fmt.Sprintf("%s moved since state job %s %s, and no passing flai verify of %s says what the job ran, so whether what %s brought in reaches it cannot be judged; flai serve runs the job again at the new head of %s (ADR-0394 choice 6)", main, j.ID, verified, it.ID, main, main)
	case len(behind.Overlap) > 0:
		m.Why = fmt.Sprintf("%s moved since state job %s %s, and %d of the %d paths %s brought in since %s overlap its change set: %s; flai serve runs the job again at the new head of %s (ADR-0394 choice 6)",
			main, j.ID, verified, len(behind.Overlap), behind.Brought, main, short(behind.From), workitem.Shorten(behind.Overlap, 3), main)
	}
	return m
}

// threadsToResolve sets on res the threads still open or answered on what
// accepting it archives, which the acceptance resolves (I-0073). A thread
// that cannot be read is a blocker: the acceptance would stop on it after
// archiving.
func threadsToResolve(repo *workitem.Repo, it *workitem.Item, res *Acceptance) {
	all, err := repo.List(true)
	if err != nil {
		res.Blockers = append(res.Blockers, fmt.Sprintf("cannot list the items to find the threads accepting %s resolves: %v", it.ID, err))
		return
	}
	open, err := threads.OnItems(repo, ThreadItemsIn(repo.Flow(), all, it, res.Epic))
	if err != nil {
		res.Blockers = append(res.Blockers, fmt.Sprintf("cannot read the threads on what accepting %s archives, which it resolves: %v; fix the thread file it names", it.ID, err))
		return
	}
	for _, th := range open {
		res.ResolvedThreads = append(res.ResolvedThreads, th.ID)
	}
}

// forgeGate sets on res the forge blockers of story id under pull-request
// acceptance (ADR-0169), each also in Blockers, the URL of its pull request
// when flai serve kept one, and the merge through the remote that takes the
// local merge's place (ADR-0170). The kept state is judged against the head
// of res.Branch, the story's branch when it exists; a state or a head that
// cannot be read is itself a blocker, so the gate never opens unread. A pull
// request flai serve read as merged on the forge already passes: its checks
// and reviews were met where it merged, and it is accepted with no second
// merge.
func forgeGate(r execx.Runner, repo *workitem.Repo, id string, res *Acceptance) {
	st, kept, err := forge.ReadStatus(repo.CacheDir(), id)
	res.Remote = &RemoteMerge{Method: forge.MergeMethod(repo.Manifest.Acceptance.MergeMethodOrDefault())}
	if err == nil && kept {
		res.Remote.PullRequest, res.Remote.Head = st.PullRequest, st.HeadSHA
		res.Remote.AlreadyMerged = st.State == forge.PullRequestMerged
	}
	switch {
	case err != nil:
		res.ForgeBlockers = []Blocker{{Code: BlockPullRequestMissing, Message: fmt.Sprintf("cannot read the pull request flai serve kept for %s: %v (ADR-0169)", id, err)}}
	case kept && st.State == forge.PullRequestMerged:
		res.ForgeBlockers = nil
	case kept && res.Branch != "":
		out, err := r.Run(repo.MainRoot, "git", "rev-parse", "--verify", "--quiet", res.Branch+"^{commit}")
		if err != nil {
			res.ForgeBlockers = []Blocker{{Code: BlockForgeStale, Message: fmt.Sprintf("cannot read the head of %s to check that flai serve read %s's pull request #%d there: %v; check that git can read the branch (ADR-0169)", res.Branch, id, st.PullRequest, err), URL: st.URL}}
		} else {
			res.ForgeBlockers = ForgeBlockers(id, st, kept, strings.TrimSpace(out))
		}
	default:
		res.ForgeBlockers = ForgeBlockers(id, st, kept, "")
	}
	if kept {
		res.PullRequest = st.URL
	}
	for _, b := range res.ForgeBlockers {
		res.Blockers = append(res.Blockers, b.Message)
	}
}

// ForgeBlockers are what in st, story id's pull request as flai serve kept
// it, stops its acceptance under pull-request acceptance (ADR-0169): kept
// says whether flai serve kept a status, and head is the story branch's head
// commit, in full, or "" when it is not known.
func ForgeBlockers(id string, st forge.Status, kept bool, head string) []Blocker {
	branch := storygit.Branch(id)
	if !kept {
		return []Blocker{{Code: BlockPullRequestMissing, Message: fmt.Sprintf("flai serve has kept no pull request for %s: under pull-request acceptance it pushes %s and opens the pull request while the story is in review, behind the forge host action, and reads its checks and reviews; accept once it has (ADR-0166, ADR-0169)", id, branch)}}
	}
	if head != "" && st.HeadSHA != head {
		return []Blocker{{Code: BlockForgeStale, Message: fmt.Sprintf("flai serve last read %s's pull request #%d at %s (at %s), but %s's head is %s: flai serve has not yet read the head, so its checks and reviews are not known; wait for its next look (ADR-0169)", id, st.PullRequest, shortSHA(st.HeadSHA), st.ReadAt, branch, shortSHA(head)), URL: st.URL}}
	}
	var out []Blocker
	at := shortSHA(st.HeadSHA)
	for _, c := range st.Checks {
		switch c.State {
		case forge.CheckFailed:
			found := ""
			if c.Summary != "" {
				found = ": " + c.Summary
			}
			out = append(out, Blocker{Code: BlockCheckFailing, Name: c.Name, URL: c.URL, Message: fmt.Sprintf("%s's pull request #%d has the required check %s failing at %s%s; fix it on %s, and flai serve reads it again once the branch is pushed (ADR-0169)", id, st.PullRequest, c.Name, at, found, branch)})
		case forge.CheckPending:
			out = append(out, Blocker{Code: BlockCheckPending, Name: c.Name, URL: c.URL, Message: fmt.Sprintf("%s's pull request #%d has the required check %s still pending at %s; accept once it passes (ADR-0169)", id, st.PullRequest, c.Name, at)})
		}
	}
	approvals := 0
	for _, d := range st.Decisions() {
		switch d.State {
		case forge.ReviewApproved:
			approvals++
		case forge.ReviewChangesRequested:
			out = append(out, Blocker{Code: BlockChangesRequested, Name: d.Author, URL: d.URL, Message: fmt.Sprintf("%s requested changes on %s's pull request #%d, and that review still stands; address it on the branch and have %s approve or dismiss it (ADR-0169)", d.Author, id, st.PullRequest, d.Author)})
		}
	}
	if approvals < st.RequiredApprovals {
		reviews := "approving reviews"
		if approvals == 1 {
			reviews = "approving review"
		}
		out = append(out, Blocker{Code: BlockApprovalsMissing, URL: st.URL, Message: fmt.Sprintf("%s's pull request #%d has %d %s of the %d its base branch requires; accept once enough reviewers approve (ADR-0169)", id, st.PullRequest, approvals, reviews, st.RequiredApprovals)})
	}
	return out
}

// shortSHA is a commit's name shortened to seven characters, as the forge
// shows a pull request's commits; short keeps twelve for a verified commit.
func shortSHA(sha string) string {
	if len(sha) > 7 {
		return sha[:7]
	}
	return sha
}

// ThreadItems is ThreadItemsIn under the baseline workflow flai carries.
func ThreadItems(items []*workitem.Item, it *workitem.Item, epic *workitem.Followed) []string {
	return ThreadItemsIn(workflow.Baseline(), items, it, epic)
}

// ThreadItemsIn are the items whose threads accepting it resolves under w:
// what ArchivedIn names, and each story's tasks. items include archived ones,
// so that an acceptance finishing its commit names what it archived before.
func ThreadItemsIn(w workflow.Workflow, items []*workitem.Item, it *workitem.Item, epic *workitem.Followed) []string {
	var ids []string
	for _, id := range ArchivedIn(w, items, it.ID, epic) {
		ids = append(ids, id)
		if workitem.TypeOfID(id) == workitem.Story {
			for _, c := range workitem.Children(items, id) {
				ids = append(ids, c.ID)
			}
		}
	}
	return ids
}

// mainStatus is the main checkout's uncommitted and untracked files, read
// with storygit.DirtyFiles the first time they are asked for and kept for the
// rest of the preview (S-0609).
type mainStatus struct {
	r     execx.Runner
	root  string
	read  bool
	dirty []string
	err   error
}

// files are the checkout's uncommitted and untracked files, each file of an
// untracked folder named, or why git could not read them.
func (m *mainStatus) files() ([]string, error) {
	if !m.read {
		m.dirty, m.err = storygit.DirtyFiles(m.r, m.root)
		m.read = true
	}
	return m.dirty, m.err
}

// has reports whether the file at path, absolute or relative to the
// checkout, has changes the checkout has not committed, staged or not;
// false when git cannot say.
func (m *mainStatus) has(path string) bool {
	if filepath.IsAbs(path) {
		rel, ok := relativeTo(m.root, path)
		if !ok {
			return false
		}
		path = rel
	}
	files, err := m.files()
	return err == nil && slices.Contains(files, filepath.ToSlash(path))
}

// relativeTo is path, absolute, relative to root, with the symbolic links of
// both resolved when it does not lie below root as written, as git resolves
// them; false when it lies outside root.
func relativeTo(root, path string) (string, bool) {
	below := func(root, path string) (string, bool) {
		rel, err := filepath.Rel(root, path)
		return rel, err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
	}
	if rel, ok := below(root, path); ok {
		return rel, true
	}
	rr, err1 := filepath.EvalSymlinks(root)
	rp, err2 := filepath.EvalSymlinks(path)
	if err1 != nil || err2 != nil {
		return "", false
	}
	return below(rr, rp)
}

// archivedEpic is the walk the epic of story took with it to done, when the
// epic's archived file is not committed either: the acceptance whose commit
// is missing archived it with the story. Nil otherwise.
func archivedEpic(repo *workitem.Repo, story *workitem.Item, dirty *mainStatus) *workitem.Followed {
	if story.Type != workitem.Story || story.Parent == "" {
		return nil
	}
	epic, err := repo.Get(story.Parent)
	wf := repo.Flow()
	if err != nil || epic.Type != workitem.Epic || !workitem.IsKind(wf, epic.Status, workflow.KindAccepted) || !epic.Archived || !dirty.has(epic.Path) {
		return nil
	}
	return &workitem.Followed{ID: epic.ID, Type: epic.Type, Title: epic.Title, From: walkedFrom(wf, epic.Transitions), To: epic.Status, Story: story.ID}
}

// walkedFrom is the state an item was in before its last walk: the
// transitions made at the time of the last one are one walk, as a follow
// makes them; w's initial state, where items are created, when there is
// nothing before them.
func walkedFrom(w workflow.Workflow, ts []workitem.Transition) string {
	i := len(ts) - 1
	for i >= 0 && ts[i].At == ts[len(ts)-1].At {
		i--
	}
	if i < 0 {
		initial, _ := w.Initial()
		return initial.Name
	}
	return ts[i].To
}

// ConflictMarkers is why story id's branch cannot be accepted for the merge
// conflict markers it carries, naming each path and line of the files it
// adds or changes against the main branch, or "" when it carries none. The
// acceptance refuses by it and its preview reports by it, so the two cannot
// disagree (S-0253, S-0276, I-0066). It says to send the story back to
// in-progress for its agent to resolve them, not to resolve them by hand
// (ADR-0248).
func ConflictMarkers(r execx.Runner, repo *workitem.Repo, id string) (string, error) {
	branch := storygit.Branch(id)
	base, err := storygit.MainBranch(r, repo.MainRoot)
	if err != nil {
		return "", err
	}
	found, err := conflictmark.Branch(r, repo.MainRoot, base, branch)
	if err != nil || len(found) == 0 {
		return "", err
	}
	wt := repo.WorktreePath(id)
	where := "in " + rel(repo.MainRoot, wt)
	if _, err := os.Stat(wt); err != nil {
		where = fmt.Sprintf("on %s, whose worktree flai stream open %s opens", branch, id)
	}
	return fmt.Sprintf("%s carries merge conflict markers at %s; send %s back to in-progress so that its agent resolves each conflict %s, keeping what both sides meant, removes the markers, commits, and moves it to review again (ADR-0248)", branch, workitem.Shorten(found, 20), id, where), nil
}

// operators are who accept a story whose branch changes a path Claude Code
// protects (ADR-0106) or the workflow file (ADR-0301 §7): its owner and the project's owner, those named, each
// once, as ADR-0097 names who answers a permission thread. None means anyone
// but the orchestrator.
func operators(repo *workitem.Repo, it *workitem.Item) []string {
	var who []string
	for _, name := range []string{it.Owner, repo.Manifest.Owner} {
		if name != "" && !slices.Contains(who, name) {
			who = append(who, name)
		}
	}
	return who
}

// isOperator says whether by is the operator of it: never the orchestrator.
func isOperator(repo *workitem.Repo, it *workitem.Item, by string) bool {
	who := operators(repo, it)
	return !workitem.IsOrchestrator(by) && (len(who) == 0 || slices.Contains(who, by))
}

// operatorsOf names the operator of it for a sentence: the names, or who
// may accept when it and the project name no owner.
func operatorsOf(repo *workitem.Repo, it *workitem.Item) string {
	if who := operators(repo, it); len(who) > 0 {
		return strings.Join(who, " or ")
	}
	return fmt.Sprintf("anyone but the orchestrator, as neither %s nor the project names an owner", it.ID)
}

// operatorOnly sets res.OperatorOnly when the story's branch changes a path
// Claude Code protects, res.Protected (ADR-0106), or the workflow file,
// res.WorkflowFile (ADR-0301 §7), and adds to res.Blockers, for each, the
// refusal of by when they are not its operator; the orchestrator's
// acceptance has its own blockers for both instead.
func operatorOnly(repo *workitem.Repo, it *workitem.Item, by string, opts AcceptOptions, res *Acceptance) {
	if len(res.Protected) == 0 && res.WorkflowFile == "" {
		return
	}
	who := operatorsOf(repo, it)
	why := "its branch changes paths Claude Code protects"
	switch {
	case res.WorkflowFile != "" && len(res.Protected) > 0:
		why = fmt.Sprintf("its branch changes the workflow file %s (ADR-0301 §7) and paths Claude Code protects", res.WorkflowFile)
	case res.WorkflowFile != "":
		why = fmt.Sprintf("its branch changes the workflow file %s (ADR-0301 §7)", res.WorkflowFile)
	}
	res.OperatorOnly = fmt.Sprintf("only the operator (%s) accepts %s: %s", who, it.ID, why)
	if opts.Orchestrator || isOperator(repo, it, by) {
		return
	}
	if len(res.Protected) > 0 {
		res.Blockers = append(res.Blockers, fmt.Sprintf("only the operator (%s) accepts %s, not %s: its branch changes paths Claude Code protects, %s; the operator reads them in the diff and accepts it (ADR-0106)", who, it.ID, by, strings.Join(res.Protected, ", ")))
	}
	if res.WorkflowFile != "" {
		res.Blockers = append(res.Blockers, fmt.Sprintf("only the operator (%s) accepts %s, not %s: its branch changes the workflow file %s, which is code the operator runs; the operator reads it in the diff and accepts it, never the orchestrator or the merge queue (ADR-0301 §7)", who, it.ID, by, res.WorkflowFile))
	}
}

// ChangesWorkflowFile reports whether story id's branch changes the
// project's workflow file, which only the operator accepts and the merge
// queue never lands (ADR-0301 §7). A branch whose diff cannot be read
// reports false: the acceptance's own read of it blocks then.
func ChangesWorkflowFile(r execx.Runner, repo *workitem.Repo, id string) bool {
	diff, err := storygit.StoryDiff(r, repo, id)
	if err != nil {
		return false
	}
	return slices.Contains(changedPaths(diff), workflow.Rel(repo.Manifest.Layout["design"]))
}

// changedPaths are the paths a branch's diff changes, a renamed file's old
// path beside its new one.
func changedPaths(diff *storygit.Diff) []string {
	var changed []string
	for _, f := range diff.Files {
		changed = append(changed, f.Path)
		if f.OldPath != "" {
			changed = append(changed, f.OldPath)
		}
	}
	return changed
}

// epicAccepted works out what the story's epic would do were the story,
// walked to done as probe from from, accepted, sets it on res, and returns
// what would stop it: the epic's walk, or the archive of the epic with
// everything of it still on the board.
func epicAccepted(repo *workitem.Repo, res *Acceptance, probe *workitem.Item, from, by string, now time.Time) []string {
	all, followed, err := EpicWalk(repo, probe, from, by, now, true)
	if err != nil {
		return []string{err.Error()}
	}
	res.Epic = followed
	wf := repo.Flow()
	if !ArchivesEpic(wf, followed) {
		return nil
	}
	var open []*workitem.Item
	for _, x := range all {
		if !x.Archived {
			open = append(open, x)
		}
	}
	if _, err := repo.PlanArchive(open, ArchivedIn(wf, open, probe.ID, followed)); err != nil {
		return []string{fmt.Sprintf("%s would follow %s to %s but cannot be archived with it: %v", followed.ID, probe.ID, followed.To, err)}
	}
	return nil
}

// EpicWalk is what the epic of probe, a story moved from from, would do with
// it, worked out on copies so that nothing real changes (S-0200). It returns
// the items, archived ones included, with probe and the epic's copy in them.
func EpicWalk(repo *workitem.Repo, probe *workitem.Item, from, by string, now time.Time, accept bool) ([]*workitem.Item, *workitem.Followed, error) {
	all, err := repo.List(true)
	if err != nil {
		return nil, nil, err
	}
	for i, x := range all {
		switch {
		case x.ID == probe.ID:
			all[i] = probe
		case x.ID == probe.Parent && x.Type == workitem.Epic:
			epic := *x
			epic.Transitions = append([]workitem.Transition(nil), x.Transitions...)
			all[i] = &epic
		}
	}
	_, followed, err := repo.Follow(all, probe, from, by, now, accept)
	return all, followed, err
}

// ArchivedWith is ArchivedIn on the baseline workflow.
func ArchivedWith(items []*workitem.Item, story string, epic *workitem.Followed) []string {
	return ArchivedIn(workflow.Baseline(), items, story, epic)
}

// ArchivesEpic reports whether the walk epic took with a story's acceptance
// reached a state of w's accepted kind, which archives the epic with it.
func ArchivesEpic(w workflow.Workflow, epic *workitem.Followed) bool {
	return epic != nil && workitem.IsKind(w, epic.To, workflow.KindAccepted)
}

// ArchivedIn is what accepting story archives in w: the story, and when its
// epic followed it to done, w's accepted kind, the epic's other stories still
// on the board (cancelled ones) and then the epic, so that nothing of it is
// left there.
func ArchivedIn(w workflow.Workflow, items []*workitem.Item, story string, epic *workitem.Followed) []string {
	ids := []string{story}
	if !ArchivesEpic(w, epic) {
		return ids
	}
	for _, c := range workitem.Children(items, epic.ID) {
		if c.ID != story && !c.Archived {
			ids = append(ids, c.ID)
		}
	}
	return append(ids, epic.ID)
}

// resultsBlocker is why an experiment story cannot be accepted for want of
// its results document, or "" when it has one: on its branch, which is what
// acceptance merges, or in the main checkout when there is no branch.
func resultsBlocker(r execx.Runner, repo *workitem.Repo, it *workitem.Item, useGit bool) string {
	dir := experiment.Dir(repo.Manifest)
	if branch := storygit.Branch(it.ID); useGit && storygit.BranchExists(r, repo.MainRoot, branch) {
		out, err := r.Run(repo.MainRoot, "git", "ls-tree", "--name-only", branch, dir+"/")
		if err != nil {
			return fmt.Sprintf("cannot list %s on %s: %v", dir, branch, err)
		}
		var names []string
		for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
			names = append(names, path.Base(l))
		}
		if _, ok := experiment.Find(names, it.ID); !ok {
			return experiment.Missing(repo.Manifest, it, "its branch "+branch)
		}
		return ""
	}
	entries, _ := os.ReadDir(filepath.Join(repo.MainRoot, filepath.FromSlash(dir)))
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if _, ok := experiment.Find(names, it.ID); !ok {
		return experiment.Missing(repo.Manifest, it, "main")
	}
	return ""
}

// StepsToDone is a story's StepsToAccept on the baseline workflow.
func StepsToDone(status string) []string {
	return StepsToAccept(workflow.Baseline(), workitem.Story, status)
}

// StepsToAccept is the walk of an item of type typ in w from status to the
// state its acceptance reaches, one transition at a time: the fewest moves
// along w's transitions that go forward, none cancelling, sending back,
// reopening, or made only as a parent's cancellation. A status with no such
// walk, or the target itself, is that state alone, which the move refuses
// in its own words.
func StepsToAccept(w workflow.Workflow, typ, status string) []string {
	target := workitem.AcceptTarget(w, typ)
	start := status
	if s, ok := w.State(status); ok {
		start = s.Name
	}
	prev := map[string]string{start: ""}
	for queue := []string{start}; len(queue) > 0 && queue[0] != target; queue = queue[1:] {
		for _, t := range w.From(typ, queue[0]) {
			if _, seen := prev[t.To]; seen || !forward(t) {
				continue
			}
			prev[t.To] = queue[0]
			queue = append(queue, t.To)
		}
	}
	if _, ok := prev[target]; !ok || start == target {
		return []string{target}
	}
	var path []string
	for st := target; st != start; st = prev[st] {
		path = append(path, st)
	}
	slices.Reverse(path)
	return path
}

// forward reports whether t is a move along the board toward acceptance:
// it cancels, sends back, and reopens nothing, and not only a parent's
// cancellation makes it.
func forward(t workflow.Transition) bool {
	for _, e := range []string{workflow.EffectCancel, workflow.EffectSendBack, workflow.EffectReopen} {
		if t.HasEffect(e) {
			return false
		}
	}
	return !slices.Equal(t.By, []string{workflow.ByCascade})
}

// The rules of ADR-0301 §4 whose refusal the acceptance preview reports by
// name, in the words flai move gives them today.
const (
	ruleChildrenClosed = "children-closed"
	ruleCriteriaTicked = "criteria-ticked"
)

// acceptRuleBlocker is what the first rule that refuses of the transition
// with the accept effect moving probe to st in w says, the rule's word
// without its "rule: " prefix, as a blocker; "" when the move is no
// acceptance, or no rule it lists refuses: children-closed for a child not
// in an accepted or cancelled state of items, criteria-ticked for a story's
// acceptance criterion neither ticked nor waived (ADR-0406). A rule a
// transition lists as a warning does not block.
func acceptRuleBlocker(w workflow.Workflow, probe *workitem.Item, st string, items []*workitem.Item) string {
	t, ok := w.Find(probe.Type, probe.Status, st)
	if !ok || !t.HasEffect(workflow.EffectAccept) {
		return ""
	}
	for _, r := range t.Rules {
		if r.Severity == workflow.SeverityWarn {
			continue
		}
		switch r.Rule {
		case ruleChildrenClosed:
			for _, c := range workitem.Children(items, probe.ID) {
				if !workitem.IsKind(w, c.Status, workflow.KindAccepted) && !workitem.IsKind(w, c.Status, workflow.KindCancelled) {
					return fmt.Sprintf("%s cannot be %s while %s is %s", probe.ID, t.To, c.ID, c.Status)
				}
			}
		case ruleCriteriaTicked:
			if probe.Type == workitem.Story && len(workitem.Unsatisfied(probe.Body, probe.Waivers)) > 0 {
				return probe.ID + " has unchecked acceptance criteria"
			}
		}
	}
	return ""
}
