---
id: T-3630
type: task
nature: improvement
title: The rebase and resolve job keeps a story in review whose rebase stopped only on two appends to one Go test file
status: done
parent: S-0857
owner: alex
created: 2026-11-27T23:58:25Z
updated: 2026-11-29T00:19:30Z
transitions:
  - to: ready
    at: 2026-11-29T00:10:20Z
    by: agent-S-0857
  - to: in-progress
    at: 2026-11-29T00:10:20Z
    by: agent-S-0857
  - to: done
    at: 2026-11-29T00:19:30Z
    by: agent-S-0857
stream: S-0857
tags: [go, serve]
touches: [flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/cmd/accept.go]
after: [T-3628]
usage:
  source: log
  seconds: 550
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 61
      output: 339
      cache_read: 2312081
      cache_write: 103231
      cost: 0.9322
---
# T-3630 The rebase and resolve job keeps a story in review whose rebase stopped only on two appends to one Go test file

## Work

Reproduce I-0409 through the acceptance's rebase and resolve job: a test beside `TestARebaseAndResolveWhoseRebaseConflictsAbortsItAndSendsTheStoryBack` where the story's branch and main each appended a test function after the same function in one `_test.go` file. It waits for T-3628, since the job settles the stop only once the sync it runs takes the Go merge. Add the Go merge to the kinds `conflictText` names as settled, so the send-back thread stays true.

## Done when

- The new test passes: the job's rebase ends clean, the close-out runs, and the story stays in review with both functions in the file.
- The existing send-back test still passes, and `conflictText` names the Go merge among what the rebase settles.
- `flai test flai/internal/serve` passes.

## Notes
