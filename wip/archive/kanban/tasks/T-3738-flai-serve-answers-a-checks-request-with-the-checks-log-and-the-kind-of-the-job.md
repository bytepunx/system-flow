---
id: T-3738
type: task
nature: remediation
title: flai serve answers a checks request with the checks log and the kind of the job that answered it
status: done
parent: S-0882
owner: alex
created: 2026-12-07T23:38:57Z
updated: 2026-12-07T23:59:16Z
transitions:
  - to: ready
    at: 2026-12-07T23:41:25Z
    by: agent-S-0882
  - to: in-progress
    at: 2026-12-07T23:41:30Z
    by: agent-S-0882
  - to: done
    at: 2026-12-07T23:59:16Z
    by: agent-S-0882
stream: S-0882
tags: [flai]
touches: [flai/internal/kluster/request.go, flai/internal/serve/kluster_requests.go, flai/internal/serve/kluster_requests_test.go, flai/internal/hostapi/kluster.go, flai/internal/hostapi/kluster_test.go, design/system/kluster.md]
usage:
  source: log
  seconds: 1066
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 40
      output: 10060
      cache_read: 2333975
      cache_write: 102832
      cost: 1.335
---
# T-3738 flai serve answers a checks request with the checks log and the kind of the job that answered it

## Work

- In `flai/internal/serve/kluster_requests.go`, make `klusterPass.found` give `Log` as `p.logOf(file.Kind, root, ns)`, so a checks request answered by a waiting or running job gets the checks runs' log folder, not the namespace's deploy log folder.
- Add `JobKind` (`job_kind`) to `kluster.Answer` in `flai/internal/kluster/request.go`: the kind of the job that answered, set in `found` and wherever a request queues a job.
- Carry it into the host API's `KlusterAsked` in `flai/internal/hostapi/kluster.go` as `job_kind`. Make `describeKlusterAsked` name the job's kind when it differs from the request's, such as "answered with S-0092's deploy job …, whose checks run as its tail".
- Add a test to `flai/internal/serve/kluster_requests_test.go` that reproduces I-0448: a checks request for a story in review while its deploy job runs is answered with that job, `job_kind` `deploy`, `started` false, and the checks log folder. Add a test to `flai/internal/hostapi/kluster_test.go` for `job_kind` in `KlusterAsked`.
- Update `design/system/kluster.md` § The requests (the answer's fields) and the `KlusterAsked` table under § The host methods.

Waits for nothing: it is the first layer.

## Done when

- A checks request answered with a story's deploy job carries `job_kind` `deploy` and the checks runs' log folder, and the new tests prove it.
- `kluster.Answer` and `KlusterAsked` carry `job_kind`, and `design/system/kluster.md` lists it.
- `flai test` passes on the changed paths.

## Notes
