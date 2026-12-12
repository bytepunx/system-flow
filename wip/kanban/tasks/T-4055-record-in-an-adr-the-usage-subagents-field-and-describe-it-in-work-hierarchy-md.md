---
id: T-4055
type: task
nature: feature
title: Record in an ADR the usage.subagents field and describe it in work-hierarchy.md and metrics.md
status: done
parent: S-0958
owner: alex
created: 2026-12-12T00:30:31Z
updated: 2026-12-12T08:08:10Z
transitions:
  - to: ready
    at: 2026-12-12T07:30:34Z
    by: agent-S-0958
  - to: in-progress
    at: 2026-12-12T07:30:35Z
    by: agent-S-0958
  - to: done
    at: 2026-12-12T08:08:10Z
    by: agent-S-0958
stream: S-0958
tags: [cli]
touches: [design/adrs/0370-a-story-s-usage-records-its-sub-agent-runs-per-subagent-type-with-their-calls.md, design/adrs/README.md, design/system/work-hierarchy.md, design/system/metrics.md]
usage:
  source: log
  seconds: 2255
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 51
      output: 238
      cache_read: 2771583
      cache_write: 101107
      cost: 1.1491
---
# T-4055 Record in an ADR the usage.subagents field and describe it in work-hierarchy.md and metrics.md

## Work

Write an ADR with `flai adr new`, refining ADR-0116 and ADR-0105, which added `usage.turns` and `usage.empty_wakes` the same way. It records:

- When flai measures a story's usage from its agents' logs, it reads each Agent or Task call's `subagent_type` and records the story's sub-agent runs per type in `usage.subagents`: one entry per type, in name order, each with `type`, `runs` (the calls that started one), `calls` (the sub-agent's model calls, by message ID, as `parent_tool_use_id` attributes them today), and `cost` (USD, priced as the story's own calls are, estimated where they are).
- A call with no `subagent_type` counts as `general-purpose`, Claude Code's default.
- A measurement replaces the list. A task carries none. An epic's usage sums its stories' entries by type. Stories measured before the release carry none until they are measured again.
- The host read `usage.subagents`, which answers the dashboard the stories whose usage names a type, newest first by the story's last transition (T-4057 builds it).

Then describe the field in `design/system/work-hierarchy.md`, in the `usage:` front-matter block beside `empty_wakes` and `turns`, and in `design/system/metrics.md`, in a section of its own under `## Usage`, linking the ADR.

The file's number is predicted after S-0950's ADR-0368 and S-0957's 0369; use the number `flai adr new` gives and rename the touch with `flai touches`. It waits for no task: the code and the host read build to the shape it records.

## Done when

The ADR is accepted and listed in `design/adrs/README.md`, both design documents describe `usage.subagents` and link the ADR, and `flai check --strict` and the markdown lint pass on them.

## Notes
