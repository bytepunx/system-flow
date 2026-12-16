---
id: T-4133
type: task
nature: feature
title: Add publish_packages to the assistant's permissions in the manifest and its settings
status: done
parent: S-0976
owner: alex
created: 2026-12-16T15:45:02Z
updated: 2026-12-16T16:22:45Z
transitions:
  - to: ready
    at: 2026-12-16T16:10:42Z
    by: agent-S-0976
  - to: in-progress
    at: 2026-12-16T16:10:43Z
    by: agent-S-0976
  - to: done
    at: 2026-12-16T16:22:45Z
    by: agent-S-0976
stream: S-0976
tags: [cli]
touches: [flai/internal/manifest/manifest_roles.go, flai/internal/manifest/manifest_test.go, flai/internal/manifest/settings.go, flai/cmd/assistant.go, docs/users/flai-reference.md, docs/operators/settings.md]
after: [T-4130]
usage:
  source: log
  seconds: 722
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 17
      output: 78
      cache_read: 706410
      cache_write: 143257
      cost: 0.3431
---
# T-4133 Add publish_packages to the assistant's permissions in the manifest and its settings

## Work

Add `publish_packages` to the assistant's permissions beside `commit_repos`: the field and its constant in `flai/internal/manifest/manifest_roles.go`, off by default and the assistant's alone, and its meaning and risk in `assistantPermissionText` in `flai/internal/manifest/settings.go`. The risk says three things: a published version cannot be used again and reaches everyone who installs the package, it goes out under the operator's npm login, and the package's `prepublishOnly` and like scripts run as the operator, though `run_scripts` is off. Name it in the `--allow` help of `flai assistant send` in `flai/cmd/assistant.go`, regenerate `docs/users/flai-reference.md` with `make flai-reference`, and give it its own row in `docs/operators/settings.md`. Test it in `manifest_test.go`.

It waits for T-4130, which changes the same lines of the same files.

## Done when

- `flai manifest set roles.assistant.permissions.publish_packages true` writes the setting, and a role other than `assistant` is refused it.
- `settings.get` lists it with its meaning and the three risks.
- `flai assistant send --allow publish_packages` is accepted.
- `docs/operators/settings.md` has its row, and `flai test` passes on the changed paths, `TestSettingsIndex` and `TestReferenceIsCurrent` included.

## Notes
