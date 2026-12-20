---
id: T-4338
type: task
nature: feature
title: The host write upgrade.block runs a block's actions, and upgrade.file answers its conversation
status: backlog
parent: S-1021
owner: alex
created: 2026-12-19T19:44:18Z
updated: 2026-12-20T04:59:14Z
transitions: []
stream: S-1021
tags: [cli, dashboard]
touches: [flai/internal/hostapi/upgrade.go, flai/internal/hostapi/upgrade_test.go, flai/internal/hostapi/writes_actions.go, flai/internal/hostapi/writes_test.go, flai/internal/hostapi/guardreads_test.go, flai/internal/serve/upgradewatch.go, flai/internal/serve/upgradewatch_test.go, flaiover/src/lib/server/agent.ts, design/system/flai-cli.md]
after: [T-4336, T-4337]
---
# T-4338 The host write upgrade.block runs a block's actions, and upgrade.file answers its conversation

## Work

Add `upgrade.block` to `flai/internal/hostapi/upgrade.go`, a write under the template upgrade host action taking a path, a block, and restore, approve, or say with its text; widen `upgrade.file` to answer each block's conversation; implement both in `flai/internal/serve/upgradehost.go` and notify the dashboard on each entry and each settled block. Add `upgrade.block` to `guardreads_test.go`, `writes_test.go`'s tables, `REQUIRED_METHODS` and `METHOD_RELEASES` in `flaiover/src/lib/server/agent.ts`, and `design/system/flai-cli.md`'s `flai hostapi` row (D-0612). Test the write, its refusal with the host action off, and the notification. It waits for T-4335, whose actions it runs.

## Done when

`upgrade.block` runs each action and refuses with its host action off, `upgrade.file` answers conversations, and the contract and guard tests pass.

## Notes
