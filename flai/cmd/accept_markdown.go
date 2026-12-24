package cmd

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/preview"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// What flai accept commits passes the lint of the tiers that carry a fix
// command (S-0367, TH-0413): the main checkout's uncommitted files it
// commits, the shared set and never the rest it leaves as it is (ADR-0248),
// are fixed before anything changes, and again before each commit where flai
// wrote them since; the story's branch was fixed by its rebase. What a fix
// leaves refuses the acceptance, naming each file, line, and error, before
// anything changes or before the merge, but for a main-checkout file outside
// wip that the story's change does not touch, which the acceptance leaves
// uncommitted and names (ADR-0328). Each set is linted once: the fix's
// own exit says what it left, so no check runs after it, unless that exit
// cannot say (S-0609).

// lintedFiles are the main checkout's files whose lint the acceptance's
// first fix passed, by their root-relative path, each with the sha256 of its
// content then (S-0609). A later fix before a commit passes over a file
// whose content is the same, since the fix leaves a file that passes as it is.
type lintedFiles map[string][sha256.Size]byte

// unchanged reports whether the file p of the checkout at root still holds
// the content its lint passed with.
func (l lintedFiles) unchanged(root, p string) bool {
	sum, ok := l[p]
	if !ok {
		return false
	}
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
	return err == nil && sha256.Sum256(data) == sum
}

// newLintedFiles records the content of each of the paths of the checkout at
// root that is a file, as lint passed it.
func newLintedFiles(root string, paths []string) lintedFiles {
	l := lintedFiles{}
	for _, p := range paths {
		if data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p))); err == nil {
			l[p] = sha256.Sum256(data)
		}
	}
	return l
}

// uncommittedToLint are what the checkout at root has not committed but the
// paths left, which the acceptance leaves as they are (S-0402, ADR-0248),
// logging at warn when they cannot be listed.
func (a *app) uncommittedToLint(id, root string, left []string) ([]string, bool) {
	paths, err := verify.ChangedPaths(a.runner, root, "")
	if err != nil {
		a.logger().Warn("the lint fix of the acceptance's uncommitted files did not run", "component", "accept", "item", id, "err", err)
		return nil, false
	}
	return verify.WithoutLeft(paths, left), true
}

// previewedToLint are the main checkout's uncommitted files that the preview
// res read before the acceptance changed anything, but the paths left, so
// that the lint before the first change reads git status no second time
// (S-0609). The preview reads repo's main checkout; an acceptance whose
// checkout is another reads its own.
func (a *app) previewedToLint(id string, repo *workitem.Repo, res *preview.Acceptance, left []string) ([]string, bool) {
	if filepath.Clean(repo.Root) != filepath.Clean(repo.MainRoot) {
		return a.uncommittedToLint(id, repo.Root, left)
	}
	return verify.WithoutLeft(slices.Concat(res.SharedUncommitted, res.Uncommitted), left), true
}

// fixUncommitted runs the lint fix before a commit over what the checkout at
// root has not committed but the paths left, as fixPaths does.
func (a *app) fixUncommitted(ctx context.Context, id, root string, left []string, linted lintedFiles) {
	if paths, ok := a.uncommittedToLint(id, root, left); ok {
		a.fixPaths(ctx, id, root, paths, linted)
	}
}

// fixPaths runs the lint fix over the paths of the checkout at root, passing
// over the files linted holds unchanged, and logs at warn what it could not
// do. With none left to fix it runs nothing (S-0609).
func (a *app) fixPaths(ctx context.Context, id, root string, paths []string, linted lintedFiles) {
	var changed []string
	for _, p := range paths {
		if !linted.unchanged(root, p) {
			changed = append(changed, p)
		}
	}
	if len(changed) == 0 {
		return
	}
	fixed, err := verify.CheckoutFix(ctx, root, changed, a.logger())
	if err != nil {
		a.logger().Warn("the lint fix of the acceptance's uncommitted files did not run", "component", "accept", "item", id, "err", err)
		return
	}
	if len(fixed) > 0 {
		a.logger().Info("lint fixed", "component", "accept", "item", id, "paths", strings.Join(fixed, ", "))
	}
}

