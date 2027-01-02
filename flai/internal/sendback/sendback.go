// Package sendback is what every send back of a story to its agent shares
// (ADR-0248, ADR-0302): the state the workflow sends a story back to, and the
// thread by flai, titled with storygit.SentBackPrefix, that tells its agent
// why and that flai serve starts the agent on. flai accept's send back, flai
// serve's Rebase and resolve job (S-0804), its state job (ADR-0312 §4), and
// the send back by hand, a
// story's move along the send-back transition by anyone but flai and its own
// agent (I-0397), all use it, so none imports another. The acceptance's, the
// Rebase and resolve job's, and the merge queue's send back over a conflict
// with the main branch commit what they wrote to the main checkout with
// Writes (S-0922), and the acceptance's and the job's that repeat an earlier
// one over the same conflict, with only flai's own commits on the main branch
// between, ask the operator on their thread with Escalate.
package sendback

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/mdlint"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Target is the state w's transition with the send-back effect takes it to
// out of its state, else w's first state of the active kind: on the
// baseline, in-progress.
func Target(w workflow.Workflow, it *workitem.Item) string {
	for _, t := range w.From(it.Type, it.Status) {
		if t.HasEffect(workflow.EffectSendBack) {
			return t.To
		}
	}
	return workitem.FirstOfKind(w, workflow.KindActive)
}

// Thread opens the send back's thread on story, by storygit.SentBackAuthor,
// titled title and saying text at now, or adds text to the one still open
// from an earlier send back, which flai serve starts story's agent on
// (ADR-0248). title begins with storygit.SentBackPrefix. On a story finished
// meanwhile it is on system-flow.yaml (ADR-0365). acts are the operator's
// steps the entry carries beside text, such as actions.RebaseAndResolve
// (ADR-0402 § 2). A text the project's markdown lint refuses is written once
// more quoted whole (QuotedWhole), under the same title and with the same
// actions, so that what a tool printed never costs the story its thread
// (I-0614); any other error, and a second refusal, is answered.
func Thread(repo *workitem.Repo, story, title, text string, now time.Time, acts ...actions.Action) (*threads.Thread, error) {
	th, err := writeThread(repo, story, title, text, now, acts)
	var refused *mdlint.Error
	if errors.As(err, &refused) {
		return writeThread(repo, story, title, QuotedWhole(text, refused), now, acts)
	}
	return th, err
}

// QuotedWhole is text, which refused says the project's markdown lint does
// not take, in one block no rule of it reads (mdlint.Fenced), under a line
// that says so and names the rules.
func QuotedWhole(text string, refused *mdlint.Error) string {
	var rules []string
	for _, f := range refused.Findings {
		if !slices.Contains(rules, f.Rule) {
			rules = append(rules, f.Rule)
		}
	}
	return fmt.Sprintf("The project's markdown lint refused these words as flai wrote them (%s), so flai quotes them whole:\n\n%s", strings.Join(rules, ", "), mdlint.Fenced(text))
}

// writeThread writes text on story's open send back thread, or opens one
// titled title, as Thread says.
func writeThread(repo *workitem.Repo, story, title, text string, now time.Time, acts []actions.Action) (*threads.Thread, error) {
	all, err := threads.For(repo, story)
	if err != nil {
		return nil, err
	}
	marks := threads.Marks{Actions: acts}
	for _, th := range all {
		if th.Open() && th.Opener() == storygit.SentBackAuthor && strings.HasPrefix(th.Title, storygit.SentBackPrefix) {
			return threads.ReplyWith(repo, th.ID, storygit.SentBackAuthor, text, now, marks)
		}
	}
	// one on a story finished meanwhile is on system-flow.yaml
	if open, err := threads.OpenByFlai(repo, story, storygit.SentBackAuthor, title); err != nil {
		return nil, err
	} else if len(open) > 0 {
		return threads.ReplyWith(repo, open[0].ID, storygit.SentBackAuthor, text, now, marks)
	}
	return threads.NewByFlai(repo, threads.NewOptions{Title: title, On: story, Author: storygit.SentBackAuthor, Text: text, Now: now, Actions: acts})
}

// RebaseAgain is what a send back's words tell story's agent of the
// operator's step its thread carries beside them, the action
// actions.RebaseAndResolve labels (ADR-0402 § 3): once story is back in
// review, the operator can rebase it and close it out again without its
// agent.
func RebaseAgain(story string) string {
	return fmt.Sprintf("Once %s is back in review, the operator's **%s** rebases it onto the main branch again and closes it out, with no agent, should the main branch move on before its acceptance.",
		story, actions.RebaseAndResolve(story).Label)
}

// CommitSubject is the subject of the commit of what a send back of story
// wrote to the main checkout (S-0922).
func CommitSubject(story string) string {
	return fmt.Sprintf("chore: [%s] send back to its agent", workitem.CanonicalID(story))
}

