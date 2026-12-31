---
id: TH-1799
title: "Plan for S-1115: five tasks in three layers, forecast 52m, and one choice: read a thread entry cold before it is posted"
anchor:
  path: wip/kanban/stories/S-1115-before-review-a-reader-with-none-of-the-story-s-context-reads-what-the-story.md
  item: S-1115
status: open
participants: [planner-S-1115]
created: 2026-12-31T05:12:23Z
updated: 2026-12-31T05:12:23Z
---

# TH-1799 Plan for S-1115: five tasks in three layers, forecast 52m, and one choice: read a thread entry cold before it is posted

On wip/kanban/stories/S-1115-before-review-a-reader-with-none-of-the-story-s-context-reads-what-the-story.md.

## Entries

### 2026-12-31T05:12:23Z planner-S-1115
S-1115, which has a reader with no context check a story's prose before you see it, is planned as five tasks. One choice is yours: when the thread entries an agent writes to you get that read.

## The choice

**Recommended: read each thread entry before it is posted, and the report just before the story goes to review.** The story asks for both texts to be read "before the move to review". For a thread entry, reading it at that point would be too late to help you. Every thread on a story is settled before it goes to review, so you would already have read and answered it, and flai has no command that edits a posted entry.

The price is one more small read for each thread a story's agent opens, and a short wait before it is posted. What a read costs is not measured yet; the last task measures it.

**The alternative** is one read of everything at review. It is cheaper, but for threads it only shows the agent what was unclear, after you have dealt with it.

If you finalize the story without answering here, its agent takes the recommended choice.

## The plan

The middle three tasks share no file, so they can run together.

| Layer | Task | What it does |
|-------|------|--------------|
| 1 | T-4797 | Records the decision: who reads, on which model, which text, and when. It first tries one report on two models |
| 2 | T-4798 | Describes the step in the conventions, and defines the reader in the template and here |
| 2 | T-4799 | Brings the design documents and the guides in line |
| 2 | T-4800 | Adds the step to the prompt a story's agent starts with |
| 3 | T-4801 | Runs the read on this story's own text, and records what it missed and cost |

The forecast is 52m of agent time, which is flai's own figure.

## What I assumed

- **The reader is a new sub-agent, `cold-reader`, on the small model `haiku`.** The verifier, which already runs before review, is given the diff and the criteria, so it is not cold. If the trial in T-4797 shows `haiku` misses gaps that the larger `sonnet` finds, `sonnet` is used.
- **"The report" is the narrative's Current state and Next steps**, because the review page shows you those two sections.
- **The report is read after the last close-out, not beside it.** Only then does the text say what is finally true. The narrative is not on the story's branch, so revising it needs no new close-out.
- **The step goes into the agent's prompt as well as the convention.** The prompt already lists the steps before review, and an agent could skip one that is missing there.
- **Only a story's agent gets the step.** Planners and the orchestrator write to you too, but the story does not cover them.
- **The story waits for no other.** S-1001 will change how sub-agents are defined, and S-0998 where the prompt is kept. If either lands first, the tasks say what to do instead.

## What you will be asked later

- The story adds a file under `.claude/`. Its agent may need you to allow that write on a thread, and only you can accept the story.
- The story has no cost of delay yet, so it cannot be finalized. TH-1798 already asks you for one figure for the whole epic, E-0047, with 3 hours a week recommended. Your answer there covers this story too, and I need no separate figure here.
