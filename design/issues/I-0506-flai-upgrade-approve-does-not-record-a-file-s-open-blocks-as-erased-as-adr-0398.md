---
id: I-0506
title: "flai upgrade approve does not record a file's open blocks as erased, as ADR-0398 §5 says it does"
class: defect
status: open
count: 2
cost: 5m
first_reported: 2026-12-20T04:52:08Z
last_reported: 2026-12-21T07:55:07Z
updated: 2027-01-02T08:59:12Z
usage:
  strategic:
    - kind: analyzer
      seconds: 63
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 9
          output: 5800
          cache_read: 662491
          cache_write: 27739
          cost: 0.8084
        - model: claude-haiku-5-5
          input: 26
          output: 8302
          cache_read: 1183320
          cache_write: 34193
          cost: 0.0658
---

# I-0506 flai upgrade approve does not record a file's open blocks as erased, as ADR-0398 §5 says it does

## Description
flai upgrade approve does not record a file's open blocks as erased, as ADR-0398 §5 says it does

## Instances

### 2026-12-20T04:52:08Z
Story: S-1020.
S-1020's T-4334 found that flai/internal/upgrade/approve.go approves a file as it is on disk but writes no decision for its open blocks, while ADR-0398 §5 says each open block is recorded erased and the approval names those blocks. The Template upgrade page and the user guide therefore say only that the file is kept as it is; a block of an approved file stays open in upgrade.status's block counts and is not listed as settled by hand in finish's summary.

### 2026-12-21T07:55:07Z
Report: design/analysis/2026-12-21-all.md.
Confirmed in the code by the analysis of 2026-12-21, with one gap beside it: the ADR's `--erase` flag and `erased` decision do not exist in the code, which calls the same act `--approve` and `approved`. ADR-0398 is accepted, so either the code takes the ADR's names or a new ADR records the code's.

## Impact
Read at e0ad3d9e6: flai/internal/upgrade/approve.go lines 226 to 233 set a file's Status, ApprovedHash, ApprovedBy, and ApprovedAt and no block's decision. ADR-0398 §5: "each open block is recorded `erased`, and the approval names those blocks", and its table names `flai upgrade block <block> --erase` and the decision `erased`. A search finds no "erase" in flai/cmd/upgrade*.go or flai/internal/upgrade outside tests; the code has the decision "approved" (flai/internal/upgrade/session.go line 53) and the flag --approve (flai/cmd/upgrade_block.go line 117).

## Remediation

Found by the analysis in [2026-12-21-all.md](../analysis/2026-12-21-all.md).

Story S-1154 remediates this issue, created from it at 2027-01-02T08:59:12Z.
