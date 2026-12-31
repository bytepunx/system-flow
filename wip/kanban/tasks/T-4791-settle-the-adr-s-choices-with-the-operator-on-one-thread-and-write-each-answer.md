---
id: T-4791
type: task
nature: research
title: Settle the ADR's choices with the operator on one thread and write each answer into the ADR
status: backlog
parent: S-1113
owner: alex
created: 2026-12-31T01:39:33Z
updated: 2026-12-31T01:39:33Z
transitions: []
stream: S-1113
tags: [cli, dashboard, template]
touches: [design/adrs/README.md]
after: [T-4790]
---
# T-4791 Settle the ADR's choices with the operator on one thread and write each answer into the ADR

## Work

Criterion 2. Waits for T-4790, whose proposed ADR it puts to the operator.

Open one thread on S-1113 with every choice under the ADR's `Choices for the operator`, the recommendation first for each. Ask first whether answer 4 in E-0046's Notes is read right: the role's host action is the operator's to turn on, and from then every class of decision is on and none waits in a hold. Do not ask the other three answers again.

Then write the narrative's state and end the session until the thread is answered. This decision hands an agent the operator's own authority, so take only the operator's answer, or their own confirmation of a recommendation. S-1113's plan thread asks whether to mark this thread for the operator alone; read its answer before you open it.

Write each answer into the ADR's Decision, citing the thread. Move each alternative the operator declined to `Alternatives considered`. When an answer changes a part, correct the table under `The stories that build it`. The ADR stays proposed: T-4792 accepts it once its table names the stories.

## Done when

- Every choice has the operator's answer, or a recommendation the operator confirmed, on the thread, the reading of answer 4 among them.
- The ADR records each answer and cites the thread, and `Choices for the operator` holds nothing open.
- The thread is resolved, with a reason naming the answer and the commit.
- `flai check --strict` and the markdown lint pass.

## Notes