// Writes is what the main checkout held uncommitted under the wip folder as
// a send back of a story began, which Commit compares with what it holds
// once the send back has written there (S-0922). A send back writes after
// the acceptance's commit, or with no acceptance at all, so what it wrote
// stayed uncommitted, the story's agent synced onto a main without it, and
// the next acceptance committed it and stopped on it again.
type Writes struct {
	r     execx.Runner
	root  string // the main checkout
	wip   string // the wip folder, relative to root; "" when git is not in use
	story string
	// before is the uncommitted paths under wip, relative to root, as the
	// send back began.
	before []string
	// err is why before could not be read; Commit then commits nothing.
	err error
}

// Begin reads the uncommitted paths under repo's wip folder in its main
// checkout before a send back of story writes there, for Commit. Outside a
// git work tree it reads none, and Commit commits nothing.
func Begin(r execx.Runner, repo *workitem.Repo, story string) *Writes {
	root := repo.MainRoot
	if root == "" {
		root = repo.Root
	}
	w := &Writes{r: r, root: root, story: workitem.CanonicalID(story)}
	if r == nil || !storygit.InWorkTree(r, root) {
		return w
	}
	rel, err := filepath.Rel(root, repo.WipDir())
	if err != nil {
		w.wip, w.err = "wip", fmt.Errorf("name the wip folder %s from the main checkout %s: %w", repo.WipDir(), root, err)
		return w
	}
	w.wip = filepath.ToSlash(rel)
	w.before, w.err = w.uncommitted()
	return w
}

// Commit commits on the main branch, in the main checkout, what the send
// back of w's story wrote there since Begin: each path under the wip folder
// uncommitted now that was not then, such as the story's file, the epic that
// followed it, its thread, and the narrative index, and each of own, the
// story's file and its thread's, absolute, that is uncommitted now, even when
// it was then. It commits them by path as CommitSubject, running the main
// checkout's hooks, and leaves every other uncommitted file as it was, staged
// or not, so that another's change made before the send back stays
// uncommitted. It answers the commit, nil when it committed nothing; one that
// fails is logged to log as a warning and undoes nothing of the send back.
func (w *Writes) Commit(log *slog.Logger, own ...string) *storygit.Commit {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	if w.wip == "" {
		return nil
	}
	c, err := w.commit(own)
	if err != nil {
		log.Warn("what the send back wrote to the main checkout is left uncommitted; the next acceptance commits it", "component", "sendback", "story", w.story, "err", err.Error())
		return nil
	}
	if c != nil {
		log.Info("what the send back wrote to the main checkout committed on the main branch", "component", "sendback", "story", w.story, "commit", c.Hash, "paths", c.Paths)
	}
	return c
}

// commit is Commit's commit, or why it could not be made.
func (w *Writes) commit(own []string) (*storygit.Commit, error) {
	if w.err != nil {
		return nil, w.err
	}
	after, err := w.uncommitted()
	if err != nil {
		return nil, err
	}
	mine := map[string]bool{}
	for _, p := range own {
		if rel, err := filepath.Rel(w.root, p); err == nil {
			mine[filepath.ToSlash(rel)] = true
		}
	}
	var paths []string
	for _, p := range after {
		if mine[p] || !slices.Contains(w.before, p) {
			paths = append(paths, p)
		}
	}
	if len(paths) == 0 {
		return nil, nil
	}
	slices.Sort(paths)
	listed := strings.Join(paths, ", ")
	if storygit.RebaseInProgress(w.r, w.root) {
		return nil, fmt.Errorf("a rebase is unfinished in the main checkout %s, so %s stay uncommitted: once it is finished, commit them with git commit -- %s", w.root, listed, strings.Join(paths, " "))
	}
	branch, err := storygit.MainBranch(w.r, w.root)
	if err != nil {
		return nil, fmt.Errorf("find the main branch checked out in %s to commit %s on: %w", w.root, listed, err)
	}
	spec := []string{"--"}
	for _, p := range paths {
		spec = append(spec, ":(literal)"+p)
	}
	if _, err := storygit.RunPastIndexLock(w.r, w.root, append([]string{"add", "-A"}, spec...)...); err != nil {
		return nil, fmt.Errorf("stage %s in %s: %w; commit them on %s by hand with git add -- %s && git commit -- %s", listed, w.root, err, branch, strings.Join(paths, " "), strings.Join(paths, " "))
	}
	subject := CommitSubject(w.story)
	// With paths, git commit takes only theirs, leaving the rest of the index
	// as it was.
	if _, err := storygit.RunPastIndexLock(w.r, w.root, append([]string{"commit", "-q", "-m", subject}, spec...)...); err != nil {
		return nil, fmt.Errorf("commit %s on %s in %s: %w; fix what git says and commit them by hand with git commit -- %s", listed, branch, w.root, err, strings.Join(paths, " "))
	}
	hash, err := w.r.Run(w.root, "git", "rev-parse", "HEAD")
	if err != nil {
		return nil, fmt.Errorf("committed %s on %s in %s, but could not read the commit's hash: %w", listed, branch, w.root, err)
	}
	return &storygit.Commit{Hash: strings.TrimSpace(hash), Subject: subject, Paths: paths}, nil
}

