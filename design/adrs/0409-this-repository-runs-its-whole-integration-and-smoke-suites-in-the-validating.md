---
id: ADR-0409
title: "This repository runs its whole integration and smoke suites in the validating lane alone, on four cores, and its close-out runs the Go tests of what a story changes through a scoped all_only tier, filled from the changed paths"
status: accepted
date: 2026-12-29
supersedes: []
superseded_by: []
refines: [ADR-0232, ADR-0312, ADR-0359]
topics: [cli, flai, workflow, manifest, testing]
---

# ADR-0409 This repository runs its whole integration and smoke suites in the validating lane alone, on four cores, and its close-out runs the Go tests of what a story changes through a scoped all_only tier, filled from the changed paths

## Context

A story that changes `flai/` or `template/` ran the whole `integration` tier, `go test ./...` on one core, and `smoke` at every close-out round, and both again in the validating lane. The tier's median time had grown to about 16 minutes by late December 2026. A story's agent had no way to run one package's real-git tests before that whole run ([I-0505](../issues/I-0505-flai-test-runs-a-package-s-real-git-tests-only-through-the-whole-integration.md), [I-0560](../issues/I-0560-flai-test-on-a-story-s-paths-passes-a-git-backed-test-that-only-the-close-out-s.md)).

S-0722 held the suite to one core because several stories close out at once. The validating lane ([ADR-0394](0394-a-validating-lane-a-state-of-the-waiting-kind-after-review-with-a-wip-limit-of.md)) has the limit 1, so that reason does not hold there. The operator decided on 2026-12-29 that the two suites run whole only when a story enters the lane, on four cores, and that the close-out runs integration scoped to the change.

Three things stood in the way. A close-out ran every `all_only` tier whole, with `./...` for a placeholder, and `flai test` with paths never ran one, so the manifest alone could not write a scoped tier. A close-out runs the suites of the moves out of the state its story is in, so one asked for in review ran whatever the move into the lane needed, and that move named nothing, which reads as every suite. And an acceptance whose `verify` gives `all` checked no suite by name, which was safe only while every close-out ran them all.

## Decision

The whole `integration` and `smoke` suites run for a story in the validating lane alone. The close-out runs the Go tests of what the story changes, those that need real git included.

1. **This repository's board.** The story's moves from in-progress to `review` and from `review` to `validate` give `verify: {suites: [static, behavior, integration-changed], severity: warn}`, with no `when`. The lane's `runs` stays `{suites: [integration, smoke], kluster: [deploy, checks]}`. The acceptance keeps `suites: all` and its `when`.
2. **The scoped tier.** `integration-changed` runs `scripts/integration.sh --packages -json "{importers}"` in `flai/`, for `flai/**`: `go test` without `-short`, on one core, for the changed packages and every package that imports them. It is `all_only`, in a suite of its own, covers `go-test`, and is covered by `integration`.
3. **How a scoped tier is selected.** An `all_only` tier that gives `paths` and whose `command` holds `{packages}`, `{importers}`, or `{files}` is scoped. A story's close-out selects it by its paths, fills the placeholder from them, and leaves the tier out when they give it nothing. `flai test --suite <suite> <paths>` does the same, since the suite is named; `flai test <paths>` still leaves it out. `--all`, `--at`, and the tier's name run it whole. An `all_only` tier with no placeholder, or with no `paths`, runs whole as before. The manifest gains no key, so an older flai reads it and runs the tier whole.
4. **Four cores.** `scripts/integration.sh` runs the whole suite with `-p 4` and a `GOMAXPROCS` measured to keep the mean under four cores. The scoped run keeps S-0722's one core, since several close-outs still run at once. The figures are in [workflow.md](../system/workflow.md#what-a-close-outs-go-tests-run-s-0722).
5. **The acceptance by hand from the lane.** Under an acceptance whose `verify` gives `all`, a story in the lane is refused as `verify_suites` until the suites its lane's `runs` names passed at the head of its branch, in the state job of its entry into the lane or in its last `flai verify`. A job or a report that cannot be read shows nothing, so the acceptance is refused unless the other shows them passed, and a head that cannot be read always refuses it. The lane's own landing already needs its job passed there, and the approval of a story in review is not held.

What this changes of the ADRs it refines:

- **[ADR-0359](0359-a-transition-s-verify-gives-when-path-patterns-per-suite-so-that-while-the.md) §4** gave this repository's move to review `all` with a `when` for the two suites. That move no longer names them, so it gives no `when`. The acceptance's `when` stands, and so does everything ADR-0359 says of the key.
- **[ADR-0312](0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md)** stands: suites, `verify`, `runs`, and `verify_at` mean what they did. §3's `verify_suites`, which held nothing under `all`, now holds an acceptance by hand from the lane, as 5 says.
- **[ADR-0232](0232-in-a-close-out-and-a-merge-queue-batch-the-smoke-tier-s-check-sh-and-lint-md-sh.md)** stands where `smoke` runs, which in this repository is the lane. Before the lane, the repository check is `flai verify`'s own `check` step and the markdown lint is the `markdown` tier; `check.sh` and `lint-md.sh` run in the lane. `TestMonorepoIsClean` and `TestRepositoryLintsClean` still skip under `flai verify`, the scoped tier included.

The template does not follow: its board gives `verify: all`, and a project that wants this shape names its suites as this repository does.

## Consequences

- A close-out runs no Go test of a package the story neither changes nor reaches through an import, and none of the scripts `smoke` runs. A failure only those find comes back from the lane as a send-back, after review.
- A story that changes `template/` and no Go package runs the `template` tier before review, and no Go test until the lane.
- `flai test --suite integration-changed <paths>` runs a package's real-git tests before the close-out.
- Most stories change a package that `flai/cmd` or `flai/internal/mcpserver` imports, so `{importers}` still selects most of the suite for them. The lane's four cores are then the larger part of the gain.
- Four cores can bring out tests that fail only under load. They then send a story back from the lane. Going back to one core is the operator's decision.
- In any project, an `all_only` tier with `paths` and a placeholder ran whole in a close-out, and now runs for the changed paths. To keep the whole run, write its `command` without a placeholder.
- A change to `go.mod` or `go.sum` alone selects only the root package in the scoped tier, so what a new version of a library breaks elsewhere shows in the lane, unless `vet` finds it.

## Alternatives considered

- **A scoped tier without `all_only`.** It would run in every `flai test` between tasks, which is meant to stay short.
- **A new manifest key for a scoped tier.** The installed flai refuses a key it does not know, so this repository's manifest could not carry it before a release. The placeholder already says what the tier runs on.
- **`integration` and `smoke` listed on the acceptance.** The lane's pull judges a story in review by that list, and would hold every story that has not run the two, which is every story.
- **No `verify` on the move into the lane.** A close-out asked for in review, such as Rebase and resolve, would run every suite.
- **Every core in the lane.** The host runs several projects and other stories' close-outs beside the lane. The operator chose four as a first figure.
- **The template's board changed too.** A project made from the template has one `integration` tier, and nothing scoped to run in its place.
