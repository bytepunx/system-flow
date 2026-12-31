package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/buildinfo"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/pending"
	"github.com/bytepunx/system-flow/flai/internal/preview"
	"github.com/bytepunx/system-flow/flai/internal/release"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// planRelease computes the release for an item in the repo.
func (a *app) planRelease(repo *workitem.Repo, it *workitem.Item, deliver string) (*release.Plan, error) {
	return a.planReleaseAt(repo, it, deliver, "")
}

// planReleaseAt computes the plan from the history at root (default: the
// repository root). A dry run of acceptance plans from the story worktree,
// whose branch already holds the commits that the merge will bring to main.
func (a *app) planReleaseAt(repo *workitem.Repo, it *workitem.Item, deliver, root string) (*release.Plan, error) {
	if err := execx.Require(a.runner, "git", "Releases are git tags; install git."); err != nil {
		return nil, err
	}
	var parent *workitem.Item
	if it.Parent != "" {
		parent, _ = repo.Get(it.Parent)
	}
	if root == "" {
		root = repo.Root
	}
	return release.Compute(a.runner, root, repo.Manifest, it, parent, deliver)
}

func (a *app) printPlan(plan *release.Plan) {
	if plan.Skipped != "" {
		fmt.Fprintf(a.out, "%s %s: no release (%s)\n", plan.Item, plan.Title, plan.Skipped)
		for _, u := range plan.Unreleased {
			fmt.Fprintf(a.out, "  %-10s lands on main without a release  [%d files]\n", u.Component, len(u.Files))
		}
		return
	}
	fmt.Fprintf(a.out, "%s %s: %s release from %d commit(s)\n", plan.Item, plan.Title, plan.Level, len(plan.Commits))
	for _, st := range plan.Steps {
		kind := "incidental"
		if st.Delivered {
			kind = "delivered"
		}
		target := st.Tag
		if target == "" {
			target = st.Version + " (version file + changelog)"
		}
		fmt.Fprintf(a.out, "  %-10s %s -> %s  %-6s %s  [%d files]\n", st.Component.Name, st.From, st.To, st.Level, kind, len(st.Files))
		fmt.Fprintf(a.out, "             %s\n", target)
	}
	if len(plan.Untouched) > 0 {
		fmt.Fprintf(a.out, "  %d touched files outside any component (design, docs, wip)\n", len(plan.Untouched))
	}
}

