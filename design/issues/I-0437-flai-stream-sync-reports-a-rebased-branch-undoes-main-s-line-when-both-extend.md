---
id: I-0437
title: flai stream sync reports a rebased branch undoes main's line when both extend the same one-line list in system-flow.yaml and the branch keeps every entry of main's
class: defect
status: closed
count: 1
cost: 20m
first_reported: 2026-12-02T19:25:52Z
last_reported: 2026-12-02T19:25:52Z
updated: 2026-12-02T20:19:41Z
---

# I-0437 flai stream sync reports a rebased branch undoes main's line when both extend the same one-line list in system-flow.yaml and the branch keeps every entry of main's

## Description
flai stream sync reports a rebased branch undoes main's line when both extend the same one-line list in system-flow.yaml and the branch keeps every entry of main's

## Instances

### 2026-12-02T19:25:52Z
Reported from the authstar project (bytepunx/authstar), flai 1.115.6, at the operator's request on 2026-12-02.

What happened: S-0064 was accepted into authstar's main and added three entries to the scripts tier's paths in system-flow.yaml, a YAML flow list written on one line (tests[0].paths). S-0065 had left main at 4fb275a5, before that, and its own commit b48b74b8 appends scripts/release-image.sh and scripts/release-image.test.sh to the same line. After the sync at 2026-12-02T19:08:10Z the branch's line holds every entry main's line holds, in the same order, plus its own two at the end. The sync still recorded system-flow.yaml in .flai-cache/undone/S-0065.json, and flai accept S-0065 --dry-run blocks with: story/S-0065 undoes the main branch's change to system-flow.yaml, removing 1 line main added since the branch left it.

Why: FindUndone compares by position (ADR-0309), and the branch does replace the line main added. notKept would keep it, since the branch's added line holds every word of main's, but mayKeep allows that only for a .md file (ADR-0297): storygit/undone.go says every line of a file that is not markdown is undone as the position compare found it, because a line that keeps every word, such as one commented out, can still undo main's change.

Neither answer the blocker offers is right here. flai stream restore S-0065 --path system-flow.yaml commits main's version of the whole file, which drops the two paths the story added, so its own test no longer selects the scripts tier. --keep-removal needs the operator to write a reason for a removal that is none. Rebase and resolve cannot clear it: the branch is already on main, so the job passes in seconds and the blocker stays.

Recommended: for the manifest, which flai parses and owns, judge by its parsed value and not its text: main's line is kept when every entry main added to a list is still in the branch's version of that list. More generally, for a YAML or JSON flow sequence on one line, treat main's line as kept when the branch's replacement holds every element of it and the line is not commented out, which is the case ADR-0297 left out for non-markdown files. A sync test should reproduce it: main and the branch each append to one flow list on one line, the rebase is resolved keeping both, and the sync records no undone path.

## Impact
One occurrence in the authstar project on 2026-12-02 (S-0065), about 20m of the operator's time on the review page and in a shell before the cause was found; every story that adds a script to a test tier's paths after another story did meets it, and authstar's E-0007 has several such stories queued

- time_lost_per_cycle: 20m

## Remediation

Story S-0865 remediates this issue, created from it at 2026-12-02T19:26:11Z.
Closed 2026-12-02T20:19:41Z: S-0865 fixed it. In a .yaml, .yml, or .json file, the undone check's notKept (flai/internal/storygit/undone.go, T-3689) keeps a line of main's that is a flow sequence on one line when a line the branch adds has the same text before its [ and every element of main's. So a branch that extends main's one-line list, such as a test tier's paths in system-flow.yaml, is no longer recorded as undoing main's change, and a path recorded before the fix drops out at its next read. T-3688's tests reproduce the authstar case in undone_test.go and sync_test.go.
