---
id: ADR-0370
title: "A story's usage records its sub-agent runs per subagent_type, with their calls and cost"
status: accepted
date: 2026-12-12
supersedes: []
superseded_by: []
---

# ADR-0370 A story's usage records its sub-agent runs per subagent_type, with their calls and cost

## Context

The dashboard's Explorer and Verifier pages ([S-0950](../system/flaiover-dashboard.md#the-story-agents-pages-s-0950)) are to list the stories whose agents handed work to that sub-agent. Nothing records it. A story's `usage` holds what its agents spent per model, its empty wakes, and its turns, which flai serve measures from the stream-json logs of the agents it started for the story ([ADR-0051](0051-work-items-record-the-tokens-and-cost-their-agents-spent-measured-from-the.md), [ADR-0105](0105-a-story-s-empty-wakes-the-wait-for-events-calls-of-its-agents-that-timed-out.md), [ADR-0116](0116-when-flai-measures-a-story-s-usage-from-its-logs-it-classifies-each-turn-of-the.md)). The Claude Code usage reader takes an `Agent` call's description and prompt, which give a sub-agent's calls to a task ([ADR-0071](0071-a-task-s-usage-is-the-calls-of-the-sub-agents-started-for-it-and-an-even-share.md)), but not its `subagent_type`, which names the agent it started.

The questions are what a run is, what is recorded of it, where it is kept, and how the dashboard reads it.

## Decision

**When flai measures a story's usage from its agents' logs, it records the story's sub-agent runs per `subagent_type` in the story's usage as `subagents`, each type with its runs, calls, cost, and newest run; the host API answers the stories whose usage names a type, and the Explorer and Verifier pages list them.**

1. **A run** is one `Agent` tool call, or one `Task` tool call as older Claude Code names it, in the story's agents' logs. Its type is the call's `subagent_type` input, or `general-purpose` when the call names none, as that is Claude Code's default.
2. **`usage.subagents`** is a list under a story's `usage`, ordered by `type`, and omitted when empty. Each entry has:
   1. `type`: the runs' type.
   2. `runs`: the number of runs of that type.
   3. `calls`: the model calls in events whose `parent_tool_use_id` is the tool_use ID of one of those runs, each assistant message counted once by its message ID.
   4. `cost`: those calls' share of their session's cost, in US dollars, apportioned by weight, input plus cache tokens, as ADR-0071 apportions a session to tasks.
   5. `last`: the UTC time, RFC 3339 as `YYYY-MM-DDTHH:MM:SSZ`, of the newest run's tool_use event.
3. **Measured with the rest of the usage.** flai serve measures it when it measures a story from its agents' logs (`serve.Measure`, `usage.Read`, `Record.Total`), and a measurement replaces the list, as it replaces `turns` and `empty_wakes`. Only `claude-code` logs carry it. A task carries none, since the runs are the story's, as ADR-0105 and ADR-0116 say of wakes and turns. An epic's usage summed from its stories (`source: sum`) carries their entries summed per type: runs, calls, and cost added, and `last` the newest. Stories measured before the release carry none until they are measured again, as `flai serve agent usage --all --write` does.
4. **A front matter field.** `subagents` is listed under `item.usage` in `flai/internal/workitem/front-matter-fields.txt`, so the release that carries it raises `flai.minimum`, as `empty_wakes` and `turns` did.
5. **The host API's read `usage.subagents`** takes `{type}` and answers `{type, stories: [{id, title, status, runs, calls, cost, last}]}`: every story, archived ones included, whose usage names that type, newest first by `last`, ties by ID descending. It is a read under no host action. The Explorer page lists the stories whose usage names `explorer`, and the Verifier page those that name `verifier`, newest first.

## Consequences

- The Explorer and Verifier pages show which stories used their agent, how often, and at what cost, once the release is installed and the stories are measured again.
- A run's cost is apportioned, not reported, so it is an estimate, as a task's share is under ADR-0071.
- A type is whatever the call names, so a project's own agents are recorded under their names beside `explorer` and `verifier`, and a call that names none counts as `general-purpose`.
- `flai stats` and the usage line of `flai show` do not report `subagents`: no criterion asks for it, and the scope is cut on purpose. The dashboard reads it through `usage.subagents` alone.
- `design/system/metrics.md` and `design/system/work-hierarchy.md` define the values.

## Alternatives considered

- **The host read reads the logs itself.** ADR-0105 rejected it: the logs are the host's, reading them is slow, and another clone has none.
- **Count runs per task.** A run's description names its task, as ADR-0071 uses, but the pages list stories, and a task carries no turns or wakes either.
- **Record each run's description too.** It is free text and unbounded, and the pages need only the counts.