func newReleaseCmd(a *app) *cobra.Command {
	var deliver string
	var dryRun, onlyPending, evaluate, requireMet, requirePending bool
	var judged string
	c := &cobra.Command{
		Use:   "release <id> | --pending [--require-pending] | --evaluate [--require-met]",
		Short: "Compute a release for one item, publish everything accepted since the last release, or say whether a release is due",
		Long: `Per design/conventions/git.md: the component the item delivers to gets the
delivery-type bump (feature story minor, remediation or improvement patch;
an epic none of its own, its stories carry theirs, ADR-0078); every other
component its commits touched gets a patch.
Components come from system-flow.yaml projects; the delivered one from the
item's tags (a project name or one of its tags), the parent's tags, or
--deliver. Code components get an annotated tag <name>/vX.Y.Z on HEAD; the
template component gets its version file and changelog bumped (commit them).

flai accept never does this (S-0087): it only merges, archives, and commits.

flai release --pending computes one release per component, the highest
delivery level among everything accepted and unreleased for it since its last
tag, bumps and commits, tags, and pushes the branch and every tag together,
three tags to a push (I-0026). Run again after a partial failure: what already tagged or
pushed is not redone. Tags on commits the remote already has, such as an
acceptance pushed before it was released, are pushed on their own. This is
the one way accepted work reaches the remote, when you choose (ADR-0067);
flai push --pending, and its auto-publish host action (S-0144), are an
operator's tools outside the workflow.

What is pending is worked out from this clone's tags and branch, and flai
never fetches: publishing is git fetch, then flai release --pending. Before
planning, --pending asks the remote the branch tracks (else origin) for its
release tags (S-0174) and its head of that branch (ADR-0067). When it has a
newer <name>/vX.Y.Z than this clone, or commits on the branch this clone
lacks, nothing is planned, applied, committed, or tagged, and publishing is
refused (exit 3), naming what brings the clone in step: on the dashboard, the
button Take the remote's commits; in a shell, git fetch --tags for the tags,
and for the branch git fetch, then git merge <remote>/<branch> or git rebase
onto it. Then flai release --pending again. When the branch moves after that check
and the push is refused, the release tags the push did not send are deleted
here, since they no longer tag what will be published, and the exit is 3:
git fetch, rebase onto the remote branch or merge it (merge when some tags
already went), verify, and flai release --pending again tags again
(S-0242). When the remote cannot be reached,
--dry-run warns and shows the plan, and publishing is refused. A clone with
no remote publishes locally. An accepted item no plan can
cover, such as one touching two components with no tag saying which it
delivers to, is named with the reason (I-0024).

An agent flai serve started (FLAI_STARTED_BY=flai-serve, or FLAI_STORY set),
such as a story's agent (ADR-0240, ADR-0316), is refused --pending while the
project's push host action is off, which publishing needs: nothing is
applied, tagged, or pushed, and the exit is 4. The push host action is the
operator's to turn on, with flai serve enable push on the host. The
operator's own shell, with neither set, is not held, and neither is
--dry-run, which publishes nothing (S-0423).

With the workflow file's top-level verify_at.publish set (ADR-0312 §6),
--pending runs those suites, or every suite for all, at the checkout's head
once the push host action and the remote's check let it publish and
something is pending, before any version file, changelog, commit, or tag is
written: every tier of each suite, all_only ones too and manual ones not, as
flai test --suite <suite> --all runs them, in the order the file names the
suites, stopping at the first tier that fails. Each tier's whole output is
kept in .flai-cache/publish/<UTC time>/<tier>.log, and the answer names the
folder. When a tier fails, or the suites cannot be run, nothing is applied,
committed, tagged, or pushed, and the exit is 5, the last line naming the
tier, its suite, and its log. With --json the answer's publish_suites gives
the suites, the head, the log folder, and each tier's outcome with its
suite, on failure as on success. --dry-run names the suites and the tiers
they would run, in publish_suites with --json, and runs none. With nothing
pending, or with no publish in the file, as on the baseline, no tier runs
and the answer is as without it. flai push --pending does not run them.

flai release --evaluate says whether system-flow.yaml's orchestration.release
policy is met, why, and the figures it rests on (S-0217): the stories
accepted and not yet released, their count, and their cost of delay per week
summed. A threshold is met when that sum or that count is at or over the
value or count it sets; a story with no value counts but adds nothing to the
sum, and is named. A theme is met when every story of its epic or its tag,
archived or not and cancelled ones aside, is accepted and one at least is
not yet released; the ones not yet accepted are named. Judgement, the
default, is met only with a judgement given: the call is the orchestrator's
or the operator's, and --judged "<reason>" gives it (ADR-0273). Under
judgement a reason makes the evaluation met when a story is accepted and not
yet released; an empty one is none. Under threshold and theme --judged
changes nothing. With orchestration.release.whole_epics set, no policy is met
while a story accepted and not yet released belongs to an epic in neither
review nor done (S-0222); those stories are named with their epics, and
under judgement they are what must not be published. It tags, bumps,
commits, and pushes nothing, and so takes no item and none of --apply,
--pending, --dry-run, or --deliver.

With --require-met, --evaluate prints the same and then exits 2 with the
evaluation's reason when the policy is not met, so a script or a formula
step stops there (ADR-0240); met, it exits 0. It and --judged are refused
without --evaluate.

With --require-pending, --pending that finds nothing pending prints the same
and then exits 2, naming each component's newest release: its tag (or, for
the template, its version and version file), the commit, who made it, and
when, so that a formula step whose publish another publish outran stops
there and says which release covered what was pending (S-0643); with --json
they are in covered_by. A publish that releases something, or pushes what an
earlier run left, exits as without it. With --dry-run it exits 2 the same
way, so the preview matches the step. It is refused without --pending.`,
		Example: `  flai release S-031 --dry-run
  flai release S-031 --deliver flai --apply
  flai release --pending --dry-run
  flai release --pending
  flai release --pending --require-pending --json
  flai release --evaluate --json
  flai release --evaluate --require-met
  flai release --evaluate --require-met --judged "the editor epic is whole and tested"`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if requirePending && !onlyPending {
				return fmt.Errorf("--require-pending says how --pending exits when nothing is pending, so it takes --pending: flai release --pending --require-pending")
			}
			if evaluate {
				return a.evaluateRelease(cmd, args, requireMet, judged)
			}
			if requireMet {
				return fmt.Errorf("--require-met says how --evaluate exits, so it takes --evaluate: flai release --evaluate --require-met")
			}
			if cmd.Flags().Changed("judged") {
				return fmt.Errorf("--judged gives --evaluate a judgement, so it takes --evaluate: flai release --evaluate --require-met --judged \"<reason>\"")
			}
			if onlyPending {
				if len(args) > 0 {
					return fmt.Errorf("--pending publishes everything accumulated, not one item; drop the id")
				}
				return a.publishPending(dryRun, requirePending)
			}
			if len(args) != 1 {
				return fmt.Errorf("an item ID is required, or --pending to publish everything accumulated")
			}
			repo, err := a.project()
			if err != nil {
				return err
			}
			it, err := repo.Get(args[0])
			if err != nil {
				return err
			}
			plan, err := a.planRelease(repo, it, deliver)
			if err != nil {
				return err
			}
			apply, _ := cmd.Flags().GetBool("apply")
			if a.jsonOut && (dryRun || !apply) {
				return a.printJSON(plan)
			}
			a.printPlan(plan)
			if dryRun || !apply || plan.Skipped != "" {
				if !apply && !dryRun && plan.Skipped == "" {
					fmt.Fprintln(a.out, "(plan only; add --apply to create tags and bump version files, or flai release --pending to publish it with everything else accumulated)")
				}
				return nil
			}
			if err := release.Apply(a.runner, repo.Root, plan, a.now()); err != nil {
				return err
			}
			tags, err := release.Tag(a.runner, repo.Root, plan)
			if err != nil {
				return err
			}
			if a.jsonOut {
				return a.printJSON(map[string]any{"plan": plan, "tags": tags})
			}
			if len(tags) > 0 {
				fmt.Fprintf(a.out, "tagged %s on HEAD (push with git push origin %s)\n", strings.Join(tags, ", "), strings.Join(tags, " "))
			}
			return nil
		},
	}
	c.Flags().StringVar(&deliver, "deliver", "", "component the item delivers to, when its tags do not say")
	c.Flags().BoolVar(&dryRun, "dry-run", false, "print the plan only, or with --pending what would publish")
	c.Flags().Bool("apply", false, "create tags and bump version files")
	c.Flags().BoolVar(&onlyPending, "pending", false, "publish everything merged and unreleased since each component's last tag")
	c.Flags().BoolVar(&evaluate, "evaluate", false, "say whether orchestration.release is met, with its figures; changes nothing")
	c.Flags().BoolVar(&requireMet, "require-met", false, "with --evaluate, exit 2 with the reason when the policy is not met")
	c.Flags().StringVar(&judged, "judged", "", "with --evaluate, the judgement to release: under judgement a reason makes the policy met while a story is accepted and not yet released (ADR-0273)")
	c.Flags().BoolVar(&requirePending, "require-pending", false, "with --pending, exit 2 naming the release that covered it when nothing is pending")
	return c
}

