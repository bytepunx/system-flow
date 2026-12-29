---
id: T-4609
type: task
nature: improvement
title: Every place that tells an agent to ask for a waiver tells it to name the criteria with ask_waiver
status: done
parent: S-1075
owner: alex
created: 2026-12-28T23:58:09Z
updated: 2026-12-29T13:29:20Z
transitions:
  - to: ready
    at: 2026-12-29T13:29:18Z
    by: agent-S-1075
  - to: in-progress
    at: 2026-12-29T13:29:18Z
    by: agent-S-1075
  - to: done
    at: 2026-12-29T13:29:20Z
    by: agent-S-1075
stream: S-1075
tags: [cli, conventions, template]
touches: [flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/workitem/rules.go, flai/internal/workitem/rules_test.go, flai/internal/guard/guard_rules.go, flai/internal/guard/guard_test.go, flai/cmd/criteria.go, flai/cmd/criteria_test.go, flai/internal/context/context.go, design/conventions/work-management.md, template/root/design/conventions/work-management.md, template/CHANGELOG.md]
after: [T-4606, T-4607]
usage:
  source: log
  seconds: 2
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 113
      output: 1225
      cache_read: 317173
      cache_write: 13925
      cost: 0.1998
---
# T-4609 Every place that tells an agent to ask for a waiver tells it to name the criteria with ask_waiver

## Work

A thread opened as today, with the criteria in its text alone, is still resolved in silence. So each place that tells an agent how to ask now says `thread_open` with `ask_waiver`, or `flai thread new --ask-waiver`, in place of `operator_only`:

- `rules` in `flai/internal/harness/harness.go`, the story agent's prompt.
- The refusal of `criteria-ticked` in `flai/internal/workitem/rules.go`.
- `askForWaiver` in `flai/internal/guard/guard_rules.go`.
- `operatorWaives` in `flai/cmd/criteria.go`.
- `klusterReview` in `flai/internal/context/context.go`.
- The bullet on ticking criteria in `design/conventions/work-management.md`, above the marker, and its copy under `template/root/`, with a line in `template/CHANGELOG.md`.

The prompt and the convention also say what the agent does when the thread is resolved with a criterion not waived: it reads the reason in the resolving entry, works the criterion as the reason says, and does not ask the same thing again.

S-1064, S-1070, and S-1074 change some of the same sentences. Sync first if one has landed, and keep its words. If S-0998 has landed, the prompt's text lives in the story role's baseline file: change it there and set this task's touches.

It waits for T-4606 and T-4607, which add the flag and the parameter these texts name.

## Done when

- `harness_test.go` finds `ask_waiver` and the new sentence in the first prompt and in a resumed run's.
- `rules_test.go` pins the refusal's new words, and the guard's and the command's tests pass.
- No text that tells an agent to ask for a waiver names `operator_only` alone.
- The convention and its template copy hold the same bullet.
- `flai test` passes on the changed paths.

## Notes

Drafted by planner-S-1075.
