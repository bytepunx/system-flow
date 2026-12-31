package cmd

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/preview"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// resolveRefusal is the refusal of flai accept --resolve for a story it asks
// flai serve nothing for, or one flai serve runs nothing for (ADR-0302,
// S-0804): its text, and for --json, which prints it as {"refused": {...}}
// and exits 4, the story's ID, and the actions that take the step its text
// names, when there are any (ADR-0402).
type resolveRefusal struct {
	ID      string           `json:"id"`
	Reason  string           `json:"reason"`
	Actions []actions.Action `json:"actions,omitempty"`
}

// resolveAnswer is what flai accept --resolve prints with --json once flai
// serve answered with a job (S-0804): the story, the job's id, whether this
// request started it or one of the story was running already, where its
// output is kept, and what it does.
type resolveAnswer struct {
	ID      string `json:"id"`
	Job     string `json:"job"`
	Started bool   `json:"started"`
	Running bool   `json:"running"`
	Log     string `json:"log"`
	Reason  string `json:"reason"`
	// Held is a request flai serve keeps until it has restarted on a newer
	// flai, which then starts the job; Reason says so (ADR-0320).
	Held bool `json:"held,omitempty"`
}

// resolveJobWait is how long flai accept --resolve waits for flai serve to
// take its request and answer it: closeout.Wait's defaults, which tests
// shorten.
var resolveJobWait = closeout.Wait{}

// notWithResolve are the flags of an acceptance, which flai accept --resolve,
// accepting nothing, refuses beside it.
var notWithResolve = []string{"dry-run", "batch", "lane", "verified", "evidence", "without-queue-tiers", "without-kluster", "trailer"}

// resolveAccept is flai accept <id> --resolve (ADR-0302, S-0804): the
// request that flai serve rebase story it, waiting before the validating
// lane (review, with the baseline or the lane), onto the main branch and
// close it out again, with no agent, the operator's, or under
// orchestration.permissions.accept_reviews the orchestrator's (ADR-0331). It
// accepts nothing, moves nothing, and opens no thread. It runs the preview
// flai accept --dry-run runs, and when that lists a blocker asks flai serve
// for a job of kind closeout.KindResolve and prints its answer at once; the
// job sends the story back to its agent only when the rebase stops on
// conflicts or a step of the close-out fails. A story in no state
// workflow.BeforeLane gives, such as in-progress or the validating lane,
// whose state job rebases it, is refused with the state or states it needs
// (ADR-0401 §1, which lifts ADR-0394 choice 8's refusal of review); so are
// one nothing holds and a request flai serve does not take or refuses, and so
// is the orchestrator's request while accept_reviews is off or for a story
// its verify does not hold.
func (a *app) resolveAccept(cmd *cobra.Command, repo *workitem.Repo, it *workitem.Item, o acceptOptions) error {
	orchestrator, err := a.resolveFlagsRefused(cmd, it.ID, o)
	if err != nil {
		return err
	}
	if orchestrator {
		if err := repo.OrchestratorPermits(manifest.PermitAcceptReviews, "asks for a story's rebase and resolve", it.ID); err != nil {
			return fmt.Errorf("rule: %w (ADR-0331)", err)
		}
		o.by = workitem.ActivityOrchestrator
	}
	flow := repo.Flow()
	in := strings.Join(flow.BeforeLane(workflow.TypeStory), " or ")
	only := "flai accept --resolve asks flai serve to rebase and close out only a story in " + in + " whose acceptance something holds"
	switch {
	case it.Type != workitem.Story:
		return a.resolveRefused(it.ID, fmt.Sprintf("%s is not a story: %s", it.ID, only))
	case !flow.WaitsBeforeLane(workflow.TypeStory, it.Status):
		return a.resolveRefused(it.ID, fmt.Sprintf("%s is in %s, not in %s: %s", it.ID, it.Status, in, only))
	}
	by := orDefault(o.by, a.author())
	opts, _, err := a.acceptance(repo, it, acceptOptions{by: o.by, dryRun: true})
	if err != nil {
		return err
	}
	var last resolveVerify
	if orchestrator {
		if last, err = a.readResolveVerify(repo, it.ID); err != nil {
			return err
		}
		// a verify that passed at the head vouches for it, so that the
		// preview's blockers are what else holds the story
		if last.passedAtHead() {
			opts.Verified = last.head
		}
	}
	res, err := preview.AcceptWith(a.runner, repo, it, by, a.now(), a.logger(), opts)
	if err != nil {
		return err
	}
	if len(res.Blockers) == 0 {
		return a.resolveRefused(it.ID, fmt.Sprintf("nothing holds %s's acceptance, so there is nothing to rebase and resolve: accept it with flai accept %s", it.ID, it.ID), actions.Accept(it.ID))
	}
	if orchestrator && !last.holds(res) {
		return a.resolveRefused(it.ID, notHeldByVerify(it.ID, last, res))
	}
	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ans, err := closeout.Ask(ctx, repo.CacheDir(), closeout.Request{Story: it.ID, Kind: closeout.KindResolve, By: by}, a.servingWait(repo, resolveJobWait))
	var busy *closeout.ServeBusyError
	switch {
	case errors.As(err, &busy):
		return a.resolveRefused(it.ID, fmt.Sprintf("flai serve (pid %d) runs for this project but did not take the request for %s's rebase and resolve within %s: the request is withdrawn, nothing runs for it, and %s stays in %s, so ask again", busy.PID, it.ID, busy.Waited, it.ID, it.Status))
	case errors.Is(err, closeout.ErrServeNotTaking):
		return a.resolveRefused(it.ID, fmt.Sprintf("flai serve did not take the request for %s's rebase and resolve, so nothing runs and %s stays in %s: start flai serve for this project with flai host start serve, and ask again", it.ID, it.ID, it.Status))
	case err != nil:
		return fmt.Errorf("ask flai serve for %s's rebase and resolve: %w", it.ID, err)
	case ans.Refused():
		return a.resolveRefused(it.ID, fmt.Sprintf("flai serve runs no rebase and resolve for %s: %s", it.ID, ans.Reason), ans.Actions...)
	case ans.Held:
		a.logger().Info("rebase and resolve held", "component", "accept", "item", it.ID, "by", by, "blockers", len(res.Blockers))
		out := resolveAnswer{ID: it.ID, Held: true, Reason: ans.Reason}
		if a.jsonOut {
			return a.printJSON(out)
		}
		_, err = fmt.Fprintln(a.out, out.Reason)
		return err
	case ans.Recorded || ans.Job == "":
		return a.resolveRefused(it.ID, fmt.Sprintf("flai serve answered the request for %s's rebase and resolve with no job, as a flai serve older than S-0804 does, so nothing runs: upgrade flai with flai self-upgrade, restart flai serve with flai host restart serve, and ask again", it.ID), actions.UpgradeFlai(""))
	}
	a.logger().Info("rebase and resolve asked", "component", "accept", "item", it.ID, "by", by, "job_id", ans.Job, "started", ans.Started, "blockers", len(res.Blockers))
	out := resolveAnswer{ID: it.ID, Job: ans.Job, Started: ans.Started, Running: ans.Running(), Log: ans.Log, Reason: resolveReason(repo.CacheDir(), it.ID, it.Status, ans)}
	if a.jsonOut {
		return a.printJSON(out)
	}
	_, err = fmt.Fprintln(a.out, out.Reason)
	return err
}

