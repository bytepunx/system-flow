---
id: S-0990
type: story
nature: improvement
title: The MCP server's flai falls behind a fresh flai publish again, so its test and task_done tools refuse the story's manifest
status: done
owner: alex
created: 2026-12-17T08:26:33Z
updated: 2026-12-17T14:00:06Z
transitions:
  - to: ready
    at: 2026-12-17T08:34:13Z
    by: assistant-c-20261217T082810Z-f9ac7c
  - to: in-progress
    at: 2026-12-17T13:19:16Z
    by: agent-S-0990
  - to: review
    at: 2026-12-17T13:58:20Z
    by: agent-S-0990
  - to: done
    at: 2026-12-17T14:00:06Z
    by: orchestrator
tags: [flai, serve]
touches: [flai/internal/serve/upgrade.go, flai/internal/serve/upgrade_test.go, flai/internal/hostapi/writes_actions.go, design/system/flai-cli.md, docs/operators/index.md, design/adrs/README.md, design/issues/I-0471-the-mcp-server-s-flai-falls-behind-a-fresh-flai-publish-again-so-its-test-and.md, design/issues/summary.md, design/adrs/0392-flai-serve-asks-flai-host-for-a-flai-release-only-once-it-is-published-and.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 2353
  priced_by: harness
  turns:
    - day: 2026-12-17
      ceremony: 1
      work: 35
  subagents:
    - type: general-purpose
      runs: 3
      calls: 46
      cost: 1.9852
      last: 2026-12-17T13:35:03Z
  models:
    - model: claude-opus-5-5
      input: 186
      output: 58071
      cache_read: 11860445
      cache_write: 665530
      cost: 7.7371
  strategic:
    - kind: planner
      seconds: 17
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 20
          output: 44
          cache_read: 2174094
          cache_write: 29689
          cost: 0.1503
        - model: claude-opus-5-5
          input: 33
          output: 2742
          cache_read: 3156746
          cache_write: 24894
          cost: 1.0406
    - kind: orchestrator
      seconds: 148
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 28
          output: 272
          cache_read: 1129015
          cache_write: 113202
          cost: 0.4484
        - model: claude-sonnet-5-5
          input: 8
          output: 80
          cache_read: 77100
          cache_write: 33219
          cost: 0.0928
    - kind: analyzer
      seconds: 98
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 7
          output: 5231
          cache_read: 623054
          cache_write: 28285
          cost: 0.7865
        - model: claude-haiku-5-5
          input: 34
          output: 12547
          cache_read: 2158055
          cache_write: 43062
          cost: 0.1387
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: flai
    at: 2026-12-17T08:26:33Z
  value: 25
  by: planner-S-0990
  at: 2026-12-17T08:31:49Z
forecast:
  duration: 1h
  delivery: 2026-12-17T14:48:00Z
  basis: "Its own forecast of 1h; 2nd in the pull order with an in-progress limit of 2, behind S-0986, S-0993 and S-0985."
  by: flai
  at: 2026-12-17T12:10:58Z
finalized:
  by: system-flow
  at: 2026-12-17T08:34:06Z
---
# S-0990 The MCP server's flai falls behind a fresh flai publish again, so its test and task_done tools refuse the story's manifest

## Goal

This story remediates [I-0471](../../../design/issues/I-0471-the-mcp-server-s-flai-falls-behind-a-fresh-flai-publish-again-so-its-test-and.md), "The MCP server's flai falls behind a fresh flai publish again, so its test and task_done tools refuse the story's manifest", which the analysis in [2026-12-14-all.md](../../../design/analysis/2026-12-14-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0471 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0471 is closed with `flai issue close I-0471 --reason` saying what fixed it

## Tasks
- T-4177 Decide in an ADR that the auto-upgrade asks the host only for a published release and resolves its upgrade thread once the release is installed
- T-4179 Ask flai host for a release only once it is published, so the host catches up a minute after publication rather than 15 minutes after a refusal
- T-4181 Describe in flai-cli.md and the operators guide that the auto-upgrade waits for publication and resolves its thread once the release is installed
- T-4183 Resolve flai serve's open upgrade threads for a release at or below the running flai on its first look at each project
- T-4184 Close I-0471 with flai issue close, saying the auto-upgrade now waits for publication and resolves its thread once installed

## Notes

The analyzer found I-0471: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0471. time_lost_per_cycle 10m carried over from I-0471's Impact section. Its Impact time_lost_per_cycle was taken rather than the 20m derived from its cost and count.

Strategic usage carried over from I-0471: analyzer 1m38s, 0.9252 USD.

### Planning

Proposed solution, from the issue's two instances and Finding 3 of the analysis:

1. The cause. With a release for each accepted story, `flai serve` asks `flai host` for a release within a minute of its tag, before its binaries are published. The host refuses it, and `upgradeRetry` (15 minutes, `flai/internal/serve/upgrade.go`, ADR-0158 point 6) keeps `flai serve` from asking again for a quarter of an hour. That left the host and its MCP servers a release behind main 44 times in the week of 2026-12-07. A sync in that window brings the newer manifest into a worktree, and the MCP `test` and `task_done` tools refuse it.
2. The fix. The auto-upgrade asks the host only for a release that is published, as ADR-0161 already has the upgrade thread wait. Each minute's look asks `Published` first. While the release is not published, it logs that the upgrade waits for the release to be published, asks nothing, records no attempt, and starts no drain. So the host installs the release on the first look after publication, about a minute later. `upgradeRetry` stays for a published release the host refuses, and for a look that cannot tell whether the release is published.
3. The stale thread. The upgrade thread `flai serve` opens an hour after its first ask is never resolved once the release is installed: TH-1272 and TH-1442 are still open. On its first look at each project after it starts, `flai serve` resolves each open thread it opened on `system-flow.yaml` for a release at or below the flai it runs. The running flai changes only at a restart, so that one look is enough. It resolves those two threads the first time it runs.
4. A new ADR refines ADR-0158 point 6 and ADR-0161. The design, the operators guide, and the auto-upgrade action's description say the same, and I-0471 is closed.

I-0476 is a separate issue: a planner started in the seconds after the restart fails. It is not in this story; S-0987 remediates it.

Touches, and where each came from (`flai touches suggest` listed nothing at first, since the story declared no touches; from `upgrade.go` it listed the co-changes below, and with all eight touches no co-changed path reached a quarter of the commits):

| Touch | Source |
|-------|--------|
| `flai/internal/serve/upgrade.go` | design: the issue names `upgradeRetry` there; layout: `look`, `isPublished`, and the thread are there |
| `flai/internal/serve/upgrade_test.go` | co-change: 4 of 5 commits to `upgrade.go` |
| `flai/internal/hostapi/writes_actions.go` | layout: the `auto-upgrade` action's description says it asks again no sooner than 15 minutes |
| `design/system/flai-cli.md` | co-change: 2 of 5 commits; design: its "It catches up, or asks" bullet names the 15 minutes |
| `docs/operators/index.md` | design: "Letting flai serve upgrade it" names the 15 minutes |
| `design/adrs/README.md` | design: the new ADR, which `flai adr new` names and indexes there |
| `design/issues/I-0471-…md`, `design/issues/summary.md` | criteria: the issue's close |

`flai/internal/serve/serve.go`, `flai/cmd/serve.go`, and `flai/cmd/serve_actions.go` co-changed with `upgrade.go` in 2 to 4 of 5 commits, but they are not touches: `Options.Published` is already wired to `upgrader.published` by S-0391, so this story changes none of them. No folder touch, and no `after`: the story reads no other story's output.

Figures:

- Forecast 1h, raised from flai's 22m. flai sized the story at 10 (2 criteria, 8 touches) at 129 s a unit. S-0391, which made the upgrade thread wait for publication in the same file with an ADR and one design section, took 41m of agent time. This story has two behaviours, an ADR, two guides, and an issue close.
- Delivery 2026-12-17T11:55:00Z: flai's pull-order play-out, 11:17Z, moved by the 38m added. It moves once the operator finalizes the draft.
- Cost of delay 25.00 USD a week, as `flai cod` gives it from the issue's input of 10m a cycle at 150 USD an hour. It stands: the one measured instance cost 10 minutes, and the 44 quarter-hours behind cost nothing more unless a sync fell in one.

### Accepted by the orchestrator

- Verified: a0285f4e7df2214c86cdf5e9b16256d5ead3acf6
- At: 2026-12-17T14:00:06Z

Verdict: meets all criteria
- 1: flai/internal/serve/upgrade.go, flai/internal/serve/upgrade_test.go, design/adrs/0392-flai-serve-asks-flai-host-for-a-flai-release-only-once-it-is-published-and.md, design/adrs/README.md, design/system/flai-cli.md, docs/operators/index.md, flai/internal/hostapi/writes_actions.go
- 2: design/issues/I-0471-the-mcp-server-s-flai-falls-behind-a-fresh-flai-publish-again-so-its-test-and.md, design/issues/summary.md
