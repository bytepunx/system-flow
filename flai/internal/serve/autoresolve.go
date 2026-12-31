package serve

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/preview"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Rebase and resolve on its own (S-0867, S-1010, ADR-0395, ADR-0401 §1):
// flai serve's verify pass looks, every autoResolveEvery, for each story
// waiting before the validating lane, in a state workflow.BeforeLane gives,
// review with the baseline and with the lane alike, whose branch lacks
// commits of the main branch that its acceptance would stop on, and asks for
// its rebase and resolve as the operator's button does, by flai, so that
// nobody has to. It judges them by the acceptance's own gate,
// verify_behind_main (verify.BehindMainWhen), over the same paths, leave-outs
// of flai's folders (ADR-0342 §4), and overlap (ADR-0303): it asks when main
// brought in a path the branch changes too, so that its rebase could stop, or
// when the gate would list verify_behind_main in the preview of the
// operator's acceptance, which it does not while that acceptance would
// enqueue the story (ADR-0308); a digest entry, an issue, or a package the
// story neither changes nor imports asks for nothing. A story with no passing
// flai verify, which the gate cannot judge, is asked for when main brought in
// a path outside flai's folders, or one under them its branch changes too
// (ADR-0135). It asks once for each head of the main branch: a job that
// passed, stopped, or failed is not asked again until the main branch moves,
// or the story leaves that state and comes back. A story in the validating
// lane is left to the lane's state job and is not asked for; with the lane, a
// story's approval, its place in the merge queue's list, skips nothing
// (ADR-0401 §1, which supersedes ADR-0394 choice 8(a)). A story a thread on
// it or one of its tasks holds, as an acceptance judges it, is not asked for
// until the thread is resolved, and then once at the main branch's head
// (ADR-0376): it waits on the operator's answer, not on a rebase. The job
// tells the dashboard as it starts, moves from its rebase to its close-out,
// and ends, with a resolve notification, so that a page showing the story
// reads it again.

const (
	// autoResolveEvery is how often the verify pass looks for a story
	// waiting before the validating lane behind the main branch.
	autoResolveEvery = 30 * time.Second
	// autoResolveBy is who the rebase and resolve flai serve asks for on its
	// own is asked by.
	autoResolveBy = storygit.SentBackAuthor
	// autoResolveAsked is the journal outcome of a rebase and resolve flai
	// serve asked for on its own, under resolveMethod.
	autoResolveAsked = "asked"
	// ResolveChanged is the notification flai serve sends a dashboard when a
	// story's rebase and resolve job starts its rebase, starts its close-out,
	// or ends, or a state's runs job that runs something starts (ADR-0355),
	// with the project, the story, and the step: rebase, close-out, ended,
	// which carries the job's verdict and, when it has one, its outcome, or
	// state.
	ResolveChanged = "resolve"
	// resolveEnded is the step of the notification of a rebase and resolve
	// job's end.
	resolveEnded = "ended"
	// resolveState is the step of the notification of a state job's start.
	resolveState = "state"
)

// autoResolve is what the verify pass's look for stories behind the main
// branch keeps between looks; only the loop of the looks reads and writes it.
type autoResolve struct {
	every time.Duration
	// at is when it last looked.
	at time.Time
	// asked is the head of the main branch each story waiting before the
	// validating lane was asked for at, by story.
	asked map[string]string
	// seen is the head of the main branch mainMoved last read.
	seen string
}

// mainMoved reports whether the main branch's head moved since it last
// looked, the first look included, so that the look asks the rebases a
// landing calls for before the lane pulls a story it overlaps (ADR-0401 §1).
// A head it cannot read is no move.
func (p *verifyPass) mainMoved() bool {
	_, head, err := mainHead(gitOf(p.o), p.e.Root)
	if err != nil || head == p.auto.seen {
		return false
	}
	p.auto.seen = head
	return true
}

