---
id: T-4153
type: task
nature: improvement
title: Document how the assistant brings another repository's clone up to date in the settings text, the design, the operators' and users' docs, and the changelog
status: in-progress
parent: S-0981
owner: alex
created: 2026-12-17T08:29:33Z
updated: 2026-12-17T10:28:01Z
transitions:
  - to: ready
    at: 2026-12-17T10:28:00Z
    by: agent-S-0981
  - to: in-progress
    at: 2026-12-17T10:28:01Z
    by: agent-S-0981
stream: S-0981
tags: [cli]
touches: [flai/internal/manifest/settings.go, docs/users/flai.md, docs/operators/settings.md, design/system/strategic-agents.md, design/system/project-manifest.md, design/system/flai-cli.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, template/CHANGELOG.md]
after: [T-4151]
---
# T-4153 Document how the assistant brings another repository's clone up to date in the settings text, the design, the operators' and users' docs, and the changelog

## Work

Say what the ADR from T-4150 decided, and what T-4151 grants, wherever the assistant's permissions are described:

- the meaning and risk text of the ADR's setting in `flai/internal/manifest/settings.go`, which `settings.get` and the assistant's Settings tab show
- its row in `docs/operators/settings.md`
- the permission table and the bullet for the setting in `design/system/strategic-agents.md` § "What it does for the operator (S-0970)", and its list "What no permission opens"
- the setting's comment in `design/system/project-manifest.md`
- the assistant's permissions in `design/system/flai-cli.md` and `docs/users/flai.md`
- the commands the assistant's `permissions` entry may name, in `design/workflows/roles/README.md` and `template/root/design/workflows/roles/README.md`
- a line under `## Unreleased` in `template/CHANGELOG.md` for the role file change.

It waits for T-4151, whose grant names the commands these documents list. It shares no path with T-4152 and runs beside it.

## Done when

- Each document above names the new commands under the ADR's setting and the forms that stay refused, and links the ADR where the section links ADR-0386.
- `flai check --strict` and the markdown lint pass.
- `flai test` passes on the changed paths, the `settings-index` tier among them.

## Notes
