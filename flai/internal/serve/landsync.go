package serve

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/itemedit"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/upgrade"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Sync on a landing (ADR-0401 §4): at each head of the main branch, flai
// serve syncs each story in progress, a story in a state of the workflow's
// active kind, whose branch main's new paths overlap, judged as lookBehind
// judges a story in review: by verify.BehindMainWhen over its last passing
// flai verify, or, with none, as most stories in progress have, only when
// main brought in a path its branch changes too. It syncs a story only while
// its worktree has no uncommitted changes, no job of flai serve's runs for it
// or is asked for, and no rebase waits there: it runs this flai's flai stream
// sync S-nnnn in the worktree, as flai, once per story per head of main. A
// sync that stops on conflicts is aborted, and the rebase merge the sync
// recorded for the merger, while it can run, is finished as aborted, so that
// no rebase waits under a working agent: the agent's next task_done or flai
// stream sync meets the same stop and hands it to the merger or keeps it. A
// sync git stops with no path in conflict is aborted the same way, and its
// notice gives what git said, as the sync's report gives it. An edit its
// agent made while the sync ran is kept across the abort (landsync_edits.go,
// ADR-0428 §5). A story not synced is synced at its agent's next sync, as
// before. Either way its agent is told by a sync notice in its inbox
// (itemedit.SyncNotice), beside the overlapped change: what landed, main's
// head, the stories its commits name, and the paths that overlap the story,
// and what the sync did.
// Each sync and each story left alone is journalled under landSyncMethod.
//
// It runs as a pass of its own beside the verify pass, every autoResolveEvery,
// so that a sync, which may take seconds, holds up none of the verify pass's
// looks; it reads the verify pass's jobs and the upgrade's drain, and a sync
// counts in that drain, so that an upgrade waits for it and none starts while
// an upgrade waits. A sync is never cut short: flai serve stopping waits for
// it, as a rebase cut short would leave the worktree mid-rebase.

const (
	// landSyncMethod is the journal method of a story in progress flai serve
	// synced, or left alone, as main's head moved by paths its branch
	// changes.
	landSyncMethod = "stream.synced"
	// landSyncBy is who flai serve's sync of a story in progress runs as.
	landSyncBy = storygit.SentBackAuthor
)

// landSyncPass is the pass that syncs the stories in progress main's moves
// overlap, for one served project.
type landSyncPass struct {
	p     *verifyPass
	every time.Duration
	// at is the head of the main branch each story in progress was synced,
	// or told it was not, at, by story; only the pass's own loop reads and
	// writes it.
	at map[string]string
}

// newLandSync is the pass beside the verify pass p.
func newLandSync(p *verifyPass) *landSyncPass {
	return &landSyncPass{p: p, every: autoResolveEvery, at: map[string]string{}}
}

// start looks now and then every s.every in the background until ctx ends,
// in the verify pass's group, so that flai serve waits for a sync running.
func (s *landSyncPass) start(ctx context.Context) {
	s.p.wg.Add(1)
	go func() {
		defer s.p.wg.Done()
		for {
			s.look(ctx)
			select {
			case <-ctx.Done():
				return
			case <-time.After(s.every):
			}
		}
	}()
}

// landSyncOverlap is what main's move since a story's branch left it brought
// in that overlaps the story.
type landSyncOverlap struct {
	paths  []string // the paths that overlap the story
	landed []string // the stories main's commits the branch lacks name
	why    string   // why the story must be synced, for the journal
}

