---
id: ADR-0349
title: "A story's kluster namespace kept from review, whose record was first made before the story last entered its active state from a waiting state, does not count against kluster.agent_namespaces, and the record gains held_since to judge it"
status: accepted
date: 2026-12-09
supersedes: []
superseded_by: []
refines: [ADR-0292]
topics: [kluster, deployment, manifest]
---

# ADR-0349 A story's kluster namespace kept from review, whose record was first made before the story last entered its active state from a waiting state, does not count against kluster.agent_namespaces, and the record gains held_since to judge it

## Context

[ADR-0292](0292-a-story-s-agent-asks-flai-serve-to-deploy-check-and-tear-down-its-own-story-s.md) §4 bounds with `kluster.agent_namespaces` how many stories in progress hold a namespace at once. Stories in review do not count. §3 keeps a story's namespace when it leaves review for in-progress, sent back by a failed deploy or checks run, or moved by anyone. §4 then says: "A story sent back from review holds its namespace whatever the count, and counts while it is in progress."

The board's in-progress WIP limit holds only for pulls. A send-back moves a story into in-progress whatever the count. So a send-back brings a namespace made in review into the count, and the stories pulled within the limit are refused.

[I-0453](../issues/I-0453-a-story-sent-back-from-review-to-in-progress-counts-against-kluster-agent.md) records it on authstar. Its in-progress limit and `kluster.agent_namespaces` were both 2. S-0097 and then S-0093 were sent back from review, each holding the namespace its review deploy made. S-0092, in progress and pulled within the limit, had torn its namespace down to deploy fresh. Its deploy request was refused at "2 stories in progress hold one already", naming S-0093 and S-0097. `flai kluster deployments` read "story namespaces live: 3 of 2". The configuration was right, and no check of it could see the fault.

## Decision

**A story's namespace kept from review does not count against `kluster.agent_namespaces`: the story last entered its state of the `active` kind from a state of the `waiting` kind, and the namespace's record was first made before that entry, as its new field `held_since` says. Every count of the limit, and every place that shows it, leaves such a namespace out and names it apart.**

This refines ADR-0292. It amends §4's clause "A story sent back from review holds its namespace whatever the count, and counts while it is in progress", and §6's record, which gains `held_since`. The rest of §4, and §1 to §3 and §5, stand.

### 1. Which namespaces count

- **Counted.** A story's namespace counts against `kluster.agent_namespaces` only while the story is in a state of the `active` kind, in-progress on the baseline, as before.
- **Kept from review, not counted.** It does not count when the story last entered that state from a state of the `waiting` kind, review on the baseline, and the namespace's record was first made before that entry. Who moved the story does not matter: flai serve's send-back for a failed deploy or checks run, another of flai's send-backs, or anyone's move. The namespace stays uncounted while it is held, deploys in place included.
- **Made again, counted.** A teardown after the send-back, and a new deploy after it, make a new namespace, whose record is first made after the entry. It counts as any.
- **By kind, not board order.** Where the story came from is judged by the state's kind, `waiting`, which is the kind §4 already leaves uncounted: stories in review do not count. A workflow that adds states is read the same way.
- **Unchanged.** A deploy request for a story whose namespace is there is never over the limit. A story with no record whose agent's deploy waits or runs counts, as before. The limit still makes no namespace and tears none down.

### 2. The record's `held_since`

- The namespace's record, `.flai-cache/kluster/deployments/s-nnnn.json`, gains `held_since`: the time the namespace's first deploy started.
- Each deploy in place carries the `held_since` it reads. A teardown that removes the record drops it.
- A record written before the field has none, and its `started_at` is read in its place. A deploy in place by the newer flai carries that time on as `held_since`.
- The entry is the story's last transition into the state of the `active` kind it stands in, from its timestamps. The namespace is kept from review when that transition came from a state of the `waiting` kind and `held_since` is before it.

### 3. Where the count is shown

- **flai serve's refusal over the limit** names only the stories whose namespaces count.
- **The state job's cluster step**, which skips a deploy when no agent namespace is available, and the look that judges it (`namespaceUnavailable`), count the same way.
- **`flai kluster deployments`** keeps its line, counting only those that count, and appends the kept stories when there are any:

  ```text
  story namespaces live: 1 of 2, kluster.agent_namespaces (S-0092); kept from review, not counted: S-0093, S-0097
  ```

- **Its `--json --with-limit`, and the host method `kluster.deployments`,** carry `kept`, the kept stories by number, beside `live` and `holding`: an empty list when there are none. `live` and `holding` count and name only those that count.
- **The dashboard's Deployments page** names the kept stories after its "N of L" line and keeps them out of the count.
- **By the project's workflow.** `flai kluster deployments` and `kluster.deployments` judge a story's state, and its kind, by the project's workflow, as flai serve does, where they read the baseline's columns before.

## Consequences

- authstar's case passes: S-0093 and S-0097 keep their namespaces uncounted, S-0092 is deployed, and the line reads 1 of 2 with the two kept stories named after it.
- More namespaces may live at once than the limit: those of stories in progress made since their last entry, up to the limit, and those kept from review. The review WIP limit bounded the kept ones when they entered review, so a send-back adds none the cluster was not already running.
- The agent of a story sent back keeps the environment it fixes the change in, and deploys in place in it without regard to the count.
- A story sent back that tears its namespace down and deploys again counts from then on. Tearing down to start fresh after a send-back costs the story its exemption.
- A record written before the field reads its `started_at` as `held_since`. A deploy in place by an older flai after a send-back writes a newer `started_at` and no `held_since`, so that namespace then counts until a teardown and a new deploy, or the story's next send-back.
- `flai kluster deployments` and `kluster.deployments` now read the project's workflow. A project whose workflow names its states otherwise sees each story in its own state, and the count agrees with flai serve's refusal.
- The operator confirmed the rule on TH-1393, in S-0896's plan.

## Alternatives considered

- **Refuse a send-back while in progress is full.** A failure's send-back cannot wait for room, and the operator's move is theirs to make.
- **Tear the namespace down on a send-back.** It reverses ADR-0292 §3. The agent loses the environment it is about to fix the change in, and each send-back costs a redeploy from nothing.
- **Raise the limit.** authstar's configuration was already right. A higher limit would stop bounding what the agents of stories in progress make.
- **Count a send-back against the in-progress WIP limit instead.** It would refuse or delay a move back that flai serve must make when a deploy or checks run fails.
