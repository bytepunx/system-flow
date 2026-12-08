---
id: T-3759
type: task
nature: remediation
title: flai serve heals the kept kubeconfig before each checks run against a story's namespace
status: done
parent: S-0891
owner: alex
created: 2026-12-08T08:51:52Z
updated: 2026-12-08T09:44:27Z
transitions:
  - to: ready
    at: 2026-12-08T09:18:32Z
    by: agent-S-0891
  - to: in-progress
    at: 2026-12-08T09:18:32Z
    by: agent-S-0891
  - to: done
    at: 2026-12-08T09:44:27Z
    by: agent-S-0891
stream: S-0891
tags: [flai, kluster, serve]
touches: [flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go]
after: [T-3757]
usage:
  source: log
  seconds: 1555
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 40
      output: 13299
      cache_read: 2878391
      cache_write: 177914
      cost: 1.8736
---
# T-3759 flai serve heals the kept kubeconfig before each checks run against a story's namespace

## Work

This task calls the heal T-3757 builds from flai serve's kluster pass, so it waits for T-3757. It changes no file of `flai/internal/kluster`, so it runs beside T-3758.

In `flai/internal/serve/kluster.go`:

- Add the heal to the pass's `KlusterRunner`, and call it from `SystemKluster` through the `Cluster` it already makes.
- `checksJob`, and the review pass's `checks`, call the heal before they read the namespace's variables (`klusterEnvWhy`). A checks run takes no job lock and runs no `kluster` today, so the heal's `kluster status` is its one new call. This covers the golden-path check of I-0446's first instance, which died at its first port-forward through the stale `KUBECONFIG`.
- `deployOnce` keeps its bring-up of an absent cluster. Its deploy is healed through `Cluster.ready`, which T-3757 changes.
- The heal's line goes in the job's log, so the agent's `kluster` event and the step's log show that the kubeconfig was written again.

Tests in `flai/internal/serve/kluster_test.go`, with the pass's fake `Kluster` given the heal:

- A checks job calls the heal before the checks run.
- A heal that fails ends the checks job `failed` with the heal's error, and runs no check.

## Done when

- The pass heals before every checks run it starts, and its fake records the call.
- The tests above pass, and `flai test` passes on the changed paths.

## Notes
