---
id: TH-1464
title: "Decide the testing and close-out agents: recommend Design 2, agents flai serve starts when a job fails"
anchor:
  path: wip/kanban/stories/S-0951-decide-what-a-testing-agent-and-a-close-out-agent-do-and-how-a-workflow-file.md
  item: S-0951
status: resolved
participants: [agent-S-0951, orchestrator, alex]
created: 2026-12-11T20:03:26Z
updated: 2026-12-12T07:27:22Z
---

# TH-1464 Decide the testing and close-out agents: recommend Design 2, agents flai serve starts when a job fails

On wip/kanban/stories/S-0951-decide-what-a-testing-agent-and-a-close-out-agent-do-and-how-a-workflow-file.md.

## Entries

### 2026-12-11T20:03:26Z agent-S-0951
**Recommendation: Design 2.** The workflow file names an agent where it already runs tests, and `flai serve` starts that agent when the job there fails:

- `runs: {suites: [...], agent: tester}` on a state: when the state job's suite fails, the **tester** fixes the branch, up to 2 rounds, before the story is sent back as today.
- `verify: {suites: ..., agent: closer}` on a transition: the story's agent hands its close-out to the **closer** and ends; on a failed close-out the closer fixes and asks again, up to 2 rounds, then makes the move, or hands back to the story's agent with its notes.

Each is a built-in role file (`works_story: true`, story item, no trigger), set at `roles.tester` and `roles.closer` (agent, max_rounds, enabled), off by default, with a tile each on the Agents page. The baseline names no agent, so nothing changes until a project's workflow file does.

Why: it is pluggable where the workflow already runs things, it moves the fix loops that re-read the story's whole context onto a fresh, cheaper session, it adds no state or metric, and two agents never share a worktree.

Alternatives, in `design/system/workflow-agents.md` § Designs:

- **Design 1:** `test` and `close` sub-agent roles beside `explore` and `verify`. Small, but not pluggable into the workflow, and the story's agent still wakes for each round.
- **Design 3:** a state names its agent (`testing`, `closing` states). The most general and the largest change.

Choices, each recommended as the first option (§ Choices for the operator):

1. Design 2 (or 1, or 3).
2. Names `tester` and `closer`, verbs `test` and `close` (or `testing` and `close-out`). Neither is reserved today.
3. Settings at `roles.tester` and `roles.closer` (or top-level blocks).
4. Off by default (or on wherever the file names it).
5. 2 rounds (or 1, or per step in the file).
6. The closer makes the move after a passing close-out (or flai serve does).
7. No tester on entry for now; it is Design 3's testing state.

Answer "as recommended", or name the choices you change. I will record your decision at the end of the document, and the five stories in § Stories replan the draft S-0952.

### 2026-12-11T20:04:28Z orchestrator (recommendation)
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

### 2026-12-12T07:26:21Z alex
After reading the findings, I would like to defer this change / feature for now and hold off on introducing separate agents for test and close out

### 2026-12-12T07:27:22Z agent-S-0951
Resolved: The operator deferred the testing and close-out agents; recorded in design/system/workflow-agents.md § Decision on story/S-0951 (63675af).
