---
id: T-3907
type: task
nature: feature
title: flai serve tells the dashboard when a story's kluster job or checks run starts and ends, and flaiover relays it to the browser, with tests
status: done
parent: S-0921
owner: alex
created: 2026-12-09T17:21:48Z
updated: 2026-12-09T18:31:31Z
transitions:
  - to: ready
    at: 2026-12-09T18:19:07Z
    by: agent-S-0921
  - to: in-progress
    at: 2026-12-09T18:19:08Z
    by: agent-S-0921
  - to: done
    at: 2026-12-09T18:31:31Z
    by: agent-S-0921
stream: S-0921
tags: [flai, serve, flaiover]
touches: [flai/internal/serve/jobwatch.go, flai/internal/serve/jobwatch_test.go, flai/internal/serve/serve.go, design/system/flai-cli.md, flaiover/src/lib/server/agent.ts, flaiover/src/lib/server/agent.test.ts, flaiover/src/lib/server/events-socket.ts, flaiover/src/lib/server/events-socket.test.ts, flaiover/src/lib/events.ts, flaiover/src/lib/events.test.ts, flaiover/src/lib/server/repo.ts, flaiover/src/lib/server/project-events.test.ts]
after: [T-3906]
usage:
  source: log
  seconds: 743
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 416
      output: 37615
      cache_read: 6475106
      cache_write: 207926
      cost: 3.3073
---
# T-3907 flai serve tells the dashboard when a story's kluster job or checks run starts and ends, and flaiover relays it to the browser, with tests

## Work

Build the notifications [ADR-0357](../../../design/adrs/0357-a-story-s-card-names-its-running-deploy-and-checks-run-flai-serve-tells-the.md) §2 names. It waits for T-3905, whose names these are, and for T-3906, which moves the checks state into `flai/internal/checksstate`, which this task reads.

- Add a pass in a new file, `flai/internal/serve/jobwatch.go`, that looks once a second at the project's kluster job (`kluster.Running`, the namespace's record) and its stories' checks states (`checksstate`), compares them with its last look, and sends `kluster` `{project, kind, story, namespace, step}` and `checks` `{project, story, step}` through the project's channel, with `outcome` on an end, as `tellResolve` sends `resolve` (`flai/internal/serve/autoresolve.go`). Its first look tells nothing. Nothing is told without a dashboard.
- Start it per project in `flai/internal/serve/serve.go` beside the verify pass, with `r.client.Notify`, stopped with the project.
- Test in `flai/internal/serve/jobwatch_test.go` with a fake notify and a clock: a deploy's start, each step, and its end with its outcome; a checks run's start, each check, and its end; a checks state left running by a dead process ends with no outcome; the first look tells nothing.
- In flaiover, relay both from the agent channel (`flaiover/src/lib/server/agent.ts`) onto the live-events socket as new arms of the message union in `flaiover/src/lib/server/events-socket.ts`, `{type: "kluster", story, kind, step}` and `{type: "checks", story, step}`, and add `kluster(story, kind, step)` and `checks(story, step)` listeners in `flaiover/src/lib/events.ts`, with tests beside each, following how `resolve` is relayed.
- Describe the two notifications under `design/system/flai-cli.md`'s paragraph that lists the channel's notifications, each in a sentence of its own, with the ADR's link.

## Done when

- A story's kluster job and checks run each send their notification as they start, move on, and end, a browser listening on the live-events socket receives it with the story, kind, and step, and the tests show both sides.

## Notes

The pass replaces the planner's sends from `kluster_requests.go` and `checks.go`: ADR-0357 chose a look because a checks run from the dashboard or a shell runs in its own process, which has no channel.
