---
id: I-0642
title: The preference tests pass only for a user named alex, so no flai release since 1.140.0 is published
class: defect
status: open
count: 2
first_reported: 2027-01-02T09:04:45Z
last_reported: 2027-01-02T09:04:56Z
updated: 2027-01-02T09:05:33Z
---

# I-0642 The preference tests pass only for a user named alex, so no flai release since 1.140.0 is published

## Description
The preference tests pass only for a user named alex, so no flai release since 1.140.0 is published

## Instances

### 2027-01-02T09:04:45Z
Shown by TH-1857. `TestPreferenceListsAddsAndStrikes` in `flai/cmd/preference_test.go` expects the operating system account to be called alex, which flai reads in `currentUser` in `flai/internal/config/config.go`. GitHub runs the tests as another account, so the Go tests step of `release-flai.yml` fails and nothing is published. `TestTheGuidesWayToAddAndStrikeAPreference` failed with it in the runs for 1.141.0, 1.142.0, and 1.142.1, and no longer does in those from 1.143.0 on. The fix: the test sets the name itself, or compares with the name flai reports.

The run for 1.144.2 failed on a second test too, `TestARunningTurnIsFoundByItsCredential` in `flai/internal/serve/assistant_test.go`. It read the conversation before its turn was recorded, which looks like a fault of timing in the test and was not confirmed. It needs a fix in the same change, or it can stop the next release. TH-1857 names a third, `TestGuardHoldsTheDelegateToTheMainCheckoutsFile` on macOS, which stops no release and whose cause nobody has looked for.

### 2027-01-02T09:04:56Z
Shown by TH-1853: eight flai releases, 1.141.0 to 1.144.2, have a tag and are not published, and the host stays on 1.140.0. Repeating a run does not help, since the cause is in the code. The next release that carries the fix publishes them all.

## Remediation

Story S-1235 remediates this issue, created from it at 2027-01-02T09:05:33Z.
