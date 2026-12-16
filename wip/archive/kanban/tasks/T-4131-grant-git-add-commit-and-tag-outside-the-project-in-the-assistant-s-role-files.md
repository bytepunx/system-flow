---
id: T-4131
type: task
nature: feature
title: Grant git add, commit, and tag outside the project in the assistant's role files under commit_repos
status: done
parent: S-0976
owner: alex
created: 2026-12-16T15:29:57Z
updated: 2026-12-16T16:22:40Z
transitions:
  - to: ready
    at: 2026-12-16T16:10:42Z
    by: agent-S-0976
  - to: in-progress
    at: 2026-12-16T16:10:42Z
    by: agent-S-0976
  - to: done
    at: 2026-12-16T16:22:40Z
    by: agent-S-0976
stream: S-0976
tags: [cli]
touches: [flai/internal/roles/conditions.go, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/baseline_test.go, flai/internal/roles/baseline/assistant.md, design/workflows/roles/assistant.md, template/root/design/workflows/roles/assistant.md]
after: [T-4130]
usage:
  source: log
  seconds: 718
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1225
      output: 17839
      cache_read: 1483703
      cache_write: 176848
      cost: 1.7288
---
# T-4131 Grant git add, commit, and tag outside the project in the assistant's role files under commit_repos

## Work

Let a role file grant `git add`, `git commit`, and `git tag` under the condition `outside-project`, as S-0974 let it grant `git push` and `git remote add`: add them to `roles.GitGrants` and make `git tag` the assistant's exception in the table of calls no role may take in `flai/internal/roles/conditions.go`, held to the `commit_repos` permission as `git push` is to `publish_repos`. Grant them in the assistant's role file under a `commit_repos` permissions entry, in all three copies, `design/workflows/roles/assistant.md`, `flai/internal/roles/baseline/assistant.md`, and `template/root/design/workflows/roles/assistant.md`, kept equal. Its instructions say how to release a fix: change the files, run the repository's tests, commit with `git -C <full path>`, tag the version, push under `publish_repos`, and never amend, skip the hooks, or move or delete a tag. Test the grant and its refusal to every other role in `roles_test.go`, and the copies' equality in `baseline_test.go`.

It waits for T-4130, whose setting the permissions entry names.

## Done when

- The three copies grant `git add`, `git commit`, and `git tag` outside the project under `commit_repos`, and stay equal.
- A role file other than the assistant's that grants `git commit` or `git tag` is refused by `flai check`.
- `flai test` passes on the changed paths.

## Notes
