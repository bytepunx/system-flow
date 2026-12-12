---
id: D-0753
title: "Decide the testing and close-out agents: recommend Design 2, agents flai serve starts when a job fails: After reading the findings, I would like to defer this change / feature for now and hold off on…"
kind: recommendation
sources: [TH-1464, S-0951]
topics: [agents, workflow, flai, cli, go, code, all]
paths: [design/system/workflow-agents.md, design/system/README.md]
date: 2026-12-12
status: absorbed
absorbed_by: "design/system/workflow-agents.md#decision"
asked_again: []
cited: []
---

# D-0753 Decide the testing and close-out agents: recommend Design 2, agents flai serve starts when a job fails: After reading the findings, I would like to defer this change / feature for now and hold off on…

The operator deferred the testing and close-out agents on TH-1464, at 2026-12-12T07:26:21Z: flai introduces no separate agent for testing or for the close-out for now.

S-0951 researched the feature for E-0038 and recommended Design 2: the workflow file names an agent on a state's `runs` and a transition's `verify`, and `flai serve` starts it when the job there fails (`tester` and `closer`, at `roles.tester` and `roles.closer`, off by default, 2 rounds). The orchestrator recommended taking it as recommended. The operator overruled both:

```text
After reading the findings, I would like to defer this change / feature for now and hold off on introducing separate agents for test and close out
```

What follows from it, as S-0951 recorded in `design/system/workflow-agents.md` § Decision:

- The story's agent keeps running the tests, asking for the close-out, and fixing what fails, on its own harness and model.
- A state's `runs` and a transition's `verify` take no `agent` key.
- `tester`, `closer`, `test`, and `close` stay unreserved.
- The designs and the five stories in that document stay as the finding a later story starts from. None is drafted, and the draft S-0952 is not replanned into them.

Sources: TH-1464, S-0951 (narrative `wip/archive/agents/S-0951.md`, § Decisions).
