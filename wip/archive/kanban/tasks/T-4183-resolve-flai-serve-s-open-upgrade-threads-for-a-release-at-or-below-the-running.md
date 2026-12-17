---
id: T-4183
type: task
nature: improvement
title: Resolve flai serve's open upgrade threads for a release at or below the running flai on its first look at each project
status: done
parent: S-0990
owner: alex
created: 2026-12-17T08:32:31Z
updated: 2026-12-17T13:44:20Z
transitions:
  - to: ready
    at: 2026-12-17T13:34:43Z
    by: agent-S-0990
  - to: in-progress
    at: 2026-12-17T13:34:43Z
    by: agent-S-0990
  - to: done
    at: 2026-12-17T13:44:20Z
    by: agent-S-0990
stream: S-0990
tags: [flai, serve]
touches: [flai/internal/serve/upgrade.go, flai/internal/serve/upgrade_test.go]
after: [T-4179]
usage:
  source: log
  seconds: 577
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 47
      output: 14614
      cache_read: 2984750
      cache_write: 167485
      cost: 1.9471
---
# T-4183 Resolve flai serve's open upgrade threads for a release at or below the running flai on its first look at each project

## Work

Waits for T-4179: both change `look` in `flai/internal/serve/upgrade.go` and its tests, so this one builds on that change rather than beside it.

The thread `ask` opens is never resolved once its release is installed: TH-1272 (flai 1.102.0) and TH-1442 (flai 1.115.57) are still open while the host runs a newer flai. The running flai changes only at a restart, so the first look at each served project after `flai serve` starts is the one that can find such a thread.

- On that first look (where `due` marks the project seen), list the project's threads with `threads.List` and take each open one on `system-flow.yaml` by author `flai serve` whose title is `upgradeTitle`'s form. Parse its newest release from the title, or keep the thread's ID beside the release in the serve directory's record and read it there; say which in the code comment.
- Resolve each whose release is at or below the running flai with `threads.Resolve`, as `flai serve`, with a reason naming the flai now installed. Log each at info. A thread the operator resolved is left alone; one that cannot be resolved is logged at warn and tried again on the next start.
- Leave a thread for a release still newer than the running flai open.

Test it in `flai/internal/serve/upgrade_test.go` with a repository holding an open upgrade thread for an older release, one for a newer release, and one on another subject: the first look resolves the first only, and a later look resolves nothing again.

## Done when

- The first look after a start resolves every open upgrade thread for a release at or below the running flai, and only those.
- The new tests pass, and `flai test` on the changed paths passes.

## Notes
