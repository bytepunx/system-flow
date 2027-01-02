---
id: I-0608
title: A close-out job hands the worktree's flai and its tests flai serve's FLAI_CONFIG, so a branch's tiers run against the operator's configuration
class: defect
status: open
count: 1
cost: 5m
first_reported: 2026-12-30T14:14:38Z
last_reported: 2026-12-30T14:14:38Z
updated: 2027-01-02T08:59:49Z
---

# I-0608 A close-out job hands the worktree's flai and its tests flai serve's FLAI_CONFIG, so a branch's tiers run against the operator's configuration

## Description
A close-out job hands the worktree's flai and its tests flai serve's FLAI_CONFIG, so a branch's tiers run against the operator's configuration

## Instances

### 2026-12-30T14:14:38Z
Story: S-1097.
Found by S-1097's review, and seen in S-1097's own close-out job S-1097-20261230T141105Z: the environment of scripts/close-out.sh and of the bin/flai verify it ran held FLAI_CONFIG=~/.flai/config.json, the operator's. flai serve exports it (flai/cmd/serve.go), closeOutEnv (flai/internal/serve/verifyjob.go) does not drop it, and scripts/env.sh keeps one that is set. So flai verify and the tiers' tests read the operator's configuration, and a test that writes a configuration, or a journal beside it, could write the operator's, as I-0543 found of requests.json. The comment in scripts/close-out.sh says the opposite, that flai reads .flai-cache/config.json there. S-1097 drops it for the state job's flai.command only (ADR-0419, withoutConfig in flai/internal/serve/statejob.go); the close-out and Rebase and resolve jobs still pass it. Dropping it there needs a look at the merge-queue host action first, which flai verify reads from that configuration to decide which tiers it leaves to the queue.

## Remediation

Story S-1187 remediates this issue, created from it at 2027-01-02T08:59:49Z.
