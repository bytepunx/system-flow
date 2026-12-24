---
id: D-0785
title: "Not approved yet: one path still sends a story back for a conflict without trying its agent, and three design lines are stale: Update the design files to reflect the new behavior when this feature is…"
kind: answer
sources: [TH-1603]
topics: [workflow, acceptance, merge-queue, template, flai, cli, go, flaiover, dashboard, sveltekit, conventions, code, all]
paths: [design/adrs/README.md, flai/internal/workflow/review.go, flai/internal/workflow/review_test.go, flai/internal/serve/autoresolve.go, flai/internal/serve/autoresolve_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/merger.go, flai/internal/serve/merger_test.go, flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/eligible_test.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/kinds.go, flai/internal/serve/kinds_test.go, flai/internal/serve/landsync.go, flai/internal/serve/landsync_test.go, flai/internal/serve/serve.go, flai/internal/itemedit/notice.go, flai/internal/itemedit/notice_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/serve/lane_land.go, flai/internal/serve/lane_land_test.go, flai/cmd/accept.go, flai/cmd/accept_conflict_test.go, flai/internal/serve/landrebase_test.go, design/system/workflow.md, design/system/flai-cli.md, design/conventions/work-management.md, template/root/design/conventions/work-management.md, template/CHANGELOG.md, docs/operators/runbooks/change-the-board.md, docs/operators/index.md, docs/users/flai.md, design/adrs/0401-when-main-s-head-moves-flai-serve-rebases-each-story-waiting-before-the.md, flai/cmd/accept_resolve.go, flai/cmd/accept_resolve_test.go, flai/internal/preview/accept.go, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go, flai/internal/inbox/inbox.go, flai/internal/inbox/inbox_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go, flai/internal/harness/harness.go, flai/internal/serve/agents_start.go, flai/cmd/accept_stop.go, flai/cmd/root.go, flai/internal/closeout/closeout.go, flai/internal/hostapi/lane.go, flai/internal/hostapi/lane_test.go, docs/users/flai-reference.md, docs/users/flaiover.md, design/issues/I-0520-a-story-kept-in-review-on-a-rebase-s-stop-can-still-reach-a-send-back-or-a.md, design/issues/summary.md, flaiover/src/lib/review.test.ts, flaiover/src/lib/review.ts]
date: 2026-12-23
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0785 Not approved yet: one path still sends a story back for a conflict without trying its agent, and three design lines are stale: Update the design files to reflect the new behavior when this feature is…

The operator, alex, answered TH-1603 at 2026-12-23T20:43:02Z.

What was asked:

```text
**Recommended:** fix the `found` path in `resolvejob.go` and the three stale lines below, close out again, and I approve S-1029 for the lane.
```

The answer:

```text
Update the design files to reflect the new behavior when this feature is enabled
```

Source: TH-1603.