// unfixedAt is where the lint an acceptance refuses for is to be corrected:
// the checkout the check ran in, which of the two it is, and how the
// refusal's text names it.
type unfixedAt struct {
	root     string // the checkout on disk
	checkout string // verify.CheckoutMain or verify.CheckoutStory
	story    string // the story whose branch it is, for verify.CheckoutStory
	where    string // what holds the lint, as the refusal says it
	fixIn    string // where to correct it, as the refusal says it
}

// refuseUnfixedUncommitted fixes the lint of paths, what the main checkout at
// repo.Root has not committed and the acceptance res of it commits, and
// refuses the acceptance for what the fix left, before anything else
// changes, but for the files leaveUnfixed leaves uncommitted (ADR-0328). The
// fix's own exit says what it left; only when it cannot say is the check run
// after it (S-0609). It answers the files whose lint passed, for the fixes
// before the commits.
func (a *app) refuseUnfixedUncommitted(ctx context.Context, it *workitem.Item, repo *workitem.Repo, res *preview.Acceptance, paths []string) (lintedFiles, error) {
	if len(paths) == 0 {
		return nil, nil
	}
	id, root := it.ID, repo.Root
	at := unfixedAt{root: root, checkout: verify.CheckoutMain, where: "the main checkout's uncommitted files", fixIn: "in the main checkout"}
	var remains verify.Result
	out, err := verify.CheckoutFixRemaining(ctx, root, paths, a.logger())
	switch {
	case err != nil:
		a.logger().Warn("the lint fix of the acceptance's uncommitted files did not run", "component", "accept", "item", id, "err", err)
		remains = a.checkUnfixed(ctx, id, paths, at)
	case !out.Known():
		remains = a.checkUnfixed(ctx, id, paths, at)
	default:
		remains = out.Remains
	}
	fixed := err == nil
	if fixed && len(out.Changed) > 0 {
		a.logger().Info("lint fixed", "component", "accept", "item", id, "paths", strings.Join(out.Changed, ", "))
	}
	passed, err := a.leaveUnfixed(ctx, it, repo, res, paths, at, remains)
	if err != nil || !fixed {
		return nil, err
	}
	return newLintedFiles(root, passed), nil
}

// leaveUnfixed leaves out of acceptance res the files of paths that remains,
// the lint the fix left, fails and that unfixedLeavable leaves (ADR-0328):
// it moves them from res.SharedUncommitted to res.Uncommitted, records them
// in res.LintLeft, names each with its findings in a step and at warn, and
// checks the rest again, since remains may name only the first of its
// findings. It answers the rest of paths once their lint passes, and refuses
// the acceptance, as ADR-0140 says, for lint the rest still holds.
func (a *app) leaveUnfixed(ctx context.Context, it *workitem.Item, repo *workitem.Repo, res *preview.Acceptance, paths []string, at unfixedAt, remains verify.Result) ([]string, error) {
	var left []string
	var found []verify.FileFinding
	for !remains.Passed {
		findings := verify.FileFindings(at.root, at.checkout, at.story, remains)
		files, ok := a.unfixedLeavable(it, repo, res, paths, remains, findings)
		if !ok {
			return nil, unfixedError(it.ID, at, remains)
		}
		left, found = append(left, files...), append(found, findings...)
		paths = verify.WithoutLeft(paths, files)
		remains = a.checkUnfixed(ctx, it.ID, paths, at)
	}
	if len(left) == 0 {
		return paths, nil
	}
	res.SharedUncommitted = verify.WithoutLeft(res.SharedUncommitted, left)
	for _, p := range left {
		if !slices.Contains(res.Uncommitted, p) {
			res.Uncommitted = append(res.Uncommitted, p)
		}
	}
	res.LintLeft = append(res.LintLeft, left...)
	lines := make([]string, 0, len(found))
	for _, f := range found {
		lines = append(lines, findingLine(f.Tier, verify.Finding{Name: f.Rule, Path: f.Path, Line: f.Line, Message: f.Message}))
	}
	a.acceptStep(it, "lint-left", "left uncommitted, outside wip and the story's change, with lint the fix could not fix: "+strings.Join(lines, "; "))
	a.logger().Warn("uncommitted files left out of the acceptance for lint the fix could not fix", "component", "accept", "item", it.ID, "paths", strings.Join(left, ", "))
	return paths, nil
}

