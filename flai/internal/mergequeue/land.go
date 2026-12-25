package mergequeue

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// StepLanding is the step of a batch landing its stories, followed by the
// story it lands, "landing S-0401" (ADR-0176).
const StepLanding = "landing"

// queueBy drops a batch as flai serve takes it on.
const queueBy = "flai serve"

// Accepter accepts story as by through flai accept's flow, as the landing of
// merge queue batch batch. flai serve gives one that runs flai accept
// <story> --by <by> --batch <batch> with this flai's own binary in the main
// checkout.
type Accepter func(ctx context.Context, story, by, batch string) error

// Landable is whether repo's merge queue lets story land now as part of
// batch, as the preview of flai accept --batch checks it: the story's heads
// in the batch, whose Rebased head is the verified commit the acceptance
// takes, and every reason it may not land, each a sentence saying why and
// what clears it, none when it may. Main past where the batch's landing left
// it is a reason only when the batch may not land over the commits it moved
// by (mainMovedBy, ADR-0282). Git is read through r. It is an error only
// when the queue's state or the main branch cannot be read.
func Landable(r execx.Runner, repo *workitem.Repo, story, batch string) (Head, []string, error) {
	head, reasons, _, err := LandableActs(r, repo, story, batch)
	return head, reasons, err
}

// LandableActs is Landable with the steps its reasons name as actions: for
// a queue that holds no batch, the story's acceptance by hand; for a story
// the landing held back, Set the changes aside of the files that hold it.
func LandableActs(r execx.Runner, repo *workitem.Repo, story, batch string) (Head, []string, []actions.Action, error) {
	st, err := ReadState(repo.CacheDir())
	if err != nil {
		return Head{}, nil, nil, err
	}
	b := st.Batch
	if b == nil {
		return Head{}, []string{fmt.Sprintf("the merge queue holds no batch, so %s cannot land as part of merge queue batch %s; flai serve lands the stories of the batch it verified, or accept %s by hand with flai accept %s", story, batch, story, story)}, []actions.Action{actions.Accept(story)}, nil
	}
	if b.ID != batch {
		return Head{}, []string{fmt.Sprintf("the merge queue's batch is %s, not %s, so %s cannot land as part of %s; flai serve lands the stories of the batch the queue holds", b.ID, batch, story, batch)}, nil, nil
	}
	head, hasHead := b.HeadOf(story)
	var reasons []string
	var acts []actions.Action
	if b.Dropped != nil {
		reasons = append(reasons, fmt.Sprintf("merge queue batch %s was dropped by %s: %s; its stories still enqueued are batched again from the main branch and land with the next batch", b.ID, b.Dropped.By, b.Dropped.Reason))
	}
	if p := st.Preflight; p != nil {
		reasons = append(reasons, fmt.Sprintf("the merge queue's preflight holds the queue on what it found in the main checkout (%s), so the landing of merge queue batch %s waits for main to be clean; fix what it names, and flai serve lands the batch on from the commits it verified once a look finds main clean (ADR-0234)", orNone(findingFiles(p.Findings)), b.ID))
	}
	l := b.Landing
	switch {
	case l == nil && b.Result == nil:
		reasons = append(reasons, fmt.Sprintf("merge queue batch %s is not verified yet (it is at %s), so nothing of it lands; wait for flai serve to verify it", b.ID, orDefault(b.Step, StepBuilding)))
	case l == nil && !b.Result.Passed:
		reasons = append(reasons, fmt.Sprintf("merge queue batch %s failed and is not bisected yet, so it is not known which of its stories land; wait for flai serve to bisect it", b.ID))
	case l == nil:
		reasons = append(reasons, fmt.Sprintf("merge queue batch %s passed, but its landing has not begun; wait for flai serve to land its stories in queue order", b.ID))
	case !slices.ContainsFunc(l.Stories, func(x string) bool { return sameStory(x, story) }):
		reasons = append(reasons, fmt.Sprintf("%s is not among the stories merge queue batch %s lands (%s); a story the batch does not land stays enqueued, or was sent back, and lands with a batch that passes with it", story, b.ID, orNone(l.Stories)))
	case slices.ContainsFunc(l.Landed, func(x string) bool { return sameStory(x, story) }):
		reasons = append(reasons, fmt.Sprintf("%s has landed from merge queue batch %s already; there is nothing more to land", story, b.ID))
	case l.Holds(story):
		files, paths := "files", l.heldBy(story)
		if len(paths) > 0 {
			files = strings.Join(paths, ", ")
			acts = HeldBackActions(story, paths)
		}
		reasons = append(reasons, fmt.Sprintf("%s is held back from merge queue batch %s, as its change would overwrite %s, which the main checkout has not committed; it stays enqueued and is batched again once they are clean, which the operator's %s does by keeping them in a stash named for this hold (ADR-0178)", story, b.ID, files, actions.SetChangesAsideLabel))
	default:
		if next, ok := l.Next(); ok && !sameStory(next, story) {
			reasons = append(reasons, fmt.Sprintf("%s is not the next story merge queue batch %s lands: %s is, as the batch lands its stories in queue order; land %s first", story, b.ID, next, next))
		}
	}
	if hasHead {
		if reason := branchMoved(r, repo, b, head); reason != "" {
			reasons = append(reasons, reason)
		}
	} else if l != nil && slices.ContainsFunc(l.Stories, func(x string) bool { return sameStory(x, story) }) {
		reasons = append(reasons, fmt.Sprintf("merge queue batch %s kept no heads for %s, so the commit it verified it at is not known; the batch must be built again from the main branch", b.ID, story))
	}
	if l != nil && l.Head != "" {
		main, at, err := mainHead(r, repo, fmt.Sprintf("check that %s may land from merge queue batch %s", story, b.ID))
		if err != nil {
			return head, reasons, nil, err
		}
		if at != l.Head {
			if why := mainMovedBy(r, repo, b, l.Head, at); why != "" {
				reasons = append(reasons, fmt.Sprintf("the main branch %s is at %s, not at %s, where merge queue batch %s's landing left it, and %s; main moved other than by the batch's landing, so flai serve drops the batch and builds it again from the new main", main, short(at), short(l.Head), b.ID, why))
			}
		}
	}
	return head, reasons, acts, nil
}

