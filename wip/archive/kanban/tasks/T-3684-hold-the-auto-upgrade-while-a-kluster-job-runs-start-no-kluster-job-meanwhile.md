---
id: T-3684
type: task
nature: remediation
title: Hold the auto-upgrade while a kluster job runs, start no kluster job meanwhile, and hold and put back an asked kluster request as a close-out's is
status: done
parent: S-0862
owner: alex
created: 2026-11-29T08:53:15Z
updated: 2026-11-29T10:19:19Z
transitions:
  - to: ready
    at: 2026-11-29T10:00:07Z
    by: agent-S-0862
  - to: in-progress
    at: 2026-11-29T10:00:07Z
    by: agent-S-0862
  - to: done
    at: 2026-11-29T10:19:19Z
    by: agent-S-0862
stream: S-0862
tags: []
touches: [flai/internal/serve/upgrade.go, flai/internal/serve/upgrade_test.go, flai/internal/serve/serve.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go, flai/internal/serve/kluster_requests.go, flai/internal/serve/kluster_requests_test.go, flai/internal/kluster/request.go, flai/internal/kluster/request_test.go, flai/internal/mcpserver/kluster.go, flai/internal/mcpserver/kluster_test.go, flai/cmd/kluster.go, flai/cmd/kluster_test.go, flai/cmd/checks_test.go, flai/internal/inbox/events.go, flai/internal/inbox/events_test.go, flai/internal/hostapi/kluster.go, flai/internal/hostapi/kluster_test.go]
after: [T-3682, T-3683]
usage:
  source: log
  seconds: 1152
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 142
      output: 62436
      cache_read: 10997059
      cache_write: 659733
      cost: 7.0126
---
# T-3684 Hold the auto-upgrade while a kluster job runs, start no kluster job meanwhile, and hold and put back an asked kluster request as a close-out's is

## Work

Join the kluster pass to the ADR-0320 drain, as T-3681's ADR decides. It waits for T-3682 and T-3683, since it changes `kluster.go`, `kluster_requests.go`, and `request.go` after them.

- In `serve.go`, pass the `jobDrain` to `newKlusterPass`, and have the pass's worker `begin` and `end` the drain around each job it runs.
- While the drain holds, start no review job and hold each asked request, answering it at once, `held` with the release it waits for, and put the held requests back at the first look the drain no longer holds, as `verifyjob.go` holds and puts back a close-out's.
- Give `kluster.Answer` the `held` mark, and have the MCP tools `kluster_deploy` and `kluster_checks`, `flai kluster deploy --job`, and `flai checks run --job` answer a held request as an answer, not an error, printing its reason and exiting 0, as `verify` does under ADR-0320 §2.
- Keep the 45-minute bound and its logs in `upgrade.go`, and name kluster jobs in the wait's log line.
- Test in `upgrade_test.go` that the upgrade waits for a running kluster job and stops waiting after the bound, in `kluster_test.go` and `kluster_requests_test.go` that no job starts and an asked request is held and put back, and in the MCP and command tests that a held answer is printed and exits 0.

## Done when

- The auto-upgrade waits for a running kluster deploy or checks run, at most 45 minutes, with tests.
- No kluster job starts while the drain holds, and a held asked request runs after the restart, with tests.
- `flai test` passes on the changed paths.

## Notes
