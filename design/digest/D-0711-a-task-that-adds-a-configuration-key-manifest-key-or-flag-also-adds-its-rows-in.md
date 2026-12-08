---
id: D-0711
title: A task that adds a configuration key, manifest key, or flag also adds its rows in docs/operators/settings.md and regenerates docs/users/flai-reference.md, since TestSettingsIndex and TestReferenceIsCurrent fail that task's close without them
kind: decision
sources: [S-0885, T-3746]
topics: [planning, configuration, docs, go]
paths: [docs/operators/settings.md, docs/users/flai-reference.md]
date: 2026-12-08
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0711 A task that adds a configuration key, manifest key, or flag also adds its rows in docs/operators/settings.md and regenerates docs/users/flai-reference.md, since TestSettingsIndex and TestReferenceIsCurrent fail that task's close without them

S-0885's agent, reviewing the planner's tasks, moved the settings-index rows and the regenerated command reference into T-3746, the task that added the new host key `checks.projects`, the manifest key `checks_timeout_minutes`, and the `--project` flag of `flai serve checks`. The planner had left them to T-3749, the task that writes the docs' prose.

From S-0885's narrative (`wip/archive/agents/S-0885.md`, Decisions):

```text
Reviewed the planner's tasks: moved the one-project resolver and `show` into
T-3746 so the views and callers in layer 2 both read it; T-3746 also adds the
settings-index rows and regenerates flai-reference.md, since TestSettingsIndex
and TestReferenceIsCurrent fail on a new key or flag without them; T-3749
writes the prose.
```

The reason: each task closes with `flai task done`, whose `flai test` runs the `settings-index` tier when the paths select it, and the Go tests of `flai/cmd`. A task that adds a key or a flag without its row, or without the regenerated reference (`make flai-reference`), fails its own close. The documentation convention asks for the rows in the same story; this places them in the same task. The prose that explains the setting can still wait for a later docs task.

Sources: S-0885, T-3746.
