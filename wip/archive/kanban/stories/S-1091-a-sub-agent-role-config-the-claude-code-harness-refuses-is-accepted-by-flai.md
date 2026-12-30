---
id: S-1091
type: story
nature: remediation
title: A sub-agent role config the claude-code harness refuses is accepted by flai agent set, every strategic start then fails with no thread to the operator, and a story made meanwhile keeps the refused block after the default is fixed
status: done
owner: alex
created: 2026-12-30T12:32:54Z
updated: 2026-12-30T16:16:55Z
transitions:
  - to: ready
    at: 2026-12-30T13:13:26Z
    by: alex
  - to: in-progress
    at: 2026-12-30T13:13:34Z
    by: agent-S-1091
  - to: review
    at: 2026-12-30T16:04:52Z
    by: agent-S-1091
  - to: validate
    at: 2026-12-30T16:09:05Z
    by: flai
  - to: done
    at: 2026-12-30T16:16:55Z
    by: orchestrator
blocked:
  - from: 2026-12-30T13:13:40Z
    until: 2026-12-30T13:14:41Z
    reason: awaiting the operator on TH-1769
tags: [cli, dashboard]
topics: [agents, harness, settings, threads]
touches: [design/adrs/README.md, flai/internal/harness/refused.go, flai/internal/harness/refused_test.go, flai/internal/harness/adapters.go, flai/internal/harness/container.go, flai/internal/harness/harness.go, flaiover/src/lib/agent.ts, flaiover/src/lib/agent.test.ts, flaiover/src/lib/components/ItemEditor.svelte, flaiover/src/lib/components/ItemEditor.svelte.test.ts, flai/cmd/agent.go, flai/cmd/edit.go, flai/cmd/items.go, flai/cmd/manifest.go, flai/cmd/agent_test.go, flai/cmd/edit_test.go, flai/cmd/manifest_test.go, flai/internal/mcpserver/items_write.go, flai/internal/mcpserver/items_write_test.go, flai/internal/hostapi/writes_test.go, docs/users/flai-reference.md, flai/internal/check/hostchecks.go, flai/internal/check/hostchecks_test.go, flai/internal/serve/refused_thread.go, flai/internal/serve/refused_thread_test.go, flai/internal/serve/agents_launch.go, design/system/flai-cli.md, design/system/project-manifest.md, design/system/strategic-agents.md, docs/users/flai.md, docs/users/flaiover.md, docs/operators/index.md, docs/operators/settings.md, design/issues/I-0586-a-sub-agent-role-config-the-claude-code-harness-refuses-is-accepted-by-flai.md, design/issues/summary.md, design/adrs/0417-flai-refuses-an-agent-s-option-where-it-is-set-in-its-harness-s-own-words-and.md, flai/cmd/check.go, flai/cmd/mcp.go, flai/cmd/mcp_http.go, flai/internal/config/usedby.go, flai/internal/config/usedby_test.go, flai/internal/harness/refused_blocks.go, flai/internal/harness/refused_blocks_test.go, flai/internal/mcpserver/server.go, flai/internal/check/check.go, flai/internal/check/check_layout.go, flai/internal/check/scope.go, flai/internal/serve/agents.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_test.go, design/system/flaiover-dashboard.md, flai/cmd/formula.go, flai/cmd/issue.go, flai/internal/mcpserver/issues.go, flai/internal/mcpserver/issues_test.go]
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
  seconds: 10285
  priced_by: harness
  turns:
    - day: 2026-12-30
      work: 102
  subagents:
    - type: general-purpose
      runs: 5
      calls: 75
      cost: 13.4875
      last: 2026-12-30T14:32:36Z
    - type: verifier
      runs: 2
      calls: 28
      cost: 1.6
      last: 2026-12-30T15:55:22Z
  models:
    - model: claude-opus-5-6
      input: 4098
      output: 282048
      cache_read: 32857161
      cache_write: 4097332
      cost: 35.6015
    - model: claude-sonnet-5-6
      input: 62
      output: 36102
      cache_read: 3042713
      cache_write: 373826
      cost: 1.6
  strategic:
    - kind: planner
      seconds: 353
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 40
          output: 35376
          cache_read: 5535850
          cache_write: 414087
          cost: 5.1275
    - kind: orchestrator
      seconds: 303
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 47
          output: 320
          cache_read: 1833819
          cache_write: 437021
          cost: 2.8672
        - model: claude-sonnet-5-6
          input: 20
          output: 132
          cache_read: 854319
          cache_write: 163981
          cost: 0.5409
