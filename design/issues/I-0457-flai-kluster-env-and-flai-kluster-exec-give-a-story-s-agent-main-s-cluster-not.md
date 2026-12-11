---
id: I-0457
title: "flai kluster env and flai kluster exec give a story's agent main's cluster, not the cluster its namespace was deployed to from its branch's kluster: block"
class: defect
status: closed
count: 1
cost: 10m
first_reported: 2026-12-09T16:21:16Z
last_reported: 2026-12-09T16:21:16Z
updated: 2026-12-11T06:42:42Z
---

# I-0457 flai kluster env and flai kluster exec give a story's agent main's cluster, not the cluster its namespace was deployed to from its branch's kluster: block

## Description
flai kluster env and flai kluster exec give a story's agent main's cluster, not the cluster its namespace was deployed to from its branch's kluster: block

## Instances

### 2026-12-09T16:21:16Z
Story: S-0901.
Found working S-0901 (T-3870). Since S-0890 a story's deploy runs with its branch's kluster: block and the config file it names, and since S-0901 its checks run gets the namespace variables of that block (serve.KlusterEnv, through Cluster.AtCommitIn at the record's commit). flai kluster env and flai kluster exec build their variables in flai/cmd/kluster.go klusterAgentEnv (~line 912) with kluster.NewOr(root, worktree, repo.Manifest, …), main's manifest, then AgentEnv; they do not go through KlusterEnv. A story whose branch changes kluster.config therefore gets main's FLAI_KLUSTER_NAME and context there while its namespace lives in the branch's cluster. Left out of S-0901, whose issue I-0451 is the checks run alone.

## Remediation

Story S-0934 remediates this issue, created from it at 2026-12-11T04:44:24Z.
Closed 2026-12-11T06:42:42Z: S-0934 fixed it: flai kluster env and exec build their variables with kluster.AgentEnv, which reads the kluster: block and the config file it names at the commit the namespace's record names, as the deploy and a checks run do (ADR-0353), in place of main's manifest. A block that cannot be read there refuses, naming the commit, and main's cluster never stands in. TestKlusterEnvAndExecNameTheClusterTheBranchDeployedTo reproduces it.
