---
id: T-4324
type: task
nature: feature
title: The merger's role file, in the template, in this repository, and in flai's baseline
status: backlog
parent: S-1018
owner: alex
created: 2026-12-19T19:43:01Z
updated: 2026-12-19T19:43:01Z
transitions: []
stream: S-1018
tags: [cli, template, agents]
touches: [template/root/design/workflows/roles/merger.md, design/workflows/roles/merger.md, flai/internal/roles/baseline/merger.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, template/CHANGELOG.md, flai/internal/roles/baseline.go, flai/internal/roles/roles.go, flai/internal/conventions/conventions.go]
---
# T-4324 The merger's role file, in the template, in this repository, and in flai's baseline

## Work

Write `merger.md` in ADR-0207's format, as S-1015's ADR fixes it: its action, trigger, item (a session), topics, permissions, calls (`flai upgrade status`, `diff`, `resolve`, and reads), tools, and a prompt that tells it to read each changed file's base, template, and project versions, carry the project's customizations over the new template in the upgrade's worktree, resolve each block with a note, and leave to the operator what it cannot settle. Put the same bytes in `template/root/design/workflows/roles/`, `design/workflows/roles/`, and `flai/internal/roles/baseline/` (D-0433), register it in `baseline.go` and `roles.go`, give it its verb in `conventions.go`, name it in both roles READMEs, and add a line to `template/CHANGELOG.md` under `## Unreleased`. It waits for no task: the role file names the resolve command by the ADR's name.

## Done when

`flai role list` and `flai role show merger` show the role, `TestBaselineIsTheTemplatesRoles` passes, and `flai check --strict` validates the file.

## Notes
