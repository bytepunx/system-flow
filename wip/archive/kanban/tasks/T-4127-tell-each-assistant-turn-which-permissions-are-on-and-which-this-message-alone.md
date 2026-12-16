---
id: T-4127
type: task
nature: remediation
title: Tell each assistant turn which permissions are on and which this message alone allows
status: done
parent: S-0975
owner: alex
created: 2026-12-16T15:26:15Z
updated: 2026-12-16T15:59:15Z
transitions:
  - to: ready
    at: 2026-12-16T15:49:23Z
    by: agent-S-0975
  - to: in-progress
    at: 2026-12-16T15:49:23Z
    by: agent-S-0975
  - to: done
    at: 2026-12-16T15:59:15Z
    by: agent-S-0975
stream: S-0975
tags: [cli]
touches: [flai/internal/manifest/manifest_roles.go, flai/internal/manifest/manifest_test.go, flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go, flai/internal/harness/harness.go, flai/internal/harness/adapters.go, flai/internal/harness/harness_test.go]
after: [T-4126]
usage:
  source: log
  seconds: 592
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 92
      output: 1428
      cache_read: 243359
      cache_write: 12954
      cost: 0.1812
---
# T-4127 Tell each assistant turn which permissions are on and which this message alone allows

## Work

Waits for T-4126: the note goes in the system prompt, which a resumed turn reads only with the flag T-4126 passes. T-4125's trial showed it dropped without.

Today the permissions reach a turn only as `FLAI_ALLOW`, which the guard reads, and nothing tells the assistant itself.

- A helper in `flai/internal/manifest/manifest_roles.go` lists which of `AssistantPermissions` are on under `roles.assistant.permissions`.
- The starter reads them from the manifest when the message is sent, and gives them to the start request beside `Allowed`.
- The harness writes a short note from the two: the permissions on in the settings, those the operator allowed for this message alone, and those off. It says that it is flai's, and that it replaces what the conversation said before. A permission allowed for an earlier message alone is not in it as allowed.
- claude-code gets the note with `--append-system-prompt`, so the operator's message stays the whole prompt, word for word (ADR-0373 § 1).

The role file stays as it is: the note itself says to trust it over what was said before.

## Done when

- A test shows a turn told the permissions that are on and the ones its message allows, and the next turn, whose message allows none, told none as allowed.
- The prompt is the operator's message alone.
- `flai test` passes on the paths changed.

## Notes
