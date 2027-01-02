---
id: S-1003
type: story
nature: feature
title: flai serve starts and resumes a story's agent on the events its story role's trigger names, with the role's auto_restarts under the manifest's
status: backlog
parent: E-0040
owner: alex
created: 2026-12-17T21:09:27Z
updated: 2027-01-02T11:01:45Z
transitions: []
tags: [cli, template, dashboard]
topics: [cli, template, go, dashboard]
touches: [flai/internal/roles/story.go, flai/internal/roles/story_test.go, flai/internal/roles/conditions.go, flai/internal/roles/conditions_test.go, flai/internal/check/roles_test.go, flai/internal/roles/baseline/story.md, template/root/design/workflows/roles/story.md, design/workflows/roles/story.md, flai/internal/serve/agents.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/agents_activity.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_test.go, flai/internal/serve/agents_trigger_test.go, flai/internal/manifest/manifest.go, flai/internal/manifest/manifest_test.go, flai/cmd/serve_agent.go, flai/internal/hostapi/hostapi.go, flai/internal/hostapi/hostapi_test.go, flai/internal/manifest/settings.go, flaiover/src/lib/storyagents.ts, flaiover/src/lib/storyagents.test.ts, flaiover/src/lib/components/StoryAgentsPage.svelte, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, design/system/strategic-agents.md, design/system/project-manifest.md, docs/operators/settings.md, template/CHANGELOG.md, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go, design/system/flai-cli.md, flaiover/src/lib/components/StoryAgentsPage.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md, docs/users/flai.md, docs/operators/index.md, docs/users/flai-reference.md, docs/operators/runbooks/migrate.md, flai/internal/workitem/front-matter-fields.txt, flai/internal/serve/sendback_record.go, flai/internal/serve/sendback_record_test.go]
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
      seconds: 1766
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 138
          output: 39969
          cache_read: 6181541
          cache_write: 186252
          cost: 3.5262
        - model: claude-opus-5-6
          input: 88
          output: 57464
          cache_read: 7188906
          cache_write: 418874
          cost: 5.9385
    - kind: orchestrator
      seconds: 362
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 61
          output: 388
          cache_read: 1986020
          cache_write: 411342
          cost: 0.8804
        - model: claude-opus-5-6
          input: 62
          output: 368
          cache_read: 2682104
          cache_write: 489582
          cost: 4.045
        - model: claude-sonnet-5-5
          input: 0
          output: 4
          cache_read: 4271
          cache_write: 3453
          cost: 0.0065
cost_of_delay:
  value: 145.59
  by: planner-E-0040
  at: 2027-01-02T09:12:52Z
forecast:
  duration: 1h39m
  delivery: 2027-01-02T23:59:00Z
  basis: "Its own forecast of 1h39m; 16th in the pull order with an in-progress limit of 2, behind S-1115, S-1240, S-1152, S-0997, S-1148, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001 and S-1002."
  by: flai
  at: 2027-01-02T11:01:45Z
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

Revisited on 2027-01-02 by planner-E-0040, against main at `f26ff7b8f`, once the epic had its cost of delay input (TH-1527). The value is new, three touches are added, and the forecast goes up to 1h39m. The six tasks, their layers, and the `after` stand.

- **A start path the plan lacked.** `startRecordSentBack` starts the agent of a story sent back with no thread (ADR-0432). `flai/internal/serve/sendback_record.go` and `sendback_record_test.go` joined the touches, from layout, and T-4252 gates the path on the entry of the send back.
- **No other new start needs an entry**: a decision of the delegate and an act that is done follow the path they take, and a dated block ends in the pull (ADR-0418, ADR-0433, ADR-0436).
- `flai/internal/workitem/front-matter-fields.txt` joined the touches, from design (ADR-0427), for `trigger` and `auto_restarts` (T-4250, TH-1536).

Revisited on 2026-12-31 by planner-S-1003, against main at `342f203e4`, after TH-1535 confirmed the two answers of 2026-12-29. The operator finalized this story on 2026-12-23, so its goal and criteria are as they stood. The six tasks, their layers, and `after` stand. This pass adds two touches and changes no title.

- Done as TH-1535 confirmed:
  - **T-4252's Work** has the restart limit's order below, "as S-0997's ADR settles it", and the paths that stood in its Notes.
  - **T-4224's Notes** recommend that order to S-0997's ADR with its alternative, and say that the ADR refines ADR-0368 too.
  - **T-4252, T-4653, and T-4269** read one copy of `story.md`, the one S-0997's ADR names. T-4224 recommends the main branch's, read with git (TH-1534).
