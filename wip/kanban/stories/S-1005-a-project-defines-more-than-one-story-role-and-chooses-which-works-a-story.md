---
id: S-1005
type: story
nature: feature
title: A project defines more than one story role and chooses which works a story, shown in flai role list, item_get, and the dashboard
status: backlog
parent: E-0040
owner: alex
created: 2026-12-17T21:09:58Z
updated: 2026-12-30T06:28:20Z
transitions: []
tags: [cli, dashboard, template]
topics: [cli, dashboard, template, go]
touches: [flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/story.go, flai/internal/roles/story_test.go, flai/internal/check/check_roles.go, flai/internal/check/roles_test.go, flai/internal/manifest/manifest.go, flai/internal/manifest/manifest_test.go, flai/internal/workitem/item.go, flai/internal/workitem/create.go, flai/internal/workitem/front-matter-fields.txt, flai/internal/itemedit/itemedit.go, flai/cmd/edit.go, flai/cmd/edit_test.go, flai/internal/mcpserver/items_write.go, flai/internal/mcpserver/items_write_test.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/harness/adapters.go, flai/internal/serve/agents.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_trigger_test.go, flai/internal/guard/roles.go, flai/internal/guard/roles_test.go, flai/internal/taskdone/taskdone.go, flai/internal/taskdone/taskdone_test.go, flai/cmd/role.go, flai/cmd/role_test.go, flai/cmd/items.go, flai/cmd/show_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/folder.go, flai/internal/mcpserver/server_test.go, flai/internal/hostapi/hostapi.go, flai/internal/hostapi/hostapi_test.go, flaiover/src/lib/server/repo.ts, "flaiover/src/routes/items/[id]/+page.svelte", "flaiover/src/routes/items/[id]/item.svelte.test.ts", flaiover/src/lib/agent.ts, flaiover/src/lib/agent.test.ts, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, design/system/work-hierarchy.md, design/system/project-manifest.md, design/system/flai-cli.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/settings.md, template/CHANGELOG.md, flai/internal/serve/agents_launch.go, flai/internal/workitem/unknown.go, flai/internal/workitem/fields_test.go, flai/cmd/guard.go, flai/cmd/guard_test.go, flai/internal/workitem/kept.go]
after: [S-0999, S-1002, S-1003, S-1004]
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
      seconds: 932
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 118
          output: 35173
          cache_read: 4562276
          cache_write: 158774
          cost: 2.8865
        - model: claude-opus-5-6
          input: 56
          output: 28448
          cache_read: 5109381
          cache_write: 218951
          cost: 3.3427
    - kind: orchestrator
      seconds: 186
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 65
          output: 438
          cache_read: 2338337
          cache_write: 350312
          cost: 0.9894
        - model: claude-opus-5-6
          input: 22
          output: 140
          cache_read: 792788
          cache_write: 189559
          cost: 1.2085
        - model: claude-sonnet-5-5
          input: 0
          output: 4
          cache_read: 4271
          cache_write: 3453
          cost: 0.0065
forecast:
  duration: 1h45m
  delivery: 2026-12-30T21:06:00Z
  basis: "Its own forecast of 1h45m; 18th in the pull order with an in-progress limit of 4, behind S-1014, S-1048, S-1086, S-1087, S-1088, S-0241, S-1049, S-1050, S-1051, S-1052, S-1053, S-1054, S-1055, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003 and S-1004."
  by: flai
  at: 2026-12-30T06:28:20Z
finalized:
  by: alex
  at: 2026-12-23T00:39:47Z
---
# S-1005 A project defines more than one story role and chooses which works a story, shown in flai role list, item_get, and the dashboard

## Goal

A project may define further story roles, `design/workflows/roles/<name>.md` with `role: story`, and choose which one works a story, as S-0997's ADR decides (on the recommended answer: a `role` field on the story or its epic, over a mapping in the manifest from nature or tags to a role). `story` is the default. The prompt, the sub-agents, the guard, the triggers, and the task loop of a story all come from the role chosen for it, and `flai role list`, `item_get`, and the dashboard show which role works each story.

## Acceptance criteria