// unfixedLeavable are the files of paths whose findings, those of remains's
// failing tiers, an acceptance leaves uncommitted in place of refusing for
// them (ADR-0328 §1-2), and whether it leaves every one: false when a
// failing tier names no file, or a file it names is not among paths, is
// under the manifest's wip folder, or is one the story's change, the main
// branch to res.Branch from the commit they share, touches. An acceptance
// with no story branch to merge touches no file. When git cannot say what
// the change touches, it is logged at warn and nothing is left.
func (a *app) unfixedLeavable(it *workitem.Item, repo *workitem.Repo, res *preview.Acceptance, paths []string, remains verify.Result, findings []verify.FileFinding) ([]string, bool) {
	for _, t := range remains.Tiers {
		if t.State == verify.Failed && !slices.ContainsFunc(findings, func(f verify.FileFinding) bool { return f.Tier == t.Name }) {
			return nil, false
		}
	}
	wip := strings.TrimSuffix(repo.Manifest.Layout["wip"], "/") + "/"
	var files []string
	for _, f := range findings {
		if !slices.Contains(paths, f.Path) || strings.HasPrefix(f.Path, wip) {
			return nil, false
		}
		if !slices.Contains(files, f.Path) {
			files = append(files, f.Path)
		}
	}
	if len(files) == 0 || res.Branch == "" || res.CommitOnly {
		return files, len(files) > 0
	}
	touched, err := a.touchedByStory(repo, res.Branch, files)
	if err != nil {
		a.logger().Warn("the files the story's change touches were not read", "component", "accept", "item", it.ID, "err", err)
		return nil, false
	}
	return files, len(touched) == 0
}

// touchedByStory are the files the change from the main branch to branch,
// from the commit they share, touches, read in repo's main checkout.
func (a *app) touchedByStory(repo *workitem.Repo, branch string, files []string) ([]string, error) {
	main, err := storygit.MainBranch(a.runner, repo.MainRoot)
	if err != nil {
		return nil, err
	}
	return storygit.ChangedAmong(a.runner, repo.MainRoot, main, branch, files)
}

// refuseUnfixedBranch refuses story id's acceptance for the lint the fix
// after its rebase onto base left in the files its branch changes, before
// the merge: from what that fix's exit said it left, fixed, or, when it did
// not run or cannot say, by the check (S-0609).
func (a *app) refuseUnfixedBranch(repo *workitem.Repo, id, base string, fixed *verify.FixOutcome) error {
	wt := repo.WorktreePath(id)
	where := fmt.Sprintf("the files %s changes", storyBranch(id))
	fixIn := fmt.Sprintf("in %s, commit them on %s,", relPath(repo.MainRoot, wt), storyBranch(id))
	at := unfixedAt{root: wt, checkout: verify.CheckoutStory, story: id, where: where, fixIn: fixIn}
	if fixed != nil && fixed.Known() {
		return a.refuseRemaining(context.Background(), id, nil, at, *fixed)
	}
	paths, err := verify.ChangedPaths(a.runner, wt, base)
	if err != nil {
		a.logger().Warn("the lint of the story branch's files was not checked", "component", "accept", "item", id, "err", err)
		return nil
	}
	return a.refuseUnfixed(context.Background(), id, paths, at)
}

// refuseRemaining refuses id's acceptance for what the fix out says it left
// in at, or, when it cannot say, checks paths as refuseUnfixed does.
func (a *app) refuseRemaining(ctx context.Context, id string, paths []string, at unfixedAt, out verify.FixOutcome) error {
	if !out.Known() {
		return a.refuseUnfixed(ctx, id, paths, at)
	}
	if out.Remains.Passed {
		return nil
	}
	return unfixedError(id, at, out.Remains)
}

