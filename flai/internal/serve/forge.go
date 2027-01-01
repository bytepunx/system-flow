package serve

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/atomicfile"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/forge"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/itemedit"
	"github.com/bytepunx/system-flow/flai/internal/mdlint"
	"github.com/bytepunx/system-flow/flai/internal/sendback"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Pushing a story in review under pull-request acceptance (S-0393,
// ADR-0166). Once a minute, for each served project whose manifest sets
// acceptance.mode: pull-request and whose forge host action is on, flai
// serve looks at each story in review. It pushes story/S-nnnn to origin
// with the host's git credentials when origin's branch is missing or not
// the local head: plainly when origin's head is in the local branch, and,
// when a sync rebased the branch, with --force-with-lease naming the head
// flai last pushed, which it keeps per story under .flai-cache/forge. It
// then opens the story's one pull request, found by its head branch, or
// updates it when its title, body, or base is not what flai would write.
// A failure opens one thread on the story, adds an entry to it only when
// the reason changes, and is resolved by the first look that succeeds, or,
// once the story left review, by the next look or the story's move back to
// review, whichever comes first (ADR-0410 §2).
// The operator's push, flai forge push on the command line or the host API's
// forge.push behind the thread's Push to the forge, runs the same PushStory
// on the operator's word. A story whose pull request is merged on the forge,
// by a reviewer or by flai serve's merge (forgemerge.go), is not pushed again
// and gets no other pull request.

const (
	// forgeEvery is how often the stories in review are looked at.
	forgeEvery = time.Minute
	// forgeAuthor opens, writes on, and resolves the failure thread.
	forgeAuthor = sendback.ServeAuthor
	// forgeTimeout bounds the forge calls for one story.
	forgeTimeout = 2 * time.Minute
	// pullRequestTemplate is the project's pull request template, from its root.
	pullRequestTemplate = ".github/pull_request_template.md"
)

// ForgeOutcome is what flai did with a story's branch at its last push.
type ForgeOutcome string

// The outcomes of a push.
const (
	// ForgePushed is a push of the branch, and its pull request opened or updated.
	ForgePushed ForgeOutcome = "pushed"
	// ForgeUpToDate is a branch origin already had, and its pull request opened or updated.
	ForgeUpToDate ForgeOutcome = "up-to-date"
	// ForgeFailed is a push or a request that failed, for the reason given.
	ForgeFailed ForgeOutcome = "failed"
	// ForgeSkipped is nothing done, for the reason given.
	ForgeSkipped ForgeOutcome = "skipped"
	// ForgeMerged is nothing done because the story's pull request is merged
	// on the forge: its branch is not pushed again, and no other pull
	// request is opened for it (S-0397).
	ForgeMerged ForgeOutcome = "merged"
)

// The changes a push makes to a story's pull request.
const (
	RequestOpened    = "opened"
	RequestUpdated   = "updated"
	RequestUnchanged = "unchanged"
)

// ForgeState is what flai last did for one story under pull-request
// acceptance, kept in .flai-cache/forge/S-nnnn.json; it never holds the token.
type ForgeState struct {
	// Story is the story's ID.
	Story string `json:"story"`
	// Outcome is what the last push did, and Reason why when it failed, was
	// skipped, or found the pull request merged; Actions are the operator's
	// steps Reason names, as data beside its words (ADR-0402), which the
	// thread entry flai serve writes for the outcome carries.
	Outcome ForgeOutcome     `json:"outcome"`
	Reason  string           `json:"reason,omitempty"`
	Actions []actions.Action `json:"actions,omitempty"`
	// At is when the last push ran, RFC 3339.
	At string `json:"at"`
	// LocalHead and RemoteHead are story/S-nnnn here and on origin as the
	// last push left them; RemoteHead is empty when origin has no such branch.
	LocalHead  string `json:"local_head,omitempty"`
	RemoteHead string `json:"remote_head,omitempty"`
	// LastPushed is the head flai last pushed, or last found on origin as
	// the local head, which a push after a rebase names as its lease;
	// PushedAt is when it last pushed, and Forced whether that push was
	// with the lease.
	LastPushed string `json:"last_pushed,omitempty"`
	PushedAt   string `json:"pushed_at,omitempty"`
	Forced     bool   `json:"forced,omitempty"`
	// PullRequest and URL are the story's pull request as last opened or
	// found; Request is what the last push did to it: RequestOpened,
	// RequestUpdated, or RequestUnchanged, and empty when it did not reach it.
	PullRequest int    `json:"pull_request,omitempty"`
	URL         string `json:"url,omitempty"`
	Request     string `json:"request,omitempty"`
	// Thread is the thread flai serve opened on the story for a failure,
	// and ThreadReason the reason it last wrote there; empty once a push
	// succeeds.
	Thread       string `json:"thread,omitempty"`
	ThreadReason string `json:"thread_reason,omitempty"`
}

// ForgeStatePath is where flai keeps what it last did for story.
func ForgeStatePath(repo *workitem.Repo, story string) string {
	return filepath.Join(repo.CacheDir(), "forge", story+".json")
}

// ReadForgeState is what flai last did for story, and false with no error
// when it has done nothing for it.
func ReadForgeState(repo *workitem.Repo, story string) (ForgeState, bool, error) {
	path := ForgeStatePath(repo, story)
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return ForgeState{}, false, nil
	}
	if err != nil {
		return ForgeState{}, false, fmt.Errorf("read what flai last pushed for %s at %s: %w", story, path, err)
	}
	var st ForgeState
	if err := json.Unmarshal(data, &st); err != nil {
		return ForgeState{}, false, fmt.Errorf("read what flai last pushed for %s at %s: %w; delete it, and flai records the next push afresh", story, path, err)
	}
	return st, true, nil
}

