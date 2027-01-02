---
id: I-0625
title: The short tests of guard, components, and one command take over two minutes, much of it waiting, in each run that selects them
class: efficiency
status: open
count: 1
cost: 2m
first_reported: 2026-12-31T23:58:00Z
last_reported: 2026-12-31T23:58:00Z
updated: 2027-01-02T09:00:05Z
---

# I-0625 The short tests of guard, components, and one command take over two minutes, much of it waiting, in each run that selects them

## Description
The short tests of guard, components, and one command take over two minutes, much of it waiting, in each run that selects them

## Instances

### 2026-12-31T23:58:00Z
Story: S-1117.
Measured for S-1117 in two runs of the module's short tests on 2026-12-31. `flai/internal/guard` took 84 and 116 s for 240 tests that judge command lines, `TestTheAssistantNeverForcesPrunesOrDiscardsInAClone` 12 s of it. `flai/internal/components` took 35 and 37 s, 20 of them in `TestStartDevServerGivesUpAfterThreePortsAllTaken`, which waits on three ports in turn. `TestReleasePendingFailsWhenTheIndexLockStaysHeld` in `flai/cmd` holds a lock for 10 s. 28 of the 170 stories accepted since 2026-12-04 that changed the module changed `guard`, and 120 changed `cmd`. The six slow tests of `flai/internal/serve` are on TH-1819.

## Remediation

Story S-1197 remediates this issue, created from it at 2027-01-02T09:00:05Z.
