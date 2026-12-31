---
id: T-4825
type: task
nature: improvement
title: scripts/go-test-domains.sh picks the packages and the kinds of test to run from the domains, the kept times, and a limit
status: backlog
parent: S-1123
owner: agent
created: 2026-12-31T13:02:57Z
updated: 2026-12-31T14:05:40Z
transitions: []
stream: S-1123
tags: [cli]
touches: [scripts/go-test-domains.sh, scripts/go-test-domains-test.sh, scripts/smoke.sh, scripts/README.md]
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
# T-4825 scripts/go-test-domains.sh picks the packages and the kinds of test to run from the domains, the kept times, and a limit

## Work

Criteria 1 to 3. It waits for T-4848, whose kept times it reads.

Write `scripts/go-test-domains.sh`, which takes the changed packages as `{packages}` gives them. It adds the other packages of their domains and the domains that may import them, from `flai/domains.yaml`, and works out the time of the selection from the kept times. Over the limit it leaves out first the real-git tests, by running with `-short`, and then dependents, longest first. It never leaves out a changed package. It prints on stderr what it runs and what it leaves out, and runs `go test -json` through `no-git-identity.sh` with the bounds `go-test` has today. The limit is one variable at the top of the script.

Read the kept times from `scripts/test-times.tsv`, which T-4848 writes.

`--dry-run` prints the selection and runs nothing, for the replay.

## Done when

- The script's test runs on a scratch module with a scratch domains file. It covers a change to a leaf domain, to the base every domain imports, and to an entry point, a selection under the limit, one over it at each step, and changed packages that are over it alone.
- It also covers a package with no kept time, a package in no domain, a domains file that is missing or does not parse, a package whose tests fail, and no package given.
- `flai test` reads the tier's output as it read `go-test`'s: a failing test is named as a finding.
- `scripts/shellcheck.sh` passes on both scripts.

## Notes

Added by planner-S-1123 on 2026-12-31. The orchestrator approved the two changes to the Work on TH-1812.

- **An exception is a dependent too.** `flai/domains.yaml` lists today's imports that the rules do not allow. A domain that imports a changed one through an exception can break as any other, so add it. Follow the dependents of dependents as well.
- **Unchanged packages of a changed domain.** The criteria do not say when these are left out. Take them after the dependents, longest first. It matters at once: S-1117 puts the entry points in one domain, so a change to `mcpserver` alone brings in `cmd`, the longest of all. A change to `flai/go.mod` or `flai/domains.yaml` counts as the root package, which is an entry point as well.
- **Without `-short`, two things change:**
  - Run `scripts/flaiover-install.sh --if-needed` first, as `scripts/integration.sh` does. Tests of `flai/internal/components` read flaiover's installed packages.
  - Four tests read the whole repository, and took minutes under the race detector: `TestMonorepoIsClean`, `TestRepositoryLintsClean`, `TestPrimeOnThisRepository`, and `TestPrimeComesInPartsOnThisRepository`. They test the repository, not the change. Skip them by name, and leave them to the lane.
- **What it prints.** Begin each line on the selection with `note:`. T-4849 makes flai show those lines when the tier passes. Keep stdout for `go test -json` alone.
- **Say when the kept times are missing.** With no `scripts/test-times.tsv` every package has no kept time, and the rule in criterion 4 would run them all. Refuse instead, and name the script that writes it.
- **Give `-timeout` and `-skip '^TestGateway'`.** `flai check` warns of a tier that runs `go test` with no timeout, but it cannot see into a script.
- **The script's test runs in `scripts/smoke.sh`,** which only the validating lane runs. Run it by hand before the close-out.
