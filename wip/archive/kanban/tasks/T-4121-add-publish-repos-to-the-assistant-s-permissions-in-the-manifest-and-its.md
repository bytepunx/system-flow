---
id: T-4121
type: task
nature: feature
title: Add publish_repos to the assistant's permissions in the manifest and its settings
status: done
parent: S-0974
owner: alex
created: 2026-12-16T09:40:19Z
updated: 2026-12-16T10:31:50Z
transitions:
  - to: ready
    at: 2026-12-16T10:19:38Z
    by: agent-S-0974
  - to: in-progress
    at: 2026-12-16T10:19:38Z
    by: agent-S-0974
  - to: done
    at: 2026-12-16T10:31:50Z
    by: agent-S-0974
stream: S-0974
tags: [cli]
touches: [flai/internal/manifest/manifest_roles.go, flai/internal/manifest/manifest_test.go, flai/internal/manifest/settings.go, flai/cmd/assistant.go, docs/users/flai-reference.md, docs/operators/settings.md]
usage:
  source: log
  seconds: 732
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 966
      output: 6487
      cache_read: 995280
      cache_write: 48297
      cost: 0.7178
---
# T-4121 Add publish_repos to the assistant's permissions in the manifest and its settings

## Work

Add `publish_repos` to the assistant's permissions in `flai/internal/manifest/manifest_roles.go`: a `Permit` constant, an entry in `AssistantOnly`, since no other role takes it, and one in `AssistantPermissions`, so that `CheckAllowed` takes it for one message and `UnmarshalYAML` reads `roles.assistant.permissions.publish_repos`. Give it its meaning and its risk in `assistantPermissionText` in `flai/internal/manifest/settings.go`, so that `settings.get`, `assistant.list`, the Settings tab's switch, and the message box's tick carry it with no dashboard change: the assistant may publish this project's accepted work and push other repositories to any remote the operator's credentials reach, which others then see and cannot be taken back. Name it in the `--allow` help of `flai assistant send` in `flai/cmd/assistant.go`, write the reference again with `make flai-reference`, and add it to the `roles.assistant.permissions.<p>` row of `docs/operators/settings.md`, so the settings-index tests stay green. Test the lists and `CheckAllowed` in `manifest_test.go` and `settings_test.go`.

It waits for no task: the role file and the guard read what it adds.

## Done when

- `flai manifest set roles.assistant.permissions.publish_repos true` writes the setting, and a role file that names it for another role is a `roles.grant` error.
- `settings.get` and `assistant.list` list it, off by default, with its meaning and its risk.
- `flai assistant send --allow publish_repos` is taken, and the reference and the settings index are current.
- `flai test` passes on the changed paths.

## Notes