// exitReleaseNotMet is flai release --evaluate --require-met's exit status
// when the release policy is not met (S-0423): the evaluation is printed as
// without the flag, and the exit stops a formula's step there (ADR-0240).
const exitReleaseNotMet = 2

// exitNothingPending is flai release --pending --require-pending's exit
// status when nothing is pending (S-0643): 2, as for a policy not met, so
// that a formula step that publishes stops the run cleanly (ADR-0271)
// when another publish outran it, apart from 3, a remote that moved, and 4,
// the push host action off.
const exitNothingPending = 2

// nothingPending prints what flai release --pending says when it finds
// nothing pending, and with requirePending exits exitNothingPending naming
// each component's newest release, the one that covered what was pending
// (S-0643, I-0320). answer gives the --json answer, given the releases, which
// it names as covered_by, nil without requirePending.
func (a *app) nothingPending(root string, m manifest.Manifest, requirePending bool, answer func(covered []release.LastRelease) any) error {
	var covered []release.LastRelease
	if requirePending {
		var err error
		if covered, err = release.LastReleases(a.runner, root, m); err != nil {
			return err
		}
	}
	if a.jsonOut {
		if err := a.printJSON(answer(covered)); err != nil {
			return err
		}
	} else {
		fmt.Fprintln(a.out, "nothing pending")
		for _, l := range covered {
			fmt.Fprintf(a.out, "covered by %s\n", l)
		}
	}
	if !requirePending {
		return nil
	}
	names := make([]string, 0, len(covered))
	for _, l := range covered {
		if l.Version != "" {
			names = append(names, l.String())
		}
	}
	if len(names) == 0 {
		return &exitError{code: exitNothingPending, msg: "nothing pending, and no component has a release yet"}
	}
	return &exitError{code: exitNothingPending, msg: "nothing pending: another publish released it, " + strings.Join(names, "; ")}
}

