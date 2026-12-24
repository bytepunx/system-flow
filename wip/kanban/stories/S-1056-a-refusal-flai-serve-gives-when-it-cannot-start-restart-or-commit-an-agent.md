---
id: S-1056
type: story
nature: improvement
title: A refusal flai serve gives when it cannot start, restart, or commit an agent carries its steps as actions, in place of commands to type
status: ready
parent: E-0043
owner: alex
created: 2026-12-23T20:58:46Z
updated: 2026-12-24T22:34:01Z
transitions:
  - to: ready
    at: 2026-12-24T22:34:01Z
    by: alex
tags: [cli]
topics: [dashboard, agents]
touches: [flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents.go, flai/internal/serve/agents_test.go, flai/internal/serve/mcpwait_test.go, flai/internal/serve/gateway_test.go, flai/internal/serve/usage.go, flai/internal/serve/usage_test.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_launch_test.go, flai/internal/serve/start.go, flai/internal/serve/start_test.go, flai/internal/serve/restart.go, flai/internal/serve/restart_test.go, flai/internal/serve/commit.go, flai/internal/serve/commit_test.go, flai/cmd/serve_agent_run.go, flai/cmd/serve_actions_test.go, flai/internal/hostapi/writes_describe.go, flai/internal/hostapi/writes_describe_test.go, design/system/flai-cli.md, docs/operators/index.md, docs/users/flai.md]
after: [S-1031, S-1035]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 1169
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 162
          output: 41215
          cache_read: 7891296
          cache_write: 238918
          cost: 4.3145
    - kind: orchestrator
      seconds: 177
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 72
          output: 494
          cache_read: 2347255
          cache_write: 311394
          cost: 1.007
forecast:
  duration: 1h15m
  delivery: 2026-12-25T17:22:00Z
  basis: "Its own forecast of 1h15m; 28th in the pull order with an in-progress limit of 4, behind S-1014, S-1039, S-1040, S-1041, S-0241, S-1036, S-1042, S-1043, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1044, S-1045, S-1046, S-1047, S-1048, S-1049, S-1050, S-1051, S-1052, S-1053, S-1054 and S-1055."
  by: flai
  at: 2026-12-24T21:54:41Z
finalized:
  by: alex
  at: 2026-12-24T16:28:28Z
---
# S-1056 A refusal flai serve gives when it cannot start, restart, or commit an agent carries its steps as actions, in place of commands to type

## Goal

When flai serve cannot start, restart, or commit a story's agent, its refusal carries the steps that would let it, as actions in the shape ADR-0402 decides, through methods the host API already has. Today it tells the operator to run `flai mcp start`, `flai serve agent harness --key-env`, `--guard none`, `--deny-protected`, `--spend-key-env`, `flai serve agent restart`, `flai serve enable agent`, or `flai serve agent stop`. The host API's `agent.start`, `agent.restart`, and `agent.commit` return those actions in their refusal's data, and the dashboard's pages that show the refusal draw them as buttons through S-1036.

This is TH-1582 group 5a: inventory rows B41, B43, B44, B45 (its deny-protected part), B46, B48–B51, and B75 in `design/system/flaiover-dashboard.md` § Actions a message carries. No other E-0043 story's area covers them.

## Acceptance criteria

- [ ] The MCP wait's refusal (`mcpWait.Error` in `flai/internal/serve/agents_start.go`, row B41) carries `host.process` for process `mcp` and action `start`, then `agent.start` for the story.
- [ ] The harness refusals carry `settings.harness` with the field each names: `providerKeys` in `agents_start.go` (B43) with `key_env`, `startAllowed` in `flai/internal/serve/agents.go` (B44, B45) with `guard` or `deny_protected`, and `spendOf` in `flai/internal/serve/usage.go` (B75) with `spend_key_env`. Setting a key's variable where serve runs, and turning on `auto-approve`, stay in a shell: those parts carry the operators guide's reason in place of an action (ADR-0018, ADR-0369, ADR-0086).
- [ ] The start, restart, and commit refusals carry their actions: `tried` in `flai/internal/serve/agents_launch.go` (B46) carries `agent.restart`; `Start` in `start.go` (B48), `Restart` in `restart.go` (B49), and `Commit` in `commit.go` (B51) carry `settings.action` for `agent`; and `Restart`'s waiting-agent refusal (B50) carries `agent.stop`.
- [ ] `flai serve agent start`, `restart`, and `commit` (`flai/cmd/serve_agent_run.go`) emit the refusal's actions where the host API reads a command's actions, as S-1035 decides it, and `agent.start`, `agent.restart`, and `agent.commit` (`agentNow` in `flai/internal/hostapi/writes_describe.go`) return them as a refusal with its actions. A shell user still reads the words.
- [ ] The operator's words in each refusal say what stopped the agent and give no command to type.
- [ ] Tests find each action with the right method and parameters, in serve's tests, the command's, and the host API's. `design/system/flai-cli.md` describes the actions of an agent's refusal, and the operators guide's shell list drops the rows this story removes, keeping those of the key and `auto-approve`.

## Tasks
- T-4484 Action constructors for host.process, settings.harness, agent.restart, and agent.stop, checked against the host API
- T-4485 The MCP wait's and the harness refusals carry Start MCP, then Start the agent, or the harness setting that lets the agent start
- T-4486 The start, restart, and commit refusals carry Turn on agent, Restart the agent, or Stop the agent
- T-4487 flai serve agent's start, restart, and commit emit the refusal's actions, and the host API's agent methods return them
- T-4488 The flai design and guides describe an agent refusal's actions, and the operators guide drops the rows this story removes