// look syncs, or tells why it did not, each story in progress whose branch
// main's head overlaps, once per story per head; none at all while an
// upgrade waits on the drain. It forgets the heads of stories no longer in
// progress, so that one that comes back is looked at afresh.
func (s *landSyncPass) look(ctx context.Context) {
	p := s.p
	if _, holding := p.drain.holding(); holding {
		return
	}
	repo, err := openRepo(p.o, p.e.Root)
	if err != nil {
		return
	}
	items, err := repo.List(false)
	if err != nil {
		p.o.Logger.Warn("stories in progress not synced with the main branch", "component", "serve", "root", p.e.Root, "err", err.Error())
		return
	}
	flow := repo.Flow()
	var active []*workitem.Item
	for _, it := range items {
		if it.Type == workitem.Story && isActive(flow, it.Status) {
			active = append(active, it)
		}
	}
	for story := range s.at {
		if !slices.ContainsFunc(active, func(it *workitem.Item) bool { return it.ID == story }) {
			delete(s.at, story)
		}
	}
	if len(active) == 0 {
		return
	}
	git := gitOf(p.o)
	base, head, err := mainHead(git, p.e.Root)
	if err != nil {
		p.o.Logger.Warn("stories in progress not synced with the main branch", "component", "serve", "root", p.e.Root, "err", err.Error())
		return
	}
	queue, err := mergequeue.ReadState(repo.CacheDir())
	if err != nil {
		p.o.Logger.Warn("stories in progress not synced with the main branch", "component", "serve", "root", p.e.Root, "err", err.Error())
		return
	}
	batches := queueBatches(p.o, p.e, repo.Manifest, flow)
	look := behindLook{base: base, batches: batches, enqueues: batches && !queue.Held}
	for _, it := range active {
		if ctx.Err() != nil {
			return
		}
		if s.at[it.ID] == head {
			continue
		}
		worktree := repo.WorktreePath(it.ID)
		if info, err := os.Stat(worktree); err != nil || !info.IsDir() {
			continue
		}
		container := p.containerAgentOf(repo, it.ID) != nil
		if container {
			// the host's git reads a container story's worktree only where its
			// git files still name the main checkout (ADR-0274)
			if err := gitPointers(p.e.Root, it.ID, worktree); err != nil {
				p.o.Logger.Warn("story in progress not synced with the main branch", "component", "serve", "root", p.e.Root, "story", it.ID, "err", err.Error())
				continue
			}
		}
		ov, overlaps := s.overlap(repo, git, it.ID, look)
		if !overlaps {
			continue
		}
		if !s.sync(ctx, repo, git, it, worktree, base, head, container, ov) {
			return
		}
		s.at[it.ID] = head
	}
}

// overlap says what main brought in since story's branch left it that
// overlaps the story, and true, as verify.BehindMainWhen judges it with the
// story's last passing flai verify (gateAsks), or, with none, when main
// brought in a path the branch changes too. It reads the branch and main by
// their refs in the main checkout, so that a rebase waiting in the worktree,
// which detaches its HEAD, does not hide the overlap. False for a branch
// level with main, and for one git cannot tell of, which it logs.
func (s *landSyncPass) overlap(repo *workitem.Repo, git execx.Runner, story string, look behindLook) (landSyncOverlap, bool) {
	p, root, branch := s.p, s.p.e.Root, storygit.Branch(story)
	warn := func(err error) {
		p.o.Logger.Warn("story in progress not compared with the main branch", "component", "serve", "root", root, "story", story, "err", err.Error())
	}
	brought, err := landSyncPaths(git, root, branch, look.base)
	if err != nil {
		warn(err)
		return landSyncOverlap{}, false
	}
	if len(brought) == 0 {
		return landSyncOverlap{}, false
	}
	behind := fmt.Sprintf("%s brought in %d paths since %s left it", look.base, len(brought), branch)
	var ov landSyncOverlap
	res := verify.BehindMainWhen(git, repo, story, workitem.AcceptSuites(repo.Flow(), workitem.Story), look.batches)
	if res.Reported || res.Why != "" {
		why, asks := gateAsks(behind, res, look.enqueues)
		if !asks {
			return landSyncOverlap{}, false
		}
		ov.why, ov.paths = why, res.Shared
		if len(ov.paths) == 0 {
			ov.paths = res.Overlap
		}
	} else {
		own, err := landSyncPaths(git, root, look.base, branch)
		if err != nil {
			warn(err)
			return landSyncOverlap{}, false
		}
		for _, path := range brought {
			if slices.Contains(own, path) {
				ov.paths = append(ov.paths, path)
			}
		}
		if len(ov.paths) == 0 {
			return landSyncOverlap{}, false
		}
		ov.why = fmt.Sprintf("%s, which change paths the branch changes too: %s", behind, workitem.Shorten(ov.paths, 3))
	}
	ov.landed = landSyncLanded(git, root, branch, look.base)
	return ov, true
}

// landSyncPaths are the paths changed from the merge base of from and to to
// to, read in the checkout at dir, in git's order, a rename as both of its
// paths: what to brought in since from left it.
func landSyncPaths(git execx.Runner, dir, from, to string) ([]string, error) {
	out, err := git.Run(dir, "git", "diff", "--no-renames", "--name-only", "-z", from+"..."+to)
	if err != nil {
		return nil, fmt.Errorf("list what %s brought in since %s left it: %w", to, from, err)
	}
	var paths []string
	for _, path := range strings.Split(out, "\x00") {
		if path = strings.TrimSpace(path); path != "" {
			paths = append(paths, path)
		}
	}
	return paths, nil
}

// landSyncStory is a story's tag in a commit's subject.
var landSyncStory = regexp.MustCompile(`\[(S-[0-9]+)\]`)

