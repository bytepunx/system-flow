---
id: T-4151
type: task
nature: improvement
title: Grant the assistant git fetch, ls-remote, switch, checkout, and fast-forward merge and pull outside the project in its role files
status: done
parent: S-0981
owner: alex
created: 2026-12-17T08:29:11Z
updated: 2026-12-17T10:27:42Z
transitions:
  - to: ready
    at: 2026-12-17T10:14:16Z
    by: agent-S-0981
  - to: in-progress
    at: 2026-12-17T10:14:16Z
    by: agent-S-0981
  - to: done
    at: 2026-12-17T10:27:42Z
    by: agent-S-0981
stream: S-0981
tags: [cli]
touches: [flai/internal/roles/conditions.go, flai/internal/roles/roles_test.go, flai/internal/roles/baseline_test.go, flai/internal/roles/baseline/assistant.md, design/workflows/roles/assistant.md, template/root/design/workflows/roles/assistant.md]
after: [T-4150]
usage:
  source: log
  seconds: 804
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 34
      output: 198
      cache_read: 1425792
      cache_write: 138977
      cost: 0.6335
---
# T-4151 Grant the assistant git fetch, ls-remote, switch, checkout, and fast-forward merge and pull outside the project in its role files

## Work

Add the git commands the ADR from T-4150 opens to the role vocabulary in `flai/internal/roles/conditions.go`, as S-0976 added `git add`, `git commit`, and `git tag`:

- a constant for each command
- each in `GitGrants`
- each in the calls of `CondOutsideProject` and its `Allows` text
- each in the grant table under the permission the ADR names
- a refusal form for each, saying which forms no setting allows.

Name them in the assistant's `permissions` entry for that setting, each `when: outside-project`, in the baseline role file `flai/internal/roles/baseline/assistant.md` and in `design/workflows/roles/assistant.md` and `template/root/design/workflows/roles/assistant.md`. In the body of each, tell the assistant how to bring a stale clone to the released tag or `main` before it commits a fix there: fetch, switch to the branch or tag, then fast-forward. Test the vocabulary and the role files in `conditions_test.go`, `roles_test.go`, and `baseline_test.go`.

It waits for T-4150, whose ADR names the commands, the setting, and the forms refused.

## Done when

- `flai check --strict` passes with the three role files naming the new commands under the ADR's setting, `when: outside-project`.
- A role file other than the assistant's that names one of them is a `roles.grant` error.
- `flai test` passes on the changed paths.

## Notes