- [ ] `flai/internal/roles` loads every file with `role: story`, and `flai check` reports `roles.file` for one that breaks the story role's rules, and for a story, epic, or manifest mapping that names a role no file defines
- [ ] A story's role is resolved as the ADR decides, and `story` when nothing names one; a test covers each level
- [ ] The prompt, the sub-agents, the guard's grants, the triggers, and the task loop of a story come from its resolved role; a test runs a story on a second role and finds that role's prompt, grants, and loop
- [ ] `flai role list` lists each story role, `item_get` and `flai show` give a story's resolved role, and the story's page on the dashboard shows it beside its agent
- [ ] `design/workflows/roles/README.md` has a section `## More than one story role`, and `design/system/work-hierarchy.md`, `design/system/project-manifest.md`, and `docs/users/flai.md` describe the field and the mapping the ADR names

## Tasks
- T-4259 A story or epic names its story role, and the manifest maps natures or tags to one, as the ADR decides
- T-4260 The roles package loads every story role and resolves the one that works a story
- T-4261 The prompt, sub-agents, guard, launcher, and task loop of a story come from its resolved role
- T-4262 flai role list, item_get, flai show, and the story's dashboard page show the story role that works each story
- T-4263 The roles README, the design, and the guides describe more than one story role and how a story's is chosen

## Notes

- The readers this story points at a story's resolved role are those S-0998 (the render, `flai/internal/harness/harness.go`), S-1001 (the sub-agents, `flai/internal/harness/adapters.go`), S-1002 (the guard, `flai/internal/guard/roles.go`), S-1003 (the launcher, `flai/internal/serve/agents_start.go`), and S-1004 (`flai/internal/taskdone/taskdone.go`) write.
- `item_get` is `itemGet` and `itemOut` in `flai/internal/mcpserver/server.go`; the dashboard shows a story's agent on `flaiover/src/routes/items/[id]/+page.svelte` through `agentLine` in `flaiover/src/lib/agent.ts`. A story copies the project's default agent in `flai/internal/workitem/create.go`.

### Planning

- Revisited on 2026-12-29 by planner-S-1005, over its plans of 2026-12-17 and 2026-12-23 and planner-E-0040's revisit of the same day. The five tasks, their layers, and `after` stand. Three files are added, 56 in all, and three tasks take a file the story already had. The operator finalized this story on 2026-12-23, so its goal and criteria are as they stood.
  - The guard's role file is loaded in `flai/cmd/guard.go`, not in `flai/internal/guard/roles.go` as the last plan assumed. S-1002's T-4248 loads the story role there too.
  - The settings index and the command reference are held current by tests that run under `-short`. The task that adds a key or a flag updates them, not only T-4263 at the end.
  - Nothing says who may change which role works a story, though the role decides what its agent may do. TH-1721 recommends the operator alone, settled in S-0997's ADR, and a task of its own for the guard, cut from T-4261 and beside it. Both wait for the operator's confirmation there; until then T-4261 keeps the guard.
