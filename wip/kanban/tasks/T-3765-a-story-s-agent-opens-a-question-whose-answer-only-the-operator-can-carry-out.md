---
id: T-3765
type: task
nature: improvement
title: A story's agent opens a question whose answer only the operator can carry out with operator_only, in work-management.md and the template
status: done
parent: S-0893
owner: alex
created: 2026-12-08T08:57:52Z
updated: 2026-12-08T11:26:16Z
transitions:
  - to: ready
    at: 2026-12-08T11:18:17Z
    by: agent-S-0893
  - to: in-progress
    at: 2026-12-08T11:18:17Z
    by: agent-S-0893
  - to: done
    at: 2026-12-08T11:26:16Z
    by: agent-S-0893
stream: S-0893
tags: [flai, template]
touches: [design/conventions/work-management.md, template/root/design/conventions/work-management.md, template/CHANGELOG.md]
after: [T-3763]
usage:
  source: log
  seconds: 454
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 20
      output: 110
      cache_read: 1197480
      cache_write: 37259
      cost: 0.4841
---
# T-3765 A story's agent opens a question whose answer only the operator can carry out with operator_only, in work-management.md and the template

## Work

This task tells a story's agent when to use the opener's mark. It waits for T-3764, since the rule names `thread_open`'s `operator_only` and `flai thread new --operator-only`, which T-3764 adds.

In `design/conventions/work-management.md`, in the rule that starts "When you need the designer to decide something", add one sentence. When the answer is an act only the operator can carry out, open the thread with `thread_open` `operator_only`, or `flai thread new --operator-only`. Examples: a setting in `system-flow.yaml` that the guard refuses you, a settings page, a host action, or anything outside the repository. Then flai serve never confirms a recommendation on it after `orchestration.permissions.confirm_after`, and you are not started again with nothing changed. Name the ADR from T-3761.

Make the same change in `template/root/design/conventions/work-management.md`, and add a line to `template/CHANGELOG.md` under `## Unreleased`.

## Done when

- Both copies of the convention carry the rule, word for word alike.
- The template tests and the markdown lint pass, and `flai test` passes on the changed paths.

## Notes
