---
id: ADR-0439
title: "Before the operator sees a text a story's agent wrote for them, a cold-reader sub-agent on sonnet is given that text alone and says what it understood: a thread entry before it is posted, the report once the last close-out has passed, and the read holds nothing"
status: accepted
date: 2027-01-02
supersedes: []
superseded_by: []
refines: [ADR-0405, ADR-0416]
topics: [delegation, communication, workflow, conventions, template]
---

# ADR-0439 Before the operator sees a text a story's agent wrote for them, a cold-reader sub-agent on sonnet is given that text alone and says what it understood: a thread entry before it is posted, the report once the last close-out has passed, and the read holds nothing

## Context

The agent that wrote a report knows everything behind it, so it cannot see what a reader who comes to it fresh would miss. The trial in [agent-prose.md](../system/agent-prose.md#the-trial-three-pieces-rewritten-and-read-cold) measured the gap: readers found 21 of the 28 facts they needed in three texts as agents had written them, and 27 once each ID had a few words beside it. No linter finds this, since a sentence can be short and plain and still mean nothing without three other files.

Two reviews already come before a story's move to review. [ADR-0405](0405-before-every-move-to-review-a-story-s-agent-has-its-verifier-review-the-diff-at.md) and [ADR-0416](0416-a-story-s-agent-has-its-verifier-review-the-diff-while-the-first-close-out-runs.md) have a verifier check the diff against the criteria. Neither looks at whether the operator can follow what the agent wrote to them.

When each text is read was asked on thread TH-1799, the plan of S-1115. flai confirmed the recommended answer there on 2027-01-02, after 48 hours without a reply from the operator.

### The trial of models

The reports of two finished stories, S-1111 and S-1140, were each read by one fresh sub-agent on `haiku`, one on `sonnet`, and one on `opus`. Each got the report's two sections and the questions of §5, and nothing else. The `opus` reader was the yardstick and not a candidate: the earlier trial ran on Opus alone, so it did not show that a smaller model notices as much.

| | `haiku` | `sonnet` | `opus` |
|---|---|---|---|
| Of the 36 points the `opus` readers could not follow, how many it listed too | 33 | 32 | 36 |
| Places where its account misreads the text | 3 | 0 | 0 |
| Time a read, in seconds | 9 to 12 | 6 to 7 | 9 to 12 |
| Tokens a read, in thousands | 25 | 24 | 24 |

The two smaller models noticed almost every name that `opus` did. They differed in the account. The `haiku` readers took the ID of a conversation for the name of some documents, treated the story's result and the issue it closed as side remarks, and gave the operator a step that was meant for another story's agent. The `sonnet` readers did none of these. On the first report `sonnet` and `opus` also said that the text leaves out what happens if the operator declines, and `haiku` did not.

The trial is small: one reader for each model and report, marked by the story's agent, who knew which answer came from which model.

## Decision

**Before the operator sees a text that a story's agent wrote for them, a sub-agent named `cold-reader`, on `sonnet`, is given that text alone and says what it understood. The agent then revises the text. A thread entry is read before it is posted, and the report after the last close-out has passed. The read holds nothing.** This adds a step beside ADR-0405's and ADR-0416's review, and changes neither.

### 1. Who reads

A sub-agent of its own, `cold-reader`, defined in `.claude/agents/cold-reader.md`, which the template ships. Each text gets a fresh one. Its name is reserved, so no project role may take it.

### 2. What it is given

The text, in its prompt, and nothing else about the story: no title, goal, or criteria, no narrative, no diff, and no conversation. It does not prime. It needs no tool, but `flai guard` counts a definition with no tools as one that has every tool, so the definition names one, `Read`, and tells the reader not to use it.

The reader is not wholly cold. Claude Code gives each sub-agent the repository's `CLAUDE.md`, so it knows what a story and a board are, and it will miss some of what a stranger would stumble on. The definition tells it to use the text alone.

### 3. On which model

`sonnet`. The agent compares the reader's account with what it meant, so an account that goes wrong by itself sends the agent after faults the text does not have. A project changes the model in the definition's `model` line. `agent.roles` has no entry for it.

### 4. Which texts, and when

- **Each thread entry the story's agent writes to the operator**, title included, a question and a reply alike. It is read before it is posted, because flai has no command that edits a posted entry. Every thread is settled before the move to review ([ADR-0410](0410-a-story-s-move-to-review-refuses-while-a-thread-on-it-is-open-or-answered-and.md)), so a read at review would come after the operator had answered. A thread flai opens itself, such as a permission prompt's, and a message to another story's agent are not read.
- **The report**, which is the narrative's `## Current state` and `## Next steps`, because the review page shows the operator those two sections. It is read once the last close-out has passed, just before the move to review, because only then does it say what is finally true. The narrative is in the main checkout's `wip/`, so revising it changes nothing on the branch and needs no new close-out.

### 5. What it answers

In its own words: what was done, what is true now, and what the operator has to do next. Then it lists each ID, term, or sentence it could not understand from the text alone. It does not score the style or rewrite the text.

### 6. What the agent does with the answer

It starts with the list, because the list shows what to fix, name by name. It then compares the account with what it meant, which shows that something is missing but not always what. It revises where the reader got lost or the two differ, and judges each point, since the operator may know a term the reader does not. It records in the narrative's `## Decisions` that the read was done, what the reader missed, and what was changed. One read of a text is enough. A report whose substance changes afterwards, as when the story is sent back, is a new text.

### 7. It holds nothing

A story moves to review whatever the reader said, and flai checks no record of the read.

### 8. Where there is nobody to read

An agent whose harness has no sub-agents reads the text itself with the same questions, and records that no cold read was done. A project that turned its verifier off still has the cold read. A formula's instance has none: its steps are written beforehand, and its report says how each one ended.

## Consequences

- The operator gets texts that a reader without the background has been able to retell.
- Each text costs a run on a small model, about 24,000 tokens and under ten seconds in the trial, most of the tokens being Claude Code's own prompt. Each thread entry waits that long before it is posted.
- The reader lists terms the operator knows well. The agent has to judge, and may explain too much.
- Nothing shows that the step was skipped but a missing line in the narrative.
- `flai serve` records the runs and their cost under the name `cold-reader`, with no change ([ADR-0370](0370-a-story-s-usage-records-its-sub-agent-runs-per-subagent-type-with-their-calls.md)).

## Alternatives considered

- **Have the verifier do it.** It is given the diff and the criteria, which is the context a cold reader must not have.
- **Have the explorer do it.** Its definition has it load the story's context pack first.
- **Run the reader on `haiku`.** It costs less and lists as many names, but its account misread two short reports in three places.
- **Read the report beside the close-out, as the verifier reads the diff.** The close-out can still fail, and a fix changes what is true, so the text that was read would not be the one the operator gets.
- **Read everything once, at review.** It is cheaper, but for a thread it only shows the agent what was unclear after the operator has dealt with it.
- **Hold the move to review until the reader has understood.** The reader knows less than the operator, so a story would wait on terms the operator does not need explained.
- **Score the prose against a rubric.** A score says that a text is bad, not what its reader took from it ([agent-prose.md](../system/agent-prose.md#10-a-style-judge-at-review)).