// refuseUnfixed runs the check of the tiers that fix over paths in the
// checkout at.root and refuses id's acceptance when it fails; tiers that
// cannot be read are logged at warn and refuse nothing.
func (a *app) refuseUnfixed(ctx context.Context, id string, paths []string, at unfixedAt) error {
	if res := a.checkUnfixed(ctx, id, paths, at); !res.Passed {
		return unfixedError(id, at, res)
	}
	return nil
}

// checkUnfixed is what the check of the tiers that fix finds over paths in
// the checkout at.root; a pass, logged at warn, when the tiers cannot be
// read.
func (a *app) checkUnfixed(ctx context.Context, id string, paths []string, at unfixedAt) verify.Result {
	res, err := verify.CheckoutUnfixed(ctx, at.root, paths)
	if err != nil {
		a.logger().Warn("the lint the fix left was not checked", "component", "accept", "item", id, "checkout", at.root, "err", err)
		return verify.Result{Passed: true}
	}
	return res
}

// unfixedRefusal is the refusal of an acceptance for lint the fix left
// (ADR-0140): its text, and each finding as data for flai accept --json,
// which prints it as flai doc save prints its refusal (S-0378), with the
// action that accepts the story again once they are corrected (ADR-0402).
type unfixedRefusal struct {
	ID string `json:"id"`
	// Reason is the refusal's text, without its rule: prefix.
	Reason   string               `json:"reason"`
	Findings []verify.FileFinding `json:"findings"`
	// Acts are the refusal's actions: Accept again.
	Acts []actions.Action `json:"actions,omitempty"`
}

// Error is the refusal's text as a rule refusal.
func (e *unfixedRefusal) Error() string { return "rule: " + e.Reason }

// Actions are the steps the refusal names for the operator, which the
// command's fatal event carries (ADR-0402 § 2).
func (e *unfixedRefusal) Actions() []actions.Action { return e.Acts }

// unfixedError is the refusal of id's acceptance for the findings of res's
// failing tiers in at, saying where to correct them and to accept again.
func unfixedError(id string, at unfixedAt, res verify.Result) *unfixedRefusal {
	var lines, tiers []string
	for _, t := range res.Tiers {
		if t.State != verify.Failed {
			continue
		}
		tiers = append(tiers, t.Name)
		for _, f := range t.Findings {
			lines = append(lines, "  "+findingLine(t.Name, f))
		}
		if t.Omitted > 0 {
			lines = append(lines, "  and "+plural(t.Omitted, "finding")+" more")
		}
	}
	head := fmt.Sprintf("%s cannot be accepted: %s hold lint the fix of the %s tier could not fix:", id, at.where, strings.Join(tiers, ", "))
	tail := fmt.Sprintf("correct them %s and run flai accept %s again", at.fixIn, id)
	findings := verify.FileFindings(at.root, at.checkout, at.story, res)
	return &unfixedRefusal{ID: id, Reason: strings.Join(append(append([]string{head}, lines...), tail), "\n"), Findings: findings,
		Acts: []actions.Action{actions.Accept(id)}}
}

// acceptRefused is err, or under --json, when err is a refusal for lint the
// fix left, that refusal printed as {"refused": {...}} with exit 4, as flai
// doc save prints its own, so the dashboard can open each file (S-0378); the
// exit keeps the refusal's actions for the fatal event (ADR-0402 § 2).
func (a *app) acceptRefused(err error) error {
	var r *unfixedRefusal
	if !a.jsonOut || !errors.As(err, &r) {
		return err
	}
	_ = a.printJSON(map[string]any{"refused": r})
	return withActions(&exitError{code: exitDocRefused, msg: err.Error()}, errorActions(err)...)
}

// findingLine names one finding of tier as path:line: message, with the
// tier and the finding's own name, or as the tier and its message when the
// finding names no file.
func findingLine(tier string, f verify.Finding) string {
	name := tier
	if f.Name != "" && f.Name != tier {
		name += ", " + f.Name
	}
	msg := strings.ReplaceAll(strings.TrimSpace(f.Message), "\n", "\n    ")
	if f.Path == "" {
		return name + ": " + msg
	}
	loc := f.Path
	if f.Line > 0 {
		loc = fmt.Sprintf("%s:%d", f.Path, f.Line)
	}
	return fmt.Sprintf("%s: %s (%s)", loc, msg, name)
}