// lookBehind writes a rebase and resolve request by flai for each story
// waiting before the validating lane, in a state the project's workflow's
// BeforeLane gives, review with the baseline and with the lane alike
// (ADR-0401 §1), whose branch lacks commits of the main branch that
// behindMain says its acceptance would stop on (S-1010), unless the story was
// asked for at the main branch's head already, a job of it runs, a request of
// it waits, is held, or is being answered, a thread on it or one of its tasks
// is not resolved or cannot be read (ADR-0376), or it has no worktree or a
// rebase waits in it;
// in a project without the lane, unless the merge queue enqueued it or its
// batch holds it (ADR-0395 §2), where with the lane the enqueue is the
// story's approval and skips nothing; and none at all while an upgrade waits
// on the drain. A story in the lane is not asked for. A skip records no head,
// so a story a thread held is asked once at main's head when the thread is
// resolved. It forgets the heads it asked stories no longer in such a state
// at.
func (p *verifyPass) lookBehind(ctx context.Context) {
	if _, holding := p.drain.holding(); holding {
		return
	}
	repo, err := openRepo(p.o, p.e.Root)
	if err != nil {
		return
	}
	items, err := repo.List(false)
	if err != nil {
		p.o.Logger.Warn("stories behind the main branch not looked for", "component", "serve", "root", p.e.Root, "err", err.Error())
		return
	}
	flow := repo.Flow()
	var waiting []string
	for _, it := range items {
		if it.Type == workitem.Story && flow.WaitsBeforeLane(it.Type, it.Status) {
			waiting = append(waiting, it.ID)
		}
	}
	for story := range p.auto.asked {
		if !slices.Contains(waiting, story) {
			delete(p.auto.asked, story)
		}
	}
	if len(waiting) == 0 {
		return
	}
	// with the lane the merge queue's list holds the stories' approvals, not
	// a batch's (ADR-0394 §1), so it skips nothing (ADR-0401 §1)
	_, lane := flow.Lane(workitem.Story)
	git := gitOf(p.o)
	base, head, err := mainHead(git, p.e.Root)
	if err != nil {
		p.o.Logger.Warn("stories behind the main branch not looked for", "component", "serve", "root", p.e.Root, "err", err.Error())
		return
	}
	queue, err := mergequeue.ReadState(repo.CacheDir())
	if err != nil {
		p.o.Logger.Warn("stories behind the main branch not looked for", "component", "serve", "root", p.e.Root, "err", err.Error())
		return
	}
	dir := p.dir()
	batches := queueBatches(p.o, p.e, repo.Manifest, repo.Flow())
	// the operator's acceptance enqueues a story while the queue batches and
	// is not held, as preview.AcceptOptions.Enqueues reads it
	look := behindLook{base: base, batches: batches, enqueues: batches && !queue.Held}
	for _, story := range waiting {
		if ctx.Err() != nil {
			return
		}
		if p.auto.asked[story] == head || p.busy(story) || requestWaits(dir, story) {
			continue
		}
		if _, enqueued := queue.EnqueuedAs(story); !lane && (enqueued || queue.HoldsStory(story)) {
			continue
		}
		if p.threadHolds(repo, story, items) {
			continue
		}
		if why, behind := p.behindMain(repo, git, story, look); behind {
			p.askBehind(dir, story, head, why)
		}
	}
}

// threadHolds reports whether a thread on story or one of its tasks among
// items is open or answered, not resolved, by the rule the acceptance
// preview's step 4 judges it by, the orchestrator's own thread included
// (ADR-0376); and true, with a warning logged, when a thread cannot be read.
func (p *verifyPass) threadHolds(repo *workitem.Repo, story string, items []*workitem.Item) bool {
	open, errs := preview.OpenThreads(repo, story, items)
	if err := errors.Join(errs...); err != nil {
		p.o.Logger.Warn("story's threads not read, so its rebase and resolve not asked", "component", "serve", "root", p.e.Root, "story", story, "err", err.Error())
		return true
	}
	return len(open) > 0
}

// mainHead is the main checkout at root's branch and the commit it is at.
func mainHead(git execx.Runner, root string) (string, string, error) {
	base, err := storygit.MainBranch(git, root)
	if err != nil {
		return "", "", fmt.Errorf("read the main checkout's branch at %s: %w", root, err)
	}
	base = strings.TrimSpace(base)
	head, err := git.Run(root, "git", "rev-parse", "--verify", "--quiet", base+"^{commit}")
	if err != nil {
		return "", "", fmt.Errorf("read the commit %s is at in %s: %w", base, root, err)
	}
	return base, strings.TrimSpace(head), nil
}

