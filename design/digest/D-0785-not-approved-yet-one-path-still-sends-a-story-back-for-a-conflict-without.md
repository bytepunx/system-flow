---
id: D-0785
title: "Not approved yet: one path still sends a story back for a conflict without trying its agent, and three design lines are stale: Update the design files to reflect the new behavior when this feature is…"
kind: answer
sources: [TH-1603, TH-1605, S-1029, I-0520, S-1102]
topics: [workflow, acceptance, merge-queue, template, flai, cli, go, flaiover, dashboard, sveltekit, conventions, code, all]
paths: [design/adrs/README.md, flai/internal/workflow/review.go, flai/internal/workflow/review_test.go, flai/internal/serve/autoresolve.go, flai/internal/serve/autoresolve_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/merger.go, flai/internal/serve/merger_test.go, flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/eligible_test.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/kinds.go, flai/internal/serve/kinds_test.go, flai/internal/serve/landsync.go, flai/internal/serve/landsync_test.go, flai/internal/serve/serve.go, flai/internal/itemedit/notice.go, flai/internal/itemedit/notice_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/serve/lane_land.go, flai/internal/serve/lane_land_test.go, flai/cmd/accept.go, flai/cmd/accept_conflict_test.go, flai/internal/serve/landrebase_test.go, design/system/workflow.md, design/system/flai-cli.md, design/conventions/work-management.md, template/root/design/conventions/work-management.md, template/CHANGELOG.md, docs/operators/runbooks/change-the-board.md, docs/operators/index.md, docs/users/flai.md, design/adrs/0401-when-main-s-head-moves-flai-serve-rebases-each-story-waiting-before-the.md, flai/cmd/accept_resolve.go, flai/cmd/accept_resolve_test.go, flai/internal/preview/accept.go, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go, flai/internal/inbox/inbox.go, flai/internal/inbox/inbox_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go, flai/internal/harness/harness.go, flai/internal/serve/agents_start.go, flai/cmd/accept_stop.go, flai/cmd/root.go, flai/internal/closeout/closeout.go, flai/internal/hostapi/lane.go, flai/internal/hostapi/lane_test.go, docs/users/flai-reference.md, docs/users/flaiover.md, design/issues/I-0520-a-story-kept-in-review-on-a-rebase-s-stop-can-still-reach-a-send-back-or-a.md, design/issues/summary.md, flaiover/src/lib/review.test.ts, flaiover/src/lib/review.ts]
date: 2026-12-23
status: absorbed
absorbed_by: "design/adrs/0428-a-rebase-stop-of-a-story-waiting-before-the-validating-lane-always-has-one-who.md#decision"
asked_again: []
cited: [TH-1603, TH-1604]
---

# D-0785 Not approved yet: one path still sends a story back for a conflict without trying its agent, and three design lines are stale: Update the design files to reflect the new behavior when this feature is…

The operator, alex, answered TH-1603 at 2026-12-23T20:43:02Z, the orchestrator's review of S-1029 (ADR-0401: a landing rebases each open story it overlaps, and a conflict stays with the story where it waits).

The orchestrator recommended two things before approving S-1029 for the lane:

- fix edge (1) of I-0520 in `flai/internal/serve/resolvejob.go`, where a rebase whose merge is already open, once the merger can no longer run, still sends the story back to in-progress;
- fix three design lines that still said a conflicted rebase sends the story back.

The operator answered:

```text
Update the design files to reflect the new behavior when this feature is enabled
```

The operator then sent S-1029 back on TH-1605 with "Please address the stale design documentation", and only that. S-1029's agent fixed the design text in `strategic-agents.md`, `workflow-agents.md`, `workflow.md`, `flaiover-dashboard.md`, and `docs/users/flaiover.md`, and the review page's wording, at 065d075. It left edge (1) to I-0520. Its narrative says criterion 3 stays ticked because that edge is the fallback criterion 5 allows: neither the merger nor the agent can settle the conflict there.

So the design described what flai does with the merger (`rebase-merge`) on: a conflicted rebase in review or in the lane keeps the story where it waits, and goes to the merger or the story's agent. The send-back to in-progress that I-0520 records was an issue, not a design rule. A story that fixes such a gap changes the code to match the design, not the design to match the code.

S-1102 has since fixed I-0520, as [ADR-0428](../adrs/0428-a-rebase-stop-of-a-story-waiting-before-the-validating-lane-always-has-one-who.md) decides. A merge the merger can no longer settle now goes to the story's agent, with the story kept in review. A story is sent back for a conflict only when neither the merger nor its agent can take it.

Sources: TH-1603, TH-1605, I-0520, S-1102, and the Decisions and Current state of the narrative of S-1029 (`wip/archive/agents/S-1029.md`).
