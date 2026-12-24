---
id: S-1031
type: story
nature: feature
title: A thread entry flai writes carries its steps as actions beside its words, and the host API serves each with the status that follows it
status: ready
parent: E-0043
owner: alex
created: 2026-12-23T03:49:56Z
updated: 2026-12-23T04:25:05Z
transitions:
  - to: ready
    at: 2026-12-23T04:25:05Z
    by: alex
tags: [cli]
topics: [dashboard, workflow]
touches: [flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/internal/hostapi/contract_test.go, flai/internal/threads/threads.go, flai/internal/threads/threads_test.go, flai/internal/threads/finished.go, flai/internal/threads/finished_test.go, flai/internal/hostapi/hostapi.go, flai/internal/hostapi/hostapi_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go, flai/internal/hostapi/action_status.go, flai/internal/hostapi/action_status_test.go, flai/internal/hostapi/writes_run.go, flai/internal/hostapi/writes_host.go, flai/internal/hostapi/guardreads_test.go, flai/cmd/accept.go, flai/cmd/accept_conflict_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, design/system/flaiover-dashboard.md, design/system/flai-cli.md, docs/users/flai-reference.md, docs/users/flai.md]
after: [S-1030]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 23
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 10
          output: 50
          cache_read: 365669
          cache_write: 26000
          cost: 0.1466
forecast:
  duration: 3h
  delivery: 2026-12-25T09:50:00Z
  basis: "Raised from flai forecast's 56m: a new package, a thread file format kept readable, a run record with a read and an event, and two writers, against S-0804's 2h17m for one job and its status."
  by: system-flow
  at: 2026-12-23T04:12:18Z
finalized:
  by: alex
  at: 2026-12-23T04:25:02Z
---
# S-1031 A thread entry flai writes carries its steps as actions beside its words, and the host API serves each with the status that follows it

## Goal

flai can write a step for the operator as data, not only as a command in prose. A thread entry flai writes carries a list of actions beside its words, each with its host API method, parameters, label, the host action it needs, and how it is followed, in the shape S-1030's ADR decides. The host API's `threads.list` and the MCP `thread_get` return them, and every action has a status the dashboard can poll or follow: its existing one, or the generic run record the ADR decides for methods that have none.

The rebase send-back is the first writer, since it is the most frequent trip to a shell: the thread `flai accept` and the rebase-and-resolve job open on a conflict carries **Rebase and resolve** (`accept.resolve`, followed by `resolve.status`) beside the words its agent still reads. The other writers of E-0043's inventory, section A, follow in their own story.

## Acceptance criteria

- [ ] A Go type for an action, in its own package, holds the fields S-1030's ADR names. A test checks that every method an action of flai's names is a write method the host API registers, with the host action it needs (`flai/internal/hostapi/writes_methods.go`).
- [ ] A thread entry can carry actions. `threads.Save` writes them into the thread's markdown in the form the ADR decides, `threads.Parse` reads them back, and a thread written before this story still parses. `threads.NewByFlai`, `OpenByFlai`, and `ReplyWith` take them.
- [ ] The host API's `threads.list` returns each entry's actions. The MCP `thread_get` returns them too, and still returns the words a story's agent acts on unchanged (epic outcome 5).
- [ ] Each action can be followed. An action whose method has a status names it. A method with none gets the run record the ADR decides, which the host API keeps for each run it starts and serves through a read method, with an event the dashboard can follow. Tests cover a run's start, its end with an outcome, and a read after the end.
- [ ] The send-back thread `flai accept` opens (`sentBackText` in `flai/cmd/accept.go`) and the conflict thread of the rebase-and-resolve job (`conflictText` and `mergerText` in `flai/internal/serve/resolvejob.go`) carry a **Rebase and resolve** action on `accept.resolve` for their story. Their words for the operator no longer give a command to type, while the words its agent reads still name `git add`, `flai stream sync`, and `git rebase --abort`.
- [ ] `design/system/flaiover-dashboard.md` (the channel section), and `docs/users/flai-reference.md` and `docs/users/flai.md` on threads and the host API, say what an action is, where flai writes one, and how it is followed.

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
