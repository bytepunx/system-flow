package decide

import (
	"fmt"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/agreement"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// RequestAcceptance opens the thread opt describes as the orchestrator's
// request for the acceptance of its story. It opens none, and names what is
// off, while the delegate's host action, which hostAction reads, or its class
// is off, since the thread would then be the operator's, or while accept_reviews
// is, since the orchestrator could not accept the story once it was agreed to.
// The settings are read from the main checkout at each call. That the session
// is the orchestrator's is the caller's to judge.
func RequestAcceptance(r execx.Runner, repo *workitem.Repo, hostAction func() (bool, error), opt threads.NewOptions) (*threads.Thread, error) {
	on, err := hostAction()
	if err != nil {
		return nil, fmt.Errorf("cannot tell whether the host action %s is on, so the delegate is not asked: %w", threads.Delegate, err)
	}
	off, err := agreement.RequestOff(repo, on)
	if err != nil {
		return nil, fmt.Errorf("the delegate is not asked: %w", err)
	}
	if len(off) > 0 {
		are := "is"
		if len(off) > 1 {
			are = "are"
		}
		return nil, fmt.Errorf("the delegate is not asked for the acceptance of %s, since %s %s off: it is the operator's, so ask them on a thread that is no such request", opt.On, strings.Join(off, " and "), are)
	}
	return agreement.Ask(r, repo, opt)
}

// RefuseOff refuses a decision on the thread id while the delegate's host
// action, which hostAction reads, is off, or cannot be read: a run that was
// under way when the operator turned it off decides nothing more (ADR-0433
// §7). A leave decides nothing, so it is not asked of one.
func RefuseOff(hostAction func() (bool, error), id string) error {
	on, err := hostAction()
	if err != nil {
		return fmt.Errorf("cannot tell whether the host action %s is on, so %s is not decided; in a container decide it with the MCP tool thread_decide, which runs on the host: %w", threads.Delegate, id, err)
	}
	if !on {
		return fmt.Errorf("the host action %s is off, so %s is the operator's to decide: write nothing on it, log that with activity_log, and end", threads.Delegate, id)
	}
	return nil
}
