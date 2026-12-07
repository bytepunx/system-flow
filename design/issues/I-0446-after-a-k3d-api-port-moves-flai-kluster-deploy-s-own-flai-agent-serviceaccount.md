---
id: I-0446
title: After a k3d API port moves, flai kluster deploy's own flai-agent ServiceAccount step reads the stale kept kubeconfig and fails a deploy whose deploy script passed
class: blocker
status: open
count: 1
cost: 40m
first_reported: 2026-12-07T19:57:37Z
last_reported: 2026-12-07T19:57:37Z
updated: 2026-12-07T19:57:37Z
---

# I-0446 After a k3d API port moves, flai kluster deploy's own flai-agent ServiceAccount step reads the stale kept kubeconfig and fails a deploy whose deploy script passed

## Description
After a k3d API port moves, flai kluster deploy's own flai-agent ServiceAccount step reads the stale kept kubeconfig and fails a deploy whose deploy script passed

## Instances

### 2026-12-07T19:57:37Z
Story: S-0089.
Transferred from the authstar project, where it was I-0074, worked by authstar's story S-0089 (not this project's S-0089), as authstar's D-0107 asks for a defect in flai. On 2026-12-04, in authstar's S-0071, the k3d API port moved from 127.0.0.1:40820 to 41154 after the cluster's containers restarted (authstar's I-0023). authstar's deploy script followed it: its cluster check reads the port k3d's server load balancer publishes now (docker port k3d-<cluster>-serverlb 6443), writes a copy of the kubeconfig naming it in the namespace's state folder, and deployed s-0071 at c905ca83 and 4ab3011a with that copy. flai's next step, making the ServiceAccount flai-agent in the namespace s-0071, then read the kubeconfig flai keeps for the cluster, which still named port 40820, and failed with 'dial tcp 127.0.0.1:40820: connect: connection refused'. Both deploy jobs failed, so kluster_checks was refused, though the project's deploy had passed. The same stale file made a golden-path run die at its first port-forward after 45 minutes. Only flai kluster up writes the kept kubeconfig again, and a story's agent may not run it. I-0367 here suggested the fix: before a kluster job, when the kept kubeconfig's server does not answer and kluster status says the cluster runs, flai writes the kubeconfig again from k3d; S-0840 built only the flai kluster up half. A project script must not write flai's kept file, so authstar does not: until an installed flai heals it, authstar's kluster_heal_port warns, when it heals a moved port, that flai's own later steps still read the stale kept kubeconfig and that flai kluster up writes it again. Cost: 40m for S-0071's two failed deploys.

## Remediation
