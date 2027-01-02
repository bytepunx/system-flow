---
id: E-0048
type: epic
nature: improvement
title: flai's code is divided by domain so that a story tests only the part it changes
status: in-progress
owner: alex
created: 2026-12-31T12:52:34Z
updated: 2027-01-02T09:34:36Z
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
  seconds: 4112
  estimated: true
  priced_by: estimate
  turns:
    - day: 2026-12-31
      test_runs: 6
      hand_edits: 1
      work: 58
    - day: 2027-01-01
      test_runs: 2
      work: 17
    - day: 2027-01-02
      test_runs: 1
      work: 15
  subagents:
    - type: explorer
      runs: 1
      calls: 14
      cost: 0.1911
      last: 2026-12-31T23:34:55Z
    - type: general-purpose
      runs: 3
      calls: 41
      cost: 3.7286
      last: 2027-01-02T09:54:01Z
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
      input: 9422
      output: 131476
      cache_read: 25884719
      cache_write: 1937084
      cost: 18.2467
    - model: claude-sonnet-5-6
      input: 70
      output: 38591
      cache_read: 2781876
      cache_write: 266086
      cost: 1.3295
  strategic:
    - kind: planner
      seconds: 9074
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 1107
          output: 869567
          cache_read: 133835021
          cache_write: 6417220
          cost: 95.1255
    - kind: orchestrator
      seconds: 3895
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 755
          output: 5065
          cache_read: 34568218
          cache_write: 6143538
          cost: 52.1537
        - model: claude-sonnet-5-6
          input: 20
          output: 129
          cache_read: 446285
          cache_write: 149726
          cost: 0.3073
    - kind: delegate
      seconds: 98
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 28
          output: 127
          cache_read: 1408583
          cache_write: 334059
          cost: 2.0605
cost_of_delay:
  inputs:
    time_lost_per_cycle: 6h
    by: orchestrator
    at: 2027-01-02T09:06:24Z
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
- S-1123 The close-out's Go tests cover the packages a story changes and those that import them, real-git tests included, within a time limit
- S-1124 What flai dashboard, flai host, and flai mcp http do is in their domains with its tests, and the commands only read flags and print
- S-1125 The MCP server's tests no longer wait, and the rules of the project it holds are in their domains
- S-1126 flai serve's kluster jobs and checks runs are a package of their own
- S-1127 flai serve's close-out, rebase, and lane jobs and its merge queue pass are a package of their own
- S-1128 The strategic roles' runs leave flai serve for a package of their own, which serve starts and wires to its jobs
- S-1129 Compare tests run, close-out time, holds, and send-backs in the weeks before and after flai's code was divided, and recommend what to divide next
- S-1240 The tests of serve, cmd, components, and guard that wait or repeat work are quick, so that each split of flai's code is judged by what it saves itself
- S-1241 Publishing a release is a package of its own with its tests, and flai release and flai push only read flags and print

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

### Where the figures depart from this epic (2027-01-02)

Added by planner-E-0048, as the delegate decided for the operator on TH-1826. The Outcome above stays as the operator wrote it. S-1117 measured what each split would save, in [code-domains.md](../../../design/system/code-domains.md), and three points differ:

- **Shorter holds are no longer an expected gain.** "Why" above calls fewer holds and conflicts the larger gain. But stories claim files, and a file that moves to another package is still one file. Of 412 times a landed story changed a path another open story claims, 248 name no Go file. What is left to gain is mostly shorter close-outs.
- **`cmd` stays thicker than outcome 3 asks.** The acceptance and the publishing of a release leave it. The dashboard and host commands stay, since moving them would save less than close-outs vary by themselves. The same holds for the kluster pass and the jobs in `serve`.
- **S-1123 selects tests by what imports a package, and not by domain** as outcome 5 says. By domain a story would run the tests of packages its change cannot reach, and still miss some it can break.
