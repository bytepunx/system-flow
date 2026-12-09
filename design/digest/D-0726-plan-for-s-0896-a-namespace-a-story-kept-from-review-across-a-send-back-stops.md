---
id: D-0726
title: "Plan for S-0896: a namespace a story kept from review across a send-back stops counting against kluster.agent_namespaces: Recommended: approve the planner's fix"
kind: answer
sources: [TH-1393]
topics: [kluster, deployment, flai, cli, go, flaiover, dashboard, sveltekit, code, all]
paths: [design/adrs/README.md, design/system/kluster.md, design/system/flai-cli.md, design/system/project-manifest.md, design/system/flaiover-dashboard.md, flai/internal/kluster/deploy.go, flai/internal/kluster/deploy_test.go, flai/internal/serve/kluster_requests.go, flai/internal/serve/kluster_requests_test.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go, flai/cmd/kluster.go, flai/cmd/kluster_test.go, flai/internal/hostapi/kluster.go, flai/internal/hostapi/kluster_test.go, flaiover/src/lib/server/repo.ts, flaiover/src/routes/ops/deployments/+page.svelte, flaiover/src/routes/ops/deployments/deployments.svelte.test.ts, docs/users/flai.md, docs/users/flaiover.md, docs/operators/settings.md, design/issues/I-0453-a-story-sent-back-from-review-to-in-progress-counts-against-kluster-agent.md, design/issues/summary.md]
date: 2026-12-09
status: active
absorbed_by: ""
asked_again: []
cited: [S-0896, TH-1393]
---

# D-0726 Plan for S-0896: a namespace a story kept from review across a send-back stops counting against kluster.agent_namespaces: Recommended: approve the planner's fix

The operator, alex, answered TH-1393 at 2026-12-09T05:01:59Z.

What was asked:

```text
Recommended: approve this plan, whose fix is that a namespace a story kept from review across a send-back does not count against `kluster.agent_namespaces`.
```

The answer:

```text
**Recommended:** approve the planner's fix. A namespace a story kept from review across a send-back stops counting against `kluster.agent_namespaces`, and T-3803 records this in an ADR that refines ADR-0292 §4 before any code changes.

**Why this needs you:** the fix reverses a recorded decision. ADR-0292 §4 says: "A story sent back from review holds its namespace whatever the count, and counts while it is in progress." A new ADR changes that clause, and the choice between the two fixes I-0453 names has not been made. So I recommend and do not approve.

**Why this fix:**

- The send-back is what breaks the limit. A send-back by flai serve after failed checks cannot wait for room, and an operator's move is the operator's to make.
- The kept namespace is the review's deploy, already counted under the review WIP limit when it was made. Counting it again in progress is what refused authstar's S-0092 at "2 of 2".
- A teardown followed by a new deploy counts as any other namespace, so the limit still bounds what an agent in progress creates.

**The alternative:** count a send-back against the in-progress limit, which would refuse or delay the move back. The planner then replans T-3803 to T-3812.

**The plan as it stands now:** the story was edited after this thread was written, and the story is the current version.

- The forecast is 1h15m, from flai's 54m, not 1h.
- T-3812 does change the flaiover Deployments page, with the touches it needs. The thread's assumption that the page is unchanged no longer holds.
- The seven tasks, the touches, and 37.50 USD a week fit the story.

**What I do meanwhile:** I leave S-0896 a draft until you answer. When you confirm, I finalize and promote it.

Source: design/adrs/0292-a-story-s-agent-asks-flai-serve-to-deploy-check-and-tear-down-its-own-story-s.md § 4. How many namespaces live at once
```

Source: TH-1393.
