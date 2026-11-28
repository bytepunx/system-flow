---
id: ADR-0325
title: "A move out of review stops a running rebase and resolve job, which ends stopped with the outcome left review, and a job that ends with its story out of review records left review"
status: accepted
date: 2026-11-28
supersedes: []
superseded_by: []
refines: [ADR-0313]
topics: [flai, cli, dashboard]
---

# ADR-0325 A move out of review stops a running rebase and resolve job, which ends stopped with the outcome left review, and a job that ends with its story out of review records left review

## Context

[ADR-0313](0313-rebase-and-resolve-runs-as-a-flai-serve-job-that-rebases-a-review-story-s.md) §6 says that a story that left review while its rebase and resolve job ran is left as it is. The job went on regardless. It runs `scripts/close-out.sh` in the story's worktree, which commits what is outstanding and syncs the branch, while the story's agent, once the story is back in progress, works in that same worktree. And when the job passed, `settle` recorded `stayed in review` without reading the story again, so the record said the story was ready to accept while it was in progress ([I-0396](../issues/I-0396-a-rebase-and-resolve-job-that-passes-records-stayed-in-review-without-reading.md)). In I-0396 the operator moved S-0817 out of review 43 seconds into its job, and the job ran on for 33 minutes.

S-0822 asked the operator whether a move out of review should also stop the job. TH-1274 settled it: stop.

## Decision

A move out of review stops a running rebase and resolve job, which ends stopped with the outcome `left review`, and a job that ends with its story out of review records `left review`, never `stayed in review`.

This replaces ADR-0313 §6's sentence "A story that left review while the job ran is left as it is". The rest of ADR-0313 stands.

1. **When.** At each look, flai serve's verify pass reads the state of each story whose rebase and resolve job runs. A story in any state but review stops its job. A close-out job is not stopped this way: its story's agent asked for it from the worktree and waits for its verdict.
2. **The stop.** The pass cancels the job's own context, which stops its process group, as a stop with flai serve does. A stop during the `rebase` step aborts a rebase the job's sync started, so the branch is as it was, as ADR-0313 §3 does for a conflict. A rebase the job found waiting before its sync is left as it found it.
3. **The record.** The job ends with verdict `stopped`, `stopped_at` the step it was at (`rebase` or `close-out`), outcome `left review`, and a reason that names the state the story is in, who moved it there, and when. It sends nothing back, opens no thread, and starts no agent. Its end is journalled and announces a `verified` event with verdict `stopped`, as every job's end does. A stop with flai serve still leaves the job for the next flai serve to end `interrupted`, and the time limit still ends it as before.
4. **The race.** A move made after the job's body ended and before `settle` reads the story gets the same outcome. `settle` reads the story again before it records `stayed in review`, as `sendBack` does. A story no longer in review records outcome `left review`, with the reason as above. After a passed close-out the reason also names `flai move S-nnnn review`, since the close-out passed at its head. A job whose close-out did not pass sends nothing back to a story out of review, and records `left review` too.

## Consequences

- The job no longer commits or syncs in a worktree whose story's agent works there: it stops within a second of the move.
- The record and the review page say the story left review, rather than that it stays in review ready to accept, or, for a failed job, give no outcome at all.
- A story moved out and back into review within a second may not be stopped. Its job then ends as before, and `settle` reads the story in review.
- A job stopped this way leaves the close-out's own work where its process group was stopped. The close-out commits nothing until its verify passes, so what is left is uncommitted files at most, which the agent sees in `git status`.

## Alternatives considered

- **Only record the outcome, and let the job run on.** That fixes the record but leaves the job committing and syncing beside the agent for as long as the close-out runs, 33 minutes in I-0396.
- **Stop a close-out job too.** Its story's agent asked for it and waits for its `verified` event. A move out of review by the operator then reaches the agent through the move itself, and the close-out's verdict is still of use.
- **Refuse the move while a job runs.** The operator moves a story out of review to take it back. Making them wait for a job they no longer want is the cost I-0396 records.
