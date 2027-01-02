---
id: T-4945
type: task
nature: feature
title: An ADR and the metrics document define the overrule rate for each class of decision, with what counts, when, and what the report gives
status: done
parent: S-1143
owner: alex
created: 2027-01-01T02:53:04Z
updated: 2027-01-02T06:35:05Z
transitions:
  - to: ready
    at: 2027-01-02T06:34:18Z
    by: agent-S-1143
  - to: in-progress
    at: 2027-01-02T06:34:19Z
    by: agent-S-1143
  - to: done
    at: 2027-01-02T06:35:05Z
    by: agent-S-1143
stream: S-1143
tags: [cli, dashboard]
touches: [design/system/metrics.md, design/adrs/README.md, design/adrs/0438-flai-stats-reports-for-each-class-of-decision-the-decisions-the-delegate-made.md]
usage:
  source: log
  seconds: 46
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 195
      output: 9861
      cache_read: 1070753
      cache_write: 85276
      cost: 0.9978
    - model: claude-sonnet-5-6
      input: 30
      output: 11013
      cache_read: 985372
      cache_write: 160373
      cost: 0.6097
---
# T-4945 An ADR and the metrics document define the overrule rate for each class of decision, with what counts, when, and what the report gives

## Work

Define the overrule rate before anything computes it. `design/system/metrics.md` changes only with an ADR, and ADR-0433 section 12 asks this story to write it. It waits for no other task.

Write the ADR with `flai adr new`. It refines ADR-0433 and repeats section 12: for each class, over the window of the report, the decisions the operator overruled divided by the decisions the delegate made, both counted by the date of the decision. `flai adr new` names the file, so this task's touches cannot: `flai task done` adds it.

Settle there what section 12 leaves open:

| Question | Rule |
|----------|------|
| What is a decision | An entry the threads package reads as a decision of the delegate's. An entry in which it leaves a thread is none, and an entry by `delegate` without the mark is none |
| What is an overrule | An entry the same package reads as the operator's overrule of that decision, written at or before the report's now. A plain reply that disagrees is none |
| A decision overruled after the window it was made in | It counts in the window that holds the decision, so a later report can give a higher rate for the same days. An overrule whose decision is outside the window counts nowhere |
| A decision overruled more than once | One overruled decision |
| Two decisions on one thread | Two decisions, each with its own overrule or none |
| A decision that names several classes | It counts in each of them, and once in the total. So the classes can add up to more than the total |
| A decision with no class flai can read | It counts in the total alone |
| Which threads | Every one under `wip/threads`, whatever its status, its item, and the report's type |
| A class with no decision | Both counts are 0, and it has no rate |

Then give `metrics.md` a section of its own, `Overrule rate (S-1143)`, after the digest's. It holds the definitions, and the shape of the report:

- `overrules.classes[]`: one entry for each of the nine classes, in the ADR's order, with `class`, `decisions`, `overruled`, and `rate`. The rate is absent with no decisions, and not rounded.
- `overrules.total`: the same three figures over all decisions.
- `overrules` is present in every report. With no delegate every count is 0.

Say in the section that a decision nobody looked at counts as not overruled, so that a low rate proves nothing. Say also what `flai stats` prints, and when it prints nothing.

Add the row `Overrule Rate` to the Charts table: one bar for each class, its rate in percent, its counts beside it, and a line at the total's rate. `explain.test.ts` holds each chart to its row.

Record in the ADR, and not in `metrics.md`, what to compare the rate with. Before the delegate, this project's operator departed from 14 of about 120 recommendations, 12%. It counts answers to recommendations alone, so it is a guide and not the same measure.

Under Alternatives, say why the report gives no figure by the week: nobody asked for one, and a class with few decisions a week would show noise.

## Done when

- The ADR is written and gives each rule above with its reason. The index of ADRs is regenerated.
- `metrics.md` has the section and the Charts row, and says nothing the ADR does not.
- Each case the story's last criterion names has a rule: a decision overruled in a later window, one overruled twice, and a project with no delegate.
- No other definition in `metrics.md` changes.
- `flai check --strict` and the markdown lint pass on the paths.

## Notes
