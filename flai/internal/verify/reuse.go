package verify

import (
	"fmt"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/verifyrecord"
)

// reuse is what a run keeps of the story's last report: kept holds, for each
// selected tier in its order, the step the run keeps, reused or skipped, or
// nil when the tier runs; noteAt names the first tier the main branch's new
// paths send back, whose step carries note, "" when they send back none; and
// notes are those of the tiers that the branch's new commits select, by their
// index, each for its step when it runs.
type reuse struct {
	kept   []*Step
	noteAt string
	note   string
	notes  map[int]string
	// unclean are the suites with a tier reused from an entry whose run had
	// something uncommitted.
	unclean map[string]bool
}

// reusable is what the story's last report lets this run reuse of the
// selected tiers, judged tier by tier wherever each stands in their order
// (ADR-0342 §5): each tier is paired with its entry in the report's record of
// its suite, and is Reused, with the time of the run that ran it, when that
// entry shows it passed or reused; a tier another selected tier covers, whose
// entry shows it skipped, stays Skipped. Pairing by name lets a run that
// leaves tiers to the queue reuse what one that ran them passed, and the
// other way round, since the fingerprint is the same (ADR-0174, I-0203).
// listed is the run's tiers, run and left to the queue, as the fingerprint
// hashes them. Every tier runs with Fresh or with no last report. A tier
// runs whose entry shows it failed, not reached, or left Queued to the merge
// queue, or whose suite the report holds no entry of, or an entry with
// another fingerprint or other tiers in another order; the tiers after it
// are judged as ever. At the head and base commit of the suite's entry that
// is all (S-0341). At another, it reuses the suite only when the branch's
// own change, its patch id, is the same, and runs again each tier that the
// paths the main branch brought in between the two merge bases select, but
// for paths under flai's folders the branch does not change (ADR-0135,
// ADR-0342), and, with AsAcceptance, but for those that do not overlap the
// branch's change set (ADR-0303, S-0867), as the branch's own select its
// tiers, and each that covers one they select. The first of those carries
// the note of why they run again, and the first tier it reuses across the
// main branch's new commits says why it could (ADR-0156, ADR-0312 §7).
//
// A suite whose entry is at a commit the head descends from, on the same base
// commit, is judged by the branch's new commits instead, where newCommitsSince
// allows it: each tier their paths select runs again, with a note saying so,
// and every other is reused as its own entry shows it, whatever the suite's
// fingerprint and tiers were, carried, the first with a note (ADR-0415). A
// tier another selected tier covers is not reused while that one runs, which
// runs in its place.
func (v *storyRun) reusable(selected, listed []Selected) reuse {
	r := reuse{kept: make([]*Step, len(selected)), notes: map[int]string{}, unclean: map[string]bool{}}
	if v.opts.Fresh || v.baseCommit == "" {
		return r
	}
	last, ok, err := LastReport(v.opts.Project, v.story)
	if err != nil || !ok {
		return r
	}
	// the last run's tier steps by name, whose command, duration, and log a
	// tier it ran or reused keeps when reused again
	ran := map[string]Step{}
	for _, s := range last.Steps {
		if _, seen := ran[s.Name]; s.Tier && !seen {
			ran[s.Name] = s
		}
	}
	gates := map[string]suiteGate{}
	var sent []string
	var sentGate suiteGate
	for i, sel := range selected {
		name := sel.Tier.SuiteOrName()
		g, seen := gates[name]
		if !seen {
			g = v.gate(last.SuiteRuns, name, selected, listed)
			gates[name] = g
		}
		if !g.ok {
			continue
		}
		t, ok := g.suite.Tier(sel.Tier.Name)
		if !ok {
			continue
		}
		if g.sentBack[t.Name] {
			if sent == nil {
				r.noteAt, sentGate = t.Name, g
			}
			sent = append(sent, t.Name)
			continue
		}
		if g.gained != nil && len(g.gained.selects[t.Name]) > 0 {
			continue
		}
		// a state whose entry runs something takes no tier that did not run
		// at the head or at the same change (ADR-0415 §6)
		if t.Carried && v.stateRuns {
			continue
		}
		s, lastRan := reusedStep(ran, t, sel)
		// A tier another selected tier covers ran nothing, so it is not
		// reused: it stays Skipped (S-0342).
		if t.State == verifyrecord.Skipped && sel.CoveredBy != "" {
			s.State, s.CoveredBy, s.ReusedFrom, s.Carried = Skipped, sel.CoveredBy, nil, false
			r.kept[i] = &s
			continue
		}
		if t.State != verifyrecord.Passed && t.State != verifyrecord.Reused {
			continue
		}
		from := g.suite.RanAt.UTC()
		if lastRan {
			from = last.RanAt.UTC()
		}
		if t.State == verifyrecord.Reused && t.ReusedFrom != nil {
			from = t.ReusedFrom.UTC()
		}
		s.State, s.ReusedFrom, s.CoveredBy = Reused, &from, ""
		s.Carried = t.Carried || g.gained != nil
		r.kept[i] = &s
	}
	v.coverAgain(&r, selected)
	for i, sel := range selected {
		name := sel.Tier.SuiteOrName()
		if r.kept[i] != nil && r.kept[i].State == Reused && !gates[name].suite.Clean {
			r.unclean[name] = true
		}
	}
	v.noteReuse(&r, selected, gates)
	if sent != nil {
		r.note = v.sentBackNote(sent, sentGate)
	}
	return r
}

