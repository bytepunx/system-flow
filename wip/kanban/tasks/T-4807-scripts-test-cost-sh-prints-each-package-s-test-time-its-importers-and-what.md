---
id: T-4807
type: task
nature: research
title: scripts/test-cost.sh prints each package's test time, its importers, and what each landed story's paths would select
status: done
parent: S-1117
owner: alex
created: 2026-12-31T12:58:40Z
updated: 2026-12-31T23:57:10Z
transitions:
  - to: ready
    at: 2026-12-31T23:31:58Z
    by: agent-S-1117
  - to: in-progress
    at: 2026-12-31T23:31:58Z
    by: agent-S-1117
  - to: done
    at: 2026-12-31T23:57:10Z
    by: agent-S-1117
stream: S-1117
tags: [cli]
touches: [scripts/test-cost.sh, scripts/test-cost-test.sh, scripts/README.md, scripts/smoke.sh]
usage:
  source: log
  seconds: 1512
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 3543
      output: 49881
      cache_read: 7436841
      cache_write: 255530
      cost: 4.5434
    - model: claude-sonnet-5-6
      input: 70
      output: 38591
      cache_read: 2781876
      cache_write: 266086
      cost: 1.3295
  strategic:
    - kind: orchestrator
      seconds: 23
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 7
          output: 45
          cache_read: 229307
          cache_write: 53236
          cost: 0.3633
---
# T-4807 scripts/test-cost.sh prints each package's test time, its importers, and what each landed story's paths would select

## Work

Criterion 1. It waits for nothing.

Write `scripts/test-cost.sh`, POSIX `sh` under `set -eu`, sourcing `env.sh`. It reads the import graph from `go list` with its test imports, and the times from one `go test -json -short` run of the module under the settings of the `go-test` tier (`-p 1`, `GOMAXPROCS=2`, through `no-git-identity.sh`). It prints one line per package: its own time, the number of packages that import it directly or through others, and the time of it and them together.

With `--stories <since>` it reads the commits on main whose subject names a story, takes the Go paths each story changed, and prints per story the packages selected and their time, first for the changed packages alone and then with their importers. With `--from <file>` it reuses the times of an earlier run, so that a replay does not test the module again.

Add `scripts/test-cost-test.sh`, which checks the graph and the sums on a small scratch module, and run it from `scripts/smoke.sh` beside the other script tests. Describe the script in `scripts/README.md`.

## Done when

- The script prints both tables for this repository, and its output is kept for the next task.
- The test covers a package with no importer, an importer through a third package, and an importer through a test import alone. It also covers a package whose tests fail, a package with no tests, a `--from` file that is missing or damaged, and a story that changed no Go file.
- A failing package is named, and the script exits non-zero after printing the rest.
- `scripts/shellcheck.sh` passes on both scripts.

## Notes

Added by planner-S-1117 on 2026-12-31:

- **A path whose package is gone.** A story in the window may have changed a file of a package that has since been moved or removed. Name such a package in the story's line and leave it out of the sum, rather than fail or drop it in silence. Otherwise a replay after a split shows a saving that is only a missing package. Cover it in the test.
- **The run is long.** The whole module takes about 13 minutes on one core, so run it in the background, and use `--from` for each replay after it.
- **No cached results.** Pass `-count=1`, as the `go-test` tier does. Without it, Go answers an unchanged package from its cache, and the time printed is not what its tests cost.
