---
id: S-0929
type: story
nature: remediation
title: Every thread on a story closes when the story is accepted, cancelled, or archived, and none is opened on it after
status: done
owner: alex
created: 2026-12-11T01:02:12Z
updated: 2026-12-11T02:12:40Z
transitions:
  - to: ready
    at: 2026-12-11T01:02:18Z
    by: system-flow
  - to: in-progress
    at: 2026-12-11T01:02:23Z
    by: agent-S-0929
  - to: review
    at: 2026-12-11T02:10:22Z
    by: agent-S-0929
  - to: done
    at: 2026-12-11T02:12:40Z
    by: orchestrator
tags: [flai]
topics: [threads]
touches: [flai/internal/threads/archived.go, flai/internal/threads/threads.go, flai/internal/preview/cancel.go, flai/cmd/move.go, design/system/flai-cli.md, design/adrs/0365-no-thread-stays-open-on-a-finished-item-and-none-opens-on-one.md, design/adrs/README.md, design/components/flaiover/src/lib/components/CancelConfirm.examples.json, design/system/flaiover-dashboard.md, design/system/workflow.md, flai/cmd/accept_threads_test.go, flai/cmd/archive_test.go, flai/cmd/check_stats_test.go, flai/cmd/queue_test.go, flai/cmd/stats_test.go, flai/internal/harness/harness_test.go, flai/internal/mcpserver/orchestrate.go, flai/internal/mergequeue/eligible_test.go, flai/internal/serve/remind_test.go, flai/internal/threads/finished.go, flai/internal/threads/finished_test.go, docs/users/flai-reference.md, flai/cmd/move_cancel.go, flai/cmd/move_cancel_test.go, flai/cmd/thread.go, flai/internal/mcpserver/cascade_test.go, flai/internal/mcpserver/folder.go, flai/internal/mcpserver/server.go, flai/internal/sendback/finished_test.go, flaiover/src/lib/components/CancelConfirm.svelte, flaiover/src/lib/components/CancelConfirm.svelte.test.ts, "flaiover/src/routes/api/items/[id]/move/+server.ts", flai/internal/mergequeue/bisect.go, flai/internal/sendback/sendback.go, flai/internal/serve/agents_restart.go, flai/internal/serve/forge.go, flai/internal/serve/forgestatus.go, flai/internal/serve/jobwait.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go, design/conventions/strategic-agents.md, design/conventions/work-management.md, design/system/kluster.md, design/system/pushing-from-the-board.md, design/system/strategic-agents.md, design/workflows/roles/curator.md, design/workflows/roles/orchestrator.md, docs/users/flai.md, docs/users/flaiover.md, flai/internal/roles/baseline/curator.md, flai/internal/roles/baseline/orchestrator.md, template/CHANGELOG.md, template/root/design/conventions/strategic-agents.md, template/root/design/conventions/work-management.md, template/root/design/workflows/roles/curator.md, template/root/design/workflows/roles/orchestrator.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4084
  priced_by: harness
  turns:
    - day: 2026-12-11
      test_runs: 6
      work: 71
  models:
    - model: claude-opus-5-5
      input: 7139
      output: 82420
      cache_read: 17408331
      cache_write: 650853
      cost: 10.3631
  strategic:
    - kind: orchestrator
      seconds: 157
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 26
          output: 188
          cache_read: 1085558
          cache_write: 164807
          cost: 0.4296
        - model: claude-sonnet-5-5
          input: 10
          output: 66
          cache_read: 132845
          cache_write: 56077
          cost: 0.1598
---
# S-0929 Every thread on a story closes when the story is accepted, cancelled, or archived, and none is opened on it after

## Goal

Once a story is accepted, cancelled, or archived, no thread on it or its tasks is left open, however the story got there. The operator asked for this on 2026-12-11. An open thread on an archived story is a `threads.archived` warning, which fails `flai check --strict` in the `system-flow check` workflow.

## Acceptance criteria

- [x] Cancelling a story or an epic, with `flai move`, the MCP tool `item_move`, or the dashboard, resolves every open or answered thread on it and on each item cancelled with it, with a reason naming the cancellation
- [x] The cancellation's dry run and its answer name the threads it resolves
- [x] Accepting and archiving still resolve every open or answered thread on what they archive (S-0277), on the story and its tasks, shown by a test for each
- [x] Opening a thread on a done, cancelled, or archived item, by its ID or its file's path, is refused through the CLI, the MCP server, and the dashboard, with an error that says to open it on a document or an open story instead
- [x] flai's own threads, such as a teardown's or a send back's, still open where they do today or on `system-flow.yaml`, and none is lost to that refusal
- [x] The role files, conventions, and documents that tell an agent to open a thread on a finished story, the curator's and the orchestrator's among them, say to anchor it elsewhere, in this repository and in `template/`
- [x] `docs/` and `design/system/` describe the behaviour

## Tasks
- T-3945 Refuse a thread on a finished item, and resolve the threads of a cancellation, in the threads package
- T-3946 A cancellation resolves its threads and names them in flai move, item_move, and the dashboard
- T-3947 flai's own threads open on system-flow.yaml when their story is finished
- T-3948 The roles, conventions, design, and docs say where a question about a finished story goes

## Notes

- `threads.ResolveOnItems` (`flai/internal/threads/archived.go`) already resolves on accept (`flai/cmd/accept.go`) and archive (`flai/cmd/archive.go`). Nothing calls it on a cancellation.
- The two threads that failed CI were both opened after their story was finished: TH-1232 by the orchestrator on S-0748, and TH-1388 by the curator on S-0893.
- Do not resolve TH-1388 as part of this story: it holds a question to the operator not yet answered, and closing it is theirs.

### Accepted by the orchestrator

- Verified: 1a459f86526ae54aec2d77f10dff877e7703aae4
- At: 2026-12-11T02:12:40Z

Verdict: the diff at 1a459f86526ae54aec2d77f10dff877e7703aae4 meets all seven criteria, and the close-out passed there.

- 1: flai/internal/threads/finished.go, flai/internal/threads/archived.go, flai/cmd/move_cancel.go, flai/internal/mcpserver/server.go, flai/cmd/move_cancel_test.go, flai/internal/mcpserver/cascade_test.go
- 2: flai/internal/preview/cancel.go, flai/cmd/move_cancel.go, flai/internal/mcpserver/server.go, flaiover/src/lib/components/CancelConfirm.svelte, flaiover/src/lib/components/CancelConfirm.svelte.test.ts
- 3: flai/cmd/accept_threads_test.go, flai/cmd/archive_test.go, flai/internal/threads/archived.go
- 4: flai/internal/threads/finished.go, flai/internal/threads/threads.go, flai/cmd/thread.go, flai/internal/mcpserver/folder.go, flai/internal/threads/finished_test.go
- 5: flai/internal/threads/finished.go, flai/internal/sendback/sendback.go, flai/internal/serve/kluster.go, flai/internal/serve/forge.go, flai/internal/serve/forgestatus.go, flai/internal/serve/jobwait.go, flai/internal/serve/agents_restart.go, flai/internal/mergequeue/bisect.go, flai/internal/sendback/finished_test.go, flai/internal/serve/kluster_test.go
- 6: design/workflows/roles/curator.md, design/workflows/roles/orchestrator.md, design/conventions/strategic-agents.md, design/conventions/work-management.md, template/root/design/workflows/roles/curator.md, template/root/design/workflows/roles/orchestrator.md, template/root/design/conventions/strategic-agents.md, template/root/design/conventions/work-management.md, flai/internal/roles/baseline/curator.md, flai/internal/roles/baseline/orchestrator.md, template/CHANGELOG.md
- 7: docs/users/flai.md, docs/users/flai-reference.md, docs/users/flaiover.md, design/system/flai-cli.md, design/system/workflow.md, design/system/flaiover-dashboard.md, design/system/kluster.md, design/system/pushing-from-the-board.md, design/system/strategic-agents.md, design/adrs/0365-no-thread-stays-open-on-a-finished-item-and-none-opens-on-one.md
