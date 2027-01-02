---
id: I-0645
title: A send-back of a story with harness none tells the operator to run flai story start, with no button and no row in the shell list
class: defect
status: open
count: 1
first_reported: 2027-01-02T09:05:07Z
last_reported: 2027-01-02T09:05:07Z
updated: 2027-01-02T09:05:07Z
---

# I-0645 A send-back of a story with harness none tells the operator to run flai story start, with no button and no row in the shell list

## Description
A send-back of a story with harness none tells the operator to run flai story start, with no button and no row in the shell list

## Instances

### 2027-01-02T09:05:07Z
Shown by TH-1731. `ElsewhereRefusal` in `flai/internal/harness/harness.go` says to start the story yourself with `flai story start`, and since S-1073 that reason stands on the send-back's thread. ADR-0402 asks for a button on such a step, or a row in the list of what the operator still does in a shell, in `docs/operators/index.md`. There is neither, and the test of operator texts does not read `flai/internal/harness`. It happens only when a story whose harness is none is sent back over a conflict the merger could not take. The fix: a row in the shell list, since such an agent runs where flai cannot start it, and the test reading that package.

## Remediation
