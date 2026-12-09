---
id: T-3796
type: task
nature: remediation
title: judgeIn records an error exit with no question of its own as failed, and a run asked on its own notice is answered and started again
status: done
parent: S-0895
owner: alex
created: 2026-12-09T00:10:08Z
updated: 2026-12-09T00:56:56Z
transitions:
  - to: ready
    at: 2026-12-09T00:42:01Z
    by: agent-S-0895
  - to: in-progress
    at: 2026-12-09T00:42:03Z
    by: agent-S-0895
  - to: done
    at: 2026-12-09T00:56:56Z
    by: agent-S-0895
stream: S-0895
tags: [serve, agents]
touches: [flai/internal/serve/agents_launch.go, flai/internal/serve/agents_activity.go, flai/internal/serve/agents_test.go]
after: [T-3795]
usage:
  source: log
  seconds: 893
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 46
      output: 12417
      cache_read: 2836650
      cache_write: 136784
      cost: 1.6658
---
# T-3796 judgeIn records an error exit with no question of its own as failed, and a run asked on its own notice is answered and started again

## Work

Build the second rule of T-3794's ADR, and the restart of runs already stuck. It waits for T-3795, whose method on a conversation's newest notice `answeredFrom` reads, and whose change to `AwaitingOtherIn` `judgeIn` and the live-run judgement already go through.

- In `judgeIn` (`flai/internal/serve/agents_launch.go`), when `exit` is set and not 0 and neither `asking` nor `askedAnswered` finds a question of the agent's own, record the run `failed` with its exit in `why`, whatever conversations `awaitingOther` and `unanswered` list. An exit nobody saw keeps today's judgement.
- In `answeredFrom` (`flai/internal/serve/agents_activity.go`), count a conversation of `run.Conversations` whose newest entry is the run's story's own notice as answered, so a run recorded `asked` on one before this fix is started again at the next look.
- Reproduce I-0452 in `agents_test.go`: a story whose only open conversation is its own notice to a story whose agent is itself asked on a thread. Its run ending on exit 0 is not `asked` on the notice; ending on exit 1 is `failed` and restarted under `agent.auto_restarts`; a run already recorded `asked` on the notice is started again. Keep `TestATaskDoneNoticeDoesNotStartAnAgentThatEndedForAThread` and `TestOnlyNoticesDoNotAnswerARunAskingTheOperator` passing.

## Done when

- A run ending with only its own notice open is not judged `asked`.
- A run ending on a non-zero exit with no question of its own is judged `failed` and restarted under the restart limit.
- A run recorded `asked` on its own notice is started again at the next look.
- The tests reproducing I-0452 pass, and `flai test` passes on the changed paths.

## Notes
