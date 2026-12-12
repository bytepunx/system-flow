---
id: S-0958
type: story
nature: feature
title: flai records each story's explorer and verifier runs in its usage, so the Explorer and Verifier pages list the stories that used them
status: done
parent: E-0038
owner: alex
created: 2026-12-12T00:18:05Z
updated: 2026-12-12T08:49:25Z
transitions:
  - to: ready
    at: 2026-12-12T07:28:59Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-12T07:29:09Z
    by: agent-S-0958
  - to: review
    at: 2026-12-12T08:47:43Z
    by: agent-S-0958
  - to: done
    at: 2026-12-12T08:49:25Z
    by: orchestrator
tags: [cli, dashboard]
topics: [agents, usage, metrics]
touches: [design/adrs/0370-a-story-s-usage-records-its-sub-agent-runs-per-subagent-type-with-their-calls-and-cost.md, design/adrs/README.md, design/system/work-hierarchy.md, design/system/metrics.md, flai/internal/usage/claudecode.go, flai/internal/usage/claudecode_test.go, flai/internal/usage/event.go, flai/internal/usage/log.go, flai/internal/usage/usage.go, flai/internal/usage/subagents.go, flai/internal/usage/subagents_test.go, flai/internal/workitem/usage.go, flai/internal/workitem/usage_test.go, flai/internal/serve/usage_test.go, flai/internal/hostapi/subagents.go, flai/internal/hostapi/subagents_test.go, flai/internal/hostapi/hostapi.go, flai/internal/guard/guard_tables.go, design/system/flai-cli.md, flaiover/src/lib/server/agent.ts, flaiover/src/lib/storyagents.ts, flaiover/src/lib/storyagents.test.ts, "flaiover/src/routes/api/agents/[agent]/+server.ts", "flaiover/src/routes/api/agents/[agent]/agents.test.ts", flaiover/src/lib/components/StoryAgentsPage.svelte, flaiover/src/lib/components/StoryAgentsPage.svelte.test.ts, design/components/flaiover/src/lib/components/StoryAgentsPage.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md, flai/internal/workitem/fields_test.go, flai/internal/workitem/front-matter-fields.txt, flai/internal/workitem/store_test.go, design/adrs/0370-a-story-s-usage-records-its-sub-agent-runs-per-subagent-type-with-their-calls.md]
after: [S-0950]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 3132
  estimated: true
  priced_by: estimate
  turns:
    - day: 2026-12-12
      work: 30
  models:
    - model: claude-opus-5-5
      input: 342
      output: 1641
      cache_read: 17838505
      cache_write: 849192
      cost: 7.4753
  strategic:
    - kind: planner
      seconds: 375
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 42
          output: 19402
          cache_read: 1543215
          cache_write: 134513
          cost: 0.1123
        - model: claude-opus-5-5
          input: 74
          output: 24739
          cache_read: 3663719
          cache_write: 122168
          cost: 2.2052
    - kind: orchestrator
      seconds: 187
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 54
          output: 430
          cache_read: 2022514
          cache_write: 336956
          cost: 0.8265
        - model: claude-sonnet-5-5
          input: 6
          output: 51
          cache_read: 45032
          cache_write: 37410
          cost: 0.0696
cost_of_delay:
  value: 56.51
  by: planner-S-0958
  at: 2026-12-12T00:32:06Z
forecast:
  duration: 1h12m
  delivery: 2026-12-12T14:17:00Z
  basis: "Its own forecast of 1h12m; 13th in the pull order with an in-progress limit of 2, behind S-0944, S-0241, S-0935, S-0946, S-0948, S-0949, S-0952, S-0953, S-0954, S-0955, S-0956 and S-0957."
  by: flai
  at: 2026-12-12T07:28:33Z
finalized:
  by: orchestrator
  at: 2026-12-12T00:33:40Z
---
# S-0958 flai records each story's explorer and verifier runs in its usage, so the Explorer and Verifier pages list the stories that used them

## Goal

The dashboard's Explorer and Verifier pages (S-0950) list the stories whose usage records the role. flai records none today. A story's `usage` has models, turns, and empty wakes, but no sub-agent role, and the usage reader takes an Agent call's description and prompt, not its `subagent_type`. Record each story's sub-agent runs per role in its usage, from the Agent call's `subagent_type`, so that the pages list those stories and their activity.

## Acceptance criteria

- [x] When flai measures a story's usage, it counts the story's sub-agent runs per `subagent_type`, with their calls and cost, in the story's `usage`.
- [x] An ADR records the new usage field, and `design/system/work-hierarchy.md` and `design/system/metrics.md` describe it.
- [x] The host API gives the dashboard the stories whose usage names a role, and the Explorer and Verifier pages list them, newest first.
- [x] The tests cover a story with explorer and verifier runs and a story with none.

