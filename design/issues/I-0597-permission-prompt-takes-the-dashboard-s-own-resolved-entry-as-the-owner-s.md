---
id: I-0597
title: permission_prompt takes the dashboard's own Resolved. entry as the owner's refusal, though the owner replies allow after it, since the first entry after the ask is the answer
class: defect
status: open
count: 1
cost: 10m
first_reported: 2026-12-30T09:39:02Z
last_reported: 2026-12-30T09:39:02Z
updated: 2027-01-02T08:59:23Z
---

# I-0597 permission_prompt takes the dashboard's own Resolved. entry as the owner's refusal, though the owner replies allow after it, since the first entry after the ask is the answer

## Description
permission_prompt takes the dashboard's own Resolved. entry as the owner's refusal, though the owner replies allow after it, since the first entry after the ask is the answer

## Instances

### 2026-12-30T09:39:02Z
Story: S-1090.
On TH-1765 the owner resolved the thread at 09:37:56Z, which wrote the entry "Resolved.", and replied "allow" at 09:38:18Z, which opened it again as answered. The same write made again was refused with "the operator refused: Resolved.", and the thread was resolved as refused. answerOn in flai/internal/ask/ask.go returns the first entry by an answerer after the ask, and does not tell a resolve with no words from a reply, nor read the newest entry. The write had to be asked a second time on a new thread. A remedy: pass over a resolve that gives no reason, or take the owner's newest entry.

## Remediation

Story S-1164 remediates this issue, created from it at 2027-01-02T08:59:23Z.
