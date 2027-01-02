---
id: I-0649
title: A stopped rebase can have a conflict without markers staged unsettled, and a stalled merge is handed over only once
class: defect
status: open
count: 1
first_reported: 2027-01-02T09:05:18Z
last_reported: 2027-01-02T09:05:18Z
updated: 2027-01-02T09:05:18Z
---

# I-0649 A stopped rebase can have a conflict without markers staged unsettled, and a stalled merge is handed over only once

## Description
A stopped rebase can have a conflict without markers staged unsettled, and a stalled merge is handed over only once

## Instances

### 2027-01-02T09:05:18Z
Shown by TH-1809, from reading the code and not reproduced. First, `unsettledPaths` in `flai/internal/serve/closeoutcontinue.go` looks for conflict markers, and a binary file, or one that one side deleted and the other changed, has none. flai serve then stages it when the story's agent asks for its close-out, even if the agent never looked at it, and the story's version could be lost. Second, `lookStalled` in `flai/internal/serve/mergestall.go` marks a stalled merge as asked as soon as the request is written. If that job is refused or ends without the handover, nothing asks again until flai serve restarts. The fix: name such files on the thread the agent reads and refuse one unchanged since the stop, and mark the merge only once it is handed over.

## Remediation
