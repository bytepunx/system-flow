---
id: T-4171
type: task
nature: improvement
title: Close I-0496 with the reason that the dashboard now files, bumps, and closes issues
status: done
parent: S-0982
owner: alex
created: 2026-12-17T08:31:23Z
updated: 2026-12-17T14:54:51Z
transitions:
  - to: ready
    at: 2026-12-17T14:54:45Z
    by: agent-S-0982
  - to: in-progress
    at: 2026-12-17T14:54:45Z
    by: agent-S-0982
  - to: done
    at: 2026-12-17T14:54:51Z
    by: agent-S-0982
stream: S-0982
tags: [dashboard]
touches: [design/issues/I-0496-the-operator-records-an-issue-or-another-occurrence-of-one-only-in-a-shell-with.md, design/issues/summary.md]
after: [T-4166]
usage:
  source: log
  seconds: 6
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 14
      output: 3807
      cache_read: 923482
      cache_write: 28461
      cost: 0.4478
---
# T-4171 Close I-0496 with the reason that the dashboard now files, bumps, and closes issues

## Work

In the story's worktree, close I-0496 with `flai issue close I-0496 --reason "<reason>" --commit`. The reason names S-0982 and what it built: the Issues page's Report an issue form, and the actions on an issue's own page that record another occurrence or close it, through `POST /api/issues`, `/bump`, and `/close`. flai writes the issue and `design/issues/summary.md` again.

It waits for T-4166, which takes the step off the operators guide's shell list. The issue closes once nothing in the story still names it as a gap.

## Done when

- `flai issue list` shows I-0496 closed, with the reason above.
- `design/issues/summary.md` no longer lists I-0496 as open.

## Notes
