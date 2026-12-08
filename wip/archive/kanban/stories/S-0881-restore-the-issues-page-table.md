---
id: S-0881
type: story
nature: remediation
title: Restore the Issues page table
status: done
owner: alex
created: 2026-12-07T23:36:18Z
updated: 2026-12-07T23:58:38Z
transitions:
  - to: ready
    at: 2026-12-07T23:36:19Z
    by: alex
  - to: in-progress
    at: 2026-12-07T23:36:24Z
    by: agent-S-0881
  - to: review
    at: 2026-12-07T23:57:21Z
    by: agent-S-0881
  - to: done
    at: 2026-12-07T23:58:38Z
    by: orchestrator
tags: []
touches: [flaiover/src/lib/components/IssueStories.svelte, flaiover/src/lib/components/IssueStories.svelte.test.ts, flaiover/src/lib/issues.test.ts, flaiover/src/lib/issues.ts, "flaiover/src/routes/docs/[...path]/+page.svelte", flaiover/src/routes/docs/docs.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 1265
  priced_by: harness
  turns:
    - day: 2026-12-07
      ceremony: 3
      work: 28
  models:
    - model: claude-opus-5-5
      input: 134
      output: 47499
      cache_read: 7762208
      cache_write: 299548
      cost: 4.611
  strategic:
    - kind: orchestrator
      seconds: 82
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 22
          output: 298
          cache_read: 664492
          cache_write: 102198
          cost: 0.2529
        - model: claude-sonnet-5-5
          input: 4
          output: 44
          cache_read: 13734
          cache_write: 29514
          cost: 0.036
---
# S-0881 Restore the Issues page table

## Goal

The issues page used to have a table format which displayed details about time lost (on average) and in total. The table format was easier to read and used a larger font. The intent of the story allowing an operator to create stories was to *add* to the existing UI, not replace it entirely.

## Acceptance criteria
- [x] The operator can still create stories from issues as specified previously
- [x] The view presented on the Issues page is extended with check boxes in a `Create Story` column, not replaced by the review page's presentation.

## Tasks
- T-3736 Extend the Issues page's summary table with a Create Story column of checkboxes
- T-3737 Describe the Issues page's Create Story column in the design and user docs

## Notes

### Accepted by the orchestrator

- Verified: 4e80ac48990ed903a9c959b658560c9c12f4a5c5
- At: 2026-12-07T23:58:38Z

Verdict: pass at 4e80ac48990ed903a9c959b658560c9c12f4a5c5
- 1: flaiover/src/lib/components/IssueStories.svelte, flaiover/src/lib/issues.ts, flaiover/src/lib/components/IssueStories.svelte.test.ts, flaiover/src/lib/issues.test.ts
- 2: flaiover/src/lib/components/IssueStories.svelte, flaiover/src/routes/docs/[...path]/+page.svelte, flaiover/src/routes/docs/docs.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md
