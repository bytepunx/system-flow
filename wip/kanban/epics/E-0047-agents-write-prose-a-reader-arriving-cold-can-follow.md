---
id: E-0047
type: epic
nature: improvement
title: Agents write prose a reader arriving cold can follow
status: in-progress
owner: alex
created: 2026-12-31T05:01:13Z
updated: 2027-01-02T10:15:35Z
transitions:
  - to: ready
    at: 2027-01-02T09:25:47Z
    by: orchestrator
  - to: in-progress
    at: 2027-01-02T10:15:35Z
    by: agent-S-1116
tags: [template, cli]
topics: [communication, documentation]
usage:
  source: sum
  seconds: 3135
  estimated: true
  priced_by: estimate
  turns:
    - day: 2027-01-02
      test_runs: 3
      hand_edits: 2
      work: 114
  subagents:
    - type: general-purpose
      runs: 38
      calls: 58
      cost: 1.6134
      last: 2027-01-02T11:05:18Z
    - type: verifier
      runs: 5
      calls: 39
      cost: 2.1558
      last: 2027-01-02T10:50:50Z
  models:
    - model: claude-haiku-5-5
      input: 136992
      output: 11161
      cache_read: 0
      cache_write: 0
      cost: 0.1193
    - model: claude-opus-5-6
      input: 2171
      output: 220315
      cache_read: 26433261
      cache_write: 2334757
      cost: 25.2402
    - model: claude-sonnet-5-6
      input: 88
      output: 60906
      cache_read: 3233070
      cache_write: 489301
      cost: 2.1558
  strategic:
    - kind: planner
      seconds: 1490
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 251
          output: 111125
          cache_read: 22031881
          cache_write: 1547329
          cost: 19.4526
    - kind: orchestrator
      seconds: 1200
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 176
          output: 1128
          cache_read: 8168233
          cache_write: 1344978
          cost: 12.1194
    - kind: delegate
      seconds: 340
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 96
          output: 435
          cache_read: 3382551
          cache_write: 742973
          cost: 5.0503
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1h30m
    by: orchestrator
    at: 2027-01-02T09:06:24Z
---
# E-0047 Agents write prose a reader arriving cold can follow

## Outcome

The operator can pick up a thread, a report, or a narrative after hours away and get its gist from the first few lines, without opening other files first.

Today the prose agents write is hard to follow even though its sentences are short. Three habits cause most of it:

- **IDs stand in for meaning.** A decision is justified by "(D-0821)" alone, so the reader has to open the file to learn the reason.
- **The connecting words are missing.** Each sentence is short, but nothing says how it relates to the next, so the gist forms only at the end.
- **Everything is included at equal weight.** The writer cannot tell what the reader already knows, so every qualification is stated.

When this epic is done:

1. **The conventions describe the reader.** They say who reads agent prose and in what state, and give each writing rule its reason, so that an agent can apply the rule with judgement.
2. **An ID is a link, not an explanation.** Where an ID first appears in a piece, a few words beside it recall what the thing is. The ID stays, linked, for the reader who wants to dig in.
3. **A cold read tests each story's prose before review.** A reader with none of the story's context says what it understood and where it got lost, and the agent revises.
4. **The design records why**, with sources and a trial on this repository's own prose.

## Stories
- S-1114 The communication and documentation conventions describe the reader and give each writing rule its reason
- S-1115 Before review, a reader with none of the story's context reads what the story wrote for the operator and says what it understood
- S-1116 Research why agent prose is hard to follow for a reader arriving cold, and what makes Claude models write for one, with sources and a trial

## Notes

### Why

The operator asked for this in the assistant's conversation on 2026-12-30. Agents work around the clock, so the operator often reads their output cold, and finds it both dense and wordy: the pieces come together only after reading a whole document.

An earlier research story (S-0413) wrote `design/system/agent-prose.md`. It measured sentence length and filler, and found the prose already short and plain by those measures. Its nine recommended steps, mostly word budgets and a prose linter, were never built. This epic takes a different direction: the trouble is what the reader needs to know, not how long the sentences are. Word budgets would reward more compression.

### The operator's answers so far

- An ID is helpful because it gives a reader who wants to dig in a link to follow. A parenthetical or an aside beside it is often what calls the subject to mind.

### Not yet a story

flai's own prompts and tool descriptions are written in long chained clauses with inline ADR citations, and models copy the style of what they are given. Rewriting them in the prose the conventions ask for is a likely later story. The research story's findings should say whether it is worth it.
- 2027-01-02T09:25:47Z: moved to ready: follows S-1114, which moved to ready
- 2027-01-02T10:15:35Z: moved to in-progress: follows S-1116, which moved to in-progress
