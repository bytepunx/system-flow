---
id: T-3923
type: task
nature: remediation
title: Write the ADR and update the design and docs for the drain, the moved head, the wait report, and the dry run
status: done
parent: S-0923
owner: alex
created: 2026-12-09T18:11:25Z
updated: 2026-12-09T20:07:22Z
transitions:
  - to: ready
    at: 2026-12-09T20:03:43Z
    by: agent-S-0923
  - to: in-progress
    at: 2026-12-09T20:03:44Z
    by: agent-S-0923
  - to: done
    at: 2026-12-09T20:07:22Z
    by: agent-S-0923
stream: S-0923
tags: [serve, upgrade, kluster, flai]
touches: [design/adrs/README.md, design/system/kluster.md, design/system/workflow.md, design/system/flai-cli.md, docs/users/flai.md, docs/operators/index.md, docs/operators/runbooks/update.md]
after: [T-3919, T-3920, T-3921, T-3922]
usage:
  source: log
  seconds: 218
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 500
      output: 20813
      cache_read: 3459962
      cache_write: 198170
      cost: 2.2413
---
# T-3923 Write the ADR and update the design and docs for the drain, the moved head, the wait report, and the dry run

## Work

Write one ADR with `flai adr new` and accept it. It refines ADR-0320 and ADR-0335. It records four decisions:

- The drain starts a kluster job that a running job waits on, and counts it.
- A state job whose branch moved off its head ends `moved`, and one starts at the new head.
- A wait past 15 minutes is reported on one thread to the operator alone.
- `flai accept --dry-run` gives the chain of waits.

The ADR index `design/adrs/README.md` is generated. The ADR file's name comes from `flai adr new`, so the story keeps the `design/adrs` folder touch and `flai task done` widens this task's touches to it.

Update the documents that describe what changed, each in its own section:

- `design/system/kluster.md` § Waiting and failures (S-0660), whose upgrade-drain text changes, and § flai serve (S-0579).
- `design/system/workflow.md` § What a state's runs starts (S-0810), for the `moved` outcome and the new job.
- `design/system/flai-cli.md` § The close-out job and § The acceptance gate.
- `docs/users/flai.md` § The close-out job and § Accept and release, for the dry run's chain.
- `docs/operators/index.md` § Close-out jobs (S-0546) and § Keeping the host's flai current. Add the wait thread and the drain's exception.
- `docs/operators/runbooks/update.md` § flai: what a drain waits for, and what to do when it does not end.

Name no story in backlog or ready on a design or docs line (`docs.unstarted-story`).

Waits for T-3919, T-3920, T-3921, and T-3922. It describes what they built, with the outcome names and messages as they wrote them.

## Done when

- The ADR is accepted and listed in `design/adrs/README.md`.
- Each section above describes the behaviour as built.
- `flai check --strict` and the markdown lint pass on the changed paths.

## Notes

Layer 4.
