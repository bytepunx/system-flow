---
id: T-4632
type: task
nature: remediation
title: I-0543 is closed, and I-0544 with it when its tests pass at once
status: done
parent: S-1080
owner: alex
created: 2026-12-29T17:32:40Z
updated: 2026-12-29T23:12:45Z
transitions:
  - to: ready
    at: 2026-12-29T23:02:03Z
    by: agent-S-1080
  - to: in-progress
    at: 2026-12-29T23:12:41Z
    by: system-flow
  - to: done
    at: 2026-12-29T23:12:45Z
    by: agent-S-1080
stream: S-1080
tags: [dashboard]
touches: [design/issues/I-0543-flaiover-s-writes-test-of-the-built-flai-fails-at-random-with-the-run-could-not.md, design/issues/I-0544-flaiover-s-whole-suite-close-out-fails-at-random-in-save-test-ts-with-500-where.md, design/issues/summary.md]
after: [T-4631]
usage:
  source: log
  seconds: 4
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 19
      output: 433
      cache_read: 283291
      cache_write: 4046
      cost: 0.0978
---
# T-4632 I-0543 is closed, and I-0544 with it when its tests pass at once

## Work

- Close I-0543 with `flai issue close I-0543 --reason`. The reason names S-1079's two fixes, the tests' own configuration and the lock with a temporary file for each write, and the test T-4631 added.
- Read I-0543 and I-0544 first. When S-1079 has closed one already, leave it as it is and say so in the narrative.
- I-0544 is the same symptom seen in `save.test.ts` and `designer.test.ts`. It gives the cause as possibly the same, and I-0543's second instance says the cause covers it. Read what T-4626 of S-1079 recorded of its runs at the same time. When every run passed both files, close I-0544 with that as its reason. When one did not, leave I-0544 open and add the failure to it with `flai issue bump`.

It waits for T-4631, since the reason names the test and what it showed.

## Done when

- I-0543 is closed with a reason that says what fixed it, and `design/issues/summary.md` no longer lists it as open.
- I-0544 is closed on the recorded runs, or open with the failure that kept it so.
- `flai check --strict` is clean for the story.

## Notes
