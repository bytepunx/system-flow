---
id: T-4094
type: task
nature: improvement
title: Move the Committed with acceptance list to its own section at the end of the review page
status: done
parent: S-0967
owner: alex
created: 2026-12-14T20:42:21Z
updated: 2026-12-14T23:04:11Z
transitions:
  - to: ready
    at: 2026-12-14T23:01:03Z
    by: agent-S-0967
  - to: in-progress
    at: 2026-12-14T23:01:03Z
    by: agent-S-0967
  - to: done
    at: 2026-12-14T23:04:11Z
    by: agent-S-0967
stream: S-0967
tags: [dashboard]
touches: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts]
usage:
  source: log
  seconds: 188
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 27
      output: 5064
      cache_read: 2046756
      cache_write: 85980
      cost: 1.1584
  strategic:
    - kind: orchestrator
      seconds: 7
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 1
          output: 11
          cache_read: 32601
          cache_write: 820
          cost: 0.0118
---
# T-4094 Move the Committed with acceptance list to its own section at the end of the review page

## Work

In `flaiover/src/lib/components/Review.svelte`, take the preview's `shared_uncommitted` list out of the Acceptance block (`data-testid="shared-uncommitted"`). Give it a section of its own, `id="review-committed"`, headed "Committed with acceptance". Render it last in the `sections` snippet, after Verification, while `acceptShown` holds and the list has paths. Lay it out as the other sections are: bordered, with the paths in a monospace list.

Add its entry, `{ id: 'review-committed', label: 'Committed with acceptance', mode: 'scroll' }`, last in `sidebarEntries`, under the same condition.

In the Acceptance block, put one muted line in the list's place: how many files the acceptance commits, linking to `#review-committed`. Keep "Left as they are" in the block, since its files can refuse the acceptance (`dirty_main`).

In `flaiover/src/lib/components/Review.svelte.test.ts`, change the `shared-uncommitted` test to find the list in the new section, outside `review-accept`, with the count line in the block. Extend the sidebar tests (S-0461) with the new last entry, shown only while there are paths.

Waits for no task.

## Done when

- The paths are listed in `#review-committed`, the last section of the page, and not in the Acceptance block.
- The block shows the count line linking to that section.
- The sidebar's last entry is "Committed with acceptance", and it is absent when there are no paths.
- `flai test` passes on the two files.

## Notes
