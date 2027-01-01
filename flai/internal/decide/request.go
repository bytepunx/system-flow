package decide

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/agreement"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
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
	off, err := agreement.TurnedOff(repo, on)
	if err != nil {
		return nil, err
	}
	m, err := manifest.Load(filepath.Join(repo.MainRoot, manifest.File))
	if err != nil {
		return nil, fmt.Errorf("cannot tell whether the orchestrator accepts stories, so the delegate is not asked: %w", err)
	}
	if !m.Orchestration.Permissions.Allows(manifest.PermitAcceptReviews) {
		off = append(off, "orchestration.permissions."+manifest.PermitAcceptReviews+" in "+manifest.File)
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
