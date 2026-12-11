---
id: S-0929
type: story
nature: remediation
title: Every thread on a story closes when the story is accepted, cancelled, or archived, and none is opened on it after
status: in-progress
owner: alex
created: 2026-12-11T01:02:12Z
updated: 2026-12-11T01:44:06Z
transitions:
  - to: ready
    at: 2026-12-11T01:02:18Z
    by: system-flow
  - to: in-progress
    at: 2026-12-11T01:02:23Z
    by: agent-S-0929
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
  seconds: 2495
  estimated: true
  priced_by: estimate
  turns:
    - day: 2026-12-11
      test_runs: 6
      work: 46
  models:
    - model: claude-opus-5-5
      input: 108
      output: 378
      cache_read: 9432641
      cache_write: 637503
      cost: 3.9953
---
# S-0929 Every thread on a story closes when the story is accepted, cancelled, or archived, and none is opened on it after

## Goal

Once a story is accepted, cancelled, or archived, no thread on it or its tasks is left open, however the story got there. The operator asked for this on 2026-12-11. An open thread on an archived story is a `threads.archived` warning, which fails `flai check --strict` in the `system-flow check` workflow.

## Acceptance criteria

- [ ] Cancelling a story or an epic, with `flai move`, the MCP tool `item_move`, or the dashboard, resolves every open or answered thread on it and on each item cancelled with it, with a reason naming the cancellation
- [ ] The cancellation's dry run and its answer name the threads it resolves
- [ ] Accepting and archiving still resolve every open or answered thread on what they archive (S-0277), on the story and its tasks, shown by a test for each
- [ ] Opening a thread on a done, cancelled, or archived item, by its ID or its file's path, is refused through the CLI, the MCP server, and the dashboard, with an error that says to open it on a document or an open story instead
- [ ] flai's own threads, such as a teardown's or a send back's, still open where they do today or on `system-flow.yaml`, and none is lost to that refusal
- [ ] The role files, conventions, and documents that tell an agent to open a thread on a finished story, the curator's and the orchestrator's among them, say to anchor it elsewhere, in this repository and in `template/`
- [ ] `docs/` and `design/system/` describe the behaviour

## Tasks
- T-3945 Refuse a thread on a finished item, and resolve the threads of a cancellation, in the threads package
- T-3946 A cancellation resolves its threads and names them in flai move, item_move, and the dashboard
- T-3947 flai's own threads open on system-flow.yaml when their story is finished
- T-3948 The roles, conventions, design, and docs say where a question about a finished story goes

## Notes

- `threads.ResolveOnItems` (`flai/internal/threads/archived.go`) already resolves on accept (`flai/cmd/accept.go`) and archive (`flai/cmd/archive.go`). Nothing calls it on a cancellation.
- The two threads that failed CI were both opened after their story was finished: TH-1232 by the orchestrator on S-0748, and TH-1388 by the curator on S-0893.
- Do not resolve TH-1388 as part of this story: it holds a question to the operator not yet answered, and closing it is theirs.
