---
id: T-3683
type: task
nature: remediation
title: Ask again once, at serve's start, an asked kluster deploy or checks run a restart left interrupted
status: done
parent: S-0862
owner: alex
created: 2026-11-29T08:53:08Z
updated: 2026-11-29T09:59:38Z
transitions:
  - to: ready
    at: 2026-11-29T09:07:04Z
    by: agent-S-0862
  - to: in-progress
    at: 2026-11-29T09:07:04Z
    by: agent-S-0862
  - to: done
    at: 2026-11-29T09:59:38Z
    by: agent-S-0862
stream: S-0862
tags: []
touches: [flai/internal/serve/kluster_requests.go, flai/internal/serve/kluster_requests_test.go, flai/internal/kluster/request.go, flai/internal/kluster/request_test.go]
after: [T-3681]
usage:
  source: log
  seconds: 3154
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 44
      output: 19355
      cache_read: 3409155
      cache_write: 204521
      cost: 2.174
---
# T-3683 Ask again once, at serve's start, an asked kluster deploy or checks run a restart left interrupted

## Work

Build the ask again T-3681's ADR decides for the jobs a story's agent asks for. It waits for T-3681, whose ADR it builds; it shares no file with T-3682, so the two run together.

- Give `kluster.Request` and the asked job an `again` mark, which an older flai ignores.
- In `sweepAsked`, when serve's start ends an asked deploy or checks run `interrupted`, write one request for the same story, kind, and asker, marked `again`, unless the job was itself asked again, a request of the story already waits, or the story has left the state the job needs.
- Journal that the job was asked again, so the agent's `kluster` event with `interrupted` is followed by the new job's.
- Test it in `kluster_requests_test.go` beside the interrupted-job tests, and the new field's round trip in `request_test.go`.

## Done when

- An asked job a restart cut runs again once without its agent, and a second interruption is not asked again, each with a test.
- `flai test` passes on the changed paths.

## Notes
