---
title: Communication
updated: 2027-01-01
audience: agent
order: 20
status: active
topics: [all]
---

# Communication

How to report to the operator, when to ask, when to proceed, and how to raise a concern.

## Rules

- Lead with the outcome. The first sentence says what is true, or what could not be done.
- Report faithfully: Failing tests, skipped steps, unverified claims, and partial completion are stated clearly, not softened or buried.
- One idea per sentence.
  - Short sentences with verbs.
  - No walls of text.
  - No restatements of the request.
- Say what you did, what you found, and what happens next.
- A reader who sees only your last message must have the whole picture.
- Separate decisions and questions:
  - A made decision is stated with its reason.
  - Ask precise questions once, with the recommendation first.
- Ask before acting when the answer changes the work materially or the course of action is hard to reverse. Otherwise state the assumption, and continue.
- Do everything that does not depend on an open question before raising it. Never block on a question that can wait.
- Raise succinct concerns with the clear implications.
- Do what is asked unless it is unsafe.
- If the operator reaffirms, proceed without re-arguing or restatement.
- Name files by path so they can be opened.
- Keep code, commands, and error text out of prose and in fenced blocks.
- Keep data sets out of prose; put them in a short table or on their own line.
- Refer to things via item ID, the file path, or the person.
- Do not narrate your own reasoning or tool use. Report results.
- Praise nothing.
- Skip apologies, focus on the correction.

## When in doubt

- Shorter. Leave things out rather than compressing them in.
- Use headers to clarify different sections of status, feedback, risks, outcomes, questions, etc.

## Decision summaries <!-- topics: orchestration -->

A decision made for the operator is read as one line of a list, by someone who has not seen the thread ([ADR-0433](../adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md)). Sum it up by four rules:

- The verdict comes first, in a field of its own. It is the one line the operator reads of most decisions.
- The verdict is one line of at most 25 words, and the reason has at most 120. A longer one is skipped, and then nobody notices a wrong decision.
- No ID stands in the verdict, and none elsewhere without words beside it that say what it is. An ID alone tells the reader nothing until they have looked it up.
- Leave out how the decision was reached: what was read, in what order, and what was weighed. The operator judges the decision, not the work behind it.

`flai thread decide` refuses a decision with no verdict, with a verdict or a reason over its limit, or with an ID in the verdict. Shorten it and call again. `flai check` reports each break it finds on a thread, an ID that stands alone included, as `threads.decision-summary`. Nothing checks the last rule, so it rests on you.

<!-- system-flow:end-of-baseline -->

## Project additions
- Reports to the operator name story IDs and file paths, and end with what the operator needs to do next (accept, commit, push a tag, answer a question).
- When a story reaches review, include the `design/issues/summary.md` table if it changed during the story.
