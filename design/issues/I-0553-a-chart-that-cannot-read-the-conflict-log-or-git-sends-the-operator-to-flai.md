---
id: I-0553
title: A chart that cannot read the conflict log or git sends the operator to flai stats for the reason
class: efficiency
status: open
count: 1
cost: 5m
first_reported: 2026-12-25T08:17:25Z
last_reported: 2026-12-25T08:17:25Z
updated: 2027-01-02T08:59:39Z
---

# I-0553 A chart that cannot read the conflict log or git sends the operator to flai stats for the reason

## Description
A chart that cannot read the conflict log or git sends the operator to flai stats for the reason

## Instances

### 2026-12-25T08:17:25Z
Story: S-1047.
S-1047's flaiover guard found it: the charts page (src/routes/charts/[kind]/+page.svelte) says "`flai stats` says why" when flai could not read the conflict log or git, so the reason is read only in a shell (inventory row C38).

## Remediation

Story S-1178 remediates this issue, created from it at 2027-01-02T08:59:39Z.
