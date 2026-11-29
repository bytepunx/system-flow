---
id: D-0693
title: When flai upgrade adds a workflow file it migrated from the manifest's queue keys, the lock records the template's hash for it, not the written file's, so the next upgrade does not report the project's board.md as a changed baseline
kind: decision
sources: [S-0813, T-3461]
topics: [template, workflow, flai, go, code]
paths: [flai/internal/upgrade/upgrade.go, flai/internal/upgrade/upgrade_test.go, design/workflows/board.md]
date: 2026-11-29
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0693 When flai upgrade adds a workflow file it migrated from the manifest's queue keys, the lock records the template's hash for it, not the written file's, so the next upgrade does not report the project's board.md as a changed baseline

S-0813 made `flai upgrade` write the mapped `verify` on the move to review into the template's `design/workflows/board.md` when it adds that file to a project whose manifest sets `queue` without `when` ([ADR-0323](../adrs/0323-a-tier-s-queue-and-when-are-read-as-the-workflow-file-s-suites-a-suite-all-of.md) §4). The file it writes then differs from the template's. Its narrative's Decisions (`wip/archive/agents/S-0813.md`) record what the lock keeps:

> T-3461: the lock records the template's hash for an added, migrated board.md, so the next upgrade does not report a changed baseline.

`system-flow.lock.yaml` tells a project's edits from the baseline by the hash of what the template rendered ([ADR-0015](../adrs/0015-template-lock-file.md)). A story that makes `flai upgrade` write a template file other than verbatim records the template's hash for it, as T-3461 does, so the next upgrade sees the baseline unchanged, and ADR-0307 §4 keeps the project's file from then on.

Source: S-0813, T-3461.
