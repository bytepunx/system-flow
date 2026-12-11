---
id: D-0688
title: A close-out job of one round carries no round fields, and round_reasons lives on the job's status alone, not on closeout.Progress, so Progress stays comparable
kind: decision
sources: [S-0824, T-3553]
topics: [verify, serve, dashboard]
paths: [flai/internal/closeout/closeout.go, flai/internal/hostapi/resolve_status.go]
date: 2026-11-29
status: absorbed
absorbed_by: "design/system/flai-cli.md#the-close-out-job"
asked_again: []
cited: []
---

# D-0688 A close-out job of one round carries no round fields, and round_reasons lives on the job's status alone, not on closeout.Progress, so Progress stays comparable

ADR-0330 §6 has `closeout.Status` read a job's round lines into `round`, `rounds`, and `round_reasons`, which `resolve.status` answers and the review page shows, and says "a job of one round says nothing of rounds". S-0824 settled how the record says nothing. Its narrative's Decisions say:

> T-3553: a job of one round carries no round fields at all (round 0, omitted), as ADR-0330 §6 says it says nothing of rounds; RoundReasons is on JobStatus only, keeping Progress comparable.

So a later field on a job's rounds goes on the job's status beside `round_reasons`, and leaves `closeout.Progress` a value compared whole; a reader takes an absent `round` as a job of one round.

Sources: S-0824 (`wip/archive/agents/S-0824.md`, Decisions), T-3553; ADR-0330.
