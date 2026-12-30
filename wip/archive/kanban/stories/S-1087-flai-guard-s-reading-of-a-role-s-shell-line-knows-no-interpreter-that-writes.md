---
id: S-1087
type: story
nature: improvement
title: flai guard's reading of a role's shell line knows no interpreter that writes (python3, node, awk, curl -o, tar), takes env -S's glued string as one program, and allows /tmp by prefix without resolving a link
status: done
owner: alex
created: 2026-12-30T05:57:32Z
updated: 2026-12-30T08:09:36Z
transitions:
  - to: ready
    at: 2026-12-30T06:12:55Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-30T06:13:05Z
    by: agent-S-1087
  - to: review
    at: 2026-12-30T07:56:04Z
    by: agent-S-1087
  - to: validate
    at: 2026-12-30T07:59:06Z
    by: flai
  - to: done
    at: 2026-12-30T08:09:36Z
    by: alex
tags: [flai]
topics: [security]
touches: [design/adrs, flai/internal/guard/guard_shell.go, flai/internal/guard/guard_shell_test.go, flai/internal/guard/guard_refusals.go, flai/internal/guard/writes.go, flai/internal/guard/writes_test.go, flai/internal/guard/writers.go, flai/internal/guard/writers_test.go, flai/internal/guard/interpreters.go, flai/internal/guard/interpreters_test.go, flai/internal/guard/guard_scripts_test.go, flai/internal/guard/code.go, flai/internal/guard/code_test.go, flai/internal/guard/roles.go, flai/internal/guard/roles_test.go, flai/internal/guard/call.go, flai/internal/guard/guard_test.go, flai/internal/guard/assist.go, flai/internal/guard/assist_test.go, flai/cmd/guard.go, flai/cmd/guard_test.go, docs/users/flai-reference.md, docs/users/flai.md, docs/operators/settings.md, design/system/strategic-agents.md, design/system/flai-cli.md, design/system/agent-context.md, design/issues/I-0479-flai-guard-s-reading-of-a-role-s-shell-line-knows-no-interpreter-that-writes.md, design/issues/summary.md, flai/internal/guard/authors.go, flai/internal/guard/guard_rules.go, flai/internal/guard/guard_wrappers_test.go, flai/internal/guard/elsewhere.go, flai/internal/guard/import.go, flai/internal/guard/links.go, flai/internal/guard/links_test.go, flai/internal/guard/push.go, flai/internal/guard/guard.go, flai/internal/guard/sed.go, flai/internal/guard/scripts.go, flai/internal/guard/scripts_test.go, flai/internal/guard/awk.go, flai/internal/guard/code_languages.go, flai/internal/guard/effects.go, design/issues/I-0593-flai-guard-reads-the-words-after-a-command-substitution-as-a-command-of-their.md, design/adrs/0414-flai-guard-judges-the-files-that-code-a-program-and-a-link-under-the-temporary.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: log
  seconds: 6188
  priced_by: harness
  turns:
    - day: 2026-12-30
      test_runs: 19
      hand_edits: 1
      work: 89
  subagents:
    - type: verifier
      runs: 2
      calls: 23
      cost: 2.152
      last: 2026-12-30T07:37:32Z
  models:
    - model: claude-opus-5-6
      input: 3942
      output: 256345
      cache_read: 20776648
      cache_write: 905979
      cost: 16.5458
    - model: claude-sonnet-5-6
      input: 54
      output: 56060
      cache_read: 2608347
      cache_write: 532190
      cost: 2.152
  strategic:
    - kind: planner
      seconds: 398
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 50
          output: 44795
          cache_read: 6361275
          cache_write: 328511
          cost: 4.7964
    - kind: orchestrator
      seconds: 599
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 46
          output: 304
          cache_read: 2709435
          cache_write: 265822
          cost: 3.7136
        - model: claude-sonnet-5-6
          input: 10
          output: 18
          cache_read: 648946
          cache_write: 32701
          cost: 0.3569
    - kind: analyzer
      seconds: 160
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 15
          output: 11030
          cache_read: 1285545
          cache_write: 56023
          cost: 1.5949
        - model: claude-haiku-5-5
          input: 60
          output: 20849
          cache_read: 3341375
          cache_write: 77255
          cost: 0.2045
cost_of_delay:
  inputs:
    time_lost_per_cycle: 6m
    by: orchestrator
    at: 2026-12-30T06:07:45Z
  value: 15
  by: planner-S-1087
  at: 2026-12-30T06:10:15Z
forecast:
  duration: 2h15m
  delivery: 2026-12-30T10:41:00Z
  basis: "Its own forecast of 2h15m; 2nd in the pull order with an in-progress limit of 4, behind S-1014, S-1048, S-1086 and S-0241."
  by: flai
  at: 2026-12-30T06:13:00Z
finalized:
  by: alex
  at: 2026-12-30T06:08:08Z
evidence:
  - criterion: The cause I-0479 describes no longer occurs, with a test that reproduces it where one fits
    commit: ac70b8664ab4b03afae9548c1f1652890cd64280
    files: [flai/internal/guard/code.go, flai/internal/guard/code_languages.go, flai/internal/guard/awk.go, flai/internal/guard/sed.go, flai/internal/guard/scripts.go, flai/internal/guard/writers.go, flai/internal/guard/effects.go, flai/internal/guard/guard_shell.go, flai/internal/guard/links.go, flai/internal/guard/roles.go, flai/internal/guard/call.go, flai/internal/guard/assist.go, flai/cmd/guard_test.go]
    test: "TestGuardReadsTheCodeStringAndLinkOfARolesShellLine reproduces the three forms at the hook; code_test.go, writers_test.go, scripts_test.go, guard_wrappers_test.go, and links_test.go cover each; the close-out passed at this commit. What stays unseen is in ADR-0414 § 8 and I-0593"
    by: agent-S-1087
    at: 2026-12-30T07:56:03Z
  - criterion: "I-0479 is closed with `flai issue close I-0479 --reason` saying what fixed it"
    commit: 1f88c3baab5fb9b10099b052b450b5a988c3e6a1
    files: [design/issues/I-0479-flai-guard-s-reading-of-a-role-s-shell-line-knows-no-interpreter-that-writes.md, design/issues/summary.md]
    test: "flai issue close I-0479 --reason, whose reason names ADR-0414 and the tests; flai check passed in the close-out"
    by: agent-S-1087
    at: 2026-12-30T07:56:03Z
---
# S-1087 flai guard's reading of a role's shell line knows no interpreter that writes (python3, node, awk, curl -o, tar), takes env -S's glued string as one program, and allows /tmp by prefix without resolving a link

## Goal

This story remediates [I-0479](../../../design/issues/I-0479-flai-guard-s-reading-of-a-role-s-shell-line-knows-no-interpreter-that-writes.md), "flai guard's reading of a role's shell line knows no interpreter that writes (python3, node, awk, curl -o, tar), takes env -S's glued string as one program, and allows /tmp by prefix without resolving a link", which the analyses in [2026-12-14-all.md](../../../design/analysis/2026-12-14-all.md), [2026-12-21-all.md](../../../design/analysis/2026-12-21-all.md) and [2026-12-30-all.md](../../../design/analysis/2026-12-30-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0479 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0479 is closed with `flai issue close I-0479 --reason` saying what fixed it

## Tasks
- T-4669 Decide in an ADR how flai guard judges an interpreter's code, the programs that write, env -S, and a path under the temporary folder
- T-4670 flai guard reads env -S's string as the command it runs, a script given to fish, tcsh, or csh, and a program behind more wrappers
- T-4671 flai guard resolves a path's links before it takes it as one under the temporary folder, and judges a link made there by what it leads to
- T-4672 flai guard finds the files curl, wget, tar, unzip, make's own files, and other programs that write by a flag
- T-4673 flai guard finds the code an interpreter is given, on the line, in a heredoc or a pipe, or in a script file
- T-4674 flai guard holds an interpreter's code to the write rule of a strategic role and of a read-only sub-agent
- T-4675 Say in guard's help, the guides, and the design how flai guard reads an interpreter's code, show it through the hook, and close I-0479
- T-4683 The reading of sed, awk, Perl, Ruby, Python, and JavaScript code misses no call the review of S-1087 found

## Notes

The analyzer found I-0479: the analyses the goal links give its evidence.

Strategic usage carried over from I-0479: analyzer 2m40s, 1.7994 USD.

### Planning

**The solution proposed.** The issue recommends none, so this is the planner's, for T-4669 to decide. The guard keeps its list of what writes and gains the parts it lacks:

- **An interpreter's code is read.** Under the write rule of a strategic role and of a read-only sub-agent, the guard reads the code given on the line, in a heredoc or a pipe, or in a script file. A write to a literal path is judged as any write. A path it cannot read, or a program the code starts, is refused, and the refusal says to print the result and redirect it.
- **Programs that write by a flag are listed**: `curl`, `wget`, `tar`, and the like.
- **`env -S`'s string is split** into the command it runs, so every rule sees it.
- **Links are resolved** before a path counts as one under the temporary folder, and a link made there is judged by what it leads to.

**What it does not close.** The guard reads text and is no sandbox. Code that hides what it calls, a compiled program, and a `make` target or package script of the project still get past it. T-4669 lists these, and criterion 1 is judged against that list. A task sub-agent's code stays unread, as its shell writes are today.

**What it costs the roles.** Counted in the planner sessions kept under `.flai-cache/agents/plan`, by a search of their text: 7,053 shell calls, of which 463 run an interpreter and 19 of those write a file. The other roles' sessions could not be read from here. The analyses say the analyzer edits its report with `python3`: a literal path under `design/analysis/` still passes, and one in a variable does not.

**Touches.** The story declared none.

- Design: `design/adrs/` for the ADR, kept as a folder since flai gives the ADR's number when it is written. `design/system/strategic-agents.md`, `design/system/flai-cli.md`, `design/system/agent-context.md`, `docs/users/flai.md`, and `docs/operators/settings.md` each say today what the guard does not see.
- Layout, read in the code: `writes.go`, `interpreters.go`, `guard_shell.go`, `guard_refusals.go`, `roles.go`, `call.go`, and `assist.go` in `flai/internal/guard/`, with their tests.
- Co-change with those (`flai touches suggest`): `flai/cmd/guard.go`, `flai/cmd/guard_test.go`, and `docs/users/flai-reference.md`.
- New files: `writers.go` and `code.go`, each with its test.
- Declared by the second criterion: I-0479's file and `design/issues/summary.md`.
- Left out: `flai/internal/guard/guard.go`, `guard_rules.go`, `guard_tables.go`, and `authors.go`, which co-change lists. They hold the rules on flai and git, which read `parse`'s words and need no change of their own. The role files and the template stay as they are: the refusal tells an agent what to write.

**Layers.** One task each. T-4670 to T-4674 change one Go package, where tasks worked at once break each other's builds (D-0690).

**After.** None. S-1086 changes `call.go`, `flai/cmd/guard.go`, and some of the same documents, and writes nothing this story reads.

**Forecast.** 2h15m. `flai forecast` says 1h25m, from only 3 stories of this size on this model. Raised because S-0919, on the same reading of the same package, took 1h44m of agent work in six tasks. This has seven, with a table of cases per language and program. The delivery is flai's, 50 minutes later.

**Cost of delay.** 15 USD a week: `flai cod`'s figure, unadjusted, from the 6m a cycle asked on TH-1749, which the orchestrator set. No occurrence is recorded, so it prices upkeep and not the exposure.
- 2026-12-30T07:59:06Z: moved to validate: approved by alex at 2026-12-30T07:57:53Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
