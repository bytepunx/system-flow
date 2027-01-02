---
id: T-4805
type: task
nature: research
title: Say whether flai's own prompts and tool descriptions shape the style agents write in, and whether rewriting them is worth a story
status: done
parent: S-1116
owner: alex
created: 2026-12-31T05:17:25Z
updated: 2027-01-02T10:30:32Z
transitions:
  - to: ready
    at: 2027-01-02T10:29:10Z
    by: agent-S-1116
  - to: in-progress
    at: 2027-01-02T10:29:11Z
    by: agent-S-1116
  - to: done
    at: 2027-01-02T10:30:32Z
    by: agent-S-1116
stream: S-1116
tags: [template]
touches: [design/system/agent-prose.md]
after: [T-4804]
usage:
  source: log
  seconds: 81
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 149
      output: 14220
      cache_read: 1162560
      cache_write: 108304
      cost: 1.2007
---
# T-4805 Say whether flai's own prompts and tool descriptions shape the style agents write in, and whether rewriting them is worth a story

## Work

It waits for T-4804, because that trial's two wordings of the same instructions are the direct test of whether a prompt's style carries into the prose it gets back.

flai's prompts and tool descriptions are long chained clauses with ADR numbers inline, and the suspicion is that agents copy that style. Set out the evidence for and against:

- **What an agent is given to read.** Describe the style and the size of each kind, with a short sample: a story agent's start prompt (`flai/internal/harness/harness.go`, or its role file if S-0998 has moved it there), the strategic roles' prompts (`flai/internal/roles/baseline/`), the MCP tool descriptions (`flai/internal/mcpserver/`), and the conventions.
- **What Anthropic says about it.** Use what T-4803 found on whether a prompt's own style steers the output's.
- **What the trial showed.** Compare the two versions that differ only in how their instructions were worded.
- **What the repository shows.** Look for the same habits in what agents write: chained clauses, and IDs in place of reasons. Two agents that were given different amounts of flai's text are a fair comparison if one can be found, such as an agent in a project with short prompts. Say plainly that a likeness is not a cause.

Then judge whether a rewrite is worth a story. Weigh how much text there is, what the trial suggests it would gain, and what it risks: each clause in those prompts was often added to stop a defect, tests assert many of them word for word, and S-0998 moves the story agent's prompt while keeping every byte. If the answer is yes, say which of the texts to rewrite first.

## Done when

- The section says whether the prompts and tool descriptions shape the style, how sure that is, and which evidence it rests on.
- It gives the size of each kind of text, with the command that measured it.
- It says whether a rewrite is worth a story, with the reason, and which text to start with if so.
- `flai check --strict` and the markdown lint are clean for the story.

## Notes
