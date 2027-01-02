---
id: S-1114
type: story
nature: improvement
title: The communication and documentation conventions describe the reader and give each writing rule its reason
status: ready
parent: E-0047
owner: alex
created: 2026-12-31T05:01:29Z
updated: 2027-01-02T09:43:14Z
transitions:
  - to: ready
    at: 2027-01-02T09:25:47Z
    by: orchestrator
tags: [template]
topics: [communication, documentation]
touches: [template/root/design/conventions/communication.md, template/root/design/conventions/documentation.md, design/conventions/communication.md, design/conventions/documentation.md, template/root/design/conventions/README.md, design/conventions/README.md, template/CHANGELOG.md, design/system/conventions.md, design/system/documentation-standard.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 424
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 70
          output: 29680
          cache_read: 5978984
          cache_write: 336202
          cost: 4.4793
    - kind: orchestrator
      seconds: 323
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 42
          output: 321
          cache_read: 1537731
          cache_write: 317539
          cost: 2.3642
cost_of_delay:
  value: 70.55
  by: planner-S-1114
  at: 2027-01-02T09:21:41Z
forecast:
  duration: 37m
  delivery: 2027-01-02T11:17:00Z
  basis: "Its own forecast of 37m; 2nd in the pull order with an in-progress limit of 2, behind S-1145, S-1235 and S-1240."
  by: flai
  at: 2027-01-02T09:43:14Z
finalized:
  by: orchestrator
  at: 2027-01-02T09:23:53Z
---
# S-1114 The communication and documentation conventions describe the reader and give each writing rule its reason

## Goal

Rewrite the writing rules in the communication and documentation conventions so that agents write for a reader who arrives cold.

The rules today say "refer to things via item ID", "one idea per sentence", "short sentences", and "shorter". They never say who the reader is. Agents apply them literally, and the result is short sentences full of bare IDs with nothing connecting them. The operator has to open other files, or read to the end, before the gist forms.

Claude models write better from a description of the reader than from a list of style rules, and they apply a bare rule literally where a rule with its reason gets judgement. So the rewrite describes the reader and says why each rule exists.

## Acceptance criteria

- [ ] The communication convention opens its rules by describing the reader: the operator, arriving cold after hours away, between other work, who has not seen what the agent did and does not remember what an ID stands for
- [ ] Each writing rule in the communication convention says why it exists, in a few words
- [ ] The rule on IDs says an ID is a link for the reader who wants to dig in, and that where an ID first appears in a piece, a parenthetical or an aside beside it recalls what the thing is; the rule gives one example that does this and one that does not
- [ ] The rules "one idea per sentence" and "short sentences" give way to a rule that asks for full sentences which say how they relate, with "because" and "so" kept; "leave things out rather than compressing them in" stays
- [ ] A rule says a report or a thread entry for the operator opens with a few lines that stand alone for the operator, with the detailed record for agents below them
- [ ] The documentation convention's "write plainly" rule agrees with the communication convention's new rules and does not repeat them
- [ ] Both conventions are themselves written as their rules ask
- [ ] The change is made in `template/` and in this repository's `design/conventions/` in the same story, and no rule that reports on failures, questions, or decisions is lost in the rewrite

## Tasks

- T-4794 The design says who reads agent prose, and that a writing rule carries its reason
- T-4795 The communication convention describes the reader and gives each writing rule its reason, in the template and here
- T-4796 The documentation convention agrees with the new communication rules and is written by them, in the template and here

## Notes

The operator asked for this in the assistant's conversation on 2026-12-30, and said of IDs: an ID is helpful because it should carry a hyperlink for a reader who wants to dig in, and a parenthetical or an aside is often what calls the subject to mind.

These are baseline rules, above the project-additions marker, so they change in the template and reach this repository's copy as a template change does.

A sample of what the rules produce today, from a story's narrative (`wip/agents/S-1100.md`), where a decision is explained by three digest entries named only by number:

```text
alex finalized the draft at 2026-12-30T14:55:50Z with the solution written in its tasks and moved it to ready, which is taken as the choice (D-0821). The ADR stays `proposed` until TH-1778 is answered, since it changes what counts as the operator's permission (D-0430). No reply on TH-1778, so that its pending recommendation can still be confirmed (D-0743).
```

What works with Claude models, as the assistant set it out for the operator. The research story of this epic checks these against sources:

1. Describe the reader and their situation; it does more than a list of rules.
2. Give each rule its reason, since a bare rule is applied literally.
3. Ask for full sentences that say why, not for short sentences.
4. Show a good example; it does more than a prohibition. Models copy examples closely, so keep each one short and say it is one case.

The earlier research (S-0413, `design/system/agent-prose.md`) proposed word budgets for each kind of text. Leave them out: a budget rewards compression, which is the fault here.

### Planning

The story declared the first four touches. The other five were added because something in each file contradicts the rewrite or has to record it.

| Touch | Source |
|-------|--------|
| `communication.md` and `documentation.md` under `design/conventions/` and `template/root/design/conventions/` | Declared |
| `README.md` in the same two folders | Layout: it says a rule's rationale, when it exists, is a link, which contradicts giving each rule its reason |
| `design/system/conventions.md` | Design and co-change: its sample convention allows "no rationale beyond a clause", and its table describes the communication convention by "one idea per sentence" |
| `design/system/documentation-standard.md` | Design: its "Language" section says to keep sentences short |
| `template/CHANGELOG.md` | Layout: a change to a baseline convention is recorded there |

No touch is a folder. Three kinds of file are left out:

- `design/system/agent-prose.md` quotes the old rules as a finding dated 2026-10-16. S-1116, this epic's research story, extends that document.
- `system-flow.lock.yaml`, the record of what the template rendered, is written by `flai upgrade`, and past changes to a convention did not touch it.
- The other files co-change lists, such as `docs/users/flai.md` and `work-management.md`, changed beside these when a command or the whole baseline changed, and hold none of these rules.

The story names no other story in `after`, because it reads no other story's output. S-1116 may later correct the wording, and this story does not wait for that.

The plan was revisited on 2027-01-02. Since it was first written, S-1142, the story that set the rules for summing up a decision, added the section `Decision summaries` to the communication convention. T-4794 and T-4795 now say that the section stays as it is, because it already gives its reasons and `flai thread decide` enforces its limits. The touches did not change.

- **Forecast, 37m:** flai's figure for the nine touches, unchanged. It was 26m for the four declared. Two stories that changed mostly conventions and design text took about as long: S-0977, which wrote down that the operator works through flaiover, took 29m, and S-1088, which corrected two agent-facing files, took 37m. flai rewrites the delivery date as the pull order changes.
- **Cost of delay, 70.55 USD a week:** flai's figure, unchanged. The epic, E-0047, loses 1h30m a week to prose that is hard to follow, which is 225 USD a week at 150 USD an hour. The delegate set that input on TH-1798, this plan's thread, in place of the 3h first recommended, because it now answers many of the threads the operator used to read. This story's share is its 37m of the 1h58m forecast over the epic's three open stories. The share moves if S-1115 or S-1116 gets another forecast.
