---
id: I-0446
title: After a k3d API port moves, flai kluster deploy's own flai-agent ServiceAccount step reads the stale kept kubeconfig and fails a deploy whose deploy script passed
class: blocker
status: closed
count: 2
cost: 40m
first_reported: 2026-12-07T19:57:37Z
last_reported: 2026-12-08T08:46:46Z
updated: 2026-12-08T09:45:06Z
---

# I-0446 After a k3d API port moves, flai kluster deploy's own flai-agent ServiceAccount step reads the stale kept kubeconfig and fails a deploy whose deploy script passed

## Description
After a k3d API port moves, flai kluster deploy's own flai-agent ServiceAccount step reads the stale kept kubeconfig and fails a deploy whose deploy script passed

## Instances

### 2026-12-07T19:57:37Z
Story: S-0089.
Transferred from the authstar project, where it was I-0074, worked by authstar's story S-0089 (not this project's S-0089), as authstar's D-0107 asks for a defect in flai. On 2026-12-04, in authstar's S-0071, the k3d API port moved from 127.0.0.1:40820 to 41154 after the cluster's containers restarted (authstar's I-0023). authstar's deploy script followed it: its cluster check reads the port k3d's server load balancer publishes now (docker port k3d-<cluster>-serverlb 6443), writes a copy of the kubeconfig naming it in the namespace's state folder, and deployed s-0071 at c905ca83 and 4ab3011a with that copy. flai's next step, making the ServiceAccount flai-agent in the namespace s-0071, then read the kubeconfig flai keeps for the cluster, which still named port 40820, and failed with 'dial tcp 127.0.0.1:40820: connect: connection refused'. Both deploy jobs failed, so kluster_checks was refused, though the project's deploy had passed. The same stale file made a golden-path run die at its first port-forward after 45 minutes. Only flai kluster up writes the kept kubeconfig again, and a story's agent may not run it. I-0367 here suggested the fix: before a kluster job, when the kept kubeconfig's server does not answer and kluster status says the cluster runs, flai writes the kubeconfig again from k3d; S-0840 built only the flai kluster up half. A project script must not write flai's kept file, so authstar does not: until an installed flai heals it, authstar's kluster_heal_port warns, when it heals a moved port, that flai's own later steps still read the stale kept kubeconfig and that flai kluster up writes it again. Cost: 40m for S-0071's two failed deploys.

### 2026-12-08T08:46:46Z
Transferred from the signet project, where it is I-0020, remediated on signet's side by signet's S-0053 (not this project's S-0053); signet's TH-0079 and TH-0085 found the cause is flai's to fix. On 2026-12-06 flai serve's deploys of signet's S-0028, S-0033, S-0036, and S-0037 all failed at the first kubectl command of signet's scripts/kluster-deploy.sh, before anything was applied, against <https://127.0.0.1:41154>: 'tls: failed to verify certificate: x509: certificate signed by unknown authority'. The symptom differs from the first instance, an untrusted certificate rather than a refused connection, but the cause is likely the same: the kubeconfig flai keeps and gives the job no longer matches the cluster, and 41154 is the port authstar's cluster moved to on 2026-12-04, so the kept server address may have reached another cluster's API server. Not established. None of the four stories changed a deploy script, chart, or manifest; the operator recreated the cluster and S-0028 then deployed at the same commit. A story's agent may not run flai kluster up and a project script must not write flai's kept kubeconfig, so signet's S-0053 only checks the API server before step 1, exits 1 having applied nothing, and names flai kluster up as the remedy: it cannot meet its criterion that the cause no longer occurs. The fix this issue names, flai writing the kept kubeconfig again before a kluster job when its server does not answer or is not trusted and kluster status says the cluster runs, would cover both instances. Cost: 40m, four failed deploys at 10m each.

## Remediation

Story S-0891 remediates this issue, created from it at 2026-12-08T08:46:51Z.
Closed 2026-12-08T09:45:06Z: S-0891 fixed it. Before each deploy, teardown, and promotion, once it holds the job lock, and before each checks run flai serve makes, Cluster.Heal probes the kept kubeconfig's server. The probe is a TLS handshake verified against the kept certificate authority. When it fails, as on a refused connection or a certificate another cluster signed, and kluster status lists the cluster running, Heal writes the kubeconfig again with kluster kubeconfig. It then writes each story namespace's own kubeconfig again, keeping its token. TestADeployHealsAStaleKubeconfigBeforeItsFirstStep reproduces the failed flai-agent step.
