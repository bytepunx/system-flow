---
id: T-4083
type: task
nature: remediation
title: A thread flai moves to system-flow.yaml records its story, and a narrative anchor names its story
status: done
parent: S-0965
owner: alex
created: 2026-12-14T20:34:42Z
updated: 2026-12-14T22:35:31Z
transitions:
  - to: ready
    at: 2026-12-14T22:21:54Z
    by: agent-S-0965
  - to: in-progress
    at: 2026-12-14T22:21:55Z
    by: agent-S-0965
  - to: done
    at: 2026-12-14T22:35:31Z
    by: agent-S-0965
stream: S-0965
tags: [cli]
touches: [flai/internal/threads/threads.go, flai/internal/threads/threads_test.go, flai/internal/threads/finished.go, flai/internal/threads/finished_test.go, flai/internal/threads/archived.go, flai/internal/threads/archived_test.go, flai/internal/workitem/front-matter-fields.txt]
usage:
  source: log
  seconds: 816
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 68
      output: 23592
      cache_read: 4560286
      cache_write: 191877
      cost: 2.5046
---
# T-4083 A thread flai moves to system-flow.yaml records its story, and a narrative anchor names its story

## Work

Give the threads package a way to tell which story a thread is about when its anchor is not the story's item. Every later task builds on this, so it waits for nothing.

- When `threads.NewByFlai` opens a thread on `system-flow.yaml` because its story has finished, record the story on the thread in a front matter field, such as `story: S-nnnn`. `Thread` gains the field, and `StoryOf` returns it.
- `ResolveAnchor` gives a thread anchored on a story's narrative, `wip/agents/S-nnnn.md` or its archived copy, that story as its item. ADR-0365 §2 then refuses a new thread on the narrative of a finished story, as it refuses one on the story itself.
- `ResolveOnItems`, `ResolveCancelled`, and the acceptance's resolve then also resolve a thread whose `story` field or narrative anchor names an item they resolve. They keep the entry words they use now.
- A thread file without the field reads as before.

## Done when

- A thread `NewByFlai` opens on `system-flow.yaml` for a finished story carries `story:` with that story's ID, and `StoryOf` returns it.
- A thread anchored on `wip/agents/S-nnnn.md` resolves to S-nnnn as its item.
- `ResolveOnItems` resolves both kinds when it is given the story, as tests in `finished_test.go` and `archived_test.go` show.
- `go test ./internal/threads/...` passes, and `flai test` on the changed paths passes.

## Notes
