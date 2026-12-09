---
id: S-0896
type: story
nature: remediation
title: A story sent back from review to in-progress counts against kluster.agent_namespaces past the in-progress limit, so another story in progress is refused a deploy
status: done
owner: alex
created: 2026-12-09T00:06:01Z
updated: 2026-12-09T10:05:53Z
transitions:
  - to: ready
    at: 2026-12-09T05:02:30Z
    by: alex
  - to: in-progress
    at: 2026-12-09T05:02:34Z
    by: agent-S-0896
  - to: review
    at: 2026-12-09T05:56:50Z
    by: agent-S-0896
  - to: done
    at: 2026-12-09T10:05:53Z
    by: orchestrator
tags: [flai, flaiover]
topics: [kluster, deployment]
touches: [design/adrs/README.md, design/system/kluster.md, design/system/flai-cli.md, design/system/project-manifest.md, design/system/flaiover-dashboard.md, flai/internal/kluster/deploy.go, flai/internal/kluster/deploy_test.go, flai/internal/serve/kluster_requests.go, flai/internal/serve/kluster_requests_test.go, flai/internal/serve/kluster.go, flai/cmd/kluster.go, flai/cmd/kluster_test.go, flai/internal/hostapi/kluster.go, flai/internal/hostapi/kluster_test.go, flaiover/src/lib/server/repo.ts, flaiover/src/routes/ops/deployments/+page.svelte, flaiover/src/routes/ops/deployments/deployments.svelte.test.ts, docs/users/flai.md, docs/users/flaiover.md, docs/operators/settings.md, design/issues/I-0453-a-story-sent-back-from-review-to-in-progress-counts-against-kluster-agent.md, design/issues/summary.md, design/adrs/0349-a-story-s-kluster-namespace-kept-from-review-whose-record-was-first-made-before.md, docs/users/flai-reference.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 3263
  priced_by: harness
  turns:
    - day: 2026-12-09
      ceremony: 4
      work: 53
  models:
    - model: claude-opus-5-5
      input: 2830
      output: 104831
      cache_read: 22892227
      cache_write: 1194852
      cost: 13.8027
  strategic:
    - kind: planner
      seconds: 101
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 52
          output: 220
          cache_read: 4745715
          cache_write: 79367
          cost: 0.3303
        - model: claude-opus-5-5
          input: 60
          output: 7527
          cache_read: 3584313
          cache_write: 57513
          cost: 1.3339
    - kind: orchestrator
      seconds: 243
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 65
          output: 559
          cache_read: 2690232
          cache_write: 371746
          cost: 1.0294
        - model: claude-sonnet-5-5
          input: 18
          output: 941
          cache_read: 126415
          cache_write: 83703
          cost: 0.1767
cost_of_delay:
  inputs:
    time_lost_per_cycle: 15m
    by: flai
    at: 2026-12-09T00:06:01Z
  value: 37.5
  by: planner-S-0896
  at: 2026-12-09T00:32:26Z
forecast:
  duration: 1h15m
  delivery: 2026-12-09T05:47:00Z
  basis: "Its own forecast of 1h15m; 2nd in the pull order with an in-progress limit of 3, behind S-0241."
  by: flai
  at: 2026-12-09T04:22:34Z
finalized:
  by: alex
  at: 2026-12-09T05:02:29Z
---
# S-0896 A story sent back from review to in-progress counts against kluster.agent_namespaces past the in-progress limit, so another story in progress is refused a deploy

## Goal

This story remediates [I-0453](../../../design/issues/I-0453-a-story-sent-back-from-review-to-in-progress-counts-against-kluster-agent.md), "A story sent back from review to in-progress counts against kluster.agent_namespaces past the in-progress limit, so another story in progress is refused a deploy". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0453 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0453 is closed with `flai issue close I-0453 --reason` saying what fixed it

## Tasks
- T-3803 Record in an ADR and kluster.md that a namespace a story kept from review across a send-back does not count against kluster.agent_namespaces
- T-3806 Keep a namespace's held_since across deploys in place and count namespaces kept from review apart in kluster.List
- T-3808 Describe the namespace kept from review in the docs of flai, flaiover, the settings index, and the manifest
- T-3809 Count only the namespaces that count when flai serve refuses a deploy or passes over a story for kluster.agent_namespaces, with a test of I-0453's instance
- T-3810 Show the namespaces kept from review apart in flai kluster deployments and the kluster.deployments host method
- T-3811 Close I-0453 with flai issue close, saying the namespace kept from review no longer counts against kluster.agent_namespaces
- T-3812 Show the namespaces kept from review apart on the flaiover Deployments page

## Notes

Cost of delay inputs set by flai from I-0453. time_lost_per_cycle 15m: 15m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-08T23:37:57Z, 0 days before this story; under one cycle counts as one).

