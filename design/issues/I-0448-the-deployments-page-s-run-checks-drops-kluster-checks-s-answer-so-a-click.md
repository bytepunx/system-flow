---
id: I-0448
title: The deployments page's Run checks drops kluster.checks's answer, so a click answered with a running job or queuing nothing looks like it did nothing
class: defect
status: closed
count: 1
cost: 20m
first_reported: 2026-12-07T23:00:45Z
last_reported: 2026-12-07T23:00:45Z
updated: 2026-12-08T00:13:21Z
---

# I-0448 The deployments page's Run checks drops kluster.checks's answer, so a click answered with a running job or queuing nothing looks like it did nothing

## Description
The deployments page's Run checks drops kluster.checks's answer, so a click answered with a running job or queuing nothing looks like it did nothing

## Instances

### 2026-12-07T23:00:45Z
authstar S-0092, 2026-12-07 (flai 1.115.15, 11a663af0). The operator pressed Run checks on the deployments page for namespace s-0092 at 22:56:10Z and 22:56:29Z, while S-0092 was in review. flai serve's journal shows both answered by klusterPass.answerReview -> found(): "answered with S-0092's job S-0092-deploy-20261207T224826Z, which waits or runs, with 0 ahead". The answer gave a deploy job id for a checks request, started false, and Log set to the namespace's deploy log folder (kluster.LogDir), not the checks log. The checks the operator wanted were already running as that deploy job's tail (started 22:54:30Z at 33080a3, failed at golden-path at 22:57:38Z, log ~/.flai/serve/checks/S-0092-20261207T225430Z.log). But flaiover/src/routes/api/kluster/checks/+server.ts awaits klusterChecks and returns only klusterDeployments(), and act('checks') in ops/deployments/+page.svelte replaces data with that listing. So the page never says the click queued nothing, which job answered it, or that checks were already running at the head. The running job reads 'kluster deploy of S-0092 ...', so nothing shows a checks run. In review, answerReview never queues a run (ADR-0292 §1, ADR-0312 §4), so the button can only coalesce, answer from the record, or refuse, and only a refusal reaches the operator, as actionError. Expected: the page shows kluster.checks's answer: started or not, the job that answered and its kind, and that the checks at the head run inside it (or the record's outcome), with the checks log. found() should give the checks log for a checks request, and the button should say up front that in review it queues nothing.

## Remediation

Story S-0882 remediates this issue, created from it at 2026-12-07T23:36:35Z.
Closed 2026-12-08T00:13:21Z: S-0882 fixed it. flai serve's klusterPass.found now answers a checks request with the checks runs' log folder, and kluster.Answer and the host API's KlusterAsked carry job_kind, so a checks request the story's running deploy answers names that deploy, whose checks run as its tail (T-3738). POST /api/kluster/checks now returns kluster.checks's answer as asked beside the deployments, and the Deployments page shows it after Run checks: queued, answered by the story's job and its kind, from the record with the checks' commit and outcome, or held, with the log. A story in review's row says beside Run checks that the click queues nothing (T-3739).
