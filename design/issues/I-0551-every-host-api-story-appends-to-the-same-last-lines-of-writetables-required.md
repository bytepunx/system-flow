---
id: I-0551
title: Every host API story appends to the same last lines of writeTables, REQUIRED_METHODS, METHOD_RELEASES, and Examples, so each acceptance sends the next one back from validate on a rebase conflict
class: efficiency
status: open
count: 1
cost: 1h30m
first_reported: 2026-12-25T07:16:51Z
last_reported: 2026-12-25T07:16:51Z
updated: 2026-12-25T07:16:51Z
---

# I-0551 Every host API story appends to the same last lines of writeTables, REQUIRED_METHODS, METHOD_RELEASES, and Examples, so each acceptance sends the next one back from validate on a rebase conflict

## Description
Every host API story appends to the same last lines of writeTables, REQUIRED_METHODS, METHOD_RELEASES, and Examples, so each acceptance sends the next one back from validate on a rebase conflict

## Instances

### 2026-12-25T07:16:51Z
Story: S-1042.
S-1042 was sent back from validate (TH-1644) when S-1044 landed. Both stories had appended their entry as the last element of the same lists: `writeTables` in flai/internal/hostapi/action_spec.go, and METHOD_RELEASES in flaiover/src/lib/server/agent.ts, whose last element has no trailing comma. A rebase onto S-1043 then conflicted again in action_test.go's Examples list, forge.go, and the docs' shell list and hostapi row, and S-1041 landed during the close-out after that. Each conflict needed a hand merge, a 20-minute close-out, and a fresh check of what had landed since. S-1045 was sent back the same way (TH-1645). The E-0043 stories each add a host method, so every acceptance among them conflicts with the rest. Ways out: put each list element on its own line with a trailing comma (METHOD_RELEASES's last entry, the writeTables call list), sort the lists so that additions land apart, or have the merger resolve list-only conflicts by keeping both sides.

## Remediation
