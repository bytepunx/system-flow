---
id: D-0741
title: "S-0917 waits only on TH-1419: may T-3888 move to a story of its own with after S-0917: Recommended: yes"
kind: answer
sources: [TH-1433]
topics: [flai, planning, release]
paths: [design/workflows/board.md, system-flow.yaml]
date: 2026-12-10
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0741 S-0917 waits only on TH-1419: may T-3888 move to a story of its own with after S-0917: Recommended: yes

Merged into D-0740, which holds this fact with its sources: a change that makes this repository's `design/workflows/board.md` use a field only an unreleased flai reads lands in a story of its own, pulled once a release that reads it is installed on the host.

The operator, alex, confirmed the orchestrator's recommendation on TH-1433, which cites ADR-0307 § Decision. T-3888's work became S-0927.

Source: TH-1433.
