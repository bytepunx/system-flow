---
id: T-4252
type: task
nature: feature
title: flai serve's story launcher starts and resumes a story's agent on its role's triggers, with auto_restarts from the manifest over the role
status: backlog
parent: S-1003
owner: alex
created: 2026-12-17T21:13:30Z
updated: 2026-12-17T23:07:28Z
transitions: []
stream: S-1003
tags: [cli]
touches: [flai/internal/serve/agents.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/agents_activity.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_test.go, flai/internal/serve/agents_trigger_test.go, flai/internal/manifest/manifest.go, flai/internal/manifest/manifest_test.go, flai/cmd/serve_agent.go]
after: [T-4251]
---
# T-4252 flai serve's story launcher starts and resumes a story's agent on its role's triggers, with auto_restarts from the manifest over the role

## Work

Read the project's story role, else the baseline, at each look, and gate each start and resume path on its trigger entry: the pull in `look`, a thread answered and a message in `resume`, each send back in `agents_restart.go`, and a restart with work left in `restartEnded`. Make `withProjectRestarts` take the manifest's `agent.auto_restarts`, else the role's `auto_restarts`, else the host's value. Test that the baseline behaves as today on each path, that a `story.md` without `message` does not resume the agent on a message, and each level of `auto_restarts`. Waits for T-4251, whose baseline file gives today's entries.

## Done when

- The tests pass, and every existing serve test passes unchanged.

## Notes
