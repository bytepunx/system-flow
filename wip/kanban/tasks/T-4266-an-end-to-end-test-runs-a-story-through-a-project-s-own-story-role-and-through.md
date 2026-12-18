---
id: T-4266
type: task
nature: feature
title: An end-to-end test runs a story through a project's own story role and through the baseline
status: backlog
parent: S-1007
owner: alex
created: 2026-12-17T21:14:45Z
updated: 2026-12-17T21:14:45Z
transitions: []
stream: S-1007
tags: [cli]
touches: [flai/internal/serve/story_role_e2e_test.go]
---
# T-4266 An end-to-end test runs a story through a project's own story role and through the baseline

## Work

Write `story_role_e2e_test.go`: a project with its own `story.md` and sub-agent role files, a story started through the launcher with a stub harness that records its request. Check the prompt text, the sub-agents passed, a grant the guard allows, a trigger left out that starts nothing, and a loop step left out that `task_done` skips. Run it again with no files and find today's. Waits for no task.

## Done when

- The test passes both ways, under `-short` and in the integration tier.

## Notes
