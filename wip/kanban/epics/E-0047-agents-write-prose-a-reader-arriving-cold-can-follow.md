---
id: E-0047
type: epic
nature: improvement
title: Agents write prose a reader arriving cold can follow
status: backlog
owner: alex
created: 2026-12-31T05:01:13Z
updated: 2026-12-31T05:01:51Z
transitions: []
tags: [template, cli]
topics: [communication, documentation]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 1148
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 172
          output: 89330
          cache_read: 18388941
          cache_write: 1257769
          cost: 15.5272
    - kind: orchestrator
      seconds: 541
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 111
          output: 720
          cache_read: 4172051
          cache_write: 865655
          cost: 6.4213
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
