---
id: D-0858
title: A flai Go test that writes a recommendation while a held write polls the thread uses threads.ReplyWith, one write, not ask_test.go's recommend helper, whose two writes let the poll read a plain reply between them
kind: cause
sources: [S-1132, S-1100]
topics: [testing, go, flai, code]
paths: [flai/internal/ask/ask_test.go]
date: 2027-01-01
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0858 A flai Go test that writes a recommendation while a held write polls the thread uses threads.ReplyWith, one write, not ask_test.go's recommend helper, whose two writes let the poll read a plain reply between them

`TestARecommendationIsNotAnAnswerWhenNoOwnerIsNamed`, which came with S-1100, failed now and then, and failed the GitHub workflows of flai 1.136.47. S-1132 found the test at fault, not `flai/internal/ask/ask.go`. Its Goal gives the cause:

```text
The helper `recommend` writes the orchestrator's entry in two steps: a plain
reply first, then a second write that marks the entry's heading
`(recommendation)`. The test holds a write in the background, which reads the
thread every 10 milliseconds. This test names no owner, so anyone's plain
reply answers.
```

So a held write that read the thread between the two steps took the orchestrator's plain `allow` as the answer. The test now calls `threads.ReplyWith` with `threads.Marks{Recommendation: true}`, which puts the thread file in place with one rename: "it is how flai writes a recommendation today, and `allow` passes its check" (`wip/archive/agents/S-1132.md`, Decisions).

`recommend` stays for its other callers. It writes a recommendation as an older flai did, with no check of its first word, where `ReplyWith` refuses one on a permission thread that begins with no word that allows or refuses ([ADR-0420](../adrs/0420-the-owner-s-confirmation-of-a-recommendation-on-a-permission-thread-is-their.md)). Its two writes do no harm where the test names an owner, or holds no write while it writes. A new test that holds a write with no owner named uses `ReplyWith`. More widely, a test that puts a file into a state while flai code polls it writes that state in one step.

Sources: S-1132 (`wip/archive/agents/S-1132.md`, Decisions, and its story's Goal and Planning); S-1100.
