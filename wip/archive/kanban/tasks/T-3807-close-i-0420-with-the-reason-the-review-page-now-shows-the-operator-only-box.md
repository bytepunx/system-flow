---
id: T-3807
type: task
nature: remediation
title: Close I-0420 with the reason the review page now shows the operator-only box for the workflow file
status: done
parent: S-0898
owner: alex
created: 2026-12-09T00:32:52Z
updated: 2026-12-09T00:46:25Z
transitions:
  - to: ready
    at: 2026-12-09T00:46:15Z
    by: agent-S-0898
  - to: in-progress
    at: 2026-12-09T00:46:16Z
    by: agent-S-0898
  - to: done
    at: 2026-12-09T00:46:25Z
    by: agent-S-0898
stream: S-0898
tags: [issues]
touches: [design/issues/I-0420-the-dashboard-s-review-page-shows-operator-only-only-beside-protected-paths-so.md, design/issues/summary.md]
after: [T-3802, T-3805]
usage:
  source: log
  seconds: 9
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 5
      output: 848
      cache_read: 498508
      cache_write: 18133
      cost: 0.2617
---
# T-3807 Close I-0420 with the reason the review page now shows the operator-only box for the workflow file

## Work

In the story's worktree, run `flai issue close I-0420 --reason "<reason>"`. The reason says that the review page now draws the operator-only box whenever the preview's `operator_only` is set, lists `workflow_file` beside the protected files, and names the test that proves it in `flaiover/src/lib/components/Review.svelte.test.ts`.

It waits on T-3802 and T-3805 because the reason names what they built and the issue closes only once the fix and its documentation are in.

## Done when

- I-0420's status is closed, with that reason, and `design/issues/summary.md` no longer lists it.
- `flai check --strict` passes.

## Notes
