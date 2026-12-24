---
id: T-4492
type: task
nature: improvement
title: flai move's, release's, and upgrade's refusals carry Open the thread, Turn on push, Publish again, or Upgrade the template in their output
status: done
parent: S-1035
owner: alex
created: 2026-12-23T21:01:32Z
updated: 2026-12-24T18:46:54Z
transitions:
  - to: ready
    at: 2026-12-24T18:08:54Z
    by: agent-S-1035
  - to: in-progress
    at: 2026-12-24T18:08:54Z
    by: agent-S-1035
  - to: done
    at: 2026-12-24T18:46:54Z
    by: agent-S-1035
stream: S-1035
tags: [cli]
touches: [flai/cmd/move.go, flai/cmd/move_test.go, flai/cmd/release.go, flai/cmd/release_pending_test.go, flai/cmd/release_moved_test.go, flai/cmd/release_push_action_test.go, flai/cmd/upgrade.go, flai/cmd/upgrade_test.go, flai/internal/actions/refusal_command.go]
after: [T-4404]
usage:
  source: log
  seconds: 2280
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 284
      output: 21086
      cache_read: 4396681
      cache_write: 180944
      cost: 2.3938
---
# T-4492 flai move's, release's, and upgrade's refusals carry Open the thread, Turn on push, Publish again, or Upgrade the template in their output

## Work

Carry the actions of rows B12–B14 and B16, which TH-1582 group 2d added to this story, in the output the host API reads, the way T-4404 does for `flai accept`:

- `sendBackByHand` in `flai/cmd/move.go` (B12): `thread.new` on the story.
- `servedPublishHeld` in `flai/cmd/release.go` (B13): `settings.action` for `push`.
- `publishPending` and `remoteMovedUnderPush` in `release.go` (B14): `publish.run` (**Publish again**). The git steps (fetch, rebase, tag) have no method and stay in words, under I-0490.
- `refusal`, `chooseTarget`, and `upgradeVars` in `flai/cmd/upgrade.go` (B16): `upgrade.start` with `ref` or `vars`.

The CLI's own words for a shell user stay.

## Done when

- [ ] Each refusal emits its actions with the right method and parameters, and the tests named in the touches find them.

## Notes

Added by planner-E-0043 on 2026-12-23 for TH-1582 group 2d. Second layer: it reuses how T-4404 emits actions.
