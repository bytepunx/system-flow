---
id: T-4978
type: task
nature: remediation
title: Every failed start's run records the step kept to a shell its error carries, and agent.status serves it
status: backlog
parent: S-1149
owner: alex
created: 2027-01-02T10:38:40Z
updated: 2027-01-02T10:38:40Z
transitions: []
stream: S-1149
tags: [cli, go, tests]
touches: [flai/internal/actions/refusal.go, flai/internal/actions/refusal_test.go, flai/internal/serve/agents.go, flai/internal/serve/agents_state.go, flai/internal/serve/agents_start.go, flai/internal/serve/restart.go, flai/internal/serve/agents_test.go, flai/internal/serve/start_test.go, flai/cmd/serve_actions_test.go, design/system/flai-cli.md]
---
# T-4978 Every failed start's run records the step kept to a shell its error carries, and agent.status serves it

## Work

It comes first: the other tasks read the field it adds.

A start that fails for an unset key has an error that carries `actions.ShellKey`, and one refused for `auto-approve` carries `actions.ShellAutoApprove`. The launcher keeps that error only in memory, in `failedStarts`, for the refusal of whoever asked. The run it records keeps the words alone.

- Give `actions.ShellStep` the JSON names `reason` and `guide`, the names a refusal's data already uses.
- Add `Shell *actions.ShellStep`, JSON `shell,omitempty`, to `AgentRun` in `flai/internal/serve/agents.go`, beside `Actions`. A pointer, since `omitempty` keeps an empty struct. Copy it in `clone` in `agents_state.go`.
- Record it in `keepFailure` in `agents_start.go`, from `actions.ShellStepOf(err)`, and clear it there when the error carries none. Every recorder of a failed start but the assistant's calls `keepFailure` before it stores the run: a story's agent's, the planner's, the analyzer's, the curator's, the orchestrator's, and the one the merger, the delegate, and a project's role share. So one line covers them all. Bring the comments on `keepFailure` and `startFailed` in line.
- Clear it in `queue` in `restart.go`, where a queued restart clears `Actions`.
- `agent.status` needs no change: `servedRun` in `flai/cmd/serve_actions.go` embeds the run, and a role's runs pass whole. Hold that with a test.

A strategic agent's run still records no `actions`. That stays as it is.

Say all this in `design/system/flai-cli.md`: an item for a run's `shell` in the list under **On a waiting reason and a failed start (S-1072)**, and a sentence where the launcher's `failedStarts` is described.

## Done when

- A test starts a story's agent on a harness whose key variable is unset, with nobody asking for the start. It fails on the code before the fix. The run read again from `agents.json` has `shell` with the guide's reason and section, and its `error` and `why` read as before.
- `TestEveryAgentsFailedStartKeepsItsStepKeptToAShell` also finds the step on the recorded run of each strategic agent it covers.
- Tests cover the other cases: a start refused for `auto-approve` records both its actions and its step; a failure with no such step records no `shell` key; a later failure of another cause leaves no old step behind; and a queued restart has none.
- `TestAgentRunCloneCoversEveryField` passes with the new field.
- A test shows that `agent.status` serves `shell` on `last`, on a story's run, and on a strategic agent's run.
- No key's value is in any record.
- `flai test` passes on the changed paths, and `flai test --suite integration-changed` on the changed Go files.

## Notes
