---
id: I-0473
title: flai's lint of what it writes in wip judges no MD051 or MD028, so a link a planner wrote in a task and the orchestrator quoted in its activity log refused four acceptances until the operator fixed the lines
class: defect
status: closed
count: 1
cost: 4h
first_reported: 2026-12-14T06:10:42Z
last_reported: 2026-12-14T06:10:42Z
updated: 2026-12-14T21:27:26Z
usage:
  strategic:
    - kind: analyzer
      seconds: 98
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 7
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

# I-0473 flai's lint of what it writes in wip judges no MD051 or MD028, so a link a planner wrote in a task and the orchestrator quoted in its activity log refused four acceptances until the operator fixed the lines

## Description
flai's lint of what it writes in wip judges no MD051 or MD028, so a link a planner wrote in a task and the orchestrator quoted in its activity log refused four acceptances until the operator fixed the lines

## Instances

### 2026-12-14T06:10:42Z
Report: design/analysis/2026-12-14-all.md.
Analyzer run of 2026-12-14 (S-0959). design/conventions/tooling.md says making an item, a thread entry, or a log entry "is refused, with the rule and the line, when it would bring" a finding. planner-S-0909 wrote a task body with a link to a heading the file lacks, and flai logged the orchestrator's activity entry that quoted it; neither write was refused, since flai's own lint has no MD051. The acceptance's markdown tier, markdownlint-cli2, then refused four verified stories for those two uncommitted wip files, which neither the orchestrator nor a story's agent may edit. About four hours of review wait on each of four stories, and three of them then needed a rebase and resolve because main had moved.

## Impact
Serve journal 2026-12-09: orchestrate failed at 05:37:21Z (S-0908), 05:51:28Z (S-0903), 05:57:55Z (S-0896), and 06:15:44Z (S-0915), each "cannot be accepted: the main checkout's uncommitted files hold lint the fix of the markdown tier could not fix", MD051/link-fragments on wip/kanban/tasks/T-3848 line 47 and wip/agents/orchestrator.md line 33373, both the link `[Keys](#keys)`. TH-1421 to TH-1424 opened 05:37Z to 06:15Z and resolved 09:36Z after the operator had the lines fixed; TH-1422 says five committed digest entries failed MD028 too. flai stats items[]: wait_review_seconds S-0908 14,440, S-0903 13,757, S-0896 14,943, S-0915 33,384. ADR-0061 lists the rules flai/internal/mdlint judges (MD001 ... MD050); MD051 and MD028 are not among them, and no file under flai/internal/mdlint names MD051.

- time_lost_per_cycle: 4h

## Remediation

Found by the analysis in [2026-12-14-all.md](../analysis/2026-12-14-all.md).

Story S-0960 remediates this issue, created from it at 2026-12-14T20:13:57Z.
Closed 2026-12-14T21:27:26Z: flai's markdown lint now judges MD051 (link fragments) and MD028 (a blank line inside a blockquote), matched to markdownlint-cli2 on fixtures, so the guard every wip writer and flai digest call refuses a task, activity entry, or digest entry that would bring either; flai serve puts a fragment-only link in a run's activity summary in a code span, as it does a bare URL (S-0960).
