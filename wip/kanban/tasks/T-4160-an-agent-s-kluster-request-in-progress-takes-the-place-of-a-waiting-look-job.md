---
id: T-4160
type: task
nature: remediation
title: An agent's kluster request in progress takes the place of a waiting look job, and a teardown is answered only with a teardown or a running job
status: done
parent: S-0993
owner: alex
created: 2026-12-17T08:31:08Z
updated: 2026-12-17T11:54:06Z
transitions:
  - to: ready
    at: 2026-12-17T11:44:35Z
    by: agent-S-0993
  - to: in-progress
    at: 2026-12-17T11:44:35Z
    by: agent-S-0993
  - to: done
    at: 2026-12-17T11:54:06Z
    by: agent-S-0993
stream: S-0993
tags: [flai, serve, kluster]
touches: [flai/internal/serve/kluster_requests.go, flai/internal/serve/kluster_requests_test.go]
usage:
  source: log
  seconds: 571
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 38
      output: 256
      cache_read: 1622879
      cache_write: 182779
      cost: 0.7315
---
# T-4160 An agent's kluster request in progress takes the place of a waiting look job, and a teardown is answered only with a teardown or a running job

## Work

Change the "one job per story" rule in `klusterPass.answerRequest` (`flai/internal/serve/kluster_requests.go`, the `found` test after `p.jobOf(story)`), which today answers a request with any waiting job of the story whatever its kind (I-0481).

- A teardown request is answered with a job of its story only when that job runs, or is a teardown that waits. Otherwise it is queued.
- A request from the story's agent, of any kind, for a story in progress takes the place of a waiting job of the story that no agent asked for (`!waiting.asked()`), such as a checks job a look queued while the story was in review. The look's job would be refused unrun at `runIn` for a story in progress, so nothing is lost. Extend `queueAsked`, or add a step before it, so that it removes or replaces that look job rather than only one of the same kind.
- Keep the rest of the rule: a checks request is still answered with a deploy of the story that the agent asked for and that waits or runs, whose checks run as its tail; a deploy at a newer head still takes the place of the waiting deploy.

Add tests in `flai/internal/serve/kluster_requests_test.go` that reproduce I-0481's instance: a look's checks job of the story waits behind another story's deploy, the story is moved back to in-progress, and a teardown request is queued as a teardown, with `started` true and `job_kind` teardown, not answered with the checks job. Add one for a deploy request in the same state, and one showing a teardown is still answered with the story's running job.

This task waits for none.

## Done when

- A teardown request while a look's checks job of its story waits queues a teardown in that job's place, and a test shows it.
- A teardown request while a job of its story runs, or a teardown of it waits, is still answered with that job, and a test shows it.
- `flai test flai/internal/serve/kluster_requests.go flai/internal/serve/kluster_requests_test.go` passes.

## Notes
