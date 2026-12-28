---
id: T-4576
type: task
nature: remediation
title: Each answered thread in the inbox carries its ID, its item, and one line, so that task_done's answer stays within ADR-0179's limit
status: done
parent: S-1062
owner: alex
created: 2026-12-28T21:49:32Z
updated: 2026-12-28T22:02:23Z
transitions:
  - to: ready
    at: 2026-12-28T21:49:35Z
    by: agent-S-1062
  - to: in-progress
    at: 2026-12-28T21:49:37Z
    by: agent-S-1062
  - to: done
    at: 2026-12-28T22:02:23Z
    by: agent-S-1062
stream: S-1062
tags: [cli]
touches: [flai/internal/inbox/inbox.go, flai/internal/inbox/inbox_test.go, flai/internal/taskdone/taskdone_test.go, flai/internal/mcpserver/task_test.go, flai/internal/mcpserver/inbox_test.go, flai/cmd/task_done.go, flai/cmd/task_done_test.go, docs/users/flai-reference.md, docs/users/flai.md, design/system/flai-cli.md, design/system/agent-narrative.md]
usage:
  source: log
  seconds: 766
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 119
      output: 9382
      cache_read: 1757457
      cache_write: 101938
      cost: 1.1266
---
# T-4576 Each answered thread in the inbox carries its ID, its item, and one line, so that task_done's answer stays within ADR-0179's limit

## Work

The close-out at f948df7 failed `TestRunFitsTheAnswerByShorteningTheStorysThreads`. The fixture has 30 threads the story's agent opened and the operator answered, each with a long last entry. With the `answered` list, which Fit never cuts, the answer comes to 42,037 bytes indented, over ctxpack.PartLimit (ADR-0179).

Each `AnsweredThread` repeats what the answer already holds: `title` is in `threads`, and `answer` is in `line` too. Drop both and keep `id`, `on`, and `line`. Make the line `TH-nnnn is <Describe()>: once you have carried the answer out, resolve it with thread_resolve and a reason naming the answer and what you did; the move to review resolves it otherwise`, without the doubled "answered" and the repeated ID. Update the tests, the help, the reference, and the four documents that name the fields or quote the line.

## Done when

- `TestRunFitsTheAnswerByShorteningTheStorysThreads` passes in the integration tier, and so do the S-1062 tests in inbox, taskdone, mcpserver, and cmd.
- The help, the reference, `flai-cli.md`, `flai.md`, and `agent-narrative.md` name the fields `id`, `on`, and `line`, and quote the new line.

## Notes

Found by S-1062's close-out on 2026-12-28.
