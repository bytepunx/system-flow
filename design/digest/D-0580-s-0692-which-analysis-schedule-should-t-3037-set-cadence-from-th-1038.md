---
id: D-0580
title: "S-0692: which analysis.schedule should T-3037 set? (cadence from TH-1038): Recommended: weekly, `0 6 * * 1`, Mondays at 06:00 UTC, with `analysis.formula: analysis-cadence`"
kind: answer
sources: [TH-1065, TH-1038, S-0692]
topics: [analysis, cli, flai, go, template, conventions, code, all]
paths: [flai/internal/manifest/settings.go, flai/internal/manifest/settings_test.go, flai/internal/formulas/formulas.go, flai/internal/formulas/formulas_test.go, flai/internal/check/check_roles.go, flai/cmd/manifest.go, flai/cmd/manifest_test.go, flai/cmd/serve_actions_test.go, docs/users/flai-reference.md, docs/users/flai.md, docs/operators/settings.md, docs/operators/index.md, design/system/strategic-agents.md, design/system/project-manifest.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, template/CHANGELOG.md, system-flow.yaml, design/issues/I-0292-no-analysis-schedule-or-analysis-formula-is-set-so-the-analyzer-ran-once-in.md, design/issues/summary.md]
date: 2026-11-11
status: compacted
absorbed_by: ""
asked_again: []
cited: [S-0693, TH-1038, TH-1066]
---

# D-0580 S-0692: which analysis.schedule should T-3037 set? (cadence from TH-1038): Recommended: weekly, `0 6 * * 1`, Mondays at 06:00 UTC, with `analysis.formula: analysis-cadence`