- Found on this pass, each in the Notes of the task it falls to:
  - **One wait can hide another** (T-4252). `answered` gives a thread's answer before a conversation's. With the thread entry left out, a message to the story would then never start its agent.
  - **A button that would do nothing** (T-4252). With restarts left out of the trigger, the thread at the limit would still offer **Allow n restarts**, which sets the manifest's value and restarts nothing.
  - **The awaiting block closes before any start** (T-4252, ADR-0410 §3). S-1067 took `unblockAsked` out of `resume`, so the earlier note on it is gone.
  - **Two more texts state the order without the role**: the help of `flai serve agent set`, from which `docs/users/flai-reference.md` is generated (T-4252), and the migrate runbook (T-4253).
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
  - `flai/internal/mcpserver/server.go`, `server_test.go`: layout, for T-4653. `endWhy` tells a story's agent to end because `flai serve` starts it again.
  - `flaiover/src/lib/storyagents.ts`, `storyagents.test.ts`, `flaiover/src/lib/components/StoryAgentsPage.svelte`, `StoryAgentsPage.svelte.test.ts`: layout. They accept only `project`, `host`, and `default` as the source.
  - `design/workflows/roles/README.md` and its template copy, `design/system/strategic-agents.md`, `docs/operators/settings.md`: design and docs (criterion 6).
  - `design/system/project-manifest.md`: design. It lists the limit's levels in order.
  - `design/system/flai-cli.md`: design and co-change. The `flai mcp` row (T-4653), then the actions of the thread at the limit (T-4253, new to that task on this pass).
  - `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`: co-change. They name the page's three sources.
  - `docs/users/flai.md`, `docs/operators/index.md`: co-change. They state the limit's order without the role.
  - `template/CHANGELOG.md`: co-change. The template's `story.md` changes.
  - Added on this pass: `docs/users/flai-reference.md` (co-change, 17%), left out before in error, since the help it is generated from changes; and `docs/operators/runbooks/migrate.md` (docs), found by searching for texts that cite ADR-0368.
  - Left out from `flai touches suggest`: `design/system/workflow.md` (10%), whose rules stay true on the baseline; `design/adrs/README.md` (7%), since S-0997 writes the ADR; the work-management and strategic conventions (3% to 5%), which S-1006 changes; the harness (4%), whose prompts S-0998 renders; `flai/internal/mcpserver/folder.go` (5%), `flai/cmd/serve_actions.go`, `flai/internal/hostapi/writes.go`, and their tests (3% to 4%), which hold neither the wait nor the restart limit.
- `after`: S-0998. This story adds `trigger` and `auto_restarts` to the story role file and parser S-0998 writes (`flai/internal/roles/story.go`, `baseline/story.md`), and reads the story role through the loader S-0998 gives it, not through `roles.Load`. S-0997's ADR, which names the trigger vocabulary, comes before S-0998 through S-0998's own `after`.
- The restart limit's order, recommended to S-0997's ADR, which settles it with the operator: the manifest's `agent.auto_restarts`; the project's `story.md` where its value differs from the baseline's; the host's; the baseline's 2. The host's value then stays the fallback after an upgrade, as criterion 5 and ADR-0368 ask, and a project that edits its file is heard. One limit: a project that wants exactly 2 over its host's value sets it in the manifest. The other way is the role's value under the host's.
- Three starts came after the epic was written: `startOnReplies` (ADR-0407 §3), `startReplySentBack` (S-1061), and `startRebaseStopped` (ADR-0401 §3). S-0997's ADR says which trigger entry each falls under. S-1130 added a fourth, above.
- The usage-limit retry (`afterLimit`) and the operator's start, restart, and Retry are no trigger entries and stay ungated: the first spends no restart, and the others are the operator's word. A start made again once its image job or the MCP server is ready (`storyAgain`) passed the gate already.
- Tasks, in four layers: T-4250 (the vocabulary); T-4251 (the baseline entries it validates); T-4252 (the launcher and the restart limit) beside T-4653 (the wait), which share no file; T-4253 (the documents, after both) beside T-4269 (`project.info`, the settings catalog, and the dashboard), which share no file.
- Forecast 1h39m, as `flai forecast` gives it for size 50 (118 s per unit over 197 done feature stories in the large band). It was 1h33m before the three touches. It stands with no addition by hand.
- Delivery 2027-01-02T20:15Z is the playout of flai. It counts no wait for the operator.
- Cost of delay 145.59 USD a week: its 1h39m of the 17h forecast over the eleven open stories, of the 1500 USD a week E-0040 costs (`time_lost_per_cycle: 10h`, decided on TH-1527).
