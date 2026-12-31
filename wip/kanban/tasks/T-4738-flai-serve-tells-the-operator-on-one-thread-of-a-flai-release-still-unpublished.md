---
id: T-4738
type: task
nature: improvement
title: flai serve tells the operator on one thread of a flai release still unpublished an hour after its tag, by an ADR
status: done
parent: S-1098
owner: alex
created: 2026-12-30T13:16:45Z
updated: 2026-12-30T15:27:32Z
transitions:
  - to: ready
    at: 2026-12-30T15:05:57Z
    by: agent-S-1098
  - to: in-progress
    at: 2026-12-30T15:05:59Z
    by: agent-S-1098
  - to: done
    at: 2026-12-30T15:27:32Z
    by: agent-S-1098
stream: S-1098
tags: [cli]
touches: [design/adrs/README.md, flai/internal/serve/releasewait.go, flai/internal/serve/releasewait_test.go, flai/internal/serve/upgrade.go, flai/internal/serve/upgrade_test.go, flai/internal/serve/serve.go, flai/cmd/serve.go, flai/cmd/serve_actions.go, flai/cmd/serve_actions_test.go]
after: [T-4737]
usage:
  source: log
  seconds: 1293
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-6
      input: 464
      output: 15984
      cache_read: 1114227
      cache_write: 120875
      cost: 1.5114
---
# T-4738 flai serve tells the operator on one thread of a flai release still unpublished an hour after its tag, by an ADR

## Work

Waits for T-4737, whose reader of a tag's workflow run this wires in and names on the thread. Read the answer on the plan's thread before you start: it stands over what follows.

`mayAsk` and `isPublished` in `flai/internal/serve/upgrade.go` log that a release is not published, and do nothing else, for ever. ADR-0161 and ADR-0392 both record that silence as a consequence.

1. **The ADR.** Write it with `flai adr new`, refining ADR-0161 and ADR-0392. It decides the rules below, and says why the run is read as the releases are, with no host action, rather than behind `forge`.
2. **The wait.** For each project whose history holds a newer flai, with `auto-upgrade` on or off, keep each newest release found not published, with when it was first found so. Keep it in `release-waits.json` in the serve directory, beside `upgrade-asks.json`, so a restart loses nothing. Count from that first look and not from the tag's date, since a lightweight tag gives its commit's date.
3. **The thread.** When a release has waited an hour, read its workflow run once. Open one thread on the project's `system-flow.yaml`, as `flai serve`. It names the tag, how long it has waited, the flai the host runs, and the run: failed, still running, passed with no release, none found, or not readable, linked where there is one.
4. **Further tags.** While that thread is open, a newer tag that has waited its own hour adds one entry to it, and opens no other thread.
5. **The end.** Once a release at or above a waiting one is published, drop the waits it covers. When none is left, resolve the thread with a reason naming the published release. Do the same when the running flai is at or above them.
6. **What it does not do.** When the published releases cannot be listed, judge nothing: keep the waits, and open and resolve nothing. `FlaiOutdated` answers nil when git fails too, so nil alone resolves nothing.

Let one look at the published releases serve the ask, the upgrade thread, and the wait, since each look is a GitHub call every minute. That may change what `ReleasePublished` answers, and `releasePublished` in `flai/cmd/serve_actions.go` with it.

Give the thread's words no command to type (ADR-0402): the step is to open the run, which is a link. Keep the new code in `releasewait.go`.

## Done when

- A test reproduces I-0587: a tagged release whose run failed is never published, and an hour of looks opens one thread naming the tag and linking the run. It fails without the change.
- That test runs with `auto-upgrade` on and with it off.
- Tests show no thread before the hour, no second thread after a restart of `flai serve`, and one entry for a newer tag that waited its hour.
- Tests show the thread resolved once a newer release is published, and once the running flai has caught up.
- Tests cover each answer about the run: failed, running, passed, none found, and an error, which still opens the thread.
- Tests cover the failures: the releases cannot be listed, git gives no answer, the record is unreadable, the thread cannot be opened or resolved and is tried again, and `flai serve` is stopping.
- A test shows that a thread the operator resolved by hand is not opened again for the same tag.
- A test shows one look lists the published releases at most once.
- The tests of ADR-0158, ADR-0161, and ADR-0392 in `upgrade_test.go` still pass, with their meaning unchanged.
- The ADR is accepted, with its index row written.
- `flai test` passes on the changed files.

## Notes
