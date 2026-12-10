---
id: I-0391
title: Narrative, index, and notice-log writes take no lock, and docedit's atomic write does not sync before its rename
class: impression
status: closed
count: 2
cost: 3m
first_reported: 2026-11-16T06:16:35Z
last_reported: 2026-12-02T20:10:24Z
updated: 2026-12-10T03:27:30Z
usage:
  strategic:
    - kind: analyzer
      seconds: 206
      estimated: true
      models:
        - model: claude-fable-5-1
          input: 47
          output: 6584
          cache_read: 349359
          cache_write: 34305
          cost: 1.1031
        - model: claude-fable-5-2
          input: 9
          output: 7073
          cache_read: 799263
          cache_write: 38597
          cost: 1.0604
        - model: claude-haiku-5-5
          input: 70
          output: 29737
          cache_read: 4503969
          cache_write: 97165
          cost: 0.2883
---

# I-0391 Narrative, index, and notice-log writes take no lock, and docedit's atomic write does not sync before its rename

## Description
Narrative, index, and notice-log writes take no lock, and docedit's atomic write does not sync before its rename

## Instances

### 2026-11-16T06:16:35Z
Report: design/analysis/2026-11-16-all.md.
Analysis 2026-11-16: no instance observed in the window; a lost Current state write or an empty design document after a crash is the risk.

### 2026-12-02T20:10:24Z
Report: design/analysis/2026-12-02-all.md.
First measured instance, from the analysis of 2026-12-02 (Finding 5): an acceptance's git add -A met the temporary file of another writer's atomic write of wip/agents/index.md, which was renamed away between git's listing and its stat. The index write takes no lock the acceptance's commit holds. The acceptance stopped after its move to done and before its commit, and finished 26 seconds later on a second call.

## Impact
flai/internal/workitem/narrative.go reads and saves a narrative whole at 169/190, 355/400, and 743/729 and rewrites wip/agents/index.md in WriteIndex with no call to lockItems (itemlock.go:41) or any other lock, while the MCP server and flai serve both write it; I-0175 recorded the same race on item files before ADR-0184. flai/internal/itemedit/notice.go:68 truncates .flai-cache/edits.jsonl with _= os.WriteFile against the O_APPEND writer at line 74, errors dropped at 68 and 79. flai/internal/docedit/docedit.go:493 writeAtomic renames without Sync, where flai/internal/atomicfile/atomicfile.go:38 syncs (I-0137).

Serve journal, 2026-11-29T01:55:40Z, orchestrate failed: "commit the acceptance of S-0853: git add -A: exit status 128, fatal: unable to stat 'wip/agents/.index.md.4263430667.tmp': No such file or directory; story/S-0853 is merged and S-0853 is done and archived, and its changes are ... not committed". The orchestrator called accept again and the journal records "accepted S-0853" at 01:56:06Z. The explorer found flai/internal/docedit still has no Sync call before its rename.

- time_lost_per_cycle: 1m

## Remediation

Found by the analysis in [2026-11-16-all.md](../analysis/2026-11-16-all.md).

Found by the analysis in [2026-12-02-all.md](../analysis/2026-12-02-all.md).

Story S-0902 remediates this issue, created from it at 2026-12-09T00:06:12Z.
Closed 2026-12-10T03:27:30Z: S-0902 fixed it (ADR-0364): narrative and index writes take .flai-cache/narratives.lock and read again inside it (T-3852); the notice logs take edits.lock and overlaps.lock and cut atomically, logging errors (T-3862); docedit writes through atomicfile, which syncs before and after its rename (T-3857); and an acceptance's git add leaves out atomicfile's temporary files with :(exclude,glob)**/.*.tmp, so another writer's rename cannot stop its commit (T-3864). Tests reproduce each race and fail without the fix.
