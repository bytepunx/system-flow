---
id: T-3896
type: task
nature: improvement
title: Say in the roles README, its template copy, and the user guide which threads awaiting the operator the awaits-orchestrator condition holds for
status: done
parent: S-0915
owner: alex
created: 2026-12-09T05:08:30Z
updated: 2026-12-09T05:57:16Z
transitions:
  - to: ready
    at: 2026-12-09T05:39:39Z
    by: agent-S-0915
  - to: in-progress
    at: 2026-12-09T05:39:40Z
    by: agent-S-0915
  - to: done
    at: 2026-12-09T05:57:16Z
    by: agent-S-0915
stream: S-0915
tags: [flai, template]
touches: [design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, template/CHANGELOG.md, docs/users/flai.md]
after: [T-3891]
usage:
  source: log
  seconds: 1056
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 22
      output: 5182
      cache_read: 1176738
      cache_write: 58777
      cost: 0.7243
---
# T-3896 Say in the roles README, its template copy, and the user guide which threads awaiting the operator the awaits-orchestrator condition holds for

## Work

Bring the condition's documentation in line with T-3891's ADR.

- In `design/workflows/roles/README.md`, rewrite the condition table's `awaits-orchestrator` row, "The thread awaits the orchestrator or the operator", to say it holds for a thread awaiting the operator only when its newest entry is by a story's agent or a planner, with the ADR's link. Make the same change in the template's copy, `template/root/design/workflows/roles/README.md`, with the link relative to that file.
- Add a line under `## Unreleased` in `template/CHANGELOG.md` for the README change, naming S-0915, the ADR, and I-0445, and the flai release it needs, as the lines above it do.
- In `docs/users/flai.md`, in the trigger paragraph that defines `awaits-orchestrator`, say that a thread awaiting you starts the orchestrator only when its newest entry is by a story's agent or a planner, so `flai serve`'s own entries, such as the starved board's, start no run.

Waits for T-3891, whose ADR these lines link and restate. It shares no path with T-3895, so the two run together.

## Done when

- Both copies of the roles README and `docs/users/flai.md` say which threads awaiting the operator the condition holds for, and link the ADR.
- `template/CHANGELOG.md` has the line under `## Unreleased`.
- The markdown lint and `flai check --strict` pass on the changed files.

## Notes
