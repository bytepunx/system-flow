---
id: E-0048
type: epic
nature: improvement
title: flai's code is divided by domain so that a story tests only the part it changes
status: in-progress
owner: alex
created: 2026-12-31T12:52:34Z
updated: 2026-12-31T23:31:13Z
transitions:
  - to: ready
    at: 2026-12-31T13:21:50Z
    by: alex
  - to: in-progress
    at: 2026-12-31T23:31:13Z
    by: agent-S-1117
tags: [cli]
topics: [testing, architecture, devex]
touches: [flai]
usage:
  source: sum
  seconds: 2227
  priced_by: harness
  turns:
    - day: 2026-12-31
      test_runs: 6
      hand_edits: 1
      work: 58
    - day: 2027-01-01
      test_runs: 2
      work: 17
  subagents:
    - type: explorer
      runs: 1
      calls: 14
      cost: 0.1911
      last: 2026-12-31T23:34:55Z
    - type: verifier
      runs: 3
      calls: 32
      cost: 1.3295
      last: 2027-01-01T00:07:36Z
  models:
    - model: claude-haiku-5-5
      input: 30
      output: 47391
      cache_read: 1246459
      cache_write: 160509
      cost: 0.1911
    - model: claude-opus-5-6
      input: 9298
      output: 130891
      cache_read: 19514597
      cache_write: 670521
      cost: 11.9221
    - model: claude-sonnet-5-6
      input: 70
      output: 38591
      cache_read: 2781876
      cache_write: 266086
      cost: 1.3295
  strategic:
    - kind: planner
      seconds: 6219
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 742
          output: 595452
          cache_read: 97533324
          cache_write: 4174713
          cost: 64.7522
    - kind: orchestrator
      seconds: 2982
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 615
          output: 4110
          cache_read: 26816293
          cache_write: 4830180
          cost: 40.6078
        - model: claude-sonnet-5-6
          input: 16
          output: 117
          cache_read: 329656
          cache_write: 142381
          cost: 0.2472
---
# E-0048 flai's code is divided by domain so that a story tests only the part it changes

## Outcome

A story that changes one concern of flai compiles, tests, and claims only the code of that concern. The time a story spends on tests follows the size of its change, not the size of flai.

Today that is not so, for three reasons:

- **A few packages hold most of the change.** Of the 169 stories that changed Go code in December, 90 touched `flai/internal/serve` and 64 touched `flai/internal/hostapi`. `serve` is about 106,000 lines with its tests, and `flai/cmd` about 116,000. Go compiles and tests a package as one unit, so any edit in `serve` runs all of `serve`'s tests.
- **Two packages import nearly everything.** `flai/cmd` and `flai/internal/mcpserver` depend on almost every other package. Testing "the changed packages and what imports them" therefore comes to nearly the whole suite: 13 to 18 minutes against 18 to 20 for everything, as the decision that took that tier out of the close-out records (ADR-0411).
- **Stories collide on the same folders.** In the last week of December, ready stories were held for 155 hours in total because their touches overlapped a story in progress, and the week before nine stories were sent back on merge conflicts.

When this epic is done:

1. **The domains are named.** A design document lists flai's domains, the packages of each, what each may import, and the interface each offers the others.
2. **The largest packages are split along those domains.** `serve`, `cmd`, and `hostapi` first, each split a story of its own, with behaviour unchanged.
3. **The entry points are thin.** `cmd` and `mcpserver` wire domains together and hold little logic, and the tests of a domain's behaviour live in the domain, so a change to one domain does not rerun the tests of all the others.
4. **The boundaries hold.** A check fails a change that makes a domain import one it may not, so the split does not erode.
5. **Test selection uses the boundaries.** The close-out runs the tests of the domains a story changed and of those that depend on them, with the tests that need real git included where that set is small, so a failure shows before the validating lane.
6. **The effect is measured.** The figures below are taken before the first split and after each one.

### Measures

