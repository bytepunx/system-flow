---
id: I-0622
title: Set the changes aside fails on a file whose deletion is staged, though git made the stash
class: defect
status: open
count: 1
cost: 5m
first_reported: 2026-12-31T14:25:29Z
last_reported: 2026-12-31T14:25:29Z
updated: 2027-01-02T08:59:55Z
---

# I-0622 Set the changes aside fails on a file whose deletion is staged, though git made the stash

## Description
Set the changes aside fails on a file whose deletion is staged, though git made the stash

## Instances

### 2026-12-31T14:25:29Z
Story: S-1096.
Found by a real-git test of S-1096. `main.stash` of three files, one of them deleted with `git rm`, answers a failure: `git stash push -- <paths>` saves the stash, then ends with `pathspec 'b.txt' did not match any files`, since neither the index nor the folder has the file any more. The dashboard says that nothing was set aside while the stash exists, so a second press makes another. A deletion that is not staged is set aside as it should be. The code is `stashMain` in `flai/internal/hostapi/maincheckout.go`, from S-1046.

## Remediation

Story S-1191 remediates this issue, created from it at 2027-01-02T08:59:55Z.
