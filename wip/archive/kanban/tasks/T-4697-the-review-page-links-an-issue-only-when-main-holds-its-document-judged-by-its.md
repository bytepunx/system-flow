---
id: T-4697
type: task
nature: feature
title: The review page links an issue only when main holds its document, judged by its path
status: done
parent: S-1053
owner: alex
created: 2026-12-30T10:29:48Z
updated: 2026-12-30T10:36:09Z
transitions:
  - to: ready
    at: 2026-12-30T10:29:53Z
    by: agent-S-1053
  - to: in-progress
    at: 2026-12-30T10:29:58Z
    by: agent-S-1053
  - to: done
    at: 2026-12-30T10:36:09Z
    by: agent-S-1053
stream: S-1053
tags: [dashboard]
touches: [flaiover/src/lib/issues.ts, flaiover/src/lib/issues.test.ts, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts]
after: [T-4474]
usage:
  source: log
  seconds: 371
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 66
      output: 4314
      cache_read: 1573284
      cache_write: 23686
      cost: 0.5669
---
# T-4697 The review page links an issue only when main holds its document, judged by its path

## Work

Criteria 4 and 7, as the operator confirmed on TH-1735 (change 2). It waits for T-4474, which changed `Review.svelte` first and left the branch-only issues as they were.

- `IssueRow` in `lib/issues.ts` says whether main holds the issue, judged by its document's path, not its ID alone, since a branch may reuse an ID main holds for another issue.
- `Review.svelte` links only those rows, in the release plan and in its Issues list, and draws the rest as text. That list links every row today, branch-only ones included, to a page that is not found. The local set of main's documents T-4474 added gives way to the row's flag.
- `IssueStories.svelte` already leaves an issue on a story's branch as text and links its story (T-4474), so it does not change.

## Done when

- `issues.test.ts` covers an issue on main beside one only on a branch, and a branch issue whose ID main holds for another issue.
- `Review.svelte.test.ts` finds a link for a main issue and none for a branch-only one, in the Issues list and in the release plan.
- `flai test` on the changed paths passes.

## Notes

Written by agent-S-1053 on 2026-12-30 from planner-S-1053's proposal on TH-1735, with the orchestrator's two additions, once the operator confirmed it.
