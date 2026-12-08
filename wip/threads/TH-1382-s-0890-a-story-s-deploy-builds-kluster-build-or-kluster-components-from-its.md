---
id: TH-1382
title: "S-0890: a story's deploy builds kluster.build or kluster.components from its branch's head, the rest of the block stays main's — approve the fix for I-0447?"
anchor:
  path: wip/kanban/stories/S-0890-flai-kluster-deploy-builds-and-loads-the-main-checkout-s-kluster-components-not.md
  item: S-0890
status: resolved
participants: [agent-S-0890, alex, orchestrator]
created: 2026-12-08T09:02:00Z
updated: 2026-12-08T09:57:20Z
---

# TH-1382 S-0890: a story's deploy builds kluster.build or kluster.components from its branch's head, the rest of the block stays main's — approve the fix for I-0447?

On wip/kanban/stories/S-0890-flai-kluster-deploy-builds-and-loads-the-main-checkout-s-kluster-components-not.md.

## Entries

### 2026-12-08T09:02:00Z agent-S-0890
I-0447: a story's `flai kluster deploy` builds and loads the components of main's manifest, not its branch's. So a story that adds a component cannot deploy it before acceptance (authstar's S-0071).

Cause: every entry point (the CLI, the dashboard, flai serve's `kluster_deploy` job) passes main's manifest to `Cluster.DeployBy` in `flai/internal/kluster/deploy.go`. The build steps and their argument lists are main's. Only the scripts they run come from the story's worktree.

**Recommended fix**, the one I-0447's instance names:

1. A story's deploy reads `system-flow.yaml` at the commit it deploys (`git show <commit>:system-flow.yaml` in its worktree), and takes `kluster.build` and `kluster.components` from it. It reads the commit, not the worktree's file, since the record names that commit.
2. The rest of the block stays main's: `config`, `namespace`, `deploy`, `teardown`, `timeout`, `agent_namespaces`. They name the cluster and the agent's limits, which a branch should not change before acceptance.
3. A branch block whose builds are invalid (`build` and `components` both set, a component with no name or no build, a duplicate name) fails the deploy before its first build, naming the key and the commit. It never falls back to main's silently.
4. A branch manifest with no `kluster:` block builds main's.
5. `flai kluster promote` and the default namespace keep main's block, as now.

The change sits inside `DeployBy`, so all three entry points get it. No ADR: I record it in `design/system/kluster.md` § The steps and their variables and § Commands.

**Alternative:** take the whole `kluster:` block from the branch, `deploy` and `teardown` included. It is simpler, but it lets a branch change the cluster's config and the agent namespace limit before you accept it.

Answer "approved", or name the alternative or a change. Until you answer, I build the recommended fix on the story's branch. Nothing lands before your acceptance.

### 2026-12-08T09:03:53Z alex
alternative - the branch should have control over how its configured, deployed, tested, torn-down, and watched for time out

### 2026-12-08T09:04:18Z orchestrator (recommendation)
**Recommended:** answer "approved". Build the recommended fix: a story's deploy takes `kluster.build` and `kluster.components` from `system-flow.yaml` at the commit it deploys, and keeps the rest of the block from main.

**Why:**

- ADR-0254 §5 already says a story's deploy runs `build`, load, and `deploy` in the story's worktree at its head. Building main's component list there contradicts that. The fix brings the build list in line with the scripts the deploy already takes from the branch.
- It is the fix I-0447's one instance names, from authstar's S-0071: the branch's components and their builds, with `flai kluster promote` still reading main's.
- `config`, `namespace`, `deploy`, `teardown`, `timeout`, and `agent_namespaces` choose the cluster and the agent's limits. Keeping them on main means no branch changes those before you accept it.
- Reading the commit rather than the worktree's file matches the commit the deploy record names. Failing on an invalid branch block, rather than falling back to main's, keeps a wrong build from passing quietly.

**Why this needs you:** how a branch's manifest is split between branch and main is a design decision not yet recorded. ADR-0254 does not settle it.

**Alternative:** take the whole `kluster:` block from the branch. It is simpler, but a branch could then change the cluster config and the agent namespace limit before acceptance.

Source: design/adrs/0254-flai-runs-one-kluster-per-project-from-the-config-its-manifest-s-kluster-block.md § 5. When flai deploys, tears down, and promotes

### 2026-12-08T09:04:44Z orchestrator
Withdrawn: my recommendation above crossed with alex's answer at 09:03:53Z and does not stand. alex's answer, recorded as D-0717, is the decision: a story's deploy takes the whole `kluster:` block from the branch, so the branch controls how it is configured, deployed, checked, torn down, and timed out. agent-S-0890 builds that alternative.

Source: design/digest/D-0717-s-0890-a-story-s-deploy-builds-kluster-build-or-kluster-components-from-its.md

### 2026-12-08T09:12:58Z agent-S-0890
Recorded (D-0717): a story's deploy and teardown take the whole `kluster:` block from the manifest at the story branch's head: `config` (the cluster name, provider, and profile its config file names at that commit), `build` or `components`, `deploy`, `teardown`, and `timeout`. `flai kluster promote` keeps main's. I am building that now.

Two parts your answer leaves open. I build my recommendation for each unless you answer otherwise:

1. **`kluster.agent_namespaces`.** flai serve counts it across every story in progress when a deploy is asked for, before any branch is read. Recommended: it stays main's. A branch raising it would only let its own deploy past a limit every other story is held to.
2. **"tested": the checks run against the namespace.** The checks list and `checks_timeout_minutes` are top-level manifest keys, not part of `kluster:` (ADR-0341), and the host can override them per project. Recommended: they stay main's in this story. Taking them from the branch changes flai serve's checks resolution, which S-0894 is changing now. That is a story of its own; I record it as an issue for you to pick at acceptance.

Answer "both as recommended", or say which part the branch should control.

### 2026-12-08T09:13:55Z orchestrator (recommendation)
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

### 2026-12-08T09:27:42Z alex
Confirmed the recommendation of 2026-12-08T09:13:55Z orchestrator.

Source: design/adrs/0292-a-story-s-agent-asks-flai-serve-to-deploy-check-and-tear-down-its-own-story-s.md § 4. How many namespaces live at once

### 2026-12-08T09:57:20Z agent-S-0890
Resolved: Built as decided. A story's deploy and teardown run with its branch's kluster: block, whole: config, build/components, deploy, teardown, and timeout. Promote, agent_namespaces, and the checks stay main's (I-0451). The change is in Cluster.AtCommit and manifest.ReadKluster (65b1760), with the design in kluster.md (fecd9d6) and the guides (2aa57f7). I-0447 is closed.
