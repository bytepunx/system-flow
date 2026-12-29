---
id: S-1056
type: story
nature: improvement
title: A refusal flai serve gives when it cannot start, restart, or commit an agent carries its steps as actions, in place of commands to type
status: done
parent: E-0043
owner: alex
created: 2026-12-23T20:58:46Z
updated: 2026-12-29T06:19:34Z
transitions:
  - to: ready
    at: 2026-12-24T22:34:01Z
    by: alex
  - to: in-progress
    at: 2026-12-25T06:59:39Z
    by: agent-S-1056
  - to: review
    at: 2026-12-28T18:57:46Z
    by: agent-S-1056
  - to: in-progress
    at: 2026-12-28T23:32:45Z
    by: alex
  - to: review
    at: 2026-12-29T02:04:31Z
    by: agent-S-1056
  - to: validate
    at: 2026-12-29T05:57:56Z
    by: flai
  - to: done
    at: 2026-12-29T06:19:34Z
    by: orchestrator
blocked:
  - from: 2026-12-25T08:31:14Z
    until: 2026-12-25T22:46:34Z
    reason: awaiting the operator on TH-1612
  - from: 2026-12-25T22:47:57Z
    until: 2026-12-25T23:02:48Z
    reason: awaiting the operator on TH-1648
  - from: 2026-12-26T00:16:20Z
    until: 2026-12-28T18:57:17Z
    reason: awaiting the operator on TH-1648
tags: [cli]
topics: [dashboard, agents]
touches: [flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents.go, flai/internal/serve/agents_test.go, flai/internal/serve/mcpwait_test.go, flai/internal/serve/usage.go, flai/internal/serve/usage_test.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_launch_test.go, flai/internal/serve/start.go, flai/internal/serve/start_test.go, flai/internal/serve/restart.go, flai/internal/serve/restart_test.go, flai/internal/serve/commit.go, flai/internal/serve/commit_test.go, flai/cmd/serve_agent_run.go, flai/cmd/serve_actions_test.go, flai/internal/hostapi/writes_describe_test.go, design/system/flai-cli.md, docs/operators/index.md, docs/users/flai.md, flai/internal/actions/refusal.go, flai/internal/actions/refusal_agent.go, flai/internal/actions/refusal_test.go, flai/internal/hostapi/contract_test.go, flai/internal/serve/container_test.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, design/system/flaiover-dashboard.md, design/issues/I-0556-a-thread-asking-the-operator-to-waive-a-criterion-can-be-resolved-with-no.md, design/issues/summary.md, design/issues/I-0562-a-refusal-written-in-go-carries-only-actions-so-a-step-kept-in-a-shell-cannot.md, design/issues/I-0563-the-launcher-s-waiting-text-is-one-string-so-the-step-it-names-for-a-story-such.md, design/issues/I-0564-storyagentcanrun-s-reasons-tell-the-operator-to-run-flai-serve-enable-agent-and.md, design/issues/I-0565-item-get-and-flai-criteria-list-do-not-show-a-story-s-waivers-so-its-agent.md, design/issues/I-0566-flai-check-finds-item-unknown-field-outside-the-story-at-close-out.md, flai/internal/serve/mcpwait_next_test.go]
after: [S-1031, S-1035]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 20308
  priced_by: harness
  turns:
    - day: 2026-12-25
      ceremony: 5
      hand_edits: 2
      work: 214
    - day: 2026-12-26
      work: 20
    - day: 2026-12-28
      ceremony: 2
      work: 79
    - day: 2026-12-29
      ceremony: 4
      test_runs: 1
      work: 43
  subagents:
    - type: general-purpose
      runs: 3
      calls: 108
      cost: 3.1711
      last: 2026-12-25T07:29:21Z
  models:
    - model: claude-opus-5-5
      input: 7119
      output: 202375
      cache_read: 88631172
      cache_write: 2324851
      cost: 38.6041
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
      seconds: 1153
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 72
          output: 494
          cache_read: 2347255
          cache_write: 311394
          cost: 1.007
        - model: claude-opus-5-6
          input: 102
          output: 534
          cache_read: 5127508
          cache_write: 601305
          cost: 6.0914
        - model: claude-sonnet-5-6
          input: 60
          output: 321
          cache_read: 3148588
          cache_write: 323111
          cost: 1.7929
