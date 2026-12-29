---
id: I-0564
title: StoryAgentCanRun's reasons tell the operator to run flai serve enable agent and flai serve agent restart, with no action
class: defect
status: closed
count: 1
cost: 5m
first_reported: 2026-12-28T23:33:47Z
last_reported: 2026-12-28T23:33:47Z
updated: 2026-12-29T22:45:17Z
---

# I-0564 StoryAgentCanRun's reasons tell the operator to run flai serve enable agent and flai serve agent restart, with no action

## Description
StoryAgentCanRun's reasons tell the operator to run flai serve enable agent and flai serve agent restart, with no action

## Instances

### 2026-12-28T23:33:47Z
Story: S-1056.
S-1056 moved the agent start, restart, and commit refusals to actions. `StoryAgentCanRun` in `flai/internal/serve/resolvejob.go` (lines 404 and 422) still returns, as plain strings, "the agent host action is off for this project: flai serve enable agent" and "the operator stopped S's agent, which waits for their retry: flai serve agent restart S". Its callers, the Rebase and resolve job and `flai accept`'s stop (`cmd/accept_stop.go`), show these to the operator. They are outside S-1056's inventory rows, and S-1047's guard does not read them as refusals.

## Remediation

Have `StoryAgentCanRun` in `flai/internal/serve/resolvejob.go` return an error, or its reason with actions: `actions.TurnOn("agent")` for the agent host action being off, and `actions.RestartAgent(story)` for a stopped agent. Its words then name the buttons and no command, as S-1056 did for `Start`, `Restart`, and `Commit`. Carry the actions through its callers, the Rebase and resolve job and `flai accept`'s stop (`cmd/accept_stop.go`), to the refusal the dashboard shows. Widen S-1047's guard to read these reasons.

Story S-1073 remediates this issue, created from it at 2026-12-28T23:35:28Z.
Closed 2026-12-29T22:45:17Z: S-1073: StoryAgentCanRun answers an error that carries Turn on agent or Restart the agent, its words name the button and no command, and the send-back threads of the Rebase and resolve job, the validating lane's state job, and flai accept --lane say why and draw the button before Rebase and resolve. S-1047's guard reads every function whose name ends in CanRun (TestOperatorTextNamesNoCommandWithoutActionOrShellRow).
