---
id: D-0836
title: "Plan for S-1092: eight tasks in five layers, forecast 2h, 287.50 USD a week, and one solution to confirm: Recommended: confirm all three parts of the solution, with the eight tasks and the three…"
kind: answer
sources: [TH-1770]
topics: [code, workflow, flai, cli, go, flaiover, dashboard, sveltekit, all]
paths: [design/adrs/README.md, flai/internal/hostapi/action_spec.go, flai/internal/hostapi/action_spec_test.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/writes_spec.go, flai/internal/hostapi/components.go, flai/internal/hostapi/kluster.go, flai/internal/hostapi/images.go, flai/internal/hostapi/logs.go, flai/internal/hostapi/formulas.go, flai/internal/hostapi/budget.go, flai/internal/hostapi/assistant.go, flai/internal/hostapi/upgrade.go, flai/internal/hostapi/checks_state.go, flai/internal/hostapi/usage.go, flai/internal/hostapi/forge_push.go, flai/internal/hostapi/design.go, flai/internal/actions/action.go, flai/internal/actions/action_test.go, flaiover/src/lib/server/agent.ts, flaiover/src/lib/server/agent.test.ts, flaiover/src/lib/server/upgrade.ts, flaiover/src/lib/server/upgrade.test.ts, flaiover/src/lib/flaineed.ts, flai/internal/hostapi/contract_test.go, flai/internal/hostapi/writes_test.go, flai/internal/hostapi/formulas_test.go, flai/internal/hostapi/upgrade_test.go, flai/internal/hostapi/checks_state_test.go, flai/internal/hostapi/usage_test.go, flai/internal/hostapi/design_test.go, flai/internal/hostapi/additions_test.go, design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/conventions/code-quality.md, design/issues/I-0551-every-host-api-story-appends-to-the-same-last-lines-of-writetables-required.md, design/issues/summary.md, design/adrs/0422-a-list-that-several-stories-add-to-is-kept-so-that-each-addition-is-a-unit-of.md]
date: 2026-12-31
status: absorbed
absorbed_by: "design/adrs/0422-a-list-that-several-stories-add-to-is-kept-so-that-each-addition-is-a-unit-of.md#decision"
asked_again: []
cited: []
---

# D-0836 Plan for S-1092: eight tasks in five layers, forecast 2h, 287.50 USD a week, and one solution to confirm: Recommended: confirm all three parts of the solution, with the eight tasks and the three…

The operator, alex, answered TH-1770 at 2026-12-31T04:25:57Z.

What was asked:

```text
S-1092 is planned as eight tasks in five layers. I-0551 names ways out but recommends none, so the plan proposes a solution, and the first task records it in an ADR.
```

The answer:

```text
**Recommended:** confirm all three parts of the solution, with the eight tasks and the three assumptions as planned. Add one sentence to T-4705's ADR, given below.

**Why each part:**

1. **In Go, a declaration for each addition.** ADR-0326 §3 merges a Go file only when each side adds whole declarations and changes none. Today a story adds a call inside `writeTables` and an entry inside `Examples`, which changes a declaration, so the rebase stops. With this part, each addition is a whole declaration.
2. **In the dashboard, one table sorted by method.** I checked the pair from TH-1649 against today's `REQUIRED_METHODS`. Sorted, `design.init` and `forge.push` have the `design.proposals`, `doc.*`, `docs.*`, and `file.*` methods between them, so they no longer meet.
3. **In `flai-cli.md`, a list item per method or family.** The 31 KB table row is one line, so any two changes to it conflict.

**The alternative** is to leave these stops to the merger (ADR-0400). That needs no code, but each stop still costs a model run and another close-out.

**To add to the ADR:** `HostAPIReads` in `flai/internal/guard/guard_tables.go` is also a list that host API stories add to, when the method is a read (D-0612). It is sorted, but holds several methods on a line, so two reads with nearby names can still conflict. None of the issue's instances names it, so I would leave it out of this story and have the ADR name it as a conflict that stays possible.

**The plan fits the story:**

- Eight tasks in five layers, 37 file touches, and no folder.
- T-4711 replays the recorded conflicts on real branches, with the old lists as the control. That is the test criterion 1 asks for.
- The forecast is 2h, where `flai forecast` gives 1h24m. The planner raised it to the median of ten earlier host API stories.
- The value is 287.50 USD a week, where `flai cod` gives 575. The planner spread the 3h50m over the two weeks it was lost in. The input is unchanged.

**Why this needs you:** the solution is a design decision not yet recorded, and the story's goal asks for a proposal before anything is built.

**What happens next:** S-1092 stays a draft until this is answered. `flai promote --drafts` lists it as complete, so I finalize it once you confirm.

Source: design/adrs/0326-a-rebase-that-stops-on-a-go-file-merges-it-by-top-level-declarations-when-each.md § Decision
```

Source: TH-1770.
