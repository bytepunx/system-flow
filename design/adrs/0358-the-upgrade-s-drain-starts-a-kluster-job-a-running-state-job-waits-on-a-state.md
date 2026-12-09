---
id: ADR-0358
title: "The upgrade's drain starts a kluster job a running state job waits on, a state job whose story's branch moved off its head ends as head moved and is started again at the new head, a job that waits on another past 15 minutes is reported to the operator, and flai accept --dry-run names what a blocked acceptance waits on"
status: accepted
date: 2026-12-09
supersedes: []
superseded_by: []
refines: [ADR-0320, ADR-0335]
---

# ADR-0358 The upgrade's drain starts a kluster job a running state job waits on, a state job whose story's branch moved off its head ends as head moved and is started again at the new head, a job that waits on another past 15 minutes is reported to the operator, and flai accept --dry-run names what a blocked acceptance waits on

## Context

In signet on 2026-12-09, S-0079 sat in review for 38 minutes with its deploy never started (S-0923). Its review-entry state job rebased the branch, then waited for flai serve's kluster pass to record the deploy of S-0079 at `90fea69`. flai serve logged "flai upgrade waits for a close-out or kluster job" two seconds later. The deploy was queued at every look and never started.

- **The drain held what it waited for.** [ADR-0320](0320-the-auto-upgrade-drains-the-verify-pass-s-jobs-before-it-restarts-holds-new.md) has the auto-upgrade wait for the verify pass's jobs, and [ADR-0335](0335-a-kluster-job-that-flai-serve-s-own-stop-cuts-ends-interrupted-not-failed-sends.md) §4 has it wait for the kluster pass's and start no kluster job meanwhile. A state job's cluster step (`awaitKluster` in `serve/statejob.go`) waits on a kluster job. So the upgrade waited for the state job, the state job for the deploy, and the deploy for the upgrade, until ADR-0320 §4's 45-minute bound.
- **The job waited at a dead head.** story/S-0079 was rewritten to `77498de` meanwhile. The state job fixed its head once and passed only on a record at it, but `lookReview` deploys the branch's current head. No deploy could record `90fea69` any more.
- **Nobody was told.** The wait showed only as a line in `S-0079.state.log`. No job record said what a job waits on, and `flai accept --dry-run` named the running job as a note and nothing it waited on.

The operator sent the story back by hand. That ended the state job, the upgrade ran, and the next state job deployed, checked and passed in a minute.

## Decision

The upgrade's drain starts a kluster job that a running state job waits on, a state job whose story's branch moved off its head ends as `head moved` and is started again at the new head, a job that waits on another past 15 minutes is reported to the operator, and `flai accept --dry-run` names what a blocked acceptance waits on.

### 1. A job's record says what it waits on

`closeout.Job` gains `waits_on` (`closeout.JobWait`): `kind`, `kluster deploy` or `kluster checks`; `story`; `commit`, the head the job waits for a record at; `since`; and `held`, the release whose upgrade holds the kluster pass's jobs while it does. A state job writes it as its cluster step starts to wait, writes it again when `held` changes, and clears it when the step ends. An older flai ignores the field.

### 2. The drain starts a kluster job a running state job waits on

While the drain holds (ADR-0335 §4), the kluster pass's worker still starts a queued job that a running state job's record waits on (`klusterPass.awaited`): one of the same story at exactly the commit it waits on. A deploy meets a wait on a deploy or on checks; a checks run alone meets only a wait on checks. The drain counts the job (`jobDrain.beginAwaited`), so the upgrade waits for it as it waits for the state job, and then runs. The pass logs `kluster job started during the upgrade's drain` with the kind, story, head, and state job. Every other job, and every request an agent makes, is held as ADR-0335 §4 says.

### 3. A state job whose branch moved ends as head moved

At each poll the cluster step reads the story branch's head (`kluster.StoryHead`), the one the kluster pass deploys. When it is no longer the job's head, the step ends skipped and the job ends with the verdict `stopped`, stopped at that step, and the outcome `head moved`, saying from which head to which. A fast-forward ends it too, since the pass deploys the new head and no record at it is at the old head. The job sends nothing back and opens no thread. The verify pass's next look starts a state job for the entry at the new head, as it does for an entry with no job.

### 4. A long wait is reported to the operator

A running state or close-out job whose record has waited on another job for 15 minutes or more gets a thread on its story by `flai serve`, marked for the operator alone ([ADR-0345](0345-flai-serve-confirms-no-recommendation-on-a-thread-whose-opener-marked-it-for.md)), titled `S-nnnn's state job <id> waits on another job`. It names the job, what it waits on and since when, why it may not end soon (the upgrade that holds the kluster pass's jobs, or no record yet), and what the operator can do: read `flai kluster deployments` and `flai checks status`, commit on the branch, or send the story back. The verify pass looks every minute. It opens one thread per job and wait. It resolves the thread, saying how, once the job waits on something else or nothing, or ends. It does not open again a thread the operator resolved. The title is no send-back title, so no agent is started on it.

### 5. The dry run names the chain

`preview.Acceptance` gains `waits`: while the acceptance is blocked and the story's state or close-out job runs, the chain of waits as far as the records go. Its first link is the running job and its head. Its second is what the job's record waits on. Its third is what holds that: a deploy the namespace's record shows running at the commit, the upgrade whose drain holds the kluster pass's jobs, or the kluster pass that has recorded nothing yet. `flai accept --dry-run` prints it under the blockers as `waits on:` and `  which waits on:` lines, and `--json` and the `accept` MCP tool give it. It is a note: it adds no blocker.

## Consequences

- An upgrade pending while a review-entry state job waits on its deploy now runs once the deploy and the job end, not after 45 minutes.
- A story whose branch moves in review is deployed and checked at its new head without a send-back. The ended job's record says `head moved`.
- A job that still waits past 15 minutes reaches the operator on a thread, rather than only a log line.
- The dashboard's review page does not yet show `waits_on` or `waits`, and reads a job ended as `head moved` as it reads any job that sent nothing back.

## Alternatives considered

- **Leave a job a state job waits on out of the drain's count.** flai serve would restart under a state job that still waits, and cut it.
- **Lift the drain while any state job waits.** Every other queued kluster job would run too, which ADR-0335 §4 keeps from delaying the upgrade.
- **Let the state job follow the branch to its new head.** The rebase and the suites ran at the old head, so their verdict says nothing of the new one; a new job runs them again.
- **Send the story back on a long wait.** The wait is often the upgrade's, or the cluster's, not the story's; the operator decides.
