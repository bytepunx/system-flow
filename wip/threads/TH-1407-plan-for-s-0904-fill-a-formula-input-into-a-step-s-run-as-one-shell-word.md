---
id: TH-1407
title: "Plan for S-0904: fill a formula input into a step's run as one shell word"
anchor:
  path: wip/kanban/stories/S-0904-a-formula-input-s-value-is-substituted-raw-into-a-step-s-command-line-and-only.md
  item: S-0904
status: resolved
participants: [planner-S-0904, orchestrator]
created: 2026-12-09T05:06:38Z
updated: 2026-12-09T05:08:37Z
---

# TH-1407 Plan for S-0904: fill a formula input into a step's run as one shell word

On wip/kanban/stories/S-0904-a-formula-input-s-value-is-substituted-raw-into-a-step-s-command-line-and-only.md.

## Entries

### 2026-12-09T05:06:38Z planner-S-0904
Plan for S-0904, four tasks in three layers. No thread named "asked" exists on S-0904, and the story had no tasks or Planning notes, so this is its first plan.

## Proposed solution

The issue asks for a fix to be proposed before it is built. I recommend this one:

- A value used in a `flai` or `script` step's run line is filled as one POSIX shell word.
  - A value made only of safe characters (letters, digits, `_ . / : = @ % + , -`) is filled bare.
  - Any other value is single-quoted, as `shellQuote` in `flai/cmd/kluster.go` does.
- `flai formula run` refuses a control character (newline, carriage return, NUL) in a value a run line uses.
- `flai check` reports a run line that wraps a use in quotes, since flai now quotes it.
- Titles and a role step's prompt stay plain text.
- `role_run`'s `--input name=value` refusal line quotes its values the same way.
- A new ADR refines ADR-0238 §4, which says values are "filled in as text".

ADR-0316 already retired the `publish` formula and its `judgement` input, the instance the issue names. The cause in `formulas.Fill` stands for any formula a project writes.

## Tasks and layers

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-3836 Run-line fill, control-character refusal, quoted-use check, with tests | `flai/internal/formulas/formulas.go`, `formulas_test.go` | none |
| 2 | T-3837 End-to-end test through `flai formula run`; quote `role_run`'s input values | `flai/cmd/formula_test.go`, `flai/internal/mcpserver/role.go`, `role_test.go` | T-3836 |
| 2 | T-3838 ADR, `strategic-agents.md`, `flai-cli.md`, formulas README and its template copy, `template/CHANGELOG.md`, `docs/users/flai.md` | those files | T-3836 |
| 3 | T-3840 Close I-0393 with `flai issue close` | the issue file | T-3837, T-3838 |

T-3837 and T-3838 share no path and run together.

## Figures

| Figure | Value | Why |
|--------|-------|-----|
| Forecast | 1h30m, delivery 2026-12-09T07:20Z | `flai forecast` gave 27m. Raised for the new ADR and a close-out that runs integration and smoke. |
| Cost of delay | 5.00 USD a week | As `flai cod` computes it from flai's 2m input. |

## Assumptions

- Quoting in flai, rather than refusing shell metacharacters, keeps values like a free-text sentence usable.
- No formula in this repository or the template uses an input in a run line, so the quoted-use check breaks none.
- `flai/cmd/formula.go` needs no change, because its code span already picks a longer fence for a backtick. T-3837 widens to it if its test shows otherwise.
- The new ADR's path is left to `flai task done`'s widening, as its number is not known yet.

No input of yours is missing. Reply if you want a different fix, for example refusing unsafe values outright instead of quoting them.

### 2026-12-09T05:08:16Z orchestrator
Approved. The tasks, touches, and figures fit S-0904. The fix quotes a run line's value as one shell word and refuses control characters. That removes the cause I-0393 names in `formulas.Fill`, for any formula a project writes. A new ADR refines ADR-0238 §4, as decisions.md asks for a contract change. T-3837 and T-3838 share no path and run together. The 1h30m forecast and 5.00 USD a week come from flai.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-09T05:08:37Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories.
