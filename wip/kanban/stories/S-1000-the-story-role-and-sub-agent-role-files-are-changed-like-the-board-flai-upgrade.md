---
id: S-1000
type: story
nature: feature
title: "The story role and sub-agent role files are changed like the board: flai upgrade treats them as the ADR decides, and a story that changes them is accepted by the operator alone"
status: backlog
parent: E-0040
owner: alex
created: 2026-12-17T21:08:38Z
updated: 2026-12-29T21:52:21Z
transitions: []
tags: [cli, template]
topics: [cli, template, go]
touches: [flai/internal/upgrade/upgrade.go, flai/internal/upgrade/upgrade_test.go, flai/internal/preview/accept.go, flai/internal/preview/accept_workflow_test.go, flai/internal/preview/orchestrator.go, flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/eligible_test.go, flai/internal/docedit/docedit.go, flai/internal/docedit/docedit_test.go, flai/cmd/accept.go, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/workflow/operatoronly.go, flai/internal/workflow/operatoronly_test.go, design/system/template.md, design/system/flai-cli.md, docs/users/flai.md]
after: [S-0997]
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
      seconds: 995
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 126
          output: 31865
          cache_read: 4787493
          cache_write: 152228
          cost: 2.8131
    - kind: orchestrator
      seconds: 130
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 81
          output: 493
          cache_read: 2507424
          cache_write: 534030
          cost: 1.1175
        - model: claude-sonnet-5-5
          input: 1
          output: 4
          cache_read: 4272
          cache_write: 3453
          cost: 0.0065
forecast:
  duration: 46m
  delivery: 2026-12-30T05:03:00Z
  basis: "Its own forecast of 46m; 8th in the pull order with an in-progress limit of 4, behind S-1014, S-1067, S-1071, S-1078, S-0241, S-1073, S-1080, S-1068, S-0997, S-0998 and S-0999."
  by: flai
  at: 2026-12-29T21:52:21Z
finalized:
  by: alex
  at: 2026-12-23T00:40:00Z
---
# S-1000 The story role and sub-agent role files are changed like the board: flai upgrade treats them as the ADR decides, and a story that changes them is accepted by the operator alone

## Goal

The files that define the story's agent and its sub-agents are code the operator runs, as `design/workflows/board.md` is (ADR-0301 §7). A story whose branch changes them is accepted by the operator alone, never by the orchestrator or the merge queue; the dashboard's saves take them only on a story's branch; no role's `files` names them; and `flai upgrade` adds, keeps, or merges them as S-0997's ADR decides.

## Acceptance criteria

