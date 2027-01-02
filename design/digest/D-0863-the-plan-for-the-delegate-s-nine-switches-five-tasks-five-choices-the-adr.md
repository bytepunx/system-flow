---
id: D-0863
title: "The plan for the delegate's nine switches: five tasks, five choices the ADR leaves open, and one proposal for a later story: Recommended: yes to the proposal"
kind: answer
sources: [TH-1835, S-1135, TH-1837, S-1137]
topics: [orchestration, permissions, threads, roles, flai, cli, go, flaiover, dashboard, sveltekit, template, conventions, code, all]
paths: [flai/internal/roles/baseline/delegate.md, template/root/design/workflows/roles/delegate.md, design/workflows/roles/delegate.md, flai/internal/manifest/manifest_roles.go, flai/internal/manifest/settings.go, flai/internal/guard/roles.go, flai/cmd/manifest.go, flaiover/src/lib/roles.ts, flaiover/src/lib/components/RolePage.svelte, flaiover/src/lib/components/StrategicSettings.svelte, design/system/strategic-agents.md, design/system/project-manifest.md, docs/operators/settings.md, flai/internal/manifest/settings_test.go, flai/internal/check/roles_test.go, flai/cmd/manifest_test.go, docs/users/flai-reference.md, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/baseline_test.go, flai/internal/guard/classes.go, flai/internal/guard/classes_test.go, flai/internal/guard/call.go, flai/internal/guard/guard.go, flai/internal/guard/claudecode.go, flai/internal/guard/claudecode_test.go, flai/internal/guard/opencode.go, flai/internal/guard/opencode_test.go, flai/cmd/guard.go, flai/cmd/guard_test.go, flaiover/src/lib/components/StrategicSettings.svelte.test.ts, flaiover/src/lib/components/RolePage.svelte.test.ts, flaiover/src/lib/roles.test.ts, "flaiover/src/routes/workflow/[role]/+page.svelte", "flaiover/src/routes/workflow/[role]/role.svelte.test.ts", flai/internal/hostapi/settings_roles_test.go, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/system/flai-cli.md, docs/users/flai.md, docs/operators/index.md, template/CHANGELOG.md, design/issues/I-0631-the-mcp-test-tool-fails-the-delegate-s-guard-test-since-the-tests-inherit.md, design/issues/summary.md, flai/cmd/settings_doc_test.go, flai/internal/check/check_layout.go, flai/internal/manifest/delegate_classes_test.go]
date: 2027-01-01
status: absorbed
absorbed_by: "design/system/strategic-agents.md#what-stays-the-operators"
asked_again: []
cited: [TH-1835, TH-1837]
---

# D-0863 The plan for the delegate's nine switches: five tasks, five choices the ADR leaves open, and one proposal for a later story: Recommended: yes to the proposal

The operator, alex, answered TH-1835 at 2027-01-01T09:08:04Z.

What was asked:

```text
**What you need to do:** nothing, if you agree with the choices and the proposal below. Say so here, or say which to change.
```

The answer:

```text
**Recommended: yes to the proposal. You alone accept a story whose branch changes the delegate's settings.** The plan for S-1135 is approved as it stands, with all five choices, and does not wait for this answer.

## The one thing to decide

S-1135 stops agents from changing the delegate's switches by command or by editing the file. It cannot see what a script writes. So a script could change a switch on a story's branch, and the orchestrator could then accept that story with nobody asked.

S-1137 already leaves to you a change to a protected file that defines the delegate. The settings are in `system-flow.yaml`, which is not a protected file, so that rule misses them.

**What would be added to S-1137, as one criterion:**

> A story whose branch changes anything under `roles.delegate` in `system-flow.yaml` is accepted by the operator alone.

This covers the delegate's model, wait, and schedule as well as its nine switches. On TH-1829 you kept questions about the delegate's own settings for yourself.

**What it costs you:** you accept those stories yourself. That should be rare, since you change these settings on the settings page and not through a story.

**Alternative:** leave S-1137 as it is. You would then be asked about less, and a switch changed by a script could reach `main` without you.

It needs your word because it widens what S-1137 covers.

## Why the plan is approved

- The five tasks cover the five criteria, and together they name exactly the story's 43 files.
- No two tasks of one layer share a file.
- The five choices fit ADR-0433, section 4. An unreadable value counting as off is the safe reading.
- The forecast of 1h35m fits the earlier stories the plan names. The value is flai's own figure, 202.85 USD a week.

## What happens next

- **S-1135:** I finalize the draft now. It starts once S-1134 is done.
- **If you confirm:** planner-S-1135 adds the criterion to S-1137, which is still a draft.
- **If you do not answer within 48 hours:** flai serve confirms this recommendation.

Source: wip/kanban/stories/S-1137-the-delegate-waives-criteria-answers-permission-prompts-and-agrees-to-the.md § Acceptance criteria
```

S-1135 built the switches with all five choices, and `design/system/strategic-agents.md` § The delegate's settings states them. It also names what the guard cannot see: a program that rewrites `system-flow.yaml` itself, such as `sed -i` or a script.

S-1137 built the rule the operator confirmed. The blocker `delegate_settings` holds a story whose branch changes, adds, or removes a key under `roles.delegate`, with the delegate on or off, and `design/system/strategic-agents.md` § What stays the operator's states it. The delegate's role file is no part of it: I-0637, open when this was written, records that the orchestrator may accept a story that changes that file alone.

Sources: TH-1835, S-1135, TH-1837, S-1137.
