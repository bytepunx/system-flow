package verify

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// BehindMainResult is what the acceptance's gate verify_behind_main finds of
// a story's last passing flai verify against the paths the main branch
// brought in since it ran (ADR-0291, ADR-0303, ADR-0330); flai serve's look
// for stories behind main reads it too (S-1010).
type BehindMainResult struct {
	// Reported is true when the story's last flai verify report was read and
	// passed, so that the result judges the paths main brought in since it;
	// false when need is nil, there is no report, it did not pass, or it
	// cannot be read, which Why then names.
	Reported bool
	// Shared are the paths main brought in since From, as Brought counts them,
	// that the report's change set holds as they are: the paths a rebase of
	// the story's branch could stop on, in main's order; nil when none is or
	// the report recorded no change set.
	Shared []string
	// Stale are the tiers of the suites the acceptance needs that the report
	// ran and that the main paths overlapping its change set send back, in
	// the report's order; nil when none is.
	Stale []string
	// Why is why Stale are stale, as a sentence fragment, or, with no Stale,
	// why the gate cannot tell, naming the error, so that it never opens
	// unread; "" when nothing is sent back.
	Why string
	// Main is the main branch, as the main checkout names it; "" when it
	// cannot be found or the gate did not look.
	Main string
	// From is the commit the report ran over, its merge base or else its
	// base commit; "" when the report records neither.
	From string
	// Brought counts the paths Main brought in since From, those under flai's
	// folders left out but for those the report's branch changes
	// (MainPathsSince).
	Brought int
	// Overlap are the paths of those that overlap the report's change set
	// (OverlappingPaths), every one of them for a report that recorded none.
	Overlap []string
}

// BehindMain is the judgement of verify_behind_main for story id's last flai
// verify report: the tiers of the suites need names that it ran and that the
// paths the main branch brought in since its merge base and that overlap the
// story's change set send back (ADR-0303, ADR-0312 §3), with the tiers its
// worktree's manifest declares, or the main checkout's when it has no
// worktree, selected over the main checkout, and why they are stale, as a
// sentence fragment; nothing when need is nil, there is no report, the report
// did not pass, or nothing main brought in overlaps the change set and sends
// such a tier back. A report, a main, or tiers that cannot be read is Why,
// naming the error, so the gate never opens unread. The acceptance's gate,
// flai verify --sync-only --as-acceptance (ADR-0330 §2), and flai serve's
// look for stories behind main (S-1010) share it.
func BehindMain(r execx.Runner, repo *workitem.Repo, id string, need *workflow.Suites) BehindMainResult {
	return BehindMainWhen(r, repo, id, need, false)
}

// BehindMainWhen is BehindMain for the acceptance of the workflow's
// transition with the accept effect, whose verify may give when, read while
// the merge queue can batch (batches): it sends back no tier of a suite that
// when leaves to the batch for the story, its claim and the paths its last
// flai verify recorded changed matching none of the suite's patterns, since
// the acceptance needs it only for a story they match and the batch runs it
// again over the main it lands on (ADR-0359 §2, §3). While the queue cannot
// batch, or with no when, it judges as BehindMain. The preview's
// verify_behind_main and flai serve's look for stories behind main (S-1010)
// call it, so both read the same paths, leave-outs, and overlap.
func BehindMainWhen(r execx.Runner, repo *workitem.Repo, id string, need *workflow.Suites, batches bool) BehindMainResult {
	return behindMainSince(r, repo, id, need, batches, "")
}

// BehindMainSince is BehindMain judged from the commit of the main branch
// from rather than from the merge base the story's last flai verify report
// recorded, the report still giving the change set and the tiers it ran: a
// validating lane's state job judges main's moves since the commit its
// rebase ran over, which does not move with each look, as ADR-0282 §3 says
// of a batch, with the gate's own paths, leave-outs, and overlap (ADR-0394
// choice 6). An empty from judges as BehindMain.
func BehindMainSince(r execx.Runner, repo *workitem.Repo, id string, need *workflow.Suites, from string) BehindMainResult {
	return behindMainSince(r, repo, id, need, false, from)
}

