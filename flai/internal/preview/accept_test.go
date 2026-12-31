package preview

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/forge"
	"github.com/bytepunx/system-flow/flai/internal/itemedit"
	"github.com/bytepunx/system-flow/flai/internal/kluster"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// headAt is a runner that answers every command with head, as git rev-parse
// answers a branch's head.
type headAt string

func (h headAt) Run(string, string, ...string) (string, error) { return string(h), nil }

func (h headAt) RunInput(string, string, string, ...string) (string, error) { return string(h), nil }

func (headAt) LookPath(name string) (string, error) { return name, nil }

// ADR-0170: a pull request flai serve read as merged on the forge already
// opens the gate, whatever its checks, reviews, and head then, and the
// preview says it is merged, with the number, the head, and the method; one
// still open is merged at the head the gate passed at.
func TestAKeptPullRequestMergedAlreadyHasNoForgeBlockers(t *testing.T) {
	at := time.Date(2026, 10, 18, 3, 0, 0, 0, time.UTC)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo, s := forgeRepo(t, "pull-request", at)
	repo.Manifest.Acceptance.MergeMethod = "squash"
	st := forgeStatus([]forge.CheckStatus{check("lint", forge.CheckFailed, "2 errors")}, nil, 2)
	st.State = forge.PullRequestMerged
	if err := forge.WriteStatus(repo.CacheDir(), st); err != nil {
		t.Fatal(err)
	}

	res, err := AcceptWith(noGit{}, repo, s, "alex", at, log, AcceptOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.ForgeBlockers) != 0 || len(res.Blockers) != 0 {
		t.Errorf("a pull request merged already has no forge blocker: %+v %v", res.ForgeBlockers, res.Blockers)
	}
	want := RemoteMerge{PullRequest: 7, Head: forgeHead, Method: forge.MergeSquash, AlreadyMerged: true}
	if res.Remote == nil || *res.Remote != want || res.PullRequest != forgePR {
		t.Errorf("remote = %+v, pull request %q; want %+v and %q", res.Remote, res.PullRequest, want, forgePR)
	}

	// the story's branch has moved since: merged is merged
	moved := &Acceptance{ID: s.ID, Branch: "story/" + s.ID}
	forgeGate(headAt(forgeOther), repo, s.ID, moved)
	if len(moved.ForgeBlockers) != 0 || len(moved.Blockers) != 0 {
		t.Errorf("a merged pull request is not stale for a branch that moved: %+v", moved.ForgeBlockers)
	}

	// open and passing: merged at the head the gate passed at, by the method
	st.State, st.Checks, st.RequiredApprovals = forge.PullRequestOpen, nil, 0
	if err := forge.WriteStatus(repo.CacheDir(), st); err != nil {
		t.Fatal(err)
	}
	open := &Acceptance{ID: s.ID, Branch: "story/" + s.ID}
	forgeGate(headAt(forgeHead), repo, s.ID, open)
	want.AlreadyMerged = false
	if len(open.ForgeBlockers) != 0 || open.Remote == nil || *open.Remote != want {
		t.Errorf("an open pull request that passes: blockers %+v, remote %+v, want %+v", open.ForgeBlockers, open.Remote, want)
	}

	// no state kept: the method only, and the pull request missing
	none, s2 := forgeRepo(t, "pull-request", at)
	res, err = AcceptWith(noGit{}, none, s2, "alex", at, log, AcceptOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Remote == nil || *res.Remote != (RemoteMerge{Method: forge.MergeMerge}) || len(res.ForgeBlockers) != 1 {
		t.Errorf("no kept state: remote %+v, blockers %+v", res.Remote, res.ForgeBlockers)
	}

	// local acceptance merges nothing through the remote
	local, s3 := forgeRepo(t, "local", at)
	if res, err = AcceptWith(noGit{}, local, s3, "alex", at, log, AcceptOptions{}); err != nil || res.Remote != nil {
		t.Errorf("a local project's preview has no merge through the remote: %+v %v", res.Remote, err)
	}
}

// gitAnswers is a runner that answers each git command it holds, by its
// arguments joined with spaces, and fails every other; it finds no git, so a
// preview through it runs as in a project that is not a repository.
type gitAnswers map[string]string

func (g gitAnswers) Run(_, _ string, args ...string) (string, error) {
	if out, ok := g[strings.Join(args, " ")]; ok {
		return out, nil
	}
	return "", errors.New("no answer")
}

func (g gitAnswers) RunInput(string, string, string, ...string) (string, error) {
	return "", errors.New("no answer")
}

func (gitAnswers) LookPath(string) (string, error) { return "", errors.New("no git") }

// S-0400 criterion 2, ADR-0176: with a batch, the preview blocks the
// acceptance on each reason the merge queue does not let the story land,
// for the orchestrator as an unverified commit in place of --verified's
// check, and once the story may land takes its rebased head in the batch as
// the commit verified.
func TestALandingTakesTheBatchsVerification(t *testing.T) {
	at := time.Date(2026, 10, 19, 3, 0, 0, 0, time.UTC)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo, s := forgeRepo(t, "local", at)
	const batch = "20261019-020000"
	git := gitAnswers{
		"rev-parse --verify --quiet story/" + s.ID + "^{commit}": "aaa111",
		"rev-parse --abbrev-ref HEAD":                            "main",
		"rev-parse --verify --quiet refs/heads/main^{commit}":    "ccc333",
	}
	unverified := func(res *Acceptance) []string {
		var out []string
		for _, b := range res.OrchestratorBlockers {
			if b.Code == BlockUnverified {
				out = append(out, b.Message)
			}
		}
		return out
	}

	// no batch in the queue: its reason blocks, and nothing is verified
	none := "the merge queue holds no batch, so " + s.ID + " cannot land as part of merge queue batch " + batch
	res, err := AcceptWith(git, repo, s, "alex", at, log, AcceptOptions{Batch: batch})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Blockers) != 1 || !strings.HasPrefix(res.Blockers[0], none) || res.Verified != "" || res.Batch != batch {
		t.Errorf("a batch the queue does not hold blocks: %q, verified %q, batch %q", res.Blockers, res.Verified, res.Batch)
	}
	res, err = AcceptWith(git, repo, s, "orchestrator", at, log, AcceptOptions{Orchestrator: true, Batch: batch})
	if err != nil {
		t.Fatal(err)
	}
	if got := unverified(res); len(got) != 1 || !strings.HasPrefix(got[0], none) || !slices.Contains(res.Blockers, got[0]) {
		t.Errorf("the orchestrator's landing is unverified by the queue's reason alone, not --verified's: %q", got)
	}

	// the batch passed and lands the story next, at the heads it verified
	if _, err := mergequeue.Update(repo.CacheDir(), func(st *mergequeue.State) error {
		st.Batch = &mergequeue.Batch{
			ID: batch, Base: "ccc333", Stories: []string{s.ID},
			Result:  &mergequeue.Result{Passed: true, FinishedAt: at},
			Heads:   []mergequeue.Head{{Story: s.ID, Verified: "aaa111", Rebased: "bbb222"}},
			Landing: &mergequeue.Landing{Stories: []string{s.ID}, Landed: []string{}, Head: "ccc333"},
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	res, err = AcceptWith(git, repo, s, "alex", at, log, AcceptOptions{Batch: batch})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Blockers) != 0 || res.Verified != "bbb222" || res.Batch != batch {
		t.Errorf("a story the batch lands next is verified at its rebased head: %q, verified %q", res.Blockers, res.Verified)
	}
	res, err = AcceptWith(git, repo, s, "orchestrator", at, log, AcceptOptions{Orchestrator: true, Batch: batch})
	if err != nil {
		t.Fatal(err)
	}
	if got := unverified(res); len(got) != 0 || res.Verified != "bbb222" {
		t.Errorf("the orchestrator's landing takes the batch's verification: %q, verified %q", got, res.Verified)
	}
}

// markedBranch is gitAnswers whose git cat-file --batch answers one blob,
// text, as the blob of the one file the branch changes.
type markedBranch struct {
	gitAnswers
	text string
}

func (m markedBranch) RunInput(_, _, _ string, args ...string) (string, error) {
	if strings.Join(args, " ") != "cat-file --batch" {
		return "", errors.New("no answer")
	}
	return "abc123 blob " + strconv.Itoa(len(m.text)) + "\n" + m.text + "\n", nil
}

// ADR-0248: the conflict-markers blocker names each marker's path and line
// and says to send the story back to in-progress for its agent to resolve
// them, in its worktree when it has one and on its branch otherwise; it
// never asks the operator to resolve them and accept again.
func TestConflictMarkersSaysToSendTheStoryBack(t *testing.T) {
	at := time.Date(2026, 11, 2, 3, 0, 0, 0, time.UTC)
	repo, s := forgeRepo(t, "local", at)
	branch := "story/" + s.ID
	git := markedBranch{gitAnswers{
		"rev-parse --abbrev-ref HEAD": "main",
		"diff --raw -z --no-abbrev --no-renames --diff-filter=AM main..." + branch: ":100644 100644 " + strings.Repeat("0", 40) + " abc123 M\x00design/x.md\x00",
	}, "# X\n<<<<<<< HEAD\nours\n=======\ntheirs\n>>>>>>> theirs\n"}
	// the divider is not a marker
	markers := branch + " carries merge conflict markers at design/x.md:2, design/x.md:6; send " + s.ID + " back to in-progress so that its agent resolves each conflict "
	rest := ", keeping what both sides meant, removes the markers, commits, and moves it to review again (ADR-0248)"

	got, err := ConflictMarkers(git, repo, s.ID)
	if err != nil {
		t.Fatal(err)
	}
	if want := markers + "on " + branch + ", whose worktree flai stream open " + s.ID + " opens" + rest; got != want {
		t.Errorf("without a worktree:\n got %q\nwant %q", got, want)
	}
	if err := os.MkdirAll(repo.WorktreePath(s.ID), 0o755); err != nil {
		t.Fatal(err)
	}
	if got, err = ConflictMarkers(git, repo, s.ID); err != nil {
		t.Fatal(err)
	}
	if want := markers + "in .flai-cache/worktrees/" + s.ID + rest; got != want {
		t.Errorf("with a worktree:\n got %q\nwant %q", got, want)
	}
	if strings.Contains(got, "accept again") {
		t.Errorf("the blocker asks the operator to resolve the markers: %q", got)
	}
}

// withGit is gitAnswers on a host with git: the project is a repository, and
// every command it holds no answer for fails.
type withGit struct{ gitAnswers }

func (withGit) LookPath(name string) (string, error) { return name, nil }

// saveQueuedReport stores story id's last flai verify report at commit,
// passed, with the tier integration in the state given.
func saveQueuedReport(t *testing.T, repo *workitem.Repo, id, commit string, integration verify.State) {
	t.Helper()
	rep := verify.Report{Story: id, Commit: commit, Passed: true, Steps: []verify.Step{
		{Name: "test", Tier: true, State: verify.Passed},
		{Name: "integration", Tier: true, State: integration},
	}}
	if err := verify.SaveReport(repo, rep); err != nil {
		t.Fatal(err)
	}
}

// hasActions reports whether got holds each of want, with its method,
// params, label, follow, and question.
func hasActions(got []actions.Action, want ...actions.Action) bool {
	for _, w := range want {
		if !slices.ContainsFunc(got, func(a actions.Action) bool { return reflect.DeepEqual(a, w) }) {
			return false
		}
	}
	return true
}

// B88: a blocker that sends the operator to a shell or to git's identity
// carries the acceptance through the host as its action (ADR-0402): git with
// no committer identity, and a repository git cannot be run in; their words
// are as they were.
func TestABlockerThatAsksForAShellCarriesTheAcceptanceThroughTheHost(t *testing.T) {
	at := time.Date(2026, 10, 30, 3, 0, 0, 0, time.UTC)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo, s := forgeRepo(t, "local", at)
	git := withGit{gitAnswers{
		"rev-parse --is-inside-work-tree":                        "true",
		"rev-parse --verify --quiet refs/heads/story/" + s.ID:    forgeHead,
		"rev-parse --verify --quiet story/" + s.ID + "^{commit}": forgeHead,
	}}
	res, err := AcceptWith(git, repo, s, "alex", at, log, AcceptOptions{})
	if err != nil {
		t.Fatal(err)
	}
	const identity = "git has no committer identity here; set user.name and user.email (git config), or restart the dashboard with flai dashboard so it passes yours into the container"
	if !slices.Contains(res.Blockers, identity) || !hasActions(res.Actions, actions.Accept(s.ID)) {
		t.Errorf("no committer identity: blockers %q, actions %+v; want the blocker and accept.run of %s", res.Blockers, res.Actions, s.ID)
	}
	if n := len(slices.DeleteFunc(slices.Clone(res.Actions), func(a actions.Action) bool { return a.Method != "accept.run" })); n != 1 {
		t.Errorf("accept.run appears %d times in %+v, want once", n, res.Actions)
	}

	if err := os.Mkdir(filepath.Join(repo.MainRoot, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	res, err = AcceptWith(gitAnswers{}, repo, s, "alex", at, log, AcceptOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(res.Blockers, "this is a git repository but git cannot be run here; accept from a shell with flai accept "+s.ID) || !hasActions(res.Actions, actions.Accept(s.ID)) {
		t.Errorf("git cannot be run: blockers %q, actions %+v; want the blocker and accept.run of %s", res.Blockers, res.Actions, s.ID)
	}
	raw, err := json.Marshal(res)
	if err != nil || !strings.Contains(string(raw), `"method":"accept.run"`) {
		t.Errorf("the preview's JSON names no accept.run: %s %v", raw, err)
	}
}

// ADR-0221: while the merge queue batches, the preview of a hand acceptance,
// as flai accept --dry-run prints it, lists the blocker queue_tiers for a
// story whose last flai verify left integration to the queue at its branch's
// head, and the tiers; under --without-queue-tiers the tiers but no blocker.
// The orchestrator's acceptance and the queue's landing are not gated, nor
// any acceptance while the queue does not batch.
func TestAHandAcceptanceWhileTheQueueBatchesListsTheQueueTiersBlocker(t *testing.T) {
	at := time.Date(2026, 10, 30, 3, 0, 0, 0, time.UTC)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo, s := forgeRepo(t, "local", at)
	git := withGit{gitAnswers{
		"rev-parse --is-inside-work-tree":                        "true",
		"rev-parse --verify --quiet refs/heads/story/" + s.ID:    forgeHead,
		"rev-parse --verify --quiet story/" + s.ID + "^{commit}": forgeHead,
	}}
	saveQueuedReport(t, repo, s.ID, forgeHead, verify.Queued)

	res, err := AcceptWith(git, repo, s, "alex", at, log, AcceptOptions{QueueBatches: true})
	if err != nil {
		t.Fatal(err)
	}
	want := s.ID + "'s tiers marked queue have not run at its head: its last flai verify did not run tier integration, marked queue; while the merge queue batches, a hand acceptance waits for them: run flai verify " + s.ID + " --all"
	if b := res.QueueTiersBlocker; b == nil || b.Code != BlockQueueTiers || !strings.HasPrefix(b.Message, want) || !slices.Contains(res.Blockers, b.Message) ||
		!slices.Equal(res.QueueTiers, []string{"integration"}) || res.QueueTiersWhy == "" {
		t.Errorf("the hand acceptance must list queue_tiers naming integration: %+v %q %q", res.QueueTiersBlocker, res.QueueTiers, res.Blockers)
	}
	// B90: the close-out and the enqueue it names are its actions; the
	// acceptance --without-queue-tiers stays in a shell (ADR-0402, ADR-0221)
	if !hasActions(res.Actions, actions.CloseOut(s.ID), actions.Enqueue(s.ID)) {
		t.Errorf("queue_tiers carries actions %+v, want verify.run and queue.add of %s", res.Actions, s.ID)
	}
	if !reflect.DeepEqual(QueueTiersActions(s.ID), []actions.Action{actions.CloseOut(s.ID), actions.Enqueue(s.ID)}) {
		t.Errorf("QueueTiersActions %+v, want verify.run and queue.add", QueueTiersActions(s.ID))
	}

	res, err = AcceptWith(git, repo, s, "alex", at, log, AcceptOptions{QueueBatches: true, WithoutQueueTiers: true})
	if err != nil {
		t.Fatal(err)
	}
	if hasActions(res.Actions, actions.Enqueue(s.ID)) {
		t.Errorf("--without-queue-tiers carries the enqueue: %+v", res.Actions)
	}
	if res.QueueTiersBlocker != nil || !slices.Equal(res.QueueTiers, []string{"integration"}) || slices.ContainsFunc(res.Blockers, func(b string) bool { return strings.HasPrefix(b, want) }) {
		t.Errorf("--without-queue-tiers names the tiers and lists no blocker: %+v %q %q", res.QueueTiersBlocker, res.QueueTiers, res.Blockers)
	}

	for name, opts := range map[string]AcceptOptions{
		"the orchestrator's acceptance": {QueueBatches: true, Orchestrator: true},
		"the queue's landing":           {QueueBatches: true, Batch: "20261030-020000"},
		"the queue not batching":        {},
	} {
		res, err := AcceptWith(git, repo, s, "alex", at, log, opts)
		if err != nil {
			t.Fatal(err)
		}
		if res.QueueTiersBlocker != nil || res.QueueTiers != nil || res.QueueTiersWhy != "" {
			t.Errorf("%s is not gated on the queue tiers: %+v %q %q", name, res.QueueTiersBlocker, res.QueueTiers, res.QueueTiersWhy)
		}
	}

	saveQueuedReport(t, repo, s.ID, forgeHead, verify.Passed)
	if res, err = AcceptWith(git, repo, s, "alex", at, log, AcceptOptions{QueueBatches: true}); err != nil || res.QueueTiersBlocker != nil || res.QueueTiersWhy != "" {
		t.Errorf("with integration passed at the head nothing is gated: %+v %q %v", res.QueueTiersBlocker, res.QueueTiersWhy, err)
	}
}

// writeRunningJob writes story id's close-out job j, running, under repo's
// cache dir, with a log that says its flai verify began.
func writeRunningJob(t *testing.T, repo *workitem.Repo, j closeout.Job) {
	t.Helper()
	dir := closeout.Dir(repo.CacheDir())
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := closeout.WriteJob(dir, j); err != nil {
		t.Fatal(err)
	}
	log := "close-out: flai verify " + j.Story + " --message \"sync\"\n"
	if err := os.WriteFile(closeout.LogPath(repo.CacheDir(), j.Story), []byte(log), 0o644); err != nil {
		t.Fatal(err)
	}
}

// I-0384: after a sync moved a story's head, the preview of its acceptance
// names the close-out job that runs at the new head, its step, and that the
// preview is as of the last finished report, whatever the blockers are, and
// the queue_tiers blocker, which stays, names the job. With no job running,
// or one running at the report's commit, there is no verify_running.
func TestAPreviewAfterASyncNamesTheCloseOutRunningAtTheNewHead(t *testing.T) {
	at := time.Date(2026, 11, 15, 3, 0, 0, 0, time.UTC)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo, s := forgeRepo(t, "local", at)
	git := withGit{gitAnswers{
		"rev-parse --is-inside-work-tree":                        "true",
		"rev-parse --verify --quiet refs/heads/story/" + s.ID:    forgeHead,
		"rev-parse --verify --quiet story/" + s.ID + "^{commit}": forgeHead,
	}}
	// the report is from before the sync, at the old head
	saveQueuedReport(t, repo, s.ID, forgeOther, verify.Passed)

	res, err := AcceptWith(git, repo, s, "alex", at, log, AcceptOptions{QueueBatches: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.VerifyRunning != nil || res.VerifyRunningWhy != "" {
		t.Errorf("with no job running there is no verify_running: %+v %q", res.VerifyRunning, res.VerifyRunningWhy)
	}

	started := at.Add(-2 * time.Minute)
	writeRunningJob(t, repo, closeout.Job{ID: "job-7", Story: s.ID, By: "agent-" + s.ID, Started: started, Head: forgeHead})
	res, err = AcceptWith(git, repo, s, "alex", at, log, AcceptOptions{QueueBatches: true})
	if err != nil {
		t.Fatal(err)
	}
	want := closeout.Progress{ID: "job-7", Started: started, Head: forgeHead, Step: closeout.StepVerify}
	if res.VerifyRunning == nil || *res.VerifyRunning != want {
		t.Errorf("verify_running must be the job at the new head at its step: %+v, want %+v", res.VerifyRunning, want)
	}
	why := "close-out job job-7 runs at " + s.ID + "'s head abc1234, at its step flai verify; this preview is as of " + s.ID + "'s last finished flai verify, at 0123456, until the job ends (I-0384)"
	if res.VerifyRunningWhy != why {
		t.Errorf("verify_running_why:\n got %q\nwant %q", res.VerifyRunningWhy, why)
	}
	queue := "its last flai verify ran at 0123456, not at its head abc1234, where close-out job job-7 runs, at its step flai verify"
	if b := res.QueueTiersBlocker; res.QueueTiersWhy != queue || b == nil || !strings.Contains(b.Message, queue) || !slices.Contains(res.Blockers, b.Message) {
		t.Errorf("queue_tiers stays and names the job: why %q, blocker %+v, blockers %q", res.QueueTiersWhy, b, res.Blockers)
	}
	if data, err := json.Marshal(res); err != nil || !strings.Contains(string(data), `"verify_running":{"id":"job-7",`) || !strings.Contains(string(data), `"verify_running_why":`) {
		t.Errorf("--json must carry verify_running and verify_running_why: %s %v", data, err)
	}

	// whatever the blockers are: with the queue not batching there is no
	// queue_tiers, and the job is named still
	res, err = AcceptWith(git, repo, s, "alex", at, log, AcceptOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if res.QueueTiersBlocker != nil || res.VerifyRunning == nil || res.VerifyRunningWhy != why {
		t.Errorf("the job is named without the queue gate: %+v %+v %q", res.QueueTiersBlocker, res.VerifyRunning, res.VerifyRunningWhy)
	}

	// a job running at the report's commit is what the report is about
	writeRunningJob(t, repo, closeout.Job{ID: "job-8", Story: s.ID, By: "agent-" + s.ID, Started: started, Head: forgeOther})
	if res, err = AcceptWith(git, repo, s, "alex", at, log, AcceptOptions{QueueBatches: true}); err != nil || res.VerifyRunning != nil || res.VerifyRunningWhy != "" {
		t.Errorf("a job at the report's commit gives no verify_running: %+v %q %v", res.VerifyRunning, res.VerifyRunningWhy, err)
	}
}

// ADR-0221: a branch head that cannot be read, a report that cannot be read,
// and a report at another commit are the blocker, saying why, so the gate
// never opens unread.
func TestTheQueueTiersGateNeverOpensUnread(t *testing.T) {
	at := time.Date(2026, 10, 30, 3, 0, 0, 0, time.UTC)
	repo, s := forgeRepo(t, "local", at)
	gate := func(r gitAnswers) *Acceptance {
		res := &Acceptance{ID: s.ID, Branch: "story/" + s.ID}
		queueTiersGate(repo, s, res, AcceptOptions{QueueBatches: true}, readLastVerify(r, repo, s.ID, res.Branch, slog.New(slog.NewTextHandler(io.Discard, nil))))
		return res
	}
	head := gitAnswers{"rev-parse --verify --quiet story/" + s.ID + "^{commit}": forgeHead}
	for name, c := range map[string]struct {
		git    gitAnswers
		report func()
		why    string
	}{
		"head unread": {gitAnswers{}, func() {}, "cannot read the head of story/" + s.ID + ": no answer"},
		"no report":   {head, func() {}, "no flai verify has run on it"},
		"older commit": {head, func() { saveQueuedReport(t, repo, s.ID, forgeOther, verify.Passed) },
			"its last flai verify ran at 0123456, not at its head abc1234"},
		"report unread": {head, func() {
			path := verify.ReportPath(repo, s.ID)
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte("{"), 0o644); err != nil {
				t.Fatal(err)
			}
		}, "cannot read the last verify report of " + s.ID},
	} {
		_ = os.Remove(verify.ReportPath(repo, s.ID))
		c.report()
		res := gate(c.git)
		if !strings.HasPrefix(res.QueueTiersWhy, c.why) || res.QueueTiersBlocker == nil || len(res.Blockers) != 1 || !strings.Contains(res.Blockers[0], c.why) {
			t.Errorf("%s: why %q, blockers %q; want %q", name, res.QueueTiersWhy, res.Blockers, c.why)
		}
	}
}

// writeKlusterRecord writes r as its namespace's deployment record in repo's
// main checkout, as a kluster deploy keeps it.
func writeKlusterRecord(t *testing.T, repo *workitem.Repo, r kluster.Record) {
	t.Helper()
	path := kluster.RecordPath(repo.MainRoot, r.Namespace)
	data, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// ADR-0254 §5a: while the kluster host action is on and the manifest has a
// kluster: block, every acceptance of a story, the operator's, the
// orchestrator's (among its own blockers), and the queue's landing, lists the
// blocker kluster until its namespace's deploy, and with the checks action on
// its checks run, passed at its branch's head; --without-kluster lifts it for
// the operator's alone, keeping why. With the action off, or no kluster:
// block, nothing is gated.
func TestTheKlusterGateHoldsEveryAcceptanceWhileTheActionIsOn(t *testing.T) {
	at := time.Date(2026, 11, 11, 3, 0, 0, 0, time.UTC)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo, s := forgeRepo(t, "local", at)
	repo.Manifest.Kluster = &manifest.Kluster{Config: "kluster.yaml"}
	git := withGit{gitAnswers{
		"rev-parse --is-inside-work-tree":                                   "true",
		"rev-parse --verify --quiet refs/heads/story/" + s.ID:               forgeHead,
		"rev-parse --verify --quiet refs/heads/story/" + s.ID + "^{commit}": forgeHead,
	}}
	ns := strings.ToLower(s.ID)
	never := s.ID + "'s namespace " + ns + " was never deployed"
	accept := func(opts AcceptOptions) *Acceptance {
		t.Helper()
		res, err := AcceptWith(git, repo, s, "alex", at, log, opts)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	held := func(res *Acceptance) bool {
		return res.KlusterBlocker != nil && slices.Contains(res.Blockers, res.KlusterBlocker.Message)
	}
	passes := func(name string, res *Acceptance) {
		t.Helper()
		if res.KlusterWhy != "" || res.KlusterBlocker != nil || slices.ContainsFunc(res.Blockers, func(b string) bool { return strings.Contains(b, "kluster host action") }) {
			t.Errorf("%s is not gated: why %q, blocker %+v, blockers %q", name, res.KlusterWhy, res.KlusterBlocker, res.Blockers)
		}
	}

	// off, or no block: nothing is gated, though nothing was deployed
	passes("the action off", accept(AcceptOptions{ChecksOn: true}))
	repo.Manifest.Kluster = nil
	passes("no kluster: block", accept(AcceptOptions{KlusterOn: true, ChecksOn: true}))
	repo.Manifest.Kluster = &manifest.Kluster{Config: "kluster.yaml"}

	// on and never deployed: every acceptance is held, naming why
	on := AcceptOptions{KlusterOn: true, ChecksOn: true}
	res := accept(on)
	if b := res.KlusterBlocker; !held(res) || b.Code != BlockKluster || !strings.Contains(b.Message, never) || !strings.Contains(b.Message, "flai accept "+s.ID+" --without-kluster") || slices.Contains(res.OrchestratorBlockers, *b) {
		t.Errorf("the operator's acceptance must list kluster: %+v %q", res.KlusterBlocker, res.Blockers)
	}
	// B91: the deploy it names is its action; flai kluster status is a read
	// and --without-kluster stays in a shell (ADR-0402, ADR-0385 § 4)
	for _, a := range res.Actions {
		if strings.HasPrefix(a.Method, "kluster.") && a.Method != "kluster.deploy" {
			t.Errorf("kluster carries %s, a read or another write than the deploy", a.Method)
		}
	}
	if !hasActions(res.Actions, actions.Deploy(s.ID)) {
		t.Errorf("kluster carries actions %+v, want kluster.deploy of %s", res.Actions, s.ID)
	}
	res = accept(AcceptOptions{KlusterOn: true, ChecksOn: true, Orchestrator: true})
	if b := res.KlusterBlocker; !held(res) || !slices.Contains(res.OrchestratorBlockers, *b) {
		t.Errorf("the orchestrator's acceptance must list kluster among its own: %+v %+v", res.KlusterBlocker, res.OrchestratorBlockers)
	}
	if res = accept(AcceptOptions{KlusterOn: true, ChecksOn: true, Batch: "20261111-020000"}); !held(res) {
		t.Errorf("the queue's landing must list kluster: %+v %q", res.KlusterBlocker, res.Blockers)
	}

	// --without-kluster is the operator's: no blocker, why kept
	res = accept(AcceptOptions{KlusterOn: true, ChecksOn: true, WithoutKluster: true})
	passed := res.KlusterBlocker == nil && !slices.ContainsFunc(res.Blockers, func(b string) bool { return strings.Contains(b, never) })
	if !passed || !strings.HasPrefix(res.KlusterWhy, never) {
		t.Errorf("--without-kluster lists no blocker and keeps why: %q %+v %q", res.KlusterWhy, res.KlusterBlocker, res.Blockers)
	}
	for name, opts := range map[string]AcceptOptions{
		"the orchestrator's": {KlusterOn: true, Orchestrator: true, WithoutKluster: true},
		"the queue's":        {KlusterOn: true, Batch: "20261111-020000", WithoutKluster: true},
	} {
		if res := accept(opts); !held(res) {
			t.Errorf("--without-kluster does not lift %s acceptance: %+v", name, res.KlusterBlocker)
		}
	}

	deployed := kluster.Record{Story: s.ID, Namespace: ns, Commit: forgeHead, Outcome: kluster.OutcomePassed}
	for _, c := range []struct {
		name   string
		record kluster.Record
		checks bool
		why    string // "" when the gate passes
	}{
		{"deployed at an older head", kluster.Record{Story: s.ID, Namespace: ns, Commit: forgeOther, Outcome: kluster.OutcomePassed}, true, "not at the story's head abc1234def56"},
		{"deploy failed", kluster.Record{Story: s.ID, Namespace: ns, Commit: forgeHead, Outcome: kluster.OutcomeFailed, FailedStep: kluster.StepDeploy}, true, "failed at the deploy step"},
		{"checks not run", deployed, true, "no checks run against it has ended there yet"},
		{"checks off", deployed, false, ""},
		{"checks failed", kluster.Record{Story: s.ID, Namespace: ns, Commit: forgeHead, Outcome: kluster.OutcomePassed, ChecksCommit: forgeHead, ChecksOutcome: kluster.OutcomeFailed}, true, "checks run against it there ended failed"},
		{"deploy and checks passed", kluster.Record{Story: s.ID, Namespace: ns, Commit: forgeHead, Outcome: kluster.OutcomePassed, ChecksCommit: forgeHead, ChecksOutcome: kluster.OutcomePassed}, true, ""},
	} {
		writeKlusterRecord(t, repo, c.record)
		res := accept(AcceptOptions{KlusterOn: true, ChecksOn: c.checks})
		if c.why == "" {
			passes(c.name, res)
			continue
		}
		if !held(res) || !strings.Contains(res.KlusterWhy, c.why) {
			t.Errorf("%s: why %q, blockers %q; want %q", c.name, res.KlusterWhy, res.Blockers, c.why)
		}
	}
}

// ADR-0254 §5a: a record or a head that cannot be read holds the story,
// saying why, so the kluster gate never opens unread.
func TestTheKlusterGateNeverOpensUnread(t *testing.T) {
	at := time.Date(2026, 11, 11, 3, 0, 0, 0, time.UTC)
	repo, s := forgeRepo(t, "local", at)
	repo.Manifest.Kluster = &manifest.Kluster{Config: "kluster.yaml"}
	gate := func(r gitAnswers) *Acceptance {
		res := &Acceptance{ID: s.ID, Branch: "story/" + s.ID}
		klusterGate(r, repo, s, res, AcceptOptions{KlusterOn: true})
		return res
	}
	res := gate(gitAnswers{})
	if !strings.HasPrefix(res.KlusterWhy, "cannot resolve the head of "+s.ID+"'s branch refs/heads/story/"+s.ID) || res.KlusterBlocker == nil || len(res.Blockers) != 1 {
		t.Errorf("a head that cannot be read: why %q, blockers %q", res.KlusterWhy, res.Blockers)
	}
	path := kluster.RecordPath(repo.MainRoot, strings.ToLower(s.ID))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	res = gate(gitAnswers{"rev-parse --verify --quiet refs/heads/story/" + s.ID + "^{commit}": forgeHead})
	if !strings.HasPrefix(res.KlusterWhy, "cannot tell whether its namespace was deployed at its head: read the deployment record") || res.KlusterBlocker == nil || len(res.Blockers) != 1 {
		t.Errorf("a record that cannot be read: why %q, blockers %q", res.KlusterWhy, res.Blockers)
	}
}

// writeStateJob writes j, a state job, as story j.Story's under repo's cache
// dir, as flai serve keeps it.
func writeStateJob(t *testing.T, repo *workitem.Repo, j closeout.Job) {
	t.Helper()
	dir := closeout.Dir(repo.CacheDir())
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	j.Kind = closeout.KindState
	if err := closeout.WriteJob(dir, j); err != nil {
		t.Fatal(err)
	}
}

// S-0923 criterion 4: the preview of an acceptance the kluster gate blocks
// names the story's state job, what it waits on, the deploy at its head, and
// what that waits on: the upgrade that holds the kluster pass's jobs, naming
// its release, the deploy running at the head once its record says so, or
// else the kluster pass that has recorded none yet. A close-out job that waits
// on nothing is the chain alone; an acceptance nothing blocks, or one no job
// runs for, has none.
func TestABlockedAcceptanceNamesTheJobItWaitsOnAndWhatThatWaitsOn(t *testing.T) {
	at := time.Date(2026, 12, 9, 17, 40, 0, 0, time.UTC)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo, s := forgeRepo(t, "local", at)
	repo.Manifest.Kluster = &manifest.Kluster{Config: "kluster.yaml"}
	git := withGit{gitAnswers{
		"rev-parse --is-inside-work-tree":                                   "true",
		"rev-parse --verify --quiet refs/heads/story/" + s.ID:               forgeHead,
		"rev-parse --verify --quiet refs/heads/story/" + s.ID + "^{commit}": forgeHead,
	}}
	accept := func(opts AcceptOptions) *Acceptance {
		t.Helper()
		res, err := AcceptWith(git, repo, s, "alex", at, log, opts)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	on := AcceptOptions{KlusterOn: true, ChecksOn: true}
	if res := accept(on); res.KlusterBlocker == nil || res.Waits != nil {
		t.Fatalf("with no job running a blocked acceptance names no wait: %+v %+v", res.KlusterBlocker, res.Waits)
	}

	started := time.Date(2026, 12, 9, 17, 24, 4, 0, time.UTC)
	id := s.ID + "-20261209T172404Z"
	wait := &closeout.JobWait{Kind: closeout.WaitKlusterDeploy, Story: s.ID, Commit: forgeHead, Since: started, Held: "1.115.43"}
	writeStateJob(t, repo, closeout.Job{ID: id, Story: s.ID, By: "flai-serve", Started: started, Head: forgeHead, State: workitem.Review, Entry: started, WaitsOn: wait})
	job := Wait{What: s.ID + "'s state job " + id + " on entering review, at abc1234def56", Kind: closeout.KindState, Job: id, Story: s.ID, Commit: forgeHead, Since: started}
	deploy := Wait{What: "the kluster deploy of " + s.ID + " at abc1234def56 since 17:24:04Z", Kind: closeout.WaitKlusterDeploy, Story: s.ID, Commit: forgeHead, Since: started}
	upgrade := Wait{What: "flai serve's upgrade to flai 1.115.43, whose drain holds the kluster pass's jobs", Kind: WaitUpgrade, Release: "1.115.43"}
	res := accept(on)
	if res.KlusterBlocker == nil || !slices.Equal(res.Waits, []Wait{job, deploy, upgrade}) {
		t.Errorf("the chain must name the state job, the deploy at its head, and the upgrade that holds it:\n got %+v\nwant %+v", res.Waits, []Wait{job, deploy, upgrade})
	}
	if data, err := json.Marshal(res); err != nil || !strings.Contains(string(data), `"waits":[{"what":"`+s.ID+`'s state job `+id) || !strings.Contains(string(data), `"release":"1.115.43"`) {
		t.Errorf("--json must carry waits: %s %v", data, err)
	}
	if res := accept(AcceptOptions{KlusterOn: true, ChecksOn: true, Orchestrator: true}); !slices.Equal(res.Waits, []Wait{job, deploy, upgrade}) {
		t.Errorf("the orchestrator's blocked acceptance names the chain too: %+v", res.Waits)
	}

	// the deploy running at the head, as its record says, is what it waits on
	ns := strings.ToLower(s.ID)
	deployStart := started.Add(time.Minute)
	writeKlusterRecord(t, repo, kluster.Record{Story: s.ID, Namespace: ns, Commit: forgeHead, StartedAt: deployStart, Outcome: kluster.OutcomeRunning})
	running := Wait{What: "the deploy of namespace " + ns + " at abc1234def56, running since 17:25:04Z", Kind: WaitKlusterRunning, Story: s.ID, Commit: forgeHead, Since: deployStart}
	if res := accept(on); !slices.Equal(res.Waits, []Wait{job, deploy, running}) {
		t.Errorf("a deploy running at the head ends the chain:\n got %+v\nwant %+v", res.Waits, []Wait{job, deploy, running})
	}

	// nothing holds it and nothing runs: the kluster pass has recorded none yet
	writeKlusterRecord(t, repo, kluster.Record{Story: s.ID, Namespace: ns, Commit: forgeOther, StartedAt: deployStart, Outcome: kluster.OutcomeRunning})
	wait.Held = ""
	writeStateJob(t, repo, closeout.Job{ID: id, Story: s.ID, By: "flai-serve", Started: started, Head: forgeHead, State: workitem.Review, Entry: started, WaitsOn: wait})
	pass := Wait{What: "flai serve's kluster pass, which has recorded no deploy of " + s.ID + " at abc1234def56 yet", Kind: WaitKlusterPass, Story: s.ID, Commit: forgeHead}
	if res := accept(on); !slices.Equal(res.Waits, []Wait{job, deploy, pass}) {
		t.Errorf("a deploy neither held nor running waits on the kluster pass:\n got %+v\nwant %+v", res.Waits, []Wait{job, deploy, pass})
	}

	// an acceptance nothing blocks, here a project without git, names no wait,
	// though the job runs
	if res, err := AcceptWith(gitAnswers{}, repo, s, "alex", at, log, on); err != nil || len(res.Blockers) != 0 || res.Waits != nil {
		t.Errorf("an acceptance nothing blocks names no wait: %q %+v %v", res.Blockers, res.Waits, err)
	}

	// the state job ended: the close-out job that runs is the chain alone
	writeStateJob(t, repo, closeout.Job{ID: id, Story: s.ID, By: "flai-serve", Started: started, Head: forgeHead, State: workitem.Review, Entry: started, Ended: at})
	writeRunningJob(t, repo, closeout.Job{ID: "job-9", Story: s.ID, By: "agent-" + s.ID, Started: started, Head: forgeHead})
	closeOut := Wait{What: s.ID + "'s close-out job job-9, at abc1234def56", Kind: WaitCloseOut, Job: "job-9", Story: s.ID, Commit: forgeHead, Since: started}
	if res := accept(on); !slices.Equal(res.Waits, []Wait{closeOut}) {
		t.Errorf("a close-out job that waits on nothing is the chain alone:\n got %+v\nwant %+v", res.Waits, []Wait{closeOut})
	}
}

// S-0422 criterion 4: a story whose branch changes nothing beyond main is
// accepted as any story, formula or not: its preview names no blocker for the
// empty diff. Under the orchestrator, an ordinary story's evidence is still
// the files its branch changes, which an empty branch has none of, while a
// formula's instance's is the done task of each step.
func TestAStoryWhoseBranchChangesNothingIsAccepted(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	at := time.Date(2026, 11, 2, 3, 0, 0, 0, time.UTC)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo, s := forgeRepo(t, "local", at)
	r := execx.System{}
	git := func(args ...string) string {
		t.Helper()
		out, err := r.Run(repo.MainRoot, "git", args...)
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
		return strings.TrimSpace(out)
	}
	if err := os.WriteFile(filepath.Join(repo.MainRoot, ".gitignore"), []byte(".flai-cache/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"config", "user.email", "t@t"}, {"config", "user.name", "t"}, {"add", "-A"}, {"commit", "-q", "-m", "init"}, {"branch", "story/" + s.ID}} {
		git(args...)
	}
	head := git("rev-parse", "story/"+s.ID)

	res, err := AcceptWith(r, repo, s, "alex", at, log, AcceptOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Blockers) != 0 || res.Branch != "story/"+s.ID {
		t.Errorf("a story whose branch changes nothing is accepted: branch %q, blockers %q", res.Branch, res.Blockers)
	}

	ev, err := ParseEvidence("Verdict: pass\n- 1: `cli/feature.go`")
	if err != nil {
		t.Fatal(err)
	}
	res, err = AcceptWith(r, repo, s, "orchestrator", at, log, AcceptOptions{Orchestrator: true, Verified: head, Evidence: ev})
	if err != nil {
		t.Fatal(err)
	}
	if b := res.OrchestratorBlockers; len(b) != 1 || b[0].Code != BlockCriterionUnevidenced || !strings.Contains(b[0].Message, "names no file the branch changes (it names cli/feature.go)") {
		t.Errorf("an ordinary story's evidence is still its changed files: %+v", b)
	}

	s.Formula = "weekly-check"
	if err := repo.Save(s); err != nil {
		t.Fatal(err)
	}
	if ev, err = ParseEvidence("Verdict: pass\n- 1: T-0001 done"); err != nil {
		t.Fatal(err)
	}
	for by, opts := range map[string]AcceptOptions{"alex": {}, "orchestrator": {Orchestrator: true, Verified: head, Evidence: ev}} {
		if res, err = AcceptWith(r, repo, s, by, at, log, opts); err != nil {
			t.Fatal(err)
		}
		if len(res.Blockers) != 0 || len(res.OrchestratorBlockers) != 0 {
			t.Errorf("an instance whose branch changes nothing is accepted by %s, on its steps' tasks: %q", by, res.Blockers)
		}
	}
}

// S-0422 criterion 4: an instance's criterion is blocked unless its item
// names a task of the instance, in any zero padding, that is done.
func TestStepsUndoneNamesEachCriterionWhoseTaskIsNotDone(t *testing.T) {
	it := &workitem.Item{ID: "S-0001", Type: workitem.Story, Formula: "weekly-check"}
	tasks := map[string]*workitem.Item{
		"T-0001": {ID: "T-0001", Type: workitem.Task, Status: workitem.Done},
		"T-0002": {ID: "T-0002", Type: workitem.Task, Status: workitem.InProgress},
	}
	ev, err := ParseEvidence("Verdict: pass\n- 1: T-0001 done, exit 0\n- 2: `T-2` done\n- 3: T-0009 done\n- 4: `a.go`\n- 6: `T-1` done")
	if err != nil {
		t.Fatal(err)
	}
	criteria := []itemedit.Criterion{{N: 1, Text: "one"}, {N: 2, Text: "two"}, {N: 3, Text: "three"}, {N: 4, Text: "four"}, {N: 5, Text: "five"}, {N: 6, Text: "six"}}
	got := stepsUndone(it, criteria, ev, tasks)
	want := []string{
		"criterion 2 (two) names T-0002, which is in-progress, not done",
		"criterion 3 (three) names T-0009, which is not a task of S-0001",
		"criterion 4 (four) names no task's done transition (it says \"`a.go`\")",
		"no item for acceptance criterion 5 (five)",
	}
	if len(got) != len(want) {
		t.Fatalf("blockers = %+v, want %d", got, len(want))
	}
	for i, says := range want {
		if got[i].Code != BlockCriterionUnevidenced || !strings.Contains(got[i].Message, says) {
			t.Errorf("blocker %d = %+v, want %s saying %q", i, got[i], BlockCriterionUnevidenced, says)
		}
	}
}

// S-0621 (ADR-0271 §4): a skipped step's criterion is evidenced by its task
// when the instance's stop cancelled it and the stopping step's task is
// done; any other skipped item is criterion_unevidenced, saying why.
func TestStepsUndoneTakesATaskAStopCancelled(t *testing.T) {
	it := &workitem.Item{ID: "S-0001", Type: workitem.Story, Formula: "publish"}
	stopped := "## Notes\n\nStopped the run with exit 2:\n\n```text\nnot met\n```\n"
	cancelled := "## Notes\n\n- 2026-11-09T10:00:00Z: moved to cancelled: step evaluate stopped the run with exit 2\n"
	tasks := map[string]*workitem.Item{
		"T-0001": {ID: "T-0001", Type: workitem.Task, Status: workitem.Done, Body: stopped},
		"T-0002": {ID: "T-0002", Type: workitem.Task, Status: workitem.Cancelled, Body: cancelled},
		"T-0003": {ID: "T-0003", Type: workitem.Task, Status: workitem.Cancelled, Body: "## Notes\n\n- 2026-11-09T10:00:00Z: moved to cancelled: not needed\n"},
		"T-0004": {ID: "T-0004", Type: workitem.Task, Status: workitem.InProgress},
	}
	ev, err := ParseEvidence("Verdict: pass\n- 1: T-0001 done\n- 2: `T-2` skipped\n- 3: T-0003 skipped\n- 4: T-0004 skipped\n- 5: T-0009 skipped")
	if err != nil {
		t.Fatal(err)
	}
	criteria := []itemedit.Criterion{{N: 1, Text: "one"}, {N: 2, Text: "two"}, {N: 3, Text: "three"}, {N: 4, Text: "four"}, {N: 5, Text: "five"}}
	got := stepsUndone(it, criteria, ev, tasks)
	want := []string{
		"criterion 3 (three) names T-0003 skipped, but T-0003 was not cancelled by a step's stop",
		"criterion 4 (four) names T-0004 skipped, but T-0004 is in-progress, not cancelled",
		"criterion 5 (five) names T-0009 skipped, but T-0009 is not a task of S-0001",
	}
	if len(got) != len(want) {
		t.Fatalf("blockers = %+v, want %d", got, len(want))
	}
	for i, says := range want {
		if got[i].Code != BlockCriterionUnevidenced || !strings.Contains(got[i].Message, says) {
			t.Errorf("blocker %d = %+v, want %s saying %q", i, got[i], BlockCriterionUnevidenced, says)
		}
	}

	// the stopping step's task not done: its stop has not passed
	tasks["T-0001"] = &workitem.Item{ID: "T-0001", Type: workitem.Task, Status: workitem.InProgress, Body: stopped}
	ev, _ = ParseEvidence("Verdict: pass\n- 2: T-0002 skipped")
	got = stepsUndone(it, criteria[1:2], ev, tasks)
	if len(got) != 1 || !strings.Contains(got[0].Message, "no task of S-0001 is done with the record of step evaluate's stop") {
		t.Errorf("a skipped step whose stopping step's task is not done is unevidenced: %+v", got)
	}
}

// behindMainFixture is a story whose branch changes a guard test importing
// flai/internal/roles, with the tiers go-test and markdown, and git answers
// whose main brought in a change to flai/internal/roles since its merge base,
// under the key diff; report saves its last flai verify, passed or not, with
// changed as its change set, having run both tiers.
func behindMainFixture(t *testing.T, at time.Time) (repo *workitem.Repo, s *workitem.Item, answers gitAnswers, diff string, report func(passed bool, changed []string)) {
	t.Helper()
	repo, s = forgeRepo(t, "local", at)
	f, err := os.OpenFile(filepath.Join(repo.MainRoot, "system-flow.yaml"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("tests:\n  - name: go-test\n    command: [go-test, \"{files}\"]\n    paths: [\"flai/**/*.go\"]\n  - name: markdown\n    command: [lint-md, \"{files}\"]\n    paths: [\"**/*.md\"]\n"); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	for rel, src := range map[string]string{
		"flai/go.mod":                       "module github.com/bytepunx/system-flow/flai\n",
		"flai/internal/roles/conditions.go": "package roles\n",
		"flai/internal/guard/roles_test.go": "package guard\n\nimport _ \"github.com/bytepunx/system-flow/flai/internal/roles\"\n",
		"flai/internal/metrics/m.go":        "package metrics\n\nimport _ \"strings\"\n",
	} {
		p := filepath.Join(repo.MainRoot, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	diff = "diff --no-renames --name-only " + forgeOther + " main"
	answers = gitAnswers{
		"rev-parse --is-inside-work-tree":                        "true",
		"rev-parse --verify --quiet refs/heads/story/" + s.ID:    forgeHead,
		"rev-parse --verify --quiet story/" + s.ID + "^{commit}": forgeHead,
		"rev-parse --abbrev-ref HEAD":                            "main",
		diff:                                                     "flai/internal/roles/conditions.go\nwip/kanban/stories/S-0099.md",
	}
	report = func(passed bool, changed []string) {
		t.Helper()
		rep := verify.Report{Story: s.ID, Commit: forgeHead, MergeBase: forgeOther, Passed: passed, Paths: changed, Steps: []verify.Step{
			{Name: "go-test", Tier: true, State: verify.Passed},
			{Name: "markdown", Tier: true, State: verify.Passed},
		}}
		if err := verify.SaveReport(repo, rep); err != nil {
			t.Fatal(err)
		}
	}
	return repo, s, answers, diff, report
}

// ADR-0291, ADR-0303, I-0229, S-0792: a story whose last passing flai verify
// ran go-test over a main that has since reworded flai/internal/roles, which
// go-test selects and the story's guard test imports, is refused with
// verify_behind_main by the operator's acceptance, the orchestrator's, and a
// hand acceptance while the queue batches, among the acceptance's blockers and
// not the orchestrator's own; not by the queue's landing, nor when main
// brought in only wip paths, nor only paths that do not overlap the story's
// change set, nor when the verify did not pass. Only the overlapping paths
// send tiers back. A report that recorded no change set counts every path of
// main's. A main whose paths cannot be listed is the blocker too.
func TestAnAcceptanceWaitsForAVerifyOverMainsNewPaths(t *testing.T) {
	at := time.Date(2026, 11, 12, 16, 0, 0, 0, time.UTC)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo, s, answers, diff, save := behindMainFixture(t, at)
	git := withGit{answers}
	changed := []string{"flai/internal/guard/roles_test.go"}
	report := func(passed bool) {
		t.Helper()
		save(passed, changed)
	}
	report(true)
	want := s.ID + "'s verify does not cover the main branch it would land on: its last flai verify, at abc1234, ran over main at 0123456, and 1 of the 1 path main brought in since overlap its change set and send back go-test, which that verify ran: flai/internal/roles/conditions.go; ask for its close-out again"
	for name, opts := range map[string]AcceptOptions{
		"the operator's acceptance":        {},
		"the orchestrator's acceptance":    {Orchestrator: true},
		"a hand acceptance past the queue": {QueueBatches: true, WithoutQueueTiers: true},
	} {
		res, err := AcceptWith(git, repo, s, "alex", at, log, opts)
		if err != nil {
			t.Fatal(err)
		}
		if b := res.VerifyBehindMainBlocker; b == nil || b.Code != BlockVerifyBehindMain || !strings.HasPrefix(b.Message, want) || !slices.Contains(res.Blockers, b.Message) || !slices.Equal(res.StaleTiers, []string{"go-test"}) {
			t.Errorf("%s must list verify_behind_main naming go-test:\n%+v %q\n%q", name, res.VerifyBehindMainBlocker, res.StaleTiers, res.Blockers)
		}
		if slices.ContainsFunc(res.OrchestratorBlockers, func(b Blocker) bool { return b.Code == BlockVerifyBehindMain }) {
			t.Errorf("%s: verify_behind_main is not among the orchestrator's own blockers, which its enqueue vouches with: %+v", name, res.OrchestratorBlockers)
		}
	}
	stale := func(name string, opts AcceptOptions) {
		t.Helper()
		res, err := AcceptWith(git, repo, s, "alex", at, log, opts)
		if err != nil {
			t.Fatal(err)
		}
		if res.VerifyBehindMainBlocker != nil || res.StaleTiers != nil || slices.ContainsFunc(res.Blockers, func(b string) bool {
			return strings.Contains(b, "verify_behind_main") || strings.Contains(b, "ADR-0291")
		}) {
			t.Errorf("%s is not refused on verify_behind_main: %+v %q %q", name, res.VerifyBehindMainBlocker, res.StaleTiers, res.Blockers)
		}
	}
	stale("the queue's landing", AcceptOptions{QueueBatches: true, Batch: "20261112-160000"})
	answers[diff] = "wip/kanban/stories/S-0099.md"
	stale("a main that brought in only wip paths", AcceptOptions{})
	answers[diff] = "flai/internal/metrics/m.go\ndesign/notes.md"
	stale("a main that brought in only paths that do not overlap the change set", AcceptOptions{})
	answers[diff] = "flai/internal/metrics/m.go\ndesign/notes.md\nflai/internal/roles/conditions.go"
	behind := func(name, want string) {
		t.Helper()
		res, err := AcceptWith(git, repo, s, "alex", at, log, AcceptOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if b := res.VerifyBehindMainBlocker; b == nil || !strings.Contains(b.Message, want) || !strings.HasSuffix(b.Message, "(ADR-0291, ADR-0303)") || !slices.Equal(res.StaleTiers, []string{"go-test"}) {
			t.Errorf("%s must send go-test back alone, naming %q: %+v %q", name, want, b, res.StaleTiers)
		}
	}
	behind("only the overlapping path of main's three", "and 1 of the 3 paths main brought in since overlap its change set and send back go-test, which that verify ran: flai/internal/roles/conditions.go;")
	changed = nil
	report(true)
	answers[diff] = "flai/internal/roles/conditions.go"
	behind("a report that recorded no change set", "and 1 of the 1 path main brought in since overlap its change set and send back go-test, which that verify ran: flai/internal/roles/conditions.go;")
	changed = []string{"flai/internal/guard/roles_test.go"}
	report(false)
	stale("a verify that did not pass", AcceptOptions{})

	report(true)
	delete(answers, diff)
	res, err := AcceptWith(git, repo, s, "alex", at, log, AcceptOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if b := res.VerifyBehindMainBlocker; b == nil || !strings.Contains(b.Message, "cannot list what changed from "+forgeOther+" to main") {
		t.Errorf("a main whose paths cannot be listed is the blocker, naming why: %+v", b)
	}
}

// I-0381, ADR-0308: while the merge queue batches and is not held, the
// operator's acceptance enqueues the story and the batch runs every tier over
// the main it lands on, so its preview names the stale tiers and that the batch
// runs them, in place of the blocker verify_behind_main, for a main whose
// paths cannot be listed too. A held queue, --without-queue-tiers, and
// --without-kluster land the story by hand, and keep the blocker.
func TestAnAcceptanceTheQueueTakesLeavesAVerifyBehindMainToTheBatch(t *testing.T) {
	at := time.Date(2026, 11, 16, 1, 0, 0, 0, time.UTC)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo, s, answers, diff, report := behindMainFixture(t, at)
	git := withGit{answers}
	report(true, []string{"flai/internal/guard/roles_test.go"})
	behind := func(b string) bool { return strings.HasPrefix(b, s.ID+"'s verify does not cover") }
	queued := func(name, want string) {
		t.Helper()
		res, err := AcceptWith(git, repo, s, "alex", at, log, AcceptOptions{QueueBatches: true})
		if err != nil {
			t.Fatal(err)
		}
		if res.VerifyBehindMainBlocker != nil || slices.ContainsFunc(res.Blockers, behind) {
			t.Errorf("%s: an acceptance the queue takes is not refused on verify_behind_main: %+v %q", name, res.VerifyBehindMainBlocker, res.Blockers)
		}
		if !strings.Contains(res.StaleTiersQueued, want) || !strings.HasSuffix(res.StaleTiersQueued, "the merge queue's batch runs every tier again over the main it lands on (ADR-0291, ADR-0308)") {
			t.Errorf("%s: the preview must say the batch runs the stale tiers again, naming %q: %q", name, want, res.StaleTiersQueued)
		}
	}
	queued("a main that sends go-test back", "send back go-test, which that verify ran: flai/internal/roles/conditions.go;")
	res, err := AcceptWith(git, repo, s, "alex", at, log, AcceptOptions{QueueBatches: true})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(res.StaleTiers, []string{"go-test"}) {
		t.Errorf("an acceptance the queue takes still names the stale tiers: %q", res.StaleTiers)
	}
	for name, opts := range map[string]AcceptOptions{
		"a held queue":          {QueueBatches: true, QueueHeld: true},
		"--without-queue-tiers": {QueueBatches: true, WithoutQueueTiers: true},
		"--without-kluster":     {QueueBatches: true, WithoutKluster: true},
	} {
		res, err := AcceptWith(git, repo, s, "alex", at, log, opts)
		if err != nil {
			t.Fatal(err)
		}
		if b := res.VerifyBehindMainBlocker; b == nil || b.Code != BlockVerifyBehindMain || !slices.Contains(res.Blockers, b.Message) || res.StaleTiersQueued != "" {
			t.Errorf("%s lands the story by hand, so verify_behind_main stays: %+v %q %q", name, b, res.StaleTiersQueued, res.Blockers)
		}
	}
	delete(answers, diff)
	queued("a main whose paths cannot be listed", "cannot list what changed from "+forgeOther+" to main")
}

// S-0552, ADR-0225: only the operator's acceptance while the queue batches,
// is not held, and with none of the overrides that land a story by hand is
// one the merge queue takes.
func TestAcceptOptionsEnqueues(t *testing.T) {
	for name, c := range map[string]struct {
		opts AcceptOptions
		want bool
	}{
		"the queue batches":       {AcceptOptions{QueueBatches: true}, true},
		"the queue does not":      {AcceptOptions{}, false},
		"the queue is held":       {AcceptOptions{QueueBatches: true, QueueHeld: true}, false},
		"the orchestrator's":      {AcceptOptions{QueueBatches: true, Orchestrator: true}, false},
		"the queue's landing":     {AcceptOptions{QueueBatches: true, Batch: "20261116-010000"}, false},
		"--without-queue-tiers":   {AcceptOptions{QueueBatches: true, WithoutQueueTiers: true}, false},
		"--without-kluster":       {AcceptOptions{QueueBatches: true, WithoutKluster: true}, false},
		"the kluster host action": {AcceptOptions{QueueBatches: true, KlusterOn: true, ChecksOn: true}, true},
		"the workflow file":       {AcceptOptions{QueueBatches: true, LandsByHand: true}, false},
	} {
		if got := c.opts.Enqueues(); got != c.want {
			t.Errorf("%s: Enqueues() = %v, want %v", name, got, c.want)
		}
	}
}

// acceptSuitesFlow is the baseline workflow with the verify of its acceptance,
// verify: all, replaced by verify, or taken out when verify is "".
func acceptSuitesFlow(t *testing.T, verify string) *workflow.Workflow {
	t.Helper()
	base, err := os.ReadFile(filepath.Join("..", "workflow", "baseline", "board.md"))
	if err != nil {
		t.Fatal(err)
	}
	const all = "rules: [children-closed, criteria-ticked], verify: all}"
	if !strings.Contains(string(base), all) {
		t.Fatalf("the baseline workflow file's acceptance no longer gives %q", all)
	}
	given := "rules: [children-closed, criteria-ticked]}"
	if verify != "" {
		given = strings.TrimSuffix(given, "}") + ", " + verify + "}"
	}
	return parseFlow(t, strings.Replace(string(base), all, given, 1))
}

// parseFlow is the workflow of the workflow file board.
func parseFlow(t *testing.T, board string) *workflow.Workflow {
	t.Helper()
	w, p := workflow.Parse("design/workflows/board.md", board)
	if p != nil {
		t.Fatalf("the edited workflow does not parse: %s", p)
	}
	return &w
}

// S-0808, ADR-0312 §3: while the workflow's acceptance lists suites, a story
// whose last flai verify did not select one of them is refused with
// verify_suites, naming the suites and the close-out, in the operator's
// acceptance, the orchestrator's, among the acceptance's blockers and not the
// orchestrator's own, and one past a held queue, and noted, not blocked,
// for one that enqueues the story (ADR-0308); not in the queue's landing, nor for a story resumed, nor once the
// last verify ran every suite or each listed one. With no report it names
// every listed suite, and a report that cannot be read is the blocker,
// naming why. On the baseline and with no verify on the acceptance nothing
// is held.
func TestTheVerifySuitesGateHoldsASuiteTheAcceptanceNeedsThatDidNotRun(t *testing.T) {
	at := time.Date(2026, 11, 27, 16, 0, 0, 0, time.UTC)
	repo, s := forgeRepo(t, "local", at)
	listed := acceptSuitesFlow(t, "verify: [behavior, integration]")
	ran := func(suites ...string) lastVerify {
		return lastVerify{head: forgeHead, ok: true, rep: verify.Report{Story: s.ID, Commit: forgeHead, Passed: true, Suites: suites}}
	}
	gate := func(w *workflow.Workflow, resumed bool, opts AcceptOptions, last lastVerify) *Acceptance {
		t.Helper()
		repo.Workflow = w
		res := &Acceptance{ID: s.ID, Branch: "story/" + s.ID, Resumed: resumed}
		verifySuitesGate(repo, s, res, opts, last)
		return res
	}
	want := s.ID + "'s last flai verify did not run suite integration, which its acceptance needs: ask for its close-out, with the MCP tool verify or flai verify " + s.ID + " --job"
	for name, opts := range map[string]AcceptOptions{
		"the operator's acceptance":         {},
		"the orchestrator's acceptance":     {Orchestrator: true},
		"a hand acceptance past held queue": {QueueBatches: true, QueueHeld: true},
	} {
		res := gate(listed, false, opts, ran("behavior"))
		if b := res.VerifySuitesBlocker; b == nil || b.Code != BlockVerifySuites || !strings.HasPrefix(b.Message, want) || !slices.Equal(res.Blockers, []string{b.Message}) || !slices.Equal(res.SuitesNotRun, []string{"integration"}) {
			t.Errorf("%s must list verify_suites naming integration: %+v %q %q", name, res.VerifySuitesBlocker, res.SuitesNotRun, res.Blockers)
		}
		if len(res.OrchestratorBlockers) > 0 {
			t.Errorf("%s: verify_suites is not among the orchestrator's own blockers: %+v", name, res.OrchestratorBlockers)
		}
	}
	// an acceptance that enqueues lands nothing: the queue holds the story,
	// so the preview notes it in place of the blocker (ADR-0308)
	if res := gate(listed, false, AcceptOptions{QueueBatches: true}, ran("behavior")); res.VerifySuitesBlocker != nil || len(res.Blockers) > 0 || !slices.Equal(res.SuitesNotRun, []string{"integration"}) || !strings.HasPrefix(res.SuitesNotRunQueued, want) || !strings.Contains(res.SuitesNotRunQueued, "not eligible as verify_suites") {
		t.Errorf("an acceptance that enqueues must note verify_suites, not block on it: %+v %q %q %q", res.VerifySuitesBlocker, res.SuitesNotRun, res.Blockers, res.SuitesNotRunQueued)
	}
	for name, c := range map[string]struct {
		w       *workflow.Workflow
		resumed bool
		opts    AcceptOptions
		last    lastVerify
	}{
		"the queue's landing":                {listed, false, AcceptOptions{QueueBatches: true, Batch: "20261127-160000"}, ran("behavior")},
		"a resumed acceptance":               {listed, true, AcceptOptions{}, ran("behavior")},
		"a verify of every suite":            {listed, false, AcceptOptions{}, ran()},
		"a verify of each listed suite":      {listed, false, AcceptOptions{}, ran("integration", "behavior", "static")},
		"the baseline":                       {nil, false, AcceptOptions{}, ran("behavior")},
		"an acceptance that gives no verify": {acceptSuitesFlow(t, ""), false, AcceptOptions{}, ran("behavior")},
		"an acceptance that needs all":       {acceptSuitesFlow(t, "verify: all"), false, AcceptOptions{}, lastVerify{err: errors.New("read the report: boom")}},
	} {
		if res := gate(c.w, c.resumed, c.opts, c.last); res.VerifySuitesBlocker != nil || len(res.SuitesNotRun) > 0 || len(res.Blockers) > 0 {
			t.Errorf("%s must hold nothing on verify_suites: %+v %q %q", name, res.VerifySuitesBlocker, res.SuitesNotRun, res.Blockers)
		}
	}
	if res := gate(listed, false, AcceptOptions{}, lastVerify{head: forgeHead}); res.VerifySuitesBlocker == nil || !strings.Contains(res.VerifySuitesBlocker.Message, "did not run suites behavior, integration,") || !slices.Equal(res.SuitesNotRun, []string{"behavior", "integration"}) {
		t.Errorf("with no report every listed suite is named: %+v %q", res.VerifySuitesBlocker, res.SuitesNotRun)
	}
	unread := "cannot tell whether " + s.ID + "'s last flai verify ran behavior, integration, which its acceptance needs: cannot read the report: boom (ADR-0312 §3)"
	if res := gate(listed, false, AcceptOptions{}, lastVerify{err: errors.New("read the report: boom")}); res.VerifySuitesBlocker == nil || res.VerifySuitesBlocker.Message != unread || !slices.Equal(res.Blockers, []string{unread}) {
		t.Errorf("a report that cannot be read is the blocker %q: %+v %q", unread, res.VerifySuitesBlocker, res.Blockers)
	}
}

// ADR-0323 §2: once the story's workflow file names suites, a queue tier that
// gives no when decides nothing, so a hand acceptance while the queue
// batches lists no queue_tiers, even for a report that left integration to
// the queue; a queue tier that gives when is still honoured there (§1,
// TH-1336), so it still holds the acceptance.
func TestQueueTiersHoldNothingOnceTheWorkflowFileNamesSuites(t *testing.T) {
	at := time.Date(2026, 11, 28, 2, 0, 0, 0, time.UTC)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo, s := forgeRepo(t, "local", at)
	git := withGit{gitAnswers{
		"rev-parse --is-inside-work-tree":                        "true",
		"rev-parse --verify --quiet refs/heads/story/" + s.ID:    forgeHead,
		"rev-parse --verify --quiet story/" + s.ID + "^{commit}": forgeHead,
	}}
	saveQueuedReport(t, repo, s.ID, forgeHead, verify.Queued)
	file := filepath.Join(repo.Root, filepath.FromSlash(workflow.Rel("design")))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	base, err := os.ReadFile(filepath.Join("..", "workflow", "baseline", "board.md"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, base, 0o644); err != nil {
		t.Fatal(err)
	}
	if verify.QueueKeysHonoured(repo.Root) {
		t.Fatal("a workflow file that names suites must not honour queue")
	}
	res, err := AcceptWith(git, repo, s, "alex", at, log, AcceptOptions{QueueBatches: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.QueueTiersBlocker != nil || res.QueueTiers != nil || res.QueueTiersWhy != "" {
		t.Errorf("queue_tiers must hold nothing once the file names suites: %+v %q %q", res.QueueTiersBlocker, res.QueueTiers, res.QueueTiersWhy)
	}

	manifest, err := os.ReadFile(filepath.Join(repo.Root, "system-flow.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	tests := "tests:\n  - name: integration\n    command: [go, test]\n    paths: [\"**\"]\n    queue: true\n    when: [\"flai/**\"]\n"
	if err := os.WriteFile(filepath.Join(repo.Root, "system-flow.yaml"), append(manifest, tests...), 0o644); err != nil {
		t.Fatal(err)
	}
	if res, err = AcceptWith(git, repo, s, "alex", at, log, AcceptOptions{QueueBatches: true}); err != nil {
		t.Fatal(err)
	}
	if b := res.QueueTiersBlocker; b == nil || !slices.Equal(res.QueueTiers, []string{"integration"}) {
		t.Errorf("a queue tier that gives when must still hold the acceptance beside the file: %+v %q %q", b, res.QueueTiers, res.QueueTiersWhy)
	}
}

// S-0808, ADR-0312 §3: with no verify on the workflow's acceptance, it needs
// no suite, so neither queue_tiers nor verify_behind_main reads a head or a
// report to hold the story.
func TestAnAcceptanceThatNeedsNoSuiteHasNoQueueTiersNorVerifyBehindMain(t *testing.T) {
	at := time.Date(2026, 11, 27, 16, 0, 0, 0, time.UTC)
	repo, s, answers, _, report := behindMainFixture(t, at)
	report(true, []string{"flai/internal/guard/roles_test.go"})
	repo.Workflow = acceptSuitesFlow(t, "")
	res := &Acceptance{ID: s.ID, Branch: "story/" + s.ID}
	queueTiersGate(repo, s, res, AcceptOptions{QueueBatches: true}, lastVerify{headErr: errors.New("no answer")})
	verifyBehindMainGate(withGit{answers}, repo, s, res, AcceptOptions{})
	if res.QueueTiersWhy != "" || res.QueueTiersBlocker != nil || res.VerifyBehindMainBlocker != nil || len(res.StaleTiers) > 0 || len(res.Blockers) > 0 {
		t.Errorf("an acceptance that needs no suite must hold nothing: %q %+v %+v %q %q", res.QueueTiersWhy, res.QueueTiersBlocker, res.VerifyBehindMainBlocker, res.StaleTiers, res.Blockers)
	}
}

// I-0438: a rebase and resolve clears only what a rebase and a close-out
// settle, a verify that did not pass at the branch's head, verify_behind_main,
// and verify_suites, so the preview says the story is resolvable only while
// one of them holds it. S-0065's unticked criterion, and
// S-0066's kluster checks not ended at its head, with a verify that passed
// there, are not; nor is a story nothing holds, or one with no branch head.
func TestResolveClearsOnlyWhatARebaseAndACloseOutSettle(t *testing.T) {
	const head, id = "abc1234def", "S-0065"
	passed := verify.Report{Story: id, Commit: head, Passed: true}
	criterion := "the acceptance criteria are not all ticked: 4"
	kluster := KlusterBlocker("S-0066", "its checks have not ended at its head")
	behind := VerifyBehindMainBlocker(id, "main moved")
	suites := VerifySuitesBlocker(id, []string{"behavior"})
	for _, c := range []struct {
		name string
		head string
		rep  verify.Report
		ok   bool
		res  *Acceptance
		want []string
	}{
		{"S-0065: an unticked criterion", head, passed, true,
			&Acceptance{Blockers: []string{criterion}}, nil},
		{"S-0066: kluster checks not ended at the head", head, passed, true,
			&Acceptance{KlusterBlocker: &kluster, Blockers: []string{kluster.Message}}, nil},
		{"the main checkout's uncommitted file", head, passed, true,
			&Acceptance{Blockers: []string{DirtyMainMessage(id, []string{"system-flow.yaml"})}}, nil},
		{"nothing holds it, its verify failed", head, verify.Report{Story: id, Commit: head}, true, &Acceptance{}, nil},
		{"no branch head", "", verify.Report{}, false, &Acceptance{Blockers: []string{criterion}}, nil},
		{"verify_behind_main", head, passed, true,
			&Acceptance{VerifyBehindMainBlocker: &behind, Blockers: []string{behind.Message}}, []string{BlockVerifyBehindMain}},
		{"verify_suites", head, passed, true,
			&Acceptance{VerifySuitesBlocker: &suites, Blockers: []string{suites.Message}}, []string{BlockVerifySuites}},
		{"a verify that failed at the head", head, verify.Report{Story: id, Commit: head, StoppedAt: "vet"}, true,
			&Acceptance{Blockers: []string{criterion}}, []string{BlockUnverified}},
		{"a verify that passed at another commit", head, verify.Report{Story: id, Commit: "0123456789", Passed: true}, true,
			&Acceptance{Blockers: []string{criterion}}, []string{BlockUnverified}},
		{"no verify", head, verify.Report{}, false, &Acceptance{Blockers: []string{criterion}}, []string{BlockUnverified}},
	} {
		if got := ResolveClears(c.head, c.rep, c.ok, c.res); !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// I-0438: the preview, flai accept --dry-run --json and the host read
// accept.preview, says a story verify_behind_main holds, or whose verify
// failed at its head, is resolvable and by what, and leaves both out of its
// JSON for one held only by what a rebase and resolve does not settle.
func TestThePreviewSaysWhatARebaseAndResolveClears(t *testing.T) {
	at := time.Date(2026, 12, 2, 19, 0, 0, 0, time.UTC)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo, s, answers, diff, report := behindMainFixture(t, at)
	git := withGit{answers}
	changed := []string{"flai/internal/guard/roles_test.go"}
	preview := func(name string, want []string) {
		t.Helper()
		res, err := AcceptWith(git, repo, s, "alex", at, log, AcceptOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if res.Resolvable != (len(want) > 0) || !slices.Equal(res.Resolves, want) {
			t.Errorf("%s: resolvable %v, resolves %q; want %q\nblockers %q", name, res.Resolvable, res.Resolves, want, res.Blockers)
		}
		data, err := json.Marshal(res)
		if err != nil {
			t.Fatal(err)
		}
		if has := strings.Contains(string(data), `"resolvable":true`); has != (len(want) > 0) || strings.Contains(string(data), `"resolves"`) != has {
			t.Errorf("%s: the JSON must carry resolvable and resolves only while resolvable:\n%s", name, data)
		}
	}
	report(true, changed)
	preview("verify_behind_main", []string{BlockVerifyBehindMain})
	report(false, changed)
	preview("a verify that failed at the head", []string{BlockUnverified})
	report(true, changed)
	answers[diff] = "wip/kanban/stories/S-0099.md"
	preview("a verify that passed at the head and covers main", nil)
}

// ADR-0359 §2, §3: while the merge queue batches, the acceptance whose
// verify lists behavior and integration and gives integration when
// ["flai/**"] needs integration only of a story whose changed paths match:
// verify_suites holds one that changed flai/x.go and whose last flai verify
// ran behavior alone, not one that changed only docs/a.md, whose integration
// the batch runs. While the queue does not batch, when conditions nothing.
func TestTheVerifySuitesGateReadsTheAcceptancesWhen(t *testing.T) {
	at := time.Date(2026, 12, 9, 22, 0, 0, 0, time.UTC)
	repo, s := forgeRepo(t, "local", at)
	repo.Workflow = acceptSuitesFlow(t, `verify: {suites: [behavior, integration], when: {integration: ["flai/**"]}}`)
	gate := func(changed string, opts AcceptOptions) *Acceptance {
		t.Helper()
		res := &Acceptance{ID: s.ID, Branch: "story/" + s.ID}
		last := lastVerify{head: forgeHead, ok: true, rep: verify.Report{Story: s.ID, Commit: forgeHead, Passed: true, Suites: []string{"behavior"}, Paths: []string{changed}}}
		verifySuitesGate(repo, s, res, opts, last)
		return res
	}
	// a held queue lands the story by hand, so the gate blocks rather than notes
	byHand := AcceptOptions{QueueBatches: true, QueueHeld: true}
	if res := gate("flai/x.go", byHand); res.VerifySuitesBlocker == nil || !slices.Equal(res.SuitesNotRun, []string{"integration"}) {
		t.Errorf("a story whose changed path matches integration's when needs it: %+v %q", res.VerifySuitesBlocker, res.SuitesNotRun)
	}
	if res := gate("docs/a.md", byHand); res.VerifySuitesBlocker != nil || len(res.SuitesNotRun) > 0 || len(res.Blockers) > 0 {
		t.Errorf("a story that matches no pattern of integration's when leaves it to the batch: %+v %q %q", res.VerifySuitesBlocker, res.SuitesNotRun, res.Blockers)
	}
	if res := gate("docs/a.md", AcceptOptions{}); res.VerifySuitesBlocker == nil || !slices.Equal(res.SuitesNotRun, []string{"integration"}) {
		t.Errorf("while the queue does not batch every listed suite is needed: %+v %q", res.VerifySuitesBlocker, res.SuitesNotRun)
	}
}

// ADR-0359 §3, §5: once the workflow file's acceptance gives integration
// when, its tier is judged as a queue tier by queue_tiers though the manifest
// gives it no queue: while the queue batches, a hand acceptance of a story
// that changed only docs/a.md, whose close-out left integration to the queue,
// is held, and one of a story that changed flai/x.go, whose close-out ran it,
// is not. The same file with no when holds neither, integration being no
// queue tier.
func TestQueueTiersJudgeTheTiersTheAcceptancesWhenNames(t *testing.T) {
	at := time.Date(2026, 12, 9, 22, 0, 0, 0, time.UTC)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo, s := forgeRepo(t, "local", at)
	git := withGit{gitAnswers{
		"rev-parse --is-inside-work-tree":                        "true",
		"rev-parse --verify --quiet refs/heads/story/" + s.ID:    forgeHead,
		"rev-parse --verify --quiet story/" + s.ID + "^{commit}": forgeHead,
	}}
	manifest, err := os.ReadFile(filepath.Join(repo.Root, "system-flow.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	tests := "tests:\n  - name: integration\n    command: [go, test]\n    paths: [\"**\"]\n"
	if err := os.WriteFile(filepath.Join(repo.Root, "system-flow.yaml"), append(manifest, tests...), 0o644); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(repo.Root, filepath.FromSlash(workflow.Rel("design")))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	base, err := os.ReadFile(filepath.Join("..", "workflow", "baseline", "board.md"))
	if err != nil {
		t.Fatal(err)
	}
	const all = "rules: [children-closed, criteria-ticked], verify: all}"
	withWhen := strings.Replace(string(base), all, `rules: [children-closed, criteria-ticked], verify: {suites: all, when: {integration: ["flai/**"]}}}`, 1)
	write := func(text string) {
		t.Helper()
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		w, p := workflow.Parse("design/workflows/board.md", text)
		if p != nil {
			t.Fatalf("the workflow does not parse: %s", p)
		}
		repo.Workflow = &w
	}
	accept := func() *Acceptance {
		t.Helper()
		res, err := AcceptWith(git, repo, s, "alex", at, log, AcceptOptions{QueueBatches: true})
		if err != nil {
			t.Fatal(err)
		}
		return res
	}

	write(withWhen)
	saveQueuedReport(t, repo, s.ID, forgeHead, verify.Queued)
	if res := accept(); res.QueueTiersBlocker == nil || !slices.Equal(res.QueueTiers, []string{"integration"}) {
		t.Errorf("a story whose close-out left integration to the queue, which the acceptance's when names, must be held: %+v %q %q", res.QueueTiersBlocker, res.QueueTiers, res.QueueTiersWhy)
	}
	saveQueuedReport(t, repo, s.ID, forgeHead, verify.Passed)
	if res := accept(); res.QueueTiersBlocker != nil || res.QueueTiers != nil || res.QueueTiersWhy != "" {
		t.Errorf("a story whose close-out ran integration must not be held: %+v %q %q", res.QueueTiersBlocker, res.QueueTiers, res.QueueTiersWhy)
	}

	write(string(base))
	saveQueuedReport(t, repo, s.ID, forgeHead, verify.Queued)
	if verify.QueueKeysHonoured(repo.Root) {
		t.Fatal("a workflow file that names suites must not honour queue")
	}
	if res := accept(); res.QueueTiersBlocker != nil || res.QueueTiers != nil || res.QueueTiersWhy != "" {
		t.Errorf("with no when on the acceptance and no queue tier nothing is held: %+v %q %q", res.QueueTiersBlocker, res.QueueTiers, res.QueueTiersWhy)
	}
}

// ADR-0359 §2: while the queue batches, verify_behind_main sends back no tier
// of a suite the acceptance's when leaves to the batch for the story: with
// go-test's when naming the story's own guard package, a main that sends
// go-test back holds it; with when naming only flai/internal/metrics, which
// the story neither claims nor changed, it does not, the batch running
// go-test again. While the queue does not batch, both hold it.
func TestVerifyBehindMainReadsTheAcceptancesWhen(t *testing.T) {
	at := time.Date(2026, 12, 9, 22, 0, 0, 0, time.UTC)
	repo, s, answers, _, report := behindMainFixture(t, at)
	report(true, []string{"flai/internal/guard/roles_test.go"})
	gate := func(when string, opts AcceptOptions) *Acceptance {
		t.Helper()
		repo.Workflow = acceptSuitesFlow(t, `verify: {suites: all, when: {go-test: ["`+when+`"]}}`)
		res := &Acceptance{ID: s.ID, Branch: "story/" + s.ID}
		verifyBehindMainGate(withGit{answers}, repo, s, res, opts)
		return res
	}
	byHand := AcceptOptions{QueueBatches: true, QueueHeld: true}
	if res := gate("flai/internal/guard/**", byHand); res.VerifyBehindMainBlocker == nil || !slices.Equal(res.StaleTiers, []string{"go-test"}) {
		t.Errorf("a story that matches go-test's when must have go-test sent back: %+v %q", res.VerifyBehindMainBlocker, res.StaleTiers)
	}
	if res := gate("flai/internal/metrics/**", byHand); res.VerifyBehindMainBlocker != nil || len(res.StaleTiers) > 0 || len(res.Blockers) > 0 {
		t.Errorf("a story that does not match go-test's when leaves it to the batch: %+v %q %q", res.VerifyBehindMainBlocker, res.StaleTiers, res.Blockers)
	}
	if res := gate("flai/internal/metrics/**", AcceptOptions{}); res.VerifyBehindMainBlocker == nil || !slices.Equal(res.StaleTiers, []string{"go-test"}) {
		t.Errorf("while the queue does not batch, when conditions nothing: %+v %q", res.VerifyBehindMainBlocker, res.StaleTiers)
	}
}

// laneBoard is a workflow whose acceptance leaves from validating, a lane of
// the waiting kind after review, which flai serve moves a story into and
// whose runs name every suite (ADR-0394 §1).
const laneBoard = `---
title: Board
updated: 2026-12-18
status: active
states:
  - {name: backlog, kind: queue, initial: true, order: true}
  - {name: ready, kind: queue, order: true, limit: true}
  - {name: in-progress, kind: active, limit: true}
  - {name: review, kind: waiting, limit: true}
  - {name: validating, kind: waiting, limit: true, runs: {suites: all}}
  - {name: done, kind: accepted}
  - {name: cancelled, kind: cancelled}
transitions:
  - {from: backlog, to: ready, effects: [commit], rules: [criteria-present, not-draft, after-done]}
  - {from: ready, to: in-progress, effects: [pull], rules: [not-blocked, not-held, task-after]}
  - {from: in-progress, to: review, rules: [has-task, no-open-question, clean-worktree, criteria-ticked]}
  - {from: review, to: validating, types: [story], by: [flai, operator], rules: [children-closed, criteria-ticked]}
  - {from: review, to: validating, types: [epic]}
  - {from: validating, to: done, types: [epic, story], by: [acceptance], effects: [accept], rules: [children-closed, criteria-ticked], verify: all}
  - {from: review, to: done, types: [task], rules: [children-closed]}
  - {from: in-progress, to: done, types: [task], rules: [children-closed]}
  - {from: review, to: in-progress, effects: [send-back], rules: [reason-given, not-blocked, task-after]}
  - {from: validating, to: in-progress, effects: [send-back], rules: [reason-given, not-blocked, task-after]}
  - {from: validating, to: review, types: [epic, story], rules: [reason-given]}
  - {from: in-progress, to: ready, rules: [criteria-present, not-draft, after-done]}
  - {from: ready, to: backlog}
  - {from: [backlog, ready, in-progress], to: cancelled, effects: [cancel], rules: [reason-given]}
  - {from: [review, validating], to: cancelled, by: [cascade], effects: [cancel], rules: [reason-given]}
  - {from: cancelled, to: backlog, effects: [reopen], rules: [parent-open]}
---

# Board
`

// S-1012 criterion 2, ADR-0394 § Decision 2: the validating lane's landing
// takes its state job's verification: with the story in the lane, the job
// its latest, of its entry, and passed, its branch at the job's head, and
// main where the job verified it or moved only by paths the gate passes
// over, nothing blocks it and the job's head is the commit verified, for the
// operator and for the orchestrator alike, with no verify_behind_main. Each
// condition that fails is a blocker naming it, for the orchestrator an
// unverified commit in place of --verified's check.
func TestALaneLandingTakesItsStateJobsVerification(t *testing.T) {
	at := time.Date(2026, 12, 18, 20, 0, 0, 0, time.UTC)
	entry := at.Add(time.Hour)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo, s, answers, diff, report := behindMainFixture(t, at)
	w, p := workflow.Parse("design/workflows/board.md", laneBoard)
	if p != nil {
		t.Fatalf("the lane's workflow does not parse: %s", p)
	}
	repo.Workflow = &w
	if _, err := repo.Transition(s, "validating", "flai", "", entry); err != nil {
		t.Fatal(err)
	}
	report(true, []string{"flai/internal/guard/roles_test.go"})
	git := answers
	notMoved := "merge-base --is-ancestor refs/heads/main " + forgeHead
	git[notMoved] = ""
	const job = "S-0001-20261218T210500Z"
	passed := func() closeout.Job {
		code := 0
		return closeout.Job{ID: job, Story: s.ID, Kind: closeout.KindState, By: "flai", State: "validating", Entry: entry,
			Started: entry.Add(5 * time.Minute), Ended: entry.Add(20 * time.Minute), ExitCode: &code, Head: forgeOther, Commit: forgeHead,
			Verdict: closeout.VerdictPassed, Outcome: closeout.OutcomeStayedInState}
	}
	dir := closeout.Dir(repo.CacheDir())
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(j closeout.Job) {
		t.Helper()
		if err := closeout.WriteJob(dir, j); err != nil {
			t.Fatal(err)
		}
	}
	unverified := func(res *Acceptance) []string {
		var out []string
		for _, b := range res.OrchestratorBlockers {
			if b.Code == BlockUnverified {
				out = append(out, b.Message)
			}
		}
		return out
	}
	lands := func(name string) {
		t.Helper()
		res, err := AcceptWith(git, repo, s, "alex", at, log, AcceptOptions{Lane: job})
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Blockers) != 0 || res.Verified != forgeHead || res.Lane != job || res.VerifyBehindMainBlocker != nil || res.QueueTiersBlocker != nil {
			t.Errorf("%s: the lane's landing is verified at its job's head: %q, verified %q, lane %q, %+v", name, res.Blockers, res.Verified, res.Lane, res.VerifyBehindMainBlocker)
		}
		res, err = AcceptWith(git, repo, s, "orchestrator", at, log, AcceptOptions{Orchestrator: true, Lane: job})
		if err != nil {
			t.Fatal(err)
		}
		if got := unverified(res); len(got) != 0 || res.Verified != forgeHead {
			t.Errorf("%s: the orchestrator's landing takes the job's verification, not --verified's: %q, verified %q", name, got, res.Verified)
		}
	}
	refused := func(name, want string) {
		t.Helper()
		res, err := AcceptWith(git, repo, s, "alex", at, log, AcceptOptions{Lane: job})
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Blockers) != 1 || !strings.Contains(res.Blockers[0], want) || res.Verified != "" {
			t.Errorf("%s must block the landing naming %q: %q, verified %q", name, want, res.Blockers, res.Verified)
		}
		res, err = AcceptWith(git, repo, s, "orchestrator", at, log, AcceptOptions{Orchestrator: true, Lane: job})
		if err != nil {
			t.Fatal(err)
		}
		if got := unverified(res); len(got) != 1 || !strings.Contains(got[0], want) {
			t.Errorf("%s: the orchestrator's landing is unverified by the lane's reason alone: %q", name, got)
		}
	}

	refused("no state job", s.ID+" has had no state job, so state job "+job+" did not verify it")
	write(passed())
	lands("a passing job, main where it verified the story")
	delete(git, notMoved)
	answers[diff] = "wip/kanban/stories/S-0099.md\nflai/internal/metrics/m.go"
	lands("main moved only by wip paths and paths outside the change set")

	answers[diff] = "flai/internal/roles/conditions.go"
	refused("main moved by a path that sends go-test back", "main moved since state job "+job+" verified "+s.ID+" at abc1234def56 over it: its last flai verify, at abc1234, ran over main at 0123456, and 1 of the 1 path main brought in since overlap its change set and send back go-test")
	delete(answers, diff)
	refused("main whose paths cannot be listed", "cannot list what changed from "+forgeOther+" to main")
	answers[diff] = "flai/internal/metrics/m.go"
	if err := os.Remove(verify.ReportPath(repo, s.ID)); err != nil {
		t.Fatal(err)
	}
	refused("main moved with no passing verify to judge it by", "no passing flai verify of "+s.ID+" says what the job ran")
	git[notMoved] = ""

	for name, c := range map[string]struct {
		edit func(*closeout.Job)
		want string
	}{
		"another job":      {func(j *closeout.Job) { j.ID = "S-0001-20261218T220000Z" }, "state job " + job + " is not " + s.ID + "'s latest: S-0001-20261218T220000Z is"},
		"an earlier entry": {func(j *closeout.Job) { j.Entry = at }, "state job " + job + " ran for " + s.ID + "'s entry into validating at 2026-12-18T20:00:00Z, not for its entry into validating at 2026-12-18T21:00:00Z"},
		"another state":    {func(j *closeout.Job) { j.State = "review" }, "ran for " + s.ID + "'s entry into review"},
		"a running job":    {func(j *closeout.Job) { j.Ended = time.Time{} }, "state job " + job + " of " + s.ID + " has not ended"},
		"a failed job": {func(j *closeout.Job) {
			j.Verdict, j.StoppedAt, j.Outcome = closeout.VerdictStopped, "suite all", closeout.OutcomeSentBack
		}, "state job " + job + " of " + s.ID + " did not pass (stopped at suite all, sent back)"},
		"a job with no head": {func(j *closeout.Job) { j.Commit = "" }, "state job " + job + " kept no head of story/" + s.ID},
		"a moved branch":     {func(j *closeout.Job) { j.Commit = forgeOther }, "story/" + s.ID + " is at abc1234def56, not at 0123456789ab, the head state job " + job + " rebased and verified"},
	} {
		j := passed()
		c.edit(&j)
		write(j)
		refused(name, c.want)
	}
	write(passed())
	lands("the passing job again")

	repo.Workflow = nil
	inReview, err := repo.Get(s.ID)
	if err != nil {
		t.Fatal(err)
	}
	inReview.Status = workitem.Review
	res, err := AcceptWith(git, repo, inReview, "alex", at, log, AcceptOptions{Lane: job})
	if err != nil {
		t.Fatal(err)
	}
	if want := s.ID + " is review, which is not the validating lane, so it cannot land on state job " + job; len(res.Blockers) != 1 || !strings.HasPrefix(res.Blockers[0], want) {
		t.Errorf("a story in a workflow with no lane must not land with --lane, naming %q: %q", want, res.Blockers)
	}
}

// ADR-0394 choice 4, ADR-0106, ADR-0301 §7: a story whose branch changes the
// workflow file lands from the lane only on the operator's approval: the
// orchestrator's landing has the workflow file among its own blockers, and
// an approver who is not its operator is refused, naming it.
func TestALaneLandingOfAStoryOnlyTheOperatorAcceptsNeedsTheOperator(t *testing.T) {
	at := time.Date(2026, 12, 18, 20, 0, 0, 0, time.UTC)
	repo, s := forgeRepo(t, "local", at)
	opts := AcceptOptions{Lane: "S-0001-20261218T210500Z"}
	res := &Acceptance{ID: s.ID, Branch: "story/" + s.ID, WorkflowFile: "design/workflows/board.md"}
	operatorOnly(repo, s, "alex", opts, res)
	if len(res.Blockers) != 0 || res.OperatorOnly == "" {
		t.Errorf("the operator's approval lands it: %q %q", res.Blockers, res.OperatorOnly)
	}
	res.Blockers = nil
	operatorOnly(repo, s, "bot", opts, res)
	if len(res.Blockers) != 1 || !strings.Contains(res.Blockers[0], "only the operator (alex) accepts "+s.ID+", not bot: its branch changes the workflow file") {
		t.Errorf("an approver who is not the operator is refused: %q", res.Blockers)
	}
	opts.Orchestrator = true
	blockers, _ := orchestratorBlockers(noGit{}, repo, s, opts, nil, "design/workflows/board.md", "", nil)
	if !slices.ContainsFunc(blockers, func(b Blocker) bool { return b.Code == BlockWorkflowFile }) {
		t.Errorf("the orchestrator's approval does not land it: %+v", blockers)
	}
}

// ADR-0399, S-1026: the operator's acceptance of a story waiting in the state
// before the validating lane is previewed as its approval: it names the lane,
// and neither the kluster gate, a main that outran the verify, nor a verify
// not finished holds it, since the lane settles those. A verify that failed
// and a pull flai queue hold holds do. The orchestrator's preview keeps the
// kluster gate and names no approval, and without Approval the story is
// refused, as a landing.
func TestTheOperatorsApprovalIsHeldByNothingTheLaneSettles(t *testing.T) {
	at := time.Date(2026, 12, 21, 8, 0, 0, 0, time.UTC)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo, s, answers, _, report := behindMainFixture(t, at)
	w, p := workflow.Parse("design/workflows/board.md", laneBoard)
	if p != nil {
		t.Fatalf("the lane's workflow does not parse: %s", p)
	}
	repo.Workflow = &w
	repo.Manifest.Kluster = &manifest.Kluster{Config: "kluster.yaml"}
	git := headsGit{withGit{answers}, "refs/heads/story/" + s.ID + "\t\t\t\tcommit\t" + forgeHead + "\nrefs/heads/main\t*\t\t\tcommit\t" + forgeOther}
	accept := func(opts AcceptOptions) *Acceptance {
		t.Helper()
		opts.KlusterOn, opts.ChecksOn = true, true
		res, err := AcceptWith(git, repo, s, "alex", at, log, opts)
		if err != nil {
			t.Fatal(err)
		}
		// what the scripted git does not answer holds any acceptance
		res.Blockers = slices.DeleteFunc(res.Blockers, func(b string) bool {
			return strings.Contains(b, "no answer") || strings.HasPrefix(b, "git has no committer identity")
		})
		return res
	}
	approval := AcceptOptions{Approval: true}

	// passed at the head, over a main that has since changed what it tested
	report(true, []string{"flai/internal/guard/roles_test.go"})
	if res := accept(approval); len(res.Blockers) != 0 || res.Approves != "validating" || len(res.ApprovalWaits) != 0 || res.KlusterBlocker != nil || res.VerifyBehindMainBlocker != nil || res.Resolvable {
		t.Errorf("an approval the lane verifies must not be held: %q, approves %q, waits %q", res.Blockers, res.Approves, res.ApprovalWaits)
	}
	if res := accept(AcceptOptions{Approval: true, Orchestrator: true}); res.KlusterBlocker == nil || res.Approves != "" {
		t.Errorf("the orchestrator's approval keeps its acceptance's conditions: %+v, approves %q", res.KlusterBlocker, res.Approves)
	}
	if _, err := AcceptWith(git, repo, s, "alex", at, log, AcceptOptions{}); err == nil || !strings.Contains(err.Error(), "a story is accepted from validating") {
		t.Errorf("without Approval a story in review is refused as a landing: %v", err)
	}

	report(false, nil)
	if res := accept(approval); len(res.Blockers) != 1 || !strings.Contains(res.Blockers[0], "the last flai verify of "+s.ID+" failed") {
		t.Errorf("a failed verify must hold the approval: %q", res.Blockers)
	}
	if err := os.Remove(verify.ReportPath(repo, s.ID)); err != nil {
		t.Fatal(err)
	}
	if res := accept(approval); len(res.Blockers) != 0 || len(res.ApprovalWaits) != 1 || !strings.Contains(res.ApprovalWaits[0], "has no flai verify result") {
		t.Errorf("a verify not run holds no approval, and the lane waits for it: %q, waits %q", res.Blockers, res.ApprovalWaits)
	}

	if _, err := mergequeue.Hold(repo, "alex", at); err != nil {
		t.Fatal(err)
	}
	if res := accept(approval); len(res.Blockers) != 1 || !strings.HasPrefix(res.Blockers[0], "the validating lane's pull is held (flai queue hold by alex)") {
		t.Errorf("a held pull must hold the approval: %q", res.Blockers)
	}
}

// S-1070, ADR-0406: a criterion the operator waived holds neither the
// approval for the validating lane nor the lane's landing, the operator's or
// the orchestrator's; once its waiver ends, both are refused again.
func TestAWaivedCriterionHoldsNeitherTheApprovalNorTheLanesLanding(t *testing.T) {
	at := time.Date(2026, 12, 29, 6, 0, 0, 0, time.UTC)
	entry := at.Add(time.Hour)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo, s, answers, _, report := behindMainFixture(t, at)
	w, p := workflow.Parse("design/workflows/board.md", laneBoard)
	if p != nil {
		t.Fatalf("the lane's workflow does not parse: %s", p)
	}
	repo.Workflow = &w
	report(true, []string{"flai/internal/guard/roles_test.go"})
	answers["merge-base --is-ancestor refs/heads/main "+forgeHead] = ""
	git := headsGit{withGit{answers}, "refs/heads/story/" + s.ID + "\t\t\t\tcommit\t" + forgeHead + "\nrefs/heads/main\t*\t\t\tcommit\t" + forgeOther}
	accept := func(by string, opts AcceptOptions) *Acceptance {
		t.Helper()
		res, err := AcceptWith(git, repo, s, by, at, log, opts)
		if err != nil {
			t.Fatal(err)
		}
		// what the scripted git does not answer holds any acceptance
		res.Blockers = slices.DeleteFunc(res.Blockers, func(b string) bool {
			return strings.Contains(b, "no answer") || strings.HasPrefix(b, "git has no committer identity")
		})
		return res
	}
	waived := func(on bool) {
		t.Helper()
		s.Waivers = nil
		if on {
			s.Waivers = []workitem.Waiver{{Criterion: "gated", Reason: "only the host shows it", By: "alex", At: at.Format(workitem.TimeFormat)}}
		}
		if err := repo.Save(s); err != nil {
			t.Fatal(err)
		}
	}
	unticked := func(res *Acceptance) bool {
		return slices.ContainsFunc(res.OrchestratorBlockers, func(b Blocker) bool { return b.Code == BlockCriterionUnticked })
	}
	s.Body = strings.Replace(s.Body, "- [x] gated", "- [ ] gated", 1)
	held := []string{s.ID + " has unchecked acceptance criteria"}

	approval := AcceptOptions{Approval: true}
	waived(false)
	if res := accept("alex", approval); len(res.Blockers) != 1 || !strings.Contains(res.Blockers[0], "acceptance criterion 1 is neither ticked nor waived") {
		t.Errorf("a criterion neither ticked nor waived must hold the approval, and once: %q", res.Blockers)
	}
	waived(true)
	if res := accept("alex", approval); len(res.Blockers) != 0 || res.Approves != "validating" {
		t.Errorf("a waived criterion must not hold the approval: %q, approves %q", res.Blockers, res.Approves)
	}

	if _, err := repo.Transition(s, "validating", "flai", "", entry); err != nil {
		t.Fatal(err)
	}
	const job = "S-0001-20261229T070500Z"
	code := 0
	dir := closeout.Dir(repo.CacheDir())
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := closeout.WriteJob(dir, closeout.Job{ID: job, Story: s.ID, Kind: closeout.KindState, By: "flai", State: "validating", Entry: entry,
		Started: entry.Add(5 * time.Minute), Ended: entry.Add(20 * time.Minute), ExitCode: &code, Head: forgeOther, Commit: forgeHead,
		Verdict: closeout.VerdictPassed, Outcome: closeout.OutcomeStayedInState}); err != nil {
		t.Fatal(err)
	}
	if res := accept("alex", AcceptOptions{Lane: job}); len(res.Blockers) != 0 || res.Verified != forgeHead {
		t.Errorf("a waived criterion must not hold the lane's landing: %q, verified %q", res.Blockers, res.Verified)
	}
	if res := accept("orchestrator", AcceptOptions{Orchestrator: true, Lane: job}); unticked(res) {
		t.Errorf("a waived criterion must not hold the orchestrator's landing: %+v", res.OrchestratorBlockers)
	}
	waived(false)
	if res := accept("alex", AcceptOptions{Lane: job}); !slices.Equal(res.Blockers, held) {
		t.Errorf("a waiver ended in the lane must hold the landing: %q, want %q", res.Blockers, held)
	}
	if res := accept("orchestrator", AcceptOptions{Orchestrator: true, Lane: job}); !unticked(res) {
		t.Errorf("a waiver ended in the lane must hold the orchestrator's landing: %+v", res.OrchestratorBlockers)
	}
}

// headsGit is git answered from the map it wraps, with refs for any
// for-each-ref of the branches, as storygit.ReadHeads reads them.
type headsGit struct {
	withGit
	refs string
}

func (g headsGit) Run(dir, name string, args ...string) (string, error) {
	if len(args) > 0 && args[0] == "for-each-ref" {
		return g.refs, nil
	}
	return g.withGit.Run(dir, name, args...)
}

// S-1046 criterion 2, ADR-0402: the dirty_main blocker carries Set the
// changes aside, main.stash of the files the story's change would overwrite
// and no other, under the hold dirty_main for the story; its words keep the
// commands a story's agent runs and name the operator's button by its label
// and how the changes come back. A blocker git cannot read carries none.
func TestTheDirtyMainBlockerCarriesSetTheChangesAsideWithItsPaths(t *testing.T) {
	const id = "S-0001"
	repo := &workitem.Repo{MainRoot: t.TempDir()}
	git := gitAnswers{
		"rev-parse --abbrev-ref HEAD": "main",
		"-c core.quotePath=false diff --name-only --no-renames main...story/" + id: "docs/b.md\ncli/feature.go\nother.go",
	}
	b, acts := dirtyMainBlocker(git, repo, id, []string{"untouched.go", "docs/b.md", "cli/feature.go"})
	paths := []string{"cli/feature.go", "docs/b.md"}
	if b == nil || b.Code != BlockDirtyMain || b.Message != DirtyMainMessage(id, paths) {
		t.Fatalf("blocker %+v, want %s on %v", b, BlockDirtyMain, paths)
	}
	if len(acts) != 1 {
		t.Fatalf("the blocker carries %+v, want Set the changes aside alone", acts)
	}
	a := acts[0]
	if a.Method != "main.stash" || !reflect.DeepEqual(a.Params["paths"], []any{"cli/feature.go", "docs/b.md"}) || a.Params["hold"] != "dirty_main" || a.Params["story"] != id ||
		a.Label != "Set the changes aside" || a.Follow.Kind != actions.FollowRun || a.Confirm == "" {
		t.Errorf("the action is %+v, want main.stash of the two paths for the dirty_main hold of %s, labelled Set the changes aside, asked first and followed as a run", a, id)
	}
	for _, want := range []string{"cli/feature.go, docs/b.md", "git stash push -- cli/feature.go docs/b.md", "the operator's Set the changes aside", "a stash named for this hold", "git stash apply or the operator's Restore the changes on the page Ops › Main checkout", "(ADR-0248)"} {
		if !strings.Contains(b.Message, want) {
			t.Errorf("the blocker does not say %q: %s", want, b.Message)
		}
	}

	delete(git, "-c core.quotePath=false diff --name-only --no-renames main...story/"+id)
	if b, acts := dirtyMainBlocker(git, repo, id, []string{"cli/feature.go"}); b == nil || b.Code != BlockDirtyMain || len(acts) != 0 {
		t.Errorf("a diff git cannot read is the blocker with no action: %+v %+v", b, acts)
	}
	if b, acts := dirtyMainBlocker(git, repo, id, nil); b != nil || acts != nil {
		t.Errorf("a clean main checkout holds nothing: %+v %+v", b, acts)
	}
}
