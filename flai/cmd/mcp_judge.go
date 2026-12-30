package cmd

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/mcpserver"
	"github.com/bytepunx/system-flow/flai/internal/serve"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// mcpJudge decides on the tool calls of the caller of the server over HTTP
// that a run's credential names agent, in the project whose main checkout is
// root, as flai guard decides on them in the run's own session (ADR-0413): by
// the role, the item, the story, and what the operator allowed the assistant
// for its message, from the run flai serve records, and by the role file, its
// permissions, and the workflow of the main checkout. All of it is read at
// each call, since the server is kept for the name and outlives a change of
// any. It is an error, which leaves the caller the reads alone, when no one
// run of that name runs, or its role's project cannot be read. A refusal is
// logged with the agent, its role, and the tool, never the arguments, and the
// orchestrator's in its activity document, as flai guard's is. A tool refused
// since the call cannot be judged is logged with why, in the log alone.
func (a *app) mcpJudge(root, agent string) mcpserver.Judge {
	return func(tool string, raw json.RawMessage) (string, error) {
		log := a.logger().With("component", "mcp", "agent", agent, "tool", tool)
		unjudged := func(err error) (string, error) {
			if !slices.Contains(guard.MCPReads, tool) {
				log.Warn("tool call refused", "err", err.Error())
			}
			return "", err
		}
		runs := slices.DeleteFunc(a.serveDir().AgentStates()[root].RunsOf(agent), func(r *serve.AgentRun) bool { return !runsNow(r) })
		if len(runs) != 1 {
			return unjudged(fmt.Errorf("flai serve records %d running runs of %s that hold a credential, and the call is judged as the one that calls", len(runs), agent))
		}
		run := runs[0]
		log = log.With("role", run.GuardRole())
		args, err := guard.ReadArgs(raw)
		if err != nil {
			return unjudged(fmt.Errorf("its arguments cannot be read: %w", err))
		}
		g := guard.Guard{Role: run.GuardRole(), Story: run.Story, Served: true, Agent: run.Agent, Session: run.Session, Item: run.Item}
		var repo *workitem.Repo
		if guard.HeldByFile(g.Role) {
			if repo, err = workitem.Open(root); err != nil {
				return unjudged(fmt.Errorf("the project cannot be read for the role %s: %w", g.Role, err))
			}
			switch g.Role {
			case guard.RoleOrchestrate:
				g.Permissions = repo.Manifest.Orchestration.Permissions
			case guard.RoleAssist:
				g.Allowed = run.Allowed
			case guard.RoleMerge:
				if run.Merge != "" {
					g.Merge = &guard.MergeScope{Story: run.Merge}
				}
			}
			holdToRole(&g, repo)
		}
		v := guard.Decide(g, guard.Call{Session: run.Session, Role: g.Role, Story: g.Story, Kind: guard.FlaiTool, Name: tool, Tool: tool, Args: args})
		if v.Outcome == guard.Allow {
			return "", nil
		}
		if g.RoleProblem != "" {
			log = log.With("err", g.RoleProblem)
		}
		log.Warn("tool call refused")
		if g.Role == guard.RoleOrchestrate && v.Call != "" {
			if _, err := repo.AppendRefusal(workitem.ActivityOrchestrator, workitem.ActivityRefusal{At: a.now(), Call: v.Call, Needs: v.Needs}); err != nil {
				log.Warn("refusal not logged in the orchestrator's activity document", "err", err.Error())
			}
		}
		return v.Reason, nil
	}
}
