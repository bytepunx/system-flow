---
id: T-4796
type: task
nature: improvement
title: The documentation convention agrees with the new communication rules and is written by them, in the template and here
status: done
parent: S-1114
owner: alex
created: 2026-12-31T05:04:25Z
updated: 2027-01-02T10:47:37Z
transitions:
  - to: ready
    at: 2027-01-02T10:47:25Z
    by: system-flow
  - to: in-progress
    at: 2027-01-02T10:47:25Z
    by: system-flow
  - to: done
    at: 2027-01-02T10:47:37Z
    by: agent-S-1114
stream: S-1114
tags: [template]
touches: [template/root/design/conventions/documentation.md, design/conventions/documentation.md, template/CHANGELOG.md]
after: [T-4795]
usage:
  source: log
  seconds: 12
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 5
      output: 2486
      cache_read: 578490
      cache_write: 34196
      cost: 0.439
---
# T-4796 The documentation convention agrees with the new communication rules and is written by them, in the template and here

## Work

It waits for T-4795, because "write plainly" has to agree with the communication convention's new rules and point to them.

Rewrite the template's copy first, then put the same words above the marker in this repository's copy.

- **"Write plainly".** Drop "Short sentences". Keep what is about documents: say what is, tables for parallel facts, prose for argument, no filler, no marketing. Point to the communication convention for the reader, the IDs, and the sentences, and repeat none of it.
- **The rest of the baseline.** Give each rule a reason of a few words where it has none, and make fragments full sentences. Change no rule's meaning: the folders, the front matter, the date formats, and the file names stay as they are.
- **This repository's additions.** They cite S-0028, I-0387, and I-0414 with no words saying what each is. Add those words, and split the longest addition so that each rule can be read alone. Keep every rule, the link to ADR-0324, and the instruction to a planner drafting sibling stories.
- **`template/CHANGELOG.md`.** Under `## Unreleased`, add one entry for the story that says what changes for an agent in both conventions and in the conventions' `README.md`.

## Done when

- Criteria 6 to 8 of the story hold: "write plainly" agrees with the communication convention without repeating it, both files read as their rules ask, and both copies of each are the same above the marker.
- A search of `design/conventions/`, `design/system/`, and `template/` finds no rule that still asks for short sentences or one idea per sentence. `design/system/agent-prose.md` is the one exception, since it records what the rules were.
- The narrative lists any rule of the old documentation convention that was reworded beyond its reason, and none is lost.
- `scripts/template-test.sh` passes, and `flai check --strict` and the markdown lint are clean for the story.

## Notes
