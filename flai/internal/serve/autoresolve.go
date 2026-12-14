package serve

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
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

// Rebase and resolve on its own (S-0867): flai serve's verify pass looks,
// every autoResolveEvery, for each story in review whose branch lacks commits
// of the main branch that its close-out's sync step would stop on, those that
// change paths outside the wip folder or wip paths the branch changes too
// (ADR-0135), and asks for its rebase and resolve as the operator's button
// does, by flai, so that nobody has to. It asks once for each head of the
// main branch: a job that passed, stopped, or failed is not asked again until
// the main branch moves, or the story leaves review and comes back. A story
// a thread on it or one of its tasks holds, as an acceptance judges it, is
// not asked for until the thread is resolved, and then once at the main
// branch's head (ADR-0376): it waits on the operator's answer, not on a
// rebase. The job tells the dashboard as it starts, moves from its rebase to
// its close-out, and ends, with a resolve notification, so that a page
// showing the story reads it again.

const (
	// autoResolveEvery is how often the verify pass looks for a story in
	// review behind the main branch.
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
// branch keeps between looks; only the pass's own loop reads and writes it.
type autoResolve struct {
	every time.Duration
	// at is when it last looked.
	at time.Time
	// asked is the head of the main branch each story in review was asked
	// for at, by story.
	asked map[string]string
}

// lookBehind writes a rebase and resolve request by flai for each story in
// review whose branch lacks commits of the main branch outside the wip
// folder, or in wip paths the branch changes too, unless the story was asked
// for at the main branch's head already, a job of it runs, a request of it
// waits or is held, the merge queue holds it, a thread on it or one of its
// tasks is not resolved or cannot be read (ADR-0376), or it has no worktree
// or a rebase waits in it; and none at all while an upgrade waits on the
// drain. A skip records no head, so a story a thread held is asked once at
// main's head when the thread is resolved. It forgets the heads it asked
// stories no longer in review at.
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
	var review []string
	for _, it := range items {
		if it.Type == workitem.Story && it.Status == workitem.Review {
			review = append(review, it.ID)
		}
	}
	for story := range p.auto.asked {
		if !slices.Contains(review, story) {
			delete(p.auto.asked, story)
		}
	}
	if len(review) == 0 {
		return
	}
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
	for _, story := range review {
		if ctx.Err() != nil {
			return
		}
		if p.auto.asked[story] == head || p.busy(story) || requestWaits(dir, story) {
			continue
		}
		if _, enqueued := queue.EnqueuedAs(story); enqueued || queue.HoldsStory(story) {
			continue
		}
		if p.threadHolds(repo, story, items) {
			continue
		}
		if why, behind := p.behindMain(repo, git, story, base); behind {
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
// not: the pass answers what it takes in the same look, and nothing removes
// what it took for a request no agent waits on.
func requestWaits(dir, story string) bool {
	for _, suffix := range []string{closeout.RequestSuffix, closeout.HeldSuffix} {
		if _, err := os.Stat(closeout.File(dir, story, suffix)); err == nil {
			return true
		}
	}
	return false
}

// behindMain says why story's branch must be rebased onto base, the main
// branch, and true, as its close-out's sync step judges it (ADR-0135): its
// worktree lacks commits of base that change paths outside the wip folder,
// or wip paths the branch changes too. It answers false for a story with no
// worktree, one whose worktree's git files a container redirected, one with a
// rebase waiting in its worktree, and one git cannot tell of, which it logs.
func (p *verifyPass) behindMain(repo *workitem.Repo, git execx.Runner, story, base string) (string, bool) {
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
	paths, commits, err := verify.BaseChanges(git, worktree, base)
	if err != nil {
		warn(err)
		return "", false
	}
	if len(commits) == 0 {
		return "", false
	}
	wip, err := wipPrefix(repo)
	if err != nil {
		warn(err)
		return "", false
	}
	behind := fmt.Sprintf("%s's branch lacks %d commits of %s", story, len(commits), base)
	if len(commits) == 1 {
		behind = fmt.Sprintf("%s's branch lacks 1 commit of %s", story, base)
	}
	var outside, under []string
	for _, path := range paths {
		if strings.HasPrefix(path, wip) {
			under = append(under, path)
		} else {
			outside = append(outside, path)
		}
	}
	if len(outside) > 0 {
		return fmt.Sprintf("%s, which change paths outside %s: %s", behind, wip, workitem.Shorten(outside, 3)), true
	}
	own, err := verify.ChangedPaths(git, worktree, base)
	if err != nil {
		warn(err)
		return "", false
	}
	shared := slices.DeleteFunc(under, func(path string) bool { return !slices.Contains(own, path) })
	if len(shared) > 0 {
		return fmt.Sprintf("%s, which change %s paths the branch changes too: %s", behind, wip, workitem.Shorten(shared, 3)), true
	}
	return "", false
}

// wipPrefix is the manifest's wip folder relative to the main checkout, with
// a trailing slash, as git names the paths under it.
func wipPrefix(repo *workitem.Repo) (string, error) {
	root := repo.MainRoot
	if root == "" {
		root = repo.Root
	}
	wip, err := filepath.Rel(root, repo.WipDir())
	if err != nil {
		return "", fmt.Errorf("tell which paths are under the wip folder %s: %w; check the layout in the project's manifest", repo.WipDir(), err)
	}
	return filepath.ToSlash(wip) + "/", nil
}

// askBehind writes story's rebase and resolve request by flai in dir, the
// jobs folder, for this look to take, remembers that it asked at head, and
// journals why it asked. A request written there meanwhile wins, and the
// story is looked at again at the next look.
func (p *verifyPass) askBehind(dir, story, head, why string) {
	now := p.o.Now().UTC()
	req := closeout.Request{Story: story, Kind: closeout.KindResolve, By: autoResolveBy, At: now}
	err := os.MkdirAll(dir, 0o755)
	if err == nil {
		err = writeNewRequest(dir, req)
	}
	switch {
	case errors.Is(err, fs.ErrExist):
		p.o.Logger.Info("rebase and resolve not asked for a request waiting", "component", "serve", "root", p.e.Root, "story", story)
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
