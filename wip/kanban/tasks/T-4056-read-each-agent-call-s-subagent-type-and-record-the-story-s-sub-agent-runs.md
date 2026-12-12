---
id: T-4056
type: task
nature: feature
title: Read each Agent call's subagent_type and record the story's sub-agent runs, calls, and cost per type in usage.subagents
status: backlog
parent: S-0958
owner: alex
created: 2026-12-12T00:30:43Z
updated: 2026-12-12T00:30:43Z
transitions: []
stream: S-0958
tags: [cli]
touches: [flai/internal/usage/claudecode.go, flai/internal/usage/claudecode_test.go, flai/internal/usage/event.go, flai/internal/usage/log.go, flai/internal/usage/log_test.go, flai/internal/usage/usage.go, flai/internal/usage/usage_test.go, flai/internal/usage/subagents.go, flai/internal/usage/subagents_test.go, flai/internal/workitem/usage.go, flai/internal/workitem/usage_test.go, flai/internal/serve/usage_test.go]
after: [T-4055]
---
# T-4056 Read each Agent call's subagent_type and record the story's sub-agent runs, calls, and cost per type in usage.subagents

## Work

Carry `subagent_type` from the log into the story's usage, to the shape T-4055's ADR records. It waits for T-4055, whose ADR fixes the field's name and entries.

- `flai/internal/usage/claudecode.go`: add `subagent_type` to `ccLine`'s tool input and copy it in `calls()` onto the `ToolCall` event, with a field for it on `Event` in `event.go`.
- `flai/internal/usage/log.go`: keep the type on the `start` record `addStart()` stores for an Agent or Task call, `general-purpose` when the call names none; count the runs per type, and the sub-agent's calls per type by `parent_tool_use_id`, as `addCall()` attributes them; price them with the record's rates and `estimate`, as `Total()` and `Tasks()` do; and set `u.Subagents` in `Total()` beside `u.Turns`.
- `flai/internal/usage/subagents.go`: the `Subagent` entry type, its merge by type for `Usage.Add`, its tidy (name order, empty entries dropped), and the parts `Clone`, `Same`, and `Tidy` in `usage.go` need.
- `flai/internal/workitem/usage.go`: write `subagents` in `usageBlock()`, as `turnsBlock()` writes `turns`, and validate it in `usageErrors()`.

`flai/internal/usage/claudecode_test.go` already holds lines with `"subagent_type":"verifier"`; extend those fixtures. `flai/internal/usage/testdata/` holds no Claude Code log, so build the logs inline, as the tests there do.

## Done when

Measuring a story whose log has explorer and verifier runs records one `usage.subagents` entry for each, with its runs, calls, and cost, and a story with none records no `subagents`; an epic sums its stories' entries; the front matter round-trips; and `flai test` passes on the changed paths.

## Notes
