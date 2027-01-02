---
id: I-0550
title: The dashboard keeps showing the old lanes after design/workflows/board.md changes, even on a reload
class: defect
status: open
count: 1
first_reported: 2026-12-25T05:14:39Z
last_reported: 2026-12-25T05:14:39Z
updated: 2027-01-02T09:00:35Z
---

# I-0550 The dashboard keeps showing the old lanes after design/workflows/board.md changes, even on a reload

## Description
The dashboard keeps showing the old lanes after design/workflows/board.md changes, even on a reload

## Instances

### 2026-12-25T05:14:39Z
Project: spotter.
Met on spotter with flaiover 0.77.1 after the validate lane was added to design/workflows/board.md. flai board and flai hostapi board.get gave the lane at once, but the board page did not show it after reloads. READS in flaiover/src/lib/server/repo.ts keeps the board's answer until a change of kind item, and the workflow file is a document, so its change never clears the answer. The table is the same at system-flow's head on 2026-12-25. Rewriting system-flow.yaml with the same contents cleared it: an open page asked for the board again a second later. Proposed fix: a change to the workflow file forgets the board and every other answer read from the workflow, with a test.

## Remediation

Story S-1217 remediates this issue, created from it at 2027-01-02T09:00:35Z.
