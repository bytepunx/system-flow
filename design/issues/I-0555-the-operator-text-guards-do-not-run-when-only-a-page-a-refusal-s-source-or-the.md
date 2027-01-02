---
id: I-0555
title: The operator-text guards do not run when only a page, a refusal's source, or the shell list changes
class: defect
status: closed
count: 2
cost: 18m
first_reported: 2026-12-25T08:17:32Z
last_reported: 2027-01-01T15:19:35Z
updated: 2027-01-02T01:06:45Z
---

# I-0555 The operator-text guards do not run when only a page, a refusal's source, or the shell list changes

## Description
The operator-text guards do not run when only a page, a refusal's source, or the shell list changes

## Instances

### 2026-12-25T08:17:32Z
Story: S-1047.
S-1047's guards, flaiover/src/lib/no-host-commands.test.ts and flai/internal/serve/operator_text_test.go, read sources and docs/operators/index.md that import nothing they test. The vitest tier runs only the tests related to the files changed, and the go-test tier only the changed packages and their importers, so a change to a .svelte page, to flai/cmd, or to the shell list alone does not run them for paths; only flai test --all, the integration tier, and the merge queue's batch do. A tier with when paths like design-routes' (flaiover/src/**, flai/cmd/**, flai/internal/hostapi/**, docs/operators/index.md, docs/users/flai-reference.md) would run them where they matter.

### 2027-01-01T15:19:35Z
Story: S-1139.
S-1139 added `flai/cmd/preference.go`, whose messages name two commands with no row in the shell list. Four close-outs passed, since the go-test tier leaves `TestOperatorTextNamesNoCommandWithoutActionOrShellRow` to the integration suite. The validating lane's job found it and sent the story back (TH-1848), at the cost of another close-out and review.

## Remediation

Story S-1144 remediates this issue, created from it at 2027-01-01T15:21:21Z.
Closed 2027-01-02T01:06:45Z: S-1144 added two test tiers to `system-flow.yaml`, `operator-text` and `no-host-commands`. Each runs its guard by name when a file the guard reads changes, in `flai test` and in a story's close-out: the operator's text in `flai/cmd`, `flai/internal/serve`, and `flai/internal/hostapi`, a page or source of `flaiover/src`, the shell list in `docs/operators/index.md`, and `docs/users/flai-reference.md`.
