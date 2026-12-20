---
id: I-0506
title: "flai upgrade approve does not record a file's open blocks as erased, as ADR-0398 §5 says it does"
class: defect
status: open
count: 1
cost: 5m
first_reported: 2026-12-20T04:52:08Z
last_reported: 2026-12-20T04:52:08Z
updated: 2026-12-20T04:52:08Z
---

# I-0506 flai upgrade approve does not record a file's open blocks as erased, as ADR-0398 §5 says it does

## Description
flai upgrade approve does not record a file's open blocks as erased, as ADR-0398 §5 says it does

## Instances

### 2026-12-20T04:52:08Z
Story: S-1020.
S-1020's T-4334 found that flai/internal/upgrade/approve.go approves a file as it is on disk but writes no decision for its open blocks, while ADR-0398 §5 says each open block is recorded erased and the approval names those blocks. The Template upgrade page and the user guide therefore say only that the file is kept as it is; a block of an approved file stays open in upgrade.status's block counts and is not listed as settled by hand in finish's summary.

## Remediation
