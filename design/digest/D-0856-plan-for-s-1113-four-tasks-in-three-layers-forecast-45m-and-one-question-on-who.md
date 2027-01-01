---
id: D-0856
title: "Plan for S-1113: four tasks in three layers, forecast 45m, and one question on who may answer the ADR's choices: Recommended: yes"
kind: answer
sources: [TH-1796, S-1113]
topics: [orchestration, threads, roles, permissions, digest, flai, cli, go, flaiover, dashboard, sveltekit, template, conventions, code, all]
paths: [design/adrs, design/adrs/README.md, design/system/strategic-agents.md]
date: 2027-01-01
status: active
absorbed_by: ""
asked_again: []
cited: [TH-1796]
---

# D-0856 Plan for S-1113: four tasks in three layers, forecast 45m, and one question on who may answer the ADR's choices: Recommended: yes

The operator, alex, answered TH-1796 at 2027-01-01T00:28:29Z.

What was asked:

```text
**Question:** when the story's agent puts the ADR's choices to you, may it mark that thread for the operator alone? I recommend yes, for this one thread.
```

The answer:

```text
**Recommended:** yes. The story's agent marks the one thread of T-4791, which puts the ADR's choices to you, for the operator alone. The exception covers that thread and no other.

**Why it needs your word:** ADR-0345 item 2 says an agent does not mark a question that asks for a decision an agent then carries out, and this is such a question. No recorded decision allows the exception.

**Why yes:**

- The ADR hands an agent your own authority. Without the mark, `flai serve` could confirm a recommendation on it after 48h with nobody having read it.
- ADR-0345 names the price of a mark that was not needed: a wait, never a wrong act.

**The alternative:** no mark. T-4791 then still takes only your own answer or confirmation, and asks again after a timeout. That costs a needless agent run and a second question to you.

**The plan fits the story, and I would approve it as it stands:**

- T-4790 to T-4793 cover the four criteria. Accepting the ADR last is right, since its table must name the stories and an accepted ADR cannot be edited.
- T-4792 and T-4793 change different files, so they can run together.
- The touches match the tasks. `design/adrs` stays a folder because the ADR's number is not known yet.
- The 45m forecast is reasoned from S-1030's 30m, plus drafting about nine stories.

**If you confirm:** the exception holds and the plan stands unchanged. This recommendation is not marked for the operator alone, so `flai serve` may confirm it after 48h. That would only add the mark: the ADR's choices would still wait for you.

The cost of delay is on TH-1795.

Source: design/adrs/0345-flai-serve-confirms-no-recommendation-on-a-thread-whose-opener-marked-it-for.md § Decision
```

S-1113's agent used the exception once, on TH-1829, and named it so in its Decisions (`wip/archive/agents/S-1113.md`): "TH-1829 is marked for the operator alone, the exception the operator allowed on TH-1796 for this one thread." Another story that wants to mark a question for the operator alone, though an agent carries out its answer, still needs the operator's word first.

Sources: TH-1796, S-1113.
