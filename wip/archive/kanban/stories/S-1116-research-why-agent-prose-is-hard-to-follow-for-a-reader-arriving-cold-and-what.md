---
id: S-1116
type: story
nature: research
title: Research why agent prose is hard to follow for a reader arriving cold, and what makes Claude models write for one, with sources and a trial
status: done
parent: E-0047
owner: alex
created: 2026-12-31T05:01:51Z
updated: 2027-01-02T10:52:27Z
transitions:
  - to: ready
    at: 2027-01-02T10:09:12Z
    by: orchestrator
  - to: in-progress
    at: 2027-01-02T10:15:35Z
    by: agent-S-1116
  - to: review
    at: 2027-01-02T10:44:48Z
    by: agent-S-1116
  - to: validate
    at: 2027-01-02T10:51:22Z
    by: flai
  - to: done
    at: 2027-01-02T10:52:27Z
    by: orchestrator
tags: [template]
topics: [communication, documentation]
touches: [design/system/agent-prose.md, design/system/README.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: log
  seconds: 1761
  priced_by: harness
  turns:
    - day: 2027-01-02
      hand_edits: 2
      work: 66
  subagents:
    - type: general-purpose
      runs: 31
      calls: 58
      cost: 1.6134
      last: 2027-01-02T10:34:36Z
    - type: verifier
      runs: 3
      calls: 32
      cost: 1.6327
      last: 2027-01-02T10:44:15Z
  models:
    - model: claude-haiku-5-5
      input: 136992
      output: 11161
      cache_read: 0
      cache_write: 0
      cost: 0.1193
    - model: claude-opus-5-6
      input: 2055
      output: 196486
      cache_read: 16064185
      cache_write: 1496532
      cost: 16.5918
    - model: claude-sonnet-5-6
      input: 70
      output: 42434
      cache_read: 2952443
      cache_write: 365180
      cost: 1.6327
  strategic:
    - kind: planner
      seconds: 372
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 62
          output: 29538
          cache_read: 4485257
          cache_write: 363890
          cost: 4.3992
    - kind: orchestrator
      seconds: 236
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 35
          output: 218
          cache_read: 1831674
          cache_write: 226747
          cost: 2.6185
    - kind: delegate
      seconds: 76
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 19
          output: 86
          cache_read: 696294
          cache_write: 134805
          cost: 0.9743
cost_of_delay:
  value: 66.74
  by: planner-S-1116
  at: 2027-01-02T10:06:15Z
forecast:
  duration: 35m
  delivery: 2027-01-02T12:47:00Z
  basis: "Its own forecast of 35m; 1st in the pull order with an in-progress limit of 2, behind S-1235 and S-1240."
  by: flai
  at: 2027-01-02T10:09:20Z
finalized:
  by: orchestrator
  at: 2027-01-02T10:08:17Z
evidence:
  - criterion: "A new section of `design/system/agent-prose.md` shows, with samples from this repository's recent threads, narratives, and reports, what makes the prose hard to follow, and measures at least how often an ID appears with no words beside it saying what it is"
    commit: d00f1ec722e7ac2919cb198134935f417e490110
    files: [design/system/agent-prose.md]
    test: "Section What the samples show; verifier reviews at 3bcd73a7f and d7d6b2c81 found it met; close-out passed at d00f1ec72"
    by: agent-S-1116
    at: 2027-01-02T10:44:39Z
  - criterion: The section sets out what Anthropic's current guidance says about getting Claude models to write clear prose, each source linked and read on the day, and says which of the assistant's seven remedies the sources support, which they do not, and which they do not cover
    commit: d00f1ec722e7ac2919cb198134935f417e490110
    files: [design/system/agent-prose.md]
    test: "Sections What the sources say about the seven remedies and What Anthropic says; verifier reviews at 3bcd73a7f and d7d6b2c81; close-out passed at d00f1ec72"
    by: agent-S-1116
    at: 2027-01-02T10:44:39Z
  - criterion: The section covers what plain-language and technical-writing research says about readers who arrive without context, with sources
    commit: d00f1ec722e7ac2919cb198134935f417e490110
    files: [design/system/agent-prose.md]
    test: "Sections What the research says and What plain-language guidelines say; verifier reviews at 3bcd73a7f and d7d6b2c81; close-out passed at d00f1ec72"
    by: agent-S-1116
    at: 2027-01-02T10:44:39Z
  - criterion: A trial rewrites at least three recent pieces written for the operator under candidate instructions, has a reader with no context say what it understood of each version, and records the results
    commit: d00f1ec722e7ac2919cb198134935f417e490110
    files: [design/system/agent-prose.md]
    test: "Section The trial: three pieces, five versions, fifteen cold readers, two blind markings; verifier reviews up to d00f1ec72; close-out passed there"
    by: agent-S-1116
    at: 2027-01-02T10:44:39Z
  - criterion: The section says whether flai's own prompts and tool descriptions shape the style agents write in, with evidence, and whether rewriting them is worth a story
    commit: d00f1ec722e7ac2919cb198134935f417e490110
    files: [design/system/agent-prose.md]
    test: "Section Whether flai's own prompts shape how agents write; verifier reviews at 3bcd73a7f and d7d6b2c81; close-out passed at d00f1ec72"
    by: agent-S-1116
    at: 2027-01-02T10:44:39Z
  - criterion: "The document's recommendation says which of its nine earlier steps still stand, which this finding changes, and what it proposes instead; the story creates no follow-up story itself"
    commit: d00f1ec722e7ac2919cb198134935f417e490110
    files: [design/system/agent-prose.md, design/system/README.md]
    test: "Section Recommendation, with the table of the nine steps; no story was created; verifier reviews up to d00f1ec72; close-out passed there"
    by: agent-S-1116
    at: 2027-01-02T10:44:39Z
---
# S-1116 Research why agent prose is hard to follow for a reader arriving cold, and what makes Claude models write for one, with sources and a trial

## Goal

Extend the design's record on agent prose (`design/system/agent-prose.md`) with the question it did not ask: why a reader arriving cold cannot follow the prose, and what instructions make Claude models write for that reader.

The document measured sentence length and filler and found little wrong. The operator's complaint is different. The prose is dense and wordy at once, and its gist comes together only after a whole document is read. The assistant gave the operator a diagnosis and seven remedies on 2026-12-30, from this repository's files and its own knowledge, with no sources checked. This story checks them.

## Acceptance criteria

- [x] A new section of `design/system/agent-prose.md` shows, with samples from this repository's recent threads, narratives, and reports, what makes the prose hard to follow, and measures at least how often an ID appears with no words beside it saying what it is
- [x] The section sets out what Anthropic's current guidance says about getting Claude models to write clear prose, each source linked and read on the day, and says which of the assistant's seven remedies the sources support, which they do not, and which they do not cover
- [x] The section covers what plain-language and technical-writing research says about readers who arrive without context, with sources
- [x] A trial rewrites at least three recent pieces written for the operator under candidate instructions, has a reader with no context say what it understood of each version, and records the results
- [x] The section says whether flai's own prompts and tool descriptions shape the style agents write in, with evidence, and whether rewriting them is worth a story
- [x] The document's recommendation says which of its nine earlier steps still stand, which this finding changes, and what it proposes instead; the story creates no follow-up story itself

## Tasks
- T-4802 Show with samples and counts what makes recent agent prose hard to follow for a reader arriving cold
- T-4803 Check the seven remedies against Anthropic's guidance and the research on readers without context
- T-4804 Trial: rewrite three pieces under candidate instructions and record what a reader with no context understands of each version
- T-4805 Say whether flai's own prompts and tool descriptions shape the style agents write in, and whether rewriting them is worth a story
- T-4806 Revise the document's recommendation: which of the nine earlier steps stand, which change, and what is proposed instead

## Notes

The operator asked for this in the assistant's conversation on 2026-12-30.

The assistant's diagnosis, to be tested:

- IDs stand in for meaning, so the reader has to open other files.
- The words that connect sentences are gone, so the gist forms only at the end.
- Everything is included at equal weight, because the writer cannot tell what the reader knows.

The assistant's seven remedies, to be tested:

1. Describe the reader instead of listing rules.
2. Give each rule its reason.
3. An ID never stands alone: a few words beside its first mention say what it is.
4. Ask for full sentences that say why, not for short sentences.
5. Write the prompts in the prose wanted back.
6. A cold read by a reader with no context, before review.
7. A few lines for the operator on top, the record for agents below.

Two sibling stories of this epic build remedies 1 to 4 and 6 without waiting for this one. What this story finds may correct them.

### Planning

The plan and its assumptions are on TH-1800, which asks the operator nothing.

The five tasks run one after another, because all of them write into one document and each builds on the findings before it. The slow part is the reading of sources, which writes nothing, so sub-agents can do it while an earlier task is under way.

| Touch | Source |
|-------|--------|
| `design/system/agent-prose.md` | Declared |
| `design/system/README.md` | Layout: its row for the document says what it covers, which this story widens |

No touch is a folder. `flai touches suggest` found no other file that changes with the document. The prompts and tool descriptions in `flai/internal/` are read and not changed, so they are not listed.

The story names no other in `after`, because it reads no other story's output. The two siblings are S-1114, which rewrites the conventions around the reader, and S-1115, which adds the cold read before review. If either lands first, T-4804 names the version of the convention it tried, and T-4806 passes on what the findings correct.

- **Forecast, 35m:** raised from flai's figure, 27m on 2026-12-31 and 24m on 2027-01-02, which counts criteria and files and so does not see the reading of sources or the trial. Seven earlier research stories surveyed outside sources: S-0413, which wrote this document, took 23m, and S-0193, S-0339, S-0380, S-0426, S-0496, and S-0497 took from 11m to 1h51m. The median is 35m. It is not raised further for the trial, because planners' forecasts for research have mostly run well over the time taken.
- **Cost of delay, 66.74 USD a week:** flai's figure, unchanged. It is this story's share of the 225 USD a week on its epic, E-0047: 35m of the 1h58m forecast for the epic's three open stories. The epic's figure comes from the 1h30m a week of lost time decided on TH-1798, the plan of S-1114, at 150 USD an hour. The story has no input of its own, so that `flai cod` keeps working its share out from the epic. The share changes when a forecast in the epic does; this is the one of 2027-01-02.
- 2027-01-02T10:51:22Z: moved to validate: approved by orchestrator at 2027-01-02T10:50:19Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: d00f1ec722e7ac2919cb198134935f417e490110
- Lane: S-1116-20270102T105123Z
- Enqueued verified: d00f1ec722e7ac2919cb198134935f417e490110
- At: 2027-01-02T10:52:27Z

Verdict: all six criteria are met at d00f1ec722e7ac2919cb198134935f417e490110, and nothing blocks landing

- 1: design/system/agent-prose.md
- 2: design/system/agent-prose.md
- 3: design/system/agent-prose.md
- 4: design/system/agent-prose.md
- 5: design/system/agent-prose.md
- 6: design/system/agent-prose.md, design/system/README.md
