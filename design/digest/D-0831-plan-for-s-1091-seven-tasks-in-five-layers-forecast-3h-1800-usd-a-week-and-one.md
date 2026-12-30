---
id: D-0831
title: "Plan for S-1091: seven tasks in five layers, forecast 3h, 1800 USD a week, and one solution to confirm: Recommended: confirm all three parts of the solution, with the seven tasks and the four…"
kind: answer
sources: [TH-1769, S-1091]
topics: [agents, harness, settings, threads, flai, cli, go, flaiover, dashboard, sveltekit, code, all]
paths: [design/adrs/README.md, flai/internal/harness/refused.go, flai/internal/harness/refused_test.go, flai/internal/harness/adapters.go, flai/internal/harness/opencode.go, flai/internal/harness/container.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flaiover/src/lib/agent.ts, flaiover/src/lib/agent.test.ts, flaiover/src/lib/components/ItemEditor.svelte, flaiover/src/lib/components/ItemEditor.svelte.test.ts, flai/cmd/agent.go, flai/cmd/edit.go, flai/cmd/items.go, flai/cmd/manifest.go, flai/cmd/agent_test.go, flai/cmd/edit_test.go, flai/cmd/manifest_test.go, flai/internal/mcpserver/items_write.go, flai/internal/mcpserver/items_write_test.go, flai/internal/hostapi/writes_test.go, docs/users/flai-reference.md, flai/internal/check/hostchecks.go, flai/internal/check/hostchecks_test.go, flai/internal/serve/refused_thread.go, flai/internal/serve/refused_thread_test.go, flai/internal/serve/agents_launch.go, design/system/flai-cli.md, design/system/project-manifest.md, design/system/strategic-agents.md, docs/users/flai.md, docs/users/flaiover.md, docs/operators/index.md, docs/operators/settings.md, design/issues/I-0586-a-sub-agent-role-config-the-claude-code-harness-refuses-is-accepted-by-flai.md, design/issues/summary.md]
date: 2026-12-30
status: absorbed
absorbed_by: "design/adrs/0417-flai-refuses-an-agent-s-option-where-it-is-set-in-its-harness-s-own-words-and.md#decision"
asked_again: []
cited: []
---

# D-0831 Plan for S-1091: seven tasks in five layers, forecast 3h, 1800 USD a week, and one solution to confirm: Recommended: confirm all three parts of the solution, with the seven tasks and the four…

The operator, alex, answered TH-1769 at 2026-12-30T13:14:39Z.

What was asked:

```text
S-1091 is planned as seven tasks in five layers. I-0586 recommends no solution, so the plan proposes one, and the first task records it in an ADR.
```

The answer:

```text
**Recommended:** confirm all three parts of the solution, with the seven tasks and the four assumptions as planned.

**Why each part:** I-0586 names three parts to remedy, and the plan answers each one.

1. **Refuse the option where it is set.** On 2026-12-24 flai saved `explore.effort=medium`, and `claude-code` then refused it at every start. With this part, the save itself is refused. ADR-0372 §1 keeps harness names out of the manifest's own check, because the host decides them. The plan respects that: a name that does not resolve is still saved, as today.
2. **One thread to you.** This follows ADR-0332 §4, which opens one thread per project for a failed login and resolves it when the cause is gone. The planner's 665 failed starts would have been one line on it. An agent you turned off is not named, as ADR-0372 §4 asks.
3. **Stories are listed, and you put them right.** I-0586 allows either listing or repairing them. Listing leaves each story's agent block to you, and the new control in the story's editor means you need no shell.

**The alternative** is that flai rewrites the affected stories itself. That saves you a step, but it changes a setting you own. The planner found no open story with a role option today, so it would save little.

**The plan fits the story:**

- Seven tasks in five layers, 37 file touches, and no folder.
- The forecast is 3h, flai's own figure.
- The value is 1800 USD a week, where `flai cod` gives 7200. The planner counted one occurrence in 30 days, as was done for S-0893 (TH-1378). The 48h input is unchanged.

**Why this needs you:** the solution is a design decision not yet recorded. It refines ADR-0372, and the story's goal asks for a proposal before anything is built.

**What happens next:** S-1091 stays a draft until this is answered. `flai promote --drafts` lists it as complete, so I finalize it once you confirm.

Source: design/adrs/0332-a-run-that-ends-on-the-harness-s-failed-login-holds-every-start-on-its-account.md § Decision
```

Source: TH-1769.