// heldBy are the files that held story back from l, as the landing recorded
// them; none when it recorded none.
func (l *Landing) heldBy(story string) []string {
	for _, h := range l.HeldBack {
		if sameStory(h.Story, story) {
			return h.Paths
		}
	}
	return nil
}

// branchMoved is why the story of head may not land when its branch is no
// longer at the head batch b rebased a copy of, or cannot be read; "" when it
// is there.
func branchMoved(r execx.Runner, repo *workitem.Repo, b *Batch, head Head) string {
	branch := storygit.Branch(head.Story)
	out, err := r.Run(repo.MainRoot, "git", "rev-parse", "--verify", "--quiet", branch+"^{commit}")
	at := strings.TrimSpace(out)
	if err != nil || at == "" {
		why := "git names no commit"
		if err != nil {
			why = said(err)
		}
		return fmt.Sprintf("cannot read the head of %s to check that it is the head merge queue batch %s verified a copy of: %s; check that git can read the branch", branch, b.ID, why)
	}
	if at != head.Verified {
		return fmt.Sprintf("%s is at %s, not at %s, the head merge queue batch %s rebased a copy of and verified; the branch moved since, so %s lands with a batch built from its new head once its flai verify passes there", branch, short(at), short(head.Verified), b.ID, head.Story)
	}
	return ""
}

// mainHead is the main branch's name and its head in repo's main checkout,
// read through r; doing says what it is read for, in an error.
func mainHead(r execx.Runner, repo *workitem.Repo, doing string) (string, string, error) {
	main, err := storygit.MainBranch(r, repo.MainRoot)
	if err != nil {
		return "", "", fmt.Errorf("%s: find the main branch: %w; check out the main branch in the main checkout", doing, err)
	}
	out, err := r.Run(repo.MainRoot, "git", "rev-parse", "--verify", "--quiet", "refs/heads/"+main+"^{commit}")
	if err != nil || strings.TrimSpace(out) == "" {
		if err == nil {
			err = errors.New("git names no commit")
		}
		return "", "", fmt.Errorf("%s: read the head of %s: %w; check that git can read the main branch", doing, main, err)
	}
	return main, strings.TrimSpace(out), nil
}

