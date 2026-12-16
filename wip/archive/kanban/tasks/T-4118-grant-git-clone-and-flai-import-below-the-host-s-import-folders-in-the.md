---
id: T-4118
type: task
nature: feature
title: Grant git clone and flai import below the host's import folders in the assistant's role files
status: done
parent: S-0973
owner: alex
created: 2026-12-16T09:40:00Z
updated: 2026-12-16T10:03:49Z
transitions:
  - to: ready
    at: 2026-12-16T10:03:42Z
    by: agent-S-0973
  - to: in-progress
    at: 2026-12-16T10:03:42Z
    by: agent-S-0973
  - to: done
    at: 2026-12-16T10:03:49Z
    by: agent-S-0973
stream: S-0973
tags: [cli]
touches: [flai/internal/roles/conditions.go, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/baseline_test.go, flai/internal/roles/baseline/assistant.md, design/workflows/roles/assistant.md, template/root/design/workflows/roles/assistant.md]
after: [T-4117]
usage:
  source: log
  seconds: 7
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 716
      output: 1990
      cache_read: 302889
      cache_write: 18030
      cost: 0.2474
---
# T-4118 Grant git clone and flai import below the host's import folders in the assistant's role files

## Work

Add a condition to `flai/internal/roles/conditions.go`, such as `under-import-root`, that holds for `git clone` when its target folder, given or made from the URL in the working directory, lies below one of the host's import folders (`import_roots` in the host configuration, read, never written), and for `flai import` when the repository it imports does; and let a role file grant `git clone` under it, in place of the refusal of every `git` call in a role file in `flai/internal/roles/roles.go`'s `call()`, for the setting `roles.assistant.permissions.import_projects` alone. Add the entry under `import_projects` to the assistant's role file in `design/workflows/roles/assistant.md`, `flai/internal/roles/baseline/assistant.md`, and `template/root/design/workflows/roles/assistant.md`, with `flai import` and `git clone` under the condition, and name the permission in the body's item 6 and in the definition's description. Test the condition and the grant in `roles_test.go`; `baseline_test.go` keeps the three copies equal.

It waits for T-4117, whose `AssistantOnly` entry the check of the setting's owner reads.

## Done when

- The three copies grant `import_projects`, are equal, and parse with no finding.
- `git clone` under any other setting, or without the condition, is a finding of the roles check.
- The condition holds for a target below an import folder and not for one outside, with a path that climbs out with `..` or a link judged where it leads.
- `flai test` passes on the changed paths.

## Notes
