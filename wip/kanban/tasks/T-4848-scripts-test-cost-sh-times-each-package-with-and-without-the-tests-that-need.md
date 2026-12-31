---
id: T-4848
type: task
nature: improvement
title: scripts/test-cost.sh times each package with and without the tests that need real git, and keeps the times in the repository
status: backlog
parent: S-1123
owner: alex
created: 2026-12-31T14:02:48Z
updated: 2026-12-31T14:02:48Z
transitions: []
stream: S-1123
tags: [cli]
touches: [scripts/test-cost.sh, scripts/test-cost-test.sh, scripts/test-times.tsv, scripts/README.md]
---
# T-4848 scripts/test-cost.sh times each package with and without the tests that need real git, and keeps the times in the repository

## Work

Criterion 4. It waits for nothing: S-1117 has written `scripts/test-cost.sh` before this story starts.

S-1117's script times the `-short` tests alone. The limit needs the time of each package with the tests that need real git too, to know what leaving them out saves.

- Add a run without `-short`, under the same settings: `-p 1`, `GOMAXPROCS=2`, `-count=1`, through `no-git-identity.sh`. Before it, run `scripts/flaiover-install.sh --if-needed`, as `scripts/integration.sh` does, since tests of `flai/internal/components` read flaiover's installed packages.
- Add an option that writes the kept file, `scripts/test-times.tsv`. It has one line per package, sorted by name: the package, its `-short` time, and its full time. A head line says which script wrote it, when, and on which commit.
- Take the file as the script's `--from` takes an earlier run, so that there is one format.

Write the file from a run on main's code as this story finds it. Say in `scripts/README.md` when it is written again: after a split, and when the times no longer fit.

## Done when

- `scripts/test-times.tsv` holds both times for every package that `go list ./...` prints, and a second run with the same times writes the same lines.
- The script's test covers, beside the plain case, a package with no tests, a package whose tests all skip under `-short`, a package whose tests fail, a run that is stopped, and a kept file that is missing or damaged. A failed or stopped run leaves the kept file as it was.
- `scripts/shellcheck.sh` passes on both scripts.

## Notes

Written by planner-S-1123 on 2026-12-31.

- **Why the file is outside `flai/`.** A change to any file under `flai/` selects the `go-test` tier, and a file in `flai/` itself counts as the root package. The check of `flai/domains.yaml` also refuses a key it does not know.
- **The runs are long.** On one core the whole module took 780 s with `-short` and 1,155 s without. Run them in the background.
- **The script's test runs in `scripts/smoke.sh`,** which only the validating lane runs. Run it by hand before the close-out.
