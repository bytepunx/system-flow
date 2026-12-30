---
id: ADR-0411
title: "This repository's close-out runs no integration tier: it runs the short Go tests of the changed packages alone, on two cores, and every other Go test first runs in the validating lane"
status: accepted
date: 2026-12-30
supersedes: []
superseded_by: []
refines: [ADR-0409]
topics: [cli, flai, workflow, manifest, testing]
---

# ADR-0411 This repository's close-out runs no integration tier: it runs the short Go tests of the changed packages alone, on two cores, and every other Go test first runs in the validating lane

## Context

[ADR-0409](0409-this-repository-runs-its-whole-integration-and-smoke-suites-in-the-validating.md) moved the whole `integration` and `smoke` suites to the validating lane and gave the close-out a scoped tier in their place, `integration-changed`: the Go tests without `-short` of the changed packages and of every package that imports them, on one core.

That scoped run is hardly shorter than the whole suite, since most stories change a package that `flai/cmd` or `flai/internal/mcpserver` imports. The times come from the verify reports and job logs in `.flai-cache/verify`, on a host that ran other work beside them:

| Run | Time |
|-----|------|
| The scoped tier in S-1078's close-outs, seven runs | 15.5 to 18.7 min |
| The scoped tier in S-1067's close-outs | 13.4 to 17.3 min |
| The whole `integration` tier in close-outs before S-1078 | 18.4 to 20.5 min |
| The whole suite in the lane, on four cores, S-1078 | 4m11s |

Taking that tier out alone would not make the close-out fast. `go-test`, which it covered, ran the same packages with `-short` on one core. This story's own first run of it, for the importers of four changed packages, took 13m37s.

The operator decided three things on 2026-12-30, as a first step to make stories faster before a project gets its own control over its test gates and where they run:

- The close-out uses no integration tier, for now. `integration` stays for the lane alone.
- The close-out's Go tests run with `-short`, for the packages the story changed and not for those that import them. A test broken in an importing package then shows only in the lane, after review, and the operator accepts that.
- The close-out's Go tests are limited to two cores, in place of one.

## Decision

This repository's close-out runs no integration tier and no importing package's tests. Both first run in the validating lane.

1. **The board.** The story's moves from in-progress to `review` and from `review` to `validate` give `verify: {suites: [static, behavior], severity: warn}`. The lane's `runs` and the acceptance's `verify` do not change.
2. **`go-test` runs the changed packages alone.** Its command takes `{packages}` in place of `{importers}`, with `-short`. A failing test stops the close-out. The same tier serves `flai test` between tasks. `vet` keeps `{importers}`, so a change that no longer compiles in a package that imports it still fails before review. `settings-index` keeps its few tests of `./cmd` by name, for the sources its `paths` select.
3. **Two cores.** `go-test` and `settings-index` run `go test -p 1` at `GOMAXPROCS=2`: one package at a time, on two threads of Go code. It kept the mean under two cores for every set of packages it was measured on: 1.15 for the four this story changes, 1.68 for `./cmd` alone. More threads, or two packages of two threads at a time, did not. The figures are in [workflow.md](../system/workflow.md#what-a-close-outs-go-tests-run-s-0722).
4. **`go-test` selects `flai/**` and is `parallel`.** A file that is not Go, such as `flai/internal/workflow/baseline/board.md`, counts as a change to the package that holds it, as it did for the scoped tier. The tier stands just before `flaiover`, so the two run at once for a story that changes both, as 34 of the 72 stories verified from 15 to 29 December that changed Go code in `flai/` did.
5. **The scoped tier stays, by name alone.** `integration-changed` keeps its command and its suite. No move names the suite, so no close-out runs it. `flai test --suite integration-changed <paths>` runs the tests of the changed packages and their importers without `-short`, on one core.

What this changes of ADR-0409: its §1's suites on the two moves before the lane, and its §2's place for the scoped tier in the close-out. §3, how a scoped tier is selected, §4, four cores in the lane, and §5, the acceptance by hand from the lane, stand. It also sets aside the one core S-0722 gave a close-out's Go tests, and the importers S-0547 gave `go-test` for [I-0221](../issues/I-0221-the-close-out-s-go-test-tier-runs-only-the-changed-packages-so-a-change-that-breaks-a-caller-package-s-tests-passes-before-review.md), whose gap the operator now accepts.

## Consequences

- The Go tests of the four packages this story changes, `./cmd` and `./internal/serve` among them, took 350 s, against 13m37s with their importers on one core.
- A story that breaks a test in an importing package, or a test that needs real git, passes its close-out and its review. The lane finds it, after the approval, and sends the story back to in-progress with a thread that names the test. `integration` failed in 7 of the 130 close-out runs from 15 to 29 December. Such failures are now send-backs, and so are the importers' broken short tests.
- `TestMonorepoIsClean`, `TestRepositoryLintsClean`, and the two tests that prime this repository skip under `-short`, so they run in no close-out. The close-out's `check` step and `markdown` tier still check and lint the repository.
- ADR-0409 §5's gate carries more than it did. It refuses an acceptance by hand from the lane until the lane's suites passed at the story's head, and nothing before it runs an importer's test or a real-git one.
- `flai test --suite integration-changed <paths>` is worth a run before the close-out of a change that such tests cover. Nothing enforces it.
- Two cores a close-out is twice S-0722's bound, so several close-outs at once load the host more than before, each for a shorter time.
- In `flai test <paths>`, `go-test` runs after the cheap flaiover tiers, `shellcheck`, and `markdown`, where it ran before them.

## Alternatives considered

- **The changed packages and their importers with `-short`, on one core.** The planner and the orchestrator recommended it, since it gives up the real-git tests alone. It took 13m37s for this story, little less than the scoped tier.
- **Two packages at a time, `-p 2` at `GOMAXPROCS=2`.** It took about 205 s for the same four packages, but at a mean of 2.0 cores, just over two in both runs.
- **Three or four threads for one package at a time.** `./cmd` alone, which 53 of those 72 stories changed, then took a mean of 2.06 and 2.42 cores.
- **A tier for the close-out apart from the one `flai test` runs.** An agent would then see other tests between tasks than at the close-out. The operator spoke of the close-out, and one tier for both is the simple reading.
- **Removing `integration-changed` from the manifest.** No agent could then run one package's real-git tests, which is the gap [I-0505](../issues/I-0505-flai-test-runs-a-package-s-real-git-tests-only-through-the-whole-integration.md) recorded, just when the lane becomes the first place they run.
- **`go-test` left unmarked and in its place.** A story that also changes `flaiover/` would then wait for one tier and then the other.