## Tasks
- T-4055 Record in an ADR the usage.subagents field and describe it in work-hierarchy.md and metrics.md
- T-4056 Read each Agent call's subagent_type and record the story's sub-agent runs, calls, and cost per type in usage.subagents
- T-4057 Serve the stories whose usage names a sub-agent type, newest first, through the host read usage.subagents
- T-4058 List the stories that used the explorer and the verifier on their pages, newest first, from usage.subagents

## Notes

This was split from S-0950 on TH-1465, as agent-S-0950 and the orchestrator recommended. The pages and their empty state are S-0950's.

### Planning

`after`: S-0950. This story reads what S-0950 writes and has not yet merged: `flaiover/src/lib/storyagents.ts` with `SubAgentView`'s `stories` and `recorded`, the route `flaiover/src/routes/api/agents/[agent]/+server.ts`, `StoryAgentsPage.svelte`, and the Explorer and Verifier sections of `design/system/flaiover-dashboard.md` and `docs/users/flaiover.md`. T-4058 fills them.

Touches, and where each came from:

- `flai/internal/usage/claudecode.go`, `event.go`, `log.go`, `usage.go`, and their tests: layout. `ccLine`'s tool input reads description and prompt but not `subagent_type`; `log.go` attributes a sub-agent's calls by `parent_tool_use_id` and sets `u.Turns` in `Total()`, where the new field goes (T-4056).
- `flai/internal/usage/subagents.go` and its test: layout, new, after `turns.go` (T-4056).
- `flai/internal/workitem/usage.go` and its test: layout. `usageBlock()` writes the front matter and `usageErrors()` validates it (T-4056).
- `flai/internal/serve/usage_test.go`: layout. `Measure()` already saves what `Total()` gives, so only its test changes (T-4056).
- `flai/internal/hostapi/subagents.go`, its test, `hostapi.go`, `writes_test.go`, `guardreads_test.go`, `flai/internal/guard/guard_tables.go`, `flaiover/src/lib/server/agent.ts`, `design/system/flai-cli.md`: design. D-0612 names the lists a new host read joins (T-4057).
- `flaiover/src/lib/storyagents.ts`, its test, the `api/agents/[agent]` route and its test, `StoryAgentsPage.svelte`, its test and examples: declared by S-0950's plan, which this story builds on (T-4058).
- `design/adrs/0370-…md`, `design/adrs/README.md`, `design/system/work-hierarchy.md`, `design/system/metrics.md`: the criteria name them. The ADR's number is predicted after S-0950's 0368 and S-0957's 0369 (T-4055).
- `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`: co-change and design; S-0950's sections say flai records no sub-agent use yet (T-4058).
- Left out: `docs/users/flai.md` (co-change 38%) and `flai stats`. No criterion asks the usage line or the stats report to show the new field.
- No folder touch.

Figures:

- Forecast 1h12m, delivery 2026-12-12T09:21:00Z: `flai forecast` as given, 116 s per unit of size over 166 done feature stories on claude-opus-5-5 in the large band, times size 37 (4 criteria, 33 touches). Kept: four tasks in four layers over Go, the host API, and the dashboard fit that size.
- Cost of delay 56.51 USD a week: `flai cod`, the 1h12m share of E-0038's 500 USD a week penalty over 10h37m forecast for its 14 open stories without inputs. Kept as computed; the story has no inputs of its own.

### Accepted by the orchestrator

- Verified: 4d29b23a2e0097c9e87a6162024ab40e29f508c9
- At: 2026-12-12T08:49:25Z

Verdict: pass
- 1: flai/internal/usage/claudecode.go, flai/internal/usage/event.go, flai/internal/usage/log.go, flai/internal/usage/subagents.go, flai/internal/usage/usage.go, flai/internal/workitem/usage.go, flai/internal/workitem/front-matter-fields.txt
- 2: design/adrs/0370-a-story-s-usage-records-its-sub-agent-runs-per-subagent-type-with-their-calls.md, design/adrs/README.md, design/system/work-hierarchy.md, design/system/metrics.md
- 3: flai/internal/hostapi/subagents.go, flai/internal/hostapi/hostapi.go, flai/internal/guard/guard_tables.go, flaiover/src/lib/server/agent.ts, flaiover/src/lib/storyagents.ts, flaiover/src/routes/api/agents/[agent]/+server.ts, flaiover/src/lib/components/StoryAgentsPage.svelte
- 4: flai/internal/usage/subagents_test.go, flai/internal/hostapi/subagents_test.go, flai/internal/workitem/usage_test.go, flai/internal/serve/usage_test.go, flaiover/src/lib/storyagents.test.ts, flaiover/src/routes/api/agents/[agent]/agents.test.ts, flaiover/src/lib/components/StoryAgentsPage.svelte.test.ts
