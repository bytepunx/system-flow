---
id: I-0551
title: Every host API story appends to the same last lines of writeTables, REQUIRED_METHODS, METHOD_RELEASES, and Examples, so each acceptance sends the next one back from validate on a rebase conflict
class: efficiency
status: closed
count: 4
cost: 1h
first_reported: 2026-12-25T07:16:51Z
last_reported: 2026-12-30T05:54:35Z
updated: 2026-12-30T16:56:19Z
---

# I-0551 Every host API story appends to the same last lines of writeTables, REQUIRED_METHODS, METHOD_RELEASES, and Examples, so each acceptance sends the next one back from validate on a rebase conflict

## Description
Every host API story appends to the same last lines of writeTables, REQUIRED_METHODS, METHOD_RELEASES, and Examples, so each acceptance sends the next one back from validate on a rebase conflict

## Instances

### 2026-12-25T07:16:51Z
Story: S-1042.
S-1042 was sent back from validate (TH-1644) when S-1044 landed. Both stories had appended their entry as the last element of the same lists: `writeTables` in flai/internal/hostapi/action_spec.go, and METHOD_RELEASES in flaiover/src/lib/server/agent.ts, whose last element has no trailing comma. A rebase onto S-1043 then conflicted again in action_test.go's Examples list, forge.go, and the docs' shell list and hostapi row, and S-1041 landed during the close-out after that. Each conflict needed a hand merge, a 20-minute close-out, and a fresh check of what had landed since. S-1045 was sent back the same way (TH-1645). The E-0043 stories each add a host method, so every acceptance among them conflicts with the rest. Ways out: put each list element on its own line with a trailing comma (METHOD_RELEASES's last entry, the writeTables call list), sort the lists so that additions land apart, or have the merger resolve list-only conflicts by keeping both sides.

### 2026-12-25T23:04:24Z
Story: S-1045.
S-1045 was sent back from validate twice for this. TH-1645 came after S-1043 and S-1044 landed, with conflicts in action_spec.go, writes_test.go, and agent.ts. TH-1649 came after S-1042 landed, with conflicts in action_spec.go and agent.ts. Each time the two sides only appended a different line in the same place: writeTables' last line, the good, refused, and coveredSpecs tables, and METHOD_RELEASES' last entry, which has no trailing comma. Each fix was mechanical, keeping both, but cost a send-back, a sync, a 19-minute close-out, and another review lap. One spec per line in writeTables and a trailing comma on METHOD_RELEASES' last entry would let git merge these cleanly.

### 2026-12-28T19:22:36Z
Story: S-1046.
S-1046 was sent back from validate twice (TH-1647, TH-1652) on rebase conflicts, plus once mid-close-out when main moved during the run. Each conflict was another host API story's entry at the same last lines: the Examples list in flai/internal/actions/action_test.go (stream.open, forge.push), the constructors before Examples in action.go (PushStory), METHOD_RELEASES in flaiover/src/lib/server/agent.ts (usage.measure, forge.push, design.init), the operators guide's shell-list rows, and the one-line flai hostapi row in design/system/flai-cli.md. Each was settled by keeping both sides, and every round cost a 20-minute close-out.

### 2026-12-30T05:54:35Z
Story: S-1068.
Report: design/analysis/2026-12-30-all.md.
The analysis of 2026-12-30 (Finding 3) measures what the three recorded stories cost: rework_seconds 4,394, 4,035, and 5,347, about 3.8 hours over five send-backs. Eight of the nine conflict send-backs after S-1029 landed were made by a host flai that did not yet have ADR-0401's rule, since seven releases went unpublished (I-0587); S-1070's, on 2026-12-29T08:15Z, was made by one that did.

## Impact
flai stats rework.weeks[]: W51 sent back 0; W52 13 (conflict 9), rework_seconds 21,638; W53 13 (conflict 2), rework_seconds 88,745. Journal lane.sent_back cause=conflict: ten entries from 2026-12-24T06:41Z to 2026-12-29T08:15Z; five name flai/internal/hostapi/action_spec.go, flaiover/src/lib/server/agent.ts, flai/internal/actions/action_test.go, or flai/internal/hostapi/writes_test.go (TH-1644, TH-1645, TH-1647, TH-1649, TH-1652). items[].rework rework_seconds: S-1042 4,394, S-1045 4,035, S-1046 5,347.

- time_lost_per_cycle: 3h50m

## Remediation

Found by the analysis in [2026-12-30-all.md](../analysis/2026-12-30-all.md).

Story S-1092 remediates this issue, created from it at 2026-12-30T12:32:55Z.
Closed 2026-12-30T16:56:19Z: Fixed by S-1092 under ADR-0422: a list that several stories add to is kept so that each addition is a unit of its own. Each table of host API writes, each action's example and test, each table's test rows, and each action's expected host action is a declaration of its own (T-4706, T-4707, T-4710). The dashboard's REQUIRED_METHODS and METHOD_RELEASES are one table, METHODS, sorted by method (T-4709), and the flai hostapi row of flai-cli.md is a list with an item per method or family (T-4708). The commits are those of S-1092 with these changes; a rebase renames them, so they are found by the story's ID. TestTwoStoriesThatEachAddAHostAPIMethodRebaseWithNothingToSettle in flai/internal/hostapi/additions_test.go replays forge.push, design.init, and main.stash in pairs, and the lists in their old shape stop the same rebase (T-4711). Still possible: two methods with neighbouring names in METHODS or hostAPIWrites, two reads with nearby names in guard.HostAPIReads, and two stories that change one Go file's imports or one entry; the merger or the story's agent settles those.
