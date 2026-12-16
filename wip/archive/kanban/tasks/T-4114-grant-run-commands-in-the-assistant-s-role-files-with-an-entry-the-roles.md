---
id: T-4114
type: task
nature: feature
title: Grant run_commands in the assistant's role files with an entry the roles package checks
status: done
parent: S-0972
owner: alex
created: 2026-12-16T09:39:16Z
updated: 2026-12-16T09:57:42Z
transitions:
  - to: ready
    at: 2026-12-16T09:56:46Z
    by: agent-S-0972
  - to: in-progress
    at: 2026-12-16T09:56:47Z
    by: agent-S-0972
  - to: done
    at: 2026-12-16T09:57:42Z
    by: agent-S-0972
stream: S-0972
tags: [cli]
touches: [flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/baseline/assistant.md, design/workflows/roles/assistant.md, template/root/design/workflows/roles/assistant.md, flai/internal/roles/conditions.go]
after: [T-4113]
usage:
  source: log
  seconds: 55
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 228
      output: 998
      cache_read: 158954
      cache_write: 9577
      cost: 0.1292
---
# T-4114 Grant run_commands in the assistant's role files with an entry the roles package checks

## Work

Give a permission entry of a role file a way to grant shell commands that write files outside the temporary folder, as `scripts: true` grants script files: such as `writes: true`, taken only under `roles.assistant.permissions.run_commands`, in `flai/internal/roles/roles.go`'s `permission()`, which reports it under any other setting as it reports a misplaced `scripts: true`. Add the entry under `run_commands` to the assistant's role file in `design/workflows/roles/assistant.md`, `flai/internal/roles/baseline/assistant.md`, and `template/root/design/workflows/roles/assistant.md`, and name the permission in the body's list of what needs the operator's permission, item 6, and in the definition's description. Test the entry and its misplacement in `roles_test.go`; `baseline_test.go` keeps the three copies equal.

It waits for T-4113, whose `AssistantOnly` entry the check of the setting's owner reads.

## Done when

- The three copies grant `run_commands`, are equal, and parse with no finding.
- An entry that grants writes under any other setting is a finding of the roles check.
- `flai test` passes on the changed paths.

## Notes
