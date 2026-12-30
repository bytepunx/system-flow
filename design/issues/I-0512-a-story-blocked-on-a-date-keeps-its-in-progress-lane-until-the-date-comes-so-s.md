---
id: I-0512
title: A story blocked on a date keeps its in-progress lane until the date comes, so S-1014 holds one of two lanes for 16 days
class: efficiency
status: closed
count: 1
cost: 1h48m
first_reported: 2026-12-21T07:54:58Z
last_reported: 2026-12-21T07:54:58Z
updated: 2026-12-30T13:57:12Z
usage:
  strategic:
    - kind: analyzer
      seconds: 63
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 9
          output: 5799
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

# I-0512 A story blocked on a date keeps its in-progress lane until the date comes, so S-1014 holds one of two lanes for 16 days

## Description
A story blocked on a date keeps its in-progress lane until the date comes, so S-1014 holds one of two lanes for 16 days

## Instances

### 2026-12-21T07:54:58Z
Report: design/analysis/2026-12-21-all.md.
S-1014, an experiment that compares the weeks before and after the validating lane, was pulled on 2026-12-19T04:31:46Z, wrote its hypothesis and windows (T-4302), and blocked itself until 2027-01-04, when its after weeks end. A blocked story keeps its column by design, so it takes one of the two in-progress lanes for 16 days. On 2026-12-21 the scheduled analysis story S-1025 waited 6,472 s in ready because S-1014 and S-1024 (blocked on TH-1561) filled the limit. Nothing in flai lets a story wait for a date outside a lane: it stays blocked in progress, or is moved back to ready by hand and pulled again when the date comes. The exposure grows when E-0040's eleven drafts are finalized.

## Impact
flai stats --json at 2026-12-21T07:48:46Z: aging[] lists S-1014 in progress, blocked true, age_seconds 184,620, over_p85 true; items[] S-1014 blocked_seconds 184,402; concurrency.limit 2. S-1025 queue_time_seconds 6,472 (ready 06:00:08Z, pulled 07:48:00Z) while the two lanes held S-1014, blocked until 2027-01-04 (TH-1550), and S-1024, blocked on TH-1561; inbox gave pull_hold "the in-progress limit is full (2 of 2)". design/system/workflow.md: "The item never leaves its column because of a block", and flai serve counts the room as the active states' limits "less the stories in every active state".

- time_lost_per_cycle: 1h48m

## Remediation

Found by the analysis in [2026-12-21-all.md](../analysis/2026-12-21-all.md).

Story S-1094 remediates this issue, created from it at 2026-12-30T12:32:58Z.
Closed 2026-12-30T13:57:12Z: S-1094, ADR-0418: flai block --until <date> moves a story in progress back to ready with the block, so it holds no lane (T-4716), and flai serve closes the block at its first look past the date, after which the story starts in pull order (T-4717). wait_for_work passes over a blocked story (T-4715). TestAStoryBlockedUntilADateGivesItsLaneToTheNext reproduces the issue with an in-progress limit of 1 and fails without the change.
