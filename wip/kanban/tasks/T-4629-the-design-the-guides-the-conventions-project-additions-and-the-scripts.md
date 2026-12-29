---
id: T-4629
type: task
nature: improvement
title: The design, the guides, the conventions' project additions, and the scripts' comments say what the close-out and the lane now run
status: done
parent: S-1078
owner: alex
created: 2026-12-29T17:30:25Z
updated: 2026-12-29T20:03:32Z
transitions:
  - to: ready
    at: 2026-12-29T19:50:08Z
    by: agent-S-1078
  - to: in-progress
    at: 2026-12-29T19:50:09Z
    by: agent-S-1078
  - to: done
    at: 2026-12-29T20:03:32Z
    by: agent-S-1078
stream: S-1078
tags: [cli]
touches: [design/system/workflow.md, design/system/project-manifest.md, design/system/devex.md, design/tech/go.md, design/tech/ci.md, design/conventions/code-quality.md, design/conventions/tooling.md, docs/contributors/index.md, docs/operators/index.md, docs/users/flai.md, scripts/close-out.sh, scripts/smoke.sh, scripts/README.md, flai/internal/check/check_test.go, flai/internal/mdlint/repo_test.go]
after: [T-4624, T-4628]
usage:
  source: log
  seconds: 803
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 92
      output: 3532
      cache_read: 903184
      cache_write: 23636
      cost: 0.4407
---
# T-4629 The design, the guides, the conventions' project additions, and the scripts' comments say what the close-out and the lane now run

## Work

It waits for the ADR, which these link, and for the manifest and the board, whose shape they describe.

- `design/system/workflow.md`: the section on a close-out's Go tests, with the four-core figures beside S-0722's table and one core kept for the close-out alone; the paragraph on this repository's `verify.when`; the acceptance's gates, for the acceptance by hand from the lane; and this repository's board under the validating lane.
- `design/system/project-manifest.md`: what this repository's tiers run, and when.
- `design/system/devex.md`, `design/tech/go.md`, and `design/tech/ci.md`: the lines that say the close-out runs `integration`, or that the integration suite runs on one core.
- `design/conventions/code-quality.md` and `tooling.md`, below the marker alone: which tiers the close-out runs, on how many cores, and `flai test --suite integration-changed <paths>` as the way to run a package's real-git tests before review.
- `docs/contributors/index.md`, `docs/operators/index.md`, and `docs/users/flai.md`: the same for each audience.
- `scripts/close-out.sh`, `scripts/smoke.sh`, and their rows in `scripts/README.md`: which tiers a close-out runs, and that `check.sh` and `lint-md.sh` run in the lane and not before it.
- The comments of `TestMonorepoIsClean` and `TestRepositoryLintsClean`: they skip under `flai verify` because `smoke` runs the same check, which now happens in the lane.

The template's files do not change, so `template/CHANGELOG.md` gains no line.

## Done when

- No living document, convention, or script comment says that a close-out runs the whole `integration` suite or `smoke` in this repository, or that the whole suite runs on one core.
- Each text describes what is, with no story named as still to come.
- `flai check --strict` and `flai test` on the changed paths pass.

## Notes
