---
id: T-3858
type: task
nature: improvement
title: Close I-0433 with the reason naming the fix
status: done
parent: S-0912
owner: alex
created: 2026-12-09T05:06:48Z
updated: 2026-12-09T17:22:43Z
transitions:
  - to: ready
    at: 2026-12-09T17:22:33Z
    by: agent-S-0912
  - to: in-progress
    at: 2026-12-09T17:22:35Z
    by: agent-S-0912
  - to: done
    at: 2026-12-09T17:22:43Z
    by: agent-S-0912
stream: S-0912
tags: [issues]
touches: [design/issues/I-0433-a-rebase-cannot-settle-an-issue-file-whose-close-on-the-branch-meets-the.md, design/issues/summary.md]
after: [T-3850]
usage:
  source: log
  seconds: 8
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 32
      output: 822
      cache_read: 573114
      cache_write: 10047
      cost: 0.1954
---
# T-3858 Close I-0433 with the reason naming the fix

## Work

Close the issue once the fix is in. It waits for T-3850, the fix the reason names; it runs beside T-3855, with no path in common.

- Run `flai issue close I-0433 --reason "<reason>"`, the reason naming T-3850's merge of the body around an issue's instances by sections and the tests T-3847 wrote. `design/issues/summary.md` is written again by it. This close is itself the case I-0433 records: the story's next sync meets main's remediates line on the issue file and must settle it with no stop.

## Done when

- I-0433 is closed with that reason, and `design/issues/summary.md` lists it closed.
- The story's next `flai stream sync` after the close finishes with no stop on the issue file, or this task's Notes say why it did not run one.

## Notes
