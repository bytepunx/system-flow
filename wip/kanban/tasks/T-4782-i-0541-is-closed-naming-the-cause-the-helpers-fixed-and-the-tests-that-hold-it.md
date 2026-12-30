---
id: T-4782
type: task
nature: remediation
title: I-0541 is closed, naming the cause, the helpers fixed, and the tests that hold it
status: backlog
parent: S-1110
owner: alex
created: 2026-12-30T15:35:15Z
updated: 2026-12-30T15:35:15Z
transitions: []
stream: S-1110
tags: [tests]
touches: [design/issues/I-0541-testchecksrunjobwaitsforafailingrun-panics-when-servekluster-s-goroutine.md, design/issues/summary.md]
after: [T-4780, T-4781]
---
# T-4782 I-0541 is closed, naming the cause, the helpers fixed, and the tests that hold it

## Work

Waits for T-4780 and T-4781, whose fix and tests the reason names.

Close the issue with `flai issue close I-0541 --reason`, which writes the issue's file and `design/issues/summary.md`. The reason names the cause, a write whose folder sync outlived its test, the six helpers that now end with their test, the tests that hold it, and I-0508 as the same race fixed before.

## Done when

- [ ] I-0541 is closed, with a reason naming the cause, the fix, and the tests
- [ ] `design/issues/summary.md` no longer lists I-0541
- [ ] `flai check --strict` is clean for the story

## Notes
