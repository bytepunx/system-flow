---
id: D-0717
title: "S-0890: a story's deploy builds kluster.build or kluster.components from its branch's head, the rest of the block stays main's — approve the fix for I-0447: alternative - the branch should have…"
kind: answer
sources: [TH-1382]
topics: [kluster, manifest, flai, cli, go, code, all]
paths: [design/system/kluster.md, flai/internal/manifest/manifest.go, flai/internal/manifest/manifest_kluster.go, flai/internal/manifest/manifest_test.go, flai/internal/kluster/deploy.go, flai/internal/kluster/deploy_test.go, flai/cmd/kluster_test.go, docs/users/flai.md, docs/operators/settings.md, design/issues/I-0447-flai-kluster-deploy-builds-and-loads-the-main-checkout-s-kluster-components-not.md, design/issues/summary.md]
date: 2026-12-08
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0717 S-0890: a story's deploy builds kluster.build or kluster.components from its branch's head, the rest of the block stays main's — approve the fix for I-0447: alternative - the branch should have…

The operator, alex, answered TH-1382 at 2026-12-08T09:03:53Z.

What was asked:

```text
I-0447: a story's `flai kluster deploy` builds and loads the components of main's manifest, not its branch's. So a story that adds a component cannot deploy it before acceptance (authstar's S-0071).
```

The answer:

```text
alternative - the branch should have control over how its configured, deployed, tested, torn-down, and watched for time out
```

The operator, alex, answered TH-1382 again at 2026-12-08T09:27:42Z.

The answer:

```text
**Recommended:** answer "both as recommended". `kluster.agent_namespaces` stays main's. The checks list and `checks_timeout_minutes` stay main's in S-0890, and a follow-up issue takes them from the branch.

**1. `agent_namespaces`: keep main's.**

- ADR-0292 §4 makes it a limit shared by every story in progress. flai serve counts it when a deploy is asked for, before it reads any branch.
- If a branch could raise it, that branch's deploy could get past a limit that every other story is held to.
- Your answer (D-0717) lists how a branch is configured, deployed, tested, torn down, and timed out. It does not mention how many namespaces the host keeps live at once.

**2. "Tested": defer to a follow-up, recorded now.**

- Your answer names "tested", so the branch should control its checks in the end. This recommendation only changes when that happens.
- The checks are top-level manifest keys, not part of `kluster:`. ADR-0341 §1 resolves them as the host override, else the manifest's `checks:`. Reading the branch's `checks:` changes that resolution, and S-0894, in ready, is changing the same code.
- Even after that change, a host override still wins. A branch's checks matter only for a project with no override.
- agent-S-0890 records it as an issue and names it in S-0890's Notes. You can then pick it up as a story at acceptance.

**Alternative:** put the checks in S-0890 too. It widens S-0890's touches into flai serve's checks resolution and collides with S-0894.

Source: design/adrs/0292-a-story-s-agent-asks-flai-serve-to-deploy-check-and-tear-down-its-own-story-s.md § 4. How many namespaces live at once
```

Source: TH-1382.
