---
id: I-0598
title: The close-out runs TestNoSourceFileIsOver2000Lines only when the branch changes flai/internal/check, so a file grown past 2,000 lines is found only in the validating lane
class: efficiency
status: closed
count: 2
cost: 23m
first_reported: 2026-12-30T10:18:16Z
last_reported: 2026-12-31T04:56:36Z
updated: 2026-12-31T06:27:35Z
---

# I-0598 The close-out runs TestNoSourceFileIsOver2000Lines only when the branch changes flai/internal/check, so a file grown past 2,000 lines is found only in the validating lane

## Description
The close-out runs TestNoSourceFileIsOver2000Lines only when the branch changes flai/internal/check, so a file grown past 2,000 lines is found only in the validating lane

## Instances

### 2026-12-30T10:18:16Z
Story: S-1089.
S-1089: the branch took flai/internal/verify/story.go from under 2,000 lines to 2,032. The test that forbids it reads every Go file under flai but sits in the package flai/internal/check, and the go-test tier runs the packages the branch changed, so every close-out after the file passed 2,000 lines passed too. The lane's integration suite found it after 7m30s and sent the story back (TH-1767), which costs a fix, a close-out, a review, and a second lane run. Fix: run the guard for any change to a Go file under flai, for instance as a small tier of its own or as a finding of flai check.

### 2026-12-31T04:56:36Z
Story: S-1101.
S-1101: the branch took flai/internal/serve/kluster.go from under 2,000 lines to 2,007. Three close-outs passed, since none ran the package flai/internal/check. The lane's integration suite found it after 4m32s and sent the story back from validate (TH-1797), for a split of the file, a close-out, a review, and a second lane run.

## Remediation

Story S-1106 remediates this issue, created from it at 2026-12-30T15:04:57Z.
Closed 2026-12-31T06:27:35Z: The source-size test tier in system-flow.yaml (S-1106) runs TestNoSourceFileIsOver2000Lines for any changed Go file under flai/ that the guard reads, in flai test and in every close-out, before go-test. A file grown past 2,000 lines now stops the close-out and is named there, not first in the validating lane.