- Touches, all files:
  - `flai/internal/roles/roles.go`, `roles_test.go`, `story.go`, `story_test.go`: layout. Several story role files and the resolution. `story.go` does not exist yet; S-0998 writes it.
  - `flai/internal/check/check_roles.go`, `roles_test.go`: layout. `roles.file` is reported there (criterion 1), a story, epic, or mapping that names an unknown role included.
  - `flai/internal/manifest/manifest.go`, `manifest_test.go`, `flai/internal/workitem/item.go`, `create.go`, `flai/cmd/edit.go`, `flai/internal/mcpserver/items_write.go`: layout. The manifest mapping and the item field, as the ADR names them.
  - `flai/internal/workitem/front-matter-fields.txt`, `unknown.go`, `fields_test.go`: layout. flai refuses an item whose front matter has a field the list lacks. `fieldTypes` names the item types that carry a field, and `TestFieldsFileIsTheCode` holds the list equal to it.
  - `flai/internal/workitem/kept.go`: digest (D-0807), added in this revisit. A new item field raises `keptVersion`, or a flai that knows the field reads an older flai's item cache and reports it unknown.
  - `flai/internal/itemedit/itemedit.go`, `flai/cmd/edit_test.go`, `flai/internal/mcpserver/items_write_test.go`: layout. `flai edit` and `item_edit` apply their changes in `itemedit`. The two tests cover setting the field and clearing it.
  - `flai/internal/harness/harness.go`, `harness_test.go`, `adapters.go`, `flai/internal/guard/roles.go`, `roles_test.go`, `flai/internal/taskdone/taskdone.go`, `taskdone_test.go`, `flai/internal/serve/agents_start.go`: layout. Each reader takes the resolved role.
  - `flai/cmd/guard.go`, `guard_test.go`: layout, added in this revisit. `guardRole` loads the role file the hook judges by (T-4261), and the help says whose file holds a story's agent (T-4263).
  - `flai/internal/serve/agents.go`, `agents_launch.go`, `agents_restart.go`, `agents_trigger_test.go`: layout, from S-1003's plan. The pull in `look`, each resume and send back, and `withProjectRestarts` read the story's resolved role. `agents_trigger_test.go` is S-1003's trigger test, which gains a story on a second role.
  - `flai/cmd/role.go`, `role_test.go`, `flai/cmd/items.go`, `show_test.go`, `flai/internal/mcpserver/server.go`, `folder.go`, `server_test.go`, `flaiover/src/routes/items/[id]/+page.svelte`, `flaiover/src/lib/agent.ts`: layout, `folder.go` and `server_test.go` from co-change (5% to 8%). Where the role is shown.
  - `flai/internal/hostapi/hostapi.go`, `hostapi_test.go`, `flaiover/src/lib/server/repo.ts`, `flaiover/src/routes/items/[id]/item.svelte.test.ts`, `flaiover/src/lib/agent.test.ts`: layout. The dashboard's item page reads an item through the host API's `item.get` (`ItemWithChildren`), mapped by `itemById` and `fromFlai` in `repo.ts`. A role resolved from the epic or the mapping reaches the page only if `item.get` answers it.
  - `design/workflows/roles/README.md` and its template copy, `design/system/work-hierarchy.md`, `design/system/project-manifest.md`, `docs/users/flai.md`: design and docs (criterion 5). Its own README section.
  - `design/system/flai-cli.md`, `docs/users/flai-reference.md`, `docs/operators/settings.md`: co-change (18% to 45%). A new manifest key needs its settings row and a new flag its reference, in T-4259; T-4262 regenerates the reference for its own help.
  - `template/CHANGELOG.md`: co-change (13%). The template's README changes.
  - Left out from `flai touches suggest`, and from the sibling stories' plans:
    - `docs/operators/index.md` (13%), since the story adds no operator step.
    - the dashboard's design and guide (9% to 10%), which do not describe the item page's agent line. T-4262's agent adds them if the page's change needs a line there.
    - `workflow.md` and `strategic-agents.md` (7% to 9%), which S-1007's overview covers.
    - `flai/internal/manifest/settings.go` (3%), unless the ADR makes the mapping a key that `flai manifest set` writes.
    - `flai/internal/manifest/manifest_roles.go`, unless the ADR puts the mapping in the `roles` block.
    - `flai/internal/roles/baseline.go` (S-0998): the baseline stays the `story` role's fallback; a second role has no baseline.
    - `flai/internal/mcpserver/task.go` and `flai/cmd/task_done.go` (S-1004): `taskdone.go` is expected to take the story and resolve its loop itself.
    - `flai/internal/workflow/operatoronly.go` (S-1000): a second story role is the operator's alone to accept only if S-0997's ADR holds every file under `design/workflows/`, as T-4224 recommends. If the ADR names the three built-in files alone, this story widens that list too.
- `after`, each a story whose output this one reads:
  - S-0999: `flai role list` and `show` for the story role, which this story extends to several.
  - S-1002: the guard's reading of the story role's grants.
  - S-1003: the launcher's reading of the story role's triggers and `auto_restarts`.
  - S-1004: `task_done`'s reading of the story role's loop.
  - S-0998, S-1001, and S-0997's ADR, which decides the field and the mapping, are reached through them.
- Tasks: T-4259 (the field and the mapping), then T-4260 (the resolution and its check). T-4261 (the readers) and T-4262 (the display) follow together and share no path. T-4263 (the documents) comes last.
- Forecast 1h45m, under the 2h1m `flai forecast` gives for size 61 (118 s per unit over 197 done feature stories in the large band). It is lowered because some dozen touches are one-line additions: a field list entry, a JSON field and its TypeScript type, or a test case. It was 1h40m; the 5m added are the guard's hook and its test. The delivery is flai's playout, moved by the 16m the forecast is under it. The refusal TH-1721 proposes is not in it, and would add about 5m.
- Cost of delay: no value yet. `flai cod` still refuses: neither S-1005 nor E-0040 has inputs. TH-1527 has asked the operator for E-0040's inputs since 2026-12-17, with `time_lost_per_cycle: 10h` recommended.
