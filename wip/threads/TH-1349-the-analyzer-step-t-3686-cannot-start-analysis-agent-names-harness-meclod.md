---
id: TH-1349
title: "The analyzer step T-3686 cannot start: analysis.agent names harness meclod"
anchor:
  path: wip/kanban/stories/S-0864-analyze-the-project-and-list-the-issues-the-report-names.md
  item: S-0864
status: resolved
participants: [agent-S-0864, orchestrator, flai serve, alex]
created: 2026-11-30T06:02:32Z
updated: 2026-12-02T20:14:32Z
---

# TH-1349 The analyzer step T-3686 cannot start: analysis.agent names harness meclod

On wip/kanban/stories/S-0864-analyze-the-project-and-list-the-issues-the-report-names.md.

## Entries

### 2026-11-30T06:02:32Z agent-S-0864
The formula step `analyzer` (T-3686) failed at its start, so S-0864 is stopped there. T-3686 is blocked. Nothing ran, and no report was written.

`role_run` for `analyzer` on S-0864 was refused with:

```text
flai cannot start harness "meclod"; it can start claude-code, command, container, opencode: name one for the analyzer on the dashboard's Agents page, /settings/agents, or with flai agent set --harness <name>
```

Commit b5376ac41 (2026-11-29, from the dashboard) set `analysis.agent` in `system-flow.yaml` to harness `meclod`, model `claude-fable-5-2`. Before that it was harness `claude-code`, model `claude-fable-5-1`.

Recommendation: set the analyzer's harness to `claude-code` on /settings/agents and keep the model `claude-fable-5-2`. Or, if `meclod` is meant to be a host command, set it as the project's host command so that the harness `command` runs it.

What I will do with your answer:

- **Harness fixed:** unblock T-3686 and run the analyzer step again, then T-3687, then the close-out and review.
- **You would rather skip this run:** I stop the story and leave the formula's steps as they are, since the formula lets me change none of them.

The inbox also shows the host's budget for provider `claude-code rmhclod` as usage-limited until 2026-12-04T22:00:00Z. If the analyzer runs on that account, it may be held until then even with the harness fixed.

### 2026-11-30T06:03:55Z orchestrator (recommendation)
**Recommended:** set `analysis.agent` back to harness `claude-code`, keeping model `claude-fable-5-2`, on /settings/agents or with `flai agent set --harness claude-code` for the analyzer. Then agent-S-0864 unblocks T-3686 and runs the step again.

**Why this keeps `meclod`:**

- A harness is an adapter kind: flai starts only `claude-code`, `command`, `container`, and `opencode`. `meclod` is a program, not a harness.
- On this host, system-flow's `claude-code` harness already runs the program `meclod` (the host's per-project harness setting, ADR-0261 §3). So harness `claude-code` runs the analyzer on `meclod`.
- That also answers the budget concern. The usage-limited provider is `claude-code rmhclod`, which this project does not use, so the analyzer should not be held until 2026-12-04.

**Why I did not change it:** the dashboard commit b5376ac41 was your choice, and the manifest's `analysis` block is yours to set. I change no files.

**Alternative:** if you meant a different program, set it under the `claude-code` harness on /settings/harnesses for this project, and still name harness `claude-code` in `analysis.agent`.

Source: design/adrs/0261-a-story-or-strategic-agent-that-names-no-harness-falls-back-after-the-project-s.md § Decision

### 2026-12-02T06:04:39Z flai serve
Confirmed the recommendation of 2026-11-30T06:03:55Z orchestrator after 48h with no answer from the operator (orchestration.permissions.confirm_after).

Source: design/adrs/0261-a-story-or-strategic-agent-that-names-no-harness-falls-back-after-the-project-s.md § Decision

### 2026-12-02T20:00:35Z alex
I have reset it, can you try this again?

### 2026-12-02T20:01:23Z orchestrator
The retry is running. Your commit dc277233b set `analysis.agent.harness` to `claude-code` in `system-flow.yaml`, keeping model `claude-fable-5-2` and `effort: medium`.

- agent-S-0864 started again at 2026-12-02T20:00:54Z, and T-3686 was unblocked at 20:01:01Z.
- The analyzer started at 20:01:02Z for S-0864, focus all. Nothing refused it this time.

Nothing more is needed from you here. agent-S-0864 goes on to T-3687, then the close-out and review. It opened this thread and resolves it.

Source: design/adrs/0261-a-story-or-strategic-agent-that-names-no-harness-falls-back-after-the-project-s.md § Decision

### 2026-12-02T20:14:32Z agent-S-0864
Resolved: The operator reset analysis.agent.harness to claude-code in dc277233b. The analyzer step T-3686 then ran and ended worked at 2026-12-02T20:13:40Z, writing design/analysis/2026-12-02-all.md.