// behindMainSince is BehindMainWhen judged from from, or from the report's
// merge base when from is "".
func behindMainSince(r execx.Runner, repo *workitem.Repo, id string, need *workflow.Suites, batches bool, from string) BehindMainResult {
	if need == nil {
		return BehindMainResult{}
	}
	rep, ok, err := LastReport(repo, id)
	if err != nil {
		return BehindMainResult{Why: fmt.Sprintf("cannot %v", err)}
	}
	if !ok || !rep.Passed {
		return BehindMainResult{}
	}
	if from != "" {
		rep.MergeBase = from
	}
	return behindMainOf(r, repo, storyCheckout(repo, id), rep, need, batches)
}

// behindMainOf is BehindMainWhen for the passing report rep, its change set
// read in the story's checkout at root as well as the main checkout.
func behindMainOf(r execx.Runner, repo *workitem.Repo, root string, rep Report, need *workflow.Suites, batches bool) BehindMainResult {
	res := BehindMainResult{Reported: true, From: rep.MergeBase}
	if res.From == "" {
		res.From = rep.BaseCommit
	}
	main, paths, why := mainPathsSinceVerify(r, repo, rep)
	res.Main, res.Brought = main, len(paths)
	res.Shared = sharedPaths(rep.Paths, paths)
	if why != "" || len(paths) == 0 {
		res.Why = why
		return res
	}
	res.Overlap = overlappingMainPaths(repo, root, rep.Paths, paths)
	if len(res.Overlap) == 0 {
		return res
	}
	tiers, err := CheckoutTiers(root)
	if err != nil {
		res.Why = fmt.Sprintf("cannot read the tiers of %s: %v", relTo(mainRoot(repo), root), err)
		return res
	}
	if batches {
		_, left := repo.StoryAcceptSuites(rep.Story, rep.Paths, true)
		need = withoutSuites(need, left, tiers)
	}
	res.Stale = StaleTiersOf(os.DirFS(mainRoot(repo)), tiers, rep, res.Overlap, need)
	if len(res.Stale) > 0 {
		res.Why = behindMainWhy(rep, res)
	}
	return res
}

// sharedPaths are the paths of main's that the change set changed holds as
// they are, in main's order; nil when none is.
func sharedPaths(changed, paths []string) []string {
	var out []string
	for _, p := range paths {
		if slices.Contains(changed, p) {
			out = append(out, p)
		}
	}
	return out
}

// withoutSuites is need less the suites left, as a gate that judges tiers by
// their suite reads it: a list without them; all, while left names any, as
// the list of the suites of tiers, each once in their order, without them;
// need itself when left is empty or need is nil.
func withoutSuites(need *workflow.Suites, left []string, tiers []Tier) *workflow.Suites {
	if need == nil || len(left) == 0 {
		return need
	}
	out := &workflow.Suites{Line: need.Line}
	names := need.Names
	if need.All {
		names = nil
		for _, t := range tiers {
			if s := t.SuiteOrName(); !slices.Contains(names, s) {
				names = append(names, s)
			}
		}
	}
	for _, s := range names {
		if !slices.Contains(left, s) {
			out.Names = append(out.Names, s)
		}
	}
	return out
}

// mainPathsSinceVerify is the main branch and the paths it brought in since
// rep's merge base, those under flai's folders left out, or why they cannot
// be listed.
func mainPathsSinceVerify(r execx.Runner, repo *workitem.Repo, rep Report) (string, []string, string) {
	root := mainRoot(repo)
	main, err := storygit.MainBranch(r, root)
	if err != nil {
		return "", nil, fmt.Sprintf("cannot find the main branch to tell what it brought in since its last flai verify: %v", err)
	}
	paths, err := MainPathsSince(r, root, rep, main, storygit.FlaiFolders(repo.Manifest))
	if err != nil {
		return "", nil, fmt.Sprintf("cannot %v", err)
	}
	return main, paths, ""
}

// storyCheckout is story id's worktree when it has one, else the main
// checkout.
func storyCheckout(repo *workitem.Repo, id string) string {
	root := repo.WorktreePath(id)
	if _, err := os.Stat(root); err != nil {
		return mainRoot(repo)
	}
	return root
}

