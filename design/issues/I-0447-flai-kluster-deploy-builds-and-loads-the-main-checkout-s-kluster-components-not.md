---
id: I-0447
title: flai kluster deploy builds and loads the main checkout's kluster.components, not the story branch's, so a story that adds a component cannot deploy it before acceptance
class: blocker
status: closed
count: 1
cost: 30m
first_reported: 2026-12-07T22:31:10Z
last_reported: 2026-12-07T22:31:10Z
updated: 2026-12-08T09:56:09Z
---

# I-0447 flai kluster deploy builds and loads the main checkout's kluster.components, not the story branch's, so a story that adds a component cannot deploy it before acceptance

## Description
flai kluster deploy builds and loads the main checkout's kluster.components, not the story branch's, so a story that adds a component cannot deploy it before acceptance

## Instances

### 2026-12-07T22:31:10Z
Story: S-0079.
Transferred from the authstar project, where it was I-0072, worked by authstar's story S-0079 (not this project's S-0079), as authstar's D-0107 asks for a defect in flai. On 2026-12-03, authstar's S-0071 (its T-0308) added a hook component to the kluster: block's components in its branch's system-flow.yaml. Its deploy of namespace s-0071 at 4b68f641 built and loaded only the eight services the main checkout's manifest named, so the chart's hook image never reached the cluster and the chart's install could only wait out its timeout. No flai command builds or loads one component, and flai guard refuses a story's agent the cluster's image store, so the story could not deploy what it added; the operator had the component landed on main first (authstar's D-0130, TH-0136). Fix to build: a story's flai kluster deploy reads the kluster: block, its components and their builds, from the story branch's head manifest, as it reads the branch's deploy script, while flai kluster promote keeps reading main's. Until an installed flai does, authstar's scripts/kluster-deploy.sh stops with exit 3 before any cluster command when the branch's kluster.components names a component the main checkout's manifest lacks, naming it and the land-on-main rule (authstar S-0079's T-0412, tested in scripts/kluster-deploy.test.sh). Cost: 30m for S-0071's deploy and the question.

## Remediation

Story S-0890 remediates this issue, created from it at 2026-12-08T08:46:50Z.
Closed 2026-12-08T09:56:09Z: S-0890: a story's deploy and teardown now run with the kluster: block of system-flow.yaml at the story branch's commit, whole, read with git show in its worktree (Cluster.AtCommit, manifest.ReadKluster), as the operator decided on TH-1382, so a branch that adds a component builds and loads it before acceptance. Promote, kluster.agent_namespaces, and the checks stay main's; I-0451 records the checks. Reproduced by TestAStoryDeploysTheComponentItsBranchAdds (flai/internal/kluster) and TestKlusterDeployBuildsTheBranchsComponents (flai/cmd).
