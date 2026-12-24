---
id: T-4486
type: task
nature: improvement
title: The start, restart, and commit refusals carry Turn on agent, Restart the agent, or Stop the agent
status: backlog
parent: S-1056
owner: alex
created: 2026-12-23T20:59:07Z
updated: 2026-12-23T20:59:07Z
transitions: []
stream: S-1056
tags: [cli]
touches: [flai/internal/serve/agents_launch.go, flai/internal/serve/agents_launch_test.go, flai/internal/serve/start.go, flai/internal/serve/start_test.go, flai/internal/serve/restart.go, flai/internal/serve/restart_test.go, flai/internal/serve/commit.go, flai/internal/serve/commit_test.go]
after: [T-4484]
---
# T-4486 The start, restart, and commit refusals carry Turn on agent, Restart the agent, or Stop the agent

## Work

Carry the actions of rows B46 and B48–B51:

- `tried` in `flai/internal/serve/agents_launch.go` (B46): `agent.restart` for the story.
- `Start` in `start.go` (B48), `Restart` in `restart.go` (B49), and `Commit` in `commit.go` (B51): `settings.action` for `agent`.
- `Restart`'s refusal while an agent waits (B50): `agent.stop` for the story.

The refusal keeps its words for a shell user; they say what stopped the agent and name no command.

## Done when

- [ ] Each refusal carries its actions with the right method and parameters.
- [ ] Tests in `start_test.go`, `restart_test.go`, `commit_test.go`, and a new `agents_launch_test.go` find each action.

## Notes

Second layer, beside T-4485, which changes other files.