// resolveReason says what flai serve's answer ans to the request for
// story's rebase and resolve means: the job it started and what that job
// does, the story staying in state, or the job of the story that was running
// already, a rebase and resolve or a close-out, read from the project's cache
// dir, and that nothing more starts; and where the job's output is.
func resolveReason(cacheDir, story, state string, ans closeout.Answer) string {
	does := fmt.Sprintf("flai serve rebases %s onto the main branch and closes it out at the rebased head, and %s stays in %s, ready to accept, unless the rebase stops on conflicts or a step of the close-out fails, when the job sends it back to its agent", storyBranch(story), story, state)
	if !ans.Running() {
		return fmt.Sprintf("rebase and resolve job %s started for %s: %s; its output is in %s", ans.Job, story, does, ans.Log)
	}
	if j, ok, err := closeout.ReadJob(cacheDir, story); err == nil && ok && j.ID == ans.Job && j.Kind != closeout.KindResolve {
		return fmt.Sprintf("close-out job %s is running for %s, so no rebase and resolve starts: ask again once it ends; its output is in %s", ans.Job, story, ans.Log)
	}
	return fmt.Sprintf("rebase and resolve job %s is already running for %s, so nothing more starts: %s; its output is in %s", ans.Job, story, does, ans.Log)
}

// resolveFlagsRefused refuses flai accept --resolve for story id beside an
// acceptance's flags and --yes, and under the orchestrator's role a --by that
// is not the orchestrator's, and reports whether the request is the
// orchestrator's: its --by, or its role, under which no --by is the
// orchestrator's too (ADR-0331).
func (a *app) resolveFlagsRefused(cmd *cobra.Command, id string, o acceptOptions) (orchestrator bool, err error) {
	for _, name := range notWithResolve {
		if cmd.Flags().Changed(name) {
			return false, fmt.Errorf("rule: --resolve accepts nothing, so --%s has nothing to do beside it: give one or the other (ADR-0302)", name)
		}
	}
	if a.yes {
		return false, fmt.Errorf("rule: --resolve accepts nothing and commits nothing, so --yes has nothing to include: leave it out (ADR-0302)")
	}
	orchestrator = workitem.IsOrchestrator(o.by)
	if os.Getenv("FLAI_ROLE") != guard.RoleOrchestrate {
		return orchestrator, nil
	}
	if o.by != "" && !orchestrator {
		return false, fmt.Errorf("rule: the orchestrator asks for %s's rebase and resolve only as itself, so give --by %s, not --by %s (ADR-0331)", id, workitem.ActivityOrchestrator, o.by)
	}
	return true, nil
}