func writeForgeState(repo *workitem.Repo, st ForgeState) error {
	path := ForgeStatePath(repo, st.Story)
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("record what flai pushed for %s: %w; check that the project's .flai-cache is writable", st.Story, err)
	}
	if err := atomicfile.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("record what flai pushed for %s at %s: %w; check that the project's .flai-cache is writable", st.Story, path, err)
	}
	return nil
}

// ForgeToken is how flai reads a forge's token: the variable it is read
// from, named in reasons, and the function that reads it at each call.
type ForgeToken struct {
	Env  string
	Read forge.TokenFunc
}

// NewForge makes the adapter for the forge name, bound to the repository
// the origin URL remote names.
type NewForge func(name, remote string, token forge.TokenFunc) (forge.Forge, error)

// ForgePush is what PushStory pushes one story with.
type ForgePush struct {
	// Repo is the project; Story the story to push.
	Repo  *workitem.Repo
	Story string
	// Git runs git; the system's when nil.
	Git execx.Runner
	// Token reads the token of the forge acceptance.forge names.
	Token ForgeToken
	// NewForge makes the forge's adapter; forge.New with GitHub's API when nil.
	NewForge NewForge
	// HostAction, when set, answers whether the forge host action is on for
	// the project, and the push is skipped when it is not; nil, for the
	// operator's push (flai forge push, or the host API's forge.push), pushes
	// without it.
	HostAction func() bool
	// Now is the clock; time.Now when nil.
	Now func() time.Time
}

// PushStory pushes the story's branch to origin when origin's is missing or
// not the local head, and opens or updates its pull request, under
// pull-request acceptance, and records what it did. A push it skips, for
// the mode, the host action, or a story not in review, answers why in a
// ForgeSkipped state and no error; a push that fails answers its reason as
// the error, and in a ForgeFailed state whose actions are the operator's steps
// the error carries, such as Open the narrative of a story with no branch,
// and end with Push to the forge (ADR-0402), the operator's push now once the
// cause is cleared.
func PushStory(ctx context.Context, p ForgePush) (ForgeState, error) {
	it, err := p.Repo.Get(p.Story)
	if err != nil {
		return ForgeState{}, err
	}
	if it.Type != workitem.Story {
		return ForgeState{}, fmt.Errorf("%s is a %s: flai pushes a story's branch, so name its story", it.ID, it.Type)
	}
	st, _, err := ReadForgeState(p.Repo, it.ID)
	if err != nil {
		return ForgeState{}, err
	}
	st.Story, st.At, st.Reason, st.Actions, st.Request = it.ID, p.now().UTC().Format(time.RFC3339), "", nil, ""
	if why, acts := p.skip(it); why != "" {
		st.Outcome, st.Reason, st.Actions = ForgeSkipped, why, acts
		return st, writeForgeState(p.Repo, st)
	}
	err = p.push(ctx, it, &st)
	if err != nil {
		st.Outcome, st.Reason, st.Actions = ForgeFailed, err.Error(), carriedActions(err)
		st.Actions = append(st.Actions, actions.PushStory(it.ID))
	}
	if werr := writeForgeState(p.Repo, st); werr != nil {
		return st, errors.Join(err, werr)
	}
	return st, err
}

