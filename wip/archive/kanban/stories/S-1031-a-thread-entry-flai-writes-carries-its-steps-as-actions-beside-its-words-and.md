---
id: S-1031
type: story
nature: feature
title: A thread entry flai writes carries its steps as actions beside its words, and the host API serves each with the status that follows it
status: done
parent: E-0043
owner: alex
created: 2026-12-23T03:49:56Z
updated: 2026-12-24T06:16:20Z
transitions:
  - to: ready
    at: 2026-12-23T04:25:05Z
    by: alex
  - to: in-progress
    at: 2026-12-24T04:24:47Z
    by: agent-S-1031
  - to: review
    at: 2026-12-24T06:12:26Z
    by: agent-S-1031
  - to: validate
    at: 2026-12-24T06:15:26Z
    by: flai
  - to: done
    at: 2026-12-24T06:16:20Z
    by: orchestrator
tags: [cli]
topics: [dashboard, workflow]
touches: [flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/internal/hostapi/contract_test.go, flai/internal/threads/threads.go, flai/internal/threads/threads_test.go, flai/internal/threads/finished_test.go, flai/internal/hostapi/hostapi.go, flai/internal/hostapi/hostapi_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go, flai/internal/hostapi/writes_run.go, flai/internal/hostapi/writes_host.go, flai/cmd/accept.go, flai/cmd/accept_conflict_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, design/system/flaiover-dashboard.md, design/system/flai-cli.md, docs/users/flai-reference.md, docs/users/flai.md, flai/internal/hostapi/action_spec.go, flai/internal/guard/guard_tables.go, flai/internal/hostapi/run_status.go, flai/internal/hostapi/run_status_test.go, flai/internal/hostapi/writes_actions.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/writes_test.go, flai/internal/serve/serve.go, flaiover/src/lib/server/agent.ts, flai/cmd/thread.go, flai/cmd/thread_test.go, flai/cmd/accept_merger.go, flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go, flai/cmd/hostapi.go]
after: [S-1030]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 6473
  priced_by: harness
  turns:
    - day: 2026-12-24
      ceremony: 6
      work: 79
  subagents:
    - type: fork
      runs: 6
      calls: 157
      cost: 12.2863
      last: 2026-12-24T05:43:12Z
  models:
    - model: claude-opus-5-5
      input: 5739
      output: 165213
      cache_read: 41072560
      cache_write: 1270130
      cost: 19.385
  strategic:
    - kind: orchestrator
      seconds: 134
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 21
          output: 106
          cache_read: 736252
          cache_write: 120224
          cost: 0.3227
        - model: claude-sonnet-5-6
          input: 20
          output: 99
          cache_read: 737057
          cache_write: 135937
          cost: 0.611
forecast:
  duration: 3h
  delivery: 2026-12-24T07:46:00Z
  basis: "Its own forecast of 3h; 2nd in the pull order with an in-progress limit of 2, behind S-1014 and S-0241."
  by: flai
  at: 2026-12-24T04:24:43Z
finalized:
  by: alex
  at: 2026-12-23T04:25:02Z
---
# S-1031 A thread entry flai writes carries its steps as actions beside its words, and the host API serves each with the status that follows it

## Goal

flai can write a step for the operator as data, not only as a command in prose. A thread entry flai writes carries a list of actions beside its words, each with its host API method, parameters, label, the host action it needs, and how it is followed, in the shape S-1030's ADR decides. The host API's `threads.list` and the MCP `thread_get` return them, and every action has a status the dashboard can poll or follow: its existing one, or the generic run record the ADR decides for methods that have none.

The rebase send-back is the first writer, since it is the most frequent trip to a shell: the thread `flai accept` and the rebase-and-resolve job open on a conflict carries **Rebase and resolve** (`accept.resolve`, followed by `resolve.status`) beside the words its agent still reads. The other writers of E-0043's inventory, section A, follow in their own story.

## Acceptance criteria

- [x] A Go type for an action, in its own package, holds the fields S-1030's ADR names. A test checks that every method an action of flai's names is a write method the host API registers, with the host action it needs (`flai/internal/hostapi/writes_methods.go`).
- [x] A thread entry can carry actions. `threads.Save` writes them into the thread's markdown in the form the ADR decides, `threads.Parse` reads them back, and a thread written before this story still parses. `threads.NewByFlai`, `OpenByFlai`, and `ReplyWith` take them.
- [x] The host API's `threads.list` returns each entry's actions. The MCP `thread_get` returns them too, and still returns the words a story's agent acts on unchanged (epic outcome 5).
- [x] Each action can be followed. An action whose method has a status names it. A method with none gets the run record the ADR decides, which the host API keeps for each run it starts and serves through a read method, with an event the dashboard can follow. Tests cover a run's start, its end with an outcome, and a read after the end.
- [x] The send-back thread `flai accept` opens (`sentBackText` in `flai/cmd/accept.go`) and the conflict thread of the rebase-and-resolve job (`conflictText` and `mergerText` in `flai/internal/serve/resolvejob.go`) carry a **Rebase and resolve** action on `accept.resolve` for their story. Their words for the operator no longer give a command to type, while the words its agent reads still name `git add`, `flai stream sync`, and `git rebase --abort`.
- [x] `design/system/flaiover-dashboard.md` (the channel section), and `docs/users/flai-reference.md` and `docs/users/flai.md` on threads and the host API, say what an action is, where flai writes one, and how it is followed.