// requestWaits reports whether a request of story waits in dir, the jobs
// folder, to be taken, or is held until an upgrade's restart. A taken one is
// not, since nothing removes what the pass took for a request no agent waits
// on: the pass's claim on its story tells that it is being answered (busy).
func requestWaits(dir, story string) bool {
	for _, suffix := range []string{closeout.RequestSuffix, closeout.HeldSuffix} {
		if _, err := os.Stat(closeout.File(dir, story, suffix)); err == nil {
			return true
		}
	}
	return false
}

// behindLook is what one look for stories behind the main branch judges
// every story waiting before the validating lane by.
type behindLook struct {
	// base is the main branch.
	base string
	// batches says the merge queue can batch, as the acceptance's gate reads
	// it (queueBatches).
	batches bool
	// enqueues says the operator's acceptance would enqueue a story, the queue
	// batching and not held, so that its preview lists no verify_behind_main
	// (ADR-0308).
	enqueues bool
}

// behindMain says why story's branch must be rebased onto look's main branch,
// and true, when its worktree lacks commits of it that its acceptance would
// stop on (S-1010): those the acceptance's verify_behind_main judges by the
// story's last passing flai verify, through gateAsks, or, with none to judge
// them by, those foldersAsk names (ADR-0135, ADR-0342 §4). It answers false
// for a story with no worktree, one whose worktree's git files a container
// redirected, one with a rebase waiting in its worktree, one level with the
// main branch, and one git cannot tell of, which it logs.
func (p *verifyPass) behindMain(repo *workitem.Repo, git execx.Runner, story string, look behindLook) (string, bool) {
	warn := func(err error) {
		p.o.Logger.Warn("story's branch not compared with the main branch", "component", "serve", "root", p.e.Root, "story", story, "err", err.Error())
	}
	worktree := repo.WorktreePath(story)
	if info, err := os.Stat(worktree); err != nil || !info.IsDir() {
		return "", false
	}
	// the host's git reads a container story's worktree only where its git
	// files still name the main checkout (ADR-0274)
	if p.containerAgentOf(repo, story) != nil {
		if err := gitPointers(p.e.Root, story, worktree); err != nil {
			warn(err)
			return "", false
		}
	}
	if storygit.RebaseInProgress(git, worktree) {
		return "", false
	}
	paths, commits, err := verify.BaseChanges(git, worktree, look.base)
	if err != nil {
		warn(err)
		return "", false
	}
	if len(commits) == 0 {
		return "", false
	}
	behind := fmt.Sprintf("%s's branch lacks %d commits of %s", story, len(commits), look.base)
	if len(commits) == 1 {
		behind = fmt.Sprintf("%s's branch lacks 1 commit of %s", story, look.base)
	}
	res := verify.BehindMainWhen(git, repo, story, workitem.AcceptSuites(repo.Flow(), workitem.Story), look.batches)
	// a report that cannot be read is Why without Reported: the gate cannot
	// tell, and never opens unread
	if res.Reported || res.Why != "" {
		return gateAsks(behind, res, look.enqueues)
	}
	folders := storygit.FlaiFolders(repo.Manifest)
	// the branch's own paths are read only when no path outside flai's
	// folders asks already
	var own []string
	if outside := slices.ContainsFunc(paths, func(path string) bool { return !storygit.InFolders(path, folders) }); !outside {
		if own, err = verify.ChangedPaths(git, worktree, look.base); err != nil {
			warn(err)
			return "", false
		}
	}
	return foldersAsk(behind, paths, own, folders)
}

// gateAsks says why a branch behind, as a sentence fragment saying how many
// commits of main it lacks, must be rebased, and true, by res, what the
// acceptance's verify_behind_main finds of its story's last flai verify
// (S-1010): main brought in paths the branch changes too, so that its rebase
// could stop; or, unless the operator's acceptance enqueues the story
// (enqueues), the paths main brought in overlap its change set and send back
// tiers, or the gate cannot tell what they send back. Otherwise false.
func gateAsks(behind string, res verify.BehindMainResult, enqueues bool) (string, bool) {
	switch {
	case len(res.Shared) > 0:
		return fmt.Sprintf("%s, which change paths the branch changes too, so its rebase could stop: %s", behind, workitem.Shorten(res.Shared, 3)), true
	case res.Why == "" || enqueues:
		return "", false
	case len(res.Stale) > 0:
		return fmt.Sprintf("%s, whose paths overlapping its change set send back %s at its acceptance: %s", behind, strings.Join(res.Stale, ", "), workitem.Shorten(res.Overlap, 3)), true
	}
	return fmt.Sprintf("%s, and its acceptance's verify_behind_main cannot tell what they send back: %s", behind, res.Why), true
}