// landSyncLanded are the stories the subjects of main's commits branch lacks
// name, newest first, each once; none when git cannot tell.
func landSyncLanded(git execx.Runner, dir, branch, base string) []string {
	out, err := git.Run(dir, "git", "log", "--format=%s", branch+".."+base)
	if err != nil {
		return nil
	}
	var landed []string
	for _, m := range landSyncStory.FindAllStringSubmatch(out, -1) {
		if !slices.Contains(landed, m[1]) {
			landed = append(landed, m[1])
		}
	}
	return landed
}

// sync syncs story it, whose branch base's head, head, overlaps by ov, in its
// worktree, unless a rebase waits there, a job of it runs or is asked for, or
// the worktree has uncommitted changes; records its agent's sync notice; and
// journals it. It answers false, doing nothing, while an upgrade waits on the
// drain, so that the story is looked at again once the upgrade is done.
func (s *landSyncPass) sync(ctx context.Context, repo *workitem.Repo, git execx.Runner, it *workitem.Item, worktree, base, head string, container bool, ov landSyncOverlap) bool {
	p, story := s.p, it.ID
	n := itemedit.SyncNotice{By: landSyncBy, ID: story, Title: it.Title, Main: base, Head: head, Landed: ov.landed, Paths: ov.paths}
	if why := s.leftAlone(git, story, worktree); why != "" {
		n.Outcome, n.Why = itemedit.SyncNotRun, why
	} else {
		if !p.drain.begin() {
			return false
		}
		if why := s.claim(story); why == "" {
			s.run(ctx, git, story, worktree, container, &n)
			s.release(story)
		} else {
			n.Outcome, n.Why = itemedit.SyncNotRun, why
		}
		p.drain.end()
	}
	n.At = p.o.Now().UTC().Format(workitem.TimeFormat)
	itemedit.RecordSync(repo, n)
	detail := fmt.Sprintf("%s: %s; %s", story, ov.why, landSyncSaid(n))
	p.journal(hostapi.Entry{Method: landSyncMethod, By: landSyncBy, Outcome: n.Outcome, Detail: detail})
	p.o.Logger.Info("story in progress synced as the main branch moved", "component", "serve", "root", p.e.Root, "story", story, "main_head", head, "outcome", n.Outcome, "paths", ov.paths, "why", n.Why)
	return true
}

// landSyncJob is what the verify pass's running jobs hold for a story while
// the pass syncs it, so that no close-out or rebase and resolve job starts in
// its worktree meanwhile, nor the sync's abort of a stopped rebase meets one.
const landSyncJob = "the sync of a landing"

// claim marks story's worktree as taken by the sync among the verify pass's
// running jobs, and answers "", unless something has the story already, which
// it answers (taken).
func (s *landSyncPass) claim(story string) string {
	p := s.p
	p.mu.Lock()
	defer p.mu.Unlock()
	if why := s.taken(story); why != "" {
		return why
	}
	p.running[story] = landSyncJob
	return ""
}

// taken says why the verify pass has story: a job of it runs, or one of the
// pass's loops claimed it, as while a request of it is being answered; ""
// when it has not. The verify pass's mu is held.
func (s *landSyncPass) taken(story string) string {
	if id, running := s.p.running[story]; running {
		return fmt.Sprintf("flai serve's job %s runs in its worktree", id)
	}
	return s.p.claims[story]
}

// release gives back the claim on story's worktree.
func (s *landSyncPass) release(story string) {
	p := s.p
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.running[story] == landSyncJob {
		delete(p.running, story)
	}
}

// leftAlone says why story's worktree is not synced now: a rebase waits in
// it, a job of flai serve's runs for the story or is asked for, or it has
// uncommitted changes, or git cannot tell; "" when it may be synced.
func (s *landSyncPass) leftAlone(git execx.Runner, story, worktree string) string {
	p := s.p
	if storygit.RebaseInProgress(git, worktree) {
		return "a rebase waits in its worktree, which its agent or the merger settles"
	}
	p.mu.Lock()
	why := s.taken(story)
	p.mu.Unlock()
	if why != "" {
		return why
	}
	if requestWaits(p.dir(), story) {
		return "a close-out of it is asked for and waits to start"
	}
	dirty, err := storygit.Uncommitted(git, worktree)
	if err != nil {
		return fmt.Sprintf("git could not tell whether its worktree has uncommitted changes: %v", err)
	}
	if len(dirty) > 0 {
		return "its worktree has uncommitted changes: " + workitem.Shorten(dirty, 5)
	}
	return ""
}