// skip is why the story is not pushed, or "" when it is, with the
// operator's steps it names as actions (ADR-0402): turning on the forge host
// action while it is off; none for the rest.
func (p ForgePush) skip(it *workitem.Item) (string, []actions.Action) {
	switch {
	case !p.Repo.Manifest.Acceptance.PullRequest():
		return fmt.Sprintf("acceptance.mode is %s, so %s is accepted on this machine and flai pushes nothing: set acceptance.mode: pull-request in system-flow.yaml to have stories in %s pushed and their pull requests opened",
			p.Repo.Manifest.Acceptance.ModeOrDefault(), it.ID, acceptanceStates(p.Repo.Flow())), nil
	case p.HostAction != nil && !p.HostAction():
		return "the forge host action is off for this project, so flai serve pushes nothing: turning it on is the operator's, with **Turn on forge** or the forge toggle on the Features page",
			[]actions.Action{actions.TurnOn(hostapi.ActionForge)}
	case !p.Repo.Flow().AwaitsAcceptance(it.Type, it.Status):
		review := acceptanceStates(p.Repo.Flow())
		return fmt.Sprintf("%s is %s, not in %s: flai pushes a story's branch and opens its pull request once the story is in %s", it.ID, it.Status, review, review), nil
	}
	return "", nil
}

func (p ForgePush) now() time.Time {
	if p.Now == nil {
		return time.Now()
	}
	return p.Now()
}

func (p ForgePush) git() execx.Runner {
	if p.Git == nil {
		return execx.System{}
	}
	return p.Git
}

func (p ForgePush) newForge(name, remote string) (forge.Forge, error) {
	if p.NewForge == nil {
		return forge.New(name, remote, p.Token.Read, forge.GitHubAPI)
	}
	return p.NewForge(name, remote, p.Token.Read)
}

// adapter is the project's forge, bound to origin's repository, once the
// token can be read: a push and a read of story's pull request reach the
// forge through it.
func (p ForgePush) adapter(git execx.Runner, root, story string) (forge.Forge, error) {
	name := p.Repo.Manifest.Acceptance.ForgeOrDefault()
	if p.Token.Read == nil {
		return nil, fmt.Errorf("flai was given no way to read the %s token, so it pushes nothing: start flai serve with flai serve start", name)
	}
	if _, err := p.Token.Read(); err != nil {
		return nil, fmt.Errorf("%s's pull request cannot be opened without the %s token, so flai pushes nothing: %w (flai serve, and flai host that starts it, read it from the environment they started with)", story, name, err)
	}
	url, err := git.Run(root, "git", "remote", "get-url", "origin")
	if err != nil {
		return nil, fmt.Errorf("the project has no origin remote to push %s to (%s): add the forge's repository on the dashboard's %s page", storygit.Branch(story), gitSaid(url, err), actions.MainCheckoutPage)
	}
	return p.newForge(name, strings.TrimSpace(url))
}

// push pushes it's branch and opens or updates its pull request, recording
// in st what it did as it goes, so that a push that succeeded is kept when
// the request after it fails.
func (p ForgePush) push(ctx context.Context, it *workitem.Item, st *ForgeState) error {
	git, root := p.git(), mainCheckout(p.Repo)
	branch := storygit.Branch(it.ID)
	f, err := p.adapter(git, root, it.ID)
	if err != nil {
		return err
	}
	pr, merged, err := mergedRequest(ctx, p.Repo, f, p.Token.Env, it.ID, st.PullRequest, p.now())
	if err != nil {
		return err
	}
	if merged {
		st.Outcome, st.PullRequest, st.URL = ForgeMerged, pr.Number, pr.URL
		st.Reason = fmt.Sprintf("%s's pull request #%d is merged on %s %s, so flai pushes %s no more and opens no other pull request for it: accepting %s is the operator's, with **Accept** on its review page",
			it.ID, pr.Number, f.Name(), f.Repository(), branch, it.ID)
		st.Actions = []actions.Action{actions.Accept(it.ID)}
		return nil
	}
	local, err := git.Run(root, "git", "rev-parse", "--verify", "--quiet", "refs/heads/"+branch+"^{commit}")
	if err != nil || local == "" {
		// the words keep the agent's command; the operator's step is the
		// button beside them (ADR-0402 § 3)
		return actions.WithActions(fmt.Errorf("this repository has no branch %s to push: open it with flai stream open %s, or move %s back to in-progress", branch, it.ID, it.ID),
			actions.OpenNarrative(it.ID))
	}
	st.LocalHead = local
	remote, err := remoteHead(git, root, branch)
	if err != nil {
		return err
	}
	st.RemoteHead = remote
	plan, err := planPush(it.ID, local, remote, st.LastPushed, func() bool {
		_, err := git.Run(root, "git", "merge-base", "--is-ancestor", remote, local)
		return err == nil
	})
	if err != nil {
		return err
	}
	if plan == pushNone {
		st.Outcome, st.LastPushed = ForgeUpToDate, local
	} else {
		if err := pushBranch(git, root, it.ID, local, remote, st.LastPushed, plan); err != nil {
			return err
		}
		st.Outcome, st.LastPushed, st.RemoteHead = ForgePushed, local, local
		st.PushedAt, st.Forced = st.At, plan == pushLease
	}
	return p.request(ctx, f, git, root, it, st)
}

