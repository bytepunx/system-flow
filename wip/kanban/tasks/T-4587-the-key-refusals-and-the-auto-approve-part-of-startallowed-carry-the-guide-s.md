---
id: T-4587
type: task
nature: remediation
title: The key refusals and the auto-approve part of startAllowed carry the guide's reason, from flai serve to agent.start's and agent.restart's answer
status: done
parent: S-1071
owner: alex
created: 2026-12-28T23:39:39Z
updated: 2026-12-29T10:48:40Z
transitions:
  - to: ready
    at: 2026-12-29T10:37:41Z
    by: system-flow
  - to: in-progress
    at: 2026-12-29T10:37:41Z
    by: system-flow
  - to: done
    at: 2026-12-29T10:48:40Z
    by: agent-S-1071
stream: S-1071
tags: [cli]
touches: [flai/internal/serve/agents_start.go, flai/internal/serve/agents.go, flai/internal/serve/usage.go, flai/internal/serve/agents_launch.go, flai/internal/serve/restart.go, flai/internal/serve/agents_test.go, flai/internal/serve/start_test.go, flai/cmd/serve_agent_run.go, flai/cmd/serve_actions_test.go, flai/internal/hostapi/writes_describe_test.go]
after: [T-4585]
usage:
  source: log
  seconds: 659
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-6
      input: 446
      output: 7535
      cache_read: 1546721
      cache_write: 98180
      cost: 1.2472
---
# T-4587 The key refusals and the auto-approve part of startAllowed carry the guide's reason, from flai serve to agent.start's and agent.restart's answer

## Work

The code this changes is as S-1056 leaves it. The words of the three refusals stay as they are: the shell step rides beside them.

- `providerKeys` in `flai/internal/serve/agents_start.go` (B43) carries the key row's reason. It still carries no action, since no button can know the variable.
- `spendOf` in `usage.go` (B75) carries the same. No method of the host API refuses with this error: `spendAtStart` warns of it, and `Measure` lists it under `unread`. So the error carries the reason, a test finds it, and nothing else changes.
- `startAllowed` in `agents.go` (B45) carries `auto-approve`'s reason when it refuses because the harness cannot ask, beside **Deny the protected paths**. A refusal for the guard alone (B44) carries none, since nothing about it stays in a shell.
- A start that fails in the launcher is read back from `agents.json`, which records only words. `startFailed` keeps the error's actions in `failedActs` for `StartNow`'s error in `restart.go`, and only when there are some. Keep the shell step the same way, also for an error with no action, which is `providerKeys`' case.
- `agentNow` in `flai/cmd/serve_agent_run.go` writes a `*Refused` again as a `rule:` error with its actions. Have it keep the shell step too.

It waits for T-4585, whose constructor and reasons it uses. Both also change `flai/cmd` and `flai/internal/hostapi`.

## Done when

- A test reproduces I-0562 from end to end: the start of a story's agent whose harness's key variable is unset. `StartNow`'s error, the fatal event of `flai serve agent restart`, and the data of `agent.start` and `agent.restart` each give the guide's reason and section. It fails before this story's change.
- Tests of `providerKeys`, `spendOf`, and `startAllowed` find the reason and the guide on each error. The guard's refusal alone has none, and the refusal for both has both actions and the one reason.
- No test puts a key's value in an error, and none is in one.
- `flai test` passes on the changed paths.

## Notes

Drafted by planner-S-1071.