| Measure | Now | Source |
|---------|-----|--------|
| Close-out duration, stories that change flai | p50 about 4.5 to 5.5 min since 2026-12-30 | `flai stats`, closeouts |
| The `go-test` tier in a close-out | p50 about 4 min | `.flai-cache/verify` |
| Packages a change to `serve` causes to be tested | to be measured | the Go import graph |
| Time ready stories are held on overlapping touches | 155 h in the week of 2026-12-28 | `flai stats`, claims |
| Stories sent back on conflicts or a failed suite in the lane | 2 and 8 in the week of 2026-12-28 | `flai stats`, rework |

Each split names the target it expects to move, and is kept only if it does.

## Stories
- S-1117 Name flai's domains and what each may import, measure what a change to each package costs in tests, and propose the seams for serve, cmd, and hostapi
- S-1118 A test tier fails a change that makes a domain of flai's code import one it may not
- S-1119 flai serve's forge pass is a package of its own, over a base package that holds what every pass of serve shares
- S-1120 What the host API promises is a package apart from the code that answers it, so flai serve no longer compiles every handler
- S-1121 Accepting a story is a package of its own with its tests, and flai accept only reads flags and prints
- S-1122 Starting, watching, stopping, and restarting an agent is a package of its own that flai serve's passes and roles call
- S-1123 The close-out's Go tests cover the domains a story changes and those that depend on them, real-git tests included, within a time limit
- S-1124 What flai dashboard, flai host, and flai mcp http do is in their domains with its tests, and the commands only read flags and print
- S-1125 The MCP server's tests check what each tool takes and answers, and the behaviour behind a tool is tested in its domain
- S-1126 flai serve's kluster jobs and checks runs are a package of their own
- S-1127 flai serve's close-out, rebase, and lane jobs and its merge queue pass are a package of their own
- S-1128 The strategic roles' runs leave flai serve for a package of their own, and serve only starts its parts and wires them together
- S-1129 Compare tests run, close-out time, holds, and send-backs in the weeks before and after flai's code was divided, and recommend what to divide next

## Notes

### Why

The operator asked for this in the assistant's conversation on 2026-12-31, after asking whether dividing the system into more discrete units, as a microservice architecture does, would reduce build time, test runs, and cycle time. Microservices were the example, not the aim.

The analysis in that conversation found:

- **Separation along a real interface already pays here.** Stories that touched only flaiover verified in a p50 of 242 s, against 763 s for stories that touched only flai, before the integration tier left the close-out. flaiover reaches flai through one interface, the host channel.
- **Build time is not the cost.** Go caches compiled packages, and lint, vet, and gofmt take seconds. The cost is which tests run.
- **The largest test cost is already gone.** The whole integration and smoke suites moved to the validating lane on 2026-12-29 and 2026-12-30 (ADR-0409, ADR-0411), which took the close-out from about 17 minutes to about 5. What remains is the short tests of large packages, and the collisions between stories.
- **So the larger gain is in cycle time through fewer holds and conflicts**, and a smaller one in test time.

### Out of scope

- Separate services, separate binaries, or separate Go modules. flai stays one binary installed on one host, and its files stay the only state. A later story may propose a separate module where the measurements show a reason.
- Dividing flaiover. It is already apart from flai. Its whole-project tier takes 4 to 7 minutes in a close-out and may deserve an epic of its own.

### Risks to plan for

- **A split touches many files, so it collides with everything in progress.** Each split should be small, mechanical, and land quickly, or be sequenced when the board is quiet.
- **Each new boundary needs a test that the two sides still agree.** The flaiover boundary needed three extra tiers (`flaiover-flai`, `design-routes`, `settings-index`), each added after a change on one side had selected no test on the other. A split should say what covers its boundary.
- **Splitting by file size instead of by concern** moves code without reducing what imports what. The domain map comes first for that reason.

### Likely first story

Research: measure each package's test time and what imports it, map flai's code to domains, and propose the seams for `serve`, `cmd`, and `hostapi` with the saving expected from each. The splits follow from its findings.
- 2026-12-31T13:21:50Z: moved to ready: follows S-1117, which moved to ready
- 2026-12-31T23:31:13Z: moved to in-progress: follows S-1117, which moved to in-progress
