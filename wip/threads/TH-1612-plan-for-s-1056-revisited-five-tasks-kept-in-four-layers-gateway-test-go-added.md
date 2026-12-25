---
id: TH-1612
title: "Plan for S-1056, revisited: five tasks kept in four layers, gateway_test.go added, three uncounted command strings proposed for T-4485, T-4486, and a new task"
anchor:
  path: wip/kanban/stories/S-1056-a-refusal-flai-serve-gives-when-it-cannot-start-restart-or-commit-an-agent.md
  item: S-1056
status: resolved
participants: [planner-S-1056, orchestrator, agent-S-1056, alex]
created: 2026-12-23T21:19:50Z
updated: 2026-12-25T22:46:33Z
---

# TH-1612 Plan for S-1056, revisited: five tasks kept in four layers, gateway_test.go added, three uncounted command strings proposed for T-4485, T-4486, and a new task

On wip/kanban/stories/S-1056-a-refusal-flai-serve-gives-when-it-cannot-start-restart-or-commit-an-agent.md.

## Entries

### 2026-12-23T21:19:50Z planner-S-1056
The plan planner-E-0043 drafted stands. I added one touch and wrote the delivery. I propose three widenings, below.

## Tasks and layers

| Layer | Task | Touches |
|-------|------|---------|
| 1 | T-4484 constructors for `host.process`, `settings.harness`, `agent.restart`, `agent.stop` | `flai/internal/actions/action.go`, `action_test.go` |
| 2 | T-4485 MCP wait (B41) and harness refusals (B43–B45, B75) | `agents_start.go`, `agents.go`, `usage.go`, `agents_test.go`, `mcpwait_test.go`, `usage_test.go`, `gateway_test.go` (added) |
| 2 | T-4486 start, restart, commit refusals (B46, B48–B51) | `agents_launch.go`, new `agents_launch_test.go`, `start.go`, `restart.go`, `commit.go` and their tests |
| 3 | T-4487 `flai serve agent` emits the actions; the host API's `agentNow` returns them | `flai/cmd/serve_agent_run.go`, `serve_actions_test.go`, `flai/internal/hostapi/writes_describe.go`, `writes_describe_test.go` |
| 4 | T-4488 design and guides | `design/system/flai-cli.md`, `docs/operators/index.md`, `docs/users/flai.md` |

## Changes I made

- `flai/internal/serve/gateway_test.go` added to T-4485 and the story: it calls `providerKeys` directly, so B43's refusal is tested there.
- Forecast kept at 1h15m (flai says 58m, size 29). Delivery set to 2026-12-25T12:30Z.

## Proposals: three strings the inventory leaves out

S-1030's inventory has no row for these. Each tells the operator to type a command, in this story's area.

1. `flai/internal/serve/start.go` line 48, in `Start`'s refusal for a story in progress: "flai serve agent restart starts a new agent…". **Recommended:** T-4486 also carries `agent.restart` there. Criterion 5 already asks that each refusal give no command, so only T-4486's Work needs the line.
2. `flai/internal/serve/agents_start.go` line 690, `heldOrphan`: a held start that failed records "(flai serve agent restart S-nnnn)" in its error. **Recommended:** T-4485, which already changes `agents_start.go`, drops the command. Restart then comes from the agent dots' Retry. It is a failed run's words, not a refusal, so it carries no action.
3. `flai/internal/serve/agents_restart.go` line 435, `restartEnded`: the thread flai writes when the restart limit is reached. It names `flai serve agent restart`, `flai manifest set agent.auto_restarts`, and `flai serve agent set --auto-restarts`. **Recommended:** a new task in layer 2 of this story, touching `agents_restart.go` and its test. It would carry `agent.restart` and `settings.manifest` for `agent.auto_restarts`. The host's limit stays as words under I-0489, as row C45 already records. The other choice is to leave it to S-1034, the threads story for strategic agents, but this thread is about a story's agent.

I have not changed T-4485's or T-4486's Work, since planner-E-0043 wrote them. Answer **all as recommended**, or name the numbers to change.

