---
id: I-0527
title: flai's move with a reason appends its note straight after the item's last line, so Notes that end in a table fail MD058 and Notes that end in a paragraph fail MD032
class: defect
status: open
count: 1
cost: 10m
first_reported: 2026-12-24T06:05:27Z
last_reported: 2026-12-24T06:05:27Z
updated: 2027-01-02T08:59:14Z
---

# I-0527 flai's move with a reason appends its note straight after the item's last line, so Notes that end in a table fail MD058 and Notes that end in a paragraph fail MD032

## Description
flai's move with a reason appends its note straight after the item's last line, so Notes that end in a table fail MD058 and Notes that end in a paragraph fail MD032

## Instances

### 2026-12-24T06:05:27Z
Project: authstar.
Met in authstar as its I-0107 (S-0102, S-0105), transferred here by authstar's S-0126 with the operator's leave (authstar TH-0296). flai serve sent authstar's S-0102 back from review on TH-0246 and appended '- 2026-12-16T03:20:09Z: moved to in-progress: ...' to the story's Notes directly under its Figures table, with no blank line. The story file reached authstar's main (cfd0a123), and its markdown tier then failed MD058 (blanks-around-tables) on that file, stopping every story's close-out there until the line was fixed with flai edit S-0102 --body-stdin --autocommit (accea9d6), adding the blank line. S-0105's close-out met the same finding on main before S-0102 was accepted. Cause: Repo.Move in flai/internal/workitem/rules.go writes a move's reason with appendNote, which trims the body's trailing newlines and adds the line straight after the body's last line. After a table that is MD058; after a paragraph the line is a list with no blank line before it, MD032. Every move with a reason does it: a send-back from review, a cancellation, a move back to the backlog. Still so in flai 1.135.3 (65b8f9dec) and on system-flow's main at 3e8c096c3. Proposed fix: put a blank line before the note unless the body already ends in a move note, and test it in rules_test.go with Notes that end in a table, in a paragraph, and in an earlier move note. Workaround until it ships: add the blank line with flai edit S-nnnn --body-stdin --autocommit.

## Remediation

Story S-1156 remediates this issue, created from it at 2027-01-02T08:59:14Z.
