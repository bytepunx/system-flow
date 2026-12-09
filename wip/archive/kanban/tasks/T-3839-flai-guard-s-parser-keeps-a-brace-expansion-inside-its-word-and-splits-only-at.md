---
id: T-3839
type: task
nature: remediation
title: flai guard's parser keeps a brace expansion inside its word and splits only at a group's braces
status: done
parent: S-0913
owner: alex
created: 2026-12-09T05:05:53Z
updated: 2026-12-09T16:04:49Z
transitions:
  - to: ready
    at: 2026-12-09T15:47:20Z
    by: agent-S-0913
  - to: in-progress
    at: 2026-12-09T15:47:21Z
    by: agent-S-0913
  - to: done
    at: 2026-12-09T16:04:49Z
    by: agent-S-0913
stream: S-0913
tags: [flai, guard]
touches: [flai/internal/guard/guard_shell.go, flai/internal/guard/guard_test.go, flai/internal/guard/kluster_test.go, flai/internal/guard/guard_rules.go]
usage:
  source: log
  seconds: 1048
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 26
      output: 3113
      cache_read: 3045681
      cache_write: 44745
      cost: 1.0295
---
# T-3839 flai guard's parser keeps a brace expansion inside its word and splits only at a group's braces

## Work

First layer: it waits for no task. The other two describe and close what it builds.

In `parse` in `flai/internal/guard/guard_shell.go`, stop splitting a simple command at every `{` and `}` outside quotes. Split at them only where they are a group's reserved words:

- `{` as a word of its own where a command begins.
- `}` as a word of its own where a command begins, after `;`, `&`, a newline, or blanks after one.

Anywhere else a brace is part of the word, so `flai/internal/kluster/{deploy.go,request.go}` stays one word. Keep `{}` a word, as find and xargs use it.

Write the proposal in the narrative's `## Decisions` before building it, as the story's goal asks.

Add cases to `TestCommandsKeepARedirectionWhole` in `flai/internal/guard/guard_test.go`:

- a line with two brace expansions stays one command.
- `{ a; b; }` and `f() { a; }` still split.

In `flai/internal/guard/kluster_test.go`, reproduce I-0434 for a story's agent with a line like `wc -l flai/internal/serve/{kluster.go,request.go} flai/internal/kluster/{deploy.go,request.go}`, and check that `{ kluster up; }` is still refused.

## Done when

- The I-0434 line passes the guard for a story's agent.
- A group's braces still split, and `{ kluster up; }` is still refused.
- `flai test flai/internal/guard` passes.

## Notes
