---
id: S-0965
type: story
nature: remediation
title: Threads remain open after a story is accepted
status: done
owner: alex
created: 2026-12-14T20:25:45Z
updated: 2026-12-14T23:39:35Z
transitions:
  - to: ready
    at: 2026-12-14T20:25:46Z
    by: alex
  - to: in-progress
    at: 2026-12-14T22:20:56Z
    by: agent-S-0965
  - to: review
    at: 2026-12-14T23:37:58Z
    by: agent-S-0965
  - to: done
    at: 2026-12-14T23:39:35Z
    by: orchestrator
tags: [cli]
topics: [threads]
touches: [flai/cmd, flai/internal/threads/threads.go, flai/internal/threads/threads_test.go, flai/internal/threads/finished.go, flai/internal/threads/finished_test.go, flai/internal/threads/archived.go, flai/internal/threads/archived_test.go, flai/internal/threads/sweep.go, flai/internal/threads/sweep_test.go, flai/cmd/formula_stop.go, flai/cmd/formula_stop_test.go, flai/cmd/accept_threads_test.go, flai/cmd/move_cancel_test.go, flai/cmd/thread.go, flai/cmd/thread_test.go, flai/internal/check/check_records.go, flai/internal/check/check_test.go, docs/users/flai.md, docs/users/flai-reference.md, design/system/flai-cli.md, design/adrs/README.md, flai/internal/workitem/front-matter-fields.txt, flai/internal/check/scope_test.go, design/adrs/0377-a-thread-flai-moves-to-system-flow-yaml-names-its-story-a-thread-on-a-story-s.md, docs/operators/settings.md, design/conventions/work-management.md, template/root/design/conventions/work-management.md, template/CHANGELOG.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4632
  priced_by: harness
  turns:
    - day: 2026-12-14
      ceremony: 3
      hand_edits: 1
      work: 51
  subagents:
    - type: general-purpose
      runs: 4
      calls: 127
      cost: 6.4763
      last: 2026-12-14T23:09:29Z
  models:
    - model: claude-opus-5-5
      input: 388
      output: 133964
      cache_read: 25894915
      cache_write: 1089546
      cost: 14.2217
  strategic:
    - kind: planner
      seconds: 13
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 9
          output: 923
          cache_read: 806697
          cache_write: 16485
          cost: 0.2656
    - kind: orchestrator
      seconds: 118
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 27
          output: 300
          cache_read: 904174
          cache_write: 113517
          cost: 0.3611
        - model: claude-sonnet-5-5
          input: 6
          output: 56
          cache_read: 43923
          cache_write: 35630
          cost: 0.0674
cost_of_delay:
  inputs:
    time_lost_per_cycle: 30m
    by: alex
    at: 2026-12-14T20:25:45Z
  value: 75
  by: planner-S-0965
  at: 2026-12-14T20:35:37Z
forecast:
  duration: 1h30m
  delivery: 2026-12-15T00:34:00Z
  basis: "Its own forecast of 1h30m; 1st in the pull order with an in-progress limit of 2, behind S-0961 and S-0962."
  by: flai
  at: 2026-12-14T21:55:16Z
---
# S-0965 Threads remain open after a story is accepted

## Goal

All open threads related to a story should close when a story's review is accepted or if the story is cancelled. There is no point in keeping open threads on a story that is done, published, or cancelled.

## Acceptance criteria
- [x] When a story is accepted, published, or cancelled, all threads that were still open on it are closed and removed from the inbox
- [x] All threads in the inbox with a cancelled, published, or archived story are closed for this project.

## Tasks
- T-4083 A thread flai moves to system-flow.yaml records its story, and a narrative anchor names its story
- T-4086 Acceptance, cancellation, and flai formula stop resolve every thread on the story, its narrative, and flai's moved threads
- T-4087 flai thread resolve --finished sweeps the threads left open on finished items, and threads.archived reports them
- T-4088 Record the decision in an ADR refining ADR-0365, and document the sweep and the story field
- T-4089 Sweep this project's threads left open on finished stories and record what it resolved

## Notes

### Planning

What flai does today, read from the code by the planner's explorer:

- Every acceptance path resolves the threads anchored on the story and its tasks, by ID or by item file path (ADR-0109). That covers `flai accept`, the merge queue's `--batch`, pull-request acceptance, the orchestrator's `accept`, and a move to done from the board. A cancellation resolves them too (ADR-0365). "Published" is no state of its own: a published story was accepted, and so archived.
- What stays open is a thread related to the story but not anchored on it:
  - a thread `threads.NewByFlai` opened on `system-flow.yaml` because the story had finished, which names the story only in its text;
  - a thread anchored on the story's narrative, `wip/agents/S-nnnn.md`, which `ResolveAnchor` gives no item.
- `flai formula stop` cancels its step tasks without resolving their threads.
- Nothing sweeps the threads left open by an older flai, or by a cancellation whose resolve failed after its commit. `threads.archived` covers only threads anchored on an archived item.
- No open thread in this project is anchored on a finished item today (`flai thread list`, 2026-12-14).

Touches, by where each came from:

- Declared: `flai/cmd`, the operator's. It is kept as a folder because it is the story's declared touch. The tasks name the files under it that they change, and in the story's claim those files replace the folder (ADR-0096).
- Design, from ADR-0109 and ADR-0365, and the code layout the explorer read: `flai/internal/threads/threads.go`, `finished.go`, and `archived.go` with their tests; `flai/cmd/formula_stop.go`, `flai/cmd/thread.go`, and the tests `accept_threads_test.go`, `move_cancel_test.go`, `formula_stop_test.go`, and `thread_test.go`; `flai/internal/check/check_records.go` and `check_test.go`.
- Layout, new files: `flai/internal/threads/sweep.go` and `sweep_test.go`, for the sweep.
- Co-change, from `flai touches suggest S-0965`: `docs/users/flai.md`, `docs/users/flai-reference.md`, and `design/system/flai-cli.md`, the three most often changed with `flai/cmd`. `design/adrs/README.md` is the ADR index the new ADR adds a row to; the ADR's own file is named once it is written.

Figures:

- Forecast 1h30m, adjusted from `flai forecast`'s 52m. The forecast sizes the story by its 2 criteria and 21 touches at 135 s a unit over 114 done remediation stories. It does not count the five tasks in three layers, the ADR, or the generated reference, which add their own close-out tiers. Delivery moves from flai's 21:57 to 22:35 by the same 38 minutes.
- Cost of delay 75 USD a week, as `flai cod` works it out from the operator's input: 30m of time lost per cycle at 150 USD an hour, one cycle a week. It stands unchanged.
- No `after`: the story reads nothing another open story writes.

The plan, in three layers:

1. T-4083: the threads package records a moved thread's story and maps a narrative anchor to its story.
2. T-4086 and T-4087, each after T-4083, which share no file and run together. T-4086 makes acceptance, cancellation, and `flai formula stop` resolve the new kinds. T-4087 adds the sweep and widens `threads.archived`.
3. T-4088, after T-4086 and T-4087, writes the ADR and the docs. T-4089, after T-4087, runs the sweep on this project.

### The sweep on this project (T-4089)

On 2026-12-14 at 23:25Z, `scripts/flai.sh thread resolve --finished --dry-run --json`, built from the story's branch, listed no thread, so the sweep resolved nothing. Of the 1,483 threads in `wip/threads`, six are open, and none is on a finished item:

| Thread | Anchor | Why it stays |
|--------|--------|--------------|
| TH-0479 | `design/system/agent-prose.md` | on a document |
| TH-0938 | `design/analysis/2026-11-07-all.md` | on a document |
| TH-1053 | `design/conventions/tooling.md` | on a document |
| TH-1165 | S-0241 | S-0241 is in the backlog |
| TH-1272, TH-1442 | `system-flow.yaml` | flai serve's upgrade threads, about no story |

Neither `system-flow.yaml` thread names a finished story in its text. So no thread flai moved there before the `story` field existed is left for a hand resolve.

### Accepted by the orchestrator

- Verified: 966e0417c4382d601b6014572e6814156bca479b
- At: 2026-12-14T23:39:35Z

Verdict: pass. Both criteria met at 966e0417c4382d601b6014572e6814156bca479b; every changed file is under the story's touches; close-out passed all suites at that head.
- 1: flai/internal/threads/threads.go, flai/internal/threads/finished.go, flai/internal/threads/archived.go, flai/internal/workitem/front-matter-fields.txt, flai/cmd/formula_stop.go, flai/cmd/accept_threads_test.go, flai/cmd/move_cancel_test.go, flai/cmd/formula_stop_test.go, flai/internal/threads/finished_test.go, flai/internal/threads/archived_test.go, flai/internal/threads/threads_test.go
- 2: flai/internal/threads/sweep.go, flai/internal/threads/sweep_test.go, flai/cmd/thread.go, flai/cmd/thread_test.go, flai/internal/check/check_records.go, flai/internal/check/check_test.go, flai/internal/check/scope_test.go
