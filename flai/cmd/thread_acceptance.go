package cmd

import (
	"fmt"

	"github.com/bytepunx/system-flow/flai/internal/agreement"
	"github.com/bytepunx/system-flow/flai/internal/decide"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/mcpserver"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// openThread opens the thread opt describes, as the orchestrator's request for
// an acceptance when askAcceptance is set (ADR-0433 §7). The request is
// refused in a role's container, where no host action can be read, and the MCP
// tool, which runs on the host, opens it instead (ADR-0278).
func (a *app) openThread(repo *workitem.Repo, opt threads.NewOptions, askAcceptance bool) (*threads.Thread, error) {
	if !askAcceptance {
		return threads.New(repo, opt)
	}
	if err := mcpserver.RefuseRequest(mcpserver.SessionFromEnv()); err != nil {
		return nil, err
	}
	if cfg, ok := a.orchestratorInRoleContainer(repo); ok {
		return nil, fmt.Errorf("rule: the host's actions cannot be read in a role's container (its configuration is %s), so whether the delegate may be asked cannot be told there: open the thread with the MCP tool thread_open and ask_acceptance true, which runs on the host (ADR-0278)", cfg)
	}
	return decide.RequestAcceptance(a.runner, repo, a.delegateOn(repo), opt)
}

// delegateOn reads whether the delegate's host action is on for repo's
// project. In the container of a role or a story it says that it cannot,
// rather than take every action for off.
func (a *app) delegateOn(repo *workitem.Repo) func() (bool, error) {
	return func() (bool, error) {
		if cfg, ok := a.configInAgentCache(repo, ""); ok {
			return false, fmt.Errorf("the host's actions cannot be read in an agent's container (its configuration is %s): the MCP tool thread_get reads them on the host (ADR-0278)", cfg)
		}
		return a.hostActionOn(hostapi.ActionDelegate, mainRootOf(repo))
	}
}

// threadView is the thread as --json prints it: threads.View, and under
// acceptance_ask the request for an acceptance it makes, with what became of
// it.
func (a *app) threadView(repo *workitem.Repo, th *threads.Thread) map[string]any {
	v := threadJSON(repo, th)
	if ask := agreement.AskOn(a.runner, repo, th, a.delegateOn(repo)); ask != nil {
		v["acceptance_ask"] = ask
	}
	return v
}

// printAcceptanceAsk prints the request for an acceptance th makes and what
// became of it, and nothing for a thread that makes none.
func (a *app) printAcceptanceAsk(repo *workitem.Repo, th *threads.Thread) {
	ask := agreement.AskOn(a.runner, repo, th, a.delegateOn(repo))
	if ask == nil {
		return
	}
	said := ask.Why
	switch {
	case ask.Error != "":
		said = "what became of it could not be read: " + ask.Error
	case ask.Stands():
		said = fmt.Sprintf("%s agreed at %s, and that stands for:", ask.By, ask.At)
	}
	fmt.Fprintf(a.out, "  asks the delegate to agree to the acceptance of %s\n    %s\n", ask.Story, said)
	if !ask.Stands() {
		return
	}
	for _, f := range ask.Files {
		// A path may hold any byte, and a quoted one cannot break the line.
		name := f.Path
		if q := fmt.Sprintf("%q", name); q != `"`+name+`"` {
			name = q
		}
		gone := ""
		if f.Deleted {
			gone = " (deleted)"
		}
		fmt.Fprintf(a.out, "      %s%s\n", name, gone)
	}
	fmt.Fprintf(a.out, "    as they are at commit %s\n", ask.Commit)
}
