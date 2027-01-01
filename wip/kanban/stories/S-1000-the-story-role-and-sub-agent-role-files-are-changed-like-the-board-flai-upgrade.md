---
id: S-1000
type: story
nature: feature
title: "The story role and sub-agent role files are changed like the board: flai upgrade treats them as the ADR decides, and a story that changes them is accepted by the operator alone"
status: backlog
parent: E-0040
owner: alex
created: 2026-12-17T21:08:38Z
updated: 2027-01-01T03:20:53Z
transitions: []
tags: [cli, template]
topics: [cli, template, go, dashboard]
touches: [flai/internal/upgrade/upgrade.go, flai/internal/upgrade/upgrade_test.go, flai/internal/preview/accept.go, flai/internal/preview/accept_workflow_test.go, flai/internal/preview/orchestrator.go, flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/eligible_test.go, flai/internal/docedit/docedit.go, flai/internal/docedit/docedit_test.go, flai/cmd/accept.go, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/workflow/operatoronly.go, flai/internal/workflow/operatoronly_test.go, design/system/template.md, design/system/flai-cli.md, docs/users/flai.md, flai/internal/preview/accept_test.go, flai/cmd/accept_workflow_file_test.go, flai/cmd/accept_approve_test.go, flai/cmd/upgrade_diff.go, flai/cmd/upgrade_diff_test.go, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/system/workflow.md, docs/users/flai-reference.md, design/workflows/README.md, template/root/design/workflows/README.md, template/CHANGELOG.md]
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
      seconds: 1613
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 126
          output: 31865
          cache_read: 4787493
          cache_write: 152228
          cost: 2.8131
        - model: claude-opus-5-6
          input: 70
          output: 41091
          cache_read: 3349918
          cache_write: 298253
          cost: 3.8781
    - kind: orchestrator
      seconds: 469
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 81
          output: 493
          cache_read: 2507424
          cache_write: 534030
          cost: 1.1175
        - model: claude-opus-5-6
          input: 70
          output: 479
          cache_read: 2565350
          cache_write: 554337
          cost: 3.9502
        - model: claude-sonnet-5-5
          input: 1
          output: 4
          cache_read: 4272
          cache_write: 3453
          cost: 0.0065
forecast:
  duration: 1h13m
  delivery: 2027-01-01T23:13:00Z
  basis: "Its own forecast of 1h13m; 15th in the pull order with an in-progress limit of 2, behind S-1134, S-1014, S-1135, S-1137, S-1136, S-1138, S-1139, S-1140, S-1141, S-1142, S-1143, S-0241, S-0997, S-0998 and S-0999."
  by: flai
  at: 2027-01-01T03:20:53Z
finalized:
  by: alex
  at: 2026-12-23T00:40:00Z
---
# S-1000 The story role and sub-agent role files are changed like the board: flai upgrade treats them as the ADR decides, and a story that changes them is accepted by the operator alone

## Goal

The files that define the story's agent and its sub-agents are code the operator runs, as `design/workflows/board.md` is (ADR-0301 §7). A story whose branch changes them is accepted by the operator alone, never by the orchestrator, and the merge queue lands it only through a validating lane, on the operator's approval; the dashboard's saves take them only on a story's branch; no role's `files` names them; and `flai upgrade` adds, keeps, or merges them as S-0997's ADR decides.

## Acceptance criteria

