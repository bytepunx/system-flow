---
id: E-0045
type: epic
nature: improvement
title: "Threads and criteria settle while a story is in progress: every answer reaches the agent that owns its thread, and review holds nothing that only review settles"
status: done
owner: alex
created: 2026-12-24T17:00:50Z
updated: 2026-12-30T06:11:42Z
transitions:
  - to: ready
    at: 2026-12-28T19:41:04Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-28T19:41:12Z
    by: agent-S-1061
  - to: review
    at: 2026-12-30T06:02:58Z
    by: flai
  - to: validate
    at: 2026-12-30T06:02:58Z
    by: flai
  - to: done
    at: 2026-12-30T06:11:42Z
    by: orchestrator
tags: [cli, dashboard, conventions]
topics: [threads, acceptance, workflow, strategic-agents, testing]
usage:
  source: sum
  seconds: 90289
  priced_by: harness
  turns:
    - day: 2026-12-28
      ceremony: 25
      work: 320
    - day: 2026-12-29
      ceremony: 20
      work: 571
    - day: 2026-12-30
      ceremony: 2
      test_runs: 2
      work: 211
  subagents:
    - type: claude
      runs: 5
      calls: 193
      cost: 16.1915
      last: 2026-12-29T12:35:52Z
    - type: fork
      runs: 2
      calls: 77
      cost: 7.5125
      last: 2026-12-29T07:40:08Z
    - type: general-purpose
      runs: 50
      calls: 1644
      cost: 93.8296
      last: 2026-12-30T02:35:56Z
    - type: verifier
      runs: 12
      calls: 129
      cost: 7.3774
      last: 2026-12-30T05:56:46Z
  models:
    - model: claude-opus-5-5
      input: 21713
      output: 1920574
      cache_read: 407328705
      cache_write: 19039775
      cost: 229.338
    - model: claude-opus-5-6
      input: 1925
      output: 60885
      cache_read: 17410096
      cache_write: 562038
      cost: 9.2019
    - model: claude-sonnet-5-6
      input: 290
      output: 148397
      cache_read: 13303271
      cache_write: 1824988
      cost: 7.3774
  strategic:
    - kind: planner
      seconds: 12332
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 496
          output: 185820
          cache_read: 42937897
          cache_write: 745663
          cost: 2.7486
        - model: claude-opus-5-5
          input: 732
          output: 113727
          cache_read: 150167723
          cache_write: 473092
          cost: 36.0957
        - model: claude-opus-5-6
          input: 307
          output: 248358
          cache_read: 36086602
          cache_write: 2174904
          cost: 29.5849
    - kind: orchestrator
      seconds: 4728
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 98
          output: 681
          cache_read: 3252250
          cache_write: 341387
          cost: 1.3666
        - model: claude-opus-5-6
          input: 626
          output: 4443
          cache_read: 25928886
          cache_write: 4184739
          cost: 34.6974
        - model: claude-sonnet-5-6
          input: 268
          output: 1390
          cache_read: 12668470
          cache_write: 1823501
          cost: 7.6328
---
# E-0045 Threads and criteria settle while a story is in progress: every answer reaches the agent that owns its thread, and review holds nothing that only review settles

## Outcome

1. An answer on a thread always reaches the agent that owns it: the story's agent for a thread on its story or one of its tasks, whatever state the story is in, and the opener for any other thread (the orchestrator, a planner, a role).
2. The operator's reply on a thread on a story in review sends the story back to in-progress and starts its agent on the thread, so a "criterion not met" finding is worked rather than left for the operator to settle by hand.
3. No thread stays open once its question is answered and acted on: flai or the agent resolves it.
4. A story reaches review with no thread open on it or its tasks. While a question waits on the operator, the story stays in progress and shows as awaiting the operator.
5. An agent ticks a criterion only once it has checked the criterion against the diff at the branch head, and a criterion met only in part stays unticked until it is met or the operator waives it.
6. Tests cover the failure paths a criterion implies as well as its success path.
7. The dashboard's review page shows the story's blockers as they are, without a reload, after the operator answers or resolves a thread or changes the story.

## Stories
- S-1061 The operator's reply on a thread on a story in review sends the story back to in-progress and starts its agent on the thread
- S-1062 A thread whose question is answered and carried out is resolved: its agent resolves it, flai nudges it to, and flai resolves it at the move to review
- S-1063 Any reply on a thread wakes the agent that owns it: the story's agent whatever state its story is in, and the orchestrator, planner, or role that opened it
- S-1064 An agent's tick of a criterion carries evidence, and the move to review refuses evidence that no longer holds at the branch head
- S-1065 Story agents test the failure paths each criterion implies as well as its success path, and the planner and reviews name them
- S-1066 The review page reads the story's blockers again, with no reload, when a thread on it is answered or resolved or the story changes, and resolves a blocking thread in place
- S-1067 A story reaches review with no thread open on it, shows as awaiting the operator while one waits, and flai's send-back thread resolves when the story goes back to review, ending S-1029's deadlock
- S-1069 The story's agent has its verifier check every criterion at the branch head before each move to review, and never ticks a criterion met only in part
- S-1081 A reply written while its thread's owner runs, and not read before that run ends, starts the owner again

## Notes

The operator asked for this epic's stories on 2026-12-24 in the assistant's conversation c-20261224T163455Z-f827cd. They follow from an analysis of the 21 stories that went through the `validate` lane since S-1013 turned it on (2026-12-18):

- S-1032 and S-1033 were accepted with criteria their own agents had ticked but not met: S-1032's criterion 2 and S-1033's criterion 5, found by the orchestrator's verifier on TH-1623 and TH-1624. Both agents' sessions ended when the stories moved to review, and neither ran again. flai serve's `resume` (`flai/internal/serve/agents_restart.go`) starts an agent again only when it ended asking its own question, and `startSentBack` only once a story is sent back. A thread the orchestrator opens on a story in review reaches no agent, and `design/conventions/strategic-agents.md` has the orchestrator leave the story in review.
- S-1058's agent was restarted by the operator's confirmation on TH-1620, acted on it, and moved the story to review without resolving the thread. The operator resolved it by hand before accepting.
- S-1029 is stuck: flai serve's send-back thread TH-1621 says it resolves "once S-1029 is back in validate", but an open thread blocks the approval into validate (TH-1622).
- The move to review's `no-open-question` rule (`flai/internal/workitem/rules.go`) reads only the questions written by hand in the narrative's `## Open questions`, not the threads mirrored there, so a story reaches review with a thread open.
- `Review.svelte` reloads its blockers on merge, resolve, kluster, and checks events only, not on a change to a thread or to the item.
- 2026-12-28T19:41:04Z: moved to ready: follows S-1061, which moved to ready
- 2026-12-28T19:41:12Z: moved to in-progress: follows S-1061, which moved to in-progress
- 2026-12-30T06:02:58Z: moved to review: follows S-1081, which moved to validate
- 2026-12-30T06:02:58Z: moved to validate: follows S-1081, which moved to validate
- 2026-12-30T06:11:42Z: moved to done: follows S-1081, which moved to done
