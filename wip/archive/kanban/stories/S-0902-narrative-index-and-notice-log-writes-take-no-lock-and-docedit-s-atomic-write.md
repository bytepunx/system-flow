---
id: S-0902
type: story
nature: improvement
title: Narrative, index, and notice-log writes take no lock, and docedit's atomic write does not sync before its rename
status: done
owner: alex
created: 2026-12-09T00:06:12Z
updated: 2026-12-10T03:40:13Z
transitions:
  - to: ready
    at: 2026-12-09T05:12:13Z
    by: alex
  - to: backlog
    at: 2026-12-09T05:12:18Z
    by: alex
  - to: ready
    at: 2026-12-09T17:16:20Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-10T02:17:13Z
    by: agent-S-0902
  - to: review
    at: 2026-12-10T03:38:57Z
    by: agent-S-0902
  - to: done
    at: 2026-12-10T03:40:13Z
    by: orchestrator
tags: []
topics: [cli]
touches: [flai/internal/workitem/narrative.go, flai/internal/workitem/itemlock.go, flai/internal/workitem/narrative_test.go, flai/internal/docedit/docedit.go, flai/internal/docedit/docedit_test.go, flai/internal/atomicfile/atomicfile.go, flai/internal/atomicfile/atomicfile_test.go, flai/internal/itemedit/notice.go, flai/internal/itemedit/notice_test.go, flai/cmd/accept_batch_dirty.go, flai/cmd/accept_batch_dirty_test.go, flai/cmd/accept.go, design/system/agent-narrative.md, design/system/flai-cli.md, design/issues/I-0391-narrative-index-and-notice-log-writes-take-no-lock-and-docedit-s-atomic-write.md, design/issues/summary.md, design/adrs, design/issues/I-0464-testlayergivestheargumentsscriptsagentimagegives-looks-for-pnpm-version-in.md, flai/internal/agentimage/layer_test.go]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4918
  priced_by: harness
  turns:
    - day: 2026-12-10
      ceremony: 2
      hand_edits: 1
      work: 56
  models:
    - model: claude-opus-5-5
      input: 358
      output: 112753
      cache_read: 23049965
      cache_write: 1396764
      cost: 14.8396
  strategic:
    - kind: planner
      seconds: 9
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 2
          output: 3
          cache_read: 174984
          cache_write: 2461
          cost: 0.0121
        - model: claude-opus-5-5
          input: 21
          output: 2685
          cache_read: 1345132
          cache_write: 19315
          cost: 0.4862
    - kind: orchestrator
      seconds: 93
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 30
          output: 239
          cache_read: 1150571
          cache_write: 154493
          cost: 0.4447
        - model: claude-sonnet-5-5
          input: 6
          output: 51
          cache_read: 45795
          cache_write: 39307
          cost: 0.0719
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
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1m
    by: flai
    at: 2026-12-09T00:06:12Z
  value: 2.5
  by: planner-S-0902
  at: 2026-12-09T05:08:02Z
forecast:
  duration: 2h
  delivery: 2026-12-10T05:05:00Z
  basis: "Its own forecast of 2h; 1st in the pull order with an in-progress limit of 2, behind S-0917."
  by: flai
  at: 2026-12-10T02:17:06Z
finalized:
  by: alex
  at: 2026-12-09T05:11:54Z
---
# S-0902 Narrative, index, and notice-log writes take no lock, and docedit's atomic write does not sync before its rename

## Goal

