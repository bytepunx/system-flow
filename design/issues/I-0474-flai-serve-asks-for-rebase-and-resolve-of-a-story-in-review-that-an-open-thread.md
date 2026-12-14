---
id: I-0474
title: flai serve asks for rebase and resolve of a story in review that an open thread holds, so S-0940 ran six more close-outs, integration tier and all, while it could not be accepted
class: efficiency
status: closed
count: 1
cost: 1h45m
first_reported: 2026-12-14T06:10:50Z
last_reported: 2026-12-14T06:10:50Z
updated: 2026-12-14T22:21:23Z
usage:
  strategic:
    - kind: analyzer
      seconds: 98
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 6
          output: 5231
          cache_read: 623054
          cache_write: 28285
          cost: 0.7865
        - model: claude-haiku-5-5
          input: 33
          output: 12547
          cache_read: 2158055
          cache_write: 43062
          cost: 0.1387
---

# I-0474 flai serve asks for rebase and resolve of a story in review that an open thread holds, so S-0940 ran six more close-outs, integration tier and all, while it could not be accepted

## Description
flai serve asks for rebase and resolve of a story in review that an open thread holds, so S-0940 ran six more close-outs, integration tier and all, while it could not be accepted

## Instances

### 2026-12-14T06:10:50Z
Report: design/analysis/2026-12-14-all.md.
Analyzer run of 2026-12-14 (S-0959). The orchestrator's own resolve is refused "for a story held by anything else, such as an open thread or an unticked criterion" (design/conventions/strategic-agents.md, Accepting a story); flai serve's automatic one (ADR-0338) has no such condition, so each move of main closes out again a story whose acceptance waits on the operator's answer. On a week of 81 acceptances main moves often: six jobs and about 1h45m of close-out time, on one core each, for a story that was accepted only after the operator answered at 17:53Z, when one resolve at that head would have done.

## Impact
Serve journal 2026-12-11: after S-0940's own close-out (passed in 13m58s) six resolve jobs passed and "stayed in review": 13m56s, 39m38s, 13m10s, 14m14s, 11m12s, 13m12s, asked at 06:19:53Z, 06:40:53Z, 07:37:15Z, 07:53:50Z, 08:18:27Z, and 08:42:54Z as main gained commits. .flai-cache/verify/jobs/S-0940.log of the last: "passed tier integration (11m46.4s)". wip/agents/orchestrator.md: "S-0940 stays in review: only your answer on TH-1445, its cost of delay figure, holds it." flai stats items[] S-0940: review 42,269 s. ADR-0338 §1's skip list names a running job, a waiting or held request, the merge queue, a missing worktree, a waiting rebase, and an upgrade's hold, and no open thread; flai/internal/serve/autoresolve.go reads no thread. S-0905 had seven such asks while TH-1430 held it; its jobs reused their tiers and took 3 s to 47 s.

- time_lost_per_cycle: 1h45m

## Remediation

Found by the analysis in [2026-12-14-all.md](../analysis/2026-12-14-all.md).

Story S-0961 remediates this issue, created from it at 2026-12-14T20:13:58Z.
Closed 2026-12-14T22:21:23Z: S-0961 fixed it. flai serve's own rebase and resolve (lookBehind in flai/internal/serve/autoresolve.go) now skips a story in review while a thread on it or one of its tasks is open or answered, by the acceptance preview's thread rule, which both share as preview.OpenThreads. A skip records no main head, so the first look after the thread is resolved asks once, at main's head then (ADR-0376). TestAStoryAThreadHoldsIsAskedForOnceTheThreadIsResolved reproduces S-0940's case.
