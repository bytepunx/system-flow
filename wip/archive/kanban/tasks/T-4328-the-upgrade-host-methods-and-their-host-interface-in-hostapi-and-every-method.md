---
id: T-4328
type: task
nature: feature
title: The upgrade host methods and their Host interface, in hostapi and every method list
status: done
parent: S-1019
owner: alex
created: 2026-12-19T19:43:26Z
updated: 2026-12-20T03:15:28Z
transitions:
  - to: ready
    at: 2026-12-20T02:42:29Z
    by: agent-S-1019
  - to: in-progress
    at: 2026-12-20T02:42:29Z
    by: agent-S-1019
  - to: done
    at: 2026-12-20T03:15:28Z
    by: agent-S-1019
stream: S-1019
tags: [cli, dashboard]
touches: [flai/internal/hostapi/upgrade.go, flai/internal/hostapi/upgrade_test.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/writes_actions.go, flai/internal/hostapi/guardreads_test.go, flai/internal/hostapi/writes_test.go, flaiover/src/lib/server/agent.ts, design/system/flai-cli.md, flai/internal/upgrade/upgrade.go, flai/cmd/upgrade.go, docs/operators/index.md]
usage:
  source: log
  seconds: 1979
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 167
      output: 56009
      cache_read: 14166790
      cache_write: 484453
      cost: 6.8399
---
# T-4328 The upgrade host methods and their Host interface, in hostapi and every method list

## Work

In `flai/internal/hostapi/upgrade.go`, declare the `Host` interface for a template upgrade session and the specs of `upgrade.status` and `upgrade.file` (reads under no host action) and `upgrade.start`, `upgrade.approve`, `upgrade.finish`, and `upgrade.abandon` (writes under the host action S-1018 added), with `upgrade.start` reporting progress as `images.ensure` does. Register them in `writes_methods.go`, give the interface its `Host` field in `writes_actions.go`, list them in `guardreads_test.go` (`upgrade.status` runs programs, so it stays off `guard.HostAPIReads`, D-0538) and in `writes_test.go`'s tables, add them to `REQUIRED_METHODS` and `METHOD_RELEASES` in `flaiover/src/lib/server/agent.ts`, and name them in `design/system/flai-cli.md`'s `flai hostapi` row (D-0612). Test each answer against a fake `Host` and each write's refusal with the host action off. It waits for no task: it builds on S-1017's session and S-1018's host action.

## Done when

The six methods answer and refuse as the story says against a fake `Host`, and `contract_test.go` and `TestTheGuardsHostAPIReadsClassEveryMethod` pass.

## Notes
