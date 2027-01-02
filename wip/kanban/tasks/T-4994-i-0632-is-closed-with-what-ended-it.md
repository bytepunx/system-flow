---
id: T-4994
type: task
nature: remediation
title: I-0632 is closed with what ended it
status: backlog
parent: S-1152
owner: alex
created: 2027-01-02T10:54:09Z
updated: 2027-01-02T10:54:09Z
transitions: []
stream: S-1152
tags: [issues]
touches: [design/issues/I-0632-testaskasksforachecksrun-fails-on-a-loaded-host-since-flai-serve-s-stand-in-has.md, design/issues/summary.md]
after: [T-4993]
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
