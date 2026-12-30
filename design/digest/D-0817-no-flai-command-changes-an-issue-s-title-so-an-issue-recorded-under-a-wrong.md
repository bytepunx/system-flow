---
id: D-0817
title: No flai command changes an issue's title, so an issue recorded under a wrong title is recorded again under the right one and closed naming the new issue
kind: decision
sources: [S-1080, I-0583, I-0584]
topics: [cli, flai]
paths: [design/issues]
date: 2026-12-29
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0817 No flai command changes an issue's title, so an issue recorded under a wrong title is recorded again under the right one and closed naming the new issue

S-1080 recorded I-0583, on two tests of `agent.test.ts` that fail under load. Its title said both wait a fixed 20 ms, and only one does. `flai issue` has `new`, `bump`, `close`, `story`, `list`, and `summary`, and none of them changes a title.

From its Decisions (`wip/archive/agents/S-1080.md`):

```text
I-0584 takes the place of I-0583, whose title could not be put right by a command: only one of the two tests of agent.test.ts waits a fixed 20 ms.
```

It ran `flai issue new` with the right title, which made I-0584, then closed I-0583 with a reason that says it is recorded again as I-0584 and not fixed. Without those words a reader takes the closed issue for a fixed one.

Sources: S-1080, I-0583 (Remediation), I-0584.