// request opens the story's pull request, or updates the one its branch has
// when its title, body, or base is not what flai would write.
func (p ForgePush) request(ctx context.Context, f forge.Forge, git execx.Runner, root string, it *workitem.Item, st *ForgeState) error {
	base, err := storygit.MainBranch(git, root)
	if err != nil {
		return fmt.Errorf("could not tell the main branch %s's pull request merges into: %w", it.ID, err)
	}
	spr, err := storyPullRequest(p.Repo, root, it)
	if err != nil {
		return err
	}
	in := forge.PullRequestInput{Head: storygit.Branch(it.ID), Base: base, Title: spr.PullRequestTitle()}
	if in.Body, err = spr.PullRequestBody(); err != nil {
		return fmt.Errorf("%w; flai tries again at its next look", err)
	}
	fctx, cancel := context.WithTimeout(ctx, forgeTimeout)
	defer cancel()
	pr, found, err := f.FindPullRequest(fctx, in.Head)
	if err != nil {
		return forgeReason(f, p.Token.Env, it.ID, err)
	}
	change := RequestOpened
	if found {
		change = RequestUpdated
		if sameRequest(pr, in) {
			change = RequestUnchanged
		}
	}
	if change != RequestUnchanged {
		if pr, err = f.OpenPullRequest(fctx, in); err != nil {
			return forgeReason(f, p.Token.Env, it.ID, err)
		}
	}
	st.PullRequest, st.URL, st.Request = pr.Number, pr.URL, change
	return nil
}

// mergedRequest is story's pull request when the forge has merged it, found
// by the number flai kept for it: from the kept status once flai has seen it
// merged, and from the forge otherwise, when pushed, the number of the push
// record, or the kept status's, names one. A merge it finds on the forge is
// kept, so that it is asked no more. A story with no number kept has none
// merged.
func mergedRequest(ctx context.Context, repo *workitem.Repo, f forge.Forge, env, story string, pushed int, now time.Time) (forge.PullRequest, bool, error) {
	kept, _, err := forge.ReadStatus(repo.CacheDir(), story)
	if err != nil {
		return forge.PullRequest{}, false, err
	}
	if kept.State == forge.PullRequestMerged {
		return forge.PullRequest{Number: kept.PullRequest, URL: kept.URL, Head: storygit.Branch(story), HeadSHA: kept.HeadSHA, State: kept.State}, true, nil
	}
	n := cmp.Or(pushed, kept.PullRequest)
	if n == 0 {
		return forge.PullRequest{}, false, nil
	}
	fctx, cancel := context.WithTimeout(ctx, forgeTimeout)
	defer cancel()
	pr, err := f.PullRequest(fctx, n)
	switch {
	case errors.Is(err, forge.ErrNotFound):
		// a number the forge does not know merged nothing; a repository the
		// token cannot see fails the push's own calls, which say so
		return forge.PullRequest{}, false, nil
	case err != nil:
		return forge.PullRequest{}, false, forgeReason(f, env, story, err)
	}
	if pr.State != forge.PullRequestMerged || pr.Head != storygit.Branch(story) {
		return pr, false, nil
	}
	return pr, true, keepMerged(repo, story, pr, now)
}

// keepMerged records in story's kept status that its pull request pr is
// merged, keeping the checks and reviews last read.
func keepMerged(repo *workitem.Repo, story string, pr forge.PullRequest, now time.Time) error {
	st, ok, err := forge.ReadStatus(repo.CacheDir(), story)
	if err != nil {
		return err
	}
	if !ok {
		st = forge.Status{Story: story, HeadSHA: pr.HeadSHA, ReadAt: now.UTC().Format(time.RFC3339)}
	}
	st.PullRequest, st.URL, st.State = pr.Number, cmp.Or(pr.URL, st.URL), forge.PullRequestMerged
	return forge.WriteStatus(repo.CacheDir(), st)
}

// sameRequest is whether pr already has what in would write: the forge may
// end its lines with CRLF and drop the trailing blank lines of a body.
func sameRequest(pr forge.PullRequest, in forge.PullRequestInput) bool {
	norm := func(s string) string { return strings.TrimSpace(strings.ReplaceAll(s, "\r\n", "\n")) }
	return pr.Title == in.Title && pr.Base == in.Base && norm(pr.Body) == norm(in.Body)
}

