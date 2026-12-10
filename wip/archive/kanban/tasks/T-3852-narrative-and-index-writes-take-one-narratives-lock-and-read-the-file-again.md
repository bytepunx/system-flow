---
id: T-3852
type: task
nature: remediation
title: Narrative and index writes take one narratives lock and read the file again inside it
status: done
parent: S-0902
owner: alex
created: 2026-12-09T05:06:41Z
updated: 2026-12-10T02:57:42Z
transitions:
  - to: ready
    at: 2026-12-10T02:18:28Z
    by: system-flow
  - to: in-progress
    at: 2026-12-10T02:18:29Z
    by: system-flow
  - to: done
    at: 2026-12-10T02:57:42Z
    by: agent-S-0902
stream: S-0902
tags: [flai, concurrency]
touches: [flai/internal/workitem/narrative.go, flai/internal/workitem/itemlock.go, flai/internal/workitem/narrative_test.go]
usage:
  source: log
  seconds: 2353
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 61
      output: 19255
      cache_read: 3936186
      cache_write: 238522
      cost: 2.5341
---
# T-3852 Narrative and index writes take one narratives lock and read the file again inside it

## Work

`flai/internal/workitem/narrative.go` reads a narrative whole and saves it whole with no lock in `ReopenStream` (read 169, save 190), `LogStream` (204, 239), `WriteStreamState` (357, 402), and `AnswerOpenQuestion` (631, 731), and `OpenStream` stats then saves (121, 144). `WriteIndex` (759-811) rewrites `wip/agents/index.md` with no lock, though the MCP server, `flai serve`, and the CLI all call it (`flai/cmd/project.go:145`, `taskdone.go:753`, `itemedit.go:704`, `storystart/start.go:302`, `transition.go:177`, `narrative.go:408`). Two writers can each read, change, and save, and the later save drops the earlier one's change, such as a `## Current state` or a log entry.

Add a narratives lock beside the items lock in `flai/internal/workitem/itemlock.go`: `.flai-cache/narratives.lock`, taken through the same `lockFile` (`filelock.Lock`) with a bounded wait, as ADR-0184 has the items lock do. Keep it apart from the items lock and the board lock (ADR-0306), so that no caller that already holds one of them can deadlock on it. Take it in each function above around the read and the save, reading the file again inside it, and in `WriteIndex` around its listing and its write. `WriteStreamState` calls `WriteIndex` while it holds the lock: split `WriteIndex` into a locked entry and an unlocked inner write, so the lock is never taken twice.

Waits for no other task: it changes only `flai/internal/workitem`.

## Done when

- [ ] Every read-then-save of a narrative in `narrative.go`, and `WriteIndex`, holds `.flai-cache/narratives.lock` and reads the file again inside it.
- [ ] A test in `flai/internal/workitem/narrative_test.go` runs concurrent `LogStream` and `WriteStreamState` calls on one narrative and finds every log entry and the last state, failing without the lock.
- [ ] A test shows `WriteStreamState` writes the index without taking the lock twice.
- [ ] `scripts/flai-test.sh` passes for `flai/internal/workitem`.

## Notes
