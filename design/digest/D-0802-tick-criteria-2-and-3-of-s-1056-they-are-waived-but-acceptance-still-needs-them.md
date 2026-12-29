---
id: D-0802
title: "Tick criteria 2 and 3 of S-1056? They are waived, but acceptance still needs them ticked: write the stor(y|ies) for the remediations"
kind: answer
sources: [TH-1653, S-1070]
topics: [dashboard, agents, flai, cli, go, code, all]
paths: [flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents.go, flai/internal/serve/agents_test.go, flai/internal/serve/mcpwait_test.go, flai/internal/serve/usage.go, flai/internal/serve/usage_test.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_launch_test.go, flai/internal/serve/start.go, flai/internal/serve/start_test.go, flai/internal/serve/restart.go, flai/internal/serve/restart_test.go, flai/internal/serve/commit.go, flai/internal/serve/commit_test.go, flai/cmd/serve_agent_run.go, flai/cmd/serve_actions_test.go, flai/internal/hostapi/writes_describe_test.go, design/system/flai-cli.md, docs/operators/index.md, docs/users/flai.md, flai/internal/actions/refusal.go, flai/internal/actions/refusal_agent.go, flai/internal/actions/refusal_test.go, flai/internal/hostapi/contract_test.go, flai/internal/serve/container_test.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, design/system/flaiover-dashboard.md, design/issues/I-0556-a-thread-asking-the-operator-to-waive-a-criterion-can-be-resolved-with-no.md, design/issues/summary.md]
date: 2026-12-28
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0802 Tick criteria 2 and 3 of S-1056? They are waived, but acceptance still needs them ticked: write the stor(y|ies) for the remediations

Merged into D-0787: when the operator answers a review's findings by asking for stories, the story's agent makes an issue and a draft story for each finding, rather than the fixes in the story under review. Here the operator, alex, answered TH-1653 on S-1056 with "write the stor(y|ies) for the remediations" at 2026-12-28T23:32:15Z. Read D-0787 for the whole fact.

The title's question no longer arises. Since S-1070 a waived criterion needs no tick to be accepted ([ADR-0406](../adrs/0406-a-criterion-the-operator-waived-holds-neither-the-acceptance-nor-the-validating.md), which names TH-1653 as its example).

Sources: TH-1653, S-1070.
