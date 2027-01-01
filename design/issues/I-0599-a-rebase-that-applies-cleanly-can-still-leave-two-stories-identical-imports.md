---
id: I-0599
title: A rebase that applies cleanly can still leave two stories' identical imports duplicated, which only the close-out's svelte-check finds
class: efficiency
status: closed
count: 1
cost: 20m
first_reported: 2026-12-30T11:22:07Z
last_reported: 2026-12-30T11:22:07Z
updated: 2027-01-01T19:56:30Z
---

# I-0599 A rebase that applies cleanly can still leave two stories' identical imports duplicated, which only the close-out's svelte-check finds

## Description
A rebase that applies cleanly can still leave two stories' identical imports duplicated, which only the close-out's svelte-check finds

## Instances

### 2026-12-30T11:22:07Z
Story: S-1053.
S-1053 and S-1082 each added `import IdLink from './IdLink.svelte';` to Review.svelte, on different lines. Every trial merge flai stream sync ran said the two merge cleanly. The close-out's rebase onto main after S-1082's acceptance was clean too. It left both imports, and svelte-check failed with "Duplicate identifier 'IdLink'" after a 14-minute close-out round. A second close-out followed the one-line fix. No step before the full flaiover tier checks a rebased branch for a duplicate import.

## Remediation

Story S-1111 remediates this issue, created from it at 2026-12-30T15:05:26Z.
Closed 2027-01-01T19:56:30Z: S-1111: after every clean rebase, flai stream sync, flai accept, and the merge queue's batch take out the branch's copy of an import that main and the branch both added with the same text, and commit it on the branch (ADR-0437). TestSyncTakesOutTheImportMainAddedToo reproduces the S-1053 case.
