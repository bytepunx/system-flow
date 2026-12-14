---
id: T-4087
type: task
nature: remediation
title: flai thread resolve --finished sweeps the threads left open on finished items, and threads.archived reports them
status: done
parent: S-0965
owner: alex
created: 2026-12-14T20:34:57Z
updated: 2026-12-14T23:08:47Z
transitions:
  - to: ready
    at: 2026-12-14T22:53:35Z
    by: agent-S-0965
  - to: in-progress
    at: 2026-12-14T22:53:35Z
    by: agent-S-0965
  - to: done
    at: 2026-12-14T23:08:47Z
    by: agent-S-0965
stream: S-0965
tags: [cli]
touches: [flai/internal/threads/sweep.go, flai/internal/threads/sweep_test.go, flai/cmd/thread.go, flai/cmd/thread_test.go, flai/internal/check/check_records.go, flai/internal/check/check_test.go, flai/internal/check/scope_test.go]
after: [T-4086]
usage:
  source: log
  seconds: 912
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 83
      output: 28799
      cache_read: 5566802
      cache_write: 234227
      cost: 3.0573
---
# T-4087 flai thread resolve --finished sweeps the threads left open on finished items, and threads.archived reports them

## Work

Add a sweep for threads already left open on finished items, by an older flai or by a cancellation whose resolve failed after its commit. It waits for T-4083, because it finds a thread's story by the `story` field and the narrative anchor that task adds.

- In `flai/internal/threads/sweep.go`, find each thread open or answered whose item is done, cancelled, or archived. The item is found by its anchor's ID or item path, by its narrative anchor, or by its `story` field. Resolve each one with the reason `Resolved: <id> was <accepted|cancelled|archived>`.
- `flai thread resolve --finished` runs it. With `--dry-run` it names what it would resolve. With `--json` it lists them in `resolved_threads`. It needs no thread ID and refuses one given with the flag.
- Widen `threads.archived` in `check_records.go` to the same set: a thread open on a done or cancelled item, as well as an archived one. Its message names `flai thread resolve --finished`. Keep the rule's name, so the close-out's scope in `check/scope.go` still leaves it out outside the story.

## Done when

- `sweep_test.go` covers a thread on a cancelled story, one on a done story not yet archived, one on an archived story, a narrative-anchored one, and a `story`-field one on `system-flow.yaml`. The sweep resolves each, and leaves a thread on an open story alone.
- `thread_test.go` covers `flai thread resolve --finished`, with and without `--dry-run`, and its `--json`.
- `check_test.go` covers the widened `threads.archived` and its message.
- `flai test` on the changed paths passes.

## Notes
