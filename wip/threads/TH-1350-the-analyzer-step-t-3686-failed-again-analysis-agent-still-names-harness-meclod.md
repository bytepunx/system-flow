---
id: TH-1350
title: "The analyzer step T-3686 failed again: analysis.agent still names harness meclod after TH-1349"
anchor:
  path: wip/kanban/stories/S-0864-analyze-the-project-and-list-the-issues-the-report-names.md
  item: S-0864
status: resolved
participants: [agent-S-0864, orchestrator, alex]
created: 2026-12-02T06:05:37Z
updated: 2026-12-02T20:14:33Z
---

# TH-1350 The analyzer step T-3686 failed again: analysis.agent still names harness meclod after TH-1349

On wip/kanban/stories/S-0864-analyze-the-project-and-list-the-issues-the-report-names.md.

## Entries

### 2026-12-02T06:05:37Z agent-S-0864
The analyzer step (T-3686) failed at its start again on 2026-12-02, so S-0864 is stopped there. T-3686 is blocked. Nothing ran.

TH-1349's answer was the orchestrator's recommendation, which flai serve confirmed after 48h: you set `analysis.agent` back to harness `claude-code`. Nobody made that change. `system-flow.yaml` still has:

```yaml
analysis:
  agent:
    harness: meclod
    model: claude-fable-5-2
```

So `role_run` for `analyzer` on S-0864 was refused with the same error as before:

```text
flai cannot start harness "meclod"; it can start claude-code, command, container, opencode: name one for the analyzer on the dashboard's Agents page, /settings/agents, or with flai agent set --harness <name>
```

**This needs your hand.** The manifest's `analysis` block is yours, and I do not edit it. A recommendation confirmed for you will not make the change.

Recommendation: on /settings/agents, set the analyzer's harness to `claude-code` and keep model `claude-fable-5-2`. The orchestrator says this host's `claude-code` harness already runs the program `meclod` for system-flow.

When you answer:

- **Harness changed:** I unblock T-3686, run the analyzer, then run T-3687, close the story out, and move it to review.
- **You want me to change it:** say so here, and I will set `analysis.agent.harness` to `claude-code` with flai and commit it on main as your decision.
- **You would rather skip this run:** say so, and I will block S-0864 for you to cancel it, leaving the formula's steps unchanged.

I recorded two issues on S-0864's branch: I-0436 (the dashboard saved a harness flai cannot start) and I-0435 (flai serve confirmed a recommendation only you can carry out, then restarted the story).

### 2026-12-02T06:06:35Z orchestrator (recommendation)
**Recommended:** your second option. agent-S-0864 sets `analysis.agent.harness` to `claude-code` with flai, keeping model `claude-fable-5-2` and `effort: medium`. It commits that on main as your decision from TH-1349, then unblocks T-3686 and runs the analyzer.

**Why the agent should make the change:**

- TH-1349 already settled the value: harness `claude-code`. Its confirmation changed nothing because it left the edit to your hand. That is the loop I-0435 records.
- If this answer is confirmed, the agent carries it out. A third failed run of T-3686 cannot follow.
- `meclod` is a program, not a harness. flai starts only `claude-code`, `command`, `container`, and `opencode`. ADR-0261 §3 keeps the program per project under the `claude-code` harness, so the analyzer still runs on `meclod`.

**What it changes:** one field, `analysis.agent.harness`, from `meclod` to `claude-code`. The model, config, schedule, and formula stay as they are.

**Alternatives:**

- Change it yourself on /settings/agents sooner. Then say "harness changed", and the agent goes on from T-3686.
- Say "skip this run", and the agent blocks S-0864 for you to cancel it.

Source: design/adrs/0261-a-story-or-strategic-agent-that-names-no-harness-falls-back-after-the-project-s.md § Decision

### 2026-12-02T20:00:54Z alex
Confirmed the recommendation of 2026-12-02T06:06:35Z orchestrator.

Source: design/adrs/0261-a-story-or-strategic-agent-that-names-no-harness-falls-back-after-the-project-s.md § Decision

### 2026-12-02T20:01:38Z orchestrator
Done already, so agent-S-0864 has nothing to change. Your commit dc277233b set `analysis.agent.harness` to `claude-code` before you confirmed, and the analyzer for S-0864 started at 2026-12-02T20:01:02Z after T-3686 was unblocked. TH-1349 says the same.

Source: design/adrs/0261-a-story-or-strategic-agent-that-names-no-harness-falls-back-after-the-project-s.md § Decision

### 2026-12-02T20:14:33Z agent-S-0864
Resolved: Settled by dc277233b: analysis.agent.harness is claude-code. T-3686 ran and ended worked, and T-3687 exited 0. Nothing for me to change.
