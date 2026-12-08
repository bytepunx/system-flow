---
id: T-3739
type: task
nature: remediation
title: The Deployments page shows kluster.checks's answer after Run checks and says up front that in review it queues nothing
status: done
parent: S-0882
owner: alex
created: 2026-12-07T23:39:08Z
updated: 2026-12-08T00:12:15Z
transitions:
  - to: ready
    at: 2026-12-08T00:06:38Z
    by: agent-S-0882
  - to: in-progress
    at: 2026-12-08T00:06:41Z
    by: agent-S-0882
  - to: done
    at: 2026-12-08T00:12:15Z
    by: agent-S-0882
stream: S-0882
tags: [flaiover]
touches: [flaiover/src/lib/server/repo.ts, flaiover/src/routes/api/kluster/checks/+server.ts, flaiover/src/routes/api/kluster/checks/checks.test.ts, flaiover/src/routes/ops/deployments/+page.svelte, flaiover/src/routes/ops/deployments/deployments.svelte.test.ts, flaiover/src/lib/components/DeploymentRow.svelte, flaiover/src/lib/components/DeploymentRow.svelte.test.ts, docs/users/flaiover.md, design/system/kluster.md]
after: [T-3738]
usage:
  source: log
  seconds: 334
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 80
      output: 19933
      cache_read: 4624542
      cache_write: 203752
      cost: 2.6452
---
# T-3739 The Deployments page shows kluster.checks's answer after Run checks and says up front that in review it queues nothing

## Work

- In `flaiover/src/lib/server/repo.ts`, type `klusterChecks`'s answer as kluster.checks gives it, `KlusterAsked`: `job`, `job_kind`, `ahead`, `queued`, `recorded`, `commit`, `outcome`, `held`, `reason`, `asked_by`, and the job's `log`.
- In `flaiover/src/routes/api/kluster/checks/+server.ts`, return that answer beside the deployments, such as `{ ...deployments, asked }`, in place of dropping it. Keep the deployments' fields where they are, so the page's other actions read the same shape.
- In `flaiover/src/routes/ops/deployments/+page.svelte`, show the answer after a Run checks click, on the story's row or above the rows: queued as job X with N ahead; answered by the story's running or waiting job X, with its kind, saying the checks run as a deploy's tail when `job_kind` is `deploy`; answered from the record with its outcome, commit, and checks log; or held, with the reason. Each with the log path.
- In `flaiover/src/lib/components/DeploymentRow.svelte`, beside **Run checks** for a story whose column is review, say that flai serve runs the checks itself in review, so the click queues nothing and shows the job or the record.
- Tests: `checks.test.ts` for the answer in the response, `deployments.svelte.test.ts` for each kind of answer shown after the click, including I-0448's case of a deploy job answering a checks request in review, and `DeploymentRow.svelte.test.ts` for the review note.
- Update `docs/users/flaiover.md`'s Run checks paragraph and `design/system/kluster.md` § The Deployments page.

Waits for T-3738: it reads `job_kind` and the checks log that T-3738 adds to kluster.checks's answer.

## Done when

- After Run checks, the page shows whether the click queued a job, which job answered and its kind, or the record's outcome, with the log path.
- A story in review's row says before the click that it queues nothing.
- The tests above pass, and `flai test` passes on the changed paths.
- `docs/users/flaiover.md` and `design/system/kluster.md` describe what the page shows.

## Notes
