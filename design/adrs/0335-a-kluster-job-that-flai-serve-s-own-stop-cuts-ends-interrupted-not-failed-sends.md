---
id: ADR-0335
title: "A kluster job that flai serve's own stop cuts ends interrupted, not failed, sends nothing back, and runs or is asked again once after the restart, and the auto-upgrade drains the kluster pass's jobs as it drains the verify pass's"
status: accepted
date: 2026-11-29
supersedes: []
superseded_by: []
refines: [ADR-0292, ADR-0320]
---

# ADR-0335 A kluster job that flai serve's own stop cuts ends interrupted, not failed, sends nothing back, and runs or is asked again once after the restart, and the auto-upgrade drains the kluster pass's jobs as it drains the verify pass's

## Context

[I-0431](../issues/I-0431-a-flai-serve-restart-cancels-a-story-s-kluster-deploy-or-checks-and-the.md) lists six restarts of `flai serve` in the authstar project, from 2026-11-18 to 2026-11-29, each an auto-upgrade or another restart, that cut a kluster job. A review checks run ended `cancelled` and sent a healthy story back from review three times. A restart killed a deploy in its load step once. One killed a deploy an agent asked for, and the review-entry jobs of two more stories. One killed the promotion of main in `docker save`. One `flai serve` serves every project on the host, so each system-flow release restarts authstar's jobs too.

[ADR-0320](0320-the-auto-upgrade-drains-the-verify-pass-s-jobs-before-it-restarts-holds-new.md) has the auto-upgrade drain the verify pass's jobs and ask once more for a close-out that a restart interrupted. It leaves kluster jobs out. [ADR-0292](0292-a-story-s-agent-asks-flai-serve-to-deploy-check-and-tear-down-its-own-story-s.md) §5 ends a job that waits or runs when `flai serve` stops `interrupted` at the next start, and says "the agent asks again".

What the code does at a stop:

- A stop ends the context of each served project's kluster pass. `serve.go` builds the pass with `newKlusterPass`, which takes no `jobDrain`, so the upgrader's drain counts no kluster job.
- A check the stop cuts ends `cancelled` (`runOneCheck` in `serve/checks.go`). That is the same word as for an operator's `flai checks cancel`. `klusterPass.runChecks` keeps it in the namespace's record with `kluster.RecordChecks` and logs `kluster checks failed` as a warning. For a run a look queued, it opens the checks' failure thread and sends the story back (`sendBack`). It tests nothing about the context.
- A deploy step the stop cuts is recorded `failed` in the namespace's record, and so is the record (`Cluster.step` in `kluster/deploy.go`, "the job's time, kluster.timeout, ran out or it was stopped"). `klusterPass.deploy` then sees the stop, journals the deploy "not run, as flai serve stops", and returns. The close-out's `kluster` step fails on a deploy that failed at the head, so a story whose agent's deploy a restart cut fails its close-out.
- A deploy whose step passed writes the head's tried entry (`klusterTried`, `.flai-cache/kluster/serve/s-nnnn.json`) before its checks run. A checks run alone writes it before it runs (`klusterPass.runIn`). `lookReview` skips a head tried in the state, so a review checks run a stop cuts is never run again at that head.
- A deploy an agent asked for whose checks run the stop cut ends `failed`, since `klusterPass.deploy` tests nothing after the checks.
- A teardown the stop cuts marks the namespace's record `failed` at the teardown step. The next look queues it again.
- A promotion the stop cuts sets `repromote`, which lives in the pass's memory. A new pass promotes only for acceptances after its own start (`since`), so the promotion waits for the next acceptance.
- At the next start, `sweepAsked` in `serve/kluster_requests.go` ends each asked job left waiting or running `interrupted`, whatever its kind, with its `kluster` event, and its error says "ask for it again". Nothing asks again until the agent's next turn.

`kluster.timeout`, 30 minutes by default, bounds a deploy, and a deploy and its checks run are one job. The 45-minute bound of ADR-0320 §4 covers that.

## Decision

A kluster job that `flai serve`'s own stop cuts ends `interrupted`, not `failed`. It sends nothing back. After the restart it runs again, or it is asked for again once. The auto-upgrade drains the kluster pass's jobs as it drains the verify pass's.

1. **The cause.** `flai serve` ends each served project's kluster pass with a cause of its own (`context.WithCancelCause`), when it stops or stops serving the project. The verify pass ends a rebase and resolve job with `errLeftReview` the same way ([ADR-0325](0325-a-move-out-of-review-stops-a-running-rebase-and-resolve-job-which-ends-stopped.md)). A job reads the stop from the pass's context, never from its own context or from the outcome's word. A deploy past `kluster.timeout`, a checks run past its timeout, and an operator's `flai checks cancel` end only the job's context or write the cancel file, so each keeps the end it has today.
2. **Interrupted, not failed.** A deploy, checks run, teardown, or promotion the stop cuts ends `interrupted`:
   - In the namespace's record, the step it cut and the record's outcome are `interrupted` (`kluster.OutcomeInterrupted`), and the steps after it are `skipped`. A checks run's `checks_outcome` is `interrupted`, and so is the outcome of its run's state, which `flai checks status` reads. `kluster.ReviewNeeds` reads an interrupted deploy as needing a deploy, and interrupted checks as needing the checks. The acceptance gate reads it as not passed. The close-out's `kluster` step counts it as no failure, as it counts `cancelled`.
   - It opens no failure thread and sends nothing back from review. It logs no `kluster checks failed` or `kluster deploy failed` warning. The pass logs `kluster <kind> interrupted` (info), and the journal entry says `flai serve stopped while it ran`.
   - What the pass tried for the namespace keeps a head only for a job that ended `passed` or `failed`. A job the stop cuts leaves the entry as it stood before the job. So the next serve's first look queues the review deploy, or the checks run alone, again at the same head.
   - An asked job ends with no outcome, so that the next start ends it `interrupted` (3). A deploy whose checks run the stop cut ends this way too.
   - A cut promotion of main is kept as owed in `.flai-cache/kluster/serve/promote.json`, and so is one that waits in the queue when the stop comes. The next serve's first look queues it, as `repromote` does within one serve. A promotion that failed for a reason of its own still waits for the next acceptance.
