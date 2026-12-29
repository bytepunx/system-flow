---
id: T-4622
type: task
nature: improvement
title: Run scripts/integration.sh whole on four cores, and add a scoped run of named packages on one core, with timeouts from measured runs
status: done
parent: S-1078
owner: alex
created: 2026-12-29T17:29:39Z
updated: 2026-12-29T19:48:52Z
transitions:
  - to: ready
    at: 2026-12-29T18:59:04Z
    by: agent-S-1078
  - to: in-progress
    at: 2026-12-29T18:59:04Z
    by: agent-S-1078
  - to: done
    at: 2026-12-29T19:48:51Z
    by: agent-S-1078
stream: S-1078
tags: [cli]
touches: [scripts/integration.sh, scripts/README.md, Makefile, design/adrs/0409-this-repository-runs-its-whole-integration-and-smoke-suites-in-the-validating.md, design/system/server-performance.md, design/system/workflow-agents.md]
usage:
  source: log
  seconds: 2987
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 346
      output: 13219
      cache_read: 3380720
      cache_write: 88471
      cost: 1.6496
    - model: claude-sonnet-5-6
      input: 29
      output: 19750
      cache_read: 1788947
      cache_write: 226600
      cost: 0.943
---
# T-4622 Run scripts/integration.sh whole on four cores, and add a scoped run of named packages on one core, with timeouts from measured runs

## Work

It waits for nothing.

- Measure first, as S-0722 did: wall time, user CPU, and mean and peak cores of the whole suite, one run on one core and three on four. Take the slowest packages' times from the `-json` output.
- Give the default run `-p 4` and `GOMAXPROCS=4`. The two multiply: four test binaries of four threads each can use up to 16. If the mean is above four cores, lower `GOMAXPROCS` for the run until it is not, and record both sets of figures.
- Add a `--packages` first argument: `go test` without `-short`, on one core (`GOMAXPROCS=1`, `-p 1`), for the packages given as arguments, with no `./...` after them. With no package it exits 2 and says what to give, and runs nothing.
- Keep both runs through `scripts/no-git-identity.sh`, with `-count=1` and `-skip '^TestGateway'`, and keep the flaiover install in a worktree for both, since the components tests run in both.
- Set the per-package timeout of each run from the measured slowest package. In November `./cmd` and `./internal/mcpserver` were 29% and 22% of the suite, and the suite has grown by more than half since, so check that 10 minutes at one core still leaves room on a loaded host.
- `--race` stays as it is, on every core.
- Rewrite the script's comments, its row in `scripts/README.md`, and the `integration` line of the `Makefile`.

## Done when

- `scripts/integration.sh` runs the whole suite on four cores, and `scripts/integration.sh --packages -json ./internal/verify` runs that package alone, its real-git tests included, on one core.
- `--packages` with no package is refused, and a failing test makes each run exit non-zero.
- The figures of every measured run are in the narrative's `## Decisions`, and each timeout's comment gives the figure it rests on.
- `flai test scripts/integration.sh` passes, ShellCheck included.

## Notes
