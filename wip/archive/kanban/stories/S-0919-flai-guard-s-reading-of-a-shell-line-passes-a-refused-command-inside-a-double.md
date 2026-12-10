---
id: S-0919
type: story
nature: improvement
title: flai guard's reading of a shell line passes a refused command inside a double-quoted substitution, behind a backslash or a variable, piped into a shell, or beside a -h given as a flag's value
status: done
owner: alex
created: 2026-12-09T00:06:30Z
updated: 2026-12-10T01:00:54Z
transitions:
  - to: ready
    at: 2026-12-09T05:12:13Z
    by: alex
  - to: backlog
    at: 2026-12-09T05:12:19Z
    by: alex
  - to: ready
    at: 2026-12-09T17:16:17Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-09T23:15:22Z
    by: agent-S-0919
  - to: review
    at: 2026-12-10T00:59:35Z
    by: agent-S-0919
  - to: done
    at: 2026-12-10T01:00:54Z
    by: orchestrator
tags: [guard, security]
touches: [design/adrs, design/adrs/README.md, flai/internal/guard/guard_shell.go, flai/internal/guard/guard_refusals.go, flai/internal/guard/authors.go, flai/internal/guard/guard_shell_test.go, flai/internal/guard/guard_help_test.go, flai/internal/guard/guard_expansion_test.go, flai/internal/guard/guard_scripts_test.go, design/system/flai-cli.md, design/system/agent-context.md, docs/users/flai.md, design/issues/I-0442-flai-guard-s-reading-of-a-shell-line-passes-a-refused-command-inside-a-double.md, design/issues/summary.md, flai/internal/guard/guard.go, flai/internal/guard/guard_rules.go, flai/internal/guard/roles.go, flai/internal/guard/writes_test.go, docs/users/flai-reference.md, flai/cmd/guard.go, design/adrs/0361-flai-guard-reads-a-command-substitution-inside-double-quotes-removes-a.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 6276
  priced_by: harness
  turns:
    - day: 2026-12-09
      ceremony: 1
      work: 26
    - day: 2026-12-10
      ceremony: 4
      work: 26
  models:
    - model: claude-opus-5-5
      input: 432
      output: 227538
      cache_read: 28648298
      cache_write: 1344301
      cost: 17.9976
  strategic:
    - kind: planner
      seconds: 42
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 2
          output: 2
          cache_read: 257678
          cache_write: 1878
          cost: 0.0177
        - model: claude-opus-5-5
          input: 109
          output: 15534
          cache_read: 8255793
          cache_write: 130117
          cost: 2.9529
    - kind: orchestrator
      seconds: 110
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 32
          output: 317
          cache_read: 1139890
          cache_write: 198571
          cost: 0.4551
        - model: claude-sonnet-5-5
          input: 6
          output: 46
          cache_read: 44958
          cache_write: 38168
          cost: 0.0702
    - kind: analyzer
      seconds: 106
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 8
          output: 7072
          cache_read: 799263
          cache_write: 38597
          cost: 1.0604
        - model: claude-haiku-5-5
          input: 34
          output: 14894
          cache_read: 2105039
          cache_write: 49846
          cost: 0.1326
cost_of_delay:
  inputs:
    time_lost_per_cycle: 4m
    by: orchestrator
    at: 2026-12-09T05:05:15Z
  value: 10
  by: planner-S-0919
  at: 2026-12-09T05:07:12Z
forecast:
  duration: 2h
  delivery: 2026-12-10T02:05:00Z
  basis: "Its own forecast of 2h; 1st in the pull order with an in-progress limit of 2, behind S-0917."
  by: flai
  at: 2026-12-09T23:15:07Z
finalized:
  by: alex
  at: 2026-12-09T05:12:04Z
---
# S-0919 flai guard's reading of a shell line passes a refused command inside a double-quoted substitution, behind a backslash or a variable, piped into a shell, or beside a -h given as a flag's value

## Goal

This story remediates [I-0442](../../../design/issues/I-0442-flai-guard-s-reading-of-a-shell-line-passes-a-refused-command-inside-a-double.md), "flai guard's reading of a shell line passes a refused command inside a double-quoted substitution, behind a backslash or a variable, piped into a shell, or beside a -h given as a flag's value", which the analysis in [2026-12-02-all.md](../../../design/analysis/2026-12-02-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0442 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0442 is closed with `flai issue close I-0442 --reason` saying what fixed it

## Tasks
- T-3876 Decide in an ADR how flai guard reads each shell form I-0442 names
- T-3879 Split a double-quoted substitution into commands and remove a backslash in flai guard's parse
- T-3881 Pass a flai command over for help only where -h or --help stands as a flag, not as a flag's value
- T-3883 Read a program held in a variable the line assigns, and refuse one flai guard cannot read under a role's rules
- T-3887 Read a script piped, redirected, or named to a shell, and refuse one flai guard cannot read under a role's rules
- T-3890 Describe how flai guard now reads a double-quoted substitution, a backslash, a variable, a piped script, and -h
- T-3892 Close I-0442 with what fixed it

## Notes

The analyzer found I-0442: the analysis the goal links gives its evidence.

Strategic usage carried over from I-0442: analyzer 1m46s, 1.1930 USD.

### Planning

Proposed fix, for the ADR task to decide, one remedy per form I-0442 names:

| Form | Proposed remedy | Where |
|------|-----------------|-------|
| `"$(git commit -m x)"`, a substitution inside double quotes | Inside double quotes, `$(` and a backtick open a command substitution whose text is split into commands as outside quotes; single quotes stay literal | `parse` in `guard_shell.go` |
| `\git commit`, a program behind a backslash | Outside single quotes a backslash is removed and the next character kept, as the shell's quote removal does | `parse` in `guard_shell.go` |
| `e=git; $e commit`, a program in a variable | Substitute the literal values the line itself assigns; under a role's rules, refuse a command whose program word is still an expansion, naming it and asking for the program written out | `parse` marks expansions, `refuse` in `guard_refusals.go` reads them |
| `echo 'git commit' \| sh`, `sh < f`, `sh /tmp/x.sh`, `/tmp/x.sh` | Read the script the shell is given wherever the guard can see it, as it reads a heredoc today: the words a pipe's `echo` or `printf` writes, a file named or redirected in that exists at the hook's time; under a role's rules, refuse a shell whose script it cannot read. The checkout's own committed scripts under `scripts/` pass as today | the shell case of `refuse`, and `parse` for what a pipe feeds |
| `flai block T-1 --reason -h` | `-h` and `--help` pass a flai command over only where they stand as a flag, not as the value of a flag that takes one, read as `FlaiCommand` reads flags | `refuse` in `guard_refusals.go` and its twin in `authors.go` (ADR-0143's own-name rule) |

The docs say today that a command hidden on purpose, in a variable or with a backslash in its name, gets past the guard (`docs/users/flai.md` § Sub-agents). The ADR changes that design, so it comes first. The fail-closed rules for a variable program and an unreadable script are the remedies most likely to refuse a line an agent writes in good faith, so the ADR weighs them against the commands the guard tests and the transcripts show agents running.

Touches, by source:

- Declared: none.
- Design, from I-0442's Impact and the analysis's table, read against the code: `flai/internal/guard/guard_shell.go` (`parse`), `flai/internal/guard/guard_refusals.go` (`refuse`, line 327's help pass-over), `flai/internal/guard/authors.go` (the same pass-over at line 209 for ADR-0143's own-name rule), and `flai/internal/guard/guard_test.go` (`TestCommands` pins how `parse` splits a line, which the double-quote and backslash changes alter).
- Layout: four new test files, `guard_shell_test.go`, `guard_help_test.go`, `guard_expansion_test.go`, and `guard_scripts_test.go`, one per code task, so that tasks of one layer share no test file.
- Docs: `docs/users/flai.md` § Sub-agents states the limits this story removes; `design/system/flai-cli.md`'s `flai guard` row and `design/system/agent-context.md`'s guard paragraph describe how a line is split.
- Issue: `design/issues/I-0442-…md` and `design/issues/summary.md`, which `flai issue close` writes.
- Co-change (`flai touches suggest S-0919` from `guard_shell.go` and `guard_refusals.go`, 6 of 4648 commits): `guard_rules.go` (83%), `guard.go`, `call.go`, `guard_tables.go`, `orchestrate_test.go`, `roles/conditions.go`. Left out: they hold the per-role rules and tables, which no form changes; each was in those six commits because a new rule was added there.
- Folder touch kept: `design/adrs/`, because the first task adds an ADR whose number and file name flai allocates only when it is written; `design/adrs/README.md` is the generated index it updates.

Tasks, in six layers: T-3876 (the ADR); T-3879 (`parse`) and T-3881 (the help pass-over) together, sharing no file; T-3883 (a variable program), after both, since it reads T-3879's marked expansions and changes `refuse` as T-3881 does; T-3887 (a piped or named script), after T-3883, since both change `refuse`; T-3890 (design and docs), after the code; T-3892 (the issue's close).

Forecast: `flai forecast` gave 2m before the touches were set (size 2) and 32m after (112 s a unit over 211 large improvement stories, size 17). Raised to 2h: an ADR that weighs two fail-closed rules against the lines agents run, then a shell-parser change and three guard rules over four mostly serial layers, then three design and docs files and the issue's close. S-0897, a five-task security story of the same shape, took about 1h20m from start to review. Delivery follows: 13:00Z on 2026-12-09, flai's 11:32Z plus the added time.

Cost of delay: `flai cod` gives 10 USD a week from time_lost_per_cycle 4m at 150 USD an hour, the input the orchestrator set on TH-1400. Written as the value; it stands: no bypass has been observed, so the input prices the analyzer's reading, as S-0913's does for the other open guard remediation.

No `after`: the story reads no output of another open story. S-0913 (a path under `flai/internal/kluster/` read as the kluster program) and S-0920 (a strategic role's shell writes) change the guard too; the trial merge judges any overlap.

The operator wrote nothing on S-0919 since it was made: no thread was on it when this plan was written but TH-1400, its cost of delay, so the plan rests on the story and I-0442 alone.

### Accepted by the orchestrator

- Verified: a780260fc62234f00a05f8e116ee32f4c9f67503
- At: 2026-12-10T01:00:54Z

Verdict: pass — each of the five forms I-0442 names is handled in flai guard's parse and refuse rules with reproducing tests, and I-0442 is closed naming S-0919 and ADR-0361; close-out passed at a780260.
- 1: flai/internal/guard/guard_shell.go, flai/internal/guard/guard_refusals.go, flai/internal/guard/authors.go, flai/internal/guard/guard_rules.go, flai/internal/guard/guard_shell_test.go, flai/internal/guard/guard_help_test.go, flai/internal/guard/guard_expansion_test.go, flai/internal/guard/guard_scripts_test.go
- 2: design/issues/I-0442-flai-guard-s-reading-of-a-shell-line-passes-a-refused-command-inside-a-double.md, design/issues/summary.md
