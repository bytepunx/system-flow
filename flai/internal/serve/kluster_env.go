package serve

import (
	"cmp"
	"fmt"
	"os"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/kluster"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// KlusterEnv is the environment a checks run for story gets (ADR-0254 §8):
// the variables of its namespace, as Cluster.Env gives them, while the
// kluster host action is on for the project, its manifest has a kluster:
// block, and the namespace's record passed at the head of the story's
// branch, which git reads in the main checkout. The variables name the
// cluster of the kluster: block at the commit the namespace was deployed at,
// and of the config file that block names, which git reads in the story's
// worktree (ADR-0353). Otherwise it is nil, and so is ns, the namespace. Only
// what cannot be read is an error: a block at that commit that cannot be read
// is one, naming the commit and the fault, never main's block in its place.
func KlusterEnv(repo *workitem.Repo, story string, git execx.Runner, enabled func(action, root string) bool) (ns string, env []string, err error) {
	ns, env, _, err = klusterEnvWhy(repo, story, git, enabled, false)
	return ns, env, err
}

// klusterEnvWhy is KlusterEnv with why, when it gives no variables, in a
// refusal's words: the action off, no block, no record, a record that did
// not pass, no branch, or a record at another commit. The review's checks
// run passes over a story with none silently; a checks run its agent asks
// for is refused with why. With atHead, a record is at the head as the
// acceptance gate judges it (kluster.AtHead, ADR-0292 §3), the head or a
// commit followed only by changes under the design, docs, and wip folders,
// as for the checks the review pass runs alone; without it, only at the head
// itself, as for a checks run a story's agent asks for, flai kluster env and
// exec, and flai checks. A block that cannot be read at the record's commit
// is a *blockUnreadError.
func klusterEnvWhy(repo *workitem.Repo, story string, git execx.Runner, enabled func(action, root string) bool, atHead bool) (ns string, env []string, why string, err error) {
	root, m := mainCheckout(repo), repo.Manifest
	switch {
	case m.Kluster == nil:
		return "", nil, "the manifest has no kluster: block", nil
	case enabled == nil || !enabled(hostapi.ActionKluster, root):
		return "", nil, "the kluster host action is off for this project", nil
	}
	story = workitem.CanonicalID(story)
	ns, err = kluster.StoryNamespace(story)
	if err != nil {
		return "", nil, "", err
	}
	r, ok, err := kluster.ReadRecord(root, ns)
	if err != nil {
		return "", nil, "", fmt.Errorf("read the kluster record of %s's namespace %s, to give its checks the namespace: %w", story, ns, err)
	}
	head, _ := kluster.StoryHead(git, root, story)
	switch {
	case !ok:
		return "", nil, fmt.Sprintf("%s's namespace %s was never deployed: it has no record", story, ns), nil
	case r.Outcome != kluster.OutcomePassed:
		return "", nil, fmt.Sprintf("the last deploy of %s's namespace %s, at %s, ended %s, not passed", story, ns, orUnresolved(short(r.Commit)), cmp.Or(r.Outcome, "with no outcome")), nil
	case head == "":
		return "", nil, fmt.Sprintf("%s has no branch story/%s whose head its namespace %s could be deployed at", story, story, ns), nil
	case head != r.Commit && !atHead:
		return "", nil, fmt.Sprintf("%s's namespace %s was deployed at %s, not at the story branch's head %s", story, ns, short(r.Commit), short(head)), nil
	case head != r.Commit:
		judged, err := kluster.AtHead(git, root, m, r.Commit, head)
		if err != nil {
			return "", nil, "", fmt.Errorf("judge the kluster record of %s's namespace %s at the story branch's head %s, to give its checks the namespace: %w", story, ns, short(head), err)
		}
		if !judged.AtHead {
			return "", nil, fmt.Sprintf("%s's namespace %s was deployed at %s, not at the story branch's head %s: %s", story, ns, short(r.Commit), short(head), judged.Why), nil
		}
	}
	// the namespace's variables are those of the cluster it was deployed to:
	// the block at its record's commit, as its deploy read it, never main's
	// in its place (ADR-0353, S-0901)
	dir := storyCommitsDir(repo, story, r.Checkout)
	c, _, err := kluster.Cluster{Root: root, Exec: kluster.System{}}.AtCommitIn(git, dir, r.Commit)
	if err != nil {
		return "", nil, "", &blockUnreadError{story: story, ns: ns, commit: r.Commit, err: err}
	}
	t, err := kluster.StoryTarget(story, r.Checkout, r.Commit)
	if err != nil {
		return "", nil, "", err
	}
	return ns, c.Env(t), "", nil
}

// storyCommitsDir is the folder git reads story's commits in: its worktree,
// else checkout, the folder its namespace was deployed from, else the main
// checkout, the first that is a folder; each shares the repository's
// commits.
func storyCommitsDir(repo *workitem.Repo, story, checkout string) string {
	for _, dir := range []string{repo.WorktreePath(story), checkout} {
		if info, err := os.Stat(dir); dir != "" && err == nil && info.IsDir() {
			return dir
		}
	}
	return mainCheckout(repo)
}

// blockUnreadError is klusterEnvWhy's refusal of a story's namespace whose
// kluster: block, or the config file it names, cannot be read at the commit
// the namespace was deployed at: its checks run is refused, naming the
// commit and the fault, rather than run against main's cluster (ADR-0353).
type blockUnreadError struct {
	story, ns, commit string
	err               error
}

func (e *blockUnreadError) Error() string {
	return fmt.Sprintf("the kluster: block %s's namespace %s was deployed with cannot be read at %s, so its checks get no namespace rather than main's cluster: %v", e.story, e.ns, short(e.commit), e.err)
}

func (e *blockUnreadError) Unwrap() error { return e.err }