cost_of_delay:
  inputs:
    time_lost_per_cycle: 48h
    by: flai
    at: 2026-12-30T12:32:54Z
  value: 1800
  by: planner-S-1091
  at: 2026-12-30T12:38:48Z
forecast:
  duration: 3h
  delivery: 2026-12-31T02:11:00Z
  basis: "Its own forecast of 3h; 14th in the pull order with an in-progress limit of 4, behind S-1054, S-0241, S-1014, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006 and S-1007."
  by: flai
  at: 2026-12-30T13:00:03Z
finalized:
  by: alex
  at: 2026-12-30T13:13:23Z
evidence:
  - criterion: The cause I-0586 describes no longer occurs, with a test that reproduces it where one fits
    commit: 902c19922773146add931215f7552225940ee1bb
    files: [flai/internal/harness/refused.go, flai/internal/harness/refused_blocks.go, flai/cmd/agent.go, flai/cmd/manifest.go, flai/internal/mcpserver/items_write.go, flai/internal/check/hostchecks.go, flai/internal/serve/refused_thread.go, flaiover/src/lib/components/ItemEditor.svelte]
    test: "TestAgentSetRefusesWhatEveryStartWouldRefuse reproduces the save of I-0586, refused_thread_test.go the failed starts with one thread, TestAManifestsRefusedOptionIsAWarning and ItemEditor.svelte.test.ts what is held already; the close-out passed every step at 902c199"
    by: agent-S-1091
    at: 2026-12-30T16:04:49Z
  - criterion: "I-0586 is closed with `flai issue close I-0586 --reason` saying what fixed it"
    commit: 902c19922773146add931215f7552225940ee1bb
    files: [design/issues/I-0586-a-sub-agent-role-config-the-claude-code-harness-refuses-is-accepted-by-flai.md, design/issues/summary.md]
    test: "I-0586 reads status closed, with the reason under Remediation; the close-out's flai check passed at 902c199"
    by: agent-S-1091
    at: 2026-12-30T16:04:49Z
---
# S-1091 A sub-agent role config the claude-code harness refuses is accepted by flai agent set, every strategic start then fails with no thread to the operator, and a story made meanwhile keeps the refused block after the default is fixed

## Goal

