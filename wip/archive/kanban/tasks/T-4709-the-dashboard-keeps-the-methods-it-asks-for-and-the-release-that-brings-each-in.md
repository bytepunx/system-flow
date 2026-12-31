---
id: T-4709
type: task
nature: improvement
title: The dashboard keeps the methods it asks for and the release that brings each in one table sorted by method
status: done
parent: S-1092
owner: alex
created: 2026-12-30T12:44:19Z
updated: 2026-12-30T16:16:36Z
transitions:
  - to: ready
    at: 2026-12-30T15:51:57Z
    by: agent-S-1092
  - to: in-progress
    at: 2026-12-30T15:51:58Z
    by: agent-S-1092
  - to: done
    at: 2026-12-30T16:16:36Z
    by: agent-S-1092
stream: S-1092
tags: [dashboard, cli]
touches: [flaiover/src/lib/server/agent.ts, flaiover/src/lib/server/agent.test.ts, flaiover/src/lib/server/upgrade.ts, flaiover/src/lib/server/upgrade.test.ts, flaiover/src/lib/flaineed.ts, flai/internal/hostapi/contract_test.go]
after: [T-4705]
usage:
  source: log
  seconds: 1478
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 753
      output: 8563
      cache_read: 1041586
      cache_write: 81426
      cost: 0.9798
---
# T-4709 The dashboard keeps the methods it asks for and the release that brings each in one table sorted by method

## Work

Waits for T-4705, whose second decision this builds.

`METHOD_RELEASES` in `flaiover/src/lib/server/agent.ts` is in release order, so every addition goes last, on a line with no trailing comma. `agent.ts` is in four of the five send-backs. `REQUIRED_METHODS`, above it, is grouped by hand, and `main.stash` went last there too.

- Make one table of both: one line per method, its key the method and its value the release that brings it, or empty for a method offered before the table was begun. Sort it by method. Each comment stays above the method it is about.
- Replace the three prefix rows, `assistant.`, `upgrade.`, and `merge.`, with the release on each method they stand for. `upgrade.block` keeps 1.135.0.
- Keep `REQUIRED_METHODS` exported, taken from the table's keys, so that its readers stay as they are. Remove `METHOD_RELEASES`.
- `releaseBringing` takes the last row that names a missing method today, which rests on the order. Have it answer the newest release among those of the methods missing, compared as numbers, so that 1.136.10 is newer than 1.136.9.
- `status.missing` follows the table's order, so the three methods `tooOld` names, and the first that `tooOldNeed` gives, are now the first by name. Update the tests that write the order out.
- `TestTheDashboardAsksForExactlyWhatFlaiOffers` in `contract_test.go` finds the list in the source by its name and its brackets. Point it at the table, in the same commit, so that it never passes on a list it did not find.

## Done when

- The table holds exactly the methods `REQUIRED_METHODS` held, and each method `METHOD_RELEASES` named, by name or by prefix, has the release it gave.
- A vitest fails, naming the method, when a row is out of order or a release is not three numbers. Both failures are tested on a table the test makes.
- `releaseBringing` is tested for the newest of several, for 1.136.10 against 1.136.9, for a missing method with no release beside one that has one, for only methods with no release, and for none missing.
- The Go contract test fails when the table is not found in the source, when flai lacks a method the table names, and when flai offers one it does not.
- `flai test` passes on the changed paths, the `flaiover-flai` tier among them.

## Notes
