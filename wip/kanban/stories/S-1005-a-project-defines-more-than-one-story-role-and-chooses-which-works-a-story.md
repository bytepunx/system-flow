---
id: S-1005
type: story
nature: feature
title: A project defines more than one story role and chooses which works a story, shown in flai role list, item_get, and the dashboard
status: backlog
parent: E-0040
owner: alex
created: 2026-12-17T21:09:58Z
updated: 2027-01-02T12:28:32Z
transitions: []
tags: [cli, dashboard, template]
topics: [cli, dashboard, template, go]
touches: [flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/story.go, flai/internal/roles/story_test.go, flai/internal/check/check_roles.go, flai/internal/check/roles_test.go, flai/internal/manifest/manifest.go, flai/internal/manifest/manifest_test.go, flai/internal/workitem/item.go, flai/internal/workitem/create.go, flai/internal/workitem/front-matter-fields.txt, flai/internal/itemedit/itemedit.go, flai/cmd/edit.go, flai/cmd/edit_test.go, flai/internal/mcpserver/items_write.go, flai/internal/mcpserver/items_write_test.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/harness/adapters.go, flai/internal/serve/agents.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_trigger_test.go, flai/internal/guard/roles.go, flai/internal/guard/roles_test.go, flai/internal/taskdone/taskdone.go, flai/internal/taskdone/taskdone_test.go, flai/cmd/role.go, flai/cmd/role_test.go, flai/cmd/items.go, flai/cmd/show_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/folder.go, flai/internal/mcpserver/server_test.go, flai/internal/hostapi/hostapi.go, flai/internal/hostapi/hostapi_test.go, flaiover/src/lib/server/repo.ts, "flaiover/src/routes/items/[id]/+page.svelte", "flaiover/src/routes/items/[id]/item.svelte.test.ts", flaiover/src/lib/agent.ts, flaiover/src/lib/agent.test.ts, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, design/system/work-hierarchy.md, design/system/project-manifest.md, design/system/flai-cli.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/settings.md, template/CHANGELOG.md, flai/internal/serve/agents_launch.go, flai/internal/workitem/unknown.go, flai/internal/workitem/fields_test.go, flai/cmd/guard.go, flai/cmd/guard_test.go, flai/internal/workitem/kept.go, flai/internal/guard/storyrole.go, flai/internal/guard/storyrole_test.go, flai/internal/guard/call.go, flai/internal/guard/claudecode.go, flai/internal/guard/opencode.go, flai/cmd/guard_roles_test.go, flai/cmd/mcp_judge.go, flai/cmd/mcp_judge_test.go, flai/internal/manifest/role_mapping.go, flai/internal/manifest/role_mapping_test.go, flai/internal/storygit/role_mapping.go, flai/internal/storygit/role_mapping_test.go, flai/internal/preview/operator_only.go, flai/internal/preview/operator_only_test.go, flai/internal/preview/accept.go, flai/internal/preview/orchestrator.go, flai/internal/agreement/agreement.go, flai/internal/agreement/agreement_test.go, flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/eligible_test.go, flai/internal/hostapi/reads.go, flai/internal/hostapi/reads_test.go, flai/cmd/accept.go, flai/cmd/accept_role_mapping_test.go, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts]
after: [S-0999, S-1000, S-1002, S-1003, S-1004]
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
      seconds: 1221
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 118
          output: 35173
          cache_read: 4562276
          cache_write: 158774
          cost: 2.8865
        - model: claude-opus-5-6
          input: 96
          output: 64838
          cache_read: 9081809
          cache_write: 515862
          cost: 7.2404
    - kind: orchestrator
      seconds: 323
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 65
          output: 438
          cache_read: 2338337
          cache_write: 350312
          cost: 0.9894
        - model: claude-opus-5-6
          input: 52
          output: 351
          cache_read: 2154940
          cache_write: 451944
          cost: 3.2887
        - model: claude-sonnet-5-5
          input: 0
          output: 4
          cache_read: 4271
          cache_write: 3453
          cost: 0.0065
cost_of_delay:
  value: 220.59
  by: planner-E-0040
  at: 2027-01-02T09:12:58Z
forecast:
  duration: 2h30m
  delivery: 2027-01-03T05:04:00Z
  basis: "Its own forecast of 2h30m; 18th in the pull order with an in-progress limit of 2, behind S-1148, S-1167, S-1159, S-1166, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003 and S-1004."
  by: flai
  at: 2027-01-02T12:28:32Z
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
- [ ] A story whose branch changes the mapping in the manifest is accepted by the operator alone, as for `board.md`, and one that changes only other keys of `system-flow.yaml` is not held; a test covers each

