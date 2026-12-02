---
id: D-0700
title: "The analyzer step T-3686 failed again: analysis.agent still names harness meclod after TH-1349: Recommended: your second option. agent-S-0864 sets `analysis.agent.harness` to `claude-code` with flai…"
kind: answer
sources: [TH-1350]
topics: [all]
paths: [wip/kanban/stories/S-0864-analyze-the-project-and-list-the-issues-the-report-names.md, design/issues/I-0435-flai-serve-confirms-after-confirm-after-a-recommendation-whose-action-only-the.md, design/issues/summary.md, design/issues/I-0436-the-dashboard-saves-an-agent-harness-flai-cannot-start-such-as-analysis-agent.md]
date: 2026-12-02
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0700 The analyzer step T-3686 failed again: analysis.agent still names harness meclod after TH-1349: Recommended: your second option. agent-S-0864 sets `analysis.agent.harness` to `claude-code` with flai…

The operator, alex, answered TH-1350 at 2026-12-02T20:00:54Z.

What was asked:

```text
The analyzer step (T-3686) failed at its start again on 2026-12-02, so S-0864 is stopped there. T-3686 is blocked. Nothing ran.
```

The answer:

```text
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
```

Source: TH-1350.
