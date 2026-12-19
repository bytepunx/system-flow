---
id: T-4329
type: task
nature: feature
title: flai serve implements the upgrade Host and notifies the dashboard as a session changes
status: backlog
parent: S-1019
owner: alex
created: 2026-12-19T19:43:32Z
updated: 2026-12-19T19:43:32Z
transitions: []
stream: S-1019
tags: [cli, dashboard]
touches: [flai/internal/serve/upgradehost.go, flai/internal/serve/upgradehost_test.go, flai/internal/serve/serve.go]
after: [T-4328]
---
# T-4329 flai serve implements the upgrade Host and notifies the dashboard as a session changes

## Work

In `flai/internal/serve/upgradehost.go`, implement T-4328's `Host` over S-1017's session code for each served project, and set it in `serve.go` where the other `Host` fields are set (D-0612, as `assistanthost.go` does). Watch each project's session state and worktree, and notify the dashboard when a file is written, a status changes, a block is resolved, or the session finishes or is abandoned. Test the methods through the real implementation on a test repository, and the notifications. It waits for T-4328, whose interface it implements.

## Done when

`flai hostapi` runs every upgrade method against a test project through `flai serve`'s implementation, and each change to a session notifies the dashboard, under tests.

## Notes
