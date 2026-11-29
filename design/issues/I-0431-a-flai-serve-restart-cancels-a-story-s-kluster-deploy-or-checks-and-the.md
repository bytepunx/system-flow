---
id: I-0431
title: A flai serve restart cancels a story's kluster deploy or checks, and the cancelled run is taken as a failure that sends the story back from review
class: defect
status: closed
count: 1
cost: 12m
first_reported: 2026-11-29T08:09:06Z
last_reported: 2026-11-29T08:09:06Z
updated: 2026-11-29T10:20:12Z
---

# I-0431 A flai serve restart cancels a story's kluster deploy or checks, and the cancelled run is taken as a failure that sends the story back from review

## Description
A flai serve restart cancels a story's kluster deploy or checks, and the cancelled run is taken as a failure that sends the story back from review

## Instances

### 2026-11-29T08:09:06Z
Transferred from the authstar project (bytepunx/authstar) at the operator's request on 2026-11-29, where it was I-0047 with draft story S-0045 and I-0045 with draft story S-0047. The defect is in flai serve.

What happens: flai serve restarts, on an auto-upgrade or otherwise, while a kluster job runs for a story. A deploy is killed mid-step (signal: killed, often in docker save). A checks run ends cancelled, exit -1, and flai serve logs it as 'kluster checks failed', opens the failure thread, and sends the story back from review to in-progress, though nothing in the story failed. Auto-upgrade is on for system-flow only, but the one flai serve on the host serves every project, so each system-flow release restarts authstar's jobs too.

S-0846 (ADR-0320, closing I-0388) made the auto-upgrade wait for close-out, rebase and resolve, and state jobs. The instances of 2026-11-28 and 2026-11-29 below are after it and show it does not cover these: a deploy or checks run an agent asked for with kluster_deploy, a checks run after a review deploy, and the promotion of main.

Instances in authstar:
- 2026-11-18T13:22Z, S-0028: upgrade 1.107.2 to 1.108.0 cancelled its review checks at golden-path step 5 after steps 1 to 4b passed; sent back as failed. The same restart stopped S-0027's close-out.
- 2026-11-21T17:36Z, S-0027: upgrade 1.108.0 to 1.109.0 cancelled its review checks after step 1; sent back on a failure thread.
- 2026-11-21T18:05Z, S-0030: a restart killed its deploy job mid docker save in the load step, after all eight builds passed.
- 2026-11-27T23:55Z, S-0007: upgrade 1.112.0 to 1.112.1 killed its agent-asked deploy ('not run, as flai serve stops ... signal: killed'), and interrupted the review-entry jobs of S-0008 and S-0010.
- 2026-11-28T00:42Z, S-0012: upgrade to 1.113.1 cancelled its review checks at golden-path, after its deploy passed; flai serve recorded the run as failed and sent S-0012 back. The redeploy and checks passed unchanged.
- 2026-11-29T07:38Z, main: the promotion of main into the default namespace was killed in docker save as flai serve restarted on 1.114.9; it queued again and passed.

Recommended: a kluster deploy or checks run that a restart of flai serve itself cancels is recorded as interrupted, not failed, sends nothing back, and is asked again after the restart, as S-0846 does for close-outs; and the auto-upgrade waits for running kluster jobs as it waits for close-out jobs.

## Impact
Seven occurrences in the authstar project between 2026-11-18 and 2026-11-29, 10m to 15m each of agent and operator time, more when a healthy story is sent back and redeploys

- time_lost_per_cycle: 1h

## Remediation

Story S-0862 remediates this issue, created from it at 2026-11-29T08:09:17Z.
Closed 2026-11-29T10:20:12Z: S-0862, under ADR-0335. flai serve's stop now ends the kluster pass's context with a cause of its own (kluster.ErrServeStopped), so a review checks run it cuts ends interrupted, opens no thread, sends nothing back, and keeps no tried head, and the next serve runs the checks again at the same head (the S-0028, S-0027, S-0012 instances). A deploy step or teardown it cuts is recorded interrupted, not failed, and deployed again (S-0030); an asked job a restart cut is asked again once, marked again (S-0007); a cut or queued promotion of main is kept owed in .flai-cache/kluster/serve/promote.json for the next serve (main). The auto-upgrade drains the kluster pass's jobs within ADR-0320's 45-minute bound and holds asked kluster requests meanwhile, so an upgrade no longer cuts a kluster job that ends within that bound. An operator's flai checks cancel and a timeout still send a story back.
