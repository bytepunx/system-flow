---
id: T-4661
type: task
nature: improvement
title: The design, the guides, the conventions' project additions, and the scripts' comments say that the close-out tests the changed packages alone and the rest first runs in the lane
status: done
parent: S-1085
owner: alex
created: 2026-12-30T03:09:31Z
updated: 2026-12-30T04:57:21Z
transitions:
  - to: ready
    at: 2026-12-30T04:56:53Z
    by: agent-S-1085
  - to: in-progress
    at: 2026-12-30T04:56:53Z
    by: agent-S-1085
  - to: done
    at: 2026-12-30T04:57:21Z
    by: agent-S-1085
stream: S-1085
tags: [cli]
touches: [design/system/workflow.md, design/system/project-manifest.md, design/system/devex.md, design/system/server-performance.md, design/system/workflow-agents.md, design/tech/go.md, design/conventions/code-quality.md, design/conventions/tooling.md, docs/contributors/index.md, docs/operators/index.md, docs/users/flai.md, scripts/close-out.sh, scripts/integration.sh, scripts/README.md, flai/internal/closeout/integration_script_test.go]
after: [T-4659, T-4660]
usage:
  source: log
  seconds: 28
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 71
      output: 3127
      cache_read: 472543
      cache_write: 23451
      cost: 0.3444
---
# T-4661 The design, the guides, the conventions' project additions, and the scripts' comments say that the close-out tests the changed packages alone and the rest first runs in the lane

## Work

It waits for the manifest and the board, whose shape these describe, and for the ADR, which they link.

- `design/system/workflow.md`: the sections "What this repository runs before the lane and in it" and "What a close-out's Go tests run", with the measured figures of `go-test` at two cores beside those of S-0722 and S-1078, and the paragraph on this repository's `verify.when`.
- `design/system/project-manifest.md`: what `go-test` selects and runs, and why, that `integration-changed` runs only by its suite's name, and what each covers in a close-out.
- `design/system/devex.md`, `design/system/server-performance.md`, `design/system/workflow-agents.md`, and `design/tech/go.md`: the lines on what the close-out runs and on how many cores, on the `verify` of the moves before the lane, and on which tiers are marked `parallel`.
- `design/conventions/code-quality.md` and `design/conventions/tooling.md`, below the marker alone: what a story's agent runs between tasks and at the close-out. An importing package's test, and one gated under `-short`, first fail in the lane unless their suite is named, so run `flai test --suite integration-changed <paths>` before the close-out for a change such tests cover.
- `docs/contributors/index.md`, `docs/operators/index.md`, and `docs/users/flai.md`: the same for each audience. The guide's example of a covered tier needs another tier than `go-test`.
- `scripts/close-out.sh`, `scripts/integration.sh`, their rows in `scripts/README.md`, and the comment of `TestTheIntegrationScriptsThreeRuns`: who runs `--packages`, and which suites a close-out runs. What `integration.sh` runs does not change.

`flai/cmd/test.go` and the reference it generates name the tier only as an example of a run by its suite, which stays true. The template does not change.

## Done when

- `flai touches suggest S-1085 --refs integration-changed` lists no file outside the accepted ADRs that says a close-out runs that tier.
- No living document, convention, or script comment says that this repository's close-out, or its `go-test`, runs a real-git test, an importing package's test, or on one core.
- Each text describes what is, with no story named as still to come.
- `flai check --strict` and `flai test` on the changed paths pass.

## Notes

Revised by agent-S-1085 on 2026-12-30 to the operator's second and third decisions (TH-1744).