// evaluateRelease is flai release --evaluate (S-0217): whether the release
// policy is met, and its figures. It refuses everything that would release.
// With requireMet (S-0423), a policy not met exits exitReleaseNotMet with the
// evaluation's reason, after the evaluation is printed. judged is the
// judgement --judged gives, which under judgement meets the policy (ADR-0273).
func (a *app) evaluateRelease(cmd *cobra.Command, args []string, requireMet bool, judged string) error {
	if len(args) > 0 {
		return fmt.Errorf("--evaluate weighs everything accepted and not yet released, not one item; drop %s", args[0])
	}
	for _, f := range []string{"apply", "pending", "dry-run", "deliver"} {
		if cmd.Flags().Changed(f) {
			return fmt.Errorf("--evaluate only says whether a release is due and changes nothing, so it does not take --%s; run flai release without --evaluate to release", f)
		}
	}
	if err := execx.Require(a.runner, "git", "What is released is read from git tags; install git."); err != nil {
		return err
	}
	repo, err := a.project()
	if err != nil {
		return err
	}
	ev, err := release.EvaluateRepoJudged(a.runner, repo.Root, repo.Manifest, repo, judged)
	if err != nil {
		return err
	}
	if err := a.printEvaluation(ev); err != nil {
		return err
	}
	if requireMet && !ev.Met {
		return &exitError{code: exitReleaseNotMet, msg: fmt.Sprintf("release policy %s not met: %s", ev.Policy, ev.Reason)}
	}
	return nil
}

// printEvaluation prints a release evaluation as JSON or as text.
func (a *app) printEvaluation(ev release.Evaluation) error {
	if a.jsonOut {
		return a.printJSON(ev)
	}
	verdict := "not met"
	if ev.Met {
		verdict = "met"
	}
	fmt.Fprintf(a.out, "release policy %s: %s\n", ev.Policy, verdict)
	fmt.Fprintln(a.out, ev.Reason)
	value := ev.Amount(ev.Value)
	if ev.ValueThreshold != nil {
		value += " of " + ev.Amount(*ev.ValueThreshold)
	}
	count := strconv.Itoa(ev.Count)
	if ev.CountThreshold != nil {
		count += " of " + strconv.Itoa(*ev.CountThreshold)
	}
	w := tabwriter.NewWriter(a.out, 0, 0, 2, ' ', 0)
	fmt.Fprintf(w, "value\t%s\n", value)
	fmt.Fprintf(w, "count\t%s\n", count)
	if len(ev.Unvalued) > 0 {
		fmt.Fprintf(w, "unvalued\t%s\n", strings.Join(ev.Unvalued, ", "))
	}
	switch {
	case ev.Epic != "":
		fmt.Fprintf(w, "epic\t%s\n", ev.Epic)
	case ev.Tag != "":
		fmt.Fprintf(w, "tag\t%s\n", ev.Tag)
	}
	if len(ev.NotAccepted) > 0 {
		fmt.Fprintf(w, "not accepted\t%s\n", strings.Join(ev.NotAccepted, ", "))
	}
	if err := w.Flush(); err != nil {
		return err
	}
	if len(ev.Theme) > 0 {
		fmt.Fprintln(a.out, "theme:")
		w = tabwriter.NewWriter(a.out, 0, 0, 2, ' ', 0)
		for _, s := range ev.Theme {
			state := s.Status
			switch {
			case s.Released:
				state = "released"
			case s.Accepted:
				state = "not released"
			}
			fmt.Fprintf(w, "  %s\t%s\t%s\n", s.ID, state, s.Title)
		}
		if err := w.Flush(); err != nil {
			return err
		}
	}
	if len(ev.HeldByEpic) > 0 {
		fmt.Fprintln(a.out, "held by epic:")
		w = tabwriter.NewWriter(a.out, 0, 0, 2, ' ', 0)
		for _, h := range ev.HeldByEpic {
			state := h.EpicStatus
			if state == "" {
				state = "not found"
			}
			fmt.Fprintf(w, "  %s\t%s\t%s\t%s\n", h.ID, h.Epic, state, h.Title)
		}
		if err := w.Flush(); err != nil {
			return err
		}
	}
	if len(ev.Pending) == 0 {
		fmt.Fprintln(a.out, "nothing accepted is waiting for a release")
		return nil
	}
	fmt.Fprintln(a.out, "pending:")
	w = tabwriter.NewWriter(a.out, 0, 0, 2, ' ', 0)
	for _, s := range ev.Pending {
		value := "no value"
		if s.Value != nil {
			value = ev.Amount(*s.Value)
		}
		fmt.Fprintf(w, "  %s\t%s\t%s\n", s.ID, value, s.Title)
	}
	return w.Flush()
}

