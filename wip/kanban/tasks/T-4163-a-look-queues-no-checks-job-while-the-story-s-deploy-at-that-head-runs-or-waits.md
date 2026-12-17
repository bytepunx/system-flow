---
id: T-4163
type: task
nature: remediation
title: A look queues no checks job while the story's deploy at that head runs or waits, and logs a look job it refuses unrun
status: done
parent: S-0993
owner: alex
created: 2026-12-17T08:31:13Z
updated: 2026-12-17T12:03:14Z
transitions:
  - to: ready
    at: 2026-12-17T11:54:24Z
    by: agent-S-0993
  - to: in-progress
    at: 2026-12-17T11:54:24Z
    by: agent-S-0993
  - to: done
    at: 2026-12-17T12:03:14Z
    by: agent-S-0993
stream: S-0993
tags: [flai, serve, kluster]
touches: [flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go]
usage:
  source: log
  seconds: 530
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 56
      output: 254
      cache_read: 2380815
      cache_write: 205256
      cost: 1.0476
---
# T-4163 A look queues no checks job while the story's deploy at that head runs or waits, and logs a look job it refuses unrun

## Work

Two changes in `flai/internal/serve/kluster.go` that I-0481 names.

- `klusterPass.enqueue` skips a look's job only when a running job has the same kind, story, and head. So `lookReview` queued a second checks job for S-0093 while the story's deploy, whose checks run as its tail, was still running at that head. Make it skip a checks job while a deploy of the same story at the same head runs or waits, since that deploy runs the checks once it passes. Put the rule in `enqueue`, or in `lookReview` before it calls `enqueue`, wherever the existing tests read it more plainly.
- `klusterPass.runIn` ends a look's deploy or checks job `refused` for a story that left the state since the job was queued, and `run` tells no one, because no agent asked for it. Log it at info, with the story, kind, job id, and reason, as `kluster job not run`, so the serve log says why the job ended.

Add tests in `flai/internal/serve/kluster_test.go`: one where a look finds the story needing checks while its deploy at that head runs, and queues nothing; one where the deploy runs at an older head, and the look still queues its job.

This task waits for none: it shares no file with the first task.

## Done when

- A look queues no checks job of a story while a deploy of that story at the same head runs or waits, and a test shows it.
- A look's job that `runIn` refuses because its story left the state is logged with its reason.
- `flai test flai/internal/serve/kluster.go flai/internal/serve/kluster_test.go` passes.

## Notes
