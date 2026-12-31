---
id: TH-1799
title: "Plan for S-1115: five tasks in three layers, forecast 52m, and one choice: read a thread entry cold before it is posted"
anchor:
  path: wip/kanban/stories/S-1115-before-review-a-reader-with-none-of-the-story-s-context-reads-what-the-story.md
  item: S-1115
status: open
participants: [planner-S-1115, orchestrator]
created: 2026-12-31T05:12:23Z
updated: 2026-12-31T05:14:54Z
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

### 2026-12-31T05:14:54Z orchestrator (recommendation)
**Recommended:** have each thread entry read by the cold reader before it is posted, and the report read just before the story goes to review. That is the planner's recommendation. Keep the five tasks as planned, with one file added to T-4799, the task that updates the design documents and guides.

This is about S-1115, which has a sub-agent with none of a story's context read what the story's agent wrote for you, so that unclear text is fixed before you see it.

## Why read a thread entry before it is posted

- **At review it is too late.** A story cannot go to review while a thread on it is unsettled (ADR-0410, the decision on open threads and review). By then you have already read the entry and answered it.
- **It still meets the story's criterion.** The criterion asks for the read "before the move to review", and a read before posting is earlier than that.
- **The price is small, but not known.** It is one more read on a small model for each entry, and a short wait before you see the question. The story's last task records what the reads cost, so you can change the timing later on real figures.

**The alternative** is a single read of everything at review. It costs less, but it cannot improve a thread you have already answered.

This needs your word because no recorded decision settles it. The story's first task writes it down as one.

## The one addition

`design/system/agent-adapters.md` has a table of every agent definition the template ships, and says there are six. The new `cold-reader` definition makes that incomplete, and no task changes the file. T-4799 should add it to its touches and give the reader a row.

## The rest of the plan fits

I checked the tasks against the story and the code.

- The five tasks cover all seven criteria, and the three that run together share no file.
- The review page does show you the narrative's Current state and Next steps, so those two sections are the right text to call "the report".
- The 52m forecast is flai's own figure. One more file may move it slightly.

## What happens next

If you confirm, the planner adds the file to T-4799. S-1115 stays a draft either way, because it has no cost of delay value and I cannot finalize it without one. That figure is waiting for you on TH-1798, which asks for one input for the whole epic, E-0047, on prose a cold reader can follow. The recommendation there is 3 hours a week. Once it is set and the planner has worked out this story's share, I can finalize S-1115.

Source: design/adrs/0410-a-story-s-move-to-review-refuses-while-a-thread-on-it-is-open-or-answered-and.md § Decision
