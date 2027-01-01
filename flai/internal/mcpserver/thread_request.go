package mcpserver

import (
	"fmt"

	"github.com/bytepunx/system-flow/flai/internal/agreement"
	"github.com/bytepunx/system-flow/flai/internal/decide"
	"github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/threads"
)

// RefuseRequest says why the session e may not ask the delegate for the
// acceptance of a story, and what to do instead, or nil when it is the
// orchestrator's (ADR-0433 §7). Its role says so, as it does for everything
// else the orchestrator alone may do, and no author's name does.
func RefuseRequest(e SessionEnv) error {
	if e.Role == guard.RoleOrchestrate {
		return nil
	}
	const only = "only the orchestrator, in its own session, asks the delegate for the acceptance of a story that changes a protected path (ADR-0433)"
	switch {
	case e.Role == guard.RoleDecide:
		return fmt.Errorf("%s: the delegate decides such a request and opens none", only)
	case servedSession(e.Role, e.Story, e.StartedBy):
		return fmt.Errorf("%s: move the story to review and say in its narrative what it changes, or ask the operator on a thread that is no such request", only)
	}
	return fmt.Errorf("%s: you accept such a story yourself, with flai accept or on the board", only)
}

// requestAcceptance opens the orchestrator's request for an acceptance.
func (s *server) requestAcceptance(opt threads.NewOptions) (*threads.Thread, error) {
	if err := RefuseRequest(s.sessionEnv()); err != nil {
		return nil, err
	}
	opt.AskAcceptance = true
	return decide.RequestAcceptance(s.gitRunner(), s.repo, s.delegateOn, opt)
}

// acceptanceAsk is the request for an acceptance th makes and what became of
// it, nil when it makes none.
func (s *server) acceptanceAsk(th *threads.Thread) *agreement.AcceptanceAsk {
	return agreement.AskOn(s.gitRunner(), s.repo, th, s.delegateOn)
}

// delegateOn reads whether the delegate's host action is on for the project.
// A server with nothing to read it with takes it for off, as Options says.
func (s *server) delegateOn() (bool, error) {
	if s.hostAction == nil {
		return false, nil
	}
	return s.hostAction(hostapi.ActionDelegate, projectRoot(s.repo))
}

// sessionEnv is the session this server answers, as its options gave it.
func (s *server) sessionEnv() SessionEnv {
	return SessionEnv{Role: s.role, Story: s.story, StartedBy: s.startedBy}
}
