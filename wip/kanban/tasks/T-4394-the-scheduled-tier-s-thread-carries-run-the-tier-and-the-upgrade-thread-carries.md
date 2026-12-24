---
id: T-4394
type: task
nature: improvement
title: The scheduled tier's thread carries Run the tier, and the upgrade thread carries Upgrade flai
status: done
parent: S-1033
owner: alex
created: 2026-12-23T03:52:57Z
updated: 2026-12-24T07:02:13Z
transitions:
  - to: ready
    at: 2026-12-24T06:41:42Z
    by: agent-S-1033
  - to: in-progress
    at: 2026-12-24T06:41:42Z
    by: agent-S-1033
  - to: done
    at: 2026-12-24T07:02:13Z
    by: agent-S-1033
stream: S-1033
tags: [cli]
touches: [flai/internal/serve/tier_schedule.go, flai/internal/serve/tier_schedule_test.go, flai/internal/serve/upgrade.go, flai/internal/serve/upgrade_test.go, flai/internal/serve/outdated_test.go]
after: [T-4392]
usage:
  source: log
  seconds: 1231
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 210
      output: 18582
      cache_read: 3669802
      cache_write: 163425
      cost: 2.0319
---
# T-4394 The scheduled tier's thread carries Run the tier, and the upgrade thread carries Upgrade flai

## Work

Criteria 2, 4, and 5. It waits for T-4392, whose constructors it uses.

- `tierThreadText` (`flai/internal/serve/tier_schedule.go`, about line 361): `test.run` for its tier.
- `upgradeText` (`flai/internal/serve/upgrade.go`, about line 684): `host.upgrade` with the version it names.
- Rewrite the operator's words without the command.

## Done when

- Tests in `tier_schedule_test.go` and `upgrade_test.go` find the action with its tier or version.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
