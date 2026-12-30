---
id: ADR-0411
title: "This repository's close-out runs no integration tier: it runs the short Go tests of what a story changes, and the Go tests that need real git first run in the validating lane"
status: accepted
date: 2026-12-30
supersedes: []
superseded_by: []
refines: [ADR-0409]
---

# ADR-0411 This repository's close-out runs no integration tier: it runs the short Go tests of what a story changes, and the Go tests that need real git first run in the validating lane

## Context

[ADR-0409](0409-this-repository-runs-its-whole-integration-and-smoke-suites-in-the-validating.md) moved the whole `integration` and `smoke` suites to the validating lane and gave the close-out a scoped tier in their place, `integration-changed`: the Go tests without `-short` of the changed packages and of every package that imports them, on one core.

That scoped run is hardly shorter than the whole suite, since most stories change a package that `flai/cmd` or `flai/internal/mcpserver` imports. The times come from the verify reports and job logs in `.flai-cache/verify`, on a host that ran other work beside them:

| Run | Time |
|-----|------|
| The scoped tier in S-1078's close-outs, seven runs | 15.5 to 18.7 min |
| The scoped tier in S-1067's close-outs, those that ran the whole tier | 13.4 to 17.3 min |
| The whole `integration` tier in close-outs before S-1078 | 18.4 to 20.5 min |
| The whole suite in the lane, on four cores, S-1078 | 4m11s |

The operator decided on 2026-12-30 that the close-out uses no integration tier, for now, and that `integration` stays for the lane alone. It is a first step to make stories faster, before a project gets its own control over its test gates and where they run.

Two properties of the `go-test` tier, which `integration-changed` covered, mattered once it ran in a close-out again. It selected only Go files and `testdata`, so a story that changed only a file a package embeds, such as `flai/internal/workflow/baseline/board.md`, would have run no Go test. And it was not marked `parallel`, so a story that also changes `flaiover/` would have run the two one after the other. Of the 72 stories verified from 15 to 29 December that changed Go code in `flai/`, 34 also changed `flaiover/`.

## Decision

This repository's close-out runs no integration tier. The Go tests that need real git or the whole monorepo first run in the validating lane.

1. **The board.** The story's moves from in-progress to `review` and from `review` to `validate` give `verify: {suites: [static, behavior], severity: warn}`. The lane's `runs` and the acceptance's `verify` do not change.
2. **`go-test` in the close-out.** With nothing to cover it, `go-test` runs there: `go test -short` on one core, for the changed packages and every package that imports them. A failing test stops the close-out. It selects `flai/**`, so a file that is not Go counts as a change to the package that holds it. It is `parallel` and stands just before `flaiover`, so the two run at once.
3. **The scoped tier stays, by name alone.** `integration-changed` keeps its command and its suite. No move names the suite, so no close-out runs it. `flai test --suite integration-changed <paths>` runs a package's real-git tests before the close-out.

What this changes of ADR-0409: its §1's suites on the two moves before the lane, and its §2's place for the scoped tier in the close-out. §3, how a scoped tier is selected, §4, four cores in the lane, and §5, the acceptance by hand from the lane, stand.

## Consequences

- A close-out's Go tests are shorter by what the real-git tests cost. For the whole suite on one core that was 1155 s without `-short` against 780 s with it, one run each.
- A story that breaks a real-git test passes its close-out and its review. The lane finds it, after the approval, and sends the story back to in-progress with a thread that names the test. `integration` failed in 7 of the 130 close-out runs from 15 to 29 December, and such failures are now send-backs.
- `TestMonorepoIsClean`, `TestRepositoryLintsClean`, and the two tests that prime this repository skip under `-short`, so they run in no close-out. The close-out's `check` step and `markdown` tier still check and lint the repository.
- ADR-0409 §5's gate carries more than it did. It refuses an acceptance by hand from the lane until the lane's suites passed at the story's head, and nothing before it runs a real-git test.
- A change that a real-git test covers is worth a run of `flai test --suite integration-changed <paths>` before the close-out. Nothing enforces it.
- In `flai test <paths>`, `go-test` runs after the cheap flaiover tiers, `shellcheck`, and `markdown`, where it ran before them.

## Alternatives considered

- **Removing `integration-changed` from the manifest.** No agent could then run one package's real-git tests, which is the gap [I-0505](../issues/I-0505-flai-test-runs-a-package-s-real-git-tests-only-through-the-whole-integration.md) recorded, just when the lane becomes the first place they run.
- **The changed packages alone in the close-out**, with no importer's tests. [D-0819](../digest/D-0819-this-repository-s-close-out-runs-the-go-tests-of-the-changed-packages-and-their.md) put that at a median of 7.6 minutes without `-short`. A short test broken in a package that imports the changed one would then show only in the lane.
- **More cores for the close-out's Go tests.** Several stories close out at once, and one core each keeps the host usable (S-0722).
- **`go-test` left unmarked and in its place.** A story that also changes `flaiover/` would then close out no sooner than before.
