---
id: S-1047
type: story
nature: improvement
title: A test in flai and one in flaiover fail on a command written for the operator to type that has no action and no row in the operators guide's shell list
status: backlog
parent: E-0043
owner: alex
created: 2026-12-23T04:02:51Z
updated: 2026-12-23T04:25:46Z
transitions: []
tags: [cli, dashboard]
topics: [dashboard, code]
touches: [flai/internal/serve/operator_text_test.go, flaiover/src/lib/no-host-commands.test.ts, design/system/flaiover-dashboard.md, docs/operators/index.md]
after: [S-1030, S-1033, S-1034, S-1035, S-1036, S-1037, S-1038]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 2
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 4
          cache_read: 38666
          cache_write: 5591
          cost: 0.0166
forecast:
  duration: 1h15m
  delivery: 2026-12-25T22:21:00Z
  basis: "Raised from flai forecast's 20m: two source scanners, one with go/parser and one in vitest, each with a fixture and tuned to pass on main after E-0043's conversions."
  by: system-flow
  at: 2026-12-23T04:12:38Z
finalized:
  by: alex
  at: 2026-12-23T04:25:46Z
---
# S-1047 A test in flai and one in flaiover fail on a command written for the operator to type that has no action and no row in the operators guide's shell list

## Goal

Once E-0043's stories have turned each step into a button, nothing stops a new message from naming a command for the operator to type again. This story adds the guard the epic asks for: a test in each sub-project that finds a command in operator-facing text that has no action beside it and no row in the operators guide's [What you still do in a shell](../../../docs/operators/index.md#what-you-still-do-in-a-shell). A step that stays in a shell needs its row, and a step with a button needs its action. Either way the change says why.

## Acceptance criteria

- [ ] A Go test, such as `flai/internal/serve/operator_text_test.go`, parses `flai/cmd`, `flai/internal/serve`, and `flai/internal/hostapi`. It fails on a string meant for the operator that names a `flai`, `git`, or `sudo` command, unless the code that writes it attaches an action, or the command is a step the operators guide's shell list names. Text for a story's agent, help text, and log lines are told apart as S-1030's ADR decides, such as by the function that writes them or a marker.
- [ ] A vitest test, `flaiover/src/lib/no-host-commands.test.ts`, does the same for `flaiover/src`, beside the existing source-scanning tests such as `lib/server/no-project-files.test.ts`.
- [ ] Both pass on main after E-0043's other stories, and each fails on a fixture that adds a command without an action or a row. Their failure names the file, the line, the command, and the two ways to settle it.
- [ ] If S-1030 decided on a `flai check` rule instead of tests, the rule replaces them, with its own tests, and the touches change to match.
- [ ] `design/system/flaiover-dashboard.md`'s actions section and the operators guide's shell list say that the guard holds the list and the code together.

## Tasks
- T-4453 A Go test fails on a command in operator-facing text in flai that has no action and no shell-list row
- T-4454 A vitest test fails on a command in flaiover's operator-facing text that has no action and no shell-list row
- T-4455 The dashboard design and the operators guide say the guard holds the shell list and the code together

## Notes

The epic's proposed story 6. ADR-0385's alternatives rejected a `flai check` rule that judges whether a step could be the dashboard's. This guard judges nothing: it only asks that the step have a button or a row.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/serve/operator_text_test.go` (new) | Criteria 1 and 3. Layout: a package test can read the module's sources from its own folder. |
| `flaiover/src/lib/no-host-commands.test.ts` (new) | Criteria 2 and 3. Layout: `lib/server/no-project-files.test.ts` already scans sources this way. |
| `design/system/flaiover-dashboard.md`, `docs/operators/index.md` | Criterion 5. |

Not taken: `docs/users/flaiover.md` (52%), `design/system/flai-cli.md` (48%), and `docs/users/flai.md` (48%). Nothing a user does changes, and the design and the operators guide say what the guard checks. No folder touch.

`after`: each named story writes text this guard reads, and the guard cannot pass on main before they land.

- S-1030: the guard reads the operators guide's shell list, in the shape S-1030 settles, and its ADR's rule for telling operator text from agent text.
- S-1033 and S-1034: the guard reads flai serve's thread texts, which they convert to actions.
- S-1035: the guard reads the host API's refusal texts and `flai accept`'s refusals, which it converts.
- S-1036, S-1037, and S-1038: the guard reads the dashboard's refusal displays and notices, which they convert.

The new-method stories S-1039 to S-1046 are not named. Their steps are gap rows in the shell list until they land, which the guard accepts.

Figures:

- Forecast 1h15m, raised from `flai forecast`'s 20m. Two source scanners, one built on `go/parser` and one in vitest, each need a fixture and tuning until they pass on main without false alarms.
- Cost of delay: waiting for the epic's input on TH-1580.
