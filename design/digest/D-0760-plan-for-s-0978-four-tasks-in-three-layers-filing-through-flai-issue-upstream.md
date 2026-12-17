---
id: D-0760
title: "Plan for S-0978: four tasks in three layers, filing through flai issue --upstream: take all 3 recommendations"
kind: recommendation
sources: [TH-1499]
topics: [assistant, conventions, flai, cli, go, template, code, all]
paths: [flai/internal/roles/baseline/assistant.md, design/workflows/roles/assistant.md, template/root/design/workflows/roles/assistant.md, design/adrs/README.md, design/system/strategic-agents.md, design/system/continuous-improvement.md, docs/users/flai.md, template/CHANGELOG.md, flai/internal/serve/upstream.go, flai/internal/serve/upstream_test.go, flai/cmd/issue.go, flai/cmd/issue_test.go, flai/internal/issues/issues.go, flai/internal/issues/record.go, flai/internal/issues/record_test.go, docs/users/flai-reference.md, flai/internal/guard/assist_test.go, flai/internal/guard/roles.go, flai/internal/roles/baseline_test.go, design/system/flai-cli.md, docs/operators/settings.md, flai/cmd/project.go, flai/internal/issues/stories.go, flai/cmd/guard.go, flai/cmd/guard_test.go, flai/internal/guard/elsewhere.go, flai/internal/guard/guard.go, flai/internal/guard/guard_refusals.go, design/adrs/0387-the-operator-s-assistant-files-a-gap-in-flai-or-flaiover-in-the-system-flow.md, design/issues/I-0498-flai-test-does-not-report-an-environment-variable-flai-newly-reads-that-docs.md, design/issues/summary.md]
date: 2026-12-17
status: absorbed
absorbed_by: "design/adrs/0387-the-operator-s-assistant-files-a-gap-in-flai-or-flaiover-in-the-system-flow.md#decision"
asked_again: []
cited: [TH-1499]
---

# D-0760 Plan for S-0978: four tasks in three layers, filing through flai issue --upstream: take all 3 recommendations

The operator, alex, answered TH-1499 at 2026-12-17T03:08:39Z.

What was asked:

```text
S-0978 has four tasks in three layers, a forecast of 1h15m, and a cost of delay of 50 USD a week. Three of the choices the story left open are planned on my recommendation below. Confirm them or answer otherwise. A different answer changes T-4143, and the wording of T-4144 and T-4146.
```

The recommendation it overruled:

```text
**Recommended:** confirm all three choices as the planner proposes them, and drop S-0976 from `after`.

The plan itself fits S-0978: four tasks in three layers, file touches only, 1h15m, and 50 USD a week. The tasks cover all seven criteria.

1. **Reach system-flow with `flai issue new`, `bump`, and `list --upstream`.** The flag names one project and one kind of write, so the guard can let it through and refuse the rest, as criterion 6 asks.
2. **Find system-flow by its manifest's `repo`, `github.com/bytepunx/system-flow`.** This checkout's manifest has that value. A host setting would be one more thing to set on each host, and any project may take the name `system-flow`.
   - A fork under another `repo` is not found. The assistant then says the gap was not recorded, as criterion 5 asks.
3. **Leave the issue uncommitted in system-flow's main checkout.** The next acceptance there commits it (ADR-0248). A commit from another project's turn would be a git write that criterion 6 keeps closed.
   - The cost: the issue stays uncommitted until that acceptance. A story start commits it earlier only when the story was made from one of the uncommitted issues (ADR-0352).

**Drop S-0976 from `after`:** S-0978 reads nothing S-0976 writes, and `after` is not for keeping two stories off one file (ADR-0230). Keep S-0977, whose ADR the role step and T-4146 cite. The planner makes this edit once it is confirmed.

**For T-4146:** ADR-0380 § 4 refuses the `assistant.*` methods of `flai hostapi`, not `issue.new`. Do not cite it as the reason the host API was passed over; check what the guard answers for `issue.new` and write that.

**Why this waits for you:** no ADR or design section records choices 1 to 3, and the story's Notes say they are not chosen. S-0978 stays a draft until they are answered. It loses no time meanwhile, since it waits for S-0977, in progress.

Source: design/adrs/0230-a-ready-story-whose-claim-overlaps-a-story-in-progress-is-held-only-when-a.md
```

The operator's answer:

```text
take all 3 recommendations
```

Source: TH-1499.