// Landed records in the merge queue's state in cacheDir that by accepted
// story at at as the landing of merge queue batch batch: what flai accept
// --batch calls, once it has merged the story, in place of AcceptedByHand.
// The story leaves the queue with OutcomeLanded as its outcome, and, when
// the state's batch is batch and lands it, it is landed in the batch's
// landing, once. It never drops the batch, and changes no other batch.
func Landed(cacheDir, story, batch, by string, at time.Time) (State, error) {
	return Update(cacheDir, func(s *State) error {
		s.Dequeue(story)
		s.RecordOutcome(Outcome{Story: story, Outcome: OutcomeLanded, At: at, Detail: fmt.Sprintf("landed by merge queue batch %s as %s", batch, by)})
		if b := s.Batch; b != nil && b.ID == batch {
			landInLanding(b.Landing, story)
		}
		return nil
	})
}

// landInLanding adds story, as l names it, to l's landed stories, when l
// lands it and it is not landed already.
func landInLanding(l *Landing, story string) {
	if l == nil || slices.ContainsFunc(l.Landed, func(x string) bool { return sameStory(x, story) }) {
		return
	}
	if i := slices.IndexFunc(l.Stories, func(x string) bool { return sameStory(x, story) }); i >= 0 {
		l.Landed = append(l.Landed, l.Stories[i])
	}
}

// DropIfMainMoved drops, as by at at, repo's merge queue batch that is
// verified and not dropped when the main branch's head is not where the
// batch expects it, the head its landing left or, before any landing, the
// commit it was built on, and main moved other than by commits the batch may
// land over (mainMovedBy, ADR-0282), as by an acceptance by hand, so that
// what the batch verified is not what would land; it reports whether it
// dropped it. A main that moved only by commits changing wip paths none of
// the batch's stories change keeps the batch, and the commit it expects does
// not move. Git is read through r. A batch replaced or dropped meanwhile, or
// one expecting another commit by then, is left as it is.
func DropIfMainMoved(r execx.Runner, repo *workitem.Repo, by string, at time.Time) (bool, error) {
	st, err := ReadState(repo.CacheDir())
	if err != nil {
		return false, err
	}
	b := st.Batch
	if b == nil || b.Result == nil || b.Dropped != nil {
		return false, nil
	}
	_, head, err := mainHead(r, repo, "check that the main branch is where merge queue batch "+b.ID+" expects it")
	if err != nil {
		return false, err
	}
	want := expectedMain(b)
	if head == want {
		return false, nil
	}
	why := mainMovedBy(r, repo, b, want, head)
	if why == "" {
		return false, nil
	}
	dropped := false
	if _, err := Update(repo.CacheDir(), func(s *State) error {
		cur := s.Batch
		if cur == nil || cur.ID != b.ID || cur.Dropped != nil || cur.Result == nil || expectedMain(cur) != want {
			return nil
		}
		reason := fmt.Sprintf("the main branch moved from %s to %s while merge queue batch %s waited to land, and %s; it is built again from the new main", short(want), short(head), cur.ID, why)
		cur.Dropped, dropped = &Dropped{Reason: reason, By: by, At: at.UTC()}, true
		return nil
	}); err != nil {
		return false, err
	}
	return dropped, nil
}

// mainMovedBy is why batch b may not land over the commits the main branch
// of repo gained from want, the commit b expects main at, to head, its head
// now: "" when b may (ADR-0282), as when want is an ancestor of head, every
// path changed from want to head is under the manifest's wip folder, and
// none is among the paths b's stories change, from the commit b was built on
// to the rebased head of its last story. Otherwise it says which of those
// fails, naming the paths, or what git could not read, so that the batch is
// dropped. Git is read through r in the main checkout.
func mainMovedBy(r execx.Runner, repo *workitem.Repo, b *Batch, want, head string) string {
	if _, err := r.Run(repo.MainRoot, "git", "merge-base", "--is-ancestor", want, head); err != nil {
		return fmt.Sprintf("%s does not descend from %s", short(head), short(want))
	}
	moved, err := verify.BetweenPaths(r, repo.MainRoot, want, head)
	if err != nil {
		return fmt.Sprintf("what main changed cannot be read: %s", said(err))
	}
	rel, err := filepath.Rel(repo.MainRoot, repo.WipDir())
	if err != nil {
		return fmt.Sprintf("which paths are under the wip folder %s cannot be told: %s", repo.WipDir(), said(err))
	}
	wip := filepath.ToSlash(rel) + "/"
	var outside []string
	for _, p := range moved {
		if !strings.HasPrefix(p, wip) {
			outside = append(outside, p)
		}
	}
	if len(outside) > 0 {
		return fmt.Sprintf("its commits change paths outside %s: %s", wip, fewPaths(outside))
	}
	if len(moved) == 0 {
		return ""
	}
	if len(b.Heads) == 0 || b.Heads[len(b.Heads)-1].Rebased == "" {
		return fmt.Sprintf("the batch kept no rebased heads, so whether its stories change %s cannot be told", fewPaths(moved))
	}
	own, err := verify.BetweenPaths(r, repo.MainRoot, b.Base, b.Heads[len(b.Heads)-1].Rebased)
	if err != nil {
		return fmt.Sprintf("what the batch's stories change cannot be read: %s", said(err))
	}
	var shared []string
	for _, p := range moved {
		if slices.Contains(own, p) {
			shared = append(shared, p)
		}
	}
	if len(shared) > 0 {
		return fmt.Sprintf("its commits change %s paths a story of the batch changes too: %s", wip, fewPaths(shared))
	}
	return ""
}

