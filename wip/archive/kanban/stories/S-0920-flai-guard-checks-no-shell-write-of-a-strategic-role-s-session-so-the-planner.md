---
id: S-0920
type: story
nature: improvement
title: flai guard checks no shell write of a strategic role's session, so the planner, the orchestrator, the analyzer, and the curator are held to their files by the file tools alone
status: done
owner: alex
created: 2026-12-09T00:06:31Z
updated: 2026-12-09T15:47:35Z
transitions:
  - to: ready
    at: 2026-12-09T05:12:10Z
    by: alex
  - to: in-progress
    at: 2026-12-09T10:06:10Z
    by: agent-S-0920
  - to: review
    at: 2026-12-09T15:46:24Z
    by: agent-S-0920
  - to: done
    at: 2026-12-09T15:47:35Z
    by: orchestrator
tags: []
topics: [cli, planning, orchestration, analysis]
touches: [flai/internal/guard/writes.go, flai/internal/guard/roles.go, flai/internal/guard/writes_test.go, flai/internal/guard/roles_test.go, flai/cmd/guard_test.go, flai/cmd/guard.go, docs/users/flai-reference.md, docs/users/flai.md, design/system/strategic-agents.md, design/system/flai-cli.md, design/adrs, design/adrs/README.md, design/issues/I-0443-flai-guard-checks-no-shell-write-of-a-strategic-role-s-session-so-the-planner.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 3069
  priced_by: harness
  turns:
    - day: 2026-12-09
      work: 51
  models:
    - model: claude-opus-5-5
      input: 122
      output: 24516
      cache_read: 11360632
      cache_write: 400006
      cost: 5.6836
  strategic:
    - kind: planner
      seconds: 77
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 34
          output: 8895
          cache_read: 1180916
          cache_write: 52260
          cost: 0.8323
    - kind: orchestrator
      seconds: 167
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 45
          output: 292
          cache_read: 3328776
          cache_write: 316016
          cost: 1.2251
        - model: claude-sonnet-5-5
          input: 4
          output: 40
          cache_read: 14253
          cache_write: 30484
          cost: 0.0376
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
    by: alex
    at: 2026-12-09T05:11:45Z
  value: 10
  by: alex
  at: 2026-12-09T05:11:52Z
forecast:
  duration: 45m
  delivery: 2026-12-09T11:10:00Z
  basis: "Its own forecast of 45m; 3rd in the pull order with an in-progress limit of 3, behind S-0901 and S-0913."
  by: flai
  at: 2026-12-09T10:05:54Z
finalized:
  by: alex
  at: 2026-12-09T05:12:05Z
---
# S-0920 flai guard checks no shell write of a strategic role's session, so the planner, the orchestrator, the analyzer, and the curator are held to their files by the file tools alone

## Goal

This story remediates [I-0443](../../../design/issues/I-0443-flai-guard-checks-no-shell-write-of-a-strategic-role-s-session-so-the-planner.md), "flai guard checks no shell write of a strategic role's session, so the planner, the orchestrator, the analyzer, and the curator are held to their files by the file tools alone", which the analysis in [2026-12-02-all.md](../../../design/analysis/2026-12-02-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0443 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0443 is closed with `flai issue close I-0443 --reason` saying what fixed it

## Tasks
- T-3863 Record in an ADR that flai guard holds a strategic role's shell writes to its role file's folders
- T-3869 Refuse a strategic role's shell command that writes a file its role file does not let it edit
- T-3873 Describe a strategic role's shell-write rule in the design, the user guide, and flai guard's help
- T-3877 Close I-0443 with the reason that names the fix

## Notes

The analyzer found I-0443: the analysis the goal links gives its evidence.

Strategic usage carried over from I-0443: analyzer 1m46s, 1.1930 USD.

### Planning

Proposed solution, from I-0443's instance. `asRole` in `flai/internal/guard/roles.go` judges a role's shell line with `refuse` alone. `asSubAgent` in `flai/internal/guard/call.go` also runs `written` (`flai/internal/guard/writes.go`), the shell-write check ADR-0141 added, but only for a read-only sub-agent. The fix runs that check on every role's own shell line. It covers the planner, the orchestrator, the analyzer, the curator, and a role a project defines. Each file a simple command writes outside the temporary folder is then judged by the rule that already judges the role's `Edit` and `Write` calls, `held.edit`. The rule allows a file under a folder the role file's `files` names and refuses every other file. The analyzer may write under `{design}/analysis/` through the shell as through `Edit`. The planner, the orchestrator, and the curator, whose files name no folder, write only under `/tmp`, the system temporary folder, or `/dev`. Redirections that duplicate a descriptor (`2>&1`) or point at `/dev/null` still pass, so S-0613's rule that a redirection neither allows nor refuses a flai or git call holds. A relative path is taken from the project's root, as the file tools' paths are, and a variable is not expanded. A new ADR records this, refining ADR-0141's scope.

Touches, by source:

- Layout: `flai/internal/guard/roles.go` (`asRole`, case `Shell`) and `flai/internal/guard/writes.go` (`written`, which finds only the first file; the role check needs each one) come from the code I-0443 cites. `flai/internal/guard/roles_test.go` and `flai/internal/guard/writes_test.go` hold the guard's role and write tests.
- Co-change (`flai touches suggest` from those two files and `flai/cmd/guard.go`, 48 commits): `flai/cmd/guard.go` (the help text that states ADR-0141's rule, 52% with `docs/users/flai-reference.md`, which `make flai-reference` generates from it), `flai/cmd/guard_test.go` (35%, end-to-end guard tests such as `TestGuardRefusesAReadOnlySubAgentsShellWrite`), `docs/users/flai.md` (17%, the shell-write tables), `design/system/flai-cli.md` (21%, the `flai guard` row, which says a planner's, an analyzer's, and a curator's other shell commands pass), and `design/system/strategic-agents.md` (10%). `guard.go`, `guard_test.go`, and `call.go` were left out: the change needs no new `Guard` field, and `asSubAgent` stays as it is.
- Design: `design/system/strategic-agents.md`, whose sections The guard, The analyzer's guard, The curator's guard, Its permissions and the guard, and Role files › The guard (S-0416) say a role's other shell commands pass, or that a file a role writes through the shell is not seen. `design/adrs/README.md` is the ADR index flai regenerates.
- Declared by criterion 2: `design/issues/I-0443-flai-guard-checks-no-shell-write-of-a-strategic-role-s-session-so-the-planner.md`, which `flai issue close` rewrites.
- Folder kept: `design/adrs/`. The story adds one ADR whose number and slug `flai adr new` gives only when the task runs, so no task can name it yet. New ADR files do not conflict in a trial merge.

No `after`: S-0920 reads no other story's output. S-0919 and S-0913 change other parts of `flai/internal/guard/` and may share a file with this story. A trial merge judges that, as ADR-0230 says.

Forecast: 45m, delivery 2026-12-09T13:27Z. `flai forecast` gives 30m (112 s per unit of size over 211 done large improvement stories, size 16) and delivery 13:12Z, 17th in the pull order. The duration is raised to 45m. S-0368 (31m) built ADR-0141's shell-write check new, and S-0613 (82m) wrote the roles' shell-line rule with its docs. This story reuses `written()` but adds an ADR and five design and docs edits, so it sits between them. The delivery moves 15m later to match.

Cost of delay: S-0920 has no inputs and no epic. TH-1403 asks the operator for them and recommends `time_lost_per_cycle: 4m`, as S-0919 carries for I-0442. The value is written once an input is set.

### Accepted by the orchestrator

- Verified: dfbf18bd79252b83aa561f2298468a56452e0add
- At: 2026-12-09T15:47:35Z

Verdict: pass. Both criteria are met at dfbf18b; every changed file is under the story's touches and the close-out passed every step there.
- 1: flai/internal/guard/roles.go, flai/internal/guard/writes.go, flai/internal/guard/roles_test.go, flai/internal/guard/writes_test.go, flai/cmd/guard_test.go
- 2: design/issues/I-0443-flai-guard-checks-no-shell-write-of-a-strategic-role-s-session-so-the-planner.md, design/issues/summary.md