## Tasks
- T-4259 A story or epic names its story role, and the manifest maps natures or tags to one, as the ADR decides
- T-4260 The roles package loads every story role and resolves the one that works a story
- T-4261 The prompt, sub-agents, launcher, and task loop of a story come from its resolved role
- T-4262 flai role list, item_get, flai show, and the story's dashboard page show the story role that works each story
- T-4263 The roles README, the design, and the guides describe more than one story role and how a story's is chosen
- T-4859 flai guard holds a story's agent to its resolved role, and refuses every agent a change of the role that works a story
- T-4956 A story that changes the manifest's mapping of story roles is accepted by the operator alone

## Notes

- The readers this story points at a story's resolved role are those S-0998 (the render, `flai/internal/harness/harness.go`), S-1001 (the sub-agents, `flai/internal/harness/adapters.go`), S-1002 (the guard, `flai/internal/guard/roles.go`), S-1003 (the launcher, `flai/internal/serve/agents_start.go`), and S-1004 (`flai/internal/taskdone/taskdone.go`) write.
- `item_get` is `itemGet` and `itemOut` in `flai/internal/mcpserver/server.go`; the dashboard shows a story's agent on `flaiover/src/routes/items/[id]/+page.svelte` through `agentLine` in `flaiover/src/lib/agent.ts`. A story copies the project's default agent in `flai/internal/workitem/create.go`.

### Planning

- Revisited on 2027-01-02 by planner-E-0040, against main at `f26ff7b8f`, once the epic had its cost of delay input (TH-1527). The value is new. The delegate confirmed on TH-1721 that the operator alone accepts a story that changes the mapping, and that this story builds the rule. So:
  - The sixth criterion is new, in the words confirmed there. The rest of the goal and criteria are as the operator finalized them.
  - T-4956 is new and builds it. It holds only if the ADR of S-0997 decides the rule; if not, drop the task and the criterion.
  - S-1000 joined `after`, for the reason below.
  - Eighteen touches are added, all for T-4956, which makes 82. From layout: where S-1137 holds the settings of the delegate the same way (`flai/internal/preview`, `flai/internal/agreement`, `flai/internal/mergequeue/eligible.go`, `flai/internal/hostapi/reads.go`, `flai/cmd/accept.go`, and `Review.svelte`), and five new files: `role_mapping.go` and its test in `flai/internal/manifest` and in `flai/internal/storygit`, and `flai/cmd/accept_role_mapping_test.go`.
  - It is now the largest story of the epic. It stays whole, since a mapping that any agent could change must not land before the rule that holds it.
- Revisited on 2026-12-31 by planner-S-1005, its fourth pass, after flai serve confirmed the orchestrator's recommendation on TH-1721. The operator finalized this story on 2026-12-23, so its goal and criteria are as they stood. What changed:
  - T-4859 is new. It takes the guard from T-4261, and refuses every agent a change of the role that works a story. T-4261's title, Work, and Done when lost the guard's part.
  - Eight touches are added, all for T-4859, which makes 64.
  - The proposal that the operator alone changes a story's role is in T-4224's Notes, for S-0997's ADR. If the ADR decides otherwise, T-4859's refusal changes with it.
