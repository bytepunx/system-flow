---
id: S-1003
type: story
nature: feature
title: flai serve starts and resumes a story's agent on the events its story role's trigger names, with the role's auto_restarts under the manifest's
status: backlog
parent: E-0040
owner: alex
created: 2026-12-17T21:09:27Z
updated: 2026-12-23T01:31:33Z
transitions: []
tags: [cli, template, dashboard]
topics: [cli, template, go, dashboard]
touches: [flai/internal/roles/story.go, flai/internal/roles/story_test.go, flai/internal/roles/conditions.go, flai/internal/roles/conditions_test.go, flai/internal/check/roles_test.go, flai/internal/roles/baseline/story.md, template/root/design/workflows/roles/story.md, design/workflows/roles/story.md, flai/internal/serve/agents.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/agents_activity.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_test.go, flai/internal/serve/agents_trigger_test.go, flai/internal/manifest/manifest.go, flai/internal/manifest/manifest_test.go, flai/cmd/serve_agent.go, flai/internal/hostapi/hostapi.go, flai/internal/hostapi/hostapi_test.go, flai/internal/manifest/settings.go, flaiover/src/lib/storyagents.ts, flaiover/src/lib/storyagents.test.ts, flaiover/src/lib/components/StoryAgentsPage.svelte, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, design/system/strategic-agents.md, design/system/project-manifest.md, docs/operators/settings.md, template/CHANGELOG.md]
after: [S-0998]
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
      seconds: 1125
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 138
          output: 39969
          cache_read: 6181541
          cache_write: 186252
          cost: 3.5262
    - kind: orchestrator
      seconds: 111
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 61
          output: 388
          cache_read: 1986020
          cache_write: 411342
          cost: 0.8804
        - model: claude-sonnet-5-5
          input: 0
          output: 4
          cache_read: 4271
          cache_write: 3453
          cost: 0.0065
forecast:
  duration: 1h13m
  delivery: 2026-12-23T14:24:00Z
  basis: "flai forecast's 1h13m for size 37 (118 s per unit over 195 done feature stories), kept: five start paths gain a gate and a test, and the restart limit gains a level read by project.info and the dashboard; delivery is flai's playout, 10th in the pull order."
  by: planner-S-1003
  at: 2026-12-23T01:31:33Z
finalized:
  by: alex
  at: 2026-12-23T00:39:53Z
---
# S-1003 flai serve starts and resumes a story's agent on the events its story role's trigger names, with the role's auto_restarts under the manifest's

## Goal

When `flai serve` starts or resumes a story's agent is data. The story role's `trigger` names the events, from a vocabulary flai implements: the pull, a thread answered, a message from another story, a send back, and a restart with work left. Its `auto_restarts` gives the default, with the manifest's `agent.auto_restarts` over it. A project changes when its story agents start by editing its `story.md`.

## Acceptance criteria

- [ ] `flai/internal/roles` validates the story role's `trigger` against the vocabulary the ADR names and its `auto_restarts`, and `flai check` reports `roles.file` for an unknown entry
- [ ] The baseline `story.md` names today's triggers and today's default of 2 restarts
- [ ] `flai serve`'s story launcher starts or resumes a story's agent only on the entries the project's story role names, else the baseline's; a test of each entry shows the baseline behaves as today
- [ ] A test with a project's `story.md` that leaves out an entry, such as `message`, shows `flai serve` does not resume the agent on it
- [ ] `agent.auto_restarts` in the manifest wins over the role's, and the host's value stays the fallback (ADR-0368); a test covers each level
- [ ] `design/workflows/roles/README.md` has a section `## When the story's agent starts`, `design/system/strategic-agents.md` § Role files names the story role's triggers, and `docs/operators/settings.md` names the role's `auto_restarts` beside `agent.auto_restarts`

## Tasks
- T-4250 The roles package validates the story role's trigger vocabulary and its auto_restarts
- T-4251 The baseline story.md names today's triggers and today's two automatic restarts
- T-4252 flai serve's story launcher starts and resumes a story's agent on its role's triggers, with auto_restarts from the manifest over the role
- T-4253 The roles README, strategic-agents.md, and the settings index say when the story's agent starts and where auto_restarts comes from
- T-4269 project.info, the settings catalog, and the dashboard's Story agent page name the story role as a source of the restart limit

## Notes

- The launcher is `launcher.start` and `startOf` in `flai/internal/serve/agents_start.go`; the pull is `look` in `agents_launch.go`; a thread answered or a message is `resume` in `agents_restart.go` with detection in `agents_activity.go`; send backs are `startSentBack`, `startKlusterSentBack`, `startQueueSentBack`, and `startAcceptSentBack`; a restart with work left is `restartEnded`; the usage-limit retry is `afterLimit`.
- `auto_restarts` is read through `withProjectRestarts` in `agents_restart.go` from `Manifest.AutoRestarts()` in `flai/internal/manifest/manifest.go`, over `config.DefaultAutoRestarts`.
- A strategic role's triggers are judged by `Trigger.Holds` in `flai/internal/roles/conditions.go`; the story role's vocabulary is its own, as the ADR names it.

### Planning

Re-planned by planner-S-1003 over planner-E-0040's plan, and revisited on 2026-12-23: the touches, the tasks, and `after` stand.