// storyPullRequest is what the story's pull request is built from: its
// criteria, its last flai verify result, and the project's template.
func storyPullRequest(repo *workitem.Repo, root string, it *workitem.Item) (forge.StoryPullRequest, error) {
	spr := forge.StoryPullRequest{ID: it.ID, Title: it.Title}
	for _, c := range itemedit.Criteria(it.Body) {
		spr.Criteria = append(spr.Criteria, forge.Criterion{Text: c.Text, Ticked: c.Ticked})
	}
	rep, ok, err := verify.LastReport(repo, it.ID)
	if err != nil {
		return spr, err
	}
	if ok {
		spr.Verify = &forge.VerifyResult{Passed: rep.Passed, StoppedAt: rep.StoppedAt, Commit: rep.Commit, RanAt: rep.RanAt}
	}
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(pullRequestTemplate)))
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return spr, fmt.Errorf("read the project's pull request template %s: %w; check that it is readable", pullRequestTemplate, err)
	default:
		spr.Template = string(data)
	}
	return spr, nil
}

// pushKind is how a story's branch is pushed.
type pushKind int

const (
	// pushNone pushes nothing: origin has the local head.
	pushNone pushKind = iota
	// pushPlain pushes as a fast-forward, or creates origin's branch.
	pushPlain
	// pushLease pushes over origin's branch, which a sync rebased, with a
	// lease on the head flai last pushed.
	pushLease
)

// planPush decides how story's branch, at local here and remote on origin
// (empty when origin has none), is pushed; isAncestor says whether remote
// is in the local branch, asked only when the heads differ. A branch whose
// origin head is not in it and that flai never pushed is refused: flai
// cannot tell the commits it would force over are its own. The refusal keeps
// the commands the story's agent runs, and carries the operator's Delete the
// branch on origin at remote, the head those commits were read at.
func planPush(story, local, remote, lastPushed string, isAncestor func() bool) (pushKind, error) {
	branch := storygit.Branch(story)
	switch {
	case remote == "":
		return pushPlain, nil
	case remote == local:
		return pushNone, nil
	case isAncestor():
		return pushPlain, nil
	case lastPushed == "":
		drop := actions.DeleteOriginBranch(story, remote)
		return pushNone, actions.WithActions(fmt.Errorf("origin's %[1]s is at %[2]s, which is not in the local branch at %[3]s, and flai has not pushed %[4]s before, so it does not know those commits are its own and will not force over them: "+
			"bring them into the story's branch (git fetch origin %[1]s, then rebase it onto them or merge them), or, when they are not wanted, have the operator press **%[5]s**; flai pushes it at its next look",
			branch, short(remote), short(local), story, drop.Label), drop)
	}
	return pushLease, nil
}

// pushBranch pushes local to origin's branch of story, plainly or with a
// lease on lastPushed; it never forces without the lease, nor any other
// branch. A lease refused because origin's branch is at a head flai did not
// push carries the operator's Delete the branch on origin at that head; any
// other refusal is the credentials' or the connection's, and carries none.
func pushBranch(git execx.Runner, root, story, local, remote, lastPushed string, kind pushKind) error {
	branch := storygit.Branch(story)
	ref := "refs/heads/" + branch
	args := []string{"push", "--quiet"}
	if kind == pushLease {
		args = append(args, "--force-with-lease="+ref+":"+lastPushed)
	}
	args = append(args, "origin", local+":"+ref)
	out, err := git.Run(root, "git", args...)
	if err == nil {
		return nil
	}
	if kind == pushLease && remote != lastPushed {
		drop := actions.DeleteOriginBranch(story, remote)
		return actions.WithActions(fmt.Errorf("git refused to push %[1]s, which a sync rebased, over origin's at %[2]s with a lease on %[3]s, the head flai last pushed (%[4]s): someone pushed to origin's %[1]s since. "+
			"Bring their commits into the story's branch (git fetch origin %[1]s, then rebase it onto them or merge them), or, when they are not wanted, have the operator press **%[5]s**; flai pushes it at its next look",
			branch, short(remote), short(lastPushed), gitSaid(out, err), drop.Label), drop)
	}
	return fmt.Errorf("git refused to push %s to origin (%s): give the host's git credentials push access to origin's repository; flai tries again at its next look", branch, gitSaid(out, err))
}

// remoteHead is the head of branch on origin, or "" when origin has none.
func remoteHead(git execx.Runner, root, branch string) (string, error) {
	ref := "refs/heads/" + branch
	out, err := git.Run(root, "git", "ls-remote", "origin", ref)
	if err != nil {
		return "", fmt.Errorf("could not read %s on origin (%s): check that origin is reachable from this host and that its git credentials can read it; flai tries again at its next look", branch, gitSaid(out, err))
	}
	for line := range strings.SplitSeq(out, "\n") {
		if sha, name, ok := strings.Cut(strings.TrimSpace(line), "\t"); ok && name == ref {
			return sha, nil
		}
	}
	return "", nil
}