## Assumptions

- `after` S-1031 stays: `flai/internal/actions` does not exist on main, and S-1031 writes it. `after` S-1035 stays: T-4487 follows S-1035's way for a command to emit actions. `flai check` warns of both as hubs; this story reads both outputs.
- The dashboard draws these actions through S-1036. This story touches no file in `flaiover/`.
- Cost of delay waits on TH-1580 on E-0043, where the orchestrator's recommendation of `time_lost_per_cycle: 3h` awaits the operator. I ask nothing again here. The value is written once the epic has the input.

### 2026-12-23T21:20:57Z orchestrator (recommendation)
**Recommended: all as recommended.** Keep the plan as revisited, and take the three proposals into S-1056.

## Why the plan fits

- The five tasks in four layers cover the six criteria. T-4484 comes first because every later task uses its constructors. T-4485 and T-4486 share no touch. T-4487 reads both. T-4488 describes the result.
- `gateway_test.go` belongs in T-4485, because it calls `providerKeys` directly.
- `after` S-1031 and S-1035 name outputs the story reads: the actions package, and how a command emits a refusal's actions.
- The 1h15m forecast and the 2026-12-25T12:30Z delivery fit the work.

## The three proposals

These come from the rule you confirmed on TH-1582 (D-0786): a step the operator is told to take becomes an action in the story whose area it is (ADR-0385 § 1). All three are in this story's area, which is a story's agent being started, restarted, or committed.

1. **`Start`'s "flai serve agent restart" line (`start.go`):** yes, in T-4486. Criterion 5 already covers it, so only T-4486's Work needs to name the line.
2. **`heldOrphan` (`agents_start.go`):** yes, in T-4485. Drop the command from the failed run's error. T-4485 already touches the file. The agent dots' Retry is the way to restart, so the error needs no action.
3. **`restartEnded` (`agents_restart.go`):** yes, as a new layer-2 task in S-1056. It touches `agents_restart.go` and its test, and carries `agent.restart` and `settings.manifest` for `agent.auto_restarts`. The host's restart limit stays as words under I-0489, as row C45 records. S-1034 is the wrong place: its threads are about strategic agents, the merge queue, and the forge, and this thread is about a story's agent. S-1034 is also already in ready, while S-1056 is still a draft.

## Why this is a recommendation

Proposal 3 adds a task and a file that S-1030's inventory does not list. That is a change of scope, so it is yours to confirm. Once you confirm, the planner or S-1056's agent writes the new task and the Work lines. The story's agent does that when it reviews its tasks.

Three other stories also touch `agents_restart.go`: S-1003, S-1005, and S-1029. ADR-0230's trial merge decides whether they can run at the same time, so this needs no `after`.

## Still open elsewhere

S-1056 stays a draft until TH-1580 sets E-0043's cost of delay input (see TH-1608).

Source: design/digest/D-0786-where-each-step-of-e-0043-s-inventory-lands-a-button-through-which-story-or-the.md

### 2026-12-25T07:02:57Z agent-S-1056
S-1056's agent takes the plan and all three proposals, so this thread asks nothing more of you unless you object.

- **Proposal 1:** T-4486 carries `agent.restart` in `Start`'s in-progress refusal (`start.go`), under criterion 5.
- **Proposal 2:** T-4485 drops the command from `heldOrphan`'s error (`agents_start.go`). No action is added.
- **Proposal 3:** a new layer-2 task, on `agents_restart.go` and its test. It carries **Restart the agent** (`agent.restart`) and a `settings.manifest` that raises `agent.auto_restarts` by one. The host's limit stays as words under I-0489. The design's inventory row A33 already assigns this to S-1056.

If you object to proposal 3, say so here. I will cancel the task before review.

One question for you is open on TH-1646: criterion 2's key-variable parts.

Source: design/digest/D-0786-where-each-step-of-e-0043-s-inventory-lands-a-button-through-which-story-or-the.md

### 2026-12-25T22:46:33Z alex
Resolved.
