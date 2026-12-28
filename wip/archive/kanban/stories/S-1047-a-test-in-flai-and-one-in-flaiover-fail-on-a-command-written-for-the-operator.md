---
id: S-1047
type: story
nature: improvement
title: A test in flai and one in flaiover fail on a command written for the operator to type that has no action and no row in the operators guide's shell list
status: done
parent: E-0043
owner: alex
created: 2026-12-23T04:02:51Z
updated: 2026-12-25T23:26:52Z
transitions:
  - to: ready
    at: 2026-12-24T22:33:59Z
    by: alex
  - to: in-progress
    at: 2026-12-25T06:59:31Z
    by: agent-S-1047
  - to: review
    at: 2026-12-25T08:43:16Z
    by: agent-S-1047
  - to: validate
    at: 2026-12-25T23:03:55Z
    by: flai
  - to: done
    at: 2026-12-25T23:26:52Z
    by: alex
tags: [cli, dashboard]
topics: [dashboard, code]
touches: [flai/internal/serve/operator_text_test.go, flaiover/src/lib/no-host-commands.test.ts, design/system/flaiover-dashboard.md, docs/operators/index.md, design/issues/I-0552-a-project-the-dashboard-stopped-serving-is-served-again-only-in-a-shell-with.md, design/issues/summary.md, design/issues/I-0553-a-chart-that-cannot-read-the-conflict-log-or-git-sends-the-operator-to-flai.md, design/issues/I-0554-an-import-whose-formula-instance-was-not-made-is-finished-only-in-a-shell-with.md, design/issues/I-0555-the-operator-text-guards-do-not-run-when-only-a-page-a-refusal-s-source-or-the.md, flai/cmd/host_prune.go, flai/cmd/image.go, flai/cmd/release_publish_suites.go, flai/internal/hostapi/settings.go, flai/internal/hostapi/writes_items.go, flai/internal/serve/assistant.go, flai/internal/serve/orchestrate_hold.go, flai/internal/serve/orchestrate_hold_test.go, flai/internal/serve/role.go, flaiover/src/lib/storyagents.ts]
after: [S-1030, S-1033, S-1034, S-1035, S-1036, S-1037, S-1038]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 6243
  priced_by: harness
  turns:
    - day: 2026-12-25
      ceremony: 5
      hand_edits: 1
      work: 68
  subagents:
    - type: general-purpose
      runs: 2
      calls: 132
      cost: 13.2479
      last: 2026-12-25T07:01:19Z
  models:
    - model: claude-opus-5-5
      input: 432
      output: 238219
      cache_read: 33144119
      cache_write: 2171170
      cost: 23.3751
  strategic:
    - kind: planner
      seconds: 70
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 22
          output: 3834
          cache_read: 570953
          cache_write: 37831
          cost: 0.4936
    - kind: orchestrator
      seconds: 152
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 44
          output: 365
          cache_read: 1400846
          cache_write: 171174
          cost: 0.5913
        - model: claude-opus-5-6
          input: 1
          output: 5
          cache_read: 39386
          cache_write: 11969
          cost: 0.0461
forecast:
  duration: 1h30m
  delivery: 2026-12-25T08:31:00Z
  basis: "Its own forecast of 1h30m; 2nd in the pull order with an in-progress limit of 4, behind S-1014, S-1042 and S-0241."
  by: flai
  at: 2026-12-25T06:48:04Z
finalized:
  by: alex
  at: 2026-12-23T04:25:46Z
---
# S-1047 A test in flai and one in flaiover fail on a command written for the operator to type that has no action and no row in the operators guide's shell list

## Goal

