package agreement

import (
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Unknown is a request of which it cannot be told what became: Error says why.
const Unknown State = "unknown"

// AcceptanceAsk is the request for an acceptance a thread makes and what
// became of it, as flai shows the thread.
type AcceptanceAsk struct {
	Standing
	// Error is why what became of it cannot be told. State is then Unknown,
	// and nothing counts as agreed to.
	Error string `json:"error,omitempty"`
}

// AskOn is what became of the request th makes, as Request has it, or nil when
// th asks for no acceptance. What cannot be read is its Error, so that the
// thread itself can still be shown. hostAction reads whether the delegate's
// host action is on.
func AskOn(r execx.Runner, repo *workitem.Repo, th *threads.Thread, hostAction func() (bool, error)) *AcceptanceAsk {
	if !th.AsksAcceptance {
		return nil
	}
	on, err := hostAction()
	if err == nil {
		var s *Standing
		if s, err = Request(r, repo, th, on); err == nil {
			return &AcceptanceAsk{Standing: *s}
		}
	}
	return &AcceptanceAsk{
		Standing: Standing{State: Unknown, Story: workitem.CanonicalID(threads.StoryOf(repo, th)), Thread: th.ID},
		Error:    err.Error(),
	}
}
