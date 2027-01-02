---
id: S-1002
type: story
nature: feature
title: flai guard reads what the story's agent and its sub-agents may do from their role files, above a floor no file loosens
status: backlog
parent: E-0040
owner: alex
created: 2026-12-17T21:09:13Z
updated: 2027-01-02T11:01:45Z
transitions: []
tags: [cli, template, conventions]
topics: [cli, template, conventions, go]
touches: [flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/conditions.go, flai/internal/roles/conditions_test.go, flai/internal/roles/story.go, flai/internal/roles/story_test.go, flai/internal/check/check_roles.go, flai/internal/check/roles_test.go, flai/internal/roles/baseline_test.go, flai/internal/roles/baseline/story.md, flai/internal/roles/baseline/explore.md, flai/internal/roles/baseline/verify.md, template/root/design/workflows/roles/story.md, template/root/design/workflows/roles/explore.md, template/root/design/workflows/roles/verify.md, design/workflows/roles/story.md, design/workflows/roles/explore.md, design/workflows/roles/verify.md, flai/internal/guard/guard.go, flai/internal/guard/guard_test.go, flai/internal/guard/call.go, flai/internal/guard/call_test.go, flai/internal/guard/roles.go, flai/internal/guard/roles_test.go, flai/internal/guard/guard_rules.go, flai/internal/guard/guard_tables.go, flai/internal/guard/guard_refusals.go, flai/internal/guard/subagents_test.go, flai/internal/guard/writes.go, flai/cmd/guard.go, flai/cmd/guard_test.go, docs/users/flai-reference.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, design/system/agent-adapters.md, design/system/flai-cli.md, template/CHANGELOG.md, flai/cmd/role_test.go, flai/cmd/guard_roles_test.go, flai/cmd/mcp_judge.go, flai/cmd/mcp_judge_test.go, flai/internal/workitem/front-matter-fields.txt, flai/internal/guard/mcpbearer.go, flai/internal/guard/mcpbearer_test.go, flai/cmd/mcp_http.go, docs/users/flai.md, docs/operators/index.md, design/system/strategic-agents.md]
after: [S-1001]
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
    - kind: planner
      seconds: 1568
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 124
          output: 28327
          cache_read: 4723391
          cache_write: 148400
          cost: 2.699
        - model: claude-opus-5-6
          input: 113
          output: 67569
          cache_read: 9583728
          cache_write: 556016
          cost: 7.7167
    - kind: orchestrator
      seconds: 328
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 46
          output: 416
          cache_read: 1542784
          cache_write: 335180
          cost: 0.6875
        - model: claude-opus-5-6
          input: 66
          output: 408
          cache_read: 2637068
          cache_write: 650263
          cost: 4.1887
        - model: claude-sonnet-5-5
          input: 1
          output: 4
          cache_read: 4272
          cache_write: 3453
          cost: 0.0065
cost_of_delay:
  value: 194.07
  by: planner-S-1002
  at: 2027-01-02T09:19:56Z
forecast:
  duration: 2h13m
  delivery: 2027-01-03T00:50:00Z
  basis: "Its own forecast of 2h13m; 15th in the pull order with an in-progress limit of 2, behind S-1115, S-1240, S-1152, S-0997, S-1148, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000 and S-1001."
  by: flai
  at: 2027-01-02T11:01:45Z
finalized:
  by: alex
  at: 2026-12-23T00:39:55Z
---
# S-1002 flai guard reads what the story's agent and its sub-agents may do from their role files, above a floor no file loosens

## Goal

What the story's agent and each sub-agent may do is data. The story role's and each sub-agent role's `tools`, `commands`, and `files` say what `flai guard` allows, under conditions flai implements, as a strategic role's do (ADR-0207 §5). A floor stays in Go that no file loosens. A new grant to one of them then needs no Go rows (D-0689), and a refusal names the file that would allow the call.

## Acceptance criteria

- [ ] `flai/internal/roles` validates the story role's and the sub-agent roles' `tools`, `commands`, and `files`, and `flai check` reports `roles.grant` for a file that names a call the floor refuses
- [ ] The floor, as the ADR settles it, is in Go and no file loosens it: acceptance, push and publish, protected paths, writes under `.claude/` while `auto-approve` is off, kluster outside its tools, the shared paths, and a sub-agent's changes to items, threads, conversations, and history (ADR-0059, ADR-0060, ADR-0102, ADR-0141)
- [ ] The baseline `story.md`, `explore.md`, and `verify.md` list today's grants, and a test runs the guard's existing story agent and sub-agent cases against the baseline files with every verdict unchanged, save that a story's agent is refused a shell line that takes the HTTP MCP server's bearer
- [ ] `flai guard` reads a served story's agent's and its sub-agents' grants from the project's role files, else the baselines
- [ ] A test adds a grant in a project's `story.md` and the guard allows the call, with no Go change; a test that grants a floor call in a file is refused by `flai check` and by the guard
- [ ] A refusal names the role file and the entry that would allow the call, or says the floor refuses it
- [ ] `design/workflows/roles/README.md` has a section `## What the story's agent and its sub-agents may do`, and `design/system/agent-adapters.md` § Today › The guard says the grants come from the files

