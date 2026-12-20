---
id: T-4346
type: task
nature: remediation
title: A test calls each upgrade method and settings.harness_test through the channel with the project field the dashboard adds
status: done
parent: S-1023
owner: alex
created: 2026-12-20T12:15:45Z
updated: 2026-12-20T13:09:44Z
transitions:
  - to: ready
    at: 2026-12-20T12:55:20Z
    by: agent-S-1023
  - to: in-progress
    at: 2026-12-20T12:55:20Z
    by: agent-S-1023
  - to: done
    at: 2026-12-20T13:09:44Z
    by: agent-S-1023
stream: S-1023
tags: [flai, hostapi, test]
touches: [flai/internal/hostapi/upgrade_test.go, flai/internal/hostapi/settings_test.go]
after: [T-4345]
usage:
  source: log
  seconds: 864
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 30
      output: 6654
      cache_read: 2013297
      cache_write: 115858
      cost: 1.3048
  strategic:
    - kind: orchestrator
      seconds: 9
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 8
          cache_read: 24931
          cache_write: 572
          cost: 0.0094
---
# T-4346 A test calls each upgrade method and settings.harness_test through the channel with the project field the dashboard adds

## Work

S-1019's tests call the upgrade methods straight from `Methods`, without `project`, so they passed while the dashboard's every call failed (I-0507). Reproduce the dashboard's call instead.

- In `flai/internal/hostapi/upgrade_test.go`, serve the host methods through a real `channel.Client` connected to `channeltest.Dashboard`, as `components_test.go` does. Call each of `upgrade.status`, `upgrade.file`, `upgrade.start`, `upgrade.approve`, `upgrade.block`, `upgrade.finish`, and `upgrade.abandon` with params that carry `project` set to the served key, as `flaiover/src/lib/server/agent.ts` sends them. None may answer `unknown field "project"`. A refusal for another reason, such as no session open or the host action off, is fine: the test is about the params.
- In `flai/internal/hostapi/settings_test.go`, do the same for `settings.harness_test` with `{"name":...,"project":...}`, the second strict decoder `harnessTest` holds.
- Run the new tests with T-4345's change reverted once, and say in this task's Notes that they failed on `unknown field "project"` then.

Waits for T-4345: the tests pass only once the channel removes `project`.

## Done when

- The new tests pass, and fail on `unknown field "project"` without T-4345's change.
- `flai test flai/internal/hostapi/upgrade_test.go flai/internal/hostapi/settings_test.go` passes.

## Notes

- The tests are `TestUpgradeMethodsAnswerThroughTheChannelWithTheProjectKeyInTheirParams` and `TestSettingsHarnessTestAnswersThroughTheChannelWithTheProjectKeyInItsParams`, with the shared helper `serveChannel`. They require every call to be answered, which is stronger than the brief: the host is set up so that each call can succeed.
- Without T-4345 they fail. The check ran with main's `channel.go` overlaid by `go test -overlay`, as git.md and D-0492 allow. Each upgrade method answered `params: unknown field "project"; ...`, for example `upgrade.status refused the project key the dashboard adds to every call: params: unknown field "project"; upgrade.status takes no params; give {}`.
- `settings.harness_test` failed too, but its message does not quote the decoder's error. `harnessTest` drops that error and answers only its hint: `give name alone, the harness of the project to test, such as {"name":"claude-code"}`. The cause is the same, so its test asserts that no error comes back.
- With T-4345, `flai test` on both files passed: gofmt, vet, golangci-lint, go-test, and flaiover-flai.
