---
id: I-0621
title: Git clean-up after a step flai could not finish, and a push of main outside a publish, are done only in a shell
class: efficiency
status: open
count: 1
first_reported: 2026-12-31T14:25:29Z
last_reported: 2026-12-31T14:25:29Z
updated: 2027-01-02T09:00:50Z
---

# I-0621 Git clean-up after a step flai could not finish, and a push of main outside a publish, are done only in a shell

## Description
Git clean-up after a step flai could not finish, and a push of main outside a publish, are done only in a shell

## Instances

### 2026-12-31T14:25:29Z
Story: S-1096.
What S-1096 leaves in a shell of the steps I-0490 records, each a gap under ADR-0385 § 5. A merge of the remote's commits that conflicts: Take the remote's commits changes nothing and names the files, and the operator runs `git merge`. A stash that conflicts with what was committed since: Restore the changes changes nothing, and the operator runs `git stash apply`, or `git show <stash>^3:<file>` for a file the stash holds as new and that was committed since. A push of main outside a publish: the first push to an empty remote, and `git push origin main` before a change to pull-request acceptance. The rows of the inventory in `design/system/flaiover-dashboard.md` that are clean-up after flai could not finish a step of its own: B7, B119, B144, B145, B150, B157, B158, and B166.

## Remediation

Story S-1228 remediates this issue, created from it at 2027-01-02T09:00:50Z.
