---
id: S-1005
type: story
nature: feature
title: A project defines more than one story role and chooses which works a story, shown in flai role list, item_get, and the dashboard
status: backlog
parent: E-0040
owner: alex
created: 2026-12-17T21:09:58Z
updated: 2026-12-23T00:39:47Z
transitions: []
tags: [cli, dashboard, template]
topics: [cli, dashboard, template, go]
touches: [flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/story.go, flai/internal/roles/story_test.go, flai/internal/check/check_roles.go, flai/internal/check/roles_test.go, flai/internal/manifest/manifest.go, flai/internal/manifest/manifest_test.go, flai/internal/workitem/item.go, flai/internal/workitem/create.go, flai/internal/workitem/front-matter-fields.txt, flai/internal/itemedit/itemedit.go, flai/cmd/edit.go, flai/cmd/edit_test.go, flai/internal/mcpserver/items_write.go, flai/internal/mcpserver/items_write_test.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/harness/adapters.go, flai/internal/serve/agents_start.go, flai/internal/guard/roles.go, flai/internal/guard/roles_test.go, flai/internal/taskdone/taskdone.go, flai/internal/taskdone/taskdone_test.go, flai/cmd/role.go, flai/cmd/role_test.go, flai/cmd/items.go, flai/cmd/show_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/folder.go, flai/internal/mcpserver/server_test.go, flai/internal/hostapi/hostapi.go, flai/internal/hostapi/hostapi_test.go, flaiover/src/lib/server/repo.ts, "flaiover/src/routes/items/[id]/+page.svelte", "flaiover/src/routes/items/[id]/item.svelte.test.ts", flaiover/src/lib/agent.ts, flaiover/src/lib/agent.test.ts, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, design/system/work-hierarchy.md, design/system/project-manifest.md, design/system/flai-cli.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/settings.md, template/CHANGELOG.md]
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
      seconds: 218
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 76
          output: 18305
          cache_read: 3213643
          cache_write: 90600
          cost: 1.7339
    - kind: orchestrator
      seconds: 52
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 39
          output: 263
          cache_read: 1448675
          cache_write: 219104
          cost: 0.6083
        - model: claude-sonnet-5-5
          input: 0
          output: 4
          cache_read: 4271
          cache_write: 3453
          cost: 0.0065
forecast:
  duration: 1h30m
  delivery: 2026-12-23T07:36:00Z
  basis: "Its own forecast of 1h30m; 10th in the pull order with an in-progress limit of 2, behind S-1014, S-0241, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003 and S-1004."
  by: flai
  at: 2026-12-22T17:47:07Z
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

- Re-planned by planner-S-1005 over planner-E-0040's plan. All 36 declared touches are kept. Eleven files are added; every touch is a file.
- Touches, all files:
  - `flai/internal/roles/roles.go`, `roles_test.go`, `story.go`, `story_test.go`: layout. Several story role files and the resolution.
  - `flai/internal/check/check_roles.go`, `roles_test.go`: layout, added in this re-plan. `roles.file` is reported there (criterion 1). This includes a story, epic, or mapping that names an unknown role.
  - `flai/internal/manifest/manifest.go`, `manifest_test.go`, `flai/internal/workitem/item.go`, `create.go`, `flai/cmd/edit.go`, `flai/internal/mcpserver/items_write.go`: layout. The manifest mapping and the item field, as the ADR names them.
  - `flai/internal/workitem/front-matter-fields.txt`: layout, added. flai refuses an item whose front matter has a field this list lacks. The new field needs an entry in `item:` and in `item.types:`.
  - `flai/internal/itemedit/itemedit.go`, `flai/cmd/edit_test.go`, `flai/internal/mcpserver/items_write_test.go`: layout, added. `flai edit` and `item_edit` apply their changes in `itemedit`. The two tests cover setting the field and clearing it.
  - `flai/internal/harness/harness.go`, `harness_test.go`, `adapters.go`, `flai/internal/serve/agents_start.go`, `flai/internal/guard/roles.go`, `roles_test.go`, `flai/internal/taskdone/taskdone.go`, `taskdone_test.go`: layout. Each reader takes the resolved role.
  - `flai/cmd/role.go`, `role_test.go`, `flai/cmd/items.go`, `show_test.go`, `flai/internal/mcpserver/server.go`, `folder.go`, `server_test.go`, `flaiover/src/routes/items/[id]/+page.svelte`, `flaiover/src/lib/agent.ts`: layout, `folder.go` and `server_test.go` from co-change (5% to 8%). Where the role is shown.
  - `flai/internal/hostapi/hostapi.go`, `hostapi_test.go`, `flaiover/src/lib/server/repo.ts`, `flaiover/src/routes/items/[id]/item.svelte.test.ts`, `flaiover/src/lib/agent.test.ts`: layout, added. The dashboard's item page reads an item through the host API's `item.get` (`ItemWithChildren` in `hostapi.go`), mapped by `itemById` and `fromFlai` in `repo.ts`. A role resolved from the epic or the mapping reaches the page only if `item.get` answers it. The tests cover the answer and the page.
  - `design/workflows/roles/README.md` and its template copy, `design/system/work-hierarchy.md`, `design/system/project-manifest.md`, `docs/users/flai.md`: design and docs (criterion 5). Its own README section.
  - `design/system/flai-cli.md`, `docs/users/flai-reference.md`, `docs/operators/settings.md`: co-change (18% to 45%). A new flag and a new manifest key need their rows, which `TestReferenceIsCurrent` and the settings index test check.
  - `template/CHANGELOG.md`: co-change (13%). The template's README changes.
  - Left out from `flai touches suggest`:
    - the dashboard's design and guide (9% to 10%), unless the page's change needs a line there.
    - `workflow.md` and `strategic-agents.md` (8% to 9%), which S-1007's overview covers.
    - `flai/internal/manifest/settings.go` (3%), unless the ADR makes the mapping a key that `flai manifest set` writes.
    - `flai/internal/manifest/manifest_roles.go`, unless the ADR puts the mapping in the `roles` block.
- `after`, each a story whose output this one reads:
  - S-0999: `flai role list` and `show` for the story role, which this story extends to several.
  - S-1002: the guard's reading of the story role's grants.
  - S-1003: the launcher's reading of the story role's triggers.
  - S-1004: `task_done`'s reading of the story role's loop.
  - S-0998, S-1001, and S-0997's ADR, which decides the field and the mapping, are reached through them.
- Tasks: T-4259 (the field and the mapping), then T-4260 (the resolution and its check). T-4261 (the readers) and T-4262 (the display) follow together and share no path. T-4263 (the documents) comes last.
- Forecast 1h30m. `flai forecast` gives 1h42m for size 52 (5 criteria, 47 touches) at 117 s per unit, over 184 done feature stories in the large band. It is lowered because eleven touches added in this re-plan are one-line additions: a field list entry, a JSON field and its TypeScript type, or a test case. The five readers each swap a fixed `story.md` for a resolved role, which the earlier stories already pass in one place.
- Cost of delay: no value yet. `flai cod` finds no inputs on S-1005 or E-0040. TH-1527 asks the operator for E-0040's inputs, with `time_lost_per_cycle: 10h` recommended.
