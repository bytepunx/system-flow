---
id: I-0625
title: The short tests of guard, components, and one command take over two minutes, much of it waiting, in each run that selects them
class: efficiency
status: closed
count: 1
cost: 2m
first_reported: 2026-12-31T23:58:00Z
last_reported: 2026-12-31T23:58:00Z
updated: 2027-01-02T10:59:09Z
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
Closed 2027-01-02T10:59:09Z: S-1240 made the tests quick, and flai itself waits as long as before. Measured on one host on 2027-01-02, before and after. T-4963: the guard parses its baseline role files once and not for each call it judges, and its tests went from 176 to 10 s with every verdict the same. T-4962: the tests of `components` shorten the probe of a port or end the deadline once they have seen what they wait for, and went from 25 to 6 s; the test of `cmd` adds up the waits for a held lock and does not spend them, and went from 10 to 1 s. T-4961: the cleanup of six tests of `serve` waits only for agents that run, and `serve` went from 133 to 93 s. The figures are in `design/system/code-domains.md`.
