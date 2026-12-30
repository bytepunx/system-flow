---
id: T-4736
type: task
nature: remediation
title: I-0575 is closed with what fixed it, and I-0574, its duplicate, with it
status: done
parent: S-1097
owner: alex
created: 2026-12-30T13:12:44Z
updated: 2026-12-30T14:00:53Z
transitions:
  - to: ready
    at: 2026-12-30T13:59:18Z
    by: system-flow
  - to: in-progress
    at: 2026-12-30T13:59:19Z
    by: system-flow
  - to: done
    at: 2026-12-30T14:00:53Z
    by: agent-S-1097
stream: S-1097
tags: [cli]
touches: [design/issues/I-0575-flai-serve-s-validate-job-checks-a-story-with-the-host-s-own-flai-not-the.md, design/issues/I-0574-the-validating-lane-s-state-job-checks-a-story-with-flai-serve-s-own-flai-older.md, design/issues/summary.md]
after: [T-4734]
usage:
  source: log
  seconds: 94
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 424
      output: 2133
      cache_read: 341940
      cache_write: 23633
      cost: 0.3018
---
# T-4736 I-0575 is closed with what fixed it, and I-0574, its duplicate, with it

## Work

Waits for T-4734, whose fix and ADR the reasons name.

- Close I-0575 with `flai issue close I-0575 --reason`, naming the ADR and the test that reproduces the cause.
- Close I-0574 the same way, naming I-0575 as the same cause. It records S-1057's send-back of the same morning, and no story links it. Leave it open if the answer on the plan's thread says so.
- Leave I-0561 to S-1099. Its second instance, S-1076's send-back, has this cause, but its first, a field written before other branches know it, does not.

## Done when

- I-0575 is closed, with a reason that says what fixed it.
- I-0574 is closed as the same cause, or the narrative says why it stays open.
- `design/issues/summary.md` agrees with the issues, as `flai check --strict` finds.

## Notes
