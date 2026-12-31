---
id: T-4866
type: task
nature: remediation
title: Add edit_documents to the assistant's permissions in the manifest and its settings
status: backlog
parent: S-1131
owner: alex
created: 2026-12-31T23:53:39Z
updated: 2026-12-31T23:53:57Z
transitions: []
stream: S-1131
tags: [flai]
touches: [flai/internal/manifest/manifest_roles.go, flai/internal/manifest/manifest_test.go, flai/internal/manifest/settings.go, flai/cmd/assistant.go, docs/operators/settings.md, docs/users/flai-reference.md]
after: [T-4864]
---
# T-4866 Add edit_documents to the assistant's permissions in the manifest and its settings

## Work

Add the permission T-4864's ADR names, `edit_documents` unless the ADR says otherwise, as S-0976's T-4130 added `commit_repos`.

- In `flai/internal/manifest/manifest_roles.go`: the field, the constant, its place in `AssistantOnly`, and its case in `Permissions.Allows`.
- In `flai/internal/manifest/settings.go`: its text and its risk for the Settings tab. The risk is that a save goes to the main branch at once, where every agent reads it.
- In `flai/cmd/assistant.go`: its name in the help of `--allow`.
- In `docs/operators/settings.md`: its rows under `orchestration.permissions` and `roles.<name>.permissions`, and its name in the row of `roles.assistant.permissions.<p>`.
- Write `docs/users/flai-reference.md` again with `make flai-reference`.

The setting in this project's own `system-flow.yaml` is the operator's: leave it alone.

It waits for T-4864, which decides the permission's name and what it opens. Tests in `flai/internal/roles` and `flai/internal/guard` walk every permission of the assistant's, so they fail from here until the next two tasks grant it and hold it.

## Done when

- `flai manifest set roles.assistant.permissions.edit_documents=true` is taken, and `flai assistant send --allow edit_documents` accepts the name.
- Tests cover it off when unset, on when set, and allowed for a message.
- Tests cover the refusals: a value that is no boolean, and the key under `orchestration.permissions` and under another role.
- `flai test` on the changed paths passes, `settings-index` among its tiers.

## Notes