// computeApplyAndTagPending is the first half of flai push --pending
// (S-0094), as planPending then applyAndTagPending are of flai release
// --pending (S-0087), which runs verify_at.publish's suites between them
// (ADR-0312 §6): everything
// release.Pending finds since each component's last tag, applied (version
// files and one changelog entry, committed) and tagged on HEAD, before
// anything is pushed. flai accept computes none of this (it only merges,
// archives, and commits), and flai push does only with the auto-publish host
// action enabled (S-0144). TagPending is idempotent, so a
// partial failure here and a rerun does not retag what already tagged.
// Nothing is applied while the remote has a newer release tag than this
// clone (S-0174) or commits on its branch this clone lacks (ADR-0067), or
// cannot be asked whether it has: exit 3, as for a remote that moved.
func (a *app) computeApplyAndTagPending(root string, repo *workitem.Repo) ([]*release.PendingPlan, []string, error) {
	plans, err := a.planPending(root, repo)
	if err != nil {
		return nil, nil, err
	}
	tags, err := a.applyAndTagPending(root, plans)
	if err != nil {
		return nil, nil, err
	}
	return plans, tags, nil
}

// planPending is what release.Pending finds since each component's last
// tag, once the remote is in step (remoteTagsInStep), each accepted item no
// plan covers warned of; nothing is applied.
func (a *app) planPending(root string, repo *workitem.Repo) ([]*release.PendingPlan, error) {
	if err := a.remoteTagsInStep(root, repo); err != nil {
		return nil, err
	}
	b, err := release.PendingBatch(a.runner, root, repo.Manifest, repo)
	if err != nil {
		return nil, err
	}
	for _, u := range b.Unplanned {
		a.logger().Warn("accepted item left out of the release", "component", "release", "item", u.ID, "detail", fmt.Sprintf("%s is left out of the release: %s", u.ID, u.Reason))
	}
	return b.Plans, nil
}

// applyAndTagPending applies plans, version files and one changelog entry,
// commits them, and tags each on HEAD, answering the tags made.
func (a *app) applyAndTagPending(root string, plans []*release.PendingPlan) ([]string, error) {
	for _, p := range plans {
		if err := release.ApplyPending(p, root, a.now()); err != nil {
			return nil, err
		}
		raise, err := release.RaiseMinimum(a.runner, root, p, buildinfo.Version)
		if err != nil {
			return nil, err
		}
		a.reportRaise(raise)
	}
	if len(plans) > 0 {
		if status, _ := a.runner.Run(root, "git", "status", "--porcelain"); strings.TrimSpace(status) != "" {
			// Another git process (flai serve's replan, an agent's commit) may
			// hold the index lock for a moment: wait it out (I-0359).
			if _, err := storygit.RunPastIndexLock(a.runner, root, "add", "-A"); err != nil {
				return nil, err
			}
			if _, err := storygit.RunPastIndexLock(a.runner, root, "commit", "-q", "-m", "chore: publish "+summarizePlans(plans)); err != nil {
				return nil, err
			}
		}
	}
	var tags []string
	for _, p := range plans {
		tag, err := release.TagPending(a.runner, root, p)
		if err != nil {
			return nil, err
		}
		if tag != "" {
			tags = append(tags, tag)
		}
	}
	return tags, nil
}

// reportRaise says what a publish did to flai.minimum (I-0107): raised to a
// release that can be installed, a raise that waits for a publish from a
// newer flai, or none, because the publishing flai is not a release.
func (a *app) reportRaise(r release.Raise) {
	if r.To != "" {
		a.logger().Info("flai.minimum raised", "component", "release", "minimum", r.To,
			"detail", fmt.Sprintf("flai %s changed the front-matter fields flai reads, and it can be installed, so a flai below it stops on this project: upgrade with %s", r.To, buildinfo.UpgradeCommand))
	}
	if r.Waits == "" {
		return
	}
	if r.NotRelease {
		a.logger().Warn("flai.minimum not raised", "component", "release", "running", buildinfo.Version, "waits", r.Waits,
			"detail", fmt.Sprintf("flai %s changed the front-matter fields flai reads, but this flai is %s, not a release, so it cannot say flai %s can be installed: a publish from flai %s or newer raises flai.minimum to it", r.Waits, buildinfo.Version, r.Waits, r.Waits))
		return
	}
	a.logger().Info("flai.minimum raise waits", "component", "release", "running", buildinfo.Version, "waits", r.Waits,
		"detail", fmt.Sprintf("flai %s changed the front-matter fields flai reads, but this flai is %s, older, so flai %s may not be installable yet: a publish from flai %s or newer raises flai.minimum to it", r.Waits, buildinfo.Version, r.Waits, r.Waits))
}

