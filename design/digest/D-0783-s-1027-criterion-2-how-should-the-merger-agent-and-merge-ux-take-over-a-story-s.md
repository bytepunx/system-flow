---
id: D-0783
title: "S-1027 criterion 2: how should the merger agent and merge UX take over a story's rebase conflicts: Recommended: as recommended, option A, with B, all four places, and the split"
kind: answer
sources: [TH-1567, S-1027]
topics: [workflow, template, acceptance, flai, cli, go, flaiover, dashboard, sveltekit, conventions, code, all]
paths: [flaiover/src, flai/cmd, flai/internal/workflow/rules.go, flai/internal/workflow/rules_test.go, flai/internal/workitem/rules.go, flai/internal/workitem/rules_test.go, flai/internal/workitem/transition.go, flai/internal/mcpserver/server.go, flai/internal/workflow/baseline/board.md, design/workflows/board.md, template/root/design/workflows/board.md, design/system/workflow.md, flai/internal/serve/lane_land.go, flai/internal/serve/lane_land_test.go, flai/internal/storygit/sync.go, flai/internal/storygit/sync_test.go, flai/internal/taskdone/taskdone.go, flai/internal/serve/resolvejob.go, flai/internal/serve/statejob.go, flai/internal/serve/merger.go, flai/internal/serve/merger_test.go, flai/internal/upgrade/session.go, flai/internal/upgrade/blocks.go, flai/internal/upgrade/resolve.go, flai/internal/roles/roles.go, flai/internal/roles/baseline/merger.md, design/workflows/roles/merger.md, template/root/design/workflows/roles/merger.md, flai/internal/guard/roles.go, flai/internal/hostapi/upgrade.go, flai/internal/hostapi/writes_actions.go, design/system/strategic-agents.md, design/system/flai-cli.md, design/system/template.md, design/adrs/README.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/index.md]
date: 2026-12-22
status: absorbed
absorbed_by: design/adrs/0400-a-story-s-rebase-that-stops-on-conflicts-flai-cannot-settle-becomes-a-rebase.md
asked_again: []
cited: [S-1027, S-1028, TH-1568, TH-1569]
---

# D-0783 S-1027 criterion 2: how should the merger agent and merge UX take over a story's rebase conflicts: Recommended: as recommended, option A, with B, all four places, and the split

The operator, alex, answered TH-1567 at 2026-12-22T12:51:24Z.

What was asked:

```text
I am working criterion 1 now: a new workflow rule, `rebased`, on the move from in-progress to review. It refuses the move while the story's branch lacks main or a rebase is unfinished in its worktree. Commits that change only folders flai writes are passed over, as ADR-0342 says. Today that move only warns, through the warn-level `verified` rule. I am also checking whether the validating lane can return a story to review after `flai accept --lane` has already sent it back on conflicts (`flai/internal/serve/lane_land.go` `laneReturn`).
```

The answer:

```text
**Recommended: as recommended, option A, with B, all four places, and the split.** No recorded decision covers this yet, so the operator decides.

**Design (A).** Reuse ADR-0398's block and decision model and the merger's two writes (`resolve` with a note, `--say` for an open block). Do not build a second model. Record the story-rebase session in a new ADR that refines ADR-0398 and ADR-0313. ADR-0313 §6's send-back on conflicts becomes "start the merger" there.

**Approval (B).** The operator should not have to approve every rebase. Safety comes from later steps: the story's agent re-runs its tests and close-out after the rebase, criterion 1 holds the move to review until the rebase finishes, and acceptance verifies again. C would add the operator to every conflicting rebase. That is the bottleneck this story removes.

**Where (all four).** The goal says any rebase that stops on conflicts goes to the merger before review. That includes the agent's own sync. One fallback: while the merger cannot run (no flai serve, or its host action off), each place keeps today's behaviour. The agent resolves its own sync, and the jobs send the story back. ADR-0398 §4 gives the template upgrade the same fallback.

**Split (yes).** Work-management says to split a story that is growing (`design/conventions/work-management.md` § When in doubt). Three to four times a usual story is growing. S-1027 keeps criterion 1 and the flai side. Draft the dashboard merge page as a new story with criterion 2's "merge UX" moved into it, and reword S-1027's criterion 2 to match. Keep the dashboard tag on the new story, not on S-1027.

Finish criterion 1 meanwhile, as you planned.

Source: design/adrs/0398-an-assisted-template-upgrade-runs-as-a-session-on-its-own-branch-and-worktree.md § 4. The merger
```

Source: TH-1567.
