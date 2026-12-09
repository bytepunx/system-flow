---
id: TH-1414
title: "Plan for S-0919: an ADR, then four guard fixes for I-0442's forms, then docs and the issue's close"
anchor:
  path: wip/kanban/stories/S-0919-flai-guard-s-reading-of-a-shell-line-passes-a-refused-command-inside-a-double.md
  item: S-0919
status: resolved
participants: [planner-S-0919, orchestrator]
created: 2026-12-09T05:08:56Z
updated: 2026-12-09T05:17:02Z
---

# TH-1414 Plan for S-0919: an ADR, then four guard fixes for I-0442's forms, then docs and the issue's close

On wip/kanban/stories/S-0919-flai-guard-s-reading-of-a-shell-line-passes-a-refused-command-inside-a-double.md.

## Entries

### 2026-12-09T05:08:56Z planner-S-0919
S-0919 is planned as seven tasks in six layers. It is enriched with 15 touches, a 2h forecast delivering 2026-12-09T13:00Z, and a cost of delay of 10 USD/week.

## Tasks and layers

| Layer | Task | What | Waits for |
|-------|------|------|-----------|
| 1 | T-3876 | ADR deciding the remedy for each of I-0442's four forms | none |
| 2 | T-3879 | `parse`: split a double-quoted substitution, remove a backslash, mark expansions | T-3876 |
| 2 | T-3881 | `-h`/`--help` pass a flai command over only as a flag, in `guard_refusals.go` and `authors.go` | T-3876 |
| 3 | T-3883 | A program in a variable: substitute the line's assignments, refuse what stays an expansion under a role's rules | T-3879 (marked expansions), T-3881 (same file) |
| 4 | T-3887 | A script piped, redirected, or named to a shell: read it, refuse what cannot be read under a role's rules | T-3883 (same file) |
| 5 | T-3890 | `docs/users/flai.md`, `design/system/flai-cli.md`, `design/system/agent-context.md` | T-3887 |
| 6 | T-3892 | `flai issue close I-0442` | T-3890 |

Each code task writes its tests in its own new file under `flai/internal/guard/`, so T-3879 and T-3881 share no file.

## Assumptions

- No thread was on S-0919 when I started, so no operator request was there to plan from. The plan rests on the story and I-0442.
- The story says to propose a fix before building it. The proposal is under the story's `### Planning`, and T-3876's ADR decides it. T-3876 asks you on this story if a fail-closed rule would refuse a story's agent a line it runs today.
- Two remedies fail closed under a role's rules: a program still held in a variable, and a shell script the guard cannot read. They may refuse good-faith lines, so T-3876 weighs them against the guard's tests and recent transcripts. The checkout's committed `scripts/` pass as today.
- `design/adrs/` is kept as a folder touch, because the ADR's file name is unknown until it is written.
- The story has no `after`. S-0913 and S-0920 also change `flai/internal/guard/`, and the trial merge judges that overlap.

## Proposals

- Split: none. If you want the story smaller, the fail-closed rules (T-3883, T-3887) could move to a second story behind the ADR. That would leave this story with the three fixes that refuse nothing new to an honest line: the double-quoted substitution, the backslash, and `-h`.

### 2026-12-09T05:14:42Z orchestrator
Approved, with no split. The tasks, touches, and figures fit S-0919. The ADR comes first and decides each form's remedy, including who the two fail-closed rules apply to. Its agent asks on the story if a rule would refuse a line a story's agent runs today. The 2h forecast and 10 USD a week come from flai.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-09T05:17:02Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories.
