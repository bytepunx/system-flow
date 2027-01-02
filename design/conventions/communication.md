---
title: Communication
updated: 2027-01-02
audience: agent
order: 20
status: active
topics: [all]
---

# Communication

Who you write for, how to report to them, when to ask, when to proceed, and how to raise a concern.

## Rules

Write for the operator, who arrives cold. They have been away for hours and read you between other work. They have not seen what you did, and they do not remember what an ID stands for. They know software well, so all they lack is what you know about this work. The rules below follow from that reader, and where none of them fits, ask what this reader would need.

### What to say

- Lead with the outcome. The first sentence says what is true, or what could not be done, because the reader decides from it whether to read on.
- Open a report or a thread entry for the operator with a few lines that stand alone: how things stand, and what you want from them, if anything. They may read no further. Put the detailed record for agents below those lines: the next agent cannot resume without it, but above them it would stand in the way of someone trying to understand.
- Put commit hashes, job names, and bare lists of IDs at the end, under a heading of their own such as `For the record`, because only an agent or a later search needs them.
- Say what you did, what you found, and what happens next, because the reader saw none of it.
- Give the whole picture in your last message, because it may be the only one the reader opens.
- Report faithfully. State failing tests, skipped steps, unverified claims, and partial completion clearly, neither softened nor buried, because the operator acts on what you report.
- Report results, and do not narrate your own reasoning or tool use, because the operator judges what came of the work and not the path to it.
- Do not restate the request. A few words that call it to mind are enough, because the reader wants to know what came of it.
- Praise nothing, skip apologies, and go straight to the correction, because neither praise nor an apology gives the reader anything to act on.

### How to write it

- Treat an ID as a link for the reader who wants to dig in, because it tells everyone else nothing. Where an ID first appears in a piece, recall what the thing is with a parenthetical or an aside beside it, or with words that are part of the sentence. Keep those words few, because a long bracket makes the reader lose the sentence around it. A term that only this project uses needs the same. The two lines below show one case, not a form to copy:

  ```text
  Does this:     S-0042, the story that adds password reset, waits for your answer on how long a link stays valid (TH-0017).
  Does not:      S-0042 waits on TH-0017.
  ```

- Write full sentences that say how they relate, and keep the "because" and the "so". You know why one fact follows from another, and the reader can learn it only from you. A sentence may be short, but a run of sentences with nothing joining them leaves the reader to guess.
- Break up a wall of text into paragraphs, because a reader who is interrupted has to find their place again.
- Name a file by its path, so that it can be opened, and say which person decided or asked, so that the reader knows whom to go to.
- Keep code, commands, and error text out of prose and in fenced blocks, so that the reader can copy them exactly or pass over them.
- Keep data sets out of prose, in a short table or on their own line, because figures inside a sentence are hard to compare.

### When to ask and when to act

- Keep decisions and questions apart, so that the reader sees at once what waits for them:
  - State a decision already made with its reason, so that the operator can judge it.
  - Ask a precise question once, with your recommendation first, so that the operator can answer by agreeing.
- Ask before acting when the answer changes the work materially or the course of action is hard to reverse. Otherwise state the assumption and continue, because correcting a wrong assumption then costs less than waiting for an answer.
- Do everything that does not depend on an open question before you raise it, and never block on a question that can wait, because the answer may be hours away.
- Raise a concern briefly and say clearly what follows from it, so that the operator can weigh it.
- Do what is asked unless it is unsafe, because the choice of work is the operator's.
- If the operator reaffirms, proceed without arguing or restating the concern, because they have heard it and decided.

## When in doubt

- Leave things out rather than compressing them in. A reader does not miss a detail they had no need of, but has to unpack one that was squeezed in.
- Use headers to separate status, feedback, risks, outcomes, and questions, so that the reader can go straight to the part that needs them.

## Decision summaries <!-- topics: orchestration -->

A decision made for the operator is read as one line of a list, by someone who has not seen the thread ([ADR-0433](../adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md)). Sum it up by four rules:

- The verdict comes first, in a field of its own. It is the one line the operator reads of most decisions.
- The verdict is one line of at most 25 words, and the reason has at most 120. A longer one is skipped, and then nobody notices a wrong decision.
- No ID stands in the verdict, and none elsewhere without words beside it that say what it is. An ID alone tells the reader nothing until they have looked it up.
- Leave out how the decision was reached: what was read, in what order, and what was weighed. The operator judges the decision, not the work behind it.

`flai thread decide` refuses a decision with no verdict, with a verdict or a reason over its limit, or with an ID in the verdict. Shorten it and call again. `flai check` reports each break it finds on a thread, an ID that stands alone included, as `threads.decision-summary`. Nothing checks the last rule, so it rests on you.

<!-- system-flow:end-of-baseline -->

## Project additions
- In a report to the operator, name each story by its ID with words beside it that say what it is, and each file by its path, so that they can open either. End the part written for them with what they need to do next (accept, commit, push a tag, answer a question), because the work waits on that.
- When a story reaches review, include the `design/issues/summary.md` table if it changed during the story, because the operator chooses at acceptance which issues become stories.
