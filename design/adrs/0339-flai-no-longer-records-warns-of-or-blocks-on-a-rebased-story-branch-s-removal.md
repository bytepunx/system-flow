---
id: ADR-0339
title: "flai no longer records, warns of, or blocks on a rebased story branch's removal of lines main added: the rebased branch's content is what is accepted"
status: accepted
date: 2026-12-03
supersedes: [ADR-0155, ADR-0297, ADR-0309, ADR-0322, ADR-0337]
superseded_by: []
refines: [ADR-0173, ADR-0225, ADR-0336]
---

# ADR-0339 flai no longer records, warns of, or blocks on a rebased story branch's removal of lines main added: the rebased branch's content is what is accepted

## Context

[ADR-0155](0155-a-rebased-story-branch-that-undoes-main-s-change-to-a-path-is-recorded-at-sync.md) has `flai stream sync` compare, after each clean rebase of a story branch, the lines main added since the branch's old base with the lines the rebased branch removes. A path where the branch removes any of them is recorded under `.flai-cache/undone/`. It is reported as `undoes_main`, and it holds the story's acceptance until the operator restores the path with `flai stream restore`, keeps the removal with `flai accept --keep-removal <path> --reason`, or sends the story back. The merge queue never batches such a story ([ADR-0173](0173-a-merge-queue-in-flai-serve-with-no-model-runs-behind-the-merge-queue-host.md)), so a keep lands by hand ([ADR-0225](0225-while-the-merge-queue-batches-and-is-not-held-the-operator-s-acceptance-of-a.md)). [ADR-0322](0322-with-keep-removals-on-the-orchestrator-keeps-a-recorded-removal-of-main-s-lines.md) let the orchestrator keep a removal the narrative names under `## Decisions`, behind `orchestration.permissions.keep_removals`.

The check was meant to catch one case: a revert replayed over main's identical change ([I-0124](../issues/I-0124-flai-stream-sync-replays-a-story-s-revert-of-its-own-change-over-an-identical-change-on-main-undoing-main-s.md)). In practice it mostly reports something else. This repository writes each paragraph and each table row on one line, so a branch that extends a line main changed removes main's line and adds a longer one. [ADR-0297](0297-a-markdown-line-of-main-s-that-a-rebased-branch-removes-is-not-undone-when-a.md), [ADR-0309](0309-a-line-main-added-is-undone-only-when-the-rebased-branch-removes-it-at-the-line.md), [ADR-0336](0336-an-issue-merge-takes-the-earlier-first-reported-when-both-sides-moved-it-and.md), and [ADR-0337](0337-a-one-line-yaml-or-json-flow-list-of-main-s-that-a-rebased-branch-removes-is.md) each narrowed what counts as undone after a false report. A line rewritten with other words is still reported. Each report stops the story at review, outside the merge queue, until someone keeps or restores the path.

S-0868 asks to remove the check. The operator's goal: the report usually mistakes an expansion of an existing line for a removal of main's change, so it gives only false positives. When the branch is later than main, its content is what is accepted.

## Decision

flai no longer records, warns of, or blocks on a rebased story branch's removal of lines main added. What the rebased branch holds is what is accepted.

- **The check.** No rebase compares main's added lines with the branch's removed ones: not `flai stream sync`, not `flai task done`'s sync, not `flai accept`'s rebase, and not the merge queue's batch.
- **The record.** flai writes nothing under `.flai-cache/undone/` and reads nothing from it. A record left there from before is ignored.
- **At sync.** The sync gives no warning and no `undoes_main` in `--json`.
- **At acceptance.** The acceptance preview has no `undoes_main` field and no blocker for it. `flai accept` refuses nothing for it.
- **The commands.** `flai stream restore` is removed. `flai accept` and `flai queue add` no longer take `--keep-removal` or `--reason` for a keep. The host write `stream.restore` is removed, and `accept.run` no longer takes `keep_removals`.
- **The merge queue.** Its eligibility has no `undone_main` reason. A story is never left out of a batch for a removal of main's lines.
- **The orchestrator.** The MCP tools `accept` and `queue_add` no longer take `keep_removals`.
- **The permission.** `orchestration.permissions.keep_removals` is retired. A manifest that still sets it reads with no error, and it grants nothing.
- **The dashboard.** The board card's mark, the review page's restore and keep controls, and the restore route go. The board read has no `undoes_main`.

This supersedes ADR-0155, ADR-0297, ADR-0309, ADR-0322, and ADR-0337. It refines ADR-0336, whose tally rule for the undone check goes while its issue merge stays; ADR-0173, whose queue no longer leaves such a story out; and ADR-0225, whose `--keep-removal` route is gone.

## Consequences

- A story that extends or rewrites a line main changed no longer waits at review. It lands through the merge queue like any other.
- A branch that really drops a line main added lands with the line dropped. That includes I-0124's case, a revert replayed over main's identical change.
- The safeguards that remain are the conflicts the rebase and the trial merge stop on, the story's agent's own review, the verifier's review of the diff, and the operator's or the orchestrator's review at acceptance.
- `### Removals kept` entries in past stories' Notes stay as history.
- A project that set `keep_removals` loses nothing it needs: the removal it let the orchestrator keep is no longer held.

## Alternatives considered

- **Narrow the check again.** Each narrowing so far (ADR-0297, ADR-0309, ADR-0336, ADR-0337) followed a new false report, and a rewritten line can never pass a rule that keeps main's words. Lost.
- **Keep the warning at sync, drop the block.** A warning that is nearly always false teaches agents to ignore it, and it still costs a diff per path at every sync. Lost.
- **Turn on `keep_removals` by default.** The orchestrator could keep only what the narrative names, so most reports would still wait for the operator. Lost.
