---
id: T-4797
type: task
nature: feature
title: An ADR decides who does the cold read, on which model, on which text, and when
status: done
parent: S-1115
owner: alex
created: 2026-12-31T05:11:27Z
updated: 2027-01-02T10:55:42Z
transitions:
  - to: ready
    at: 2027-01-02T10:53:20Z
    by: agent-S-1115
  - to: in-progress
    at: 2027-01-02T10:53:20Z
    by: agent-S-1115
  - to: done
    at: 2027-01-02T10:55:42Z
    by: agent-S-1115
stream: S-1115
tags: [template]
touches: [design/adrs/README.md, design/adrs/0439-before-the-operator-sees-a-text-a-story-s-agent-wrote-for-them-a-cold-reader.md]
usage:
  source: log
  seconds: 142
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 353
      output: 12747
      cache_read: 1654652
      cache_write: 115274
      cost: 1.4881
---
# T-4797 An ADR decides who does the cold read, on which model, on which text, and when

## Work

This comes first because every other task writes down what the ADR decides.

When each text is read is already settled. The plan's thread, TH-1799, asked it, and the recommended answer was confirmed there on 2027-01-02, by flai after 48 hours without a reply from the operator: a thread entry is read before it is posted, and the report just before the move to review. Record that as the decision and cite the thread. The other points below are still the plan's recommendations, for this task to settle.

First try the read once on each of three models: `haiku`, `sonnet`, and `opus`. Take one report from a finished story's narrative in `wip/archive/agents/`. Give it to a fresh sub-agent on each model, with the same questions and nothing else, and compare which gaps each one found.

- **The choice is between `haiku` and `sonnet`.** The `opus` reader is the yardstick that shows what the two smaller models miss, and is not a third candidate. It is there because S-1116, the research on why agent prose is hard to follow, ran all its cold readers on Opus, so its trial does not show that a smaller model notices as much.
- **The questions are those of the story's third criterion.** S-1116 wrote out the ones its readers were asked, which may save time: `design/system/agent-prose.md`, under "The instructions and the questions, word for word". Until S-1116 is accepted, that text is only on the branch `story/S-1116`.

Write the ADR with `flai adr new`. It refines ADR-0405 and ADR-0416, which settle the verifier's review before a story goes to review, and it decides:

- **Who reads.** Recommended: a sub-agent of its own, `cold-reader`, defined in `.claude/agents/`. The verifier is ruled out because it is given the diff and the criteria. The explorer is ruled out because its definition has it load the story's context pack.
- **What it may use.** The text comes in its prompt, so it needs no tool. `flai guard` counts an empty `tools` line as every tool (`ReadOnlyAgents` in `flai/internal/guard/writes.go`), so the definition has to name at least one read-only tool, and its body says not to use it.
- **On which model.** Recommended: `haiku`, unless the trial shows it misses gaps that `sonnet` finds. If both miss much of what the `opus` reader finds, the ADR says so and gives the reason for the model it chooses.
- **How cold the reader is.** Not wholly. Claude Code gives each sub-agent this repository's `CLAUDE.md`, so the reader knows what a story and a board are, and will miss some of what a stranger would stumble on.
- **Which text.** The report is the narrative's Current state and Next steps, because that is what the review page shows the operator. The other text is each thread entry the story's agent writes to the operator.
- **When.** Settled on TH-1799, as above. The reasons to record: flai has no command that edits a posted entry, and every thread on the story is settled before the move to review (ADR-0410), so a read at review comes too late for a thread. The report is read once the last close-out has passed, because only then does it say what is finally true. It is in the main checkout's `wip/`, so revising it changes nothing on the branch and needs no new close-out.
- **What the agent does with the answer.** It starts with the reader's list of what it could not follow, because that list shows what to fix, name by name. It then compares the reader's account with what it meant, which shows that something is missing but not always what. It revises where the reader got lost, or where the two differ. It judges each point, since the operator may know a term the reader does not. One read is enough, and nothing is refused.
- **Where there is nothing to read with.** Say what an agent does whose harness has no sub-agents, and what a formula's instance does.

## Done when

- The ADR is accepted, has its topics, and is in the index.
- It names the role, the model, the texts, and when each is read, and says why each alternative was not chosen, including having the verifier do it, reading beside the close-out, and one read of everything at review.
- It records what the trial found on `haiku` and `sonnet`, measured against what the `opus` reader found.
- It says that the agent acts on the reader's list first, and that the reader is not wholly cold, with the reason for each.
- `flai check --strict` and the markdown lint are clean for the story.

## Notes
