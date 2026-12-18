---
id: T-4247
type: task
nature: feature
title: The baseline story.md, explore.md, and verify.md list today's grants
status: backlog
parent: S-1002
owner: alex
created: 2026-12-17T21:13:05Z
updated: 2026-12-17T21:13:05Z
transitions: []
stream: S-1002
tags: [cli, template]
touches: [flai/internal/roles/baseline_test.go, flai/internal/roles/baseline/story.md, flai/internal/roles/baseline/explore.md, flai/internal/roles/baseline/verify.md, template/root/design/workflows/roles/story.md, template/root/design/workflows/roles/explore.md, template/root/design/workflows/roles/verify.md, design/workflows/roles/story.md, design/workflows/roles/explore.md, design/workflows/roles/verify.md]
after: [T-4246]
---
# T-4247 The baseline story.md, explore.md, and verify.md list today's grants

## Work

Write into each baseline file the `tools`, `commands`, and `files` that today's Go allows the story's agent, the explorer, and the verifier: the read tables in `flai/internal/guard/guard_tables.go`, `subAgent` in `guard_rules.go`, ADR-0127's ADR writes, and ADR-0186's `flai components`. Keep the three copies of each equal. Waits for T-4246, whose validation the files must pass.

## Done when

- The copies are equal, the baseline test passes, and `flai check --strict` reports nothing on them.

## Notes