// coverAgain gives up each tier r reuses that another selected tier covers
// when that one runs: it runs in its place, and the covered one is skipped.
func (v *storyRun) coverAgain(r *reuse, selected []Selected) {
	for i, sel := range selected {
		if r.kept[i] == nil || r.kept[i].State != Reused || sel.CoveredBy == "" {
			continue
		}
		if !r.keeps(selected, sel.CoveredBy) {
			r.kept[i] = nil
		}
	}
}

// keeps reports whether r reuses or skips the selected tier of that name.
func (r reuse) keeps(selected []Selected, name string) bool {
	i := slices.IndexFunc(selected, func(s Selected) bool { return s.Tier.Name == name })
	return i >= 0 && r.kept[i] != nil
}

// noteReuse puts on the first tier r reuses across the main branch's new
// commits, and on the first it reuses past the branch's own since each commit
// a suite's entry is at, why it could, and makes the note of each tier that
// the branch's new commits select (ADR-0156, ADR-0415 §7).
func (v *storyRun) noteReuse(r *reuse, selected []Selected, gates map[string]suiteGate) {
	noted := map[string]bool{}
	for i, sel := range selected {
		g := gates[sel.Tier.SuiteOrName()]
		if !g.ok || !g.moved {
			continue
		}
		kept := r.kept[i]
		if kept == nil {
			if g.gained != nil && len(g.gained.selects[sel.Tier.Name]) > 0 {
				cover := ""
				if sel.CoveredBy != "" && r.keeps(selected, sel.CoveredBy) {
					cover = sel.CoveredBy
				}
				t, held := g.suite.Tier(sel.Tier.Name)
				again := held && t.State != verifyrecord.NotReached && t.State != verifyrecord.Queued && t.State != verifyrecord.Skipped
				r.notes[i] = g.gained.selectedNote(sel.Tier.Name, cover, again)
			}
			continue
		}
		since := ""
		if g.gained != nil {
			since = g.gained.since
		}
		if kept.State != Reused || noted[since] {
			continue
		}
		noted[since] = true
		if g.gained != nil {
			kept.Note = g.gained.reusedNote()
		} else {
			kept.Note = v.reusedNote(g)
		}
	}
}

// suiteGate is what a suite's entry in the last report lets a run reuse: ok
// when its tiers may be reused at all, moved when the entry is at another
// head or base commit, the paths the main branch brought in since its merge
// base that count, and the tiers they send back. brought counts every path
// it brought in but those under flai's folders left out, and overlapOnly
// says only those of them that overlap the branch's change set count
// (S-0867). gained is what the branch gained since the entry, when the suite
// is judged by that and not by its patch id (ADR-0415); nil otherwise.
type suiteGate struct {
	ok, moved   bool
	suite       verifyrecord.Suite
	mainPaths   []string
	brought     int
	overlapOnly bool
	sentBack    map[string]bool
	gained      *newCommits
}

// gate is the suiteGate of the suite name among the last report's suites:
// not ok when none is recorded, its fingerprint or its tiers and their order
// differ from this run's listed ones of it, or, at another head or base
// commit, the branch's own change may differ or what main brought in since
// cannot be told (ADR-0156). With AsAcceptance, the paths main brought in
// count only when they overlap the branch's change set, as the acceptance's
// verify_behind_main judges them (ADR-0303, S-0867). An entry at a commit the
// head descends from is judged first by what the branch gained since, where
// newCommitsSince allows it, whatever its fingerprint and tiers (ADR-0415).
func (v *storyRun) gate(suites []verifyrecord.Suite, name string, selected, listed []Selected) suiteGate {
	i := slices.IndexFunc(suites, func(s verifyrecord.Suite) bool { return s.Name == name })
	if i < 0 {
		return suiteGate{}
	}
	rec, of := suites[i], ofSuite(listed, name)
	if gained, ok := v.newCommitsSince(rec); ok {
		return suiteGate{ok: true, moved: true, suite: rec, gained: gained}
	}
	if rec.Fingerprint == "" || rec.Fingerprint != fingerprint(v.opts.Tiers, of) || !slices.Equal(rec.TierNames(), tierNames(of)) {
		return suiteGate{}
	}
	g := suiteGate{ok: true, suite: rec, moved: rec.Commit != v.commit || rec.BaseCommit != v.baseCommit}
	if !g.moved {
		return g
	}
	if v.patch == "" || rec.Patch != v.patch || v.mergeBase == "" || rec.MergeBase == "" {
		return suiteGate{}
	}
	if rec.MergeBase != v.mergeBase {
		// what main brought in cannot be told, so nothing is reused
		paths, err := BetweenPaths(v.opts.Git, v.worktree, rec.MergeBase, v.mergeBase)
		if err != nil {
			return suiteGate{}
		}
		g.mainPaths = v.outsideFlaiFolders(paths)
		g.brought = len(g.mainPaths)
		if v.opts.AsAcceptance {
			g.overlapOnly = true
			g.mainPaths = overlappingMainPaths(v.opts.Project, v.worktree, v.paths, g.mainPaths)
		}
	}
	g.sentBack = v.sentBack(selected, g.mainPaths)
	return g
}

