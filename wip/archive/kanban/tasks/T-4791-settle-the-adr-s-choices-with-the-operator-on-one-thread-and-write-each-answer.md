---
id: T-4791
type: task
nature: research
title: Settle the ADR's choices with the operator on one thread and write each answer into the ADR
status: done
parent: S-1113
owner: alex
created: 2026-12-31T01:39:33Z
updated: 2027-01-01T01:43:03Z
transitions:
  - to: ready
    at: 2027-01-01T00:36:43Z
    by: agent-S-1113
  - to: in-progress
    at: 2027-01-01T00:36:43Z
    by: agent-S-1113
  - to: done
    at: 2027-01-01T01:43:03Z
    by: agent-S-1113
stream: S-1113
tags: [cli, dashboard, template]
touches: [design/adrs/README.md, design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md]
after: [T-4790]
usage:
  source: log
  seconds: 87
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 206
      output: 9147
      cache_read: 872873
      cache_write: 76444
      cost: 0.9699
---
# T-4791 Settle the ADR's choices with the operator on one thread and write each answer into the ADR

## Work

Criterion 2. Waits for T-4790, whose proposed ADR it puts to the operator.

Open one thread on S-1113 with every choice under the ADR's `Choices for the operator`, the recommendation first for each. Ask first whether answer 4 in E-0046's Notes is read right: the role's host action is the operator's to turn on, and from then every class of decision is on and none waits in a hold. Do not ask the other three answers again.

Mark that thread for the operator alone: `thread_open` with `operator_only`. This decision hands an agent the operator's own authority, so `flai serve` must not confirm a recommendation on it by timeout. The operator allowed the mark on TH-1796 as an exception to ADR-0345 item 2, for this one thread and no other.

Then write the narrative's state and end the session until the thread is answered. Take only the operator's answer, or their own confirmation of a recommendation.

Write each answer into the ADR's Decision, citing the thread. Move each alternative the operator declined to `Alternatives considered`. When an answer changes a part, correct the table under `The stories that build it`. The ADR stays proposed: T-4792 accepts it once its table names the stories.

## Done when

- The thread was opened marked for the operator alone, and no other thread of the story uses TH-1796's exception.
- Every choice has the operator's answer, or a recommendation the operator confirmed, on the thread, the reading of answer 4 among them.
- The ADR records each answer and cites the thread, and `Choices for the operator` holds nothing open.
- The thread is resolved, with a reason naming the answer and the commit.
- `flai check --strict` and the markdown lint pass.

## Notes
