---
id: T-4269
type: task
nature: feature
title: project.info, the settings catalog, and the dashboard's Story agent page name the story role as a source of the restart limit
status: backlog
parent: S-1003
owner: alex
created: 2026-12-17T23:07:23Z
updated: 2026-12-31T23:13:27Z
transitions: []
stream: S-1003
tags: [cli, dashboard]
touches: [flai/internal/hostapi/hostapi.go, flai/internal/hostapi/hostapi_test.go, flai/internal/manifest/settings.go, flaiover/src/lib/storyagents.ts, flaiover/src/lib/storyagents.test.ts, flaiover/src/lib/components/StoryAgentsPage.svelte, flaiover/src/lib/components/StoryAgentsPage.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4252]
---
# T-4269 project.info, the settings catalog, and the dashboard's Story agent page name the story role as a source of the restart limit

## Work

Make `Host.restartLimit` in `flai/internal/hostapi/hostapi.go` resolve the limit as `flai serve` does after T-4252, with the project's story role among its levels, so that `project.info`'s `agent_restarts` reports the same limit and source the launcher uses. Add the role's source to `RestartsSource` and `SOURCES` in `flaiover/src/lib/storyagents.ts`, and say it on the Story agent page. The page's **Use the host's** button, which removes the project's value, may then fall back to the role's, so word it for both. Bring the `Meaning` of `agent.auto_restarts` in `flai/internal/manifest/settings.go` to the new order, and the sources the page shows in `design/system/flaiover-dashboard.md` and `docs/users/flaiover.md`. Waits for T-4252, whose `ResolveRestartLimit` and source this reads.

## Done when

- `TestProjectInfoReportsTheRestartLimitAndItsSource` covers a project whose own `story.md` sets `auto_restarts`, one whose manifest sets it over the role's, one with the shipped `story.md` and a host value, which reports the host's, and one whose `story.md` does not parse, which still answers and does not report the role as the source.
- `storyagents.test.ts` accepts the role's source and still drops an unknown one, and `StoryAgentsPage.svelte.test.ts` finds the page naming it.
- `scripts/flai-test.sh` and the flaiover tests pass.

## Notes

- planner-S-1003, 2026-12-29: added the page's test, the dashboard's design, and its user guide, which name the three sources today, and the failure cases. The case with a host value follows the order TH-1535 recommends; S-0997's ADR decides it.
- planner-S-1003, 2026-12-31: TH-1535 confirmed that order as the recommendation to the ADR. Read the role from the same copy of `story.md` that T-4252 reads, and call T-4252's one rule for "differs from the baseline's" rather than writing it again.
