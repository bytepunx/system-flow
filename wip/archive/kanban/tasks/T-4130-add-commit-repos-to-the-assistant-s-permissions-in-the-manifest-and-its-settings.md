---
id: T-4130
type: task
nature: feature
title: Add commit_repos to the assistant's permissions in the manifest and its settings
status: done
parent: S-0976
owner: alex
created: 2026-12-16T15:29:48Z
updated: 2026-12-16T16:10:26Z
transitions:
  - to: ready
    at: 2026-12-16T15:56:59Z
    by: agent-S-0976
  - to: in-progress
    at: 2026-12-16T15:56:59Z
    by: agent-S-0976
  - to: done
    at: 2026-12-16T16:10:26Z
    by: agent-S-0976
stream: S-0976
tags: [cli]
touches: [flai/internal/manifest/manifest_roles.go, flai/internal/manifest/manifest_test.go, flai/internal/manifest/settings.go, flai/cmd/assistant.go, docs/users/flai-reference.md, docs/operators/settings.md]
usage:
  source: log
  seconds: 807
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 975
      output: 14209
      cache_read: 1181761
      cache_write: 140858
      cost: 1.377
---
# T-4130 Add commit_repos to the assistant's permissions in the manifest and its settings

## Work

Add `commit_repos` to the assistant's permissions as S-0974 added `publish_repos`: the field and its constant in `flai/internal/manifest/manifest_roles.go` (`AssistantPermissions`, `AssistantOnly`, `CheckAllowed`), off by default and the assistant's alone, and its meaning and risk in `assistantPermissionText` in `flai/internal/manifest/settings.go`. The risk says that a commit runs the other repository's hooks as the operator, though `run_scripts` is off, as ADR-0383 says of `pre-push`. Name it in the `--allow` help of `flai assistant send` in `flai/cmd/assistant.go`, regenerate `docs/users/flai-reference.md` with `make flai-reference`, and give it its own row in `docs/operators/settings.md`. Test that `flai manifest set` writes it and `settings.get` lists it, in `manifest_test.go`.

It waits for no other task: the role files and the guard read the setting it adds.

## Done when

- `flai manifest set roles.assistant.permissions.commit_repos true` writes the setting, and a role other than `assistant` is refused it.
- `settings.get` lists it with its meaning and its risk, hooks included.
- `flai assistant send --allow commit_repos` is accepted.
- `docs/operators/settings.md` has its row, and `flai test` passes on the changed paths, `TestSettingsIndex` and `TestReferenceIsCurrent` included.

## Notes