- Touches, all files, no folder:
  - `flai/internal/roles/story.go`, `story_test.go`, `conditions.go`, `conditions_test.go`: layout. The story role's trigger vocabulary and its judge.
  - `flai/internal/check/roles_test.go`: layout (criterion 1). `flai check` reports `roles.file` through `check_roles.go`, which S-0998 wires to the story role's parse, so only its test changes here.
  - `baseline/story.md` and its template and repository copies: design (criterion 2).
  - `flai/internal/serve/agents_launch.go`, `agents_restart.go`, `agents_restart_test.go`, `agents_activity.go`, `agents_start.go`: layout. Each start and resume path. On the revisit, every send back still starts the agent from `agents_restart.go`: the validating lane's `laneSentBack` in `lane_land.go` (S-1012) only withdraws the approval and journals, and the agent starts through `startAcceptSentBack`. S-1018's merger changed these files but added no story agent path.
  - `flai/internal/serve/agents.go`, `agents_test.go`: layout. `AgentConfig.AutoRestartsFrom` lists the sources, and `agents_test.go` tests `withProjectRestarts` at the host's level.
  - `flai/internal/serve/agents_trigger_test.go`: layout, a new file for criteria 3 and 4, so the trigger tests do not grow `agents_test.go`.
  - `flai/internal/manifest/manifest.go`, `manifest_test.go`: layout. `ResolveRestartLimit` and its `RestartsFrom*` sources take the role's level.
  - `flai/cmd/serve_agent.go`: layout. It calls `ResolveRestartLimit` for the host's level, so a new parameter reaches it.
  - `flai/internal/hostapi/hostapi.go`, `hostapi_test.go`: layout. `Host.restartLimit` gives `project.info`'s `agent_restarts`, which must report what the launcher uses.
  - `flai/internal/manifest/settings.go`: layout (8% co-change). The `Meaning` of `agent.auto_restarts` says "unset, the host's agent.auto_restarts applies, else 2", which the role's level changes.
  - `flaiover/src/lib/storyagents.ts`, `storyagents.test.ts`, `flaiover/src/lib/components/StoryAgentsPage.svelte`: layout. They accept only `project`, `host`, and `default` as the source and drop any other, so a role's source would hide the limit on the Story agent page.
  - `design/workflows/roles/README.md` and its template copy, `design/system/strategic-agents.md`, `docs/operators/settings.md`: design and docs (criterion 6).
  - `design/system/project-manifest.md`: design (14% co-change). It lists `ResolveRestartLimit`'s levels in order.
  - `template/CHANGELOG.md`: co-change (15%). The template's `story.md` changes.
  - Left out from `flai touches suggest`: `flai/internal/manifest/settings_test.go` (5%), since the key and its kind do not change; `flai/cmd/serve_actions.go` and its test (7%); `flai/internal/hostapi/writes.go` and its test (5%), which write no restart limit; the harness (7%), whose prompts S-0998 renders; the user guide, `flai-cli.md`, and `flai-reference.md` (25% to 34%), since no command or flag changes and S-1007 writes the overview; `docs/operators/index.md` (13%) and `design/system/workflow.md` (8%), whose restart paragraphs name `agent.auto_restarts` and stay true; the strategic and work-management conventions (6% to 7%), which S-1006 changes.
- `after`: S-0998. This story adds `trigger` and `auto_restarts` to the story role file and parser S-0998 writes (`flai/internal/roles/story.go`, `baseline/story.md`), and reads the story role through the loader S-0998 gives it. S-0998 makes `roles.Load` set the story role aside from the strategic roles, so `flai serve` and `hostapi` read it from S-0998's story role loader, not from `roles.Load`. S-0997's ADR, which names the trigger vocabulary, comes before S-0998 through S-0998's own `after`.
- Assumed order of the restart limit, pending S-0997's ADR: the manifest's `agent.auto_restarts`, then the project's own `story.md`, then the host's, then the baseline's 2. The baseline is the default, so the host stays the fallback over it. If the ADR puts the role's value below the host's instead, T-4269's source reporting shrinks to the default's.
- The usage-limit retry (`afterLimit`) and the operator's start, restart, and Retry are not in the trigger vocabulary and stay ungated: the first spends no restart and the others are the operator's word.
- Tasks, in four layers: T-4250 (the vocabulary); T-4251 (the baseline entries it validates); T-4252 (the launcher and the restart limit); T-4253 (the documents) beside T-4269 (`project.info`, the settings catalog, and the dashboard), which share no file.
- Forecast 1h13m, as `flai forecast` gives it for size 37 (118 s per unit over 195 done feature stories in the large band). Kept: five start paths gain a gate each with a test, and the restart limit gains a level that reaches `project.info` and the dashboard. planner-E-0040's 49m counted 19 touches; the 12 added are the limit's other readers and the trigger test. The delivery is flai's playout today, 14:24, 10th in the pull order behind S-1014, S-1028, S-0241, and S-0997 to S-1002.
- Cost of delay: no value yet. `flai cod S-1003` still finds no inputs on the story or on E-0040. TH-1527 has asked the operator for them on the epic since 2026-12-17, with `time_lost_per_cycle: 10h` recommended. Once they are set, this story's value is its share of E-0040's by forecast.
