---
id: T-3760
type: task
nature: remediation
title: The users' and operators' guides say flai heals a stale kept kubeconfig before a job, and I-0446 is closed
status: done
parent: S-0891
owner: alex
created: 2026-12-08T08:52:02Z
updated: 2026-12-08T09:45:13Z
transitions:
  - to: ready
    at: 2026-12-08T09:44:40Z
    by: agent-S-0891
  - to: in-progress
    at: 2026-12-08T09:44:40Z
    by: agent-S-0891
  - to: done
    at: 2026-12-08T09:45:13Z
    by: agent-S-0891
stream: S-0891
tags: [docs, kluster]
touches: [docs/users/flai.md, docs/operators/index.md, design/issues/I-0446-after-a-k3d-api-port-moves-flai-kluster-deploy-s-own-flai-agent-serviceaccount.md, design/issues/summary.md, design/system/kluster.md]
after: [T-3758, T-3759]
usage:
  source: log
  seconds: 33
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 28
      output: 9211
      cache_read: 1993501
      cache_write: 123219
      cost: 1.2976
---
# T-3760 The users' and operators' guides say flai heals a stale kept kubeconfig before a job, and I-0446 is closed

## Work

This task documents what T-3757, T-3758, and T-3759 built and closes the issue, so it waits for T-3758 and T-3759, the last layer of the code.

- `docs/users/flai.md` § Run a project's kluster says today to run `flai kluster up` whenever the kept kubeconfig is stale, as after the API port moves. Say that a kluster job now writes it again on its own while the cluster runs, and that `flai kluster up` stays the remedy for a stopped or absent cluster. In § A story's agent works in its namespace, say that the namespace's own kubeconfig follows the heal, if T-3758 landed.
- `docs/operators/index.md` § The kluster host action (S-0577): add the heal beside the row "A deploy finds the cluster absent".
- If T-3757 changed a command's help, run `make flai-reference` and add `docs/users/flai-reference.md` to the touches.
- Close the issue with `flai issue close I-0446 --reason "<what fixed it>"`, naming the heal, where it runs, and the tests that reproduce both instances. That writes the issue file and `design/issues/summary.md`.

## Done when

- Both guides describe the heal and no longer give `flai kluster up` as the only remedy for a moved port.
- I-0446 is closed with a reason naming the fix and its tests.
- `flai test` passes on the changed paths.

## Notes
