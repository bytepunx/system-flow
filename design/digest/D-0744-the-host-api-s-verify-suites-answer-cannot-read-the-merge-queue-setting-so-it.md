---
id: D-0744
title: The host API's verify.suites answer cannot read the merge-queue setting, so it takes the queue as able to batch only when the story's last verify report left a tier queued or ran one for its when, and else counts every suite as needed
kind: decision
sources: [S-0917]
topics: [verify, workflow, flai, go, code]
paths: [flai/internal/hostapi/verify_suites.go, flai/internal/mergequeue/eligible.go]
date: 2026-12-10
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0744 The host API's verify.suites answer cannot read the merge-queue setting, so it takes the queue as able to batch only when the story's last verify report left a tier queued or ran one for its when, and else counts every suite as needed

The host API's method is `verify.status`; the title's `verify.suites` is a slip for the suites part of its answer, which `verifySuitesOf` fills in.

While the merge queue can batch, a move needs a suite that its transition's `verify.when` conditions only for a story the patterns match ([ADR-0359](../adrs/0359-a-transition-s-verify-gives-when-path-patterns-per-suite-so-that-while-the.md) §2). The review page's suites come from the host API, which does not know whether the queue can batch. S-0917's narrative's Decisions (`wip/archive/agents/S-0917.md`) record what it does instead:

> The host API cannot see the merge-queue setting, so verifyNextMoves and verifyUnpassed take 'the queue can batch' from the last report: a queued tier step or a ran_for note. Without one, every suite counts as needed. The merge queue's eligibility assumes the queue batches, since eligibility applies only then.

The code is `verifyQueueBatched` in `flai/internal/hostapi/verify_suites.go`. The report is evidence enough because `flai verify` leaves a tier `queued`, or notes `ran_for`, only when it found the queue able to batch. A run that did neither reads as one with the queue off, as a `flai verify --all` does.

So the review page can name a suite as needed that the batch would run, until a close-out runs with the queue on. `need.forStory` in `flai/internal/mergequeue/eligible.go` makes no such check.

Source: S-0917's narrative, § Decisions.
