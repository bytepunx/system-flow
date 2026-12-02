---
id: D-0701
title: When the analyzer files an issue under the same title as one an analysis-cadence instance recorded on its branch, the instance's agent closes its own as a duplicate of the analyzer's
kind: decision
sources: [S-0864, I-0435, I-0436]
topics: [analysis]
paths: [design/workflows/formulas/analysis-cadence.md, design/issues]
date: 2026-12-02
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0701 When the analyzer files an issue under the same title as one an analysis-cadence instance recorded on its branch, the instance's agent closes its own as a duplicate of the analyzer's

S-0864, an instance of the `analysis-cadence` formula, recorded two issues on its branch while its `analyzer` step could not start: I-0436, the dashboard saved a harness flai cannot start, and I-0435, flai serve confirmed a recommendation only the operator can carry out. The analyzer then ran and filed I-0440 and I-0441 under the same titles, from `design/analysis/2026-12-02-all.md`, with S-0864's occurrence as their evidence.

The decision: the story's agent closed its own two as duplicates, each closing reason naming the analyzer's issue. The operator then chooses from the report's issues alone at acceptance, and each finding has one issue, linked from the report.

Sources: S-0864's `## Decisions`, I-0435, I-0436.
