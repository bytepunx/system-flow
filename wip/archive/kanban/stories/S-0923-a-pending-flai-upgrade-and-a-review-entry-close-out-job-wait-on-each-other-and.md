---
id: S-0923
type: story
nature: remediation
title: A pending flai upgrade and a review-entry close-out job wait on each other, and the job waits for a deploy at a head its branch no longer has
status: done
owner: alex
created: 2026-12-09T18:05:17Z
updated: 2026-12-09T20:19:35Z
transitions:
  - to: ready
    at: 2026-12-09T18:13:32Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-09T18:20:04Z
    by: agent-S-0923
  - to: review
    at: 2026-12-09T20:18:20Z
    by: agent-S-0923
  - to: done
    at: 2026-12-09T20:19:35Z
    by: orchestrator
tags: [serve, upgrade, kluster, close-out, flai]
topics: [flai-serve, upgrade, kluster, acceptance]
touches: [flai/internal/closeout/closeout.go, flai/internal/closeout/closeout_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go, flai/internal/serve/upgrade.go, flai/internal/serve/jobwait.go, flai/internal/serve/jobwait_test.go, flai/internal/serve/verifyjob.go, flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go, flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, flai/cmd/accept.go, flai/cmd/accept_waiting_test.go, design/adrs, design/adrs/README.md, design/system/kluster.md, design/system/workflow.md, design/system/flai-cli.md, docs/users/flai.md, docs/operators/index.md, docs/operators/runbooks/update.md, flai/internal/serve/kluster_awaited.go, design/issues/I-0459-flaiover-s-review-page-headlines-a-state-job-that-ended-as-head-moved-as-a.md, design/issues/summary.md, design/adrs/0358-the-upgrade-s-drain-starts-a-kluster-job-a-running-state-job-waits-on-a-state.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 7104
  priced_by: harness
  turns:
    - day: 2026-12-09
      ceremony: 4
      work: 80
  models:
    - model: claude-opus-5-5
      input: 4918
      output: 204717
      cache_read: 34031884
      cache_write: 1949184
      cost: 22.0449
  strategic:
    - kind: planner
      seconds: 468
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 66
          output: 30593
          cache_read: 2962266
          cache_write: 146665
          cost: 0.2084
        - model: claude-opus-5-5
          input: 92
          output: 34344
          cache_read: 7438266
          cache_write: 196110
          cost: 3.7438
    - kind: orchestrator
      seconds: 238
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 82
          output: 605
          cache_read: 3003481
          cache_write: 444598
          cost: 1.1703
        - model: claude-sonnet-5-5
          input: 6
          output: 55
          cache_read: 46490
          cache_write: 44451
          cost: 0.0767
cost_of_delay:
  inputs:
    time_lost_per_cycle: 40m
    by: orchestrator
    at: 2026-12-09T18:06:45Z
  value: 100
  by: planner-S-0923
  at: 2026-12-09T18:12:13Z
forecast:
  duration: 4h
  delivery: 2026-12-10T09:00:00Z
  basis: "Raised from flai's 1h5m: three serve mechanisms, a job-record field, a preview chain, an ADR, and six docs sections, as S-0922's 4h; delivery is flai's pull-order play-out moved by the 2h55m added."
  by: planner-S-0923
  at: 2026-12-09T18:12:13Z
finalized:
  by: orchestrator
  at: 2026-12-09T18:13:05Z
---
# S-0923 A pending flai upgrade and a review-entry close-out job wait on each other, and the job waits for a deploy at a head its branch no longer has

## Goal

Stop a pending flai upgrade and a story's review-entry close-out job from waiting on each other forever. In signet on 2026-12-09, S-0079 sat in review for 38 minutes (17:24 to 18:02 UTC) with its deploy never started, until the operator sent it back by hand.

What happened, from `~/.flai/serve/serve.log` and `.flai-cache/verify/jobs/S-0079.state.log` in signet:

1. 17:24:04: S-0079 entered review at `90fea69`. flai serve started state job `S-0079-20261209T172404Z`, which rebased the branch and then waited "for flai serve's kluster pass to record the deploy of S-0079 at 90fea6956561".
2. 17:24:06: flai serve (1.115.40, newest 1.115.41, later 1.115.43) logged "flai upgrade waits for a close-out or kluster job", `jobs: 3`. The S-0079 state job was one of them.
3. 17:24:48, 17:25:48, 17:29:48: "kluster jobs queued: deploy S-0079", never followed by "kluster deploy started". While the upgrade was pending, new kluster and close-out requests were held ("kluster request held ... newest 1.115.42" for spotter S-0051 at 17:46; "close-out request held" for kluster S-0003 and S-0004).
4. The upgrade waited for the state job, the state job waited for the deploy, and the deploy was held for the upgrade. The operator's forced install of 1.115.43 changed nothing: the running serve stayed on 1.115.40.
5. Meanwhile story/S-0079 was rewritten to a new head (`77498de`). The state job kept waiting for a deploy at `90fea69`, which no deploy could record any more, since the kluster pass deploys the branch's current head.
6. 18:01:44: the operator sent S-0079 back to in-progress (TH-0114). The state job ended failed ("left review before ... recorded its deploy"), the upgrade ran at 18:02:46, and the next state job deployed, checked and passed at the new head in one minute.

Two defects:

- **Upgrade drain deadlock.** The drain holds kluster jobs while it waits for close-out jobs, and a close-out job's kluster step can wait on one of those held kluster jobs.
- **State job pinned to a dead head.** A review-entry job waits for a deploy at the head it started at, even after the branch has moved to a head that does not contain it.

## Acceptance criteria

- [x] While an upgrade waits, a kluster job that a running close-out or state job waits on is started, not held; or the upgrade does not wait for a job that waits on a held one. With a test: an upgrade pending while a state job waits on its deploy ends with the deploy run and the upgrade done
- [x] A state job whose story's branch moves to a head that does not contain the job's head ends, saying so, and a new state job starts at the new head, instead of waiting for a deploy at a head the kluster pass will not deploy. With a test
- [x] A state or close-out job that has waited on another job past a limit is reported on its story's thread and to the operator, naming what it waits on, rather than waiting without a word
- [x] `flai accept --dry-run` names the job a blocked acceptance waits on and what that job waits on, as far as the chain goes

## Tasks
- T-3918 Record in a job's record what it waits on, and since when
- T-3919 Start, during an upgrade's drain, a kluster job that a running state job waits on
- T-3920 End a state job whose story's branch moved off its head, and start one at the new head
- T-3921 Name in flai accept --dry-run the job a blocked acceptance waits on and what that job waits on
- T-3922 Report a state or close-out job that has waited on another job past a limit, on its story's thread and to the operator
- T-3923 Write the ADR and update the design and docs for the drain, the moved head, the wait report, and the dry run

## Notes

Found while unsticking signet S-0079 on 2026-12-09, after the send-back loop recorded in S-0922. The workaround was to send the story back from review by hand, which ends its state job and so frees the upgrade.

### Planning

Where the deadlock lives today. This is the explorer's read of the main checkout:

- The drain is `jobDrain` and `upgrader.drained` in `flai/internal/serve/upgrade.go`. It counts close-out and state jobs (`verifyPass.track` in `verifyjob.go`) and kluster jobs. It waits while any runs, for at most `upgradeDrainLimit` (45 minutes). While it waits, `beginKluster` fails, so `klusterPass.next` in `flai/internal/serve/kluster.go` starts no queued job.
- The state job's cluster step is `awaitKluster` in `flai/internal/serve/statejob.go`. It fixes the head once and polls `klusterSaid`, which passes only on a record at that head. Nothing checks whether the branch moved. `lookReview` in `kluster.go` deploys the branch's current head.
- The close-out's own `kluster` step (`flai/internal/verify/kluster.go`) only reads the record and waits on nothing. So in criteria 1 and 3, "close-out job" means the job records `closeout.Job` holds, state jobs among them. No task changes `flai verify`.
- No job records what it waits on. The wait shows only as a log line in `S-nnnn.state.log`. `flai accept --dry-run` (`preview.AcceptWith` in `flai/internal/preview/accept.go`) gives a running job only as the note `VerifyRunning`, not as a blocker, and names nothing it waits on.

Approach for criterion 1: its first option. A kluster job that a running state job waits on is started during the drain and counted in it, so the upgrade waits for it and then runs. The second option, leaving such a job out of the drain's count, would restart serve under a job that still waits. The story's agent may choose otherwise and says why in its narrative.

Touches, and where each came from:

- `flai/internal/closeout/closeout.go`, `closeout_test.go`: design. The job record gains what a job waits on, which criteria 3 and 4 read.
- `flai/internal/serve/statejob.go`, `statejob_test.go`: declared by the goal, the state job's wait (criteria 2 and 3). Co-change with `upgrade.go` and `kluster.go`.
- `flai/internal/serve/kluster.go`, `kluster_test.go`: design, `next` and the queue the drain holds (criterion 1). Co-change at 25%.
- `flai/internal/serve/upgrade.go`, `upgrade_test.go`: declared by the goal, the drain (criterion 1).
- `flai/internal/serve/jobwait.go`, `jobwait_test.go`: layout, a new file for the watch that reports a long wait (criterion 3), so that it can be written beside the state job's change.
- `flai/internal/serve/verifyjob.go`: layout, the verify pass's look, which runs the watch.
- `flai/internal/sendback/sendback.go`, `sendback_test.go`: design, the state job's thread helpers (`Thread`, `StateJobTitle`) that the report reuses.
- `flai/internal/preview/accept.go`, `accept_test.go`, `flai/cmd/accept.go`: co-change (33%, 25%), the dry run's blockers and their printing (criterion 4). `flai/cmd/accept_waiting_test.go`: layout, a new test file beside the other `accept_*_test.go`.
- `design/adrs`, `design/adrs/README.md`: layout, the new ADR and its generated index. `design/adrs` is kept as a folder touch: the ADR's number and file name come from `flai adr new` only when the docs task runs, so no task can name it yet.
- `design/system/kluster.md` (§ Waiting and failures, § flai serve), `design/system/workflow.md` (§ What a state's runs starts), `design/system/flai-cli.md` (§ The close-out job, § The acceptance gate), `docs/users/flai.md` (§ The close-out job, § Accept and release), `docs/operators/index.md` (§ Close-out jobs, § Keeping the host's flai current), `docs/operators/runbooks/update.md` (§ flai): design, where the drain, the state job, and the acceptance preview are described.

Tag `flai` added: the story delivers to the flai component, as `flai check`'s `story.component-tag` asks. Topic `acceptance` added for the dry run's task.

Left out of `flai touches suggest`'s list: `docs/users/flai-reference.md` (17%) and `docs/operators/settings.md` (9%), since the plan adds no flag and no setting; the limit of criterion 3 is a constant. Also left out: `flai/internal/serve/checks.go` and `flai/internal/kluster/deploy.go`, since the deploy and the checks run as they do today. The story's agent adds any of them if a task changes it.

No `after`: the story reads nothing another open story writes. S-0922 (`flai/cmd/accept.go`), S-0916 and S-0902 (`flai/cmd/accept.go`) work in the same files; a trial merge judges any overlap.

Figures:

- Forecast 4h, raised from `flai forecast`'s 1h5m. Its 134 s per unit over 25 touches does not weigh the work. The story changes three mechanisms in concurrent serve code: the drain, the state job's wait, and a new watch. It also adds a field to the job record, a preview chain, an ADR, and six design and docs sections. S-0922 has a similar shape (four mechanisms and an ADR) and was forecast at 4h. Delivery 2026-12-10T09:00:00Z is flai's play-out of the pull order (06:01) moved by the 2h55m added, rounded up.
- Cost of delay 100 USD a week stands as `flai cod` gives it: 40m lost per weekly cycle at 150 USD an hour. The input is the one the orchestrator set on TH-1428 at the planner's recommendation.

### Accepted by the orchestrator

- Verified: d80b7453f1ef68829cf93d323dfd1d7b98a227ae
- At: 2026-12-09T20:19:35Z

Verdict: S-0923 meets all four acceptance criteria with tests, stays within its touches, and has its ADR and docs; the close-out passed at d80b745.
- 1: flai/internal/serve/kluster_awaited.go, flai/internal/serve/kluster.go, flai/internal/serve/upgrade.go, flai/internal/serve/kluster_test.go
- 2: flai/internal/serve/statejob.go, flai/internal/serve/kluster_awaited.go, flai/internal/closeout/closeout.go, flai/internal/serve/statejob_test.go
- 3: flai/internal/serve/jobwait.go, flai/internal/serve/verifyjob.go, flai/internal/sendback/sendback.go, flai/internal/closeout/closeout.go, flai/internal/serve/jobwait_test.go, flai/internal/serve/statejob_test.go, flai/internal/closeout/closeout_test.go, flai/internal/sendback/sendback_test.go
- 4: flai/internal/preview/accept.go, flai/cmd/accept.go, flai/internal/preview/accept_test.go, flai/cmd/accept_waiting_test.go
