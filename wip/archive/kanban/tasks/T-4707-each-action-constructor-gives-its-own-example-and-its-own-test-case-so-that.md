---
id: T-4707
type: task
nature: improvement
title: Each action constructor gives its own example and its own test case, so that Examples and its tests are no shared lists
status: done
parent: S-1092
owner: alex
created: 2026-12-30T12:43:45Z
updated: 2026-12-30T16:16:17Z
transitions:
  - to: ready
    at: 2026-12-30T15:51:56Z
    by: agent-S-1092
  - to: in-progress
    at: 2026-12-30T15:51:57Z
    by: agent-S-1092
  - to: done
    at: 2026-12-30T16:16:17Z
    by: agent-S-1092
stream: S-1092
tags: [cli]
touches: [flai/internal/actions/action.go, flai/internal/actions/action_test.go]
after: [T-4705]
usage:
  source: log
  seconds: 1460
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 70
      output: 801
      cache_read: 97461
      cache_write: 7619
      cost: 0.0917
---
# T-4707 Each action constructor gives its own example and its own test case, so that Examples and its tests are no shared lists

## Work

Waits for T-4705, whose first decision this builds.

A story that adds an action constructor changes four places at their ends: the constructors above `Examples` in `flai/internal/actions/action.go`, the list in `Examples`, and in `action_test.go` the cases of `TestEachConstructorGivesItsMethodParamsLabelFollowAndQuestion` and the methods `TestExamplesHoldOneActionOfEachConstructor` wants. TH-1647 sent S-1046 back on `action_test.go`. The rebase's declaration merge (ADR-0326) settles two constructors added at one place, but not a file in which both sides also change `Examples` itself.

- Give each constructor its example in a top-level declaration beside it, and build `Examples()` from them. Keep `Examples()` exported with its signature: `contract_test.go` and `refusal_test.go` read it.
- Give each constructor's test case a top-level declaration too, or a test function of its own.
- Replace the written-out list of methods in `TestExamplesHoldOneActionOfEachConstructor` with what it stands for: read the package's source with `go/parser`, and require an example of each exported function that returns an `Action`. The constructors whose actions only a refusal carries have theirs in `RefusalExamples`.
- Leave `RefusalExamples` as it is. It is put together from a function per file already, and no thread names those files.
- `SetChangesAside`'s example names no story, for the reason the comment on `Examples` gives. Keep the reason beside the example.

## Done when

- Adding a constructor with its example and its test adds whole declarations and changes none.
- `Examples()` holds the same actions as before, with no assertion on their order.
- The test fails, naming the constructor, for one with no example and for one whose example is given twice. Both failures are tested on source the test makes.
- `flai test` passes on the changed paths, and `TestEveryActionFlaiMakesNamesAWriteTheDashboardMayCall` in `flai/internal/hostapi` passes unchanged.

## Notes