### Planning

Proposed fix, from I-0453's instance (authstar S-0092, refused while S-0093 and S-0097, both sent back from review, held their review namespaces). A story in a state of the active kind counts against `kluster.agent_namespaces` only for a namespace it was given there. A namespace it held when it entered that state from a later state, a send-back from review by flai serve's failure or by anyone's move, is the review's namespace kept for rework: it does not count while it stays held, deploys in place included, and the count names it apart. A teardown and a new deploy after the send-back count as any. The namespace's record keeps when it was first made, `held_since`, carried across deploys in place, so the rule survives a redeploy. Alternatives set aside: refusing a send-back while in progress is full, since a failure's send-back cannot wait and the operator's move is theirs; tearing the namespace down on a send-back, which reverses ADR-0292 §3 and costs a redeploy each time; and raising the limit, since authstar's configuration was already right. The first task records the rule in an ADR refining ADR-0292 §4 before any code; the operator may redirect it on the plan's thread, TH-1393.

Touches, by source:

- Layout and design: `flai/internal/serve/kluster_requests.go` (`namespaceHolders`, the deploy refusal), `flai/internal/serve/kluster.go` (`namespaceUnavailable`, the look's skip), `flai/internal/kluster/deploy.go` (`Record`, `List`, the deployments count), `flai/cmd/kluster.go` (the `story namespaces live` line), `flai/internal/hostapi/kluster.go` (`kluster.deployments`), and each one's `_test.go`.
- Layout: `flaiover/src/lib/server/repo.ts` (the `KlusterDeployments` type), `flaiover/src/routes/ops/deployments/+page.svelte` (the Overview line and badge from `live` and `holding`), and its `deployments.svelte.test.ts`, for T-3812: without them `docs/users/flaiover.md` would describe a page that does not show the kept namespaces.
- Design: `design/system/kluster.md` (The limit, the `agent_namespaces` row, the deployments line), `design/adrs/README.md` for the new ADR, whose number is taken when it is written and added to the touches then, since S-0895 takes 0347.
- Docs found by the limit's wording: `docs/users/flai.md`, `docs/users/flaiover.md`, `docs/operators/settings.md`, `design/system/project-manifest.md`.
- Co-change: `design/system/flai-cli.md` (21% of the commits that changed these paths), whose kluster rows describe the refusal and the deployments count, and `design/system/flaiover-dashboard.md` (10%), whose `/ops/deployments` row describes the line T-3812 changes. `flai-reference.md` and `operators/index.md` are left out: no flag changes.
- Declared by the issue's close: the I-0453 file and `design/issues/summary.md`.

Readers of `agent_namespaces` left untouched: `flai/internal/verify/kluster.go`, `flai/internal/mcpserver/server.go`, and `flai/internal/context/context.go` test only whether it is 0, which the fix does not change.

Tags `flai` and `flaiover`: the story delivers to both.

No folder touches. No `after`: the story reads no other story's output.

Forecast: `flai forecast` gave 54m (median 128 s per size unit over 101 done remediation stories, size 25). Raised to 1h15m: the ADR must settle the rule before code, the tasks run in five layers, and the close-out runs the integration tier and svelte-check.

Cost of delay: `flai cod` gives 37.50 USD a week from the 15m time-lost input at 150 USD an hour, one cycle a week. It stands: one instance so far, and authstar works around it by tearing down or waiting.

### Accepted by the orchestrator

- Verified: f2a276b4e00923d8cf46c146f01d93308ba05a69
- At: 2026-12-09T10:05:53Z

Verdict: pass — both criteria are met with a reproducing test, ADR-0349, updated design and docs, and I-0453 closed with a reason; the close-out passed at f2a276b.
- 1: flai/internal/kluster/deploy.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_requests.go, flai/internal/serve/kluster_requests_test.go, flai/internal/kluster/deploy_test.go, flai/cmd/kluster.go, flai/internal/hostapi/kluster.go, flaiover/src/routes/ops/deployments/+page.svelte, design/adrs/0349-a-story-s-kluster-namespace-kept-from-review-whose-record-was-first-made-before.md
- 2: design/issues/I-0453-a-story-sent-back-from-review-to-in-progress-counts-against-kluster-agent.md, design/issues/summary.md
