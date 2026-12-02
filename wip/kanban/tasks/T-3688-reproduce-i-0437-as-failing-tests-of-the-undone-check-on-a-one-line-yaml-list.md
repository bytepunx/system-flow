---
id: T-3688
type: task
nature: remediation
title: Reproduce I-0437 as failing tests of the undone check on a one-line YAML list
status: done
parent: S-0865
owner: alex
created: 2026-12-02T19:28:48Z
updated: 2026-12-02T20:01:14Z
transitions:
  - to: ready
    at: 2026-12-02T19:30:41Z
    by: system-flow
  - to: in-progress
    at: 2026-12-02T19:30:41Z
    by: system-flow
  - to: done
    at: 2026-12-02T20:01:14Z
    by: agent-S-0865
stream: S-0865
tags: [flai, sync, tests]
touches: [flai/internal/storygit/undone_test.go, flai/internal/storygit/sync_test.go]
usage:
  source: log
  seconds: 1833
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 37
      output: 10509
      cache_read: 2630867
      cache_write: 164477
      cost: 1.7237
  strategic:
    - kind: orchestrator
      seconds: 4
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 1
          output: 7
          cache_read: 39968
          cache_write: 1011
          cost: 0.0133
---
# T-3688 Reproduce I-0437 as failing tests of the undone check on a one-line YAML list

## Work

Write the tests that show I-0437 before anything is fixed. It waits for no task.

- In `flai/internal/storygit/undone_test.go`, beside `TestNotKeptLeavesMainsLinesABranchLineExtends`, call `notKept` on `system-flow.yaml` with main's line `paths: [a.sh, b.sh, c.sh]` and the branch's `paths: [a.sh, b.sh, c.sh, d.sh, e.sh]`, each indented as a tier's key is, as authstar's S-0064 and S-0065 had them. Assert that it returns nothing. Add the cases that must stay undone: the branch's line drops one of main's elements, the branch's line is main's commented out with `#`, the branch's line is under another key, and the branch's line restores a line main removed.
- In `flai/internal/storygit/sync_test.go`, beside `TestSyncFindsNothingUndoneWhenAResolvedStopKeepsMainsMarkdownRowsWords`, build the stop: main and the branch each append to one flow list written on one line in `system-flow.yaml`. Resolve it with main's elements and then the branch's, and assert that the resumed sync reports nothing undone and writes no record. Resolved with the branch's elements alone, the path is still undone and recorded.
- Mark each test that fails today with `t.Skip` naming I-0437, so the package stays green until the fix. The task that fixes it removes the skip.

## Done when

- The tests exist and fail without their skip for the reason I-0437 names.
- `go test ./internal/storygit/` passes with the skips.

## Notes
