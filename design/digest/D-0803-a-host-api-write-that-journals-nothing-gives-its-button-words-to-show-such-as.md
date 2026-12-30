---
id: D-0803
title: A host API write that journals nothing gives its button words to show, such as the name of a stash it made, through its spec's ran, since flaiover's actions.ts passes on a run's detail and not the write's answer
kind: decision
sources: [S-1046]
topics: [flai, flaiover, dashboard, go, code]
paths: [flai/internal/hostapi/writes_spec.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/maincheckout.go, flaiover/src/lib/actions.ts, flaiover/src/lib/components/MergeQueue.svelte]
date: 2026-12-29
status: active
absorbed_by: ""
asked_again: []
cited: [T-4724]
---

# D-0803 A host API write that journals nothing gives its button words to show, such as the name of a stash it made, through its spec's ran, since flaiover's actions.ts passes on a run's detail and not the write's answer

A write followed by its run record shows on the dashboard only what the record says: `done` and a detail. S-1046 needed the merge queue panel to name the stash that `main.stash` made, which is in the write's answer. From `wip/archive/agents/S-1046.md`, Decisions:

> The stash's name reaches the dashboard through the run record's detail: a write spec's new `ran` field gives the detail a write's answer says, and `main.stash` says "Set aside in the stash \<name>". actions.ts passes a run's detail through but not the write's data, so the merge queue panel and the hold thread's button both show it this way.

`ran` is in the `spec` type in `flai/internal/hostapi/writes_spec.go`, and `writes_methods.go` calls it only for a write that succeeded and has no journal entry. A write that journals gives its run the journal entry's detail instead, from `describe`, `asked`, or `say`. `design/system/flai-cli.md` § The run record gives `main.stash`'s detail but does not name `ran` as the way for another write.

Source: S-1046.
