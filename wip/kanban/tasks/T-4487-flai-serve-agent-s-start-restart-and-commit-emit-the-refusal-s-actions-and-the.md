---
id: T-4487
type: task
nature: improvement
title: flai serve agent's start, restart, and commit emit the refusal's actions, and the host API's agent methods return them
status: done
parent: S-1056
owner: alex
created: 2026-12-23T20:59:14Z
updated: 2026-12-25T08:12:36Z
transitions:
  - to: ready
    at: 2026-12-25T08:12:31Z
    by: agent-S-1056
  - to: in-progress
    at: 2026-12-25T08:12:31Z
    by: agent-S-1056
  - to: done
    at: 2026-12-25T08:12:35Z
    by: agent-S-1056
stream: S-1056
tags: [cli]
touches: [flai/cmd/serve_agent_run.go, flai/cmd/serve_actions_test.go, flai/internal/hostapi/writes_describe_test.go]
after: [T-4485, T-4486]
usage:
  source: log
  seconds: 4
  estimated: true
  priced_by: harness
  models: []
---
# T-4487 flai serve agent's start, restart, and commit emit the refusal's actions, and the host API's agent methods return them

## Work

- `agentNow` in `flai/cmd/serve_agent_run.go` calls `serve.Start`, `serve.Restart`, and `serve.Commit` in-process. When one refuses with actions, the command emits them where the host API reads a command's actions, as S-1035 decided for `flai accept` and every write that runs a command, and exits as a refusal. A shell user still reads the words.
- `agentNow` in `flai/internal/hostapi/writes_describe.go` maps that exit to `Refused`, with the actions in the refusal's data, for `agent.start`, `agent.restart`, and `agent.commit`.

## Done when

- [ ] A refused `flai serve agent start` emits its actions, and `serve_actions_test.go` finds them.
- [ ] `agent.start`, `agent.restart`, and `agent.commit` return `Refused` with the actions in their data, and `writes_describe_test.go` finds them.

## Notes

Third layer: it reads the refusals T-4485 and T-4486 write.
