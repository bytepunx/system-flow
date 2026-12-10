---
id: T-3836
type: task
nature: improvement
title: Fill a formula input into a step's run as one shell word, and refuse what cannot be one
status: done
parent: S-0904
owner: alex
created: 2026-12-09T05:05:32Z
updated: 2026-12-10T01:15:24Z
transitions:
  - to: ready
    at: 2026-12-10T01:02:19Z
    by: agent-S-0904
  - to: in-progress
    at: 2026-12-10T01:02:19Z
    by: agent-S-0904
  - to: done
    at: 2026-12-10T01:15:24Z
    by: agent-S-0904
stream: S-0904
tags: [flai, security]
touches: [flai/internal/formulas/formulas.go, flai/internal/formulas/formulas_test.go]
usage:
  source: log
  seconds: 785
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 47
      output: 13799
      cache_read: 2590488
      cache_write: 149017
      cost: 1.7092
---
# T-3836 Fill a formula input into a step's run as one shell word, and refuse what cannot be one

## Work

I-0393's cause is in `flai/internal/formulas/formulas.go`. `Fill` puts each `{{name}}` value in as given. `Formula.Filled` applies it to `Run.Flai` and `Run.Script`, the command line a step's task tells the story's agent to run in its shell. Input names are checked; values are not. A value with `;`, `$(...)`, a backtick, or a quote would run as the operator.

The proposed fix, for the story's agent to confirm or replace in `## Decisions`:

- Add a run-line fill that puts each value in as one POSIX shell word. A value made only of characters that are safe bare (letters, digits, and `_ . / : = @ % + , -`) goes in as it is, so `--input version=1.4.0` still reads `1.4.0`. Any other value, the empty one included, goes in single quotes, with each `'` written as `'\''`, as `shellQuote` in `flai/cmd/kluster.go` does. Export the quoting, so that T-3837 can use it in `flai/internal/mcpserver/role.go`.
- `Filled` uses it for `Run.Flai` and `Run.Script`. Titles, the description, and a role step's `Prompt` keep the plain `Fill`: no shell runs them.
- `Resolve` refuses a value with a control character (a newline, a carriage return, a NUL) for an input that a step's run line uses, naming the input. The task's `## Work` shows the run as one code span, which a newline would break.
- `Validate`, which `flai check` and `flai formula run` call, reports a run line that wraps a use in quotes (`"{{name}}"` or `'{{name}}'`). flai quotes the value now, so the author writes the use bare.

This task waits for no other: it is the first layer.

## Done when

- `formulas_test.go` fills a run line with values holding `;`, `$(...)`, a backtick, `"`, `'`, a space, and the empty string. A POSIX shell given the filled line receives each value as one argument, unchanged, and runs nothing from it. The test failed before the fix.
- A safe value is filled bare, and titles and prompts are filled as before.
- `Resolve` refuses a control character in a value a run line uses, and `Validate` reports a quoted use, each with a test.
- `scripts/flai-test.sh` passes for `flai/internal/formulas`.

## Notes

Drafted by the planner. No formula in this repository or the template uses an input in a run line today (`import` and `analysis-cadence` use theirs in titles and a prompt). So the quoted-use check breaks none of them.
