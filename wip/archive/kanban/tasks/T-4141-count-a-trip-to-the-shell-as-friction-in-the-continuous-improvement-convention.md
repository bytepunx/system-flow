---
id: T-4141
type: task
nature: improvement
title: Count a trip to the shell as friction in the continuous-improvement convention, its design, and the template's copy
status: done
parent: S-0977
owner: alex
created: 2026-12-16T16:05:24Z
updated: 2026-12-16T16:29:05Z
transitions:
  - to: ready
    at: 2026-12-16T16:28:08Z
    by: agent-S-0977
  - to: in-progress
    at: 2026-12-16T16:28:08Z
    by: agent-S-0977
  - to: done
    at: 2026-12-16T16:29:05Z
    by: agent-S-0977
stream: S-0977
tags: [docs, template]
touches: [design/conventions/continuous-improvement.md, template/root/design/conventions/continuous-improvement.md, design/system/continuous-improvement.md, template/CHANGELOG.md]
after: [T-4137]
usage:
  source: log
  seconds: 57
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 57
      output: 1037
      cache_read: 134183
      cache_write: 11440
      cost: 0.1393
---
# T-4141 Count a trip to the shell as friction in the continuous-improvement convention, its design, and the template's copy

## Work

Waits for T-4137: the design document links the ADR it writes.

For criterion 3, say in each that an operator having to use a shell for something flaiover could do, or an agent having to send them to one, is recorded as an issue like any other friction:

- `design/conventions/continuous-improvement.md`: one rule in the baseline, above the marker, in the list's own style. Change nothing below the marker. The convention is a template baseline, so the same rule goes into the template's copy in this task, as `CLAUDE.md` asks: changes to conventions land in `design/` first, then in `template/`, in the same story.
- `template/root/design/conventions/continuous-improvement.md`: the same rule, word for word, above its marker. Bump `updated` in both.
- `design/system/continuous-improvement.md`: say it where the document says what is recorded, and link the ADR. Bump `updated`.
- `template/CHANGELOG.md`: one line under `## Unreleased` naming S-0977 and the new rule, as the lines below it are written.

## Done when

- Both copies of the convention carry the rule, the same above their markers, and differ below their markers only as they did before.
- `design/system/continuous-improvement.md` says it and links the ADR.
- `template/CHANGELOG.md` names the change under `## Unreleased`.
- `flai check --strict` and the markdown lint pass, and `flai test` passes on the four paths.

## Notes
