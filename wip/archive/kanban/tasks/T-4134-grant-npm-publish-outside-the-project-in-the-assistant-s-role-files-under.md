---
id: T-4134
type: task
nature: feature
title: Grant npm publish outside the project in the assistant's role files under publish_packages, with how to release a fix
status: done
parent: S-0976
owner: alex
created: 2026-12-16T15:45:12Z
updated: 2026-12-16T16:39:27Z
transitions:
  - to: ready
    at: 2026-12-16T16:22:59Z
    by: agent-S-0976
  - to: in-progress
    at: 2026-12-16T16:22:59Z
    by: agent-S-0976
  - to: done
    at: 2026-12-16T16:39:27Z
    by: agent-S-0976
stream: S-0976
tags: [cli]
touches: [flai/internal/roles/conditions.go, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/baseline_test.go, flai/internal/roles/baseline/assistant.md, design/workflows/roles/assistant.md, template/root/design/workflows/roles/assistant.md]
after: [T-4131, T-4133]
usage:
  source: log
  seconds: 988
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 963
      output: 14026
      cache_read: 1166507
      cache_write: 139040
      cost: 1.3592
---
# T-4134 Grant npm publish outside the project in the assistant's role files under publish_packages, with how to release a fix

## Work

Let a role file grant `npm publish`, `pnpm publish`, and `yarn publish` under the condition `outside-project`, the assistant's alone, in `flai/internal/roles/conditions.go` and `roles.go`, as T-4131 lets it grant `git commit`. Grant them in the assistant's role file under a `publish_packages` permissions entry, in all three copies, `design/workflows/roles/assistant.md`, `flai/internal/roles/baseline/assistant.md`, and `template/root/design/workflows/roles/assistant.md`, kept equal. Replace the instruction that forbids publishing a package with how to release a fix:

- change the version in `package.json`, and in the lockfile where there is one, from the shell under `run_commands`, never with `npm version`, `pnpm version`, or `yarn version`;
- commit and tag under `commit_repos` and push under `publish_repos`;
- run the repository's tests, and look at what `npm publish --dry-run` would send, before publishing;
- publish only the package and version the operator asked for, the folder named by its full path;
- report a publish npm refuses, such as for a login or a one-time password, as failed, and never log in or make a token.

Test the grant and its refusal to every other role in `roles_test.go`, and the copies' equality in `baseline_test.go`.

It waits for T-4131, which changes the same role files and condition table, and for T-4133, whose setting the entry names.

## Done when

- The three copies grant `npm`, `pnpm`, and `yarn publish` outside the project under `publish_packages`, carry the release instructions above, and stay equal.
- A role file other than the assistant's that grants a publish is refused by `flai check`.
- `flai test` passes on the changed paths.

## Notes

The refusal of `npm version` is what the operator decided on TH-1493 question 2, on 2026-12-16.
