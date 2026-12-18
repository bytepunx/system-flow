---
id: T-4278
type: task
nature: remediation
title: verify exports one function that gives a story's main paths since its last passing verify, the leave-outs, and the paths that overlap its change set
status: done
parent: S-1010
owner: alex
created: 2026-12-18T00:07:45Z
updated: 2026-12-18T01:03:11Z
transitions:
  - to: ready
    at: 2026-12-18T00:30:29Z
    by: agent-S-1010
  - to: in-progress
    at: 2026-12-18T00:30:30Z
    by: agent-S-1010
  - to: done
    at: 2026-12-18T01:03:11Z
    by: agent-S-1010
stream: S-1010
tags: [cli]
touches: [flai/internal/verify/behindmain.go, flai/internal/verify/behindmain_test.go]
usage:
  source: log
  seconds: 1961
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 19
      output: 5777
      cache_read: 1571232
      cache_write: 74405
      cost: 0.8949
---
# T-4278 verify exports one function that gives a story's main paths since its last passing verify, the leave-outs, and the paths that overlap its change set

## Work

Give `verify_behind_main` and flai serve's auto-resolve one function to share, in `flai/internal/verify/behindmain.go`, so that `lookBehind` judges main's paths exactly as the acceptance's gate does (criterion 1).

- Factor out of `behindMainOf`, `mainPathsSinceVerify`, and `overlappingMainPaths` an exported function. For a story and main's head, it returns:
  - main's paths since the story's last passing verify, read through `MainPathsSince` with `storygit.FlaiFolders`, so `wip/`, `design/digest/`, `design/analysis/`, and `design/issues/` are left out unless the branch changes them (ADR-0342 §4);
  - the paths among them that overlap the change set by ADR-0303's rule;
  - the tiers those paths send back.
- Let it also report which of main's paths are among the paths the story's branch changes now (`ChangedPaths`), so that serve can ask when a rebase could stop.
- `BehindMainWhen` keeps its answer and blockers, and calls the new function rather than a copy. With no passing report, or a report with no `Paths`, the function behaves as the gate does today: no blocker without a report, and every path counts for a report without paths (ADR-0303 §1).
- Add tests in `behindmain_test.go`. Main gaining only a digest entry, only an issue file, or only a Go package the change set neither holds nor imports overlaps nothing. A path in the change set overlaps and selects its tiers.

This task waits for no other: it is the first layer.

## Done when

- One exported function in `flai/internal/verify/behindmain.go` gives main's paths, the overlapping paths, and the tiers they send back, and `BehindMainWhen` uses it.
- `behindmain_test.go` covers the digest-only, issue-only, unrelated-package, and overlapping cases, and the existing gate tests pass unchanged.
- `flai test flai/internal/verify/behindmain.go flai/internal/verify/behindmain_test.go` passes.

## Notes
