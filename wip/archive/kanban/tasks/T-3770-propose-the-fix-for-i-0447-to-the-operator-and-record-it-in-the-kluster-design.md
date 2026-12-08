---
id: T-3770
type: task
nature: remediation
title: Propose the fix for I-0447 to the operator and record it in the kluster design
status: done
parent: S-0890
owner: alex
created: 2026-12-08T08:58:27Z
updated: 2026-12-08T09:15:59Z
transitions:
  - to: ready
    at: 2026-12-08T09:01:46Z
    by: agent-S-0890
  - to: in-progress
    at: 2026-12-08T09:01:46Z
    by: agent-S-0890
  - to: done
    at: 2026-12-08T09:15:59Z
    by: agent-S-0890
stream: S-0890
tags: [kluster, design]
touches: [design/system/kluster.md]
usage:
  source: log
  seconds: 853
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 2021
      output: 34346
      cache_read: 10094232
      cache_write: 287004
      cost: 4.5677
---
# T-3770 Propose the fix for I-0447 to the operator and record it in the kluster design

## Work

The story's goal asks for a fix proposed from I-0447's instances before any code is written. This task makes that proposal, asks the operator on a thread on S-0890, and records the answer in the design.

The cause, from the code:

- Every entry point of a story's deploy passes main's manifest to `Cluster.DeployBy` in `flai/internal/kluster/deploy.go`:
  - the CLI, `flai/cmd/kluster.go`;
  - the dashboard, `klusterDeployDo` in `flai/internal/hostapi/kluster.go`;
  - flai serve's job behind `kluster_deploy`, `deployOnce` in `flai/internal/serve/kluster.go`.
- `plan`, `builds`, and `steps` take `m.Kluster`, so the build steps and the images loaded are main's.
- The commands run in the story's worktree (`Dir: t.Dir`), but their argument lists come from main's manifest.
- Nothing reads the manifest at the branch's head.

The fix to propose, recommended first:

1. A story's deploy, `DeployBy`, reads the manifest at the commit it deploys, `git show <t.Commit>:system-flow.yaml` in the worktree. It takes `kluster.build` and `kluster.components` from it. It reads the commit, not the worktree's file, because the record names that commit and the worktree may hold changes not committed.
2. Everything else in the block stays main's: `config`, `namespace`, `deploy`, `teardown`, `timeout`, and `agent_namespaces`. They name the cluster and what a story's agent may do there, which a branch must not change before acceptance.
3. A branch whose block is invalid, such as `build` and `components` both set or a component with no build, fails the deploy before its first build, naming the key, as `flai check` does.
4. A branch whose manifest has no `kluster:` block, or cannot be read at the commit, builds main's. Main's block is required for a deploy to run at all.
5. `flai kluster promote` and the default namespace keep main's block.

The alternative: read the whole `kluster:` block from the branch, `deploy` and `teardown` included. It is simpler, but it lets a branch change the cluster's config and the agent's limits before the operator accepts it.

Ask on a thread on S-0890 with `thread_open`. Wait for the answer. Then write what the operator decided into `design/system/kluster.md`:

- § The steps and their variables: where a story's builds come from.
- § Commands (S-0577, S-0578): the `deploy` row.

Cite I-0447 and the thread.

## Done when

- The operator has answered the thread on S-0890 that proposes the fix.
- `design/system/kluster.md` describes the decided fix in the two sections above, or in those the answer keeps.
- The narrative's `## Decisions` names the thread and the answer.

## Notes
