package cmd

import (
	"os"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/buildinfo"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/mcpserver"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

func newMCPCmd(a *app) *cobra.Command {
	var agentFlag string
	c := &cobra.Command{
		Use:   "mcp",
		Short: "Serve this repository to agents over the Model Context Protocol: on stdio, or over HTTP with flai mcp start",
		Long: `An MCP server for agent sessions (ADR-0020): the inbox of threads awaiting
the agent, replies, work item and document reads, transitions with the
workflow rules, who is touching a path, and wait_for_events, which blocks
until the designer or another agent changes a thread, an item, or a
narrative. Every write goes through the same code as the CLI. The agent is
FLAI_AGENT. Register it in .mcp.json:

  { "mcpServers": { "flai": { "command": "flai", "args": ["mcp"] } } }

Standard output is the protocol channel; log events go to standard error.

Started in a folder that is not a project, ~/git say, it serves every
system-flow project in the folder and below it (S-0101): inbox,
wait_for_work, and wait_for_events cover them all, and the other tools take
the project's key.

An agent that cannot start a process here reaches the same server over
Streamable HTTP (ADR-0030): flai mcp start runs it in the background for
this project, flai mcp status says where it listens and what an agent's
configuration looks like, and flai mcp token prints its bearer token. A run
flai serve starts for a harness that reaches the server over HTTP, such as
one in a container, is handed its URL and a credential of its own by
environment, as FLAI_MCP_URL and FLAI_MCP_TOKEN, never in its arguments
(S-0506): the server names it by its run, and the project's token, which a
session started by hand presents, gets no orchestrator role and no
auto-approve (ADR-0348).`,
		Example: `  flai mcp              # stdio, as .mcp.json starts it
  flai mcp start        # over HTTP, in the background, on this machine only
  flai mcp status
  flai mcp token
  flai mcp stop
  flai mcp http         # over HTTP in the foreground; Ctrl-C stops it`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := a.mcpProject()
			if err != nil {
				return err
			}
			agent := mcpAgent(agentFlag)
			opt := mcpserver.Options{Repo: repo, Agent: agent, Version: buildinfo.Version, Now: a.now, Runner: a.runner, Logger: a.logger(), Agents: a.mcpAgents, Plans: a.mcpPlan, Analyses: a.mcpAnalyze, Curations: a.mcpCurate, Roles: a.mcpRoleRun, Activities: a.mcpActivity, AutoApprove: a.mcpAutoApprove, Publish: a.mcpPublisher(), Accept: a.mcpAccepter(), RelativePaths: a.relativeWorktrees, Installed: a.mcpInstalled(), Budgets: a.mcpBudgets(), HostAction: a.hostActionOn, MergerCan: a.mergerCanAt, Serves: a.serves, HostConfig: a.hostConfig}.WithSession(mcpserver.SessionFromEnv())
			if repo == nil {
				// Not in a project (S-0101): every project in this folder and below it.
				if opt.Folder, err = a.workingDir(); err != nil {
					return err
				}
				a.logger().Info("mcp server started", "component", "mcp", "agent", agent, "folder", opt.Folder)
			} else {
				a.logger().Info("mcp server started", "component", "mcp", "agent", agent, "root", repo.Root)
			}
			return mcpserver.New(opt).Run(cmd.Context(), &mcp.StdioTransport{})
		},
	}
	c.Flags().StringVar(&agentFlag, "agent", "", "the agent this server serves, over FLAI_AGENT; flai serve names the agent it started this way")
	c.AddCommand(newMCPHTTPCmds(a)...)
	return c
}

// mcpAgent is who the server serves: --agent when given, else FLAI_AGENT.
// flai serve passes the name as an argument because a harness's own settings
// can replace the environment of the servers it starts, which made every
// agent it started one name (S-0114, I-0037).
func mcpAgent(flag string) string {
	if flag != "" {
		return flag
	}
	agent, _ := agentIdentity()
	return agent
}

// mcpInstalled is the path of the flai binary this server runs from, which
// the MCP tool task_done closes a task with once a host upgrade has replaced
// it and this process is outdated (ADR-0160); empty, with a warning, when
// the system cannot say.
func (a *app) mcpInstalled() string {
	exe, err := os.Executable()
	if err != nil {
		a.logger().Warn("the installed flai's path is unknown, so an outdated server's task_done only refuses", "component", "mcp", "error", err)
		return ""
	}
	return exe
}

// mcpPublisher publishes for the orchestrator's release_publish as the
// dashboard's publish.run does, under the push host action, read from the
// configuration at each call and journalled beside flai serve's (S-0222).
func (a *app) mcpPublisher() *hostapi.Publisher {
	return &hostapi.Publisher{Host: a.host()}
}

// mcpAccepter runs the orchestrator's acceptance for its MCP tool accept as
// the dashboard's accept.run does, with this host's configuration, on the
// host whichever harness the orchestrator runs in, and journalled beside
// flai serve's (ADR-0278).
func (a *app) mcpAccepter() *hostapi.Accepter {
	return &hostapi.Accepter{Host: a.host()}
}

// mcpAutoApprove reports whether the operator enabled auto-approve for the
// project at root (S-0257): permission_prompt then allows a flai serve
// agent's write under .claude/ in its own in-progress story's worktree
// without asking on a thread. It reads the configuration afresh at every
// request, so flai serve enable or disable auto-approve takes effect on the
// next one without restarting the server; a configuration it cannot read
// enables nothing.
func (a *app) mcpAutoApprove(root string) bool {
	cfg, _, err := a.loadConfig()
	if err != nil {
		a.logger().Warn("auto-approve: cannot read the configuration, so permission_prompt asks", "component", "mcp", "error", err)
		return false
	}
	return cfg.ActionEnabled(hostapi.ActionAutoApprove, root)
}

// mcpBudgets reads, for every inbox, the host's budget state from budget.json
// in flai serve's folder beside the configuration that --config, then
// FLAI_CONFIG, then ~/.flai/config.json names, as flai serve finds it
// (S-0534). It never writes it. A missing folder or file is no budget; one
// it cannot read is none either, and is logged at warn the first time only,
// so that an inbox called every turn does not repeat it.
func (a *app) mcpBudgets() mcpserver.BudgetRead {
	dir := a.serveDir()
	var warned sync.Once
	return func() []inbox.Budget {
		all, err := dir.Budgets()
		if err != nil {
			warned.Do(func() {
				a.logger().Warn("budget: cannot read the host's budget state, so the inbox carries none", "component", "mcp", "dir", string(dir), "error", err)
			})
			return nil
		}
		out := make([]inbox.Budget, 0, len(all))
		for _, b := range all {
			out = append(out, inbox.Budget{Provider: b.Provider, Limit: b.Limit, Status: b.Status, Since: b.Since.UTC().Format(workitem.TimeFormat), Until: b.Until.UTC().Format(workitem.TimeFormat), Probing: b.Probe != nil})
		}
		return out
	}
}