// reusedStep is the step a reused tier begins from: the last run's of its
// name, with no note, and lastRan true, when that run ran or reused it, or
// skipped it as its suite's entry t says; else one with the selected tier's
// command, since the entry is an earlier run's. A last run that stopped before
// the tiers skips a covered tier too, over an entry that shows it passed.
func reusedStep(ran map[string]Step, t verifyrecord.Tier, sel Selected) (step Step, lastRan bool) {
	if s, ok := ran[sel.Tier.Name]; ok && (s.State == Passed || s.State == Reused || (s.State == Skipped && t.State == verifyrecord.Skipped)) {
		s.Note = ""
		return s, true
	}
	return Step{Name: sel.Tier.Name, Tier: true, Command: sel.Argv, Dir: sel.Tier.Dir}, false
}

// outsideFlaiFolders leaves out of paths the main branch brought in those
// under flai's folders that the branch does not change: no tier's result
// reads them (ADR-0135, ADR-0342), so they send no tier back, as they hold
// no sync back.
func (v *storyRun) outsideFlaiFolders(paths []string) []string {
	return outsideFolders(paths, storygit.FlaiFolders(v.opts.Project.Manifest), v.paths)
}

// sentBack are the names of the selected tiers that the paths the main
// branch brought in reach: those the paths select as the branch's own select
// its tiers (SelectStory, {importers} included), and the tier that covers
// each of them in this run, which runs in its place (ADR-0156).
func (v *storyRun) sentBack(selected []Selected, mainPaths []string) map[string]bool {
	out := map[string]bool{}
	if len(mainPaths) == 0 {
		return out
	}
	for _, s := range SelectStory(v.opts.FS, v.opts.Tiers, mainPaths) {
		out[s.Tier.Name] = true
	}
	for _, s := range selected {
		if out[s.Tier.Name] && s.CoveredBy != "" {
			out[s.CoveredBy] = true
		}
	}
	return out
}

// sentBackNote says that the tiers names run again because the main
// branch's new paths that g counts select them, or a tier they cover, and
// which paths those are; it does not say the tiers after the first run
// again, since those the paths do not select may be reused (ADR-0342 §5).
func (v *storyRun) sentBackNote(names []string, g suiteGate) string {
	n := len(g.mainPaths)
	if g.overlapOnly {
		return fmt.Sprintf("run again: %d of the %s %s brought in since the last run overlap the branch's change set (ADR-0303) and select %s: %s",
			n, plural(g.brought, "path"), v.base, strings.Join(names, ", "), few(g.mainPaths, 3))
	}
	return fmt.Sprintf("run again: the %s %s brought in since the last run %s %s: %s",
		plural(n, "path"), v.base, selectVerb(n), strings.Join(names, ", "), few(g.mainPaths, 3))
}

// reusedNote says that a tier was reused across the main branch's new
// commits since its suite's entry g last, and why it could be.
func (v *storyRun) reusedNote(g suiteGate) string {
	last := g.suite
	if last.MergeBase == v.mergeBase {
		return fmt.Sprintf("reused though %s moved on: the branch's own change is the same as at %s, and it was not rebased", v.base, shortHash(last.Commit))
	}
	same := fmt.Sprintf("reused across the rebase onto %s: the branch's own change is the same as at %s", v.base, shortHash(last.Commit))
	n := len(g.mainPaths)
	switch {
	case g.brought == 0:
		return fmt.Sprintf("%s, and %s brought in only paths under %s the branch does not change", same, v.base, foldersText(storygit.FlaiFolders(v.opts.Project.Manifest)))
	case g.overlapOnly && n == 0:
		return fmt.Sprintf("%s, and none of the %s %s brought in overlaps its change set (ADR-0303)", same, plural(g.brought, "path"), v.base)
	case g.overlapOnly:
		return fmt.Sprintf("%s, and the %d of the %s %s brought in that overlap its change set (ADR-0303) %s none of the tiers reused",
			same, n, plural(g.brought, "path"), v.base, selectVerb(n))
	}
	return fmt.Sprintf("%s, and the %s %s brought in %s none of the tiers reused", same, plural(n, "path"), v.base, selectVerb(n))
}

// selectVerb is "select" agreeing with n paths.
func selectVerb(n int) string {
	if n == 1 {
		return "selects"
	}
	return "select"
}
