---
id: E-0047
type: epic
nature: improvement
title: Agents write prose a reader arriving cold can follow
status: done
owner: alex
created: 2026-12-31T05:01:13Z
updated: 2027-01-02T11:46:42Z
transitions:
  - to: ready
    at: 2027-01-02T09:25:47Z
    by: orchestrator
  - to: in-progress
    at: 2027-01-02T10:15:35Z
    by: agent-S-1116
  - to: review
    at: 2027-01-02T11:39:16Z
    by: flai
  - to: validate
    at: 2027-01-02T11:39:16Z
    by: flai
  - to: done
    at: 2027-01-02T11:46:42Z
    by: orchestrator
tags: [template, cli]
topics: [communication, documentation]
usage:
  source: sum
  seconds: 3529
  priced_by: harness
  turns:
    - day: 2027-01-02
      test_runs: 3
      hand_edits: 3
      work: 128
  subagents:
    - type: general-purpose
      runs: 39
      calls: 58
      cost: 1.6134
      last: 2027-01-02T11:14:28Z
    - type: verifier
      runs: 7
      calls: 56
      cost: 3.2372
      last: 2027-01-02T11:12:36Z
  models:
    - model: claude-haiku-5-5
      input: 136996
      output: 15393
      cache_read: 8541
      cache_write: 37053
      cost: 0.1261
    - model: claude-opus-5-6
      input: 3940
      output: 286281
      cache_read: 30133704
      cache_write: 2419096
      cost: 28.4786
    - model: claude-sonnet-5-6
      input: 134
      output: 84998
      cache_read: 4549872
      cache_write: 772777
      cost: 3.2372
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
      seconds: 1552
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 215
          output: 1416
          cache_read: 10492411
          cache_write: 1641896
          cost: 15.4241
        - model: claude-sonnet-5-6
          input: 22
          output: 134
          cache_read: 538589
          cache_write: 132018
          cost: 0.3277
    - kind: delegate
      seconds: 372
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 106
          output: 479
          cache_read: 3624072
          cache_write: 811802
          cost: 5.4601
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
- 2027-01-02T11:39:16Z: moved to review: follows S-1115, which moved to validate
- 2027-01-02T11:39:16Z: moved to validate: follows S-1115, which moved to validate
- 2027-01-02T11:46:42Z: moved to done: follows S-1115, which moved to done
