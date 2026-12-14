---
id: T-4084
type: task
nature: improvement
title: Say in flai-cli.md and the user guide that flai serve's own rebase and resolve leaves a story an open thread holds
status: done
parent: S-0961
owner: alex
created: 2026-12-14T20:34:44Z
updated: 2026-12-14T22:12:25Z
transitions:
  - to: ready
    at: 2026-12-14T21:55:35Z
    by: agent-S-0961
  - to: in-progress
    at: 2026-12-14T21:55:35Z
    by: agent-S-0961
  - to: done
    at: 2026-12-14T22:12:25Z
    by: agent-S-0961
stream: S-0961
tags: [docs, design]
touches: [design/system/flai-cli.md, docs/users/flai.md]
after: [T-4081]
usage:
  source: log
  seconds: 1010
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 22
      output: 158
      cache_read: 753412
      cache_write: 42671
      cost: 0.3194
---
# T-4084 Say in flai-cli.md and the user guide that flai serve's own rebase and resolve leaves a story an open thread holds

## Work

In `design/system/flai-cli.md`, under Rebase and resolve on its own (S-0867), The request, add to the list of what it skips a story a thread on it or one of its tasks holds, open or answered. Say that the first look after the thread is resolved asks at main's head then, and link the ADR T-4081 writes.

In `docs/users/flai.md`, in the paragraph that begins "`flai serve` asks for a rebase and resolve on its own", add the same skip in the user's words: a story waiting on your answer on a thread is rebased once you resolve it, not at each acceptance meanwhile. Link the ADR there too.

It waits for T-4081, whose ADR path both documents link. It runs beside T-4082: they share no file.

## Done when

- Both sections name the skip and link the new ADR.
- The markdown lint and `flai check --strict` pass on both files.

## Notes
