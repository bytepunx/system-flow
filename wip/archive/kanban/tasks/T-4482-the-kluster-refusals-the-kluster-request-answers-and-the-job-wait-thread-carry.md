---
id: T-4482
type: task
nature: improvement
title: The kluster refusals, the kluster request answers, and the job wait thread carry Turn on, Deploy, Run the checks, or Start the cluster
status: done
parent: S-1033
owner: alex
created: 2026-12-23T20:55:13Z
updated: 2026-12-24T07:35:14Z
transitions:
  - to: ready
    at: 2026-12-24T07:02:28Z
    by: agent-S-1033
  - to: in-progress
    at: 2026-12-24T07:02:29Z
    by: agent-S-1033
  - to: done
    at: 2026-12-24T07:35:14Z
    by: agent-S-1033
stream: S-1033
tags: [cli]
touches: [flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go, flai/internal/serve/kluster_requests.go, flai/internal/serve/kluster_requests_test.go, flai/internal/serve/jobwait.go, flai/internal/serve/jobwait_test.go, flai/internal/kluster/request.go, flai/internal/kluster/request_test.go, flai/internal/serve/kluster_checks.go]
after: [T-4392, T-4393]
usage:
  source: log
  seconds: 1965
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 797
      output: 70646
      cache_read: 13952457
      cache_write: 621335
      cost: 7.7251
---
# T-4482 The kluster refusals, the kluster request answers, and the job wait thread carry Turn on, Deploy, Run the checks, or Start the cluster

## Work

Carry the actions of inventory rows A12 and B66–B73, which TH-1582 group 2b added to this story (`design/system/flaiover-dashboard.md` § Actions a message carries):

- `klusterSkip` and `runIn` (B66) and `checksHostOf` (B69) in `flai/internal/serve/kluster.go`, and `answerRequest` (B72) in `kluster_requests.go`: `settings.action` for `kluster` or `checks`.
- `checksAt` (B70): `settings.check`.
- `checksJob` and `deployFirst` (B67, through `kluster_requests.go`): `kluster.deploy`, then `checks.run`.
- `healFor` (B68): `kluster.up`. `deployOnce` (B71): `kluster.deploy`.
- `waitText` in `flai/internal/serve/jobwait.go` (A12): `kluster.deployments` and `checks.status` for the operator. The agent's `flai move --reason` keeps its words.

Add constructors for `settings.action` and `settings.check` to `flai/internal/actions/action.go` if S-1034's T-4397 has not landed them. The `flai stream open` step of B71 and B73 is left to S-1043.

## Done when

- [ ] Each function above returns or writes its actions with the right method and parameters, and the operator's words name no command.
- [ ] Tests in `kluster_test.go`, `kluster_requests_test.go`, and `jobwait_test.go` find each action.

## Notes

Added by planner-E-0043 on 2026-12-23 for TH-1582 group 2b. It waits for T-4393, which changes `kluster.go` first.