// fewPaths lists the first three of paths and says how many more there are.
func fewPaths(paths []string) string {
	if len(paths) <= 3 {
		return strings.Join(paths, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(paths[:3], ", "), len(paths)-3)
}

// expectedMain is where b expects the main branch's head: where its landing
// left it, or the commit it was built on before its landing began.
func expectedMain(b *Batch) string {
	if b.Landing != nil && b.Landing.Head != "" {
		return b.Landing.Head
	}
	return b.Base
}

// dropBatch drops repo's merge queue batch id, for reason, as by at at,
// unless it was replaced or dropped already.
func dropBatch(repo *workitem.Repo, id, reason, by string, at time.Time) error {
	_, err := Update(repo.CacheDir(), func(s *State) error {
		if s.Batch == nil || s.Batch.ID != id || s.Batch.Dropped != nil {
			return nil
		}
		s.Batch.Dropped = &Dropped{Reason: reason, By: by, At: at.UTC()}
		return nil
	})
	return err
}

// stallOnMain runs the landing's preflight on repo's main checkout once
// landing story from merge queue batch id failed with failure, and reports
// whether the failure is main's (ADR-0234): when the preflight finds
// something, it holds the queue on it, the batch is kept and marked Stalled
// at story, and it reports true. It reports false, changing no batch, when
// the preflight finds nothing, so that the failure is the stories', and
// when it cannot run, which is logged at warn; and false too when the batch
// was replaced or dropped meanwhile. An error is a stall it could not write.
func stallOnMain(ctx context.Context, d Deps, repo *workitem.Repo, id, story string, failure error) (bool, error) {
	clean, err := preflightLook(ctx, d, repo, true)
	if err != nil {
		d.Log.Warn("merge queue preflight did not run after a failed landing; the batch is dropped", "component", "mergequeue", "batch", id, "story", story, "err", err.Error())
		return false, nil
	}
	if clean {
		return false, nil
	}
	stalled := false
	st, err := Update(repo.CacheDir(), func(s *State) error {
		if b := s.Batch; b != nil && b.ID == id && b.Dropped == nil {
			b.Stalled, stalled = &Stalled{Story: story, Reason: said(failure), At: d.Now().UTC()}, true
		}
		return nil
	})
	if err != nil {
		return false, fmt.Errorf("record that landing %s from merge queue batch %s waits on the main checkout: %w; the preflight holds the queue, and the batch lands on once a look finds main clean", story, id, err)
	}
	if stalled {
		var files []string
		if st.Preflight != nil {
			files = findingFiles(st.Preflight.Findings)
		}
		d.Log.Warn("merge queue landing waits on main; the preflight found the main checkout not clean", "component", "mergequeue", "batch", id, "story", story,
			"files", files, "err", said(failure))
	}
	return stalled, nil
}

// buildOf is the build of batch, as the landing, the bisection, and the
// clean-up work on it.
func buildOf(d Deps, repo *workitem.Repo, batch *Batch) *build {
	return &build{d: d, repo: repo, id: batch.ID, branch: batch.Branch, base: batch.Base, path: filepath.Join(repo.CacheDir(), "worktrees", WorktreeName)}
}

// Land lands the stories of repo's merge queue batch's landing, one at a
// time in queue order, each accepted with accept as whoever enqueued it, and
// reports whether it landed any. Before each it drops the batch when the
// main branch moved (DropIfMainMoved) and stops; it stops too when the batch
// is dropped, has no landing, or every story landed, or when the next story
// is no longer enqueued, as one removed from the queue, whose batch is
// dropped. A story whose change would overwrite files the main checkout has
// not committed is held back, still enqueued, and the rest land (holdBack,
// ADR-0178). Each landing is written as the batch's step as it begins, and once
// it is done the main branch's head is where the landing leaves it. A
// landing that fails runs d.Preflight on the main checkout (ADR-0234): when
// it finds something, the failure is main's, so the preflight holds the
// queue, the batch is kept with its landing and its heads and marked
// Stalled, and Land returns with no error; otherwise, or when the preflight
// cannot run, the batch is dropped, so that the stories not landed are
// batched again from the main branch, and the failure is returned. While the
// preflight holds the queue it lands nothing; once a look clears the hold,
// the landing goes on from the next story not landed, from the commits the
// batch verified, with no tier run, and its stall is cleared. When ctx ends
// it stops with ctx's error, the batch kept, and the next run lands on. It
// does nothing under pull-request acceptance.
func Land(ctx context.Context, d Deps, accept Accepter, repo *workitem.Repo) (bool, error) {
	d = withDefaults(d)
	if d.Preflight == nil {
		d.Preflight = MainPreflight(d.Runner, d.Now, d.Log)
	}
	if repo.Manifest.Acceptance.PullRequest() {
		return false, nil
	}
	landed := false
	for {
		if err := ctx.Err(); err != nil {
			return landed, err
		}
		if dropped, err := DropIfMainMoved(d.Runner, repo, queueBy, d.Now()); err != nil || dropped {
			return landed, err
		}
		st, err := ReadState(repo.CacheDir())
		if err != nil {
			return landed, err
		}
		batch := st.Batch
		if batch == nil || batch.Dropped != nil || st.PreflightHeld() {
			return landed, nil
		}
		story, ok := batch.Landing.Next()
		if !ok {
			return landed, nil
		}
		en, ok := st.EnqueuedAs(story)
		if !ok {
			// Remove drops the batch as it takes the story out; this keeps a
			// state edited by hand from waiting on a story no one enqueued
			reason := fmt.Sprintf("%s is no longer enqueued, so merge queue batch %s does not land it; the stories not landed are batched again from the main branch", story, batch.ID)
			return landed, dropBatch(repo, batch.ID, reason, queueBy, d.Now())
		}
		held, err := OverwrittenBy(d.Runner, repo, story)
		if err != nil {
			return landed, err
		}
		if len(held) > 0 {
			if err := holdBack(d, repo, batch.ID, story, held); err != nil {
				return landed, err
			}
			continue
		}
		b := buildOf(d, repo, batch)
		var resumed *Stalled
		if err := b.update(func(_ *State, batch *Batch) {
			batch.Step, resumed, batch.Stalled = StepLanding+" "+story, batch.Stalled, nil
		}); err != nil {
			return landed, err
		}
		if resumed != nil {
			d.Log.Info("merge queue batch lands again without a new verification; main is clean", "component", "mergequeue", "batch", batch.ID, "story", story,
				"stalled_at", resumed.Story, "waited", d.Now().Sub(resumed.At).Round(time.Second).String())
		}
		if err := accept(ctx, story, en.By, batch.ID); err != nil {
			if ctx.Err() != nil {
				return landed, ctx.Err()
			}
			if stalled, serr := stallOnMain(ctx, d, repo, batch.ID, story, err); serr != nil || stalled {
				return landed, serr
			}
			reason := fmt.Sprintf("landing %s failed: %s; the stories not landed are batched again from the main branch", story, said(err))
			if derr := dropBatch(repo, batch.ID, reason, queueBy, d.Now()); derr != nil {
				return landed, fmt.Errorf("land %s from merge queue batch %s as %s: %w; and drop the batch: %w", story, batch.ID, en.By, err, derr)
			}
			d.Log.Warn("merge queue batch dropped; a landing failed", "component", "mergequeue", "batch", batch.ID, "story", story, "by", en.By)
			return landed, actions.WithActions(fmt.Errorf("land %s from merge queue batch %s as %s: %w; the batch is dropped and its stories not landed are batched again from the main branch: fix what stopped the acceptance, or accept %s by hand with flai accept %s", story, batch.ID, en.By, err, story, story), actions.Accept(story))
		}
		landed = true
		_, head, err := mainHead(d.Runner, repo, fmt.Sprintf("record where landing %s from merge queue batch %s left the main branch", story, batch.ID))
		if err != nil {
			return landed, err
		}
		if err := b.update(func(_ *State, batch *Batch) {
			if batch.Landing != nil {
				batch.Landing.Head = head
				landInLanding(batch.Landing, story) // an older flai accept --batch does not
			}
		}); err != nil {
			return landed, err
		}
		d.Log.Debug("merge queue story landed", "component", "mergequeue", "batch", batch.ID, "story", story, "by", en.By, "head", head)
	}
}

// OverwrittenBy lists the files the main checkout of repo has not committed
// outside the shared set that story's change, its branch from the commit it
// shares with the main branch, would overwrite, read through r (ADR-0178). A
// file in the shared set, under wip, design, or the shared paths, holds the
// story back from nothing: the landing commits it (ADR-0248). flai serve's
// landing of a story the validating lane verified reads it too, to hold the
// story in the lane rather than return it to review (ADR-0394 choice 7).
func OverwrittenBy(r execx.Runner, repo *workitem.Repo, story string) ([]string, error) {
	what := "check which uncommitted files of the main checkout landing " + story + " would overwrite"
	_, head, err := mainHead(r, repo, what)
	if err != nil {
		return nil, err
	}
	d, err := storygit.DirtyMain(r, repo)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", what, err)
	}
	paths, err := storygit.ChangedAmong(r, repo.MainRoot, head, storygit.Branch(story), d.Rest)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", what, err)
	}
	return paths, nil
}

