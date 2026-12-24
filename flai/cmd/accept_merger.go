package cmd

import (
	"fmt"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/sendback"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/upgrade"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// handAcceptStop hands the acceptance's own rebase of story's branch, which
// stop says stopped on conflicts in the story's worktree, to the merger
// while it can run (ADR-0400 §5): it records the stop as the story's rebase
// merge, by by, and answers it, the rebase left waiting. It answers nil, the
// rebase for the caller to abort as before, while the merger cannot run, for
// a stop with no path in conflict, or one it cannot record, which it warns
// of (ADR-0400 §6).
func (a *app) handAcceptStop(repo *workitem.Repo, story, by string, stop *syncStopped) *upgrade.RebaseMerge {
	if len(stop.Conflicts) == 0 || stop.Said != "" {
		return nil
	}
	if ok, why := a.mergerCanRun(repo); !ok {
		a.logger().Info("acceptance's rebase stop left to the story's agent: the merger cannot run", "component", "accept", "item", story, "why", why)
		return nil
	}
	m, err := upgrade.RecordRebase(upgrade.RebaseOptions{Runner: a.runner, Root: mainRootOf(repo), Story: story, Worktree: repo.WorktreePath(story), By: orDefault(by, storygit.SentBackAuthor), Now: a.now()})
	if err != nil {
		a.logger().Warn("acceptance's rebase stop not handed to the merger; the acceptance aborts it", "component", "accept", "item", story, "err", err.Error())
		return nil
	}
	a.logger().Info("acceptance's rebase stop handed to the merger", "component", "accept", "item", story, "round", m.Round, "pending", m.Pending())
	return m
}

// sentBackMergerText is what the send back's thread tells story's agent when
// the acceptance, who, handed its rebase's stop to the merger (ADR-0400 §5):
// each path, the rebase merge that holds them and what waits, that the
// rebase waits in the worktree, that the agent leaves the paths to the
// merger and the operator, and how it continues the rebase once every file
// is approved and comes back to review.
func sentBackMergerText(story, branch, who string, stop *syncStopped, merge *upgrade.RebaseMerge) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s rebased `%s` onto `%s`, and the rebase stopped on conflicts that the merge of the issue files, the ADR index, the issue summary, the shared markdown files, and the Go files whose sides only add declarations did not settle, in:\n\n", capitalize(who), branch, stop.Base)
	for _, p := range stop.Conflicts {
		fmt.Fprintf(&b, "- `%s`\n", p)
	}
	fmt.Fprintf(&b, "\nThe merger has them: %s. The rebase waits in `%s`, on `%s`, and flai moved %s back to in-progress. "+
		"The merger settles the conflicts in the worktree and records each block with `flai upgrade resolve --story %s`; the operator settles a block it leaves open on the dashboard's merge page, `/merge/%s`. "+
		"This thread is for %s's agent, which leaves the conflicting paths alone meanwhile: `flai stream sync %s` refuses, naming what waits, until every file is approved, and once they are, flai stages them and `flai stream sync %s` continues the rebase. "+
		"Then close out again and move %s to review again; flai serve resolves this thread once %s is back in review. `%s` shows what waits. %s",
		merge.Waits(), stop.Worktree, branch, story, story, story, story, story, story, story, story, storygit.MergeStatus(story), sendback.RebaseAgain(story))
	return b.String()
}