// remoteTagsInStep refuses a publish from a clone missing release tags its
// remote has, which would tag versions already published (S-0174), from one
// missing commits on its remote branch, whose push would fail after tagging
// (ADR-0067), and from one that cannot ask its remote. A clone with no
// remote publishes locally as before.
func (a *app) remoteTagsInStep(root string, repo *workitem.Repo) error {
	remote := release.CheckRemote(a.runner, root, repo.Manifest)
	if refusal := remote.Refusal(); refusal != "" {
		return withActions(&exitError{code: exitPushDiverged, msg: refusal}, publishOver(remote)...)
	}
	return nil
}

// publishOver are the operator's steps on a publish that remote refused: the
// taking of its commits and release tags when it has some this clone lacks,
// which main.update does, and then the publish again (ADR-0402 § 2). A remote
// that could not be asked is not said to have any.
func publishOver(remote *release.RemoteTags) []actions.Action {
	var acts []actions.Action
	if remote != nil {
		acts = append(acts, remote.Actions...)
	}
	return append(acts, actions.Publish())
}

// exitReleasePushOff is flai release --pending's exit status when an agent
// flai serve started publishes while the project's push host action is off
// (S-0423): 4, apart from 2, a release policy not met, and 3, a remote that
// moved, so that a formula step that publishes fails down its failure path
// (ADR-0240).
const exitReleasePushOff = 4

// servedPublishHeld refuses flai release --pending to an agent flai serve
// started, FLAI_STARTED_BY=flai-serve or FLAI_STORY set, while the push host
// action is off for the project at root (S-0423, ADR-0240, kept by ADR-0316
// §5): a story's agent, or the agent of a formula's instance, may run it,
// and the push host action, the operator's to turn on, is the gate on the
// remote, as it is for release_publish and the dashboard's Publish. The
// operator's own shell, with neither set, is not held, and is not asked to
// read the configuration. The refusal carries the operator's Turn on push
// (ADR-0402 § 2).
func (a *app) servedPublishHeld(root string) error {
	if os.Getenv(guard.StartedByEnv) != guard.StartedByServe && os.Getenv("FLAI_STORY") == "" {
		return nil
	}
	on, err := a.hostActionOn(hostapi.ActionPush, root)
	if err != nil {
		return &exitError{code: exitReleasePushOff, msg: fmt.Sprintf("an agent flai serve started publishes only while the %s host action is on, and whether it is cannot be read: %v", hostapi.ActionPush, err)}
	}
	if !on {
		return withActions(&exitError{code: exitReleasePushOff, msg: fmt.Sprintf("the %s host action is off for %s, which publishing by an agent flai serve started needs, so nothing was applied, tagged, or pushed: it is the operator's to turn on, with %s on the host (ADR-0240)", hostapi.ActionPush, root, hostapi.EnableCommand(hostapi.ActionPush))},
			actions.TurnOn(hostapi.ActionPush))
	}
	return nil
}