This story remediates [I-0391](../../../design/issues/I-0391-narrative-index-and-notice-log-writes-take-no-lock-and-docedit-s-atomic-write.md), "Narrative, index, and notice-log writes take no lock, and docedit's atomic write does not sync before its rename", which the analyses in [2026-11-16-all.md](../../../design/analysis/2026-11-16-all.md) and [2026-12-02-all.md](../../../design/analysis/2026-12-02-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0391 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0391 is closed with `flai issue close I-0391 --reason` saying what fixed it

## Tasks
- T-3852 Narrative and index writes take one narratives lock and read the file again inside it
- T-3857 docedit's atomic write goes through atomicfile, which syncs the file and its folder before and after the rename
- T-3862 The notice log's append and truncation take one lock, the truncation is atomic, and their errors are not dropped
- T-3864 An acceptance's git add -A passes over flai's atomic-write temporary files, so another writer's rename cannot stop its commit
- T-3868 Record the narratives lock, the notice-log lock, and the acceptance's temporary-file exclusion in an ADR and the design, and close I-0391
- T-3937 TestLayerGivesTheArgumentsScriptsAgentImageGives reads the pnpm pin from scripts/tools/pnpm/package.json

## Notes

The analyzer found I-0391: the analyses the goal links give its evidence.

Cost of delay inputs set by flai from I-0391. time_lost_per_cycle 1m carried over from I-0391's Impact section. Its Impact time_lost_per_cycle was taken rather than the 2m derived from its cost and count.

Strategic usage carried over from I-0391: analyzer 3m26s, 2.4518 USD.

### Planning

Proposed solution, from I-0391's instances; the plan's thread asks the operator to confirm it:

- Narrative and index writes take one new lock, `.flai-cache/narratives.lock`, kept apart from the items lock (ADR-0184) and the board lock (ADR-0306), and read the file again inside it (T-3852).
- docedit's `writeAtomic` writes through `atomicfile`, which syncs the file before the rename and the folder after it, and gives every flai temporary file one name pattern (T-3857).
- The notice log `.flai-cache/edits.jsonl` takes its own lock, truncates atomically, and drops no error (T-3862).
- The measured instance, an acceptance's `git add -A` meeting another writer's `wip/agents/.index.md.<n>.tmp`, is fixed by leaving atomicfile's temporary files out of that add. A lock does not fix it, since no one lock covers every atomic writer in the tree (T-3864).
- One ADR records the locks and the exclusion, and I-0391 closes (T-3868).

Layers: T-3852, T-3857, and T-3862 first, together, since they share no path; T-3864 after T-3857, whose one temporary-file pattern it excludes; T-3868 last, after T-3852, T-3862, and T-3864, recording what they built.

Touches, and where each came from. `flai touches suggest` had nothing to start from, since the story declared none:

- `flai/internal/workitem/narrative.go`, `itemlock.go`, `narrative_test.go`: design, from I-0391's Impact, which names `narrative.go` and `itemlock.go:41`. The explorer confirmed the read-then-save sites and the test file.
- `flai/internal/docedit/docedit.go`, `docedit_test.go`, `flai/internal/atomicfile/atomicfile.go`, `atomicfile_test.go`: design, from I-0391's Impact (`writeAtomic`, `atomicfile.go:38`).
- `flai/internal/itemedit/notice.go`, `notice_test.go`: design, from I-0391's Impact (`notice.go:68`, `:74`).
- `flai/cmd/accept.go`, `accept_batch_dirty.go`, `accept_batch_dirty_test.go`: layout, from the journal line I-0391 quotes, which the explorer traced to `commitAcceptance` and `addArgs`.
- `design/system/agent-narrative.md`, `design/system/flai-cli.md`: design, the documents that describe narrative writes and `.flai-cache/edits.jsonl`.
- `design/issues/I-0391-…md`, `design/issues/summary.md`: the second criterion, closing I-0391.
- `design/adrs/`: a folder touch kept on purpose. T-3868 adds an ADR whose number and file name no task can name until it is written, and a new ADR file conflicts with no other story's change.

No `after`: the story reads nothing another open story writes.

Forecast: `flai forecast` gave 36m, from 112 s per unit of size over 211 done large improvement stories, times size 19. Raised to 2h. The story makes four lock or sync fixes in four packages, each with a concurrency or durability test, and adds an ADR. The close-out alone took 14m and 31m on S-0897 and S-0900 today. Delivery 2026-12-09T07:30Z assumes the draft is finalized and pulled within the hour; it is 3rd in the pull order behind S-0896, S-0241, and S-0901.

Cost of delay: `flai cod` gives 2.50 USD a week, 1m lost per 168h cycle at 150 USD an hour. It stands: the 1m is the operator's input from I-0391's Impact, and the measured instance cost 26 s. A lost narrative write or an empty document after a crash is a risk the inputs do not price, and they are the operator's to change.

### Accepted by the orchestrator

- Verified: 59421c523c19b2a4b9d621ff22438c17b55382ac
- At: 2026-12-10T03:40:13Z

Verdict: both criteria met at 59421c5; the close-out passed every step there.
- 1: flai/internal/workitem/narrative.go, flai/internal/workitem/itemlock.go, flai/internal/workitem/narrative_test.go, flai/internal/docedit/docedit.go, flai/internal/docedit/docedit_test.go, flai/internal/atomicfile/atomicfile.go, flai/internal/atomicfile/atomicfile_test.go, flai/internal/itemedit/notice.go, flai/internal/itemedit/notice_test.go, flai/cmd/accept.go, flai/cmd/accept_batch_dirty.go, flai/cmd/accept_batch_dirty_test.go
- 2: design/issues/I-0391-narrative-index-and-notice-log-writes-take-no-lock-and-docedit-s-atomic-write.md, design/issues/summary.md
