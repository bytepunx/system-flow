---
id: T-4113
type: task
nature: feature
title: Add run_commands to the assistant's permissions in the manifest and its settings
status: done
parent: S-0972
owner: alex
created: 2026-12-16T09:39:08Z
updated: 2026-12-16T09:56:44Z
transitions:
  - to: ready
    at: 2026-12-16T09:45:06Z
    by: agent-S-0972
  - to: in-progress
    at: 2026-12-16T09:45:06Z
    by: agent-S-0972
  - to: done
    at: 2026-12-16T09:56:44Z
    by: agent-S-0972
stream: S-0972
tags: [cli]
touches: [flai/internal/manifest/manifest_roles.go, flai/internal/manifest/manifest_test.go, flai/internal/manifest/settings.go, flai/cmd/assistant.go, docs/users/flai-reference.md, docs/operators/settings.md]
usage:
  source: log
  seconds: 698
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 991
      output: 4327
      cache_read: 689099
      cache_write: 41518
      cost: 0.5603
---
# T-4113 Add run_commands to the assistant's permissions in the manifest and its settings

## Work

Add `run_commands` to the assistant's permissions in `flai/internal/manifest/manifest_roles.go`: a `Permit` constant, an entry in `AssistantOnly`, since no other role takes it, and one in `AssistantPermissions`, so that `CheckAllowed` takes it for one message and `UnmarshalYAML` reads `roles.assistant.permissions.run_commands`. Give it its meaning and its risk in `assistantPermissionText` in `flai/internal/manifest/settings.go`, so that `settings.get`, `assistant.list`, the Settings tab's switch, and the message box's tick carry it with no dashboard change: the assistant may run shell commands that change files in any folder on the host, as the operator. Name it in the `--allow` help of `flai assistant send` in `flai/cmd/assistant.go`, write the reference again with `make flai-reference`, and add it to the `roles.assistant.permissions.<p>` row of `docs/operators/settings.md`, so the settings-index tests stay green. Test the lists and `CheckAllowed` in `manifest_test.go` and `settings_test.go`.

It waits for no task: the role file and the guard read what it adds.

## Done when

- `flai manifest set roles.assistant.permissions.run_commands true` writes the setting, and a role file that names it for another role is a `roles.grant` error.
- `settings.get` and `assistant.list` list it, off by default, with its meaning and its risk.
- `flai assistant send --allow run_commands` is taken, and the reference and the settings index are current.
- `flai test` passes on the changed paths.

## Notes
