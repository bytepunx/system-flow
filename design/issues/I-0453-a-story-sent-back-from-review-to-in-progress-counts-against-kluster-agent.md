---
id: I-0453
title: A story sent back from review to in-progress counts against kluster.agent_namespaces past the in-progress limit, so another story in progress is refused a deploy
class: defect
status: closed
count: 1
cost: 15m
first_reported: 2026-12-08T23:37:57Z
last_reported: 2026-12-08T23:37:57Z
updated: 2026-12-09T05:44:26Z
---

# I-0453 A story sent back from review to in-progress counts against kluster.agent_namespaces past the in-progress limit, so another story in progress is refused a deploy

## Description
A story sent back from review to in-progress counts against kluster.agent_namespaces past the in-progress limit, so another story in progress is refused a deploy

## Instances

### 2026-12-08T23:37:57Z
authstar, first recorded there as its I-0087 on story/S-0092 at 2026-12-07T23:47:41Z, filed here because the fault is flai's. On 2026-12-07 S-0097 (TH-0184) and then S-0093 (TH-0185) were sent back from review to in-progress while S-0092 was in progress. Each holds the namespace its review deploy made, so `flai kluster deployments` showed "story namespaces live: 3 of 2". The board's in-progress limit is 2, and scripts/check-kluster-namespace-room.sh (S-0092) passes. S-0092 had torn its namespace down to deploy fresh past I-0083 and I-0079. At 23:47Z kluster_deploy refused it: "S-0092 has no namespace yet, and 2 stories in progress hold one already ... S-0093 ... S-0097". So the in-progress limit holds only for pulls: a send-back from review, by flai serve's failed checks or by the operator, moves a story into in-progress without regard to the limit. That brings I-0049's refusal back by another path. S-0092's check cannot see it, because the configuration is within bounds. The likely fix is in flai (system-flow): count a send-back against the in-progress limit, or let a story in review keep its namespace without counting toward kluster.agent_namespaces as in progress. authstar's S-0092, which only guarded the in-progress limit against kluster.agent_namespaces in configuration, was cancelled on 2026-12-08 because its check cannot reach this path. A hand send-back by the operator does the same: on 2026-12-08 the board read in-progress 3 of 2 after the operator sent S-0092 and S-0096 back from review.

## Remediation

Story S-0896 remediates this issue, created from it at 2026-12-09T00:06:01Z.
Closed 2026-12-09T05:44:26Z: S-0896: ADR-0349 decides that a namespace a story kept from review across a send-back does not count against kluster.agent_namespaces. The record keeps held_since, kluster.KeptFromReview judges it, and flai serve's namespaceHolders, so the deploy refusal and namespaceUnavailable, count only the namespaces that count. flai kluster deployments, kluster.deployments, and the Deployments page name the kept stories apart. TestStoriesSentBackFromReviewDoNotCountAgainstTheLimit in flai/internal/serve reproduces the instance and fails without the fix.
