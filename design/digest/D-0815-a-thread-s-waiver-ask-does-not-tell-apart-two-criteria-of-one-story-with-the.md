---
id: D-0815
title: "A thread's waiver ask does not tell apart two criteria of one story with the same words: it takes the first, so the ask can read as settled while the second is open, and no story should repeat a criterion"
kind: decision
sources: [S-1075]
topics: [threads, workflow, flai, planning]
paths: [flai/internal/threads/waiverask.go, flai/internal/threads/waiverask_test.go, design/adrs/0408-a-thread-names-the-criteria-it-asks-the-operator-to-waive-and-resolving-it.md]
date: 2026-12-29
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0815 A thread's waiver ask does not tell apart two criteria of one story with the same words: it takes the first, so the ask can read as settled while the second is open, and no story should repeat a criterion

S-1075 made a thread name the criteria it asks the operator to waive ([ADR-0408](../adrs/0408-a-thread-names-the-criteria-it-asks-the-operator-to-waive-and-resolving-it.md)). The thread keeps each criterion's words, not its number, as a waiver does. The ADR does not say what happens when two criteria of the story have the same words.

The story's verifier found the case, and the agent left it, from its Decisions (`wip/archive/agents/S-1075.md`):

```text
Two criteria of one story with identical words are not told apart by a waiver ask:
it looks them up by their words, as waivers do (ADR-0408), and takes the first. If
that one is ticked and the asked one is not, the ask reads as settled. The verifier
found it. Left as it is, because no story should hold two criteria with the same
words.
```

The lookup is in `WaiverAsk` in `flai/internal/threads/waiverask.go`. An ask that reads as settled lets the thread resolve with no reason, while the second criterion still holds the story. So whoever drafts a story gives each criterion words of its own, and an agent that meets two alike has one reworded before it asks for a waiver.

Source: S-1075.
