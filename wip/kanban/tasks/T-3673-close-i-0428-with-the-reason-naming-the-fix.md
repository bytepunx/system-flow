---
id: T-3673
type: task
nature: improvement
title: Close I-0428 with the reason naming the fix
status: backlog
parent: S-0860
owner: alex
created: 2026-11-29T08:00:43Z
updated: 2026-11-29T08:00:43Z
transitions: []
stream: S-0860
tags: [issues]
touches: [design/issues/I-0428-flai-stream-sync-flags-a-rebased-issue-bump-as-undoing-main-s-change-because.md, design/issues/summary.md]
after: [T-3670, T-3671]
---
# T-3673 Close I-0428 with the reason naming the fix

## Work

Close the issue once the fix is in. It waits for T-3670 and T-3671, the fix the reason names; it runs beside T-3672, with no path in common.

- Run `flai issue close I-0428 --reason "<reason>"`, the reason naming T-3670's merge of `first_reported`, T-3671's undone rule for an issue file's tally lines, and the tests T-3669 wrote. `design/issues/summary.md` is written again by it.

## Done when

- I-0428 is closed with that reason, and `design/issues/summary.md` lists it closed.

## Notes