Once E-0043's stories have turned each step into a button, nothing stops a new message from naming a command for the operator to type again. This story adds the guard the epic asks for: a test in each sub-project that finds a command in operator-facing text that has no action beside it and no row in the operators guide's [What you still do in a shell](../../../docs/operators/index.md#what-you-still-do-in-a-shell). A step that stays in a shell needs its row, and a step with a button needs its action. Either way the change says why.

## Acceptance criteria

- [x] A Go test, such as `flai/internal/serve/operator_text_test.go`, parses `flai/cmd`, `flai/internal/serve`, and `flai/internal/hostapi`. It fails on a string meant for the operator that names a `flai`, `git`, or `sudo` command, unless the code that writes it attaches an action, or the command is a step the operators guide's shell list names. Text for a story's agent, help text, and log lines are told apart as S-1030's ADR decides, such as by the function that writes them or a marker.
- [x] A vitest test, `flaiover/src/lib/no-host-commands.test.ts`, does the same for `flaiover/src`, beside the existing source-scanning tests such as `lib/server/no-project-files.test.ts`.
- [x] Both pass on main after E-0043's other stories, and each fails on a fixture that adds a command without an action or a row. Their failure names the file, the line, the command, and the two ways to settle it.
- [x] If S-1030 decided on a `flai check` rule instead of tests, the rule replaces them, with its own tests, and the touches change to match.
- [x] `design/system/flaiover-dashboard.md`'s actions section and the operators guide's shell list say that the guard holds the list and the code together.

## Tasks
- T-4453 A Go test fails on a command in operator-facing text in flai that has no action and no shell-list row
- T-4454 A vitest test fails on a command in flaiover's operator-facing text that has no action and no shell-list row
- T-4455 The dashboard design and the operators guide say the guard holds the shell list and the code together
- T-4550 Each command the guards find in flai's and flaiover's code carries an action or names no command

## Notes

The epic's proposed story 6. ADR-0385's alternatives rejected a `flai check` rule that judges whether a step could be the dashboard's. This guard judges nothing: it only asks that the step have a button or a row.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/serve/operator_text_test.go` (new) | Declared. Criteria 1 and 3. Layout: a package test can read the module's sources from its own folder, and flai tests such as `flai/internal/context/design_test.go` already read the repository's documents. |
| `flaiover/src/lib/no-host-commands.test.ts` (new) | Declared. Criteria 2 and 3. Layout: `lib/server/no-project-files.test.ts` already scans sources this way. |
| `design/system/flaiover-dashboard.md`, `docs/operators/index.md` | Declared. Criterion 5. Design: ADR-0402 puts the actions section in the first and the shell list in the second. |

Not taken from `flai touches suggest`: `docs/users/flaiover.md` (52%), `design/system/flai-cli.md` (48%), and `docs/users/flai.md` (48%). Nothing a user does changes, and the design and the operators guide say what the guard checks. Each fixture lives inside its test file, so no `testdata` file is predicted. No folder touch.

ADR-0402, written by S-1030 (T-4378 done on its branch), chose tests, one in each sub-project, and no `flai check` rule. Criterion 4's alternative is not expected to apply.

`after`: each named story writes text this guard reads, and the guard cannot pass on main before they land.

- S-1030: the guard reads the operators guide's shell list, in the shape S-1030 settles, and ADR-0402's rule for the words beside an action (§ 3), by which it tells operator text from agent text.
- S-1033 and S-1034: the guard reads flai serve's thread texts, which they convert to actions.
- S-1035: the guard reads the host API's refusal texts and `flai accept`'s refusals, which it converts.
- S-1036, S-1037, and S-1038: the guard reads the dashboard's refusal displays and notices, which they convert.

The guard also reads S-1031's `flai/internal/actions` and S-1032's `flaiover/src/lib/actions.ts` and `Actions.svelte`, the one place each sub-project makes actions (ADR-0402 § 1, § 2). They are not named: every story above already waits for S-1031 or S-1032.

The new-method stories S-1039 to S-1046 are not named. Their steps are gap rows in the shell list until they land, which the guard accepts.

Figures:

- Forecast 1h30m, raised from `flai forecast`'s 20m (130 s a unit over size 9) and from this story's earlier 1h15m. Two source scanners, one built on `go/parser` and one in vitest, each need a fixture and tuning until they pass on main without false alarms. ADR-0402 does not name a marker or a writer that tells operator text from agent text, so T-4453 settles that rule itself across about 190 inventoried places.
- Cost of delay: no value yet. `flai cod` refuses: neither S-1047 nor E-0043 has inputs. TH-1580 asks the operator for `time_lost_per_cycle` on E-0043 and awaits them.
- 2026-12-25T23:03:55Z: moved to validate: approved by alex at 2026-12-25T22:46:50Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
