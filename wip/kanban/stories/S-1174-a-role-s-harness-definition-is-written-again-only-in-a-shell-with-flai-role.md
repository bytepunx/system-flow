---
id: S-1174
type: story
nature: improvement
title: A role's harness definition is written again only in a shell, with flai role definition
status: backlog
owner: alex
created: 2027-01-02T08:59:35Z
updated: 2027-01-02T12:40:46Z
transitions: []
tags: [cli, template]
topics: [orchestration, harness]
touches: [flai/internal/roles/write.go, flai/internal/roles/write_test.go, flai/cmd/role.go, flai/cmd/role_test.go, flai/internal/serve/roledefinitions.go, flai/internal/serve/roledefinitions_test.go, flai/internal/serve/serve.go, flai/internal/serve/serve_test.go, flai/internal/check/check_roles.go, flai/internal/check/roles_test.go, design/adrs/README.md, design/system/strategic-agents.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, template/CHANGELOG.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/index.md, design/issues/I-0534-a-role-s-harness-definition-is-written-again-only-in-a-shell-with-flai-role.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 199
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 30
          output: 22748
          cache_read: 3451695
          cache_write: 315550
          cost: 3.6698
    - kind: orchestrator
      seconds: 105
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 19
          output: 193
          cache_read: 965331
          cache_write: 109703
          cost: 1.3501
cost_of_delay:
  inputs:
    time_lost_per_cycle: 4m
    by: flai
    at: 2027-01-02T08:59:35Z
  value: 10
  by: planner-S-1174
  at: 2027-01-02T12:38:34Z
forecast:
  duration: 1h14m
  delivery: 2027-01-04T17:10:00Z
  basis: "Its own forecast of 1h14m; 47th in the pull order with an in-progress limit of 2, behind S-1159, S-1167, S-0998, S-1166, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126, S-1127, S-1128, S-1129, S-1151, S-1154, S-1155, S-1157, S-1158, S-1161, S-1162, S-1163, S-1164, S-1165, S-1168, S-1169, S-1170, S-1171, S-1172 and S-1173."
  by: flai
  at: 2027-01-02T12:40:46Z
finalized:
  by: orchestrator
  at: 2027-01-02T12:40:31Z
---
# S-1174 A role's harness definition is written again only in a shell, with flai role definition

## Goal

This story remediates [I-0534](../../../design/issues/I-0534-a-role-s-harness-definition-is-written-again-only-in-a-shell-with-flai-role.md), "A role's harness definition is written again only in a shell, with flai role definition". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0534 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0534 is closed with `flai issue close I-0534 --reason` saying what fixed it

## Tasks

- T-5071 The roles package writes a role's generated definition into .flai-cache/agents, and flai role definition --write uses it
- T-5072 flai serve writes a role's definition again when its role file changes, with an ADR
- T-5073 The guides say flai serve keeps the definitions up to date, the shell list keeps only the links, and I-0534 is closed

## Notes

Cost of delay inputs set by flai from I-0534. time_lost_per_cycle 4m: 5m per occurrence × 1 occurrence ÷ 1.2 cycles of 168h (first reported 2026-12-24T16:23:38Z, 8.7 days before this story).

### Planning

Planned on 2027-01-02 by planner-S-1174, from a reading of the code of the main checkout. No test was run.

- **When the step is needed.** A Claude Code session that a person starts by hand, such as `claude --agent planner`, reads `.claude/agents/planner.md`. That is a link to `.flai-cache/agents/planner.md`, which flai generates from the role file. The agents `flai serve` starts do not read it. Nothing writes it again when the role file changes, so a person has to run `flai role definition --write`, and nothing tells them to.
- **What that did here.** The four files in this repository are of 2026-11-03. Compared with what `flai role definition` prints today, the planner's, the orchestrator's, and the curator's are out of date, and only the analyzer's is the same. A session started by hand has had the rules of two months ago.
- **The solution.** `flai serve` writes the files itself whenever one differs from what its role file gives. Nobody takes the step any more, so it needs no button. An ADR records it, since [ADR-0236](../../../design/adrs/0236-a-built-in-role-s-claude-code-definition-is-generated-into-flai-cache-agents-by.md) has a person run the command.
- **Not chosen.** A host API method with a button. The operator would have to know that a file is out of date before pressing it, which is what goes wrong today.
- **Left as it is.** Making the links under `.claude/agents/`, once per project, stays in a shell. ADR-0236 gives the reason: Claude Code protects that folder, and flai writes nothing there. The shell list gets a row that says so. In a checkout `flai serve` does not serve, such as a story's worktree, the command is still needed.
- **Layers.** T-5071, then T-5072, then T-5073. T-5072 calls what T-5071 moves, and T-5073 describes what T-5072 does.
- **`after`.** None: the story reads no other open story's output. S-1001 adds the sub-agents to what the command writes, in the same function, and S-0999 and S-1128 change files near it. A trial merge judges them, and whichever lands second fits itself to the other.
- **Touches.** The story declared none. All are files.
  - Goal and criteria: `check_roles.go` with its test, which the issue names, the issue, and its summary.
  - Layout: `role.go` holds what writes the files today, and `serve.go` the loop that looks, with the tests of both. `write.go` and `roledefinitions.go` are new, with their tests.
  - Design: `strategic-agents.md`, `flai-cli.md`, the roles `README.md`, and the two guides tell a person to run the command. `flaiover-dashboard.md` lists the step as a gap in row B142. `design/adrs/README.md` is the index the new ADR goes into. Its own file has no name yet.
  - Co-change: `flai-reference.md`, which is generated from the command's help, the template's copy of the roles `README.md`, and `template/CHANGELOG.md`.
  - Left out of what co-change lists: `flaiover.md`, `settings.md`, `project-manifest.md`, `workflow.md`, `agent-adapters.md`, and `dashboard-host-channel.md`, since no page, setting, state, or method changes; and the convention `strategic-agents.md`, whose words on the link stay true.
- **Forecast 1h14m**, raised from the 52m `flai forecast` gives from 2 criteria and 22 touches. 27 done stories of 13 to 27 touches that changed `flai serve` and no dashboard source have a median of 1h14m of agent time. The delivery moves by the same 22 minutes.
- **Cost of delay 10 USD a week**, as `flai cod` gives it: 4 minutes lost each weekly cycle at 150 USD an hour. Unadjusted: the files were out of date for two months, but nobody has recorded what that cost.
