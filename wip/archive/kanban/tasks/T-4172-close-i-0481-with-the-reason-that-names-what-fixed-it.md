---
id: T-4172
type: task
nature: remediation
title: Close I-0481 with the reason that names what fixed it
status: done
parent: S-0993
owner: alex
created: 2026-12-17T08:31:27Z
updated: 2026-12-17T12:04:39Z
transitions:
  - to: ready
    at: 2026-12-17T12:04:28Z
    by: agent-S-0993
  - to: in-progress
    at: 2026-12-17T12:04:28Z
    by: agent-S-0993
  - to: done
    at: 2026-12-17T12:04:39Z
    by: agent-S-0993
stream: S-0993
tags: [issues]
touches: [design/issues/I-0481-flai-serve-answers-a-story-s-kluster-teardown-with-a-waiting-checks-job-of.md]
after: [T-4160, T-4163, T-4168]
usage:
  source: log
  seconds: 11
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 6
      output: 1568
      cache_read: 596518
      cache_write: 17385
      cost: 0.2613
---
# T-4172 Close I-0481 with the reason that names what fixed it

## Work

Close I-0481 with `flai issue close I-0481 --reason "<what fixed it>"`, the story's second criterion. Name the fix as built: what a teardown request is answered with now, that an agent's request in progress takes the place of a waiting look job, and that a look queues no checks job behind the story's own deploy at that head. Name the tests that reproduce the instance. It waits for the three tasks before it, because the reason names what they built and the issue is closed only once the fix and its documentation are in.

## Done when

- I-0481's status is closed, with a reason naming the fix and its tests.
- `flai check --strict` passes.

## Notes
