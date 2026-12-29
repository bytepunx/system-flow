---
id: T-4592
type: task
nature: remediation
title: A story's run whose start failed records the actions its error carries, and a held start its flai serve left carries Restart the agent
status: done
parent: S-1072
owner: alex
created: 2026-12-28T23:44:14Z
updated: 2026-12-29T09:46:09Z
transitions:
  - to: ready
    at: 2026-12-29T08:22:50Z
    by: system-flow
  - to: in-progress
    at: 2026-12-29T08:22:50Z
    by: system-flow
  - to: done
    at: 2026-12-29T08:46:41Z
    by: agent-S-1072
stream: S-1072
tags: [cli]
touches: [flai/internal/serve/agents.go, flai/internal/serve/agents_state.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_test.go, flai/internal/serve/container_test.go, flai/internal/serve/mcpwait_test.go, flai/internal/serve/restart.go, flaiover/src/lib/components/StoryAgent.svelte, flaiover/src/lib/components/StoryAgent.svelte.test.ts]
after: [T-4590]
usage:
  source: log
  seconds: 1431
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 114
      output: 6420
      cache_read: 1193010
      cache_write: 88170
      cost: 0.9096
---
# T-4592 A story's run whose start failed records the actions its error carries, and a held start its flai serve left carries Restart the agent

## Work

`startFailed` in `agents_start.go` writes only the error's words on the run. It keeps the error's actions in `launcher.failedActs`, which only `StartNow`'s refusal reads, so a start flai serve makes on its own loses them.

- Give `AgentRun` in `agents.go` its error's actions, `actions` in JSON, left out when empty.
- `startFailed` sets them on the run from the actions the error carries, before the run is recorded.
- `heldOrphan` gives a story's run `actions.RestartAgent(run.Story)`, by wrapping its error with `actions.WithActions`. A strategic agent's run stays without one: its role starts again at its next reason.
- `AgentRun.clone` in `agents_state.go` copies the actions deep, and `TestAgentRunCloneCoversEveryField` lists the field.
- Leave `failedActs` and `StartNow`'s refusal as they are. S-1071 changes both, and what a refused start answers does not change here.

The words do not change.

It waits for T-4590: both change the package `flai/internal/serve`, and it uses the copy of an action that T-4590 writes in `agents_state.go`.

## Done when

- `TestContainerStartHeldByAStoppedServeFailsAtTheNextLook` finds `agent.restart` for the story on the failed run, read back from `agents.json`. So does the test of a start held for the MCP server in `mcpwait_test.go`.
- `TestAStartWhoseMCPServerNeverComesFailsPastTheBound` finds **Start the MCP server** and **Start its agent** on the recorded run.
- A run that failed with an error that carries no action records none, and a strategic agent's failed held start records none.
- A new start's run carries no action of the run it replaces.
- `flai test` passes on the changed paths.

## Notes

Drafted by planner-S-1072.