// holdBack holds story back from the landing of merge queue batch id, with
// paths, the files the main checkout has not committed that its change would
// overwrite, and records it as the story's outcome, OutcomeHeldBack. The
// story stays enqueued: the queue's eligibility keeps it out of a batch until
// the files are clean (ADR-0178). A batch replaced, dropped, or holding it
// back already is left as it is.
func holdBack(d Deps, repo *workitem.Repo, id, story string, paths []string) error {
	held := false
	if _, err := Update(repo.CacheDir(), func(s *State) error {
		b := s.Batch
		if b == nil || b.ID != id || b.Dropped != nil || b.Landing == nil || b.Landing.Holds(story) {
			return nil
		}
		b.Landing.HeldBack = append(b.Landing.HeldBack, LeftOut{Story: story, Paths: paths})
		s.RecordOutcome(Outcome{Story: story, Outcome: OutcomeHeldBack, At: d.Now(), Detail: HeldBackText(story, paths)})
		held = true
		return nil
	}); err != nil {
		return err
	}
	if held {
		d.Log.Warn("merge queue story held back; its change would overwrite uncommitted files in the main checkout", "component", "mergequeue", "batch", id, "story", story, "paths", paths, "free", FreeCommand(paths))
	}
	return nil
}

// HeldBackText says, for the operator, that story's change would overwrite
// paths, which the main checkout has not committed, so the queue holds it
// back; that the button HeldBackActions carries sets them aside in a stash
// named for the hold, after which the story is batched; and how the changes
// come back. It names no command to type: the reason's Command keeps the
// one a reader in a shell runs (ADR-0178, ADR-0402 § 3).
func HeldBackText(story string, paths []string) string {
	return fmt.Sprintf("%s's change would overwrite %s, which the main checkout has not committed, so the merge queue holds it back (ADR-0178). The button %s keeps them in a stash named for this hold, after which the queue batches %s; committing them does the same. %s",
		story, strings.Join(paths, ", "), actions.SetChangesAsideLabel, story, RestoreWords)
}

