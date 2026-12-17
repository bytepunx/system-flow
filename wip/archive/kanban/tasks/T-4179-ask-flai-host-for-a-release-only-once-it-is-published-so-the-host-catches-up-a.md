---
id: T-4179
type: task
nature: improvement
title: Ask flai host for a release only once it is published, so the host catches up a minute after publication rather than 15 minutes after a refusal
status: done
parent: S-0990
owner: alex
created: 2026-12-17T08:32:17Z
updated: 2026-12-17T13:33:56Z
transitions:
  - to: ready
    at: 2026-12-17T13:20:46Z
    by: agent-S-0990
  - to: in-progress
    at: 2026-12-17T13:20:46Z
    by: agent-S-0990
  - to: done
    at: 2026-12-17T13:33:56Z
    by: agent-S-0990
stream: S-0990
tags: [flai, serve]
touches: [flai/internal/serve/upgrade.go, flai/internal/serve/upgrade_test.go, flai/internal/hostapi/writes_actions.go]
after: [T-4177]
usage:
  source: log
  seconds: 790
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 18
      output: 5563
      cache_read: 1136238
      cache_write: 63758
      cost: 0.7412
---
# T-4179 Ask flai host for a release only once it is published, so the host catches up a minute after publication rather than 15 minutes after a refusal

## Work

Waits for T-4177, whose ADR this follows.

In `flai/internal/serve/upgrade.go`, `look` asks the host through `drained` and `request` without looking whether the release is published, and `upgradeRetry` then holds the next ask 15 minutes. Before `drained`, when no attempt for the release was made lately, ask `u.published` for the target release, as `isPublished` does for the thread:

- Not published: log `flai upgrade waits for the release to be published` (info) with the running and newest versions, ask nothing, record no attempt, and start no drain. The next minute's look asks again.
- Published: remember it in `u.public`, as now, and go on to `drained`.
- The lookup fails, or `u.published` is nil: ask the host as before, so a host without a network still upgrades.

Make `isPublished`'s logging fit both callers, or give the upgrade path its own message; the thread's message stays as ADR-0161 names it. Keep `upgradeRetry` for a published release the host refused, and update the package comment above the constants.

Reproduce I-0471 in `flai/internal/serve/upgrade_test.go`: with a fake `published` that answers false, a look asks the host nothing and records no attempt; once it answers true, the next minute's look asks the host at once, with no 15-minute wait. With a `published` that errors, the look asks as before.

Update the `auto-upgrade` action's description in `flai/internal/hostapi/writes_actions.go`, which says it asks again for a refused release no sooner than 15 minutes later: it asks once the release is published.

## Done when

- A look asks the host for no release that is not published, and asks on the first look after it is.
- The new tests pass, and `flai test` on the changed paths passes.

## Notes
