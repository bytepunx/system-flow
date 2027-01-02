---
id: T-4994
type: task
nature: remediation
title: I-0632 is closed with what ended it
status: done
parent: S-1152
owner: alex
created: 2027-01-02T10:54:09Z
updated: 2027-01-02T11:19:02Z
transitions:
  - to: ready
    at: 2027-01-02T11:18:55Z
    by: agent-S-1152
  - to: in-progress
    at: 2027-01-02T11:18:55Z
    by: agent-S-1152
  - to: done
    at: 2027-01-02T11:19:02Z
    by: agent-S-1152
stream: S-1152
tags: [issues]
touches: [design/issues/I-0632-testaskasksforachecksrun-fails-on-a-loaded-host-since-flai-serve-s-stand-in-has.md, design/issues/summary.md]
after: [T-4993]
usage:
  source: log
  seconds: 7
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 6
      output: 2093
      cache_read: 614012
      cache_write: 49080
      cost: 0.5573
---
# T-4994 I-0632 is closed with what ended it

## Work

- Close the issue with `flai issue close I-0632 --reason`. The reason names the cause, the 50ms the stand-in had to take a request its test expected an answer to. It also names the fix in both packages and the tests that hold it.
- Let the command write the issue's file and `design/issues/summary.md`; edit neither by hand.

It waits for T-4993, whose fix and tests the reason names.

## Done when

- I-0632 is closed with that reason, and `design/issues/summary.md` no longer lists it as open.
- `flai check --strict` and the markdown lint pass on the two files.

## Notes
