---
id: T-4082
type: task
nature: improvement
title: Skip a story in review an open thread holds in flai serve's own rebase and resolve request, with a test of S-0940's case
status: done
parent: S-0961
owner: alex
created: 2026-12-14T20:34:39Z
updated: 2026-12-14T22:12:40Z
transitions:
  - to: ready
    at: 2026-12-14T21:55:35Z
    by: agent-S-0961
  - to: in-progress
    at: 2026-12-14T21:55:35Z
    by: agent-S-0961
  - to: done
    at: 2026-12-14T22:12:40Z
    by: agent-S-0961
stream: S-0961
tags: [flai, serve]
touches: [flai/internal/serve/autoresolve.go, flai/internal/serve/autoresolve_test.go, flai/internal/preview/orchestrator.go]
after: [T-4081]
usage:
  source: log
  seconds: 1025
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 46
      output: 398
      cache_read: 1729939
      cache_write: 230155
      cost: 0.7865
---
# T-4082 Skip a story in review an open thread holds in flai serve's own rebase and resolve request, with a test of S-0940's case

## Work

In `lookBehind` (`flai/internal/serve/autoresolve.go`), skip a story in review while a thread on it or on one of its tasks is open or answered, as the ADR T-4081 writes says. Read the threads by the rule the acceptance preview's step 4 uses for `thread_open` and `own_thread_open` (`flai/internal/preview/orchestrator.go`). Prefer one function both call, so that the two rules cannot drift. A thread that cannot be read skips the story and logs a warning, as the other skips do. Leave `p.auto.asked` unchanged on a skip, so that the first look after the thread is resolved asks at main's head then. Update the doc comments of `lookBehind` and the file's header to name the skip and the ADR.

In `autoresolve_test.go`, add the case "a thread on the story is open", and one for a thread on a task, to `TestAStoryBehindMainIsNotAskedForWhileSomethingElseHasIt`. Add a test that reproduces S-0940: a story behind main with an open thread is not asked at two main heads, and once the thread is resolved, one look asks once at the current head.

It waits for T-4081: the code cites the ADR's number and implements its rule.

## Done when

- `lookBehind` writes no request and journals no `asked` for a story in review that an open or answered thread on it or a task of it holds, and asks once at main's head after the thread is resolved.
- The new tests fail without the change and pass with it.
- `flai test` passes on the changed paths.

## Notes
