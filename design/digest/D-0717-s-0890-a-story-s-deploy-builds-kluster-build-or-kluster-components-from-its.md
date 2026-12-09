---
id: D-0717
title: "S-0890: a story's deploy builds kluster.build or kluster.components from its branch's head, the rest of the block stays main's — approve the fix for I-0447: alternative - the branch should have…"
kind: answer
sources: [TH-1382, I-0447, S-0890]
topics: [kluster, manifest, flai, cli, go, code, all]
paths: [design/system/kluster.md, flai/internal/manifest/manifest.go, flai/internal/manifest/manifest_kluster.go, flai/internal/manifest/manifest_test.go, flai/internal/kluster/deploy.go, flai/internal/kluster/deploy_test.go, flai/cmd/kluster_test.go, docs/users/flai.md, docs/operators/settings.md, design/issues/I-0447-flai-kluster-deploy-builds-and-loads-the-main-checkout-s-kluster-components-not.md, design/issues/summary.md]
date: 2026-12-08
status: absorbed
absorbed_by: "design/system/kluster.md#the-steps-and-their-variables"
asked_again: []
cited: [S-0890, S-0901, T-3860, TH-1382, TH-1415]
---

# D-0717 S-0890: a story's deploy builds kluster.build or kluster.components from its branch's head, the rest of the block stays main's — approve the fix for I-0447: alternative - the branch should have…

The operator decided on TH-1382 that a story's branch controls how its kluster namespace is configured, deployed, tested, torn down, and timed out. S-0890's agent had recommended taking only `kluster.build` and `kluster.components` from the branch and keeping the rest of the `kluster:` block main's. The operator answered at 2026-12-08T09:03:53Z:

```text
alternative - the branch should have control over how its configured, deployed, tested, torn-down, and watched for time out
```

The two parts that answer left open were settled when the operator confirmed the orchestrator's recommendation at 09:27:42Z:

- `kluster.agent_namespaces` stays main's. ADR-0292 §4 makes it a limit shared by every story in progress, counted before any branch is read, so a branch must not raise it for its own deploy.
- The checks list and `checks_timeout_minutes` stay main's in S-0890. They are top-level manifest keys that ADR-0341 resolves as the host override, else the manifest's `checks:`. Taking them from the branch is deferred to an issue S-0890 records, I-0451 on its branch.

So a story's deploy and teardown read the whole `kluster:` block from `system-flow.yaml` at the branch's head: `config`, `build` or `components`, `deploy`, `teardown`, and `timeout`. `flai kluster promote`, `agent_namespaces`, and the checks stay main's. S-0890 built it in `Cluster.AtCommit` and `manifest.ReadKluster`, and closes I-0447.

Sources: TH-1382, I-0447, S-0890.
