---
id: I-0465
title: flai manifest set drops the comments inside an agent block or a command list it writes again, and flai components config those inside a components block
class: defect
status: open
count: 1
cost: 1m
first_reported: 2026-12-11T03:20:18Z
last_reported: 2026-12-11T03:20:18Z
updated: 2026-12-11T04:44:30Z
---

# I-0465 flai manifest set drops the comments inside an agent block or a command list it writes again, and flai components config those inside a components block

## Description
flai manifest set drops the comments inside an agent block or a command list it writes again, and flai components config those inside a components block

## Instances

### 2026-12-11T03:20:18Z
Story: S-0931.
Found while fixing S-0931, which keeps the comments inside `tests` and `kluster.components` alone. Setting `analysis.agent` to the value it already had, on a scratch copy of this repository's `system-flow.yaml`, exited 0 and deleted a comment after the agent's `model`. From reading, not run: `planning.agent`, `digest.agent`, and `roles.<name>.agent` go through the same `AgentBlock`; a `kluster` command laid out over several lines is written again on one; and `flai components config` writes its block through `componentsBlock`, though its help says the comments are kept. `flai/internal/manifest/settings_list.go` has the merge S-0931 wrote, for lists of named items.

## Remediation

Story S-0939 remediates this issue, created from it at 2026-12-11T04:44:30Z.
