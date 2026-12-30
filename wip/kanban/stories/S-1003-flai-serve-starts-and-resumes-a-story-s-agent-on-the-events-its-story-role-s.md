---
id: S-1003
type: story
nature: feature
title: flai serve starts and resumes a story's agent on the events its story role's trigger names, with the role's auto_restarts under the manifest's
status: backlog
parent: E-0040
owner: alex
created: 2026-12-17T21:09:27Z
updated: 2026-12-30T06:28:20Z
transitions: []
tags: [cli, template, dashboard]
topics: [cli, template, go, dashboard]
touches: [flai/internal/roles/story.go, flai/internal/roles/story_test.go, flai/internal/roles/conditions.go, flai/internal/roles/conditions_test.go, flai/internal/check/roles_test.go, flai/internal/roles/baseline/story.md, template/root/design/workflows/roles/story.md, design/workflows/roles/story.md, flai/internal/serve/agents.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/agents_activity.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_test.go, flai/internal/serve/agents_trigger_test.go, flai/internal/manifest/manifest.go, flai/internal/manifest/manifest_test.go, flai/cmd/serve_agent.go, flai/internal/hostapi/hostapi.go, flai/internal/hostapi/hostapi_test.go, flai/internal/manifest/settings.go, flaiover/src/lib/storyagents.ts, flaiover/src/lib/storyagents.test.ts, flaiover/src/lib/components/StoryAgentsPage.svelte, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, design/system/strategic-agents.md, design/system/project-manifest.md, docs/operators/settings.md, template/CHANGELOG.md, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go, design/system/flai-cli.md, flaiover/src/lib/components/StoryAgentsPage.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md, docs/users/flai.md, docs/operators/index.md]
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
      seconds: 1483
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 138
          output: 39969
          cache_read: 6181541
          cache_write: 186252
          cost: 3.5262
        - model: claude-opus-5-6
          input: 48
          output: 30025
          cache_read: 4141318
          cache_write: 215912
          cost: 3.1563
    - kind: orchestrator
      seconds: 234
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 61
          output: 388
          cache_read: 1986020
          cache_write: 411342
          cost: 0.8804
        - model: claude-opus-5-6
          input: 26
          output: 167
          cache_read: 1134384
          cache_write: 229696
          cost: 1.7259
        - model: claude-sonnet-5-5
          input: 0
          output: 4
          cache_read: 4271
          cache_write: 3453
          cost: 0.0065
forecast:
  duration: 1h29m
  delivery: 2026-12-30T16:38:00Z
  basis: "Its own forecast of 1h29m; 16th in the pull order with an in-progress limit of 4, behind S-1014, S-1048, S-1086, S-1087, S-1088, S-0241, S-1049, S-1050, S-1051, S-1052, S-1053, S-1054, S-1055, S-0997, S-0998, S-0999, S-1000, S-1001 and S-1002."
  by: flai
  at: 2026-12-30T06:28:20Z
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
- T-4653 wait_for_events tells a story's agent to end only for what its role's trigger starts it again on

## Notes

- The launcher is `launcher.start` and `startOf` in `flai/internal/serve/agents_start.go`; the pull is `look` in `agents_launch.go`; a thread answered or a message is `resume` in `agents_restart.go` with detection in `agents_activity.go`; send backs are `startSentBack`, `startKlusterSentBack`, `startQueueSentBack`, and `startAcceptSentBack`; a restart with work left is `restartEnded`; the usage-limit retry is `afterLimit`.
- `auto_restarts` is read through `withProjectRestarts` in `agents_restart.go` from `Manifest.AutoRestarts()` in `flai/internal/manifest/manifest.go`, over `config.DefaultAutoRestarts`.
- A strategic role's triggers are judged by `Trigger.Holds` in `flai/internal/roles/conditions.go`; the story role's vocabulary is its own, as the ADR names it.

### Planning

Revisited on 2026-12-29 by planner-S-1003, against main at `ba366f8ac`, after planner-E-0040's pass of the same day. The operator finalized this story on 2026-12-23, so its goal and criteria are as they stood. The five tasks and `after` stand. This pass adds T-4653 and eight touches.

- Found on this pass:
  - **An agent could end and never start again.** `endWhy` in `flai/internal/mcpserver/server.go` tells a story's agent to end on an open question or an awaited reply, since `flai serve` starts it again on the answer. With that entry left out of the trigger it would not. T-4653 keeps the hold there.
  - **The shipped file would hide the host's restart limit.** The template ships `story.md` with `auto_restarts: 2` (criterion 2). Under the order this plan assumed until now, the project's `story.md` over the host, every upgraded project would drop its host's value to 2, against criterion 5. See the order below.
  - **Four paths T-4252 did not name**, now in its Notes: the answer to a story that waits in ready, the block `resume` lifts before the start, the send back that moves a story with no agent to start, and the thread opened when restarts are off.
