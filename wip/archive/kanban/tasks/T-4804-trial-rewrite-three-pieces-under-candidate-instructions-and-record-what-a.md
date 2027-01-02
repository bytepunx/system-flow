---
id: T-4804
type: task
nature: research
title: "Trial: rewrite three pieces under candidate instructions and record what a reader with no context understands of each version"
status: done
parent: S-1116
owner: alex
created: 2026-12-31T05:17:16Z
updated: 2027-01-02T10:29:08Z
transitions:
  - to: ready
    at: 2027-01-02T10:24:21Z
    by: agent-S-1116
  - to: in-progress
    at: 2027-01-02T10:24:22Z
    by: agent-S-1116
  - to: done
    at: 2027-01-02T10:29:08Z
    by: agent-S-1116
stream: S-1116
tags: [template]
touches: [design/system/agent-prose.md]
after: [T-4803]
usage:
  source: log
  seconds: 286
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 366
      output: 34991
      cache_read: 2860734
      cache_write: 266505
      cost: 2.9547
---
# T-4804 Trial: rewrite three pieces under candidate instructions and record what a reader with no context understands of each version

## Work

It waits for T-4803, because the candidate instructions are written from the remedies the sources support.

**The pieces.** Choose at least three that T-4802 sampled: one thread entry, one narrative's Current state and Next steps, and one passage of an analyzer's report. For each, write down before any rewriting the few facts a reader should take from it: what was done, what is true now, what the operator has to do next, and why. That list is the answer key.

**The versions.** Make four of each piece. Each rewrite is made by a fresh sub-agent given the original, a line on what each ID in it is, and one set of instructions, so that only the instructions differ.

| Version | What it tells us |
|---------|------------------|
| The original | Where we start |
| Rewritten under today's communication convention | How much any second draft helps. Without it, a gain could come from rewriting alone |
| Rewritten under the candidate instructions, in full plain sentences | Whether the candidate instructions help |
| Rewritten under the same instructions, worded in the chained clauses flai's prompts use | Whether the style of a prompt carries into the prose it gets back, which the next task needs |

**The readers.** Give each version to a fresh sub-agent on the same model, with the text alone, and tell it to open no file. It says in its own words what was done, what is true now, and what the operator has to do next, and lists what it could not follow. No reader sees two versions of one piece. The explorer does not fit, because its definition has it load a story's context. Record which model read, and what context the harness gave it besides the text, such as `CLAUDE.md`.

**The score.** Have each answer marked against the key by someone who is not told which version it came from. Record the facts found, the facts got wrong, what the reader could not follow, and each version's length in words, since the claim is that a longer text can be the easier one.

Name the commit of the convention used for the second version. S-1114 rewrites that convention, and may land first.

Say what the trial cannot show. Three pieces are few, one read of each can vary by chance, and a model that reads cold is not a tired person reading between other work.

## Done when

- The section gives the candidate instructions word for word, in both wordings, and the questions put to the readers.
- It gives every version of at least one piece in full, and names the source of the others by path.
- A table gives each version's score, length, and what its reader could not follow, for at least three pieces.
- It says what the trial shows and what it does not, a result against the candidate instructions included.
- `flai check --strict` and the markdown lint are clean for the story.

## Notes
