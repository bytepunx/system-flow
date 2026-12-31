---
id: D-0828
title: Only the owner's first entry after the ask answers a permission thread, so a bare resolve or a confirmed recommendation there refuses the write even when an allow follows, and the agent makes the same write again to ask on a new thread
kind: cause
sources: [S-1090, I-0597, TH-1765, TH-1766, S-1069, I-0571, TH-1687, TH-1692]
topics: [flai, threads, delegation]
paths: [flai/internal/ask/ask.go, ".claude/agents"]
date: 2026-12-30
status: absorbed
absorbed_by: "design/adrs/0420-the-owner-s-confirmation-of-a-recommendation-on-a-permission-thread-is-their.md#consequences"
asked_again: []
cited: [S-1100, T-4748, TH-1778]
---

# D-0828 Only the owner's first entry after the ask answers a permission thread, so a bare resolve or a confirmed recommendation there refuses the write even when an allow follows, and the agent makes the same write again to ask on a new thread

While auto-approve is off, a story's agent's write under `.claude/` asks on a permission thread through flai's `permission_prompt`. `answerOn` in `flai/internal/ask/ask.go` takes the first entry by the story's owner after the ask as the answer. That entry must begin with a word such as `allow`. Anything else is a refusal, and no later entry is read.

Two of the operator's ways of saying yes were read as a refusal so far:

- **A resolve with no words, then `allow`.** On TH-1765 the operator, alex, resolved the thread, which wrote `Resolved.`, and replied `allow` 22 seconds later. S-1090's write was refused with "the operator refused: Resolved." (I-0597). From its Decisions (`wip/archive/agents/S-1090.md`): "TH-1765 held the operator's `allow`, but after a bare `Resolved.`, which flai took as a refusal". The write made again opened TH-1766, where a plain `allow` let it through.
- **A confirmed recommendation.** On TH-1687 the orchestrator recommended `allow` and the operator confirmed it. The confirmation begins with "Confirmed", so S-1069's write was refused (I-0571). The write made again opened TH-1692.

So an agent whose write is refused with words that are not a refusal reads the thread with `thread_get`. When the owner's own `allow`, or their confirmation of an `allow` recommendation, is there, it makes the same write once more, which asks on a new thread, and says there that a plain `allow` as the first reply is needed. When the owner did refuse, the refusal stands, and the agent does not ask again.

Both issues are open. Once they are fixed, this entry no longer holds.

Sources: S-1090, I-0597, TH-1765, TH-1766, S-1069, I-0571, TH-1687, TH-1692.
