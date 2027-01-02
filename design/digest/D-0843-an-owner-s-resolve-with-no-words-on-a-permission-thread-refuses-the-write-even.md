---
id: D-0843
title: An owner's resolve with no words on a permission thread refuses the write, even when their allow follows it, so the agent makes the same write again to ask on a new thread
kind: cause
sources: [S-1090, I-0597, TH-1765, TH-1766, S-1100]
topics: [flai, threads, delegation]
paths: [flai/internal/ask/ask.go, ".claude/agents"]
date: 2026-12-31
status: active
absorbed_by: ""
asked_again: []
cited: [S-0997, S-1164, T-5035]
---

# D-0843 An owner's resolve with no words on a permission thread refuses the write, even when their allow follows it, so the agent makes the same write again to ask on a new thread

While auto-approve is off, a story's agent's write under `.claude/` asks on a permission thread through flai's `permission_prompt`. `answerOn` in `flai/internal/ask/ask.go` takes the first entry by an owner after the request that decides, and reads no later one. A plain entry decides by its first word: a word such as `allow` lets the write through, and anything else refuses it. Resolving a thread with no reason writes `Resolved.`, so it reads as a refusal.

On TH-1765 the operator, alex, resolved the thread and replied `allow` 22 seconds later. S-1090's write was refused with "the operator refused: Resolved." (I-0597). From its Decisions (`wip/archive/agents/S-1090.md`): "TH-1765 held the operator's `allow`, but after a bare `Resolved.`, which flai took as a refusal". The write made again opened TH-1766, where a plain `allow` let it through.

So an agent refused with the words `Resolved.` reads the thread with `thread_get`. When the owner's own `allow` is there, it makes the same write once more, which asks on a new thread, and says there that `allow` as the first reply is needed. When the owner did refuse, the refusal stands, and the agent does not ask again.

This replaces D-0828, which also held that a confirmed recommendation refuses the write. S-1100 ended that part: since [ADR-0420](../adrs/0420-the-owner-s-confirmation-of-a-recommendation-on-a-permission-thread-is-their.md), an owner's confirmation answers as the recommendation begins, `allow` or `refuse`. A flai released before S-1100 still reads any confirmation as a refusal. S-1100 left the bare resolve as it was, since what it means needs a decision of its own.

I-0597 is open. Once it is fixed, this entry no longer holds.

Sources: S-1090, I-0597, TH-1765, TH-1766, S-1100.