## Tasks
- T-4246 The roles package validates the story role's and the sub-agent roles' grants, and the floor no file loosens
- T-4247 The baseline story.md, explore.md, and verify.md list today's grants
- T-4248 flai guard judges the story's agent and its sub-agents by their role files' grants above the floor, with every verdict unchanged on the baseline
- T-4249 The roles README and agent-adapters.md say the story agent's and sub-agents' grants come from their role files

## Notes

- Today the story agent's checks are `Decide` in `flai/internal/guard/call.go`; sub-agents go through `asSubAgent` there and `subAgent` in `guard_rules.go`; the read tables are in `guard_tables.go`; read-only sub-agents in `writes.go`. A strategic role's grants are judged in `flai/internal/guard/roles.go` (`asRole`, `judge`, `toolHolds`, `commandHolds`), and conditions live in `flai/internal/roles/conditions.go`.
- D-0689 lists the Go rows a grant needs today. Under this story a grant to the story role or a sub-agent needs none; a gated call still needs its condition.

### Planning

- Revisited on 2027-01-02 by planner-S-1002, its sixth pass, after the delegate's answer on TH-1534, against main at `1d37dbfed`. No guard or role file changed since planner-E-0040's pass below, which had already carried out that answer. The four tasks, their layers, and the `after` stand. What this pass adds:
  - **Four files that will be wrong once T-4248 lands.** Each says that a story's agent is held by rules of its own and not by a role file, or leaves it out of who is refused the bearer. The tasks' Notes name the parts.
    - T-4248: `flai/cmd/mcp_http.go`, whose help `docs/users/flai-reference.md` is generated from.
    - T-4249: `docs/users/flai.md`, `docs/operators/index.md`, and `design/system/strategic-agents.md`.
  - The forecast goes from 2h5m to 2h13m for them, and the cost of delay with it.
- Revisited on 2027-01-02 by planner-E-0040, against main at `f26ff7b8f`, once the epic had its cost of delay input (TH-1527). The four tasks, their layers, and the `after` stood.
  - **The bearer and `flai mcp`.** The delegate confirmed on TH-1534 on 2027-01-02 that the floor refuses both to the agent of a story. Criterion 3 gained its exception in the words confirmed there. T-4246 adds the `Never` row, and T-4248 the two refusals. `flai/internal/guard/mcpbearer.go` and `mcpbearer_test.go` joined the touches, from layout.
  - **What the guard already refuses.** Since ADR-0433 it refuses every session flai serve starts a decision, a confirmation, or an overrule on a thread, a change of the classes of the delegate, and a change of the preferences. These stay in Go, as part of the floor.
  - `flai/internal/workitem/front-matter-fields.txt` joined the touches, from design (ADR-0427), for the fields T-4246 adds (TH-1536).
- Revisited on 2026-12-31 by planner-S-1002, its fourth pass, after flai serve confirmed the orchestrator's recommendation on TH-1534. The three answers confirmed there are in T-4224's Notes, for S-0997's ADR, and the tasks' Notes here follow them. They are still settled with the ADR.
- What the plan rests on, with the detail in each task's Notes:
  - **Which copy the guard reads.** The main branch's, with git. The hook opens the worktree, whose role files the story's agent may edit, and a container mounts no `design/` of the main checkout (T-4248).
  - **Two readers.** The hook and the HTTP server's judge load the file through one function, or a grant holds in one and not in the other (T-4248).
  - **Sub-agents with no role file.** `general-purpose`, the fork, `Explore`, and `Plan` keep today's rules in Go (T-4248).
  - **The floor is wider than today's Go.** The guard refuses a story's agent the MCP tools that accept and publish, but not `git push`, `flai push`, `flai release`, or `flai accept` in a shell. Criterion 2 adds those refusals. No existing case runs one as a story's agent, so criterion 3 holds too. The floor goes by `FLAI_STORY`, not by the role's name (T-4248).
  - **Checks made for a strategic role.** `checker.grant`, `checker.folder`, and the `Never` rows for git would refuse what a story's agent does every day, such as `item_edit` and a commit in its worktree (T-4246).
  - **`flai criteria waive` and `unwaive`** are refused to every agent in Go (ADR-0379), so T-4246 names them in the floor.