// overlappingMainPaths are the paths of main's that overlap the change set
// changed, as a report recorded it or a run read it, read in the main
// checkout and in the story's checkout at root (ADR-0303). The acceptance's
// gate and flai verify --as-acceptance's reuse across a rebase share it.
func overlappingMainPaths(repo *workitem.Repo, root string, changed, paths []string) []string {
	// A report from before the change set was recorded cannot tell what
	// overlaps it: every path counts, so the gate never opens unread.
	if len(changed) == 0 {
		return paths
	}
	return OverlappingPaths(os.DirFS(mainRoot(repo)), os.DirFS(root), changed, paths)
}

// behindMainWhy is why the tiers res sends back of rep are stale, as a
// sentence fragment: how many of the paths main brought in overlap the
// story's change set, and the first of them.
func behindMainWhy(rep Report, res BehindMainResult) string {
	noun := "paths"
	if res.Brought == 1 {
		noun = "path"
	}
	return fmt.Sprintf("its last flai verify, at %s, ran over %s at %s, and %d of the %d %s %s brought in since overlap its change set and send back %s, which that verify ran: %s",
		shortHash(rep.Commit), res.Main, shortHash(res.From), len(res.Overlap), res.Brought, noun, res.Main, strings.Join(res.Stale, ", "), firstPaths(res.Overlap, 3))
}

// firstPaths is the first n of paths joined, and how many more there are.
func firstPaths(paths []string, n int) string {
	if len(paths) <= n {
		return strings.Join(paths, ", ")
	}
	return fmt.Sprintf("%s, and %d more", strings.Join(paths[:n], ", "), len(paths)-n)
}

// relTo shows a path relative to root when possible, as the commands do.
func relTo(root, p string) string {
	if r, err := filepath.Rel(root, p); err == nil {
		return r
	}
	return p
}

// asAcceptance judges, for flai verify --sync-only --as-acceptance, a branch
// whose sync step found it lacking commits of the main branch outside flai's
// folders, which stop is, and fix the way out, by the acceptance's gate
// against the story's last passing report at the worktree's head (ADR-0330
// §1): it passes, its note saying main moved, by how many paths, and that
// none sends back a tier, when the gate sends none back; else it stops,
// naming the tiers and the first overlapping paths, which v.mainSendsBack keeps
// for the last line, or why it cannot tell.
func (v *storyRun) asAcceptance(stop, fix string) []Finding {
	stopped := func(why string) []Finding {
		return []Finding{{Name: StepSync, Message: stop + "; " + why + "; " + fix}}
	}
	rep, ok, err := LastReport(v.opts.Project, v.story)
	switch {
	case err != nil:
		return stopped(fmt.Sprintf("cannot judge it as the acceptance's verify_behind_main does: cannot %v", err))
	case !ok || !rep.Passed || rep.Commit != v.commit:
		return stopped(fmt.Sprintf("cannot judge it as the acceptance's verify_behind_main does: no flai verify of %s passed at its head %s", v.story, shortHash(v.commit)))
	}
	res := behindMainOf(v.opts.Git, v.opts.Project, v.worktree, rep, workitem.AcceptSuites(v.opts.Project.Flow(), workitem.Story), v.opts.LeaveToQueue)
	switch {
	case len(res.Stale) > 0:
		v.mainSendsBack = fmt.Sprintf("sends back %s for %s", strings.Join(res.Stale, ", "), firstPaths(res.Overlap, 3))
		return []Finding{{Name: StepSync, Message: stop + "; " + fix + "; it " + v.mainSendsBack}}
	case res.Why != "":
		return stopped("cannot judge it as the acceptance's verify_behind_main does: " + res.Why)
	}
	since := shortHash(res.From)
	if since == "" {
		since = "its last flai verify, at " + shortHash(rep.Commit)
	}
	v.note = fmt.Sprintf("%s moved by %s since %s, none of which sends back a tier its last flai verify ran (ADR-0330)", v.base, plural(res.Brought, "path"), since)
	return nil
}
