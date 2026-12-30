package serve

import (
	"time"

	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// replyRead reports whether run, which has ended, had read the reply written
// at at on thread, which its agent owns (ADR-0412). A run has read what was
// written by the second it started, which its prompt or its first inbox gave
// it, and nothing written after it ended. Of a reply in between, the agent's
// last look at its inbox decides, when it is this run's, made by the run's
// end: the run has read the reply when that look passed it. With no such
// look, or an end that cannot be read, which tells no look for the run's, the
// reply is unread, so that it starts its owner once: the run it starts begins
// after it. Times are to the second.
func replyRead(repo *workitem.Repo, run *AgentRun, thread string, at time.Time) bool {
	at = at.Truncate(time.Second)
	if started, err := time.Parse(time.RFC3339, run.Started); err == nil && !at.After(started) {
		return true
	}
	ended, err := time.Parse(time.RFC3339, run.Ended)
	if err != nil || at.After(ended) {
		return false
	}
	look, ok := inbox.LastLook(repo, run.Agent)
	return ok && !look.At.After(ended) && look.PassedReply(thread, at)
}