// RestoreWords say, for the operator, how changes a dirty-main hold's Set the
// changes aside kept in a stash come back once the story has landed: no
// button restores a stash, so it is a step in a shell on the host.
const RestoreWords = "To get them back once the story has landed, restore them from that stash, found by its name, in a shell on the host: no button restores a stash."

// HeldBackActions are the steps HeldBackText names for story, held back by
// paths, as actions: Set the changes aside of those paths.
func HeldBackActions(story string, paths []string) []actions.Action {
	return []actions.Action{actions.SetChangesAside(actions.HoldDirtyMain, story, paths)}
}

// FreeCommand is the command that sets paths aside in the main checkout,
// freeing a story they hold back: git stash push with each path, quoted for
// the shell where it needs it.
func FreeCommand(paths []string) string {
	quoted := make([]string, len(paths))
	for i, p := range paths {
		quoted[i] = shellQuote(p)
	}
	return "git stash push -- " + strings.Join(quoted, " ")
}

// shellQuote is p as a POSIX shell word: as it is when it holds only
// letters, digits, and ./_-, else single quoted.
func shellQuote(p string) string {
	if p != "" && strings.Trim(p, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789./_-") == "" {
		return p
	}
	return "'" + strings.ReplaceAll(p, "'", `'\''`) + "'"
}

