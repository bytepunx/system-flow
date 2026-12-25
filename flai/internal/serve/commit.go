package serve

import (
	"context"
	"os"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Commit starts a story's agent, in a new session, to commit what its
// worktree holds and nothing else, on the operator's word (S-0140): flai
// serve agent commit, or the story page's button when the acceptance preview
// finds the worktree uncommitted. It is for a story in a state of the waiting
// kind, review in the baseline: its agent has ended, and the work it left
// uncommitted stops the acceptance. It is refused while the agent action is
// off for the project, carrying the operator's Turn on agent (ADR-0402), when the story is in a state of another kind, while
// its agent runs or waits for an answer, when it has no worktree or the
// worktree holds nothing uncommitted, when its agent runs elsewhere (harness
// none, ADR-0242), and when nothing can start it. The limit of the
// active-work states does not apply: the story is past them.
func Commit(ctx context.Context, o Options, e Entry, story string) (*AgentRun, error) {
	cfg := o.Agent(e.Root)
	if !cfg.Enabled {
		return nil, hostActionOff("the agent host action", hostapi.ActionAgent)
	}
	if !StoryID.MatchString(story) {
		return nil, refused("%q is not a story's ID", story)
	}
	repo, err := openRepo(o, e.Root)
	if err != nil {
		return nil, err
	}
	it, err := repo.Get(story)
	if err != nil {
		return nil, err
	}
	if it.Type != workitem.Story {
		return nil, refused("%s is %s; only a story has an agent", it.ID, it.Type)
	}
	if wf := repo.Flow(); !isWaiting(wf, it.Status) {
		var waits []string
		for _, s := range wf.OfKind(workflow.KindWaiting) {
			waits = append(waits, s.Name)
		}
		return nil, refused("%s is in %s; only a story in %s has its worktree committed this way, and one in progress commits its own", it.ID, it.Status, strings.Join(waits, " or "))
	}
	switch run := o.Dir.AgentStates()[e.Root].Stories[it.ID]; {
	case run.running():
		return nil, refused("%s's agent is running (pid %d, started %s)", it.ID, run.PID, run.Started)
	case run != nil && run.Outcome == OutcomeAsked:
		return nil, refused("%s's agent is %s; flai serve starts it again when that comes", it.ID, run.awaits())
	}
	wt := repo.WorktreePath(it.ID)
	if _, err := os.Stat(wt); err != nil {
		return nil, refused("%s has no worktree at %s, so there is nothing to commit", it.ID, repo.RelToMain(wt))
	}
	repo.Git = o.Git
	if repo.Git == nil {
		repo.Git = execx.System{}
	}
	dirty, err := repo.Uncommitted(it.ID)
	if err != nil {
		return nil, err
	}
	if len(dirty) == 0 {
		return nil, refused("the worktree %s has nothing uncommitted", repo.RelToMain(wt))
	}
	// the project's default when the story's agent names no harness
	// (ADR-0251), and flai's built-in default under both (ADR-0261)
	if err := cfg.refuseHarness(repo, it.ID, cfg.storyAgent(repo, it)); err != nil {
		return nil, err
	}
	return startNow(ctx, o, e, readyStory{ID: it.ID, Commit: wt})
}
