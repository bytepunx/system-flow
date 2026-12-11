---
id: I-0459
title: flaiover's review page headlines a state job that ended as head moved as a failed step, and shows no job's waits_on
class: defect
status: closed
count: 1
cost: 5m
first_reported: 2026-12-09T20:07:35Z
last_reported: 2026-12-09T20:07:35Z
updated: 2026-12-11T07:14:10Z
---

# I-0459 flaiover's review page headlines a state job that ended as head moved as a failed step, and shows no job's waits_on

## Description
flaiover's review page headlines a state job that ended as head moved as a failed step, and shows no job's waits_on

## Instances

### 2026-12-09T20:07:35Z
Story: S-0923.
S-0923 (ADR-0358 §3) ends a state job whose story's branch moved off its head with the verdict stopped, stopped_at its cluster step, and the outcome `head moved`. `stateEndOf` in flaiover/src/lib/review.ts reads any verdict other than passed as `Not sent back: <stopped_at> failed`, so the review page says the kluster deploy failed when nothing failed and a new state job already runs at the new head. The page also does not show a running job's `waits_on` (ADR-0358 §1), which says what the job waits on and whether an upgrade holds it, so the operator reading the review page still sees a job that waits without a word. Found while closing S-0923, which changed no flaiover code.

## Remediation

Story S-0938 remediates this issue, created from it at 2026-12-11T04:44:29Z.
Closed 2026-12-11T07:14:10Z: S-0938: jobView reads a state job that ended as head moved as its own end, which the review page shows in warn with flai's reason and no failed step (T-3972, T-3974), and the job box names what a running job waits on and the upgrade that holds it, from resolve.status's waits_on (T-3973)