- Touches, all files, no folder:
  - `flai/internal/roles/story.go`, `story_test.go`, `conditions.go`, `conditions_test.go`: layout. The story role's trigger vocabulary and its judge.
  - `flai/internal/check/roles_test.go`: layout (criterion 1). `flai check` reports `roles.file` through `check_roles.go`, which S-0998 wires to the story role's parse, so only its test changes here.
  - `flai/internal/roles/baseline/story.md` and its template and repository copies: design (criterion 2).
  - `flai/internal/serve/agents_launch.go`, `agents_restart.go`, `agents_restart_test.go`, `agents_activity.go`, `agents_start.go`: layout. Each start and resume path. The validating lane's `laneSentBack` in `lane_land.go` starts no agent itself: it goes through `startAcceptSentBack`.
  - `flai/internal/serve/agents.go`, `agents_test.go`: layout. `AgentConfig.AutoRestartsFrom` lists the sources, and `agents_test.go` tests them.
  - `flai/internal/serve/agents_trigger_test.go`: layout, a new file for criteria 3 and 4.
  - `flai/internal/manifest/manifest.go`, `manifest_test.go`, `flai/cmd/serve_agent.go`: layout. `ResolveRestartLimit`, its sources, and its callers.
  - `flai/internal/hostapi/hostapi.go`, `hostapi_test.go`: layout. `Host.restartLimit` gives `project.info`'s `agent_restarts`, which must report what the launcher uses. T-4252 touches `hostapi.go` too, since it calls `ResolveRestartLimit`.
  - `flai/internal/manifest/settings.go`: layout. The `Meaning` of `agent.auto_restarts` states the order.
  - `flaiover/src/lib/storyagents.ts`, `storyagents.test.ts`, `flaiover/src/lib/components/StoryAgentsPage.svelte`: layout. They accept only `project`, `host`, and `default` as the source.
  - `design/workflows/roles/README.md` and its template copy, `design/system/strategic-agents.md`, `docs/operators/settings.md`: design and docs (criterion 6).
  - `design/system/project-manifest.md`: design. It lists the limit's levels in order.
  - `template/CHANGELOG.md`: co-change. The template's `story.md` changes.
  - Added on this pass: `flai/internal/mcpserver/server.go` and `server_test.go` (layout) and `design/system/flai-cli.md` (design, 29% co-change), for T-4653; `StoryAgentsPage.svelte.test.ts` (layout), the page's test; `design/system/flaiover-dashboard.md` and `docs/users/flaiover.md` (8% co-change each), which name the page's three sources; `docs/users/flai.md` (33%) and `docs/operators/index.md` (13%), which state the limit's order without the role.
  - Left out from `flai touches suggest`: `docs/users/flai-reference.md` (24%), since no command, flag, key, or kind changes and it does not hold the tool descriptions; `design/system/workflow.md` (8%), whose rules stay true on the baseline; the work-management and strategic conventions (6% to 8%), which S-1006 changes; the harness (7%), whose prompts S-0998 renders; `flai/cmd/serve_actions.go`, `flai/internal/hostapi/writes.go`, and their tests (5% to 7%), which write no restart limit; `flai/internal/manifest/settings_test.go` (4%), since the key and its kind stay.
- `after`: S-0998. This story adds `trigger` and `auto_restarts` to the story role file and parser S-0998 writes (`flai/internal/roles/story.go`, `baseline/story.md`), and reads the story role through the loader S-0998 gives it, not through `roles.Load`. S-0997's ADR, which names the trigger vocabulary, comes before S-0998 through S-0998's own `after`.
- The restart limit's order, recommended on TH-1535 and S-0997's ADR's to decide: the manifest's `agent.auto_restarts`; the project's `story.md` where its value differs from the baseline's; the host's; the baseline's 2. The host's value then stays the fallback after an upgrade, and a project that edits its file is heard. The other way is the role's value under the host's.
- Three starts came after the epic was written: `startOnReplies` (ADR-0407 §3), `startReplySentBack` (S-1061), and `startRebaseStopped` (ADR-0401 §3). S-0997's ADR says which trigger entry each falls under.
- The usage-limit retry (`afterLimit`) and the operator's start, restart, and Retry are no trigger entries and stay ungated: the first spends no restart, and the others are the operator's word.
- The open branches S-1067, S-1071, S-1073, and S-1078 add no start of a story's agent. S-1067 and S-1071 change files this story touches.
- Tasks, in four layers: T-4250 (the vocabulary); T-4251 (the baseline entries it validates); T-4252 (the launcher and the restart limit) beside T-4653 (the wait), which share no file; T-4253 (the documents, after both) beside T-4269 (`project.info`, the settings catalog, and the dashboard), which share no file.
- Forecast 1h29m, as `flai forecast` gives it for size 45 (118 s per unit over 197 done feature stories in the large band). It was 1h25m, of which 12m was added by hand for the three newer start paths. That addition is dropped: five of the eight new touches are a page's test and passages in guides, which take less than a unit each.
- Delivery 2026-12-30T06:02Z is flai's playout, 9th in the pull order. It counts no wait for the operator.
- Cost of delay: no value yet. `flai cod S-1003` finds no inputs on the story or on E-0040. TH-1527 has asked the operator for them on the epic since 2026-12-17, with `time_lost_per_cycle: 10h` recommended. Once they are set, this story's value is its share of E-0040's by forecast.