// uncommitted is the main checkout's uncommitted paths under the wip folder,
// relative to it, untracked ones each named.
func (w *Writes) uncommitted() ([]string, error) {
	out, err := w.r.Run(w.root, "git", "-c", "core.quotePath=false", "status", "--porcelain", "--no-renames", "--untracked-files=all", "--", w.wip)
	if err != nil {
		return nil, fmt.Errorf("read the uncommitted files under %s in the main checkout %s: %w", w.wip, w.root, err)
	}
	return workitem.PorcelainPaths(out), nil
}

// sentBackWheres are the conflict log's lines of a send back over a conflict
// with the main branch that Repeat compares: the acceptance's and the rebase
// and resolve job's, not the agent's own sync's nor a trial merge's.
var sentBackWheres = []string{storygit.WhereAccept, storygit.WhereResolve}

// RepeatLine opens the entry Escalate writes for the operator on the thread
// of a send back that repeats an earlier one, which IsRepeat finds (S-0922).
const RepeatLine = "Sent back again over the same conflict: this thread awaits the operator."

// MainHead is the head commit of repo's main checkout, for a send back's line
// of the conflict log; "" when git cannot say.
func MainHead(r execx.Runner, repo *workitem.Repo) string {
	root := repo.MainRoot
	if root == "" {
		root = repo.Root
	}
	out, err := r.Run(root, "git", "rev-parse", "HEAD")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// Repeat is the earlier send back of c.Story that c, the conflict log's line
// of a send back of it by the acceptance or the rebase and resolve job,
// repeats (S-0922): the newest line before c in the conflict log in repo's
// cache folder, by the acceptance or the rebase and resolve job, of the same
// story and naming the same paths, when it recorded the main branch's head
// and every commit on the main branch from that head to c's changes only
// paths under flai's folders (storygit.FlaiFolders), as the send backs' own
// commits do: then the story's agent synced onto a main branch that brought
// nothing but flai's writes, and its rebase met the same conflict again, which
// it cannot settle alone. It is nil when c is no repeat: c records no main
// head, no such earlier line names the same paths, the newest that does
// records none, or the main branch changed more than flai's folders since.
// It fails when the log or the main branch's commits cannot be read.
func Repeat(r execx.Runner, repo *workitem.Repo, c storygit.Conflict) (*storygit.Conflict, error) {
	if c.Main == "" || !slices.Contains(sentBackWheres, c.Where) {
		return nil, nil
	}
	lines, err := storygit.ReadConflicts(repo.CacheDir())
	if err != nil {
		return nil, err
	}
	story, paths := workitem.CanonicalID(c.Story), slices.Sorted(slices.Values(c.Paths))
	for i := len(lines) - 1; i >= 0; i-- {
		l := lines[i]
		if !l.At.Before(c.At) || workitem.CanonicalID(l.Story) != story || !slices.Contains(sentBackWheres, l.Where) ||
			!slices.Equal(slices.Sorted(slices.Values(l.Paths)), paths) {
			continue
		}
		if l.Main == "" {
			return nil, nil
		}
		changed, err := changedOutside(r, repo, l.Main, c.Main)
		if err != nil {
			return nil, err
		}
		if len(changed) > 0 {
			return nil, nil
		}
		return &l, nil
	}
	return nil, nil
}

// changedOutside is the paths outside flai's folders that the commits on the
// main branch from from to to change, from repo's root, each once; none when
// they change only flai's folders.
func changedOutside(r execx.Runner, repo *workitem.Repo, from, to string) ([]string, error) {
	root := repo.MainRoot
	if root == "" {
		root = repo.Root
	}
	out, err := r.Run(root, "git", "-c", "core.quotePath=false", "log", "--no-renames", "--relative", "--name-only", "--format=", from+".."+to, "--", ".")
	if err != nil {
		return nil, fmt.Errorf("read the commits on the main branch from %s to %s in %s, to tell whether a send back repeats an earlier one: %w", from, to, root, err)
	}
	folders := storygit.FlaiFolders(repo.Manifest)
	var changed []string
	for _, p := range strings.Split(out, "\n") {
		if p = strings.TrimSpace(p); p != "" && !storygit.InFolders(p, folders) && !slices.Contains(changed, p) {
			changed = append(changed, p)
		}
	}
	return changed, nil
}

// Escalate writes on the thread id, the send back's over the conflict c, the
// entry RepeatText words for the operator, by storygit.SentBackAuthor at now,
// when Repeat finds c repeats an earlier send back, and answers that earlier
// send back; nil when c is no repeat. Its last entry, by flai, leaves the
// thread awaiting the operator (ADR-0181), and the story's move back to
// review and flai serve, which find the entry with IsRepeat, leave it open,
// so that it holds the story in progress until the operator resolves it
// (ADR-0410 §4).
func Escalate(r execx.Runner, repo *workitem.Repo, id string, c storygit.Conflict, now time.Time) (*storygit.Conflict, error) {
	prev, err := Repeat(r, repo, c)
	if err != nil || prev == nil {
		return nil, err
	}
	if _, err := threads.Reply(repo, id, storygit.SentBackAuthor, RepeatText(repo, c, *prev), now); err != nil {
		return nil, fmt.Errorf("tell the operator on %s that %s's send back repeats the one at %s: %w", id, c.Story, prev.At.UTC().Format(workitem.TimeFormat), err)
	}
	return prev, nil
}

// RepeatText is the entry for the operator on the thread of the send back
// over the conflict c that repeats the earlier one, prev: RepeatLine, both
// send backs with their times and the main branch's heads, the paths, that
// the story's agent cannot settle them alone, and what the operator does.
func RepeatText(repo *workitem.Repo, c, prev storygit.Conflict) string {
	var b strings.Builder
	story := workitem.CanonicalID(c.Story)
	fmt.Fprintf(&b, "%s\n\n", RepeatLine)
	fmt.Fprintf(&b, "%s was sent back by %s at %s, with the main branch at `%s`, on a conflict in the same paths as when %s sent it back at %s, with the main branch at `%s`, ",
		story, sentBackBy(c.Where), c.At.UTC().Format(workitem.TimeFormat), shortHash(c.Main),
		sentBackBy(prev.Where), prev.At.UTC().Format(workitem.TimeFormat), shortHash(prev.Main))
	fmt.Fprintf(&b, "and every commit on the main branch between them changes only flai's own folders (%s), so %s's agent synced onto nothing new and its rebase cannot settle them alone:\n\n",
		strings.Join(storygit.FlaiFolders(repo.Manifest), ", "), story)
	for _, p := range c.Paths {
		fmt.Fprintf(&b, "- `%s`\n", p)
	}
	fmt.Fprintf(&b, "\nOperator: find what writes these paths on the main branch and on `%s` both, settle them or tell %s's agent here what to do, and resolve this thread. "+
		"The move of %s back to review does not resolve it, and %s stays in progress until the operator resolves it.",
		storygit.Branch(story), story, story, story)
	return b.String()
}

// IsRepeat reports whether th, a send back's thread, holds the words
// Escalate wrote for the operator on a send back that repeats an earlier one:
// a line RepeatLine in an entry by storygit.SentBackAuthor, which joins the
// send back's own entry when written in the same second.
func IsRepeat(th *threads.Thread) bool {
	for _, e := range th.Entries() {
		if e.Author == storygit.SentBackAuthor && slices.Contains(strings.Split(e.Text, "\n"), RepeatLine) {
			return true
		}
	}
	return false
}

// ServeAuthor is who flai serve opens its threads as: the forge's, the merge
// queue's, and the kluster's send backs, and the thread at the limit of an
// agent's automatic restarts.
const ServeAuthor = "flai serve"

// Kind is which of flai's threads on a story a thread is, as its opener and
// its title tell it (ADR-0410 §2).
type Kind int

const (
	// KindNone is no thread the move to review resolves as flai's.
	KindNone Kind = iota
	// KindSentBack is a send back titled with storygit.SentBackPrefix, by
	// storygit.SentBackAuthor: the acceptance's, the rebase and resolve
	// job's, a state job's, and a send back by hand's.
	KindSentBack
	// KindPullRequest is the forge's send back on a required check that
	// failed or a requested change (PullRequestTitle).
	KindPullRequest
	// KindPush is the forge's failed push or pull request (PushFailureTitle).
	KindPush
	// KindQueue is the merge queue's send back on a batch that fails with the
	// story (QueueTitle).
	KindQueue
	// KindKluster is the kluster's failed deploy or checks run
	// (KlusterDeployTitle, KlusterChecksTitle).
	KindKluster
	// KindRestartLimit is the thread to the operator at the limit of the
	// story's agent's automatic restarts (RestartLimitTitle).
	KindRestartLimit
	// KindRebaseStopped is flai serve's thread for a rebase's stop that the
	// story's agent settles (RebaseStoppedPrefix, ADR-0401 §3). The move to
	// review resolves it once the story is back in progress and moves again:
	// AtReview passes over it while a rebase still waits in the story's
	// worktree (rebaseWaits), and resolves it only once none does.
	KindRebaseStopped
)

// RebaseStoppedPrefix begins the title of flai serve's thread for a rebase's
// stop that the story's agent settles, "Rebase stopped: S-nnnn", by
// storygit.SentBackAuthor (ADR-0401 §3).
const RebaseStoppedPrefix = "Rebase stopped: "

// KindOf is the kind of flai's thread th is, KindNone for any other.
func KindOf(th *threads.Thread) Kind {
	t := th.Title
	switch th.Opener() {
	case storygit.SentBackAuthor:
		if strings.HasPrefix(t, storygit.SentBackPrefix) {
			return KindSentBack
		}
		if strings.HasPrefix(t, RebaseStoppedPrefix) {
			return KindRebaseStopped
		}
	case ServeAuthor:
		switch {
		case isPullRequestTitle(t):
			return KindPullRequest
		case strings.HasPrefix(t, pushFailureWords) && strings.HasSuffix(t, pushFailureEnd):
			return KindPush
		case strings.HasPrefix(t, queueWords):
			return KindQueue
		case strings.HasPrefix(t, deployWords) && strings.HasSuffix(t, deployEnd),
			strings.HasPrefix(t, checksWords) && strings.HasSuffix(t, checksEnd):
			return KindKluster
		case strings.HasSuffix(t, restartLimitEnd):
			return KindRestartLimit
		}
	}
	return KindNone
}

// AsksNewCommit reports whether a send back of kind k asks its story's agent
// for a new commit: the forge's failed required check or requested change,
// and the merge queue's failing batch. The move back to review resolves one
// only once the story's branch is at another commit than the one that failed
// (ADR-0410 §2).
func (k Kind) AsksNewCommit() bool { return k == KindPullRequest || k == KindQueue }

// AsksAgent reports whether th is an open send back's thread of flai's that
// asks the story's agent for a fix, which its move back to review settles
// (ADR-0410 §2): of KindSentBack, KindRebaseStopped, KindPullRequest,
// KindPush, KindQueue, or KindKluster; but not one that repeats an earlier send back (IsRepeat),
// which awaits the operator and holds the story in progress until they
// resolve it (§4). flai serve's awaiting block passes over these while
// FlaisLast holds (§3).
func AsksAgent(th *threads.Thread) bool {
	switch KindOf(th) {
	case KindNone, KindRestartLimit:
		return false
	}
	return th.Open() && !IsRepeat(th)
}

// FlaisLast reports whether th's newest entry is flai's, by one of the names
// flai writes thread entries under (threads.FlaiAuthor): storygit.SentBackAuthor
// or ServeAuthor. A thread with no entries has none of flai's.
func FlaisLast(th *threads.Thread) bool {
	es := th.Entries()
	return len(es) > 0 && threads.FlaiAuthor(es[len(es)-1].Author)
}

// ResolvesAtReview reports whether th is a thread of flai's of a kind that
// its story's move back to review resolves (ADR-0410 §2): one AsksAgent
// reports, and the open thread at the limit of the agent's automatic
// restarts, which the move shows an agent went on from. One that
// AsksNewCommit is resolved only at another commit than the one that failed,
// as AtReview judges it.
func ResolvesAtReview(th *threads.Thread) bool {
	return AsksAgent(th) || (th.Open() && KindOf(th) == KindRestartLimit)
}

// AtReview lists, in thread ID order, the threads that story's move to
// review resolves, after the move's rules pass and all or none with it, by
// threads.ResolveAnswered: those its agent opened that are answered
// (threads.Answered, ADR-0403 §1), and flai's threads on it, on one of its
// tasks, or on its narrative that ResolvesAtReview reports, each as an
// Answer that is SentBack, or Restarted, with its opener's newest entry
// (ADR-0410 §2). A send back that AsksNewCommit is listed only when the story's
// branch, as repo.Git reads it, is at another commit than the one its thread
// names as failed (FailedAt), with that head; at the same commit, or with
// either not known, it is not, so that the rule on that move refuses it. The
// rule passes over exactly these (§1).
func AtReview(repo *workitem.Repo, story *workitem.Item) ([]threads.Answer, error) {
	answered, err := threads.Answered(repo, story.ID, threads.StoryAgents(repo, story))
	if err != nil {
		return nil, err
	}
	all, err := threads.List(repo)
	if err != nil {
		return nil, err
	}
	byID := map[string]threads.Answer{}
	for _, a := range answered {
		byID[a.Thread.ID] = a
	}
	id := workitem.CanonicalID(story.ID)
	head, headRead := "", false
	var out []threads.Answer
	for _, th := range all { // in thread ID order
		if a, ok := byID[th.ID]; ok {
			out = append(out, a)
			continue
		}
		if !ResolvesAtReview(th) || workitem.CanonicalID(threads.StoryOf(repo, th)) != id {
			continue
		}
		kind := KindOf(th)
		if kind == KindRebaseStopped && rebaseWaits(repo, id) {
			// the rebase it asks the agent to finish still waits (ADR-0410 §2)
			continue
		}
		a := threads.Answer{Thread: th, SentBack: kind != KindRestartLimit, Restarted: kind == KindRestartLimit}
		if kind.AsksNewCommit() {
			if !headRead {
				head, headRead = branchHead(repo, id), true
			}
			failed := FailedAt(th)
			if head == "" || failed == "" || sameCommit(head, failed) {
				continue
			}
			a.Head = head
		}
		for _, e := range th.Entries() {
			if e.Author == th.Opener() {
				a.Entry = e
			}
		}
		out = append(out, a)
	}
	return out, nil
}

// rebaseWaits reports whether a rebase waits in story's worktree to be
// continued or aborted, as repo.Git reads it; false when repo has no Git or
// the story has no worktree, where no rebase can wait.
func rebaseWaits(repo *workitem.Repo, story string) bool {
	dir := repo.WorktreePath(story)
	if repo.Git == nil || dir == "" {
		return false
	}
	if _, err := os.Stat(dir); err != nil {
		return false
	}
	return storygit.RebaseInProgress(repo.Git, dir)
}

// branchHead is the commit story's branch is at, as repo.Git reads it in
// repo's root, whose branches its worktrees share; "" when repo has no Git
// or git cannot read it.
func branchHead(repo *workitem.Repo, story string) string {
	if repo.Git == nil {
		return ""
	}
	out, err := repo.Git.Run(repo.Root, "git", "rev-parse", "--verify", "--quiet", "refs/heads/"+storygit.Branch(story)+"^{commit}")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// sameCommit reports whether head, a commit's whole name, is failed, a
// commit's name whole or cut short.
func sameCommit(head, failed string) bool {
	return len(failed) >= 7 && strings.HasPrefix(head, failed)
}

// AtNewCommit is the sentence a send back that AsksNewCommit says on its
// thread of when it resolves: the move of story back to review, the state
// the story awaits its acceptance in, once its branch is at another commit
// than head, the one that failed, which FailedAt reads back.
func AtNewCommit(story, review, head string) string {
	return fmt.Sprintf("The move of %s back to %s resolves this thread once %s is at a commit other than `%s`, the one that failed; at that commit the move is refused, naming this thread.",
		story, review, "`"+storygit.Branch(story)+"`", head)
}

// failedAtRE reads the commit AtNewCommit names as the one that failed.
var failedAtRE = regexp.MustCompile("is at a commit other than `([0-9a-f]{7,64})`, the one that failed")

// FailedAt is the commit that failed that th's opener named last in
// AtNewCommit's words; "" when none of its entries does, as on a thread an
// older flai opened.
func FailedAt(th *threads.Thread) string {
	es := th.Entries()
	for i := len(es) - 1; i >= 0; i-- {
		if es[i].Author != th.Opener() {
			continue
		}
		if m := failedAtRE.FindStringSubmatch(es[i].Text); m != nil {
			return m[1]
		}
	}
	return ""
}

const (
	pullRequestWords = "Pull request #"
	pushFailureWords = "flai serve could not push "
	pushFailureEnd   = "'s branch or open its pull request"
	queueWords       = "Merge queue batch "
	deployWords      = "flai serve could not deploy "
	deployEnd        = " into its kluster namespace"
	checksWords      = "flai serve's checks against "
	checksEnd        = "'s kluster namespace failed"
	restartLimitEnd  = " with the story in progress; restart it when it should go on"
)

// PullRequestTitle is the title of the forge's send back of story on its
// pull request pr, saying what failed: "Pull request #12 of S-0104: the
// required check ci failed".
func PullRequestTitle(pr int, story, what string) string {
	return fmt.Sprintf("%s%d of %s: %s", pullRequestWords, pr, story, what)
}

// isPullRequestTitle reports whether title is one PullRequestTitle words.
func isPullRequestTitle(title string) bool {
	rest, ok := strings.CutPrefix(title, pullRequestWords)
	if !ok {
		return false
	}
	n, rest, ok := strings.Cut(rest, " of ")
	if !ok || n == "" || strings.Trim(n, "0123456789") != "" {
		return false
	}
	story, _, ok := strings.Cut(rest, ": ")
	return ok && workitem.TypeOfID(story) == workitem.Story
}

// PushFailureTitle is the title of the thread flai serve opens on story, in
// review, when it cannot push its branch or open its pull request.
func PushFailureTitle(story string) string {
	return pushFailureWords + story + pushFailureEnd
}

// QueueTitle is the title of the merge queue's send back of story, with
// which its batch fails at tier.
func QueueTitle(batch, story, tier string) string {
	return fmt.Sprintf("%s%s fails with %s at %s", queueWords, batch, story, tier)
}

// IsQueueTitle reports whether title is one QueueTitle words.
func IsQueueTitle(title string) bool { return strings.HasPrefix(title, queueWords) }

// KlusterDeployTitle is the title of flai serve's thread on story when its
// deploy into its kluster namespace fails.
func KlusterDeployTitle(story string) string { return deployWords + story + deployEnd }

// KlusterChecksTitle is the title of flai serve's thread on story when its
// checks against its kluster namespace fail.
func KlusterChecksTitle(story string) string { return checksWords + story + checksEnd }

// RestartLimitTitle is the title of the thread flai serve opens to the
// operator on story when its agent ended times, "once" or "3 times", with
// the story in progress, past the limit of its automatic restarts.
func RestartLimitTitle(story, times string) string {
	return fmt.Sprintf("%s's agent ended %s%s", story, times, restartLimitEnd)
}

// sentBackBy names who made the send back a conflict log line's where names.
func sentBackBy(where string) string {
	if where == storygit.WhereResolve {
		return "flai serve's rebase and resolve job"
	}
	return "an acceptance"
}

// shortHash is the first twelve characters of a commit's hash.
func shortHash(h string) string {
	if len(h) > 12 {
		return h[:12]
	}
	return h
}

// stateJobWords stand between the story and the state in the title of a
// state job's send back's thread, which StateJobTitle words and StateJobOf
// reads.
const stateJobWords = "'s job on entering "

// StateJobTitle is the title of the thread of the send back of story by the
// job flai serve ran when it entered the state state (ADR-0312 §4), saying
// what stopped it: "Acceptance sent back: S-0823's job on entering
// integration: suite smoke failed". It begins with storygit.SentBackPrefix,
// so that Thread finds it open and flai serve starts the story's agent on it.
func StateJobTitle(story, state, what string) string {
	return fmt.Sprintf("%s%s%s%s: %s", storygit.SentBackPrefix, story, stateJobWords, state, what)
}

// StateJobOf is the state whose job sent its story back with the thread
// StateJobTitle titled title, and what stopped it; false when title is not
// one.
func StateJobOf(title string) (state, what string, ok bool) {
	rest, ok := strings.CutPrefix(title, storygit.SentBackPrefix)
	if !ok {
		return "", "", false
	}
	_, after, ok := strings.Cut(rest, stateJobWords)
	if !ok {
		return "", "", false
	}
	state, what, ok = strings.Cut(after, ": ")
	return state, what, ok && state != ""
}

// jobWaitWords end the title of the thread flai serve opens on a story whose
// job has waited on another job past its limit, which JobWaitTitle words and
// JobWaitOf reads.
const jobWaitWords = " waits on another job"

// JobWaitTitle is the title of the thread flai serve opens on story, for the
// operator alone, once its job id, called job, such as "state job", has
// waited on another job past flai serve's limit (S-0923): "S-0079's state
// job S-0079-20261209T172404Z waits on another job". It does not begin with
// storygit.SentBackPrefix: it asks nothing of the story's agent, which flai
// serve does not start on it.
func JobWaitTitle(story, job, id string) string {
	return fmt.Sprintf("%s's %s %s%s", story, job, id, jobWaitWords)
}

// JobWaitOf is the story and the job id of the thread JobWaitTitle titled
// title, a job's id beginning with its story's; false when title is not one.
func JobWaitOf(title string) (story, id string, ok bool) {
	rest, ok := strings.CutSuffix(title, jobWaitWords)
	if !ok {
		return "", "", false
	}
	story, rest, ok = strings.Cut(rest, "'s ")
	i := strings.LastIndex(rest, " ")
	if !ok || workitem.TypeOfID(story) != workitem.Story || strings.Contains(story, " ") || i <= 0 || !strings.HasPrefix(rest[i+1:], story+"-") {
		return "", "", false
	}
	return story, rest[i+1:], true
}

// ByHandSuffix ends the title of a send back by hand's thread, which
// ByHandTitle words and IsByHand tells apart from the acceptance's and the
// rebase and resolve job's.
const ByHandSuffix = " by hand"

// ByHandTitle is the title of the thread of by's send back by hand of story
// from the state from to the state to: "Acceptance sent back: alex sent
// S-0823 back from review to in-progress by hand".
func ByHandTitle(by, story, from, to string) string {
	return fmt.Sprintf("%s%s sent %s back from %s to %s%s", storygit.SentBackPrefix, by, story, from, to, ByHandSuffix)
}

// IsByHand reports whether title is a send back by hand's, as ByHandTitle
// words it.
func IsByHand(title string) bool {
	_, ok := ByHandMover(title)
	return ok
}

// ByHandMover is who made the send back by hand that ByHandTitle titled
// title; false when title is not one.
func ByHandMover(title string) (string, bool) {
	rest, ok := strings.CutPrefix(title, storygit.SentBackPrefix)
	if !ok || !strings.HasSuffix(rest, ByHandSuffix) || !strings.Contains(rest, " back from ") {
		return "", false
	}
	i := strings.LastIndex(rest, " sent ")
	if i <= 0 {
		return "", false
	}
	return rest[:i], true
}

// OwnAgent reports whether by is the name flai serve gives story's agent,
// <name>-<story>, agent-S-nnnn unless the agent's configuration names it
// otherwise.
func OwnAgent(by, story string) bool {
	return strings.HasSuffix(by, "-"+story) && len(by) > len(story)+1
}

// ByHand opens the thread of a send back by hand, or adds to the one still
// open from an earlier send back, as Thread does, and reports whether it did:
// when story it moved from the state from to the state to along w's
// transition with the send-back effect, by anyone but storygit.SentBackAuthor,
// whose own send backs open their thread, and the story's own agent, which
// is on it already (I-0397). Its words name by, the move, and reason, and
// tell the story's agent to do what it asks in the story's worktree and move
// the story to from again.
func ByHand(repo *workitem.Repo, w workflow.Workflow, it *workitem.Item, from, to, by, reason string, now time.Time) (*threads.Thread, bool, error) {
	if it.Type != workitem.Story || by == storygit.SentBackAuthor || OwnAgent(by, it.ID) {
		return nil, false, nil
	}
	if t, ok := w.Find(it.Type, from, to); !ok || !t.HasEffect(workflow.EffectSendBack) {
		return nil, false, nil
	}
	th, err := Thread(repo, it.ID, ByHandTitle(by, it.ID, from, to), ByHandText(by, it.ID, from, to, reason), now)
	if err != nil {
		return nil, false, err
	}
	return th, true, nil
}

// ByHandText is what the thread of by's send back by hand of story from the
// state from to the state to says, with reason, or with none given.
func ByHandText(by, story, from, to, reason string) string {
	sent := fmt.Sprintf("%s sent %s back from %s to %s by hand", by, story, from, to)
	do := "read this, do what it asks"
	if reason = strings.TrimSpace(reason); reason == "" {
		sent, do = sent+" and gave no reason.", "ask "+by+" on this thread what to do, do it"
	} else {
		sent += ": " + reason
	}
	return fmt.Sprintf("%s\n\n%s's agent: %s in the story's worktree, and move %s to %s again; that move resolves this thread.",
		sent, story, do, story, from)
}

// The words of the reason of a send back on the operator's reply, which
// ReplyReason words and ReplyThreadOf reads: replyLead opens it, and
// replyWords stand between the operator's name and the thread. In the reason
// of one on the operator's overrule, which OverruleReason words, overruleWords
// stand there. In the reason of one on a decision of the delegate's, which
// DecisionReason words, decisionLead opens it, and decisionWords follow the
// thread.
const (
	replyLead     = "the operator "
	replyWords    = " replied on "
	overruleWords = " overruled the delegate's decision on "
	decisionLead  = "the delegate decided "
	decisionWords = " in place of the operator"
)

// replyQuoteMax is the most characters of the reply's first line that the
// reason ReplyReason words quotes; a longer line is cut there and ends with
// an ellipsis.
const replyQuoteMax = 160

// ReplyReason is the reason of flai serve's send back of a story on the
// operator by's reply text on the thread thread (S-1061): "the operator alex
// replied on TH-1623: "criterion 5 is not met"", quoting the first line of
// text that holds words, trimmed and cut at replyQuoteMax characters. Its own
// words begin and hold none that the rework metrics read as another cause,
// so that the send back counts as one by hand (ADR-0396 §4), unless the
// quote holds them.
func ReplyReason(thread, by, text string) string {
	return quoting(replyLead+by+replyWords+thread, text)
}

// OverruleReason is the reason of flai serve's send back of a story on the
// operator by's overrule of the delegate's decision on the thread thread
// (ADR-0433 § 10): "the operator alex overruled the delegate's decision on
// TH-1623: "keep the old port"", quoting answer, the operator's own words, as
// ReplyReason quotes a reply. It counts as a send back by hand, as
// ReplyReason's does.
func OverruleReason(thread, by, answer string) string {
	return quoting(replyLead+by+overruleWords+thread, answer)
}

// DecisionReason is the reason of flai serve's send back of a story on the
// delegate's decision of the thread thread, which answers it in the operator's
// place (ADR-0433 §5): "the delegate decided TH-1623 in place of the
// operator: "criterion 5 is not met"", quoting verdict as ReplyReason quotes
// a reply. It names no operator, and its own words, like ReplyReason's, hold
// none the rework metrics read as another cause, so that the send back counts
// as one by hand too.
func DecisionReason(thread, verdict string) string {
	return quoting(decisionLead+thread+decisionWords, verdict)
}

// quoting is reason with the first line of text that holds words quoted after
// it, or reason alone when none does.
func quoting(reason, text string) string {
	if line := firstLine(text); line != "" {
		reason += fmt.Sprintf(": %q", line)
	}
	return reason
}

// ReplyThreadOf is the thread on whose operator's reply, whose decision by the
// delegate, or whose overrule of one, flai serve sent a story back with reason,
// as ReplyReason, DecisionReason, or OverruleReason words it; false when reason
// is none of them.
func ReplyThreadOf(reason string) (string, bool) {
	said, _, _ := strings.Cut(reason, ": ")
	id, decided := strings.CutPrefix(said, decisionLead)
	if decided {
		if id, decided = strings.CutSuffix(id, decisionWords); !decided {
			return "", false
		}
	} else {
		rest, ok := strings.CutPrefix(reason, replyLead)
		if !ok {
			return "", false
		}
		// the first of the two, since the quote after it may hold the other
		words := replyWords
		if at := strings.Index(rest, overruleWords); at >= 0 && !strings.Contains(rest[:at], replyWords) {
			words = overruleWords
		}
		if _, rest, ok = strings.Cut(rest, words); !ok {
			return "", false
		}
		id, _, _ = strings.Cut(rest, ": ")
	}
	if len(id) <= len("TH-") || !strings.HasPrefix(id, "TH-") || strings.ContainsAny(id, " \t\"") {
		return "", false
	}
	return id, true
}

// firstLine is the first line of text that holds words, trimmed, cut at
// replyQuoteMax characters with an ellipsis; "" when none does.
func firstLine(text string) string {
	for line := range strings.Lines(text) {
		if line = strings.TrimSpace(line); line == "" {
			continue
		}
		if r := []rune(line); len(r) > replyQuoteMax {
			line = strings.TrimSpace(string(r[:replyQuoteMax])) + "…"
		}
		return line
	}
	return ""
}
