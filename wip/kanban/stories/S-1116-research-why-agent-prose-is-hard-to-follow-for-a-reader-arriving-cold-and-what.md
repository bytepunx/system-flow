---
id: S-1116
type: story
nature: research
title: Research why agent prose is hard to follow for a reader arriving cold, and what makes Claude models write for one, with sources and a trial
status: backlog
parent: E-0047
owner: alex
created: 2026-12-31T05:01:51Z
updated: 2026-12-31T05:17:03Z
transitions: []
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
draft: true
---
# S-1116 Research why agent prose is hard to follow for a reader arriving cold, and what makes Claude models write for one, with sources and a trial

## Goal

Extend the design's record on agent prose (`design/system/agent-prose.md`) with the question it did not ask: why a reader arriving cold cannot follow the prose, and what instructions make Claude models write for that reader.

The document measured sentence length and filler and found little wrong. The operator's complaint is different. The prose is dense and wordy at once, and its gist comes together only after a whole document is read. The assistant gave the operator a diagnosis and seven remedies on 2026-12-30, from this repository's files and its own knowledge, with no sources checked. This story checks them.

## Acceptance criteria

- [ ] A new section of `design/system/agent-prose.md` shows, with samples from this repository's recent threads, narratives, and reports, what makes the prose hard to follow, and measures at least how often an ID appears with no words beside it saying what it is
- [ ] The section sets out what Anthropic's current guidance says about getting Claude models to write clear prose, each source linked and read on the day, and says which of the assistant's seven remedies the sources support, which they do not, and which they do not cover
- [ ] The section covers what plain-language and technical-writing research says about readers who arrive without context, with sources
- [ ] A trial rewrites at least three recent pieces written for the operator under candidate instructions, has a reader with no context say what it understood of each version, and records the results
- [ ] The section says whether flai's own prompts and tool descriptions shape the style agents write in, with evidence, and whether rewriting them is worth a story
- [ ] The document's recommendation says which of its nine earlier steps still stand, which this finding changes, and what it proposes instead; the story creates no follow-up story itself

## Tasks
- T-4802 Show with samples and counts what makes recent agent prose hard to follow for a reader arriving cold
- T-4803 Check the seven remedies against Anthropic's guidance and the research on readers without context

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
