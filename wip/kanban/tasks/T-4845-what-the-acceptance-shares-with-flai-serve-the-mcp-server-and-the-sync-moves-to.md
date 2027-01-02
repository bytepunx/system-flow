---
id: T-4845
type: task
nature: improvement
title: What the acceptance shares with flai serve, the MCP server, and the sync moves to packages below all of them
status: backlog
parent: S-1121
owner: alex
created: 2026-12-31T13:42:12Z
updated: 2027-01-02T10:14:47Z
transitions: []
stream: S-1121
tags: [cli]
touches: [flai/internal/preview/orchestrator.go, flai/internal/preview/evidence_test.go, flai/internal/mcpserver/queue.go, flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/statejob.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/operator_text_test.go, flai/internal/storygit/sync.go, flai/internal/storygit/sync_test.go, flai/internal/messages/messages.go, flai/internal/messages/messages_test.go, flai/cmd/accept.go, flai/cmd/accept_merger.go, flai/cmd/accept_stop.go, flai/cmd/accept_conflict_test.go, flai/cmd/archive.go, flai/cmd/branch.go, flai/cmd/branch_test.go, flai/cmd/queue.go, flai/cmd/stream.go, flai/cmd/stream_sync.go, flai/internal/storygit/stopped.go, flai/internal/storygit/stopped_test.go, flai/cmd/task_done.go, flai/internal/serve/closeoutcontinue.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/statejob_test.go, flai/internal/serve/mergestall_test.go, flai/internal/serve/landsync_test.go]
---
# T-4845 What the acceptance shares with flai serve, the MCP server, and the sync moves to packages below all of them

## Work

The part of criterion 1 that the code of today stands in the way of, and the goal. It waits for nothing, and T-4818 waits for it.

The acceptance calls code that other parts use too, and some of it is in `serve` and in the MCP server. A package that imported those would be tested again whenever they change, and 89 of December's 169 Go stories changed `serve`. Move each shared piece below its users, with its words unchanged:

- **The orchestrator's enqueue.** `EnqueueByOrchestrator` in `flai/internal/mcpserver/queue.go` goes to `flai/internal/preview/orchestrator.go`, beside the evidence it reads. `flai accept`, `flai queue add`, and the MCP tool `queue_add` call it there. It cannot go to `mergequeue`, which `preview` imports.
- **The thread of a rebase that stopped.** `OpenRebaseStopped`, `RebaseStoppedText`, and `AgentRefusedText`, with the title and the search for the open thread, go from `flai/internal/serve/resolvejob.go` to `flai/internal/sendback`.
- **The stop of a sync.** `syncStopped`, `syncStoppedFrom`, and their words go from `flai/cmd` to `flai/internal/storygit`, whose `SyncResult` they describe. `flai stream sync` uses them as well, and it must not import the acceptance.
- **The conversations an archive closes.** `openConversations`, `closingLines`, and `among` go from `accept.go` to `flai/internal/messages`. `flai archive` uses them too.

This task makes no new package.

## Done when

- `accept.go` and its neighbours import `mcpserver` nowhere. What they still name of `serve` is the merge on the forge and the two questions whether the merger and the story's agent can run.
- The moved pieces import neither `serve`, `mcpserver`, nor `cmd`.
- Each moved piece has a test in its new package for the success case and for what it refuses: an enqueue while `accept_reviews` is off, without a commit or evidence, and with evidence it cannot read; a thread that is open already, which gets a reply; and a sync refused over uncommitted changes, over a rebase found in progress, and stopped on conflicts. A test that covers one already may move.
- The tests of `./cmd`, `./internal/serve`, `./internal/mcpserver`, and the four packages that gained code pass, those that need real git too. No assertion changed.

## Notes

Written by planner-S-1121 on 2026-12-31 from a scan of the names each file uses. Nothing was compiled.

- **The operator text guard.** `flai/internal/serve/operator_text_test.go` lists `flai/internal/serve.RebaseStoppedText` as text for the story's agent, and fails on an entry whose declaration is gone. Add `flai/internal/sendback` to its `opScanned` and rename the entry, so that the moved text stays checked.
- **`carriedActions`** is in `flai/internal/serve/kluster.go`, and `AgentRefusedText` needs it. S-1119 moves it to the base package. `sendback` cannot import that, so use `flai/internal/actions` there, as `errorActions` in `flai/cmd/refusal.go` does.
- **S-1119 lands before this story** and may have moved some of these pieces. Scan again before starting. S-1120 was put off, so it has moved nothing.

Added on 2027-01-02 by planner-S-1121, which read the code again at the commit of flai 1.144.3:

- **The stop of a sync needs a file of its own,** `flai/internal/storygit/stopped.go`. `sync.go` has 1,848 lines, the moved code is about 130, and the `source-size` tier fails a file over 2,000.
- **`flai task done` prints the stop too.** `flai/cmd/task_done.go` calls `syncStoppedFrom`, so it changes with the move.
- **More of `serve` asks for the thread of a stopped rebase.** `closeoutcontinue.go` calls `openRebaseStoppedOn`, and `resolvejob_test.go`, `statejob_test.go`, and `mergestall_test.go` call `isRebaseStopped`. Export both from `sendback`, and change those calls. A comment in `landsync_test.go` names `cmd`'s `syncStopped`.
