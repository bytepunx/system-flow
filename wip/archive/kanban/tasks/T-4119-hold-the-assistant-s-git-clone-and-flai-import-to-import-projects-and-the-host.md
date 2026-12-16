---
id: T-4119
type: task
nature: feature
title: Hold the assistant's git clone and flai import to import_projects and the host's import folders in flai guard
status: done
parent: S-0973
owner: alex
created: 2026-12-16T09:40:05Z
updated: 2026-12-16T10:03:52Z
transitions:
  - to: ready
    at: 2026-12-16T10:03:51Z
    by: agent-S-0973
  - to: in-progress
    at: 2026-12-16T10:03:51Z
    by: agent-S-0973
  - to: done
    at: 2026-12-16T10:03:51Z
    by: agent-S-0973
stream: S-0973
tags: [cli]
touches: [flai/internal/guard/assist_test.go, flai/internal/guard/roles.go, flai/internal/guard/guard_refusals.go, flai/cmd/guard.go, flai/internal/guard/import.go, flai/internal/guard/import_test.go, flai/internal/guard/guard.go, flai/internal/guard/guard_rules.go, flai/cmd/guard_test.go, flai/cmd/plan.go, flai/cmd/assistant_test.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/serve/agents_start.go, flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go, flai/internal/serve/serve.go]
after: [T-4118]
usage:
  source: log
  seconds: 0
  models: []
---
# T-4119 Hold the assistant's git clone and flai import to import_projects and the host's import folders in flai guard

## Work

In `flai guard`, for the role `assist` alone, let `git clone` and `flai import` pass while the role file's `import_projects` entry is on, through the manifest's setting or `FLAI_ALLOW`, and its condition holds, in place of the refusal of git's writes in `flai/internal/guard/roles.go` and `guard_refusals.go`. Refuse a clone or an import outside the import folders with a refusal that names the folders and says only the operator adds one, with `flai serve import add`; refuse either while the permission is off with a refusal that names the setting. Every other git write stays refused, and so does `flai serve import add` and `remove` (ADR-0220). Check that `flai import --yes` runs with no prompt, as the board's `import.run` does, and that the import registers the project with the running `flai serve`. Say it in the help of `flai guard` in `flai/cmd/guard.go`. Test each case, on, off, allowed for the message, inside and outside an import folder, in `assist_test.go`.

It waits for T-4118, whose role file entry and condition the guard reads.

## Done when

- With `import_projects` on or allowed, `git clone <url> <import folder>/x` and `flai import <import folder>/x --yes` pass for the assistant.
- A target outside every import folder is refused, naming the folders; with the permission off both are refused, naming the setting.
- `git commit` and `flai serve import add` stay refused with the permission on.
- `flai test` passes on the changed paths.

## Notes
