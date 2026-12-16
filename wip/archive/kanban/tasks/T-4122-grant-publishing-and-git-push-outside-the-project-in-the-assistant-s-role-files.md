---
id: T-4122
type: task
nature: feature
title: Grant publishing and git push outside the project in the assistant's role files, as the one exception to the calls no role may take
status: done
parent: S-0974
owner: alex
created: 2026-12-16T09:40:27Z
updated: 2026-12-16T10:56:20Z
transitions:
  - to: ready
    at: 2026-12-16T10:32:27Z
    by: agent-S-0974
  - to: in-progress
    at: 2026-12-16T10:32:27Z
    by: agent-S-0974
  - to: done
    at: 2026-12-16T10:56:20Z
    by: agent-S-0974
stream: S-0974
tags: [cli]
touches: [flai/internal/roles/conditions.go, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/baseline_test.go, flai/internal/roles/baseline/assistant.md, design/workflows/roles/assistant.md, template/root/design/workflows/roles/assistant.md]
after: [T-4121]
usage:
  source: log
  seconds: 1433
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 4332
      output: 29081
      cache_read: 4461805
      cache_write: 216512
      cost: 3.2177
---
# T-4122 Grant publishing and git push outside the project in the assistant's role files, as the one exception to the calls no role may take

## Work

In `flai/internal/roles/conditions.go`, let the table of calls no role file may grant (`flai release`, `git push`, and the rest, `Forbids`) take one exception: under `roles.assistant.permissions.publish_repos` alone, `flai release --pending`, the MCP tool `release_publish`, and `git push` and `git remote add` under a new condition, such as `outside-project`, that holds when the repository the git command runs in is neither this project's main checkout nor one of its story worktrees. `flai push` and `flai forge push` stay forbidden. Let `flai/internal/roles/roles.go`'s `call()` take those git calls for that setting alone. Add the entry under `publish_repos` to the assistant's role file in `design/workflows/roles/assistant.md`, `flai/internal/roles/baseline/assistant.md`, and `template/root/design/workflows/roles/assistant.md`, add `mcp__flai__release_publish` to its definition's tools, name the permission in the body's item 6 and in the definition's description, and change item 9, which says never to publish, to say it publishes only with this permission and never forces. Test the exception, the condition, and that every other role is still refused them, in `roles_test.go`; `baseline_test.go` keeps the three copies equal.

It waits for T-4121, whose `AssistantOnly` entry the check of the setting's owner reads.

## Done when

- The three copies grant `publish_repos`, are equal, and parse with no finding.
- A role file that grants `flai release`, `release_publish`, or `git push` under any other setting is still a finding of the roles check.
- The condition holds in a repository outside the project and not in its main checkout or a story's worktree.
- `flai test` passes on the changed paths.

## Notes
