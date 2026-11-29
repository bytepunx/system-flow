---
id: T-3681
type: task
nature: remediation
title: Decide in an ADR that a kluster job serve's own stop cancels is interrupted, not failed, is run or asked again after the restart, and that the auto-upgrade drains the kluster pass
status: done
parent: S-0862
owner: alex
created: 2026-11-29T08:52:53Z
updated: 2026-11-29T09:06:42Z
transitions:
  - to: ready
    at: 2026-11-29T08:59:31Z
    by: system-flow
  - to: in-progress
    at: 2026-11-29T08:59:31Z
    by: system-flow
  - to: done
    at: 2026-11-29T09:06:42Z
    by: agent-S-0862
stream: S-0862
tags: []
touches: [design/system/kluster.md, design/adrs/0335-a-kluster-job-that-flai-serve-s-own-stop-cuts-ends-interrupted-not-failed-sends.md, design/adrs/README.md]
usage:
  source: log
  seconds: 431
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 70
      output: 30486
      cache_read: 5369708
      cache_write: 322138
      cost: 3.4242
---
# T-3681 Decide in an ADR that a kluster job serve's own stop cancels is interrupted, not failed, is run or asked again after the restart, and that the auto-upgrade drains the kluster pass

## Work

Write the ADR with `flai adr new`, refining ADR-0320 and ADR-0292, from I-0431's instances, before any code. Decide:

- A kluster deploy, checks run, teardown, or promotion that serve's own stop cancels is told apart from a timeout and from an operator's `flai checks cancel` by the context's cause, as `verifyjob.go` does with `WithCancelCause`.
- Such a job is recorded `interrupted` in the namespace's record, opens no failure thread, sends nothing back from review, and writes no tried entry, so the next serve's look queues the review deploy or checks again at the same head; the promotion of main queues again as it does today.
- An asked job (`kluster_deploy`, `flai kluster deploy --job`, `flai checks run --job`) that `sweepAsked` ends `interrupted` at start is asked again once, marked `again`, as ADR-0320 §5 does for a close-out.
- The auto-upgrade's drain counts the kluster pass's running jobs beside the verify pass's, within the same 45-minute bound, and the pass starts no new job, review or asked, while the drain holds; an asked request is held and put back as ADR-0320 §2 and §3 hold a close-out's.
- An operator's `flai checks cancel` keeps today's behaviour, unless the plan's thread says otherwise.

Write the decision into `design/system/kluster.md`, in § Waiting and failures and § A failed deploy holds the story, each in its own paragraph. This task comes first because every later task builds what it decides.

## Done when

- The ADR is accepted with `flai adr accept` and names the cause, the interrupted outcome, the ask again, and the drain.
- `design/system/kluster.md` says what a restart does to each kluster job.
- `flai check --strict` passes.

## Notes