// forgeReason says why the forge refused the story's pull request and what
// clears it, naming the token's variable and never the token.
func forgeReason(f forge.Forge, env, story string, err error) error {
	name, repo := f.Name(), f.Repository()
	switch {
	case errors.Is(err, forge.ErrUnauthorized):
		return fmt.Errorf("%s did not accept the token in %s (%w): put a valid token in %s where flai serve starts, or name the variable that holds one with flai serve forge %s --token-env NAME", name, env, err, env, name)
	case errors.Is(err, forge.ErrForbidden):
		return fmt.Errorf("%s refused the token in %s this request (%w): give it pull requests write access to %s (pull requests: write for a fine-grained token, the repo scope for a classic one), or wait for the rate limit to reset", name, env, err, repo)
	case errors.Is(err, forge.ErrNotFound):
		return fmt.Errorf("%s has no repository %s that the token in %s can see (%w): check that origin names it and that the token is granted access to it", name, repo, env, err)
	}
	return fmt.Errorf("could not open or update %s's pull request on %s %s (%w); flai tries again at its next look", story, name, repo, err)
}

// gitSaid is git's own words for a failed command, or the error when it said nothing.
func gitSaid(out string, err error) string {
	if s := strings.TrimSpace(out); s != "" {
		return s
	}
	return err.Error()
}

// short is the first twelve characters of a commit's name.
func short(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}

// mainCheckout is the project's main checkout, which holds origin's
// configuration, the story branches, and the pull request template.
func mainCheckout(repo *workitem.Repo) string {
	if repo.MainRoot != "" {
		return repo.MainRoot
	}
	return repo.Root
}

// forgePass pushes the stories in review of one served project once a
// minute; its git and its forge come from the options, so that it is
// tested without a remote or a forge.
type forgePass struct {
	o  Options
	e  Entry
	wg *sync.WaitGroup
}

func newForgePass(o Options, e Entry, wg *sync.WaitGroup) *forgePass {
	return &forgePass{o: o, e: e, wg: wg}
}

// start looks now and then every minute in the background until ctx ends:
// a push or a forge call may take long, and the project's other looks must
// not wait for it.
func (p *forgePass) start(ctx context.Context) {
	p.wg.Add(1)
	go func() {
		defer p.wg.Done()
		for {
			p.look(ctx)
			select {
			case <-ctx.Done():
				return
			case <-time.After(forgeEvery):
			}
		}
	}()
}

func (p *forgePass) enabled() bool {
	return p.o.Host.Enabled != nil && p.o.Host.Enabled(hostapi.ActionForge, p.e.Root)
}

func (p *forgePass) token(name string) ForgeToken {
	if p.o.ForgeToken == nil {
		return ForgeToken{}
	}
	return p.o.ForgeToken(name)
}

// look pushes each story in review, a state the workflow's acceptance
// leaves from, when the project accepts through pull requests and the forge
// host action is on, and settles each one's failure thread; it resolves the
// failure thread of a story that left review. It then reads each pushed
// story's pull request back, and sends the story back along the workflow's
// send-back transition on a failure there (forgestatus.go).
func (p *forgePass) look(ctx context.Context) {
	if !p.enabled() {
		return
	}
	repo, err := openRepo(p.o, p.e.Root)
	if err != nil || !repo.Manifest.Acceptance.PullRequest() {
		return
	}
	items, err := repo.List(false)
	if err != nil {
		p.o.Logger.Warn("stories in review not pushed", "component", "serve", "root", p.e.Root, "err", err.Error())
		return
	}
	token := p.token(repo.Manifest.Acceptance.ForgeOrDefault())
	inReview := map[string]bool{}
	var reads readLook
	var pushed, opened, updated, failed []string
	for _, it := range items {
		if it.Type != workitem.Story || !repo.Flow().AwaitsAcceptance(it.Type, it.Status) {
			continue
		}
		if ctx.Err() != nil {
			return
		}
		inReview[it.ID] = true
		was, _, _ := ReadForgeState(repo, it.ID)
		st, err := PushStory(ctx, ForgePush{Repo: repo, Story: it.ID, Git: gitOf(p.o), Token: token, NewForge: p.o.NewForge, HostAction: p.enabled, Now: p.o.Now})
		if st.Story == "" {
			p.o.Logger.Warn("story in review not pushed", "component", "serve", "root", p.e.Root, "story", it.ID, "err", err.Error())
			continue
		}
		p.settle(repo, st)
		p.journal(was, st)
		if st.PullRequest > 0 && (st.Outcome == ForgePushed || st.Outcome == ForgeUpToDate) {
			p.readBack(ctx, repo, it, token, &reads)
		}
		switch st.Outcome {
		case ForgeFailed:
			failed = append(failed, st.Story)
		case ForgePushed:
			pushed = append(pushed, st.Story)
		}
		switch st.Request {
		case RequestOpened:
			opened = append(opened, st.Story)
		case RequestUpdated:
			updated = append(updated, st.Story)
		}
	}
	p.leftReview(repo, inReview)
	p.closedSendBacks(repo, items)
	reads.log(p.o.Logger, p.e.Root)
	if len(pushed)+len(opened)+len(updated) > 0 {
		p.o.Logger.Info("stories in review pushed", "component", "serve", "root", p.e.Root,
			"pushed", strings.Join(pushed, ","), "opened", strings.Join(opened, ","), "updated", strings.Join(updated, ","))
	}
	if len(failed) > 0 {
		p.o.Logger.Warn("stories in review not pushed", "component", "serve", "root", p.e.Root, "failed", strings.Join(failed, ","))
	}
}