This story remediates [I-0586](../../../design/issues/I-0586-a-sub-agent-role-config-the-claude-code-harness-refuses-is-accepted-by-flai.md), "A sub-agent role config the claude-code harness refuses is accepted by flai agent set, every strategic start then fails with no thread to the operator, and a story made meanwhile keeps the refused block after the default is fixed", which the analysis in [2026-12-30-all.md](../../../design/analysis/2026-12-30-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0586 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0586 is closed with `flai issue close I-0586 --reason` saying what fixed it

## Tasks
- T-4698 An ADR decides where flai refuses an agent's setting its harness refuses, and how the operator learns of an agent that cannot start
- T-4699 Each harness says what it refuses in an agent's options and roles, in the words its start refuses them with
- T-4700 The story's editor shows each sub-agent role's options and removes them
- T-4701 Every write of an agent block refuses an option its harness refuses, from the command line, the MCP tools, and the dashboard
- T-4702 flai check advises on each agent block of the manifest and of an open story that holds an option its harness refuses
- T-4703 flai serve keeps one thread open to the operator while a strategic agent cannot be started or an open story holds a refused option
- T-4704 The design and the guides say where an agent's refused option is stopped and how the operator learns of it, and I-0586 is closed

## Notes

The analyzer found I-0586: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0586. time_lost_per_cycle 48h carried over from I-0586's Impact section. Its Impact time_lost_per_cycle was taken rather than the 48h derived from its cost and count.

### Planning

Planned by planner-S-1091 on 2026-12-30, against main at `332553f00`.

The cause, read in the code. Every write of an agent block checks only its shape, in `flai/internal/manifest/agent.go`. Which options a harness takes is asked only while a start is built: `options` in `flai/internal/harness/harness.go`, and the loop over the roles in `subAgents` in `adapters.go`. What a harness's name resolves to is on the host, so the manifest cannot judge it (ADR-0372 §1). A strategic start that fails is journalled and logged, and opens no thread. The story's editor saves a story's roles unchanged and shows none of them, so only a shell can remove a role's option from a story.

The proposed solution, which T-4698 records in an ADR:

1. The harness itself says what it refuses in an agent block, and the start, every write, `flai check`, and `flai serve` ask it.
2. `flai serve` keeps one thread on `system-flow.yaml`, as ADR-0332 and `checks_thread.go` do. It names each strategic agent that could not be started, and each open story whose block holds a refused option.
3. The operator removes such an option in the story's editor. flai does not rewrite stories.

No open story holds a role option on 2026-12-30: S-1068, the one that did, was put right by hand.

Touches, where each came from. The story declared none.

| Touches | Source |
|---------|--------|
| `flai/internal/harness`: `adapters.go`, `harness.go`, `opencode.go`, `container.go`, `harness_test.go` | Goal and layout: the refusals are there. `harness_test.go` changed with `adapters.go` in 94% of commits, `harness.go` in 71%. |
| `refused.go`, `refused_test.go` | Layout: new files for the function the callers share. |
| `flai/cmd/agent.go`, `edit.go`, `items.go`, `manifest.go`, and their tests; `items_write.go` and its test | Goal and layout: the writers of an agent block. Co-change with `agent.go`: `agent_test.go` 75%, `edit.go` and `items.go` 50%, `items_write.go` 38%. |
| `flai/internal/hostapi/writes_test.go` | Co-change, 62%, and layout: the dashboard's writes run those commands. `settings.go` (62%) and `writes.go` (50%) are left out, since the commands refuse for them. |
| `docs/users/flai-reference.md` | Co-change, 62%: generated from the commands' help. |
| `hostchecks.go` and its test | Layout: the host's findings, `agent.harness` among them. |
| `refused_thread.go`, `refused_thread_test.go`, `agents_launch.go` | Design (ADR-0332 §4) and layout: new files after `checks_thread.go`, called from the launcher's look. |
| `ItemEditor.svelte`, `agent.ts`, and their tests | Layout: the story's editor and the agent it saves. |
| `flai-cli.md`, `project-manifest.md`, `strategic-agents.md`, the user guides, the operators guide, and the settings index | Design: they describe these settings and threads. |
| `design/adrs/README.md` | Goal: the solution is a decision. The ADR's own file has no name yet; `task_done` adds it. |
| I-0586's file and `design/issues/summary.md` | Criterion 2. |

Left out of co-change: `plan.go`, `orchestrate.go`, `curate.go`, `analyze.go`, and `agents.go` in `flai/internal/serve` (19% to 20%), since the thread reads the runs they already record. No folder touch.

Tasks and layers:

1. T-4698.
2. T-4699 and T-4700, one in Go and one in flaiover.
3. T-4701 and T-4702, in different packages.
4. T-4703, which reads T-4702's list of stories.
5. T-4704.

No `after`: the story reads nothing another open story writes.

Figures:

- Forecast 3h, as `flai forecast` works it out at size 39. It stands. S-0918, which checked an agent's harness at each save, took 1h29m of agent work, and S-0894, which built the thread this one follows, took 49m. This story also changes the check and the editor, and writes an ADR.
- Delivery 2026-12-31T01:49Z, as flai puts it behind the 14 stories ahead in the pull order. flai moves it with that order.
- Cost of delay 1800 USD a week, lowered from `flai cod`'s 7200. flai takes 48h lost every week. I-0586 occurred once in the analysis's 30 days, so I took 0.25 cycles a week: 48h × 150 USD × 0.25, as S-0893's planner did for the same input and count. The input, `time_lost_per_cycle` 48h, is unchanged.
- 2026-12-30T16:09:05Z: moved to validate: approved by orchestrator at 2026-12-30T16:08:01Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 902c19922773146add931215f7552225940ee1bb
- Lane: S-1091-20261230T160906Z
- Enqueued verified: 902c19922773146add931215f7552225940ee1bb
- At: 2026-12-30T16:16:55Z

Verdict: both criteria are met at 902c19922773146add931215f7552225940ee1bb, where the close-out passed every step; one minor defect in the operator's advice, outside I-0586's own case, does not hold the story.

- 1: flai/internal/harness/refused.go, flai/internal/harness/refused_blocks.go, flai/internal/harness/adapters.go, flai/cmd/agent.go, flai/cmd/edit.go, flai/cmd/items.go, flai/cmd/manifest.go, flai/internal/mcpserver/items_write.go, flai/internal/check/hostchecks.go, flai/internal/serve/refused_thread.go, flaiover/src/lib/agent.ts, flaiover/src/lib/components/ItemEditor.svelte, flai/cmd/agent_test.go, flai/internal/harness/refused_test.go, flai/internal/check/hostchecks_test.go, flai/internal/serve/refused_thread_test.go, flaiover/src/lib/components/ItemEditor.svelte.test.ts
- 2: design/issues/I-0586-a-sub-agent-role-config-the-claude-code-harness-refuses-is-accepted-by-flai.md, design/issues/summary.md
