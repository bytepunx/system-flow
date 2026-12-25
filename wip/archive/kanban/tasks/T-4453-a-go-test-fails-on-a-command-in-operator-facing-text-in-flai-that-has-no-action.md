---
id: T-4453
type: task
nature: improvement
title: A Go test fails on a command in operator-facing text in flai that has no action and no shell-list row
status: done
parent: S-1047
owner: alex
created: 2026-12-23T04:03:03Z
updated: 2026-12-25T08:26:52Z
transitions:
  - to: ready
    at: 2026-12-25T07:00:13Z
    by: agent-S-1047
  - to: in-progress
    at: 2026-12-25T07:00:17Z
    by: agent-S-1047
  - to: done
    at: 2026-12-25T08:26:52Z
    by: agent-S-1047
stream: S-1047
tags: [cli]
touches: [flai/internal/serve/operator_text_test.go]
after: [T-4550, T-4455]
usage:
  source: log
  seconds: 5195
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 196
      output: 108127
      cache_read: 15043998
      cache_write: 985486
      cost: 10.6099
  strategic:
    - kind: orchestrator
      seconds: 10
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 1
          output: 11
          cache_read: 26768
          cache_write: 1376
          cost: 0.0106
---
# T-4453 A Go test fails on a command in operator-facing text in flai that has no action and no shell-list row

## Work

Criteria 1, 3, and 4, flai's side. It waits for nothing in this story; the story waits for the conversions it checks.

- With `go/parser`, walk `flai/cmd`, `flai/internal/serve`, and `flai/internal/hostapi`. Find string literals that name a `flai`, `git`, or `sudo` command in text meant for the operator: a literal that reaches a thread entry flai authors, a send-back, or a `channel.Error` or JSON refusal (ADR-0402 § 2).
- Pass a literal when the function that writes it also calls `flai/internal/actions` (ADR-0402 § 1), or when its command is a step the operators guide's shell list names (`docs/operators/index.md`, the table under `## What you still do in a shell`, read by the test).
- Leave out text for a story's agent, such as prompts, cobra help fields, and `slog` calls (ADR-0402 § 3). Name each left-out writer in an allow-list in the test, with its reason, as `flaiover/src/lib/server/no-project-files.test.ts` does.
- Report each failure with its file, line, command, and the two ways to settle it. Add a fixture that fails.

## Done when

- The test passes on the branch and fails on its fixture.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043. Work revised by planner-S-1047 as TH-1593 approved: the operator-text rule from ADR-0402 § 1 to § 3, and the `flai check` alternative dropped, since ADR-0402 chose tests.
