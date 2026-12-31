---
id: T-4801
type: task
nature: feature
title: The story's own text is read cold, and what the reader missed and the read cost are recorded
status: backlog
parent: S-1115
owner: alex
created: 2026-12-31T05:12:00Z
updated: 2026-12-31T05:12:00Z
transitions: []
stream: S-1115
tags: [template]
touches: [design/system/agent-context.md]
after: [T-4798, T-4799, T-4800]
---
# T-4801 The story's own text is read cold, and what the reader missed and the read cost are recorded

## Work

It waits for the other tasks, because it runs the step as they describe it. It comes before the close-out, so that a fault it finds in the step can still be fixed in the same round.

- **Write the report** the operator will read at review: the narrative's Current state and Next steps, with `flai stream state`.
- **Have it read cold**, with any thread entry this story's agent wrote to the operator. Give the reader that text and nothing else. A session that began before the definition was written may not offer it as a sub-agent; then start a general one on the same model, with the definition's body as its prompt, and say so in the narrative.
- **Revise** where the reader's account differs from what was meant or where it got lost. A posted thread entry cannot be edited, so note there what it lacked.
- **Record in the narrative's Decisions** what the reader said, what it missed, what was changed, and what the read cost. The launch's result gives its tokens and its time. `flai serve agent usage S-1115` gives the cost, if it can be read during the run.
- **Record the figures** in one line under "Sub-agents" in `design/system/agent-context.md`, which gives criterion 7 a file on the branch as its evidence.
- **Fix the step itself** if the read shows that the convention, the definition, or the prompt asks for the wrong thing, and widen this task's touches to the files changed.

After the close-out passes, the final report gets its read before the move to review, as the step says. Record that read too.

## Done when

- The narrative holds the reader's account, what it missed, what was revised, and the read's cost with where the figure came from. No figure is estimated without saying so.
- `design/system/agent-context.md` gives what the read missed and cost.
- `flai check --strict` and the markdown lint are clean for the story.

## Notes
