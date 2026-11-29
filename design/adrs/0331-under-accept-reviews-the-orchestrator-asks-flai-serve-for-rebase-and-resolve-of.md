---
id: ADR-0331
title: "Under accept_reviews the orchestrator asks flai serve for rebase and resolve of a story in review whose last flai verify did not pass at its branch's head or does not cover main, through flai accept --resolve --by orchestrator and an MCP tool resolve, in place of a thread to the operator"
status: accepted
date: 2026-11-29
supersedes: []
superseded_by: []
refines: [ADR-0093, ADR-0278, ADR-0313]
---

# ADR-0331 Under accept_reviews the orchestrator asks flai serve for rebase and resolve of a story in review whose last flai verify did not pass at its branch's head or does not cover main, through flai accept --resolve --by orchestrator and an MCP tool resolve, in place of a thread to the operator

## Context

[I-0386](../issues/I-0386-a-story-in-review-whose-close-out-fails-after-main-moved-waits-for-the-operator.md): on 2026-11-16 three stories of E-0034 had been in review for 87 hours between them. S-0742's close-out, asked again by the orchestrator after main moved, stopped at `vet` in 34 seconds; S-0747's stopped at `sync` in a second; S-0739's branch undid a line main added. For each, the orchestrator could do no more than open a thread recommending that the operator send the story back. Five backlog stories waited on them in `after`, and the board starved: 48 `ready-empty` events in a week.

What the orchestrator lacked was not a mechanism. [ADR-0313](0313-rebase-and-resolve-runs-as-a-flai-serve-job-that-rebases-a-review-story-s.md) already runs rebase and resolve as a flai serve job with no model: it rebases the review story's branch onto main, closes it out at the rebased head, leaves the story in review when that passes, and sends it back to its agent through [ADR-0248](0248-every-acceptance-commits-the-main-checkout-s-uncommitted-files-under-wip-design.md)'s thread only when the rebase stops on conflicts or a step fails. But ADR-0313 kept ADR-0302's rule that `flai accept --resolve` is the operator's alone: it refuses `--by orchestrator` and `FLAI_ROLE=orchestrate`. A plain close-out job, which the orchestrator may ask for with the MCP tool `verify`, never sends a story back. So a story in review whose close-out does not pass waits for the operator, however clear the next step is.

## Decision

Under `orchestration.permissions.accept_reviews`, the orchestrator asks flai serve for rebase and resolve of a story in review whose last `flai verify` did not pass at its branch's head, or does not cover the main branch, through `flai accept --resolve --by orchestrator` and an MCP tool `resolve`, in place of a thread to the operator.

1. **The request.** `flai accept S-nnnn --resolve --by orchestrator`, and under `FLAI_ROLE=orchestrate`, is taken while the project's `accept_reviews` is on, and refused while it is off, naming the permission. It asks flai serve for the same job of kind `resolve` that the operator's request asks for (ADR-0313 §1 to §7): one job per story, the same rebase, the same close-out, the same send-back. The orchestrator's request is journaled with `by: orchestrator`.
2. **When it is taken.** Beyond the refusals the operator's request meets (not a story, not in review, nothing holds it), the orchestrator's is refused unless the verify is what holds the story: its last `flai verify` did not pass, or passed at a commit other than its branch's head, or the acceptance preview lists `verify_behind_main` ([ADR-0291](0291-every-acceptance-but-the-merge-queue-s-landing-waits-for-a-flai-verify-over.md)). The refusal names the blockers that hold it instead. A story held only by what a rebase and a close-out cannot settle, such as a line its branch undoes on main ([ADR-0155](0155-a-rebased-story-branch-that-undoes-main-s-change-to-a-path-is-recorded-at-sync.md)), an open thread, or an unticked criterion, stays the operator's, as before.
3. **The MCP tool.** `resolve`, with `{story}`, is the orchestrator's alone, under `accept_reviews`, as `accept` and `queue_add` are. It runs this host's `flai accept <story> --resolve --by orchestrator --json` on the host, as `accept` runs `flai accept --by orchestrator` ([ADR-0278](0278-the-orchestrator-accepts-through-an-mcp-tool-that-runs-flai-accept-on-the-host.md)), and answers its answer: the job, whether it started or one was running, its log, or the refusal. `flai guard` gives the orchestrator `resolve` under `accept_reviews`, and `flai accept --resolve --by orchestrator` in its shell where `accept-as-self` already gives it `flai accept`.
4. **What the orchestrator does.** Under `accept_reviews`, when a story in review's verify does not pass at its head, the orchestrator asks for its close-out once with `verify`, as before. When that close-out does not pass, or the preview lists `verify_behind_main`, it calls `resolve` on the story, logs it with `activity_log`, and opens no thread. The job's `verified` event ends it: passed, the story stays in review and starts the orchestrator again ([ADR-0329](0329-a-passed-close-out-or-rebase-and-resolve-job-of-a-story-still-in-review-starts.md)), which accepts or enqueues it; stopped or failed, the job has sent the story back to its agent, and there is nothing more for the orchestrator to do.
5. **What stays.** The dashboard's Rebase and resolve button and the host method `accept.resolve` stay the operator's, with the operator's `--by`. `--resolve` still accepts nothing and merges nothing, and is refused beside an acceptance's flags. A plain close-out job still never sends a story back.

This refines ADR-0313, whose request it gives the orchestrator under one permission, ADR-0093, whose orchestrator under `accept_reviews` gains the request, and ADR-0278, whose host-run tool it follows.

## Consequences

- A story in review whose close-out stops after main moved goes back to its agent within one orchestrator run and one close-out, with no operator: the stall I-0386 measured, 30 hours on the longest wait, becomes the length of a close-out.
- A close-out that stops on a flaky test sends the story back too, since the job cannot tell a flaky failure from a real one. The agent closes it out again; that costs an agent session, not the operator's time.
- The orchestrator cannot loop on a story: once the job passes, the verify passes at the head and the orchestrator's request is refused; once it sends the story back, the story is not in review.
- A story held by an undone line of main's, or by anything else the job does not settle, still waits for the operator.
- The orchestrator's thread asking the operator to send a story back is no longer opened, so fewer threads await the operator.

## Alternatives considered

- **A close-out job of a story in review sends it back on a stop.** It needs no new tool, but it changes every close-out, the operator's and the agent's included, and makes a close-out asked by anyone a send-back. The resolve job already exists for this, with its own outcome and record.
- **Let the orchestrator move the story back to in-progress with `item_move`.** It sends back without the rebase, so a story whose close-out stopped only because its branch was behind main costs an agent session the job would have saved, and it opens no thread naming the step and its findings for the agent.
- **Keep the operator's request alone, and remind the operator.** It is what I-0386 measured: the operator was not there for days.
- **Give the orchestrator `--resolve` with no condition.** A story whose verify passes at its head needs no rebase from the orchestrator: it accepts or enqueues it. Without the condition the orchestrator could start a job that only repeats a passing close-out.
