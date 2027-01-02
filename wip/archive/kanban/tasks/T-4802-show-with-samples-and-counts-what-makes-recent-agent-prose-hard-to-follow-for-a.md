---
id: T-4802
type: task
nature: research
title: Show with samples and counts what makes recent agent prose hard to follow for a reader arriving cold
status: done
parent: S-1116
owner: alex
created: 2026-12-31T05:16:53Z
updated: 2027-01-02T10:23:06Z
transitions:
  - to: ready
    at: 2027-01-02T10:16:11Z
    by: agent-S-1116
  - to: in-progress
    at: 2027-01-02T10:16:12Z
    by: agent-S-1116
  - to: done
    at: 2027-01-02T10:23:06Z
    by: agent-S-1116
stream: S-1116
tags: [template]
touches: [design/system/agent-prose.md]
usage:
  source: log
  seconds: 414
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 427
      output: 40838
      cache_read: 3338813
      cache_write: 311042
      cost: 3.4485
    - model: claude-sonnet-5-6
      input: 68
      output: 41236
      cache_read: 2869117
      cache_write: 354874
      cost: 1.5866
---
# T-4802 Show with samples and counts what makes recent agent prose hard to follow for a reader arriving cold

## Work

This comes first because it opens the new section that every later task adds to, and because the faults it finds are what the sources and the trial are then judged against.

Add a section to `design/system/agent-prose.md`, above its closing Recommendation, about the reader who arrives cold. Leave the older sections as they are: they are a finding dated 2026-10-16. The document's introduction says every figure was taken that day, so say there that the new section has its own date and commit.

- **Collect the samples.** Take recent threads, narratives, and reports written for the operator, a report being an analyzer's report under `design/analysis/` or a narrative's Current state and Next steps. Take them from before 2026-12-31T05:01Z, when this epic was written. Agents that have read the complaint since may already write differently.
- **Show the faults.** Quote short passages, each with its path, and say beside each what a cold reader cannot tell from it. Test the three causes in the story's Notes: IDs in place of meaning, missing connecting words, and everything at equal weight. Say so if one does not hold, and name any other cause the samples show.
- **Count the bare IDs.** For each piece, take the first mention of each ID (stories, epics, tasks, threads, digest entries, issues, ADRs, messages) and judge whether words beside it say what it is. A script can find the mentions, but the judgement needs a reader, so classify a random sample by hand and give its size. Write the counting rule in the document, so that the count can be repeated after the conventions change.
- **Count one sign of the other causes** where a fair measure exists, such as how many sentences open with or contain a connecting word like "because" or "so". Leave it out, and say why, if no measure is fair.

The operator has said this once before in their own words, in `design/digest/D-0435-which-of-s-0413-s-nine-prose-steps-become-stories-provide-the-steps-in-question.md`: steps named by number alone meant nothing to them. It is direct evidence, so quote it.

## Done when

- The new section shows at least one sample each from a thread, a narrative, and a report, and says of each what a cold reader misses.
- It gives the share of first mentions with no words beside the ID, for each kind of text, with the sample's size, the counting rule, the date, and the commit measured.
- It says for each of the three suspected causes whether the samples bear it out.
- `flai check --strict` and the markdown lint are clean for the story.

## Notes
