---
id: T-4199
type: task
nature: remediation
title: A role's refusal for a setting that is off names the manifest the guard read it from
status: done
parent: S-0980
owner: alex
created: 2026-12-17T08:35:39Z
updated: 2026-12-17T09:46:36Z
transitions:
  - to: ready
    at: 2026-12-17T09:08:41Z
    by: agent-S-0980
  - to: in-progress
    at: 2026-12-17T09:08:41Z
    by: agent-S-0980
  - to: done
    at: 2026-12-17T09:46:35Z
    by: agent-S-0980
stream: S-0980
tags: [cli]
touches: [flai/internal/guard/roles.go, flai/internal/guard/assist.go, flai/internal/guard/assist_test.go, flai/cmd/guard_roles_test.go]
usage:
  source: log
  seconds: 2274
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 32
      output: 6120
      cache_read: 3245038
      cache_write: 91110
      cost: 1.4165
---
# T-4199 A role's refusal for a setting that is off names the manifest the guard read it from

## Work

In I-0500's second instance, the assistant and the operator could only guess that the guard read the permissions from somewhere other than the turn's note. A refusal that names its source would have shown the disagreement at once. Today a role's refusal for a setting under `roles.<name>.permissions` says only `..., which is off`. This comes from `shellWrite` and the call refusal in `flai/internal/guard/roles.go`, and from the script refusal in `flai/internal/guard/assist.go`.

- Where the refusal names a role's own setting, add the manifest the guard read it from: `which is off in <root>/system-flow.yaml`, with `g.Root`. Where the guard has no root because the project could not be read, say that the setting reads as off because the project could not be read.
- Keep the words `which is off` in the text, so the tests and the dashboard that match on them still do. Leave the orchestrator's `orchestration.permissions` refusals as they are.
- Add a test in `flai/internal/guard/assist_test.go` that a refused shell write under `run_commands` and a refused commit under `commit_repos` each name the manifest's path, and that one with no root says the project could not be read.

It waits for no other task. It shares no file with T-4197, so the two run together.

## Done when

- The new test passes.
- The existing tests under `flai/internal/guard` and `flai/cmd` that match the refusal text pass unchanged.
- `flai test flai/internal/guard/roles.go flai/internal/guard/assist.go flai/internal/guard/assist_test.go` passes.

## Notes

Drafted by planner-S-0980. This task makes the next disagreement of this kind visible; T-4197 removes the cause. The plan's thread proposes it as one the operator may drop.