forecast:
  duration: 1h15m
  delivery: 2026-12-25T08:29:00Z
  basis: "Its own forecast of 1h15m; 3rd in the pull order with an in-progress limit of 4, behind S-1014, S-1042, S-0241 and S-1047."
  by: flai
  at: 2026-12-25T06:48:04Z
finalized:
  by: alex
  at: 2026-12-24T16:28:28Z
waivers:
  - criterion: "The harness refusals carry `settings.harness` with the field each names: `providerKeys` in `agents_start.go` (B43) with `key_env`, `startAllowed` in `flai/internal/serve/agents.go` (B44, B45) with `guard` or `deny_protected`, and `spendOf` in `flai/internal/serve/usage.go` (B75) with `spend_key_env`. Setting a key's variable where serve runs, and turning on `auto-approve`, stay in a shell: those parts carry the operators guide's reason in place of an action (ADR-0018, ADR-0369, ADR-0086)."
    reason: impractical / unrealistic for now
    by: alex
    at: 2026-12-28T18:57:04Z
  - criterion: "The start, restart, and commit refusals carry their actions: `tried` in `flai/internal/serve/agents_launch.go` (B46) carries `agent.restart`; `Start` in `start.go` (B48), `Restart` in `restart.go` (B49), and `Commit` in `commit.go` (B51) carry `settings.action` for `agent`; and `Restart`'s waiting-agent refusal (B50) carries `agent.stop`."
    reason: impractical / unrealistic for now
    by: alex
    at: 2026-12-28T18:57:08Z
---
# S-1056 A refusal flai serve gives when it cannot start, restart, or commit an agent carries its steps as actions, in place of commands to type

## Goal

When flai serve cannot start, restart, or commit a story's agent, its refusal carries the steps that would let it, as actions in the shape ADR-0402 decides, through methods the host API already has. Today it tells the operator to run `flai mcp start`, `flai serve agent harness --key-env`, `--guard none`, `--deny-protected`, `--spend-key-env`, `flai serve agent restart`, `flai serve enable agent`, or `flai serve agent stop`. The host API's `agent.start`, `agent.restart`, and `agent.commit` return those actions in their refusal's data, and the dashboard's pages that show the refusal draw them as buttons through S-1036.

This is TH-1582 group 5a: inventory rows B41, B43, B44, B45 (its deny-protected part), B46, B48–B51, and B75 in `design/system/flaiover-dashboard.md` § Actions a message carries. No other E-0043 story's area covers them.

## Acceptance criteria

- [x] The MCP wait's refusal (`mcpWait.Error` in `flai/internal/serve/agents_start.go`, row B41) carries `host.process` for process `mcp` and action `start`, then `agent.start` for the story.
- [x] The harness refusals carry `settings.harness` with the field each names: `providerKeys` in `agents_start.go` (B43) with `key_env`, `startAllowed` in `flai/internal/serve/agents.go` (B44, B45) with `guard` or `deny_protected`, and `spendOf` in `flai/internal/serve/usage.go` (B75) with `spend_key_env`. Setting a key's variable where serve runs, and turning on `auto-approve`, stay in a shell: those parts carry the operators guide's reason in place of an action (ADR-0018, ADR-0369, ADR-0086).
- [x] The start, restart, and commit refusals carry their actions: `tried` in `flai/internal/serve/agents_launch.go` (B46) carries `agent.restart`; `Start` in `start.go` (B48), `Restart` in `restart.go` (B49), and `Commit` in `commit.go` (B51) carry `settings.action` for `agent`; and `Restart`'s waiting-agent refusal (B50) carries `agent.stop`.
- [x] `flai serve agent start`, `restart`, and `commit` (`flai/cmd/serve_agent_run.go`) emit the refusal's actions where the host API reads a command's actions, as S-1035 decides it, and `agent.start`, `agent.restart`, and `agent.commit` (`agentNow` in `flai/internal/hostapi/writes_describe.go`) return them as a refusal with its actions. A shell user still reads the words.
- [x] The operator's words in each refusal say what stopped the agent and give no command to type.
- [x] Tests find each action with the right method and parameters, in serve's tests, the command's, and the host API's. `design/system/flai-cli.md` describes the actions of an agent's refusal, and the operators guide's shell list drops the rows this story removes, keeping those of the key and `auto-approve`.