- Touches, all files:
  - `flai/internal/roles/roles.go`, `roles_test.go`, `conditions.go`, `conditions_test.go`: layout. Grant validation and the floor's `Never` rows.
  - `flai/internal/roles/story.go`, `story_test.go`: layout. S-0998 sets the story role aside from `Load` there and S-1001 parses the sub-agent roles there, so `Validate` does not reach their grants until this story validates them beside the parse. Neither file exists yet.
  - `flai/internal/check/check_roles.go`, `flai/internal/check/roles_test.go`: layout. `flai check` runs `roles.Validate` over the strategic list only; the story and sub-agent roles set aside from it need their own call for `roles.grant` (criterion 1).
  - The three baseline files, their template and repository copies, and `baseline_test.go`: design (criterion 3).
  - `flai/cmd/role_test.go`: layout. Its test holds the shipped role files to flai's own tools and commands, and reaches these three only once it is extended (T-4247).
  - `flai/internal/guard/call.go`, `call_test.go`, `roles.go`, `roles_test.go`, `guard_rules.go`, `guard_tables.go`, `guard_refusals.go`, `subagents_test.go`, `writes.go`: layout. The story agent's and sub-agents' rules move from tables to the files' entries.
  - `flai/internal/guard/guard.go`, `guard_test.go`: co-change (18%). The `Guard` value carries the role files it judges by, and `subAgent`'s rules are there (`guard.go`, not `guard_rules.go` as the Notes above say).
  - `flai/cmd/guard.go`, `flai/cmd/guard_test.go`: layout. `cmd/guard.go` is where the hook loads a role's file into `Guard.RoleFile`, so it must load the story role and the sub-agent roles too, and its help describes the story agent's rules.
  - `flai/cmd/guard_roles_test.go`: layout. Its `guardedProject` makes a project with role files, which the tests of criteria 4 and 5 need.
  - `flai/cmd/mcp_judge.go`, `flai/cmd/mcp_judge_test.go`: layout, added on the fourth pass. `mcpJudge` builds a `Guard` of its own and reads no role file for a story's agent today (criterion 4, ADR-0413).
  - `flai/cmd/mcp_http.go`: layout, added on the sixth pass. Its help says what the HTTP server holds a story's agent to.
  - `docs/users/flai-reference.md`: layout. It is generated from the commands' help, and `reference_test.go` fails while it is stale once `flai guard`'s help changes.
  - `design/workflows/roles/README.md` and its template copy, `design/system/agent-adapters.md`: design (criterion 7). Its own README section.
  - `design/system/flai-cli.md`: co-change (26%). Its guard lines name where the grants come from.
  - `docs/users/flai.md` (co-change, 44%), `docs/operators/index.md` (17%), `design/system/strategic-agents.md` (11%): added on the sixth pass. This story corrects what they say a story's agent is held to. S-1007 writes other parts of all three: the overview, and the links to its runbook.
  - `template/CHANGELOG.md`: co-change (12%). The template's role files change.
  - Left out from `flai touches suggest`: `settings.md` (18%), since no setting changes; the dashboard, workflow, and convention documents (4% to 12%), which no criterion changes.
  - Left out on purpose:
    - `flai/internal/guard/shared.go` and `hostconfig.go`, which refuse the shared paths and host settings in Go before `Decide` reads any file's entry.
    - `flai/internal/guard/push.go`, whose rules are the assistant's alone. `subAgent` in `guard.go` refuses a sub-agent's pushes.
    - `flai/internal/guard/subagents.go`, which records the sub-agents running in a session and holds no rule.
    - `flai/internal/roles/baseline.go`, where S-0998 and S-1001 embed the three baselines this story only fills.
    - `flai/internal/storygit/mounts.go` and `flai/internal/harness/container.go`. A container needs no new mount while the guard reads the files with git.
- `after`: S-1001. This story reads the grants from the sub-agent role files and their parser S-1001 writes, and from the story role file and `story.go` S-0998 writes, which S-1001 follows. The floor is the one S-0997's ADR settles, which S-0998 follows.
- Tasks, one per layer, since each reads the one before: T-4246 (validation and the floor), T-4247 (the baseline grants it validates), T-4248 (the hook and the HTTP server's judge read them), T-4249 (the documents).
- Forecast 2h13m, over the 1h49m `flai forecast` gives for size 55 (118 s per unit over 197 done feature stories in the large band, 7 criteria and 48 touches). S-0416 moved the planner's, orchestrator's, and analyzer's rules into their files with their guard tests unchanged, and took 2h20m of agent time over 44 touches. This story reuses its `judge`, so it should take less, but it adds the floor's new refusals and the read from the main branch. It was 2h5m before the four touches of the sixth pass, for which flai counts 8m. Delivery 2027-01-02T20:00Z is flai's 19:33Z plus the time added. It counts no wait for the operator.
- Cost of delay 194.07 USD a week, as `flai cod` gives it: its 2h13m of the 17h8m forecast over the eleven open stories, of the 1500 USD a week E-0040 costs (`time_lost_per_cycle: 10h`, decided on TH-1527). The other ten shares fall by less than 1%, so they are left as they are.
