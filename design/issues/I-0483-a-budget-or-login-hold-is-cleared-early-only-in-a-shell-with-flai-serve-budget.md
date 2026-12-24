---
id: I-0483
title: A budget or login hold is cleared early only in a shell, with flai serve budget clear
class: efficiency
status: closed
count: 2
cost: 16m
first_reported: 2026-12-16T16:26:25Z
last_reported: 2026-12-21T07:55:03Z
updated: 2026-12-24T22:32:16Z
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
          output: 8303
          cache_read: 1183320
          cache_write: 34194
          cost: 0.0658
---

# I-0483 A budget or login hold is cleared early only in a shell, with flai serve budget clear

## Description
A budget or login hold is cleared early only in a shell, with flai serve budget clear

## Instances

### 2026-12-16T16:26:25Z
Story: S-0977.
The dashboard's banner shows each hold and prints flai serve budget clear <key> for the operator to run on the host (flaiover/src/lib/components/BudgetBanner.svelte). ADR-0290 keeps agents from clearing one; no document says why the operator has no button. Found while listing what the operator still does in a shell (ADR-0385); the cost of one occurrence was not measured.

### 2026-12-21T07:55:03Z
Report: design/analysis/2026-12-21-all.md.
The harness's login failed on four days of the week and the operator cleared the hold by hand six times, each before the backoff of ADR-0332 would have ended (holds were set to end up to 16 minutes later). On 2026-12-15 flai serve's probe passed eight minutes after the failure with no journal entry between them; on 2026-12-20 a start failed again nine seconds after a clear. On two days the host's login and the container's failed within 90 s of each other and each took its own clear. Why the login fails is not recorded in any open issue, and this run did not find it.

## Impact
~/.flai/serve/journal.jsonl, project sf, 2026-12-14 to 2026-12-21: six "orchestrate failed" entries ending on the harness's failed login (authentication_failed), on 2026-12-14, 12-15, 12-19 (two), and 12-20 (two), with story and planner runs failing the same way; six "cleared the budget state: cleared by hand with flai serve budget clear" entries by alex (12-14 20:27:36Z and 20:27:49Z, 12-15 19:39:43Z, 12-19 19:52:21Z, 12-20 12:37:33Z and 12:38:08Z). From the first failure to the last clear each day: 10m13s, 21m16s, 10m16s, 20m59s, about 63 minutes in which every start on the account waited. The report of 2026-12-14 counted one such failure.

- time_lost_per_cycle: 1h

## Remediation

Found by the analysis in [2026-12-21-all.md](../analysis/2026-12-21-all.md).
Closed 2026-12-24T22:32:16Z: S-1039: the host API's budget.clear clears a hold, and the budget banner and the login hold's thread carry Clear the hold, so the operator clears a hold early without a shell.