// foldersAsk says why a branch behind, as a sentence fragment saying how many
// commits of main it lacks, must be rebased, and true, for a story with no
// passing flai verify to judge them by, from paths, those main's commits
// change: one outside folders, flai's folders, or one under them that own,
// the paths the branch changes, holds too (ADR-0135, ADR-0342 §4). Otherwise
// false.
func foldersAsk(behind string, paths, own, folders []string) (string, bool) {
	var outside, shared []string
	for _, path := range paths {
		switch {
		case !storygit.InFolders(path, folders):
			outside = append(outside, path)
		case slices.Contains(own, path):
			shared = append(shared, path)
		}
	}
	behind += " and has no passing flai verify to judge them by"
	if len(outside) > 0 {
		return fmt.Sprintf("%s, and they change paths outside flai's folders: %s", behind, workitem.Shorten(outside, 3)), true
	}
	if len(shared) > 0 {
		return fmt.Sprintf("%s, and they change paths under flai's folders the branch changes too: %s", behind, workitem.Shorten(shared, 3)), true
	}
	return "", false
}

// askBehind writes story's rebase and resolve request by flai in dir, the
// jobs folder, for takeRequests to take, remembers that it asked at head, and
// journals why it asked. Requests are taken beside this look, which read git
// since it found nothing else had the story, so it claims the story and asks
// again whether something has (underway): a job of it that runs, or a request
// of it waiting, held, or being answered, wins, and the story is looked at
// again at the next look.
func (p *verifyPass) askBehind(dir, story, head, why string) {
	left := func(reason string) {
		p.o.Logger.Info("rebase and resolve not asked for, as something else has the story", "component", "serve", "root", p.e.Root, "story", story, "reason", reason)
	}
	if !p.claim(story, claimBehind) {
		left(claimRequest)
		return
	}
	defer p.unclaim(story)
	if has := p.underway(story); has != "" {
		left(has)
		return
	}
	now := p.o.Now().UTC()
	req := closeout.Request{Story: story, Kind: closeout.KindResolve, By: autoResolveBy, At: now}
	err := os.MkdirAll(dir, 0o755)
	if err == nil {
		err = writeNewRequest(dir, req)
	}
	switch {
	case errors.Is(err, fs.ErrExist):
		left(requestUnderway)
		return
	case err != nil:
		p.o.Logger.Warn("rebase and resolve not asked", "component", "serve", "root", p.e.Root, "story", story, "err", err.Error())
		return
	}
	p.auto.asked[story] = head
	p.journal(hostapi.Entry{At: now.Format(time.RFC3339), Method: resolveMethod, By: autoResolveBy, Outcome: autoResolveAsked,
		Detail: fmt.Sprintf("%s, so flai serve asked for its rebase and resolve at %s", why, short(head))})
	p.o.Logger.Info("rebase and resolve asked", "component", "serve", "root", p.e.Root, "story", story, "main_head", head, "reason", why)
}

// tellResolve tells the dashboard that story's rebase and resolve job is at
// step: closeout.StepRebase as it starts, closeout.StepCloseOut as its
// close-out starts, or resolveEnded, with job, once it ended; or, at
// resolveState, that story's state job started. Nothing is told without a
// dashboard to tell.
func (p *verifyPass) tellResolve(story, step string, job *closeout.Job) {
	if p.notify == nil {
		return
	}
	params := map[string]string{"project": p.e.Key, "story": story, "step": step}
	if job != nil {
		params["verdict"] = job.Verdict
		if job.Outcome != "" {
			params["outcome"] = job.Outcome
		}
	}
	p.notify(ResolveChanged, params)
}