- Touches, all files:
  - `flai/internal/roles/roles.go`, `roles_test.go`, `story.go`, `story_test.go`: layout. Several story role files and the resolution. `story.go` does not exist yet; S-0998 writes it.
  - `flai/internal/check/check_roles.go`, `roles_test.go`: layout. `roles.file` is reported there (criterion 1), a story, epic, or mapping that names an unknown role included.
  - `flai/internal/manifest/manifest.go`, `manifest_test.go`, `flai/internal/workitem/item.go`, `create.go`, `flai/cmd/edit.go`, `flai/internal/mcpserver/items_write.go`: layout. The manifest mapping and the item field, as the ADR names them.
  - `flai/internal/workitem/front-matter-fields.txt`, `unknown.go`, `fields_test.go`: layout. flai refuses an item whose front matter has a field the list lacks. `fieldTypes` names the item types that carry a field, and `TestFieldsFileIsTheCode` holds the list equal to it.
  - `flai/internal/workitem/kept.go`: declared, and kept only as such. The last pass added it from D-0807. Since S-1099 a new item field needs no raise of `keptVersion`, so no task names it.
  - `flai/internal/itemedit/itemedit.go`, `flai/cmd/edit_test.go`, `flai/internal/mcpserver/items_write_test.go`: layout. `flai edit` and `item_edit` apply their changes in `itemedit`. The two tests cover setting the field and clearing it.
  - `flai/internal/harness/harness.go`, `harness_test.go`, `adapters.go`, `flai/internal/guard/roles.go`, `roles_test.go`, `flai/internal/taskdone/taskdone.go`, `taskdone_test.go`, `flai/internal/serve/agents_start.go`: layout. Each reader takes the resolved role.
  - `flai/cmd/guard.go`, `guard_test.go`: layout. `guardRole` loads the role file the hook judges by, and the help says whose file holds a story's agent (T-4859).
  - `flai/cmd/guard_roles_test.go`: layout, new. Its `guardedProject` makes a project with role files, which the test of a second role needs.
  - `flai/cmd/mcp_judge.go`, `mcp_judge_test.go`: layout, new. The HTTP MCP server judges a run's tool calls by the guard's rules (ADR-0413) and loads the role file itself.
  - `flai/internal/guard/storyrole.go`, `storyrole_test.go`: design (ADR-0096 §2), new. The refusal, in a file of its own as `shared.go` is. Neither exists yet.
  - `flai/internal/guard/call.go`: layout, new. `Decide` runs the refusal, and `Args` and `Call` give it what the call changes.
  - `flai/internal/guard/claudecode.go`, `opencode.go`: layout, new. Only if the ADR refuses a direct edit of the item's `role:` line, since an `Edit` hands the guard no text today.
  - `flai/internal/serve/agents.go`, `agents_launch.go`, `agents_restart.go`, `agents_trigger_test.go`: layout, from S-1003's plan. The pull in `look`, each resume and send back, and `withProjectRestarts` read the story's resolved role. `agents_trigger_test.go` is S-1003's trigger test, which gains a story on a second role.
  - `flai/cmd/role.go`, `role_test.go`, `flai/cmd/items.go`, `show_test.go`, `flai/internal/mcpserver/server.go`, `folder.go`, `server_test.go`, `flaiover/src/routes/items/[id]/+page.svelte`, `flaiover/src/lib/agent.ts`: layout, `folder.go` and `server_test.go` from co-change (5% to 8%). Where the role is shown.
  - `flai/internal/hostapi/hostapi.go`, `hostapi_test.go`, `flaiover/src/lib/server/repo.ts`, `flaiover/src/routes/items/[id]/item.svelte.test.ts`, `flaiover/src/lib/agent.test.ts`: layout. The dashboard's item page reads an item through the host API's `item.get` (`ItemWithChildren`), mapped by `itemById` and `fromFlai` in `repo.ts`. A role resolved from the epic or the mapping reaches the page only if `item.get` answers it.
  - `design/workflows/roles/README.md` and its template copy, `design/system/work-hierarchy.md`, `design/system/project-manifest.md`, `docs/users/flai.md`: design and docs (criterion 5). Its own README section.
  - `design/system/flai-cli.md`, `docs/users/flai-reference.md`, `docs/operators/settings.md`: co-change (18% to 45%). A new manifest key needs its settings row and a new flag its reference, in T-4259. T-4262 and T-4859 regenerate the reference for their own help.
  - `template/CHANGELOG.md`: co-change (13%). The template's README changes.
  - Left out from `flai touches suggest`, and from the sibling stories' plans:
    - `docs/operators/index.md` (13%), since the story adds no operator step.
    - the dashboard's design and guide (9% to 10%), which do not describe the item page's agent line. T-4262's agent adds them if the page's change needs a line there.
    - `workflow.md` and `strategic-agents.md` (7% to 10%), which S-1007's overview covers.
    - `flai/internal/guard/guard.go` (3%), whose rules S-1002 moves into the role files. T-4859 calls them as S-1002 leaves them.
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
  - S-1000: the rule and its list of files that only the operator accepts (`flai/internal/workflow/operatoronly.go` and the widened `storygit.WorkflowFileIn`), beside which T-4956 holds the mapping.
  - S-0998, S-1001, and S-0997's ADR, which decides the field and the mapping, are reached through them.
- Tasks, in six layers:
  - T-4259 (the field and the mapping).
  - T-4260 (the resolution and its check), which reads the field and the mapping.
  - T-4261 (the prompt, sub-agents, launcher, and loop) and T-4262 (the display), which share no path. `flai/cmd` and `flai/internal/mcpserver` import the packages T-4261 changes, so a build may fail on the other task's half-done edit (D-0470). Give each a task worktree, or run them in turn.
  - T-4859 (the guard). TH-1721 had it beside the other two. It waits for T-4262 instead, since both change the Go package `flai/cmd` (D-0690) and generate `docs/users/flai-reference.md`.
  - T-4956 (the acceptance of a change of the mapping). It reads the mapping T-4259 writes, and waits for T-4859, since both change `flai/cmd` and generate the reference.
  - T-4263 (the documents), which describes what the others built.
- Forecast 2h30m, under the 2h54m `flai forecast` gives for size 88 (118 s per unit over 197 done feature stories in the large band). It is lowered because some dozen touches are one-line additions: a field list entry, a JSON field and its TypeScript type, or a test case. It was 2h. The 30m added are for T-4956, which follows the rule S-1137 wrote for the settings of the delegate, place by place. Delivery 2027-01-03T00:12Z is the playout of flai, moved by the time the forecast is under it. It counts no wait for the operator.
- Cost of delay 220.59 USD a week: its 2h30m of the 17h forecast over the eleven open stories, of the 1500 USD a week E-0040 costs (`time_lost_per_cycle: 10h`, decided on TH-1527).