// publishPending is flai release --pending (S-0087): everything
// computeApplyAndTagPending finds, applied and tagged, pushed together,
// resumable on partial failure. An agent flai serve started is held while
// the push host action is off (S-0423), its dry run aside. With
// requirePending, finding nothing pending exits exitNothingPending (S-0643).
// With something pending, the suites the workflow file's verify_at.publish
// names run first, and one that fails exits exitReleaseSuiteFailed with
// nothing applied (ADR-0312 §6).
func (a *app) publishPending(dryRun, requirePending bool) error {
	if err := execx.Require(a.runner, "git", "Releases are git tags; install git."); err != nil {
		return err
	}
	repo, err := a.project()
	if err != nil {
		return err
	}
	if dryRun {
		pub, err := preview.Publish(a.runner, repo)
		if err != nil {
			return err
		}
		// verify_at.publish runs only when something can publish; named,
		// never run, here
		var suites *publishSuitesPreview
		if len(pub.Plans) > 0 && !pub.Remote.Lagging() {
			suites = a.previewPublishSuites(repo)
		}
		if a.jsonOut {
			if requirePending && len(pub.Plans) == 0 && !pub.Remote.Lagging() {
				return a.nothingPending(repo.Root, repo.Manifest, true, func(covered []release.LastRelease) any {
					return struct {
						*preview.Publishing
						CoveredBy []release.LastRelease `json:"covered_by"`
					}{pub, covered}
				})
			}
			if suites != nil {
				return a.printJSON(struct {
					*preview.Publishing
					PublishSuites *publishSuitesPreview `json:"publish_suites"`
				}{pub, suites})
			}
			return a.printJSON(pub)
		}
		if pub.Remote.Lagging() {
			fmt.Fprintf(a.out, "nothing can publish: %s\n", pub.Remote.Message)
			return nil
		}
		if pub.Remote != nil {
			fmt.Fprintf(a.out, "warning: %s\n", pub.Remote.Message)
		}
		for _, u := range pub.Unplanned {
			fmt.Fprintf(a.out, "left out: %s %s: %s\n", u.ID, u.Title, u.Reason)
		}
		if len(pub.Plans) == 0 {
			return a.nothingPending(repo.Root, repo.Manifest, requirePending, nil)
		}
		for _, p := range pub.Plans {
			a.printPendingPlan(p)
		}
		a.printPublishSuitesPreview(suites)
		fmt.Fprintln(a.out, "dry run: nothing changed")
		return nil
	}
	if err := a.servedPublishHeld(repo.Root); err != nil {
		return err
	}
	plans, err := a.planPending(repo.Root, repo)
	if err != nil {
		return err
	}
	var suites *publishSuitesRun
	if len(plans) > 0 {
		// verify_at.publish runs at the head being published, before any
		// version file, changelog, commit, or tag is written (ADR-0312 §6)
		if suites, err = a.runPublishSuites(repo); err != nil {
			if a.jsonOut && suites != nil {
				if perr := a.printJSON(map[string]any{"plans": plans, "tags": []string{}, "pushed": false, "publish_suites": suites}); perr != nil {
					return perr
				}
			}
			return err
		}
	}
	tags, err := a.applyAndTagPending(repo.Root, plans)
	if err != nil {
		return err
	}
	u := pending.Detect(a.runner, repo.Root)
	if u == nil {
		u = pending.TagsOnly(a.runner, repo.Root, tags)
	}
	result := map[string]any{"plans": plans, "tags": tags, "pushed": false}
	if suites != nil {
		result["publish_suites"] = suites
	}
	if u == nil {
		if len(plans) == 0 {
			result["reason"] = "nothing pending"
			return a.nothingPending(repo.Root, repo.Manifest, requirePending, func(covered []release.LastRelease) any {
				if requirePending {
					result["covered_by"] = covered
				}
				return result
			})
		}
		// tagged and committed locally, but nothing ahead of a remote to push
		// to (no upstream configured): report what was done, not an error.
		if a.jsonOut {
			return a.printJSON(result)
		}
		fmt.Fprintf(a.out, "published locally: %s (no upstream to push to)\n", summarizePlans(plans))
		return nil
	}
	pushes := u.Pushes()
	for i, batch := range pushes {
		// --atomic: a batch whose branch the remote refuses takes its tags
		// with it, where a plain push would leave them on the remote tagging
		// commits it never got (S-0242).
		if _, err := a.runner.Run(repo.Root, "git", append([]string{"push", "-q", "--atomic", u.Remote}, batch...)...); err != nil {
			result["push_error"] = firstLine(err.Error())
			// the publish again, once what stopped the push is put right, is
			// the operator's Publish (ADR-0402 § 2)
			result["actions"] = []actions.Action{actions.Publish()}
			// Only a push carrying commits can be refused because the
			// remote's branch moved; tags alone tag what it already has.
			if u.Commits > 0 {
				if now := release.CheckRemoteAfresh(a.runner, repo.Root, repo.Manifest); now != nil && now.Branch != nil {
					return a.remoteMovedUnderPush(repo, u.Remote, now.Branch, pushes[:i], pushes[i:], result)
				}
			}
			if a.jsonOut {
				return a.printJSON(result)
			}
			return withActions(fmt.Errorf("published and committed locally, but the push failed and nothing was forced: %s. Put that right, then run flai release --pending again; what already tagged is not redone", firstLine(err.Error())), actions.Publish())
		}
	}
	result["pushed"] = true
	var published []string
	for _, p := range plans {
		if p.Component.Kind != "template" {
			continue
		}
		pub, err := a.publishTemplate(filepath.Join(repo.Root, p.Component.Path), "", "", true, false, false)
		if err != nil {
			return fmt.Errorf("published and pushed %s, but publishing %s to its own remote failed: %w. Run flai template push %s --tag when it is put right", summarizePlans(plans), p.Component.Path, err, p.Component.Path)
		}
		if !pub.Nothing {
			published = append(published, fmt.Sprintf("%s %s (%s)", pub.Remote, pub.Tag, pub.Commit))
		}
	}
	result["published"] = published
	if a.jsonOut {
		return a.printJSON(result)
	}
	fmt.Fprintf(a.out, "published %s, pushed to %s", summarizePlans(plans), u.Remote)
	if len(published) > 0 {
		fmt.Fprintf(a.out, "; published %s", strings.Join(published, ", "))
	}
	fmt.Fprintln(a.out)
	return nil
}

