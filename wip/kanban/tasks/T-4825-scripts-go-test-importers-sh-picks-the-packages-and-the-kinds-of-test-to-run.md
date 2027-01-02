---
id: T-4825
type: task
nature: improvement
title: scripts/go-test-importers.sh picks the packages and the kinds of test to run from the imports, the kept times, and a limit
status: backlog
parent: S-1123
owner: agent
created: 2026-12-31T13:02:57Z
updated: 2027-01-02T10:03:14Z
transitions: []
stream: S-1123
tags: [cli]
touches: [scripts/go-test-importers.sh, scripts/go-test-importers-test.sh, scripts/smoke.sh, scripts/README.md]
after: [T-4848]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 18
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 3
          output: 44
          cache_read: 212978
          cache_write: 6853
          cost: 0.2823
---
# T-4825 scripts/go-test-importers.sh picks the packages and the kinds of test to run from the imports, the kept times, and a limit

## Work

Criteria 1 to 3. It waits for T-4848, whose kept times it reads.

Write `scripts/go-test-importers.sh`, which takes the changed packages as `{packages}` gives them. It adds every package that imports one of them in its own files, directly or through others. Then it adds each package whose tests import a changed package or one of those added. It works out the time of the selection from `scripts/test-times.tsv`, which T-4848 writes.

Over the limit it leaves tests out in one of two orders, until the rest fits:

- **Real-git tests first:** it runs every package with `-short`, and then leaves out importers, longest first.
- **Importers first:** it runs the importers with `-short`, then leaves them out, longest first, and last runs the changed packages with `-short` too.

In both, the short tests of a changed package always run. It prints on stderr what it runs and what it leaves out, and runs `go test -json` through `no-git-identity.sh` with the bounds `go-test` has today. The limit and the order are one variable each at the top of the script.

`--dry-run` prints the selection and runs nothing, for the replay. It takes another limit and another order, so that the replay can compare them.

## Done when

- The script's test runs on a scratch module. It covers a change to a package nothing imports, to one that every package imports, and to an entry point. In both orders it covers a selection under the limit, one over it at each step, and changed packages that are over it alone.
- It covers a package whose tests import the changed one, which is run, and a package that only imports that one, which is not.
- It also covers a package with no kept time, a changed package that is gone, a module that does not build, a package whose tests fail, no package given, and a limit or an order it does not know, which it refuses.
- `flai test` reads the tier's output as it read `go-test`'s: a failing test is named as a finding.
- `scripts/shellcheck.sh` passes on both scripts.

## Notes

Rewritten by planner-E-0048 on 2027-01-02, as TH-1826 decided: by imports and not by domain. `flai/domains.yaml` is not read. What stands from planner-S-1123's notes of 2026-12-31, which the orchestrator approved on TH-1812:

- **Without `-short`, two things change:**
  - Run `scripts/flaiover-install.sh --if-needed` first, as `scripts/integration.sh` does. Tests of `flai/internal/components` read flaiover's installed packages.
  - Four tests read the whole repository, and took minutes under the race detector: `TestMonorepoIsClean`, `TestRepositoryLintsClean`, `TestPrimeOnThisRepository`, and `TestPrimeComesInPartsOnThisRepository`. They test the repository, not the change. Skip them by name, and leave them to the lane.
- **What it prints.** Begin each line on the selection with `note:`. T-4849 makes flai show those lines when the tier passes. Keep stdout for `go test -json` alone.
- **Say when the kept times are missing.** With no `scripts/test-times.tsv` every package has no kept time, and the rule in criterion 4 would run them all. Refuse instead, and name the script that writes it.
- **Give `-timeout` and `-skip '^TestGateway'`.** `flai check` warns of a tier that runs `go test` with no timeout, but it cannot see into a script.
- **The script's test runs in `scripts/smoke.sh`,** which only the validating lane runs. Run it by hand before the close-out.
- **Few exceptions, large effect.** Seven exceptions of test files raise the median selection from 33 packages to 47. Say in `code-domains.md` which of them are worth removing, if any.

Added by planner-S-1123 on 2027-01-02. Work and Done when changed that day as the orchestrator answered on TH-1871:

- **Why importers are counted so.** `{importers}` and `scripts/test-cost.sh` go on from a package whose tests alone import the changed one to everything that imports that package. Nothing there can break through that import: a package's test files are compiled into its own test binary only. Those two go on counting as they do. By today's source the count here takes the importers of `hostapi` from 52 packages to 6, those of `verify` from 52 to 15, and the median selection of the 170 stories from 53 packages to 39.
- **The seven exceptions matter less than the note above says,** since a test's import is now the last step and leads no further.
- **Two kinds of run at once.** Under the second order the changed packages may run without `-short` and the importers with it. That takes two runs of `go test`. Run the second even when the first fails, and fail when either does.
- **The time limit of a package.** `go-test` has `-timeout 10m`, set for `-short`. Without `-short` a package takes longer: `scripts/integration.sh` gives 20 minutes on one core.
- **The environment changes.** The tier runs `no-git-identity.sh` with no `env.sh` today. A script that sources `env.sh` gives the tests `FLAI_CONFIG`, `FLAI_CACHE_DIR`, and the LiteLLM variables, as `scripts/integration.sh` does.
