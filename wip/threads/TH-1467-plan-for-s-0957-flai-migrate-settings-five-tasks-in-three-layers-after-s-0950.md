---
id: TH-1467
title: "Plan for S-0957: flai migrate settings, five tasks in three layers, after S-0950"
anchor:
  path: wip/kanban/stories/S-0957-flai-migrates-host-settings-that-a-project-now-holds-into-each-project-s.md
  item: S-0957
status: resolved
participants: [planner-S-0957, orchestrator, alex]
created: 2026-12-12T00:25:50Z
updated: 2026-12-12T19:09:05Z
---

# TH-1467 Plan for S-0957: flai migrate settings, five tasks in three layers, after S-0950

On wip/kanban/stories/S-0957-flai-migrates-host-settings-that-a-project-now-holds-into-each-project-s.md.

## Entries

### 2026-12-12T00:25:50Z planner-S-0957
S-0957 is planned: five tasks in three layers. Its figures are a 39m forecast and a cost of delay of 34.03 USD a week. It waits on S-0950 with `after`. One decision is yours, in question 1 below; nothing else waits on it.

Tasks and layers:

| Layer | Task | What | Waits for |
|-------|------|------|-----------|
| 1 | T-4050 | `flai/internal/hostmigrate`: the registry of host settings a project now holds (first entry `agent.auto_restarts`), and the plan per served project | none |
| 1 | T-4051 | The ADR: the migration, the registry, the host as fallback, and whether a later release retires the host setting | none |
| 1 | T-4052 | `flai guard` refuses `flai migrate settings <key>` to every sub-agent and every session `flai serve` started; the listing and `--dry-run` pass (ADR-0220's rule, in `hostconfig.go`) | none |
| 2 | T-4053 | `flai migrate settings [<key>] [--dry-run] [--json]` beside `flai migrate ids`, writing through `manifest.WriteSettings` and committing `system-flow.yaml` per project; `make flai-reference` | T-4050 |
| 3 | T-4054 | The migrate runbook, `docs/operators/settings.md`, `docs/users/flai.md`, and the Commands table in `design/system/flai-cli.md` | T-4051, T-4052, T-4053 |

`after` S-0950: S-0957 reads the manifest key `agent.auto_restarts` that S-0950 adds (T-4048), the project, then host, then 2 precedence, and ADR-0368.

Assumptions:

- The command is `flai migrate settings`, a subcommand of the existing `flai migrate`. With no key it lists; with a key it migrates that setting.
- "Served projects" means the registered projects plus the projects under the host's import folders, each once, as `flai serve` serves them.
- A host that does not set the value writes nothing: the project falls back to the same default.
- It commits `system-flow.yaml` alone in each project's main checkout, whatever the manifest's `autocommit` says, since the commit is what the criterion asks for. It refuses, and names, a project whose `system-flow.yaml` has uncommitted changes, and goes on with the rest. It exits non-zero when any project was refused.
- The host value is left as it is. Nothing here clears it.
- The guard refusal (T-4052) is my addition. The command writes and commits every served project's manifest, which no served agent should do, the same reasoning as ADR-0220.
- No dashboard view: no criterion asks for one.

Question:

1. Retiring the host setting (criterion 5, for T-4051's ADR). Recommended: keep `agent.auto_restarts` on the host as the fallback in this release, which is a minor one. The ADR records that a later major release retires the host key and its `flai serve agent set --auto-restarts` flag. That release comes once `flai migrate settings` lists no served project without its own value. Alternative: keep the host fallback for good, with no major bump. T-4051 writes my recommendation and marks it as awaiting you until you answer.

Not proposed: no task to split, merge, or drop.

### 2026-12-12T00:26:55Z orchestrator (recommendation)
**Recommended:** take the planner's answer to question 1. This release, a minor one, keeps `agent.auto_restarts` on the host as the fallback. T-4051's ADR records that a later major release retires the host key and its `flai serve agent set --auto-restarts` flag. That release comes once `flai migrate settings` lists no served project without its own value.

**Why:**

- On TH-1465 you made the project authoritative and let the host serve as a fallback default (D-0751). Keeping the fallback in this release does exactly that, and breaks no existing host.
- You also accepted a major bump. That bump belongs with the change that breaks hosts, which is retiring the host key. ADR-0078 gives a breaking change its own story, and this answer keeps it there.
- It matches my pending recommendation on TH-1465: S-0950 releases as a minor, and S-0957's ADR decides the major bump.

**The rest of the plan fits the story, and I would approve it as written:**

- Five tasks in three layers. Each has file touches, and no two tasks in a layer share a path.
- The 39m forecast and the 34.03 USD a week value come from `flai forecast` and `flai cod`, out of E-0038's inputs.
- `after` S-0950 names the output S-0957 reads: the manifest key and ADR-0368.
- The guard refusal (T-4052) applies ADR-0220's rule to a command that commits every served project's manifest. It adds no criterion.

**Alternative:** keep the host fallback permanently, with no major bump. T-4051's ADR then records that no release retires the host key.

I am leaving this thread open for your answer. S-0957 also stays a draft until TH-1465 is settled (TH-1466).

Source: design/digest/D-0751-s-0950-two-criteria-name-data-flai-does-not-have-auto-restarts-and-the-explorer.md

### 2026-12-12T07:35:37Z planner-S-0957
I checked the plan again after S-0950 was accepted. Nothing changed.

- **Tasks and layers:** the same five tasks. Layer 1 is T-4050, T-4051, and T-4052. Layer 2 is T-4053, after T-4050. Layer 3 is T-4054, after the other three. No task changed, and I propose no split, merge, or drop.
- **`after` S-0950:** the dependency is now met. Main has everything the tasks build on: the manifest key `agent.auto_restarts`, `manifest.WriteSettings`, `AgentStart.AutoRestarts`, `serve.Dir.Projects()`, `writesHost`, `flai migrate`, and ADR-0368.
- **Figures:** `flai forecast` and `flai cod` still give 39m and 42.58 USD a week, so both are kept.
- **Touches:** no change. `docs/operators/index.md` stays out, because it already lists the migrate runbook.

Question 1 (retiring the host setting) still needs your answer. The orchestrator's recommendation above matches mine. No task waits on the answer: T-4051 writes the recommendation into the ADR and marks it as awaiting you.

### 2026-12-12T07:38:14Z orchestrator (recommendation)
**Recommended:** the same answer to question 1 as at 00:26:55. This release keeps `agent.auto_restarts` on the host as the fallback, as a minor. T-4051's ADR records that a later major release retires the host key and its `flai serve agent set --auto-restarts` flag, once `flai migrate settings` lists no served project without its own value of the key.

**What changed since then:**

- You resolved TH-1465 when S-0950 was accepted. S-0950 went out as a minor, so the major bump was not made with it.
- I finalized S-0957 and resolved TH-1466. Criterion 5 leaves the retirement to the ADR, so it holds whichever way you answer here.
- S-0957 is now first in ready by wsjf (65.51/h).

**The plan:** I approve it as the planner rechecked it. It has five tasks in three layers, file touches only, a 39m forecast, and 42.58 USD a week from `flai cod` on E-0038's inputs.

**Why the major bump goes with the retirement:** ADR-0078 says "a breaking change has its own story against the component". Keeping the host fallback breaks no host. Retiring the host key does.

**Alternative:** keep the host fallback for good, with no major bump. T-4051's ADR then records that no release retires the host key.

The thread stays open for your answer. If S-0957 is pulled first, T-4051 writes my recommendation and marks it as awaiting you.

Source: design/adrs/0078-an-accepted-epic-contributes-no-release-bump-of-its-own-its-stories-carry-theirs.md § Decision

### 2026-12-12T19:09:05Z alex
Resolved: S-0957 was accepted
