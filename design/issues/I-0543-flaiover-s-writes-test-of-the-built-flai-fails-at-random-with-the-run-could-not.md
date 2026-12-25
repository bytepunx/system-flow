---
id: I-0543
title: "flaiover's writes test of the built flai fails at random with \"the run could not be recorded before acting\""
class: defect
status: open
count: 1
cost: 5m
first_reported: 2026-12-25T01:53:52Z
last_reported: 2026-12-25T01:53:52Z
updated: 2026-12-25T01:53:52Z
---

# I-0543 flaiover's writes test of the built flai fails at random with "the run could not be recorded before acting"

## Description
flaiover's writes test of the built flai fails at random with "the run could not be recorded before acting"

## Instances

### 2026-12-25T01:53:52Z
Story: S-1045.
S-1045's T-4446 ran flai test on its hostapi paths. The flaiover-flai tier failed in flaiover/src/lib/server/writes.test.ts:65, "refuses an invalid move with the rule text as a 400". item.move answered "the run could not be recorded before acting, so it was not done" (writes_methods.go:233) in place of the rule's 400. The same tier's command passed, 120 of 120, when run again at once with no change. So the run record write that S-1031 added fails at random in the temp project. It may be a race between the tests' parallel writes.

## Remediation