3. **Asked again once.** `sweepAsked` treats every asked kind alike, so this covers `kluster_deploy` and `flai kluster deploy --job`, `kluster_checks` and `flai checks run --job`, and `kluster_teardown` and `flai kluster teardown --job`. When the sweep ends an asked job `interrupted` at serve's start, it writes a request for the same story, kind, and asker in the main checkout's requests folder, marked `again: true`. The job that request queues carries `again: true` in its state (`kluster.AskedJob`). The sweep writes none when the interrupted job was itself asked again, so a job is asked again at most once. It writes none when a request or a held request of the story already waits. It writes none when the story is archived or no longer in a state of the `active` kind, in-progress on the baseline, where asked jobs run (ADR-0292 §1). The interrupted end's error and its journal entry say that `flai serve` asked for the job again. The agent's `kluster` event with the outcome `interrupted` is followed by the new job's own event. A request the agent makes meanwhile is answered with the new job's id, since a story has one job at a time. A request asked again that the pass refuses gets a `kluster` event with the outcome `refused` and the reason, since no asker reads its answer.
4. **The drain.** The auto-upgrade's drain (ADR-0320 §1) counts the kluster passes' running jobs beside the verify passes', within the same 45-minute bound (§4). `newKlusterPass` takes the shared `jobDrain`, and its worker counts each job from its start to its end. While the drain holds, the worker starts no job, whether a look queued it or an agent asked for it, and the jobs queued wait. A request the pass would answer by queuing a job is held instead. The pass keeps it as `S-nnnn.<kind>.held.json` beside the request, in the folder it came from, and answers at once with `held: true`. The answer's reason names the release, and says that the job is queued once `flai serve` has restarted on it and ends with a `kluster` event. A request answered from the record, with the job of its story, or with a refusal, is answered as before. At each look for requests while no drain holds, the pass renames each held request back to `S-nnnn.<kind>.request.json` and takes it as any request, unless a request of the same story and kind waits, which is newer and wins (ADR-0320 §2, §3).
   - `kluster.Answer` gains `held`, and `Answer.Refused` is false for a held answer, as `closeout.Answer.Refused` is. `kluster.Request` and `kluster.AskedJob` gain `again`. An older flai ignores all three.
   - The MCP tools `kluster_deploy`, `kluster_checks`, and `kluster_teardown` answer a held request as an answer, not an error. `flai kluster deploy --job`, `flai checks run --job`, and `flai kluster teardown --job` print its reason and exit 0. The host methods `kluster.deploy` and `kluster.checks` answer it with `held` and its reason. An MCP server older than this reads the answer as a refusal, and its reason says the same.
   - The drain's logs name both kinds of job: `flai upgrade waits for a close-out or kluster job` (info) and `flai upgrade stops waiting for close-out and kluster jobs` (warn), with `jobs`, the number running, and `kluster_jobs`, the kluster passes' share.
5. **An operator's cancel.** An operator's `flai checks cancel` of a review checks run ends it `cancelled` and sends the story back, as today. So does a deploy or checks run past its timeout.

## Consequences

- A restart of `flai serve` no longer sends a healthy story back from review. Its deploy or checks run runs again at the same head after the restart, which costs that job's time once more.
- An auto-upgrade no longer cuts a kluster job that ends within 45 minutes. The upgrade lands at most that much later than it does today. One project's long deploy holds the upgrade for every project on the host, as a close-out does.
- A kluster job asked for during the drain waits for the restart. Its agent waits for the `kluster` event, as for any job.
- An asked job the restart still cut, past the bound, at an operator's `flai host upgrade`, or after a crash, runs again once without its agent. A second interruption is left to the agent.
- A crash leaves a record `running`, which `kluster.Deployments` shows as `interrupted`. The tried entry keeps no head for it, so the review queues it again.
- The record's outcomes and the checks outcomes gain `interrupted`. The evidence, `flai verify --last`, and the review page show it as they show the others.
- `kluster.Answer`, `kluster.Request`, and `kluster.AskedJob` gain fields, `held` and `again`, that an older flai ignores.

## Alternatives considered

- **Read every `cancelled` checks run as interrupted.** An operator's `flai checks cancel` is a decision about the run, and the send-back it makes today is wanted. Only the pass's context tells the two apart.
- **Keep the send-back, and resolve it once the run passes again.** The story would still leave review, and its agent would start on a thread about nothing.
- **Leave kluster jobs out of the drain, and rely on interrupted and asked again alone.** Every release would cut a deploy of minutes, such as eight builds and a `docker save`, and repeat it. The drain removes most cuts, and the ask again handles the rest.
- **Keep taking kluster jobs during the drain.** A project's queue runs its jobs back to back, so the drain would seldom end before the bound.
- **Keep the whole queue across a restart.** The looks queue a review's jobs again from the record and the tried entries. Only the asked jobs and the promotion need keeping, and the request asked again and `promote.json` keep them.
- **Let the agent ask again.** It does today. It loses the time until its next turn, and a deploy cut by a restart fails its close-out meanwhile.