// Advance takes repo's merge queue batch, once RunBatch has verified it, one
// step on, and reports whether it did anything. A batch whose main branch
// moved is dropped (DropIfMainMoved), and RunBatch builds it again. A batch
// that passed lands every story; one that failed is bisected (RunBisect), the
// story it fails with sent back (SendBack), and the stories before it
// landed; with Land, accepting each with accept. A landing that failed on
// the main checkout's state keeps the batch, which lands nothing while the
// preflight holds the queue and lands on without a new verification once a
// look clears the hold (ADR-0234). Once every story the batch
// lands has landed, its worktree and branch are removed and the state left
// with no batch, so that RunBatch batches the stories still enqueued, those
// after a failing one among them. A bisection that cannot run drops the
// batch and is returned. It does nothing under pull-request acceptance, with
// no batch, one dropped, which RunBatch replaces, or one not verified yet.
func Advance(ctx context.Context, d Deps, accept Accepter, repo *workitem.Repo) (bool, error) {
	d = withDefaults(d)
	if repo.Manifest.Acceptance.PullRequest() {
		return false, nil
	}
	st, err := ReadState(repo.CacheDir())
	if err != nil {
		return false, err
	}
	batch := st.Batch
	if batch == nil || batch.Dropped != nil || batch.Result == nil {
		return false, nil
	}
	if dropped, err := DropIfMainMoved(d.Runner, repo, queueBy, d.Now()); err != nil || dropped {
		return dropped, err
	}
	b := buildOf(d, repo, batch)
	did := false
	if batch.Result.Passed && batch.Landing == nil {
		if err := b.update(func(_ *State, batch *Batch) {
			if batch.Landing == nil {
				batch.Landing = &Landing{Stories: slices.Clone(batch.Stories), Landed: []string{}, Head: batch.Base}
			}
		}); err != nil {
			return did, err
		}
		did = true
	}
	sentBack := ""
	if !batch.Result.Passed {
		ran, err := RunBisect(ctx, d, repo)
		did = did || ran
		if err != nil {
			if ctx.Err() == nil {
				if derr := dropBatch(repo, batch.ID, said(err), queueBy, d.Now()); derr != nil {
					return did, fmt.Errorf("%w; and drop the batch: %w", err, derr)
				}
			}
			return did, err
		}
		if st, err = ReadState(repo.CacheDir()); err != nil {
			return did, err
		}
		cur := st.Batch
		if cur == nil || cur.ID != batch.ID || cur.Dropped != nil || !cur.Bisect.Found() {
			return did, nil
		}
		if !cur.Bisect.SentBack {
			if _, err := SendBack(d, repo); err != nil {
				return did, err
			}
			did = true
		}
		sentBack = cur.Bisect.Failing
	}
	landed, err := Land(ctx, d, accept, repo)
	did = did || landed
	if err != nil {
		return did, err
	}
	if st, err = ReadState(repo.CacheDir()); err != nil {
		return did, err
	}
	cur := st.Batch
	if cur == nil || cur.ID != batch.ID || cur.Dropped != nil || cur.Landing == nil {
		return did, nil
	}
	if _, more := cur.Landing.Next(); more {
		return did, nil
	}
	if err := b.clean(cur); err != nil {
		return did, err
	}
	if _, err := Update(repo.CacheDir(), func(s *State) error {
		if s.Batch != nil && s.Batch.ID == batch.ID {
			s.Batch = nil
		}
		return nil
	}); err != nil {
		return did, err
	}
	d.Log.Info("merge queue batch landed", "component", "mergequeue", "batch", batch.ID, "landed", cur.Landing.Landed, "held_back", heldStories(cur.Landing), "sent_back", sentBack)
	return true, nil
}

// heldStories are the stories l holds back, in the order they were held.
func heldStories(l *Landing) []string {
	ids := make([]string, 0, len(l.HeldBack))
	for _, h := range l.HeldBack {
		ids = append(ids, h.Story)
	}
	return ids
}
