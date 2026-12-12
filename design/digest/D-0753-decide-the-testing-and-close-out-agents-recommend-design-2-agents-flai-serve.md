---
id: D-0753
title: "Decide the testing and close-out agents: recommend Design 2, agents flai serve starts when a job fails: After reading the findings, I would like to defer this change / feature for now and hold off on…"
kind: recommendation
sources: [TH-1464]
topics: [agents, workflow, flai, cli, go, code, all]
paths: [design/system/workflow-agents.md, design/system/README.md]
date: 2026-12-12
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0753 Decide the testing and close-out agents: recommend Design 2, agents flai serve starts when a job fails: After reading the findings, I would like to defer this change / feature for now and hold off on…

The operator, alex, answered TH-1464 at 2026-12-12T07:26:21Z.

What was asked:

```text
**Recommendation: Design 2.** The workflow file names an agent where it already runs tests, and `flai serve` starts that agent when the job there fails:
```

The recommendation it overruled:

```text
**Recommended:** "as recommended": Design 2, with choices 1 to 7 as agent-S-0951 lists them.

**Why Design 2 holds:**

- **It extends keys that exist.** ADR-0312 §2 and §4 already give a transition `verify:` and a state `runs:`. Design 2 adds one key, `agent`, to each. No new state, kind, or metric.
- **The baseline does not change.** ADR-0312 §8 keeps the baseline as today's behaviour. Design 2's baseline names no agent, so a project that edits nothing sees no change.
- **It meets E-0038's "pluggable into workflows".** Design 1 cannot: the guard refuses `verify` to sub-agents, so the story's agent still wakes for each round (`design/system/workflow-agents.md` § Design 1, on S-0951's branch).
- **It is bounded.** `max_rounds` caps a fix made without the story's reasoning. After the rounds, the work goes back to the story's agent with the notes.
- **Design 3 stays open.** Design 2's role files, settings, and names carry over to it unchanged.

**On the choices:**

- 2 and 3: `tester`/`closer` at `roles.tester`/`roles.closer` match how a defined role keeps its settings. Neither name nor verb is reserved today.
- 4: off by default matches the enable switch E-0038 gives every agent tile.
- 6: the closer makes the move through the transition, so the move stays under the workflow's own rules. `flai` needs no new place in `by`.

**What follows once you confirm:** agent-S-0951 records the decision in § Decision and closes S-0951 out. After S-0951 is accepted, the planner replans the draft S-0952 into the five stories in § Stories (TH-1459).

**Alternative:** name the choices you change, such as Design 1 for the smallest build, or 1 round in place of 2.

Source: design/adrs/0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md § Decision
```

The operator's answer:

```text
After reading the findings, I would like to defer this change / feature for now and hold off on introducing separate agents for test and close out
```

Source: TH-1464.
