---
id: T-4798
type: task
nature: feature
title: The conventions describe the cold read, and the template defines the sub-agent that does it
status: done
parent: S-1115
owner: alex
created: 2026-12-31T05:11:38Z
updated: 2027-01-02T11:04:19Z
transitions:
  - to: ready
    at: 2027-01-02T10:57:05Z
    by: agent-S-1115
  - to: in-progress
    at: 2027-01-02T10:57:05Z
    by: agent-S-1115
  - to: done
    at: 2027-01-02T11:04:19Z
    by: agent-S-1115
stream: S-1115
tags: [template]
touches: [template/root/design/conventions/delegation.md, design/conventions/delegation.md, template/root/design/conventions/work-management.md, design/conventions/work-management.md, template/root/.claude/agents/cold-reader.md, ".claude/agents/cold-reader.md", template/CHANGELOG.md]
after: [T-4797]
usage:
  source: log
  seconds: 434
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 110
      output: 3962
      cache_read: 514281
      cache_write: 35828
      cost: 0.4625
---
# T-4798 The conventions describe the cold read, and the template defines the sub-agent that does it

## Work

It waits for T-4797, because the ADR settles the role, its name, its model, and when it reads. Names below follow the plan's recommendation; use the ADR's where it chose otherwise.

Change the template's copies first, then put the same words in this repository's copies, above the marker.

- **`delegation.md`.** Describe the step for the story's agent: which text is read and when, that the sub-agent is given the text and nothing else about the story, the three questions it answers, how the agent revises, and that the read is recorded in the narrative's Decisions with what the reader missed. On revising, say that the agent starts with the reader's list of what it could not follow, because the list shows what to fix, name by name. It then compares the reader's account with what it meant. Say that the read refuses nothing. The convention opens by saying the template defines two sub-agents, which becomes three. Add a few lines for the reader itself beside "As an explorer or a verifier", because it does not prime.
- **`work-management.md`.** Add one sentence where the move to review is described, pointing to `delegation.md`. Do not repeat the step there.
- **`cold-reader.md`.** The definition says who the reader stands in for: someone arriving cold, who has seen nothing of the work. It answers in its own words what was done, what is true now, and what the operator has to do next. Then it lists each ID, term, or sentence it could not understand from the text alone. It does not prime, look anything up, score the style, or rewrite the text.
- **`template/CHANGELOG.md`.** Add an entry under `## Unreleased`, naming the ADR.

The story's agent writes `.claude/agents/cold-reader.md` itself, never a sub-agent. The operator may have to allow that write on a thread, so ask early and go on with the rest.

If S-1001, which makes the explorer and the verifier role files, is on main by then, define the reader the way those two are defined then, and change this task's touches to match.

## Done when

- Criteria 1 to 5 of the story can each be pointed to in `delegation.md`, and both copies of each convention are the same above the marker.
- `delegation.md` tells the agent to act on the reader's list before it compares the reader's account with what it meant.
- The definition names its model and a `tools` line that `flai guard` counts as read-only, and nothing in it asks for the story's context.
- No sentence in the two conventions still says there are only two sub-agents.
- `scripts/template-test.sh` passes, and `flai check --strict` and the markdown lint are clean for the story.

## Notes
