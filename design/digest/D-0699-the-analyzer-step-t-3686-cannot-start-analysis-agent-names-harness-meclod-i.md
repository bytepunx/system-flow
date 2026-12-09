---
id: D-0699
title: "The analyzer step T-3686 cannot start: analysis.agent names harness meclod: I have reset it, can you try this again?"
kind: answer
sources: [TH-1349, TH-1350, S-0864, S-0918]
topics: [all, analysis]
paths: [system-flow.yaml, wip/kanban/stories/S-0864-analyze-the-project-and-list-the-issues-the-report-names.md, design/issues/I-0440-the-dashboard-saves-an-agent-harness-flai-cannot-start-such-as-analysis-agent.md, design/issues/I-0441-flai-serve-confirms-after-confirm-after-a-recommendation-whose-action-only-the.md, flai/internal/manifest/agent.go]
date: 2026-12-02
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0699 The analyzer step T-3686 cannot start: analysis.agent names harness meclod: I have reset it, can you try this again?

The analyzer's harness in `system-flow.yaml` is `claude-code`. `meclod` is the program this host's `claude-code` harness runs for system-flow, not a harness. flai starts only the harnesses `claude-code`, `command`, `container`, and `opencode`, so an `analysis.agent` that names harness `meclod` cannot start.

What happened: commit b5376ac41 (2026-11-29, from the dashboard) set `analysis.agent` to harness `meclod`, model `claude-fable-5-2`. The `analyzer` step of the analysis-cadence instance S-0864, T-3686, was then refused at its start:

```text
flai cannot start harness "meclod"; it can start claude-code, command, container, opencode
```

The answer: the operator reset the harness to `claude-code` in commit dc277233b, keeping model `claude-fable-5-2`, and answered TH-1349 "I have reset it, can you try this again?" On TH-1350 they confirmed the orchestrator's recommendation of the same value, which cites ADR-0261 § Decision: the program stays per project under the `claude-code` harness, so the analyzer still runs on `meclod`. The analyzer then ran.

What S-0864's agent did meanwhile: it did not edit `analysis.agent` itself, since the manifest's `analysis` block is the operator's. It blocked the step, recorded the output in the task's Notes, and asked on a thread. When a confirmed recommendation named a change only the operator makes and the change had not been made, it asked again instead of making it (I-0441).

Since S-0918 such a value can no longer be saved: every save of an agent, from the dashboard's `settings.manifest`, `flai manifest set`, or `flai agent set`, and `flai check` refuse a harness flai cannot start, naming the ones it can, which closed I-0440. The dashboard shows that refusal beside the field. `design/system/agent-adapters.md` states the rule; the program a harness runs, such as `meclod`, stays a host setting under the `claude-code` harness.

Sources: TH-1349, TH-1350, S-0864's `## Decisions`, S-0918 (`wip/archive/agents/S-0918.md` § Decisions). D-0700 is merged into this entry.
