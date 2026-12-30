---
id: I-0575
title: flai serve's validate job checks a story with the host's own flai, not the manifest's flai.command, so a host behind the tree fails every story ticked with evidence
class: blocker
status: closed
count: 2
cost: 30m
first_reported: 2026-12-29T06:21:28Z
last_reported: 2026-12-30T05:54:30Z
updated: 2026-12-30T13:59:39Z
---

# I-0575 flai serve's validate job checks a story with the host's own flai, not the manifest's flai.command, so a host behind the tree fails every story ticked with evidence

## Description
flai serve's validate job checks a story with the host's own flai, not the manifest's flai.command, so a host behind the tree fails every story ticked with evidence

## Instances

### 2026-12-29T06:21:28Z
Story: S-1065.
S-1065's close-out (scripts/close-out.sh, which runs the tree's flai through scripts/flai.sh, the manifest's flai.command) passed every step at its head. Its criteria were then ticked with evidence, as work-management.md requires. On entering validate, flai serve's state job ran `flai verify S-1065 --all --suite integration` with the host's installed flai 1.136.1, which predates S-1064's `evidence` field, and its check step failed on S-1065's own item with item.unknown-field (TH-1697). The story was sent back to in-progress. Nothing on the branch can fix it: every story whose criteria carry evidence fails the same way until the host runs a flai that knows the field (1.136.7 and 1.136.8 are tagged). Remedy options: the state job's check honours flai.command as task done's does (ADR-0201), or an outdated flai serve holds state jobs until it is upgraded rather than sending stories back.

### 2026-12-30T05:54:30Z
Story: S-1068.
Report: design/analysis/2026-12-30-all.md.
The analysis of 2026-12-30 (Finding 2) counts three stories sent back from the lane at suite:integration on 2026-12-29 by the host's flai 1.136.1, S-1057, S-1065, and S-1076, and a preflight hold of 3h31m before them on the same unknown field. The host was behind because seven releases had failed to publish (I-0587).

## Impact
Journal: the host ran flai 1.136.1 from 2026-12-24T16:37:19Z to 2026-12-29T07:30:52Z while seven release tags went unpublished (I-0587). lane.hold 2026-12-29T02:26:15Z to 05:57:56Z, 3h31m41s, on item.unknown-field for the evidence field (TH-1689). lane.sent_back cause=suite step=suite:integration: S-1057 06:20:21Z (TH-1696), S-1065 06:20:39Z (TH-1697), S-1076 06:55:28Z (TH-1701). flai stats items[].rework rework_seconds: S-1057 14,924, S-1065 43,476, S-1076 1,179.

- time_lost_per_cycle: 1h

## Remediation

Found by the analysis in [2026-12-30-all.md](../analysis/2026-12-30-all.md).

Story S-1097 remediates this issue, created from it at 2026-12-30T12:33:01Z.
Closed 2026-12-30T13:59:39Z: Fixed by S-1097 (ADR-0419): flai serve's state job runs each suite with the flai.command the story's worktree names, as the close-out and task done do, so a host behind the branch no longer judges it by its own rules. TestAStateJobRunsTheFlaiItsWorktreesManifestNames reproduces the cause and fails without the change. A project that names no flai.command still has to upgrade its host first.
