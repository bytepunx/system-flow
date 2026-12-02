---
id: D-0700
title: "The analyzer step T-3686 failed again: analysis.agent still names harness meclod after TH-1349: Recommended: your second option. agent-S-0864 sets `analysis.agent.harness` to `claude-code` with flai…"
kind: answer
sources: [TH-1350]
topics: [all, analysis]
paths: [system-flow.yaml]
date: 2026-12-02
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0700 The analyzer step T-3686 failed again: analysis.agent still names harness meclod after TH-1349: Recommended: your second option. agent-S-0864 sets `analysis.agent.harness` to `claude-code` with flai…

Merged into D-0699, which holds this fact with its sources: the analyzer's harness is `claude-code`, and `meclod` is the program that harness runs on this host, not a harness flai can start.

The operator confirmed the orchestrator's recommendation on TH-1350, which cites ADR-0261 § Decision. Their commit dc277233b had already set `analysis.agent.harness` to `claude-code`, so S-0864's agent changed nothing.

Source: TH-1350.