// settle keeps the story's one failure thread: it opens it on a failure,
// adds an entry when the reason changes, and resolves it once a push
// succeeds. A thread someone resolved while the same failure stands is not
// opened again until the reason changes. A pull request found merged while
// the thread is open adds an entry carrying Accept and resolves the thread:
// the failure is over, the review page has its own Accept, and an open
// thread would hold the orchestrator's acceptance (BlockThreadOpen). Each
// entry carries the actions of the state's reason.
func (p *forgePass) settle(repo *workitem.Repo, st ForgeState) {
	if st.Outcome == ForgeSkipped {
		return
	}
	th := failureThread(repo, st.Story)
	now := p.o.Now()
	next := st
	switch {
	case st.Outcome == ForgeMerged && th != nil:
		if _, err := threads.ReplyWith(repo, th.ID, forgeAuthor, pushedNote(st), now, threads.Marks{Actions: st.Actions}); err != nil {
			p.o.Logger.Warn("forge merge not written on its thread", "component", "serve", "root", p.e.Root, "story", st.Story, "thread", th.ID, "err", err.Error())
			return
		}
		if _, err := threads.Resolve(repo, th.ID, forgeAuthor, "", now); err != nil {
			p.o.Logger.Warn("forge failure thread not resolved", "component", "serve", "root", p.e.Root, "story", st.Story, "thread", th.ID, "err", err.Error())
			return
		}
		next.Thread, next.ThreadReason = "", ""
	case st.Outcome != ForgeFailed:
		if th != nil {
			if _, err := threads.Resolve(repo, th.ID, forgeAuthor, pushedNote(st), now); err != nil {
				p.o.Logger.Warn("forge failure thread not resolved", "component", "serve", "root", p.e.Root, "story", st.Story, "thread", th.ID, "err", err.Error())
				return
			}
		}
		next.Thread, next.ThreadReason = "", ""
	case th != nil:
		next.Thread = th.ID
		if st.ThreadReason != st.Reason {
			if _, err := threads.ReplyWith(repo, th.ID, forgeAuthor, failureText(st), now, threads.Marks{Actions: st.Actions}); err != nil {
				p.o.Logger.Warn("forge failure not written on its thread", "component", "serve", "root", p.e.Root, "story", st.Story, "thread", th.ID, "err", err.Error())
				return
			}
			next.ThreadReason = st.Reason
		}
	case st.Thread != "" && st.ThreadReason == st.Reason:
		// resolved by someone while the same failure stands
	default:
		opened, err := threads.NewByFlai(repo, threads.NewOptions{Title: failureTitle(st.Story), On: st.Story, Author: forgeAuthor, Text: failureText(st), Now: now, Actions: st.Actions})
		if err != nil {
			p.o.Logger.Warn("forge failure thread not opened", "component", "serve", "root", p.e.Root, "story", st.Story, "err", err.Error())
			return
		}
		next.Thread, next.ThreadReason = opened.ID, st.Reason
	}
	if next.Thread != st.Thread || next.ThreadReason != st.ThreadReason {
		if err := writeForgeState(repo, next); err != nil {
			p.o.Logger.Warn("forge failure thread not recorded", "component", "serve", "root", p.e.Root, "story", st.Story, "err", err.Error())
		}
	}
}