// run runs this flai's flai stream sync of story in its worktree, as flai,
// and sets n's outcome by what it did: synced cleanly, onto main's commit
// the branch is now on; stopped on conflicts, or by git with no path in
// conflict, with what git said as the sync's report gives it, which it
// aborts, with the agent's edits kept (abort), finishing as aborted the
// rebase merge the sync recorded for the merger, if it did, so that no rebase
// waits under the working agent; or
// refused, with the sync's last words as why. A sync is not cut short by ctx: a rebase cut short
// would leave the worktree mid-rebase.
func (s *landSyncPass) run(ctx context.Context, git execx.Runner, story, worktree string, container bool, n *itemedit.SyncNotice) {
	p, root, branch := s.p, s.p.e.Root, storygit.Branch(story)
	flai, err := p.exe()
	if err != nil {
		n.Outcome, n.Why = itemedit.SyncNotRun, fmt.Sprintf("this flai's executable is not known: %v", err)
		return
	}
	env := closeOutEnv(os.Environ(), landSyncBy, "")
	if container {
		env = containerHostEnv(root, landSyncBy, "")
	}
	var out bytes.Buffer
	code, err := p.run(context.WithoutCancel(ctx), worktree, env, &out, []string{flai, "stream", "sync", story})
	if err != nil {
		n.Outcome, n.Why = itemedit.SyncNotRun, fmt.Sprintf("flai stream sync %s could not run: %v", story, err)
		return
	}
	if container {
		if err := gitPointers(root, story, worktree); err != nil {
			n.Outcome, n.Why = itemedit.SyncNotRun, "after flai stream sync, "+err.Error()
			return
		}
	}
	if storygit.RebaseInProgress(git, worktree) {
		n.Outcome, n.Conflicts = itemedit.SyncStopped, storygit.Conflicts(git, worktree)
		if len(n.Conflicts) == 0 {
			said := landSyncGitSaid(out.String(), branch)
			n.GitSaid = &said
		}
		s.abort(git, story, worktree, branch, n)
		return
	}
	if code != 0 {
		n.Outcome, n.Why = itemedit.SyncNotRun, fmt.Sprintf("flai stream sync %s refused (exit %d): %s", story, code, landSyncLast(out.String()))
		return
	}
	n.Outcome = itemedit.SyncClean
	if onto, err := git.Run(root, "git", "merge-base", branch, n.Main); err == nil {
		n.Onto = strings.TrimSpace(onto)
	}
}

// finishAborted finishes as aborted story's rebase merge, the one the sync
// recorded for the merger before the pass aborted its rebase, if it did
// (ADR-0400 §2); a merge open before the sync, with no rebase waiting, the
// sync itself finished. One it cannot finish is logged, and the agent's next
// sync finishes it.
func (s *landSyncPass) finishAborted(story string) {
	p := s.p
	if _, err := upgrade.LoadRebase(p.e.Root, story); err != nil {
		return
	}
	if _, err := upgrade.FinishRebase(p.e.Root, story, upgrade.RebaseAborted, p.o.Now()); err != nil && !errors.Is(err, upgrade.ErrNoRebaseMerge) {
		p.o.Logger.Warn("story's rebase merge not finished as aborted; its next sync finishes it", "component", "serve", "root", p.e.Root, "story", story, "err", err.Error())
	}
}

// landSyncLast is the last line out holds that is not blank, what a refusing
// sync last said, cut to 300 bytes.
func landSyncLast(out string) string {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	last := strings.TrimSpace(lines[len(lines)-1])
	if len(last) > 300 {
		last = last[:300] + "…"
	}
	if last == "" {
		return "it said nothing"
	}
	return last
}

// landSyncGitSaid is what git said, as flai stream sync's report out gives
// it, when git stopped the rebase of branch with no path in conflict: the
// report's storygit.GitStopHeadline line, cut to 300 bytes; "" when the
// report gives no reason. It reads the report and not the command's closing
// log line, which repeats the line with the steps after it, quoted as the
// log's format has it.
func landSyncGitSaid(out, branch string) string {
	said := storygit.GitStopSaid(out, branch)
	if len(said) > 300 {
		said = said[:300] + "…"
	}
	return said
}

// landSyncSaid says what the sync did, for the journal.
func landSyncSaid(n itemedit.SyncNotice) string {
	switch n.Outcome {
	case itemedit.SyncClean:
		return fmt.Sprintf("flai synced it cleanly onto %s", short(n.Onto))
	case itemedit.SyncStopped:
		stop, said := fmt.Sprintf("the sync stopped on conflicts in %s", workitem.Shorten(n.Conflicts, 10)), ""
		switch {
		case n.GitSaid != nil && *n.GitSaid != "":
			stop, said = "git stopped the sync with no path in conflict", "; git said: "+*n.GitSaid
		case n.GitSaid != nil:
			stop = "git stopped the sync with no path in conflict and gave no reason"
		}
		if n.Why != "" {
			return stop + ", and " + n.Why + said
		}
		return stop + ", which flai aborted" + said
	}
	return "not synced, as " + n.Why
}