## Tasks
- T-4484 Action constructors for host.process, settings.harness, agent.restart, and agent.stop, checked against the host API
- T-4485 The MCP wait's and the harness refusals carry Start MCP, then Start the agent, or the harness setting that lets the agent start
- T-4486 The start, restart, and commit refusals carry Turn on agent, Restart the agent, or Stop the agent
- T-4487 flai serve agent's start, restart, and commit emit the refusal's actions, and the host API's agent methods return them
- T-4488 The flai design and guides describe an agent refusal's actions, and the operators guide drops the rows this story removes
- T-4549 The thread flai writes when a story's agent reaches its restart limit carries Restart the agent and Allow one more restart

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

### Criteria 2 and 3, met but for three parts

Left unticked by agent-S-1056 on 2026-12-25. The close-out passed at 6287e7a. Three parts are not met as the criteria word them:

- Criterion 2, B43 and B75: `providerKeys` and `spendOf` carry no `settings.harness` action with `key_env` or `spend_key_env`. No button can know which variable holds the key: an action runs with fixed parameters, and the only one flai knows is the variable already named. A Go refusal cannot carry the guide's `reason` and `guide` either. The words name the field on the harness's page under Harnesses, with no command.
- Criterion 3, B46: `tried` carries no `agent.restart`. It is the launcher's waiting text in `AgentState.Waiting`, not a refusal, and no button can be drawn from it. Its words name Retry on the story's page, which runs `agent.restart`.

TH-1646 asked for the waiver and was resolved without one, so a new operator_only thread asks to waive these parts.
- 2026-12-28T23:32:45Z: moved to in-progress: We should write remediation stories for the defects found
- 2026-12-29T05:57:56Z: moved to validate: approved by orchestrator at 2026-12-29T02:25:32Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 781b100f05da1045494e236cf63d86b90213b231
- Lane: S-1056-20261229T055757Z
- Enqueued verified: e62498f340626f301a625a74aeecf7ea10acaa18
- At: 2026-12-29T06:19:34Z

Verdict: approvable at e62498f340626f301a625a74aeecf7ea10acaa18. Criteria 1, 4, and 5 are met. Criteria 2 and 3 are met but for the parts the operator waived on 2026-12-28 (B43, B75, B46, and the guide's reason for auto-approve in B45), which S-1071 and S-1072 take up. Criterion 6 is met with thin tests: each action is tested where it is made, and not every one again in the command's and the host API's tests.
- 1: flai/internal/serve/agents_start.go, flai/internal/serve/restart.go, flai/internal/serve/mcpwait_test.go, flai/internal/serve/mcpwait_next_test.go
- 2: flai/internal/serve/agents.go, flai/internal/serve/agents_start.go, flai/internal/serve/usage.go, flai/internal/actions/refusal_agent.go, flai/internal/serve/agents_test.go, flai/internal/serve/usage_test.go
- 3: flai/internal/serve/start.go, flai/internal/serve/restart.go, flai/internal/serve/commit.go, flai/internal/serve/agents_launch.go, flai/internal/serve/start_test.go, flai/internal/serve/restart_test.go, flai/internal/serve/commit_test.go, flai/internal/serve/agents_launch_test.go
- 4: flai/cmd/serve_agent_run.go, flai/cmd/serve_actions_test.go, flai/internal/hostapi/writes_describe_test.go
- 5: flai/internal/serve/agents_start.go, flai/internal/serve/agents.go, flai/internal/serve/usage.go, flai/internal/serve/agents_launch.go, flai/internal/serve/start.go, flai/internal/serve/restart.go, flai/internal/serve/commit.go
- 6: design/system/flai-cli.md, design/system/flaiover-dashboard.md, docs/operators/index.md, docs/users/flai.md, flai/internal/actions/refusal_test.go, flai/internal/serve/mcpwait_test.go, flai/cmd/serve_actions_test.go, flai/internal/hostapi/writes_describe_test.go
