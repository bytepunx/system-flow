---
id: I-0575
title: flai serve's validate job checks a story with the host's own flai, not the manifest's flai.command, so a host behind the tree fails every story ticked with evidence
class: blocker
status: open
count: 1
cost: 30m
first_reported: 2026-12-29T06:21:28Z
last_reported: 2026-12-29T06:21:28Z
updated: 2026-12-29T06:21:28Z
---

# I-0575 flai serve's validate job checks a story with the host's own flai, not the manifest's flai.command, so a host behind the tree fails every story ticked with evidence

## Description
flai serve's validate job checks a story with the host's own flai, not the manifest's flai.command, so a host behind the tree fails every story ticked with evidence

## Instances

### 2026-12-29T06:21:28Z
Story: S-1065.
S-1065's close-out (scripts/close-out.sh, which runs the tree's flai through scripts/flai.sh, the manifest's flai.command) passed every step at its head. Its criteria were then ticked with evidence, as work-management.md requires. On entering validate, flai serve's state job ran `flai verify S-1065 --all --suite integration` with the host's installed flai 1.136.1, which predates S-1064's `evidence` field, and its check step failed on S-1065's own item with item.unknown-field (TH-1697). The story was sent back to in-progress. Nothing on the branch can fix it: every story whose criteria carry evidence fails the same way until the host runs a flai that knows the field (1.136.7 and 1.136.8 are tagged). Remedy options: the state job's check honours flai.command as task done's does (ADR-0201), or an outdated flai serve holds state jobs until it is upgraded rather than sending stories back.

## Remediation