- [ ] `flai accept --dry-run` lists the operator-only blocker for an orchestrator's acceptance of a story whose branch changes `design/workflows/roles/story.md`, `explore.md`, or `verify.md`, or the files the ADR names, as it does for `board.md`
- [ ] The merge queue never batches such a story, and names why
- [ ] The dashboard's document and file saves refuse those files on main and take them on a story's branch
- [ ] `flai check` reports `roles.file` for a role whose `files` names them
- [ ] `flai upgrade` treats them as the ADR decides (on the recommended answer: added when missing, never changed afterwards, saying when the template's baseline moved), with a test for each case
- [ ] `design/system/template.md` § Upgrading a project and `docs/users/flai.md` say how `flai upgrade` and acceptance treat the files

## Tasks
- T-4236 An acceptance of a story that changes the story role or a sub-agent role file is the operator's alone
- T-4237 flai upgrade treats the story role and sub-agent role files as the ADR decides
- T-4238 No role's files may name the story role or a sub-agent role file
- T-4239 The merge queue and the dashboard's save hold the story role and sub-agent role files as they hold the board's
- T-4240 template.md, flai-cli.md, and the user guide say how upgrade and acceptance treat the story role and sub-agent role files

## Notes

- Today the code checks `design/workflows/board.md` alone: `res.WorkflowFile` and `operatorOnly` in `flai/internal/preview/accept.go`, `changesWorkflowFile` in `flai/internal/mergequeue/eligible.go`, the orchestrator's block in `flai/internal/preview/orchestrator.go`, `ChangesWorkflowFile` used by `flai/cmd/accept.go`, and `workflowOnMain` in `flai/internal/docedit/docedit.go`. The upgrade rule is `kept()` and `Compute` in `flai/internal/upgrade/upgrade.go`.
- ADR-0207 §2 already keeps `{design}/workflows/` out of every role's `files`. Criterion 4 confirms the story role and the sub-agent roles are held to it too.

### Planning

- Revisited on 2026-12-29 by planner-E-0040, against main since 2026-12-23. The touches, `after`, layers, and forecast stand. The operator finalized this story on 2026-12-23, so its goal and criteria are as they stood.
  - I-0514 finds that no role file and no formula is held for the operator at acceptance. S-0997's ADR now decides that in choice 2, and T-4236's helper answers for whatever it names, so criterion 1's "or the files the ADR names" covers it with no wider touches.
  - The acceptance code was split and its refusals carry actions (ADR-0402). `operatorOnly`, `ChangesWorkflowFile`, `changesWorkflowFile`, and `workflowOnMain` are still where the Notes say.
  - T-4237's Work now says it reads T-4236's helper, as TH-1532 agreed. The tasks name their failure cases.
- Touches, all files, unchanged on the second revisit (2026-12-23). The symbols named above are still where the Notes say.
  - `flai/internal/workflow/operatoronly.go`, `operatoronly_test.go`: layout, added by planner-S-1000. The one list of operator-only files, beside `workflow.Rel`. `flai/internal/preview` imports `flai/internal/mergequeue`, so the queue cannot call a helper in `preview` without a cycle. `workflow` is imported by `preview`, `mergequeue`, `docedit`, `upgrade`, and `roles` already, and imports none of them. `roles.Folder` is in `roles`, which imports `workflow`, so the helper spells the roles folder itself.
  - `flai/internal/upgrade/upgrade.go`, `upgrade_test.go`: layout. The board's `kept()` rule and the marker merge.
  - `flai/internal/preview/accept.go`, `accept_workflow_test.go`, `orchestrator.go`, `flai/cmd/accept.go`: layout. Where board.md's operator-only blocker is raised. `flai/cmd/accept.go` may not change if `ChangesWorkflowFile` keeps its signature; kept as declared.
  - `flai/internal/mergequeue/eligible.go`, `eligible_test.go`: layout. The queue's refusal.
  - `flai/internal/docedit/docedit.go`, `docedit_test.go`: layout. The dashboard's save on main. `flai doc save` and `flai file save` both reach `workflowOnMain` there, so the host API's `writes.go` need not change.
  - `flai/internal/roles/roles.go`, `roles_test.go`: layout. The `files` check (criterion 4).
  - `design/system/template.md`, `docs/users/flai.md`: design and docs (criterion 6).
  - `design/system/flai-cli.md`: co-change. § The acceptance gate names the operator-only files.
  - Left out from `flai touches suggest`: `docs/operators/index.md`, `flai-reference.md`, and `settings.md` (16% to 22%), since the story adds no flag and no setting; the dashboard's documents, since the save's refusal text comes from flai; `template/CHANGELOG.md` (14%), since the story changes flai and no template file; `flai/internal/mcpserver/server.go` and `flai/internal/hostapi/writes_test.go` (3% to 4%); and the rest of `design/system/`, which S-0997's ADR and the stories that build the files describe.
  - No folder touch.
- `after`: S-0997. This story implements the upgrade and acceptance rules S-0997's ADR decides (choice 2): which files are operator-only, the three role files or the whole roles folder, and whether upgrade keeps them as it keeps `board.md` or merges them at the marker. It reads no file another story writes: it matches the files by path, so it may land before or after S-0998 and S-1001 create them.
- Tasks, in three layers: T-4236 (acceptance, and the helper in `workflow`) and T-4238 (the `files` check); then T-4237 (upgrade, reading the helper) and T-4239 (the queue and the save call the helper); then T-4240 (the documents). Second revisit by planner-S-1000: T-4237 now waits for T-4236, as TH-1532 proposed and the orchestrator agreed, so that upgrade and acceptance read one list; its Notes say so. The rest stand as written.
- Forecast 46m, as `flai forecast` gives it for size 23 (118 s per unit over 195 done feature stories in the large band). Kept: each rule widens one that exists for `board.md`, and the helper is one list. The delivery is `flai forecast`'s, 5th in the pull order behind S-1014, S-1028, S-0241, S-0997, S-0998, and S-0999.
- Cost of delay: no value yet. `flai cod` still refuses: neither S-1000 nor E-0040 has inputs. TH-1527 has asked the operator for them on the epic since 2026-12-17, with `time_lost_per_cycle: 10h` recommended; TH-1532 asks again.
