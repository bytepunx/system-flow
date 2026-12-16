---
id: T-4117
type: task
nature: feature
title: Add import_projects to the assistant's permissions in the manifest and its settings
status: done
parent: S-0973
owner: alex
created: 2026-12-16T09:39:51Z
updated: 2026-12-16T10:03:22Z
transitions:
  - to: ready
    at: 2026-12-16T09:48:01Z
    by: agent-S-0973
  - to: in-progress
    at: 2026-12-16T09:48:01Z
    by: agent-S-0973
  - to: done
    at: 2026-12-16T10:03:22Z
    by: agent-S-0973
stream: S-0973
tags: [cli]
touches: [flai/internal/manifest/manifest_roles.go, flai/internal/manifest/manifest_test.go, flai/internal/manifest/settings.go, flai/cmd/assistant.go, docs/users/flai-reference.md, docs/operators/settings.md]
usage:
  source: log
  seconds: 921
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 7875
      output: 21877
      cache_read: 3329654
      cache_write: 198206
      cost: 2.7202
---
# T-4117 Add import_projects to the assistant's permissions in the manifest and its settings

## Work

Add `import_projects` to the assistant's permissions in `flai/internal/manifest/manifest_roles.go`: a `Permit` constant, an entry in `AssistantOnly`, since no other role takes it, and one in `AssistantPermissions`, so that `CheckAllowed` takes it for one message and `UnmarshalYAML` reads `roles.assistant.permissions.import_projects`. Give it its meaning and its risk in `assistantPermissionText` in `flai/internal/manifest/settings.go`, so that `settings.get`, `assistant.list`, the Settings tab's switch, and the message box's tick carry it with no dashboard change: the assistant may clone a repository into the host's import folders and import it as a flai project, which writes to the repository, runs its tests as the operator, commits there, and has `flai serve` serve it. Name it in the `--allow` help of `flai assistant send` in `flai/cmd/assistant.go`, write the reference again with `make flai-reference`, and add it to the `roles.assistant.permissions.<p>` row of `docs/operators/settings.md`, so the settings-index tests stay green. Test the lists and `CheckAllowed` in `manifest_test.go` and `settings_test.go`.

It waits for no task: the role file and the guard read what it adds.

## Done when

- `flai manifest set roles.assistant.permissions.import_projects true` writes the setting, and a role file that names it for another role is a `roles.grant` error.
- `settings.get` and `assistant.list` list it, off by default, with its meaning and its risk.
- `flai assistant send --allow import_projects` is taken, and the reference and the settings index are current.
- `flai test` passes on the changed paths.

## Notes
