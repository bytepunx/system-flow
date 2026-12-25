---
id: I-0555
title: The operator-text guards do not run when only a page, a refusal's source, or the shell list changes
class: defect
status: open
count: 1
cost: 10m
first_reported: 2026-12-25T08:17:32Z
last_reported: 2026-12-25T08:17:32Z
updated: 2026-12-25T08:17:32Z
---

# I-0555 The operator-text guards do not run when only a page, a refusal's source, or the shell list changes

## Description
The operator-text guards do not run when only a page, a refusal's source, or the shell list changes

## Instances

### 2026-12-25T08:17:32Z
Story: S-1047.
S-1047's guards, flaiover/src/lib/no-host-commands.test.ts and flai/internal/serve/operator_text_test.go, read sources and docs/operators/index.md that import nothing they test. The vitest tier runs only the tests related to the files changed, and the go-test tier only the changed packages and their importers, so a change to a .svelte page, to flai/cmd, or to the shell list alone does not run them for paths; only flai test --all, the integration tier, and the merge queue's batch do. A tier with when paths like design-routes' (flaiover/src/**, flai/cmd/**, flai/internal/hostapi/**, docs/operators/index.md, docs/users/flai-reference.md) would run them where they matter.

## Remediation
