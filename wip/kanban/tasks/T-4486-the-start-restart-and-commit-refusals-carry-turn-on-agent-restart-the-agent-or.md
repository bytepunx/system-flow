---
id: T-4486
type: task
nature: improvement
title: The start, restart, and commit refusals carry Turn on agent, Restart the agent, or Stop the agent
status: done
parent: S-1056
owner: alex
created: 2026-12-23T20:59:07Z
updated: 2026-12-25T08:12:19Z
transitions:
  - to: ready
    at: 2026-12-25T07:27:40Z
    by: agent-S-1056
  - to: in-progress
    at: 2026-12-25T07:27:40Z
    by: agent-S-1056
  - to: done
    at: 2026-12-25T08:12:19Z
    by: agent-S-1056
stream: S-1056
tags: [cli]
touches: [flai/internal/serve/agents_launch.go, flai/internal/serve/agents_launch_test.go, flai/internal/serve/start.go, flai/internal/serve/start_test.go, flai/internal/serve/restart.go, flai/internal/serve/restart_test.go, flai/internal/serve/commit.go, flai/internal/serve/commit_test.go]
after: [T-4484]
usage:
  source: log
  seconds: 2679
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 293
      output: 10354
      cache_read: 4779033
      cache_write: 117093
      cost: 1.9832
---
# T-4486 The start, restart, and commit refusals carry Turn on agent, Restart the agent, or Stop the agent

## Work

Carry the actions of rows B46 and B48–B51:

- `tried` in `flai/internal/serve/agents_launch.go` (B46): `agent.restart` for the story.
- `Start` in `start.go` (B48), `Restart` in `restart.go` (B49), and `Commit` in `commit.go` (B51): `settings.action` for `agent`.
- `Restart`'s refusal while an agent waits (B50): `agent.stop` for the story.
- `Start`'s refusal for a story in progress (`start.go`, TH-1612 proposal 1): `agent.restart` for the story.

The refusal keeps its words for a shell user; they say what stopped the agent and name no command.

## Done when

- [ ] Each refusal carries its actions with the right method and parameters.
- [ ] Tests in `start_test.go`, `restart_test.go`, `commit_test.go`, and a new `agents_launch_test.go` find each action.

## Notes

Second layer, beside T-4485, which changes other files.
