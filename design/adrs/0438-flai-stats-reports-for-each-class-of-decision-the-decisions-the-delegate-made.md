---
id: ADR-0438
title: "flai stats reports for each class of decision the decisions the delegate made in the window, those the operator overruled, and the rate, all by the date of the decision"
status: accepted
date: 2027-01-02
supersedes: []
superseded_by: []
refines: [ADR-0433]
topics: [metrics, orchestration, threads, cli, dashboard]
---

# ADR-0438 flai stats reports for each class of decision the decisions the delegate made in the window, those the operator overruled, and the rate, all by the date of the decision

## Context

[ADR-0433](0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md) has the delegate decide threads in the operator's place. Each decision is of one or more of nine classes, and the operator can turn a class off. To judge which classes to leave on, they need to see where the delegate decides as they would and where it does not. Section 12 of that ADR defines the overrule rate for it, and asks the story that builds it to write this ADR, since `design/system/metrics.md` changes only with one.

Section 12 gives the quotient, the date it is counted by, and what a class with no decisions shows. It leaves open what happens at the edges: a decision overruled after the window it was made in, one overruled twice, one of several classes, and one whose class flai does not know.

The threads hold all that is needed. flai reads a thread's decisions in one place, each with the overrule that reversed it (`threads.Thread.Decisions`), and the ledger uses the same reading.

## Decision

**`flai stats` reports under `overrules`, for each class of decision and over the window of the report, the decisions the delegate made, those of them the operator overruled, and the second divided by the first, all counted by the date of the decision.** `metrics.md` § Overrule rate holds the definition and the shape of the report. The report computes the figures, and the dashboard draws them.

| Question | Rule | Reason |
|----------|------|--------|
| What is a decision? | An entry flai reads as a decision of the delegate's. An entry in which it leaves a thread is none, and neither is one by an author named `delegate` that flai did not write as a decision | The ledger lists the same ones |
| What is an overrule? | An entry flai reads as the operator's overrule of that decision, written at or before the report's now. A plain reply that disagrees is none | flai cannot tell from words whether a reply disagrees |
| When does a decision count? | When its own time is from the window's start to the report's now, both included | Each decision is then in one place, and its overrule stays with it |
| What if it is overruled after the window it was made in? | It counts as overruled in every later report whose window still holds the decision. An overrule whose decision is outside the window counts nowhere | The rate says how good the decisions of a time were, not how busy the operator was. So the rate of the same days can rise later |
| What if it is overruled more than once? | It is one overruled decision | The rate would pass 100% otherwise. flai refuses a second overrule, so only a hand edit makes one |
| What of two decisions on one thread? | They are two, each with its own overrule or none | The delegate decided twice |
| What of a decision of several classes? | It counts in each of them, and once in the total | Each class had to be on for it. So the classes can add up to more than the total |
| What of a decision of no class flai knows? | It counts in the total alone | It was made, and flai cannot say where it belongs |
| Which threads count? | Every one under `wip/threads`, whatever its status, its item, and the report's type | A finished item's decision was a decision too |
| What does a class with no decisions show? | Both its counts are 0, and it has no rate | 0% would say that the operator agreed |

The report always lists all nine classes, in ADR-0433's order, and the total. A project with no delegate has 0 in each count and no rate.

**A rate is never shown without its count of decisions**, in the terminal, in the chart, or in its table. One overrule of two decisions and ten of twenty are both 50%, and only the second says much. Where the rates are drawn, the page also says that a decision nobody looked at counts as not overruled.

### What to compare it with

Before the delegate, this project's operator departed from 14 of about 120 recommendations, about 12%. That counts their answers to recommendations alone. The delegate also answers threads with no recommendation, and it may overrule one itself. So the 12% is a guide, and not the same measure.

## Consequences

- The operator sees, class by class, where the delegate departs from them, and can turn that class off.
- A low rate does not prove that the decisions were right. flai cannot tell which ones the operator read.
- An operator who replies on a decided thread in place of overruling is not counted, so the rate then reads low.
- A report made again later can give a higher rate for the same days.
- With few decisions in a class, its rate jumps with each overrule. The count beside it shows that.

## Alternatives considered

- **Count an overrule by its own date.** An overrule would then be divided by decisions it has nothing to do with, and a week with more overrules than decisions would pass 100%.
- **Count only the decisions the operator opened.** flai cannot tell what they read. ADR-0433 declined it for the same reason.
- **Count a plain reply after a decision as an overrule.** Many such replies add a detail or agree, and flai would have to judge the words.
- **Split a decision of two classes into halves.** The counts would no longer be whole, and nobody could find the half in the ledger.
- **Show 0% for a class with no decisions.** It would look like full agreement.
- **Report the rate by the week as well.** Nobody asked for it, and a class with one or two decisions a week would show noise. A shorter or longer window shows a change.
- **Let the dashboard compute it from the ledger.** The ledger leaves out finished work after 30 days, and `flai stats` would need the same arithmetic again.