## Tasks
- T-4380 An action type in its own package, with a test that each method it names is a registered host API write
- T-4381 A thread entry carries actions, saved in the thread's markdown and parsed back, with old threads still parsing
- T-4382 The host API's threads.list and the MCP thread_get return each entry's actions
- T-4383 Each action can be followed: the run record the ADR decides, kept by the host API for methods with no status, with its read and its event
- T-4384 The rebase send-back and the rebase-and-resolve conflict thread carry a Rebase and resolve action, and their operator words name no command
- T-4385 The dashboard design's channel section and the flai user guides say what an action is, where flai writes one, and how it is followed

## Notes

The epic's proposed story 2, split in two: this story is flai's side, and the next draws the buttons.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/actions/action.go`, `action_test.go` (new) | Criterion 1. The package name is a prediction. |
| `flai/internal/hostapi/contract_test.go` | Criterion 1. D-0612 names it for a host method's contract. |
| `flai/internal/threads/threads.go`, `threads_test.go`, `finished.go`, `finished_test.go` | Criterion 2. Layout: `Entry`, `Marshal`, `parseEntries`, `View`, `NewByFlai`, `OpenByFlai`. |
| `flai/internal/hostapi/hostapi.go`, `hostapi_test.go`, `flai/internal/mcpserver/server.go`, `server_test.go` | Criterion 3. Layout: `threads.list` and `ThreadDetail`. |
| `flai/internal/hostapi/action_status.go`, `action_status_test.go` (new), `writes_run.go`, `writes_host.go`, `guardreads_test.go` | Criterion 4. Layout: `Request` in `writes_run.go`, and `resolve.status` registered in `writes_host.go`. D-0612 names `guardreads_test.go` for a new read. |
| `flai/cmd/accept.go`, `accept_conflict_test.go`, `flai/internal/serve/resolvejob.go`, `resolvejob_test.go` | Criterion 5. Layout: `sentBackText`, `openSentBack`, `conflictText`, and `mergerText`. S-1029, in progress, changes these files too; a trial merge judges it. |
| `design/system/flaiover-dashboard.md`, `docs/users/flai-reference.md`, `docs/users/flai.md` | Criterion 6. |
| `design/system/flai-cli.md` | Co-change, 40%: flai serve's threads are described there. |

Not taken: `docs/users/flaiover.md` (20%), which S-1032 changes, and `docs/operators/settings.md` (18%), since no setting changes. No folder touch.

`after`: S-1030. This story reads its ADR: the fields of an action, how one rides on a thread entry, and the run record for methods with no status.

Figures:

- Forecast 3h, raised from `flai forecast`'s 56m. The work adds a package, changes the thread file format while keeping old threads readable, adds a run record with a read and an event, and rewrites two writers. S-0804, one job and its status, took 2h17m of agent time.
- Cost of delay: waiting for the epic's input on TH-1580.
- 2026-12-24T06:15:26Z: moved to validate: approved by orchestrator at 2026-12-24T06:14:39Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 9c00e2af933421b4f3ebd2cbcdf5ac5f47e402d7
- Lane: S-1031-20261224T061527Z
- Enqueued verified: 9c00e2af933421b4f3ebd2cbcdf5ac5f47e402d7
- At: 2026-12-24T06:16:20Z

Verdict: pass at 9c00e2af933421b4f3ebd2cbcdf5ac5f47e402d7
- 1: flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/internal/hostapi/action_spec.go, flai/internal/hostapi/contract_test.go, flai/internal/hostapi/writes_methods.go
- 2: flai/internal/threads/threads.go, flai/internal/threads/threads_test.go, flai/internal/threads/finished_test.go, flai/internal/sendback/sendback.go
- 3: flai/internal/hostapi/hostapi.go, flai/internal/hostapi/hostapi_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go, flai/cmd/thread.go, flai/cmd/thread_test.go
- 4: flai/internal/hostapi/run_status.go, flai/internal/hostapi/run_status_test.go, flai/internal/hostapi/writes_run.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/writes_host.go, flai/internal/hostapi/writes_actions.go, flai/internal/hostapi/writes_test.go, flai/internal/serve/serve.go, flai/internal/guard/guard_tables.go, flaiover/src/lib/server/agent.ts
- 5: flai/cmd/accept.go, flai/cmd/accept_merger.go, flai/cmd/accept_conflict_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go
- 6: design/system/flaiover-dashboard.md, docs/users/flai-reference.md, docs/users/flai.md, design/system/flai-cli.md, flai/cmd/hostapi.go
