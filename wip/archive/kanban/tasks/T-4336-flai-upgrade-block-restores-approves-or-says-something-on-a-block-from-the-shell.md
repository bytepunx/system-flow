---
id: T-4336
type: task
nature: feature
title: flai upgrade block restores, approves, or says something on a block from the shell
status: done
parent: S-1021
owner: alex
created: 2026-12-19T19:44:09Z
updated: 2026-12-20T06:19:26Z
transitions:
  - to: ready
    at: 2026-12-20T05:34:29Z
    by: agent-S-1021
  - to: in-progress
    at: 2026-12-20T05:34:30Z
    by: agent-S-1021
  - to: done
    at: 2026-12-20T06:19:26Z
    by: agent-S-1021
stream: S-1021
tags: [cli, template]
touches: [flai/cmd/upgrade_block.go, flai/cmd/upgrade_block_test.go, flai/cmd/upgrade.go, flai/cmd/upgrade_session.go, flai/cmd/upgrade_diff.go, docs/users/flai-reference.md, docs/operators/settings.md, flai/cmd/upgrade_resolve.go]
after: [T-4335]
usage:
  source: log
  seconds: 2696
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 71
      output: 25589
      cache_read: 4602102
      cache_write: 228021
      cost: 2.7107
---
# T-4336 flai upgrade block restores, approves, or says something on a block from the shell

## Work

Add `flai upgrade block <path> <block>` with `--restore`, `--approve`, or `--say "<text>"`, and `--json`, in `flai/cmd/upgrade_block.go`, registered as a subcommand of `flai upgrade`. Regenerate the reference and the settings index's flag tables. It waits for T-4335, whose actions it runs.

## Done when

Each of the three flags runs its action in a command test, and the reference and settings index are current.

## Notes
