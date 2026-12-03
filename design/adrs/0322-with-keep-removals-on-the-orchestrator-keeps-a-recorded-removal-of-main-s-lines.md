---
id: ADR-0322
title: "With keep_removals on, the orchestrator keeps a recorded removal of main's lines that the story's narrative names under Decisions, through flai accept, accept, and queue_add, recorded as the operator's keep is"
status: accepted
date: 2026-11-28
supersedes: []
superseded_by: [ADR-0339]
refines: [ADR-0093, ADR-0155, ADR-0278]
---

# ADR-0322 With keep_removals on, the orchestrator keeps a recorded removal of main's lines that the story's narrative names under Decisions, through flai accept, accept, and queue_add, recorded as the operator's keep is

## Context

[ADR-0155](0155-a-rebased-story-branch-that-undoes-main-s-change-to-a-path-is-recorded-at-sync.md) records each path where a rebased story branch removes lines main added, and holds the story's acceptance until the operator restores the path, keeps the removal with `flai accept --keep-removal <path> --reason "<why>"`, or sends the story back. It refused the keep to the orchestrator: "it cannot tell an intended removal from a lost change". The merge queue never batches such a story ([ADR-0173](0173-a-merge-queue-in-flai-serve-with-no-model-runs-behind-the-merge-queue-host.md)), and a keep lands by hand ([ADR-0225](0225-while-the-merge-queue-batches-and-is-not-held-the-operator-s-acceptance-of-a.md)). [ADR-0297](0297-a-markdown-line-of-main-s-that-a-rebased-branch-removes-is-not-undone-when-a.md) and [ADR-0309](0309-a-line-main-added-is-undone-only-when-the-rebased-branch-removes-it-at-the-line.md) narrowed what counts as undone, but a line the branch rewrites with other words is still undone.

[I-0415](../issues/I-0415-the-orchestrator-s-accept-takes-no-keep-removal-so-a-story-that-rewrites-a-line.md) records the case ADR-0155 did not weigh. S-0811 rewrote main's sentence "nothing else reads the keys yet" in `design/system/workflow.md` and `docs/operators/runbooks/change-the-board.md`, because the sentence named the publish as still to come and the story built it. The story's agent said the removal was a rewrite. The orchestrator checked both removals and found them deliberate. Neither could keep them: the orchestrator's `accept` tool ([ADR-0278](0278-the-orchestrator-accepts-through-an-mcp-tool-that-runs-flai-accept-on-the-host.md)) takes no keep, `queue_add` takes none, and `flai accept --by orchestrator` refuses `--keep-removal`. `flai stream restore` would bring the stale sentence back beside the new one. The orchestrator asked the operator on TH-1321, and S-0811 waited 148 hours in review, holding S-0813 to S-0815 behind it.

So the orchestrator can tell an intended removal from a lost change when the story's agent has said which it is, and the operator wants that to be enough. The plan on TH-1329, confirmed on the operator's delegation, keeps the rule behind a permission that is off by default.

## Decision

With `orchestration.permissions.keep_removals` on, the orchestrator keeps a recorded removal of main's lines, through `flai accept --by orchestrator --keep-removal`, the MCP tool `accept`, and `queue_add`, but only for a path the story's narrative names under `## Decisions`, with a reason, recorded as the operator's keep is.

1. **The permission.** `orchestration.permissions.keep_removals`, a boolean, off by default. It works only beside `accept_reviews`: every route below needs both, and refuses naming the one that is off. With it off, ADR-0155 holds unchanged, and each refusal says so and names the permission.
2. **The narrative condition.** flai refuses the orchestrator's keep of a path that the story's narrative, `wip/agents/S-nnnn.md` in the main checkout, does not name under `## Decisions`. A path is named when the section's text holds it as written in the undone record, such as `design/system/workflow.md`. That entry is the story's agent's own record that the removal is a rewrite, not a lost change. The refusal names the path and the section. The operator's keep needs no such entry.
3. **`flai accept --by orchestrator`.** It takes `--keep-removal <path>` and `--reason "<why>"` as the operator's acceptance takes them, by ADR-0155's rules: a path the record holds, one reason per path or one for all, on one line. While the merge queue batches, the orchestrator still lands nothing by hand: it keeps through `queue_add`. `--dry-run` with the keeps previews the acceptance with those paths kept.
4. **The MCP tool `accept`.** It takes `keep_removals`, each `{path, reason}`, and passes them on the host as `--keep-removal` and `--reason` pairs, with `dry_run` too. The dashboard's `accept.run` still refuses `keep_removals` with `by: orchestrator`: the dashboard's keep stays the operator's.
5. **`queue_add` and `flai queue add`.** Each takes the keeps beside `verified` and `evidence`: the MCP tool as `keep_removals`, the command as `--keep-removal` and `--reason`, only with `--by orchestrator`. The enqueue's dry run checks them as rule 2 and 3 do. The queue records them with the entry. Its eligibility leaves out of `undone_main` each path the entry keeps, so a story whose every recorded path is kept is eligible. A path the record gains after the enqueue is not kept. The batch's landing passes the entry's keeps to `flai accept --batch`, which writes them as below.
6. **The record.** Each kept path and its reason go under `### Removals kept` in the story's Notes, in the acceptance commit, as `kept by orchestrator`, as ADR-0155 writes the operator's. The orchestrator logs each keep with `activity_log`, naming the story, the path, and the narrative's entry.
7. **Unchanged.** The operator's keep, `flai stream restore`, the send back, the sync's warning, and the record of ADR-0155. ADR-0093's four conditions and its evidence still hold, and so does ADR-0278's container refusal.

## Consequences

- A story that rewrites main's line on purpose, and says so in its narrative, no longer waits for the operator at acceptance while the operator lets the orchestrator keep removals.
- A revert replayed over main's change, ADR-0155's case, is still caught: its story's agent did not mean the removal, so its narrative names no such path, and the orchestrator cannot keep it.
- The check is on the narrative's words, not on their truth. An agent that names a path in `## Decisions` for another reason lets the orchestrator keep its removal. The orchestrator's own check of the removal, and its log, are what stand behind the keep, and the operator turns the permission on knowing that.
- The story's agent now has a reason to name, in `## Decisions`, each recorded path it rewrote on purpose. The conventions say so.
- The queue's state carries the keeps, so a restart of `flai serve` keeps them.

## Alternatives considered

- **Leave ADR-0155 as it stands.** Every deliberate rewrite of main's line waits for the operator, as S-0811 waited 148 hours. Declined on TH-1329.
- **Widen ADR-0297's word rule to a near match.** S-0811's sentence changes words, so it fails any rule that keeps main's words. A looser match would also hide real reverts.
- **An orchestrator recommendation that `confirm_after` confirms.** The confirmation answers a thread, but nobody then runs the keep: the operator's `flai accept --keep-removal` is still needed.
- **No narrative condition: the orchestrator keeps what its verifier judges a rewrite.** It is ADR-0155's rejected alternative. The story's agent, who made the change, is the one who knows whether it meant the removal.
- **Let the dashboard's `accept.run` keep for the orchestrator too.** The dashboard's acceptance is the operator's, and its keeps stay the operator's.