// resolveVerify is story's last flai verify report read against the head of
// its branch, for the orchestrator's flai accept --resolve (ADR-0331).
type resolveVerify struct {
	story string
	// head is the head of the story's branch, "" when it has none git can
	// read.
	head string
	// rep and ok are verify.LastReport's.
	rep verify.Report
	ok  bool
}

// readResolveVerify reads story id's last flai verify report and the head of
// its branch.
func (a *app) readResolveVerify(repo *workitem.Repo, id string) (resolveVerify, error) {
	v := resolveVerify{story: id}
	if head, err := a.runner.Run(repo.MainRoot, "git", "rev-parse", "--verify", "--quiet", storyBranch(id)+"^{commit}"); err == nil {
		v.head = strings.TrimSpace(head)
	}
	var err error
	if v.rep, v.ok, err = verify.LastReport(repo, id); err != nil {
		return resolveVerify{}, fmt.Errorf("read %s's last flai verify to tell whether its verify holds it, which the orchestrator's rebase and resolve needs: %w", id, err)
	}
	return v, nil
}

// passedAtHead reports whether the story's last flai verify passed at the
// head of its branch.
func (v resolveVerify) passedAtHead() bool {
	return preview.VerifyPassedAt(v.head, v.rep, v.ok)
}

// holds reports whether the verify is what holds the story, whose
// acceptance preview is res, so that the orchestrator may ask for its
// rebase and resolve (ADR-0331 §2): it has a branch, and its last flai
// verify did not pass, passed at a commit other than the branch's head, or
// does not cover the main branch, verify_behind_main. It is the preview's
// preview.ResolveClears, the rule the dashboard's Rebase and resolve is
// offered by, but for verify_suites, which ADR-0331 §2 does not name.
func (v resolveVerify) holds(res *preview.Acceptance) bool {
	return slices.ContainsFunc(preview.ResolveClears(v.head, v.rep, v.ok, res), func(code string) bool {
		return code != preview.BlockVerifySuites
	})
}

// notHeldByVerify is the refusal of the orchestrator's rebase and resolve of
// story id, whose verify v does not hold it, naming what holds it in its
// acceptance preview res: a rebase and resolve settles none of it, so the
// story stays the operator's (ADR-0331 §2).
func notHeldByVerify(id string, v resolveVerify, res *preview.Acceptance) string {
	why := fmt.Sprintf("%s's last flai verify passed at its head %s and covers the main branch", id, shortCommit(v.head))
	if v.head == "" {
		why = fmt.Sprintf("%s has no branch %s to rebase", id, storyBranch(id))
	}
	return fmt.Sprintf("the orchestrator asks for a story's rebase and resolve only while its verify holds it, and %s; what holds it is %s, which a rebase and resolve settles none of, so %s stays the operator's (ADR-0331)", why, heldBy(res), id)
}

// heldBy names what holds an acceptance whose preview is res: the code of
// each blocker that has one, once each, in order, then the text of each
// blocker that has none.
func heldBy(res *preview.Acceptance) string {
	coded := map[string]string{}
	add := func(bs ...preview.Blocker) {
		for _, b := range bs {
			coded[b.Message] = b.Code
		}
	}
	add(res.OrchestratorBlockers...)
	add(res.ForgeBlockers...)
	for _, b := range []*preview.Blocker{res.QueueTiersBlocker, res.KlusterBlocker, res.VerifyBehindMainBlocker, res.VerifySuitesBlocker} {
		if b != nil {
			add(*b)
		}
	}
	var codes, others []string
	for _, msg := range res.Blockers {
		code, ok := coded[msg]
		switch {
		case !ok:
			others = append(others, msg)
		case !slices.Contains(codes, code):
			codes = append(codes, code)
		}
	}
	said := strings.Join(codes, ", ")
	if len(others) > 0 {
		if said != "" {
			said += ", and "
		}
		said += strings.Join(others, "; ")
	}
	return said
}

// resolveRefused is the refusal reason of flai accept --resolve for story
// id, with the actions acts that take its step: under --json printed as
// {"refused": {"id", "reason", "actions"}}, and exit 4 either way, whose
// fatal event carries acts (ADR-0402 § 2).
func (a *app) resolveRefused(id, reason string, acts ...actions.Action) error {
	if a.jsonOut {
		_ = a.printJSON(map[string]any{"refused": resolveRefusal{ID: id, Reason: reason, Actions: acts}})
	}
	return withActions(&exitError{code: exitDocRefused, msg: reason}, acts...)
}
