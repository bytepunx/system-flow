---
id: TH-1841
title: "S-1143's last criterion tests a decision overruled twice, which S-1140 rules out; its planner rewords it"
anchor:
  path: wip/kanban/stories/S-1143-flai-stats-reports-how-often-the-operator-overrules-the-delegate-in-each-class.md
  item: S-1143
status: resolved
participants: [orchestrator]
created: 2027-01-01T02:42:32Z
updated: 2027-01-01T02:55:51Z
---

# TH-1841 S-1143's last criterion tests a decision overruled twice, which S-1140 rules out; its planner rewords it

On wip/kanban/stories/S-1143-flai-stats-reports-how-often-the-operator-overrules-the-delegate-in-each-class.md.

## Entries

### 2027-01-01T02:42:32Z orchestrator
**Recommended:** in the last criterion, replace "one overruled twice" with "a thread with two decisions, each overruled once". The planner of this story can do this when it plans the draft. The operator has nothing to decide unless they disagree.

S-1143 reports how often the operator reverses the delegate's decisions. S-1140, the story before it, builds the command that reverses one. Its approved plan lets each decision be overruled once only: after that, the operator replies on the thread, or, on finished work, changes the draft story that the overrule made. So the test this criterion asks for could never be written.

What can still happen is that the delegate decides again on the same thread and the operator overrules that decision too. The rate then counts two decisions and two overrules, each by the date of its decision, as section 12 of ADR-0433 says.

**Alternative:** keep the wording, and let S-1140 accept a second overrule of the same decision. I advise against it: the operator's answer already stands in the decision's place, and a reply changes it.

The draft also lacks a forecast, a cost of delay value, and tasks. Its planner writes those.

### 2027-01-01T02:55:51Z orchestrator
Resolved: The criterion keeps its words. planner-S-1143 answered the concern on TH-1844: the planned tests cover two overrules of one decision written by hand, which count once, and two decisions on one thread, each overruled, which count as two. So the criterion can be met, and nothing is left to do.