// leftReview resolves the failure thread of each story flai recorded one
// for that is no longer in review: flai pushes it no more. A thread the
// story's move back to review resolved first is left as it is (ADR-0410 §2).
func (p *forgePass) leftReview(repo *workitem.Repo, inReview map[string]bool) {
	files, _ := filepath.Glob(filepath.Join(repo.CacheDir(), "forge", "*.json"))
	for _, f := range files {
		id := strings.TrimSuffix(filepath.Base(f), ".json")
		if inReview[id] {
			continue
		}
		st, ok, err := ReadForgeState(repo, id)
		if err != nil || !ok || st.Thread == "" {
			continue
		}
		if th := failureThread(repo, id); th != nil {
			why := fmt.Sprintf("%s is no longer in %s, so flai serve pushes it no more.", id, acceptanceStates(repo.Flow()))
			if _, err := threads.Resolve(repo, th.ID, forgeAuthor, why, p.o.Now()); err != nil {
				p.o.Logger.Warn("forge failure thread not resolved", "component", "serve", "root", p.e.Root, "story", id, "thread", th.ID, "err", err.Error())
				continue
			}
		}
		st.Thread, st.ThreadReason = "", ""
		if err := writeForgeState(repo, st); err != nil {
			p.o.Logger.Warn("forge failure thread not recorded", "component", "serve", "root", p.e.Root, "story", id, "err", err.Error())
		}
	}
}

// journal records a push or a request that changed something, and a
// failure the first time its reason is seen.
func (p *forgePass) journal(was, st ForgeState) {
	if p.o.Host.Record == nil {
		return
	}
	entry := hostapi.Entry{At: st.At, Action: hostapi.ActionForge, Method: "serve.forge", Project: p.e.Key, Root: p.e.Root, By: forgeAuthor}
	switch {
	case st.Outcome == ForgeFailed:
		if was.Outcome == ForgeFailed && was.Reason == st.Reason {
			return
		}
		entry.Outcome, entry.Detail = "failed", fmt.Sprintf("could not push %s or open its pull request: %s", st.Story, st.Reason)
	case st.Outcome == ForgePushed || st.Request == RequestOpened || st.Request == RequestUpdated:
		entry.Outcome, entry.Detail = "done", pushedNote(st)
	default:
		return
	}
	p.o.Host.Record(entry)
}

// acceptanceStates names the states a story waits for its acceptance in, as
// flow gives them: review with the baseline.
func acceptanceStates(flow workflow.Workflow) string {
	return strings.Join(flow.AcceptFrom(workflow.TypeStory), " or ")
}

// failureThread is the open thread flai serve opened on story for a failure, or nil.
func failureThread(repo *workitem.Repo, story string) *threads.Thread {
	open, err := threads.OpenByFlai(repo, story, forgeAuthor, failureTitle(story))
	if err != nil || len(open) == 0 {
		return nil
	}
	return open[0]
}

// failureTitle is the title of the failure thread on story, which the
// story's move back to review knows it by (sendback.KindPush).
func failureTitle(story string) string { return sendback.PushFailureTitle(story) }

// failureText names the reason, which says what clears it, in a block that
// keeps its variable names and commands as they are, offers the operator's
// push now with Push to the forge, which the entry carries, and sends the
// operator to the story's review page, where its pull request shows.
func failureText(st ForgeState) string {
	return fmt.Sprintf("flai serve could not push %s to origin or open or update its pull request:\n\n%s\n\n"+
		"It tries again every minute, and resolves this thread once the push and the pull request succeed, or once %[3]s is no longer in review; the move of %[3]s back to review resolves it too. Once the cause is cleared, push it now with **Push to the forge**. %[3]s's review page shows its pull request as flai serve last read it.",
		storygit.Branch(st.Story), mdlint.Fenced(st.Reason), st.Story)
}

// pushedNote says what a push that succeeded did, or, for a pull request
// found merged, that accepting the story is the operator's, with Accept.
func pushedNote(st ForgeState) string {
	if st.Outcome == ForgeMerged {
		return fmt.Sprintf("flai serve found %s's pull request #%d merged on the forge, so it pushes %s no more. Accepting %s is the operator's, with **Accept** on its review page.",
			st.Story, st.PullRequest, storygit.Branch(st.Story), st.Story)
	}
	branch := fmt.Sprintf("origin's %s is at %s", storygit.Branch(st.Story), short(st.RemoteHead))
	if st.Outcome == ForgePushed {
		branch = fmt.Sprintf("pushed %s at %s", storygit.Branch(st.Story), short(st.LastPushed))
		if st.Forced {
			branch += " with a lease on the head it last pushed, after a sync rebased it"
		}
	}
	request := "its pull request"
	if st.PullRequest > 0 {
		request = fmt.Sprintf("pull request #%d", st.PullRequest)
	}
	switch st.Request {
	case RequestOpened:
		request = "opened " + request
	case RequestUpdated:
		request = "updated " + request
	default:
		request += " is up to date"
	}
	if st.URL != "" {
		request += ", " + st.URL
	}
	return fmt.Sprintf("flai serve %s, and %s.", branch, request)
}
