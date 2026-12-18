---
id: T-4269
type: task
nature: feature
title: project.info, the settings catalog, and the dashboard's Story agent page name the story role as a source of the restart limit
status: backlog
parent: S-1003
owner: alex
created: 2026-12-17T23:07:23Z
updated: 2026-12-17T23:07:23Z
transitions: []
stream: S-1003
tags: [cli, dashboard]
touches: [flai/internal/hostapi/hostapi.go, flai/internal/hostapi/hostapi_test.go, flai/internal/manifest/settings.go, flaiover/src/lib/storyagents.ts, flaiover/src/lib/storyagents.test.ts, flaiover/src/lib/components/StoryAgentsPage.svelte]
after: [T-4252]
---
# T-4269 project.info, the settings catalog, and the dashboard's Story agent page name the story role as a source of the restart limit

## Work

Make `Host.restartLimit` in `flai/internal/hostapi/hostapi.go` resolve the limit as `flai serve` does after T-4252, with the project's story role among its levels, so that `project.info`'s `agent_restarts` reports the same limit and source the launcher uses. Add the role's source to `RestartsSource` and `SOURCES` in `flaiover/src/lib/storyagents.ts`, and say it on the Story agent page. Bring the `Meaning` of `agent.auto_restarts` in `flai/internal/manifest/settings.go` to the new order. Waits for T-4252, whose `ResolveRestartLimit` and source this reads.

## Done when

- `TestProjectInfoReportsTheRestartLimitAndItsSource` covers a project whose own `story.md` sets `auto_restarts` and one whose manifest sets it over the role's.
- `storyagents.test.ts` accepts the role's source, and the Story agent page names it.
- `scripts/flai-test.sh` and the flaiover tests pass.

## Notes
