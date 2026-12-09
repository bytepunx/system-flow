---
id: T-3898
type: task
nature: improvement
title: flai serve sends the resolve notification with step state once a state's runs job is recorded, with a test
status: done
parent: S-0910
owner: alex
created: 2026-12-09T05:08:55Z
updated: 2026-12-09T17:15:33Z
transitions:
  - to: ready
    at: 2026-12-09T17:04:14Z
    by: system-flow
  - to: in-progress
    at: 2026-12-09T17:05:41Z
    by: system-flow
  - to: done
    at: 2026-12-09T17:15:33Z
    by: agent-S-0910
stream: S-0910
tags: [flai, serve]
touches: [flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/serve/autoresolve.go, design/system/flai-cli.md]
after: [T-3897]
usage:
  source: log
  seconds: 592
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 14
      output: 1880
      cache_read: 1669593
      cache_write: 21629
      cost: 0.5173
---
# T-3898 flai serve sends the resolve notification with step state once a state's runs job is recorded, with a test

## Work

Build the flai side of the decision T-3897 records; it waits for T-3897 because it builds what that ADR decides, the notification's step name included.

- In `startState` (`flai/internal/serve/statejob.go`), once the job's record is written, send the channel notification `resolve` for the story with step `state`, through `tellResolve` (`flai/internal/serve/autoresolve.go`) or a sibling of it. Send nothing when the start is refused or no record is written.
- Add a test in `flai/internal/serve/statejob_test.go` beside the existing state-job tests that captures `ResolveChanged`, as `autoresolve_test.go` does, and asserts one notification with the story and step `state` after the record exists, and none for a refused start.
- Add `state` to the notification's steps in `design/system/flai-cli.md`, the paragraph **The notification.** that lists `rebase`, `close-out`, and `ended`, with the ADR's link.

## Done when

- A state job's start sends `resolve` with its story and step `state`, after its record is written, and the new test shows it.
- `flai test` on the changed paths passes.
- `design/system/flai-cli.md` names the step.

## Notes