## Notes

Drafted by planner-E-0043 on 2026-12-23 for TH-1582 group 5a, which the operator confirmed: a new story rather than a wider S-1034, which groups 2c and 4b already widen.

### Planning

Revisited again by planner-S-1056 on 2026-12-24, after the operator finalized the story. The five tasks stand, with their touches and `after`. What changed since the 2026-12-23 revisit:

- S-1031 is done: `flai/internal/actions/action.go` is on main. S-1033 added `TurnOn`, which builds `settings.action`, so T-4485 and T-4486 reuse it for B48, B49, and B51.
- No constructor for `agent.start` is on main yet. T-4484's Work reuses one "where S-1031, S-1033, or S-1034 has landed" it. T-4484's Work now writes it when it is still missing, as TH-1625 agreed with the orchestrator.
- S-1035, in progress, makes every host API write that runs a flai command return the command's actions in its refusal's data. T-4487's host API half may then be a test of `agentNow` alone.
- The three strings TH-1612 proposes (`start.go`'s restart line, `heldOrphan`, `restartEnded`) still await the operator there. Nothing is written for them until it is answered.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/serve/agents_start.go`, `agents.go`, `usage.go`, `agents_launch.go`, `start.go`, `restart.go`, `commit.go` | Declared; design: the inventory's rows B41–B51 and B75 name each file and function. Checked on main on 2026-12-24: the strings are at `agents_start.go` 130 and 1032, `agents.go` 173 and 177, `usage.go` 436, `agents_launch.go` 941, `start.go` 28, `restart.go` 123, 154, and 156, and `commit.go` 27. |
| `flai/internal/serve/agents_test.go`, `mcpwait_test.go`, `usage_test.go`, `start_test.go`, `restart_test.go`, `commit_test.go` | Declared; layout: each changed file's own test. `mcpwait_test.go` asserts the MCP wait's exact words. |
| `flai/internal/serve/gateway_test.go` | Declared; layout: it calls `providerKeys` directly, so B43's refusal is tested there. |
| `flai/internal/serve/agents_launch_test.go` (new) | Declared; layout: `agents_launch.go` still has no test file, and T-4486 tests `tried` there so as to stay off `agents_test.go`, which T-4485 changes in the same layer. |
| `flai/internal/actions/action.go`, `action_test.go` | Declared; layout: the constructors for `host.process`, `settings.harness`, `agent.restart`, and `agent.stop`. On main since S-1031. |
| `flai/cmd/serve_agent_run.go`, `flai/cmd/serve_actions_test.go` | Declared; layout: `agentNow` there calls `serve.Start`, `serve.Restart`, and `serve.Commit` in-process. `serve_actions_test.go` quotes the agent-off refusal. |
| `flai/internal/hostapi/writes_describe.go`, `writes_describe_test.go` | Declared; layout: the host API's `agentNow` builds `flai serve agent <verb>` and maps its exit and output. The test file is not on main yet; S-1035 adds it. |
| `design/system/flai-cli.md`, `docs/operators/index.md`, `docs/users/flai.md` | Declared; criterion 6. `flai-cli.md` and `docs/users/flai.md` quote the MCP wait's, guard's, and protected-write refusals. |

Not taken:

- `docs/users/flai-reference.md` (co-change 20%): it is generated from the commands' help, which this story need not change.
- `docs/operators/settings.md` (16%): its row for `deny_protected` names the flag as the setting, not as a refusal's step.
- `flai/cmd/serve_actions.go` (7%): these refusals do not pass through it.
- `flai/cmd/serve_agent.go` and the help text in `serve_agent_run.go`: they are a shell user's own output and help, not a refusal the host API returns.
- `flai/internal/serve/assistant.go` line 145: the assistant's MCP refusal is not an agent's start, restart, or commit.
- `flai/internal/serve/agents_restart.go`: only if TH-1612's proposal 3 is confirmed.
- No file in `flaiover/`: the dashboard draws these actions through S-1036's `Refusal.svelte`.

No folder touch.

Tasks in four layers: T-4484; then T-4485 and T-4486, which share no touch; then T-4487; then T-4488.

`after`:

- S-1031: this story reads its action type in `flai/internal/actions`. It is done, so it holds nothing.
- S-1035: this story reads how a flai command emits its actions and how the host API returns them in a refusal's data, which S-1035 writes for `flai accept` and every write that runs a command.

Figures:

- Forecast 1h15m, kept against `flai forecast`'s 1h (size 30: six criteria, 24 touches). Ten refusals in seven serve files, plus carrying them through the command and the host API's agent methods. S-1033 took 1h15m for six writers. Delivery 2026-12-25T15:03Z: flai's 14:48Z, 32nd in the pull order, moved by the 15 minutes added. If TH-1612's proposal 3 adds a task, the forecast rises by about 15 minutes.
- Cost of delay: none yet. `flai cod` refuses, since neither this story nor E-0043 has inputs. The input is asked for on TH-1580, on the epic, where the orchestrator's recommendation of `time_lost_per_cycle: 3h` awaits the operator. The value is written once the epic has it.
