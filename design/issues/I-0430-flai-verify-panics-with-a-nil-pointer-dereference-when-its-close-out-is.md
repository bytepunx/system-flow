---
id: I-0430
title: flai verify panics with a nil pointer dereference when its close-out is interrupted under --record-issues
class: defect
status: closed
count: 1
cost: 9m
first_reported: 2026-11-29T08:08:54Z
last_reported: 2026-11-29T08:08:54Z
updated: 2026-11-29T08:38:26Z
---

# I-0430 flai verify panics with a nil pointer dereference when its close-out is interrupted under --record-issues

## Description
flai verify panics with a nil pointer dereference when its close-out is interrupted under --record-issues

## Instances

### 2026-11-29T08:08:54Z
Transferred from the authstar project (bytepunx/authstar) at the operator's request on 2026-11-29, where it was I-0036 with draft story S-0035 and I-0044 with draft story S-0044, a duplicate. The defect is in flai, so nothing in authstar can fix it.

Cause, as authstar's planner read it in flai 1.114.9, flai/cmd/verify.go, (*app).verifyStory: line 400 sets stopped from the run's error; line 410, recorded, err = a.recordNotes(...), runs under --record-issues, which the close-out passes, and sets err to nil; line 427, case stopped:, then calls err.Error() on that nil and panics. It was line 314 at 854c06c64 and line 320 at 245623dbe. No stopped-run test exists in flai/cmd/verify_test.go.

Instances in authstar:
- 2026-11-14T18:19Z, S-0023: close-out job S-0023-20261114T181250Z at 3719d6a was cancelled 6m3s into the test tier (stopped: context canceled). flai verify printed 'verify: S-0023 stopped at test (interrupted)' and panicked with a nil pointer dereference in cmd.(*app).verifyStory at verify.go:314, called from verify.go:218.
- 2026-11-18T13:22Z, S-0027: close-out job S-0027-20261118T131916Z at e215949 was terminated while running the portcullis tier, at the second flai sent S-0028 back from review. flai verify printed 'verify: S-0027 stopped at portcullis (interrupted)' and panicked the same way.

Recommended: keep the run's error apart from recordNotes' error, so the stopped case reports the error that stopped it, and add a test that interrupts a verify run under --record-issues and expects the stopped verdict with no panic.

## Impact
Two occurrences in the authstar project, 8m and 10m; 18m per cycle is the sum of the inputs flai derived for authstar's S-0035 and S-0044

- time_lost_per_cycle: 18m

## Remediation

Story S-0861 remediates this issue, created from it at 2026-11-29T08:09:17Z.
Closed 2026-11-29T08:38:26Z: S-0861 fixed it: flai verify's verifyStory keeps recordNotes' error in a variable of its own, so under --record-issues the run's error survives for the stopped and failed cases and the stopped case reports it instead of calling Error on nil (T-3675). TestVerifyInterruptedUnderRecordIssuesReportsTheStop in flai/cmd/verify_test.go interrupts a run while a tier runs and expects the stopped verdict with no panic (T-3674).