// remoteMovedUnderPush is a publish whose push the remote refused because
// its branch moved between the check before tagging and the push (S-0242,
// ADR-0067, TH-0070). The release tags of the batch refused and of every
// batch after it never reached the remote and tag commits that a rebase or
// merge will replace as what is published, so they are deleted here; the
// next flai release --pending tags again. Tags of the batches before it did
// reach the remote and are kept, which is why the advice is then to merge.
// Exit 3, as for the remote-moved refusal. The refusal, and the --json
// result, carry the operator's taking of the remote's commits, a merge, which
// keeps the commits of the tags that did reach it, and then Publish
// (ADR-0402 § 2, S-1096).
func (a *app) remoteMovedUnderPush(repo *workitem.Repo, remote string, moved *release.BranchLag, sent, unsent [][]string, result map[string]any) error {
	kept, deleted := []string{}, []string{}
	next := []actions.Action{actions.TakeRemote(), actions.Publish()}
	for _, batch := range sent {
		kept = append(kept, batch...)
	}
	for _, batch := range unsent {
		for _, tag := range batch {
			if !release.IsReleaseTag(repo.Manifest, tag) {
				continue
			}
			if _, err := a.runner.Run(repo.Root, "git", "tag", "-d", tag); err != nil {
				return withActions(fmt.Errorf("the push was refused because %s moved (at %s), and deleting the release tag %s here failed: %s. Delete it with git tag -d %s, then fetch, rebase onto %s or merge it, verify, and run flai release --pending again", moved.Upstream, short(moved.Head), tag, firstLine(err.Error()), tag, moved.Upstream), next...)
			}
			deleted = append(deleted, tag)
		}
	}
	result["remote_moved"] = true
	result["deleted_tags"] = deleted
	result["kept_tags"] = kept
	result["actions"] = next
	if a.jsonOut {
		if err := a.printJSON(result); err != nil {
			return err
		}
		return &exitError{code: exitPushDiverged}
	}
	var msg strings.Builder
	fmt.Fprintf(&msg, "conflict: the push was refused because %s moved (now at %s)", moved.Upstream, short(moved.Head))
	if len(deleted) > 0 {
		fmt.Fprintf(&msg, "; deleted the release tags %s here, because they no longer tag what will be published", strings.Join(deleted, ", "))
	}
	if len(kept) > 0 {
		fmt.Fprintf(&msg, ". Tags %s already reached %s and are kept, here and on %s. The button %s merges %s; in a shell, run git fetch %s, then merge %s rather than rebase onto it, so the commits they tag stay in history", strings.Join(kept, ", "), remote, remote, actions.TakeRemoteLabel, moved.Upstream, remote, moved.Upstream)
	} else {
		fmt.Fprintf(&msg, ". The button %s merges it; in a shell, run git fetch %s, then rebase onto %s or merge it", actions.TakeRemoteLabel, remote, moved.Upstream)
	}
	msg.WriteString("; resolve any conflicts, verify, and run flai release --pending again, which tags again")
	return withActions(&exitError{code: exitPushDiverged, msg: msg.String()}, next...)
}

func summarizePlans(plans []*release.PendingPlan) string {
	parts := make([]string, len(plans))
	for i, p := range plans {
		parts[i] = fmt.Sprintf("%s %s", p.Component.Name, p.To)
	}
	return strings.Join(parts, ", ")
}

func (a *app) printPendingPlan(p *release.PendingPlan) {
	fmt.Fprintf(a.out, "%-10s %s -> %s  %-6s [%d item(s), %d file(s)]\n", p.Component.Name, p.From, p.To, p.Level, len(p.Items), len(p.Files))
	for _, it := range p.Items {
		fmt.Fprintf(a.out, "  %-10s %-6s %s\n", it.ID, it.Level, it.Title)
	}
}
