---
id: D-0711
title: A task that adds a configuration key, manifest key, or flag also adds its rows in docs/operators/settings.md and regenerates docs/users/flai-reference.md, since TestSettingsIndex and TestReferenceIsCurrent fail that task's close without them
kind: decision
sources: [S-0885, T-3746, S-0896, T-3810, S-0943, T-3985, T-3986, S-0946, T-4001, S-0957, T-4053, S-0973, T-4117, I-0498, S-0979, S-1031, T-4385, S-1064, T-4530]
topics: [planning, configuration, docs, go]
paths: [docs/operators/settings.md, docs/users/flai-reference.md, flai/cmd/settings_doc_test.go]
date: 2026-12-08
status: active
absorbed_by: ""
asked_again: []
cited: [S-0943, S-0945, S-0946, S-0953, S-0957, S-0973, T-3995, T-3997, T-4028, T-4035, T-4323, T-4438]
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

A change to a command's help text alone needs the regenerated reference too. S-0896's T-3810 changed the help of `flai kluster deployments` and made `docs/users/flai-reference.md` stale. From S-0896's Decisions (`wip/archive/agents/S-0896.md`):

```text
T-3810's help-text change made docs/users/flai-reference.md stale (TestReferenceIsCurrent). I regenerated it with make flai-reference and added it to T-3810's touches, since the generated reference follows the command help it changed.
```

So the task that changes a flag, a key, or a command's help regenerates the reference and names `docs/users/flai-reference.md` in its touches.

`make flai-reference` regenerates the flag index in `docs/operators/settings.md` as well as the command reference, so a task that adds a flag names both files in its touches. S-0943's agent placed the settings-index rows for the new host keys `type` and `enabled` in T-3985 and the regenerated reference for the new flags of `flai serve agent harness` in T-3986, citing this entry. From S-0943's Decisions (`wip/archive/agents/S-0943.md`):

```text
T-3986's make flai-reference also regenerated the flag index in docs/operators/settings.md; added it to T-3986's touches so it committed with the flags.
```

S-0946 placed it from the start, citing this entry: T-4001, which added `flai serve agent harness test` and its `--json` flag, regenerated both files. From S-0946's Decisions (`wip/archive/agents/S-0946.md`):

```text
T-4001 also regenerates docs/users/flai-reference.md and the flag index in docs/operators/settings.md, since TestReferenceIsCurrent fails its close without them (D-0711); T-4003 no longer touches flai-reference.md.
```

S-0957 placed it the same way, citing this entry: T-4053, the task that added `flai migrate settings` and its `--dry-run` flag, carried the settings-index rows and the regenerated reference. From S-0957's Decisions (`wip/archive/agents/S-0957.md`):

```text
Settings-index rows and the regenerated reference go with T-4053, the task that adds the command's flags (D-0711).
```

S-0973 did the same for a manifest key, citing this entry: T-4117, the task that added `roles.assistant.permissions.import_projects`, carried the settings-index row and the regenerated reference, and T-4120 wrote the prose (`wip/archive/agents/S-0973.md`, Decisions).

A task that has flai or flaiover read a new environment variable adds its row under § Environment variables of `docs/operators/settings.md` too. S-0978 had flai guard read `CLAUDE_PROJECT_DIR` with no row, and since `TestSettingsIndexIsComplete` skipped under `-short`, only the close-out's integration tier found it, after 11m36s (I-0498). S-0979 made that test run under `-short` and put the `settings-index` tier before `go-test`, so `flai test` now names the variable in about 2 s, at the task's close (`design/system/devex.md`). The tier is selected by every Go source that is no test, not by a list of packages, from S-0979's Decisions (`wip/archive/agents/S-0979.md`):

```text
`settings-index` is selected by `flai/**/*.go`, less the test files, not by a list of the packages `flai/cmd` does not import: it costs about 2s a run, and a list would go stale with each new such package.
```

S-1031 met it again for help text alone: T-4385 changed the help of `flai thread show` and `flai hostapi`. From its narrative (`wip/archive/agents/S-1031.md`, Decisions):

```text
flai-reference.md is generated, so T-4385 changed the help of flai thread show and flai hostapi and regenerated it with scripts/flai-reference.sh.
```

S-1064 did the same: T-4530, the task that added the evidence flags of `flai criteria tick`, took the regenerated `docs/users/flai-reference.md` and the flag index in `docs/operators/settings.md` into its touches (`wip/archive/agents/S-1064.md`, Decisions).

Sources: S-0885, T-3746, S-0896, T-3810, S-0943, T-3985, T-3986, S-0946, T-4001, S-0957, T-4053, S-0973, T-4117, I-0498, S-0979, S-1031, T-4385, S-1064, T-4530.