- [ ] `flai accept --dry-run` lists the operator-only blocker for an orchestrator's acceptance of a story whose branch changes `design/workflows/roles/story.md`, `explore.md`, or `verify.md`, or the files the ADR names, as it does for `board.md`
- [ ] Without a validating lane the merge queue never batches such a story, and names why; with one, the lane lands it on the operator's approval alone, and the orchestrator's approval is refused, as for `board.md`
- [ ] The dashboard's document save refuses those files on main and takes them on a story's branch; its file save refuses them on both, as it does every markdown file
- [ ] `flai check` reports `roles.file` for a role whose `files` names them
- [ ] `flai upgrade` treats them as the ADR decides (on the recommended answer: added when missing, never changed afterwards, saying when the template's baseline moved), with a test for each case
- [ ] `design/system/template.md` § Upgrading a project and `docs/users/flai.md` say how `flai upgrade` and acceptance treat the files

## Tasks
- T-4236 An acceptance of a story that changes the story role or a sub-agent role file is the operator's alone
- T-4237 flai upgrade treats the story role and sub-agent role files as the ADR decides
- T-4238 No role's files may name the story role or a sub-agent role file
- T-4239 The merge queue and the dashboard's save hold the story role and sub-agent role files as they hold the board's
- T-4240 template.md, flai-cli.md, and the user guide say how upgrade and acceptance treat the story role and sub-agent role files
- T-4652 The review page lists every operator-only file a story's branch changes

## Notes

- Today the code checks `design/workflows/board.md` alone: `res.WorkflowFile` and `operatorOnly` in `flai/internal/preview/accept.go`, `changesWorkflowFile` in `flai/internal/mergequeue/eligible.go`, the orchestrator's block in `flai/internal/preview/orchestrator.go`, `ChangesWorkflowFile` used by `flai/cmd/accept.go`, and `workflowOnMain` in `flai/internal/docedit/docedit.go`. The upgrade rule is `kept()` and `Compute` in `flai/internal/upgrade/upgrade.go`.
- ADR-0207 §2 already keeps `{design}/workflows/` out of every role's `files`. Criterion 4 confirms the story role and the sub-agent roles are held to it too.

### Planning

- Revisited on 2026-12-31 by planner-S-1000, its fifth pass. It reworded criteria 2 and 3 and the goal's sentence on the merge queue. The orchestrator recommended those words on TH-1532 on 2026-12-29, and `flai serve` confirmed them on 2026-12-31 after 48h with no answer from the operator (ADR-0206). The operator, who finalized this story on 2026-12-23, can still overrule them there.
- Why the words changed: the old ones could not be met without treating these files differently from `board.md`.
  - Criterion 2 and the goal: on a board with the validating lane, as this repository's is, the queue lists such a story eligible, and the lane lands it on the operator's approval (ADR-0394 §4).
  - Criterion 3: `flai file save` refuses every markdown file, on main and on a story's branch (`FileReach` in `flai/internal/docedit/file.go`). Only the document save takes these files on a branch.
- Checked on 2026-12-31: `flai/internal/preview/accept.go`, `flai/cmd/accept.go`, and `Review.svelte` have changed since the last pass, and the rule's functions and fields these Notes name for acceptance, the queue, the save, and the review page are still in the same files.
- The operator-only files and the files upgrade keeps may be two sets. T-4224 recommends that the ADR hold every file under `design/workflows/` for the operator (I-0514). Upgrade must still merge the strategic roles' files there, so T-4236's helper gives each set its own function.
- Touches, all files, unchanged in this pass:
  - `flai/internal/workflow/operatoronly.go`, `operatoronly_test.go`: layout. The lists, beside `workflow.Rel`. `flai/internal/preview` imports `flai/internal/mergequeue`, so the queue cannot call a helper in `preview` without a cycle. `workflow` is imported by `preview`, `mergequeue`, `docedit`, `upgrade`, and `roles` already, and imports none of them. `roles.Folder` is in `roles`, so the helper spells the roles folder itself.
  - `flai/internal/upgrade/upgrade.go`, `upgrade_test.go`: declared. The board's `kept()` rule and the marker merge.
  - `flai/cmd/upgrade_diff.go`, `upgrade_diff_test.go`: layout. `flai upgrade diff` says of every kept file that it is the board's workflow file.
  - `flai/internal/preview/accept.go`, `accept_workflow_test.go`, `orchestrator.go`, `flai/cmd/accept.go`: declared. Where the operator-only blocker is raised. `flai/cmd/accept.go` changes at least in its help, which names the workflow file as the operator's to land.
  - `flai/internal/preview/accept_test.go`, `flai/cmd/accept_workflow_file_test.go`, `flai/cmd/accept_approve_test.go`: layout. They test the board's rule at a lane landing, at an acceptance, and at the orchestrator's approval, which criterion 2 now names.
  - `docs/users/flai-reference.md`: co-change. It is generated from flai's help, and the help of `flai accept` and of `flai upgrade diff` states the board's rule.
  - `flai/internal/mergequeue/eligible.go`, `eligible_test.go`: declared. The queue's refusal without a lane, and the lane's landing.
  - `flai/internal/docedit/docedit.go`, `docedit_test.go`: declared. The dashboard's document save on main. The host API's `writes.go` need not change.
  - `flai/internal/roles/roles.go`, `roles_test.go`: declared. The `files` check (criterion 4), which already refuses the workflows folder; mostly tests.
  - `flaiover/src/lib/components/Review.svelte`, `Review.svelte.test.ts`: layout. The box lists the one path in `workflow_file`, and a branch may change several of the files.
  - `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`: co-change. They describe that box, and the editor's rule for the board's file.
  - `design/system/workflow.md`: co-change. It states the operator-only rule for the board's file.
  - `design/workflows/README.md`, `template/root/design/workflows/README.md`: design. Each names `board.md` as the file only the operator accepts a change to, and no other story of E-0040 touches them.
  - `template/CHANGELOG.md`: co-change. The template's README changes, so the changelog takes a line.
  - `design/system/template.md`, `docs/users/flai.md`: declared (criterion 6). `design/system/flai-cli.md`: declared, § The acceptance gate.
  - Left out from `flai touches suggest`: `docs/operators/index.md` and `docs/operators/settings.md` (15% each), since the story adds no setting and neither states the rule; `design/adrs/README.md` and `design/system/strategic-agents.md` (8% each), which S-0997 and the stories that build the files change; and the rest, 7% or less.
  - No folder touch.
- `after`: S-0997. This story implements the rules S-0997's ADR decides in choice 2: which files are operator-only, and whether upgrade keeps them or merges them at the marker. It matches the files by path and reads no file another story writes, so it may land before or after S-0998 and S-1001 create them.
- Tasks, in three layers, unchanged:
  - T-4236 (acceptance and the helper) and T-4238 (the `files` check).
  - T-4237 (upgrade), T-4239 (the queue and the save), and T-4652 (the review page), each after T-4236.
  - T-4240 (the documents), after T-4237, T-4238, T-4239, and T-4652, whose two dashboard documents it adds to.
- Forecast 1h13m, kept, as `flai forecast` gives it for size 37 (118 s per unit over 197 done feature stories in the large band). The new words add no criterion and no touch. S-0844, which built these rules for the board's file, took 1h5m of agent time, and S-0898, which built the review page's box for it, took 16m. The delivery is flai's playout, 8th in the pull order. It counts no wait for the operator's answers.
- Cost of delay: no value yet. `flai cod` refuses, since neither S-1000 nor E-0040 has inputs. TH-1527 has asked the operator for them on the epic since 2026-12-17, with `time_lost_per_cycle: 10h` recommended, and is still open. Once they are set, this story's value is its share of E-0040's by forecast.
