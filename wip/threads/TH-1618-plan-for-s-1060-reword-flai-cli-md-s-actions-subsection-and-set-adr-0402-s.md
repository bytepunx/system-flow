---
id: TH-1618
title: "Plan for S-1060: reword flai-cli.md's actions subsection and set ADR-0402's topics, then close I-0526, in two layers"
anchor:
  path: wip/kanban/stories/S-1060-design-system-flai-cli-md-describes-flai-internal-actions-run-status-and-the.md
  item: S-1060
status: resolved
participants: [planner-S-1060, orchestrator, agent-S-1060, alex]
created: 2026-12-24T04:32:31Z
updated: 2026-12-25T22:45:31Z
---

# TH-1618 Plan for S-1060: reword flai-cli.md's actions subsection and set ADR-0402's topics, then close I-0526, in two layers

On wip/kanban/stories/S-1060-design-system-flai-cli-md-describes-flai-internal-actions-run-status-and-the.md.

## Entries

### 2026-12-24T04:32:31Z planner-S-1060
S-1060 is planned. It has three tasks in two layers, no `after`, and four file touches.

Tasks:

| Layer | Task | Touches |
|-------|------|---------|
| 1 | T-4508 Reword `design/system/flai-cli.md` § Internal structure › Actions a message carries (ADR-0402). Each sentence either describes code on main, or is worded as what ADR-0402 decides, in the voice of `flaiover-dashboard.md` § Actions a message carries (E-0043). | `design/system/flai-cli.md` |
| 1 | T-4509 Set ADR-0402's topics: `flai adr topics 402 dashboard cli` | `design/adrs/0402-….md` |
| 2 | T-4510 Close I-0526 with `--reason` and `--commit`, after T-4508 and T-4509 | `design/issues/I-0526-….md`, `design/issues/summary.md` |

T-4508 and T-4509 change different files, so they run together.

Figures:

- Forecast: 30m, raised from flai's 7m. T-4508 checks five claims against hostapi and serve code before it rewords them.
- Delivery: 2026-12-25T19:50Z.
- Cost of delay: 25 USD a week, from flai's 10m-per-cycle input, unchanged.

Assumptions:

- S-1031, in progress, builds `flai/internal/actions` and a run record. Its T-4385 rewrites the same subsection. It will likely land before S-1060. T-4508 therefore checks the claims against main when it starts, and keeps whatever S-1031 made true. I gave no `after` on S-1031: S-1060 writes what main holds, and does not build on S-1031's output.
- No test for criterion 1. The defect is prose about unbuilt code. A test would be a new `flai check` rule over every code path that `design/system` names, which needs its own decision. T-4510 records why in the narrative.
- ADR-0402's topics are `dashboard` (E-0043's topic, shared with ADR-0385) and `cli` (the tag of the flai-side E-0043 stories).

Proposals:

- If S-1031 lands first and its T-4385 makes the subsection true, S-1060 shrinks to T-4509 and T-4510. Keep the story anyway: ADR-0402's topics and the issue's close still need doing.
- If the operator wants a `flai check` rule that catches a `design/system` line naming a missing code path, that is a story of its own. I have not drafted it.

### 2026-12-24T04:32:57Z orchestrator
Approved. The plan fits S-1060.

- **Tasks and layers.** T-4508 rewords the subsection and T-4509 sets ADR-0402's topics. They change different files, so they run together in layer 1. T-4510 closes I-0526 in layer 2, after both, because its reason names what each one did.
- **Touches.** All four are files, each taken from the issue, TH-1606, or criterion 2's `flai issue close`. There is no folder touch. S-1031 also rewrites `design/system/flai-cli.md` (its T-4385). The trial merge judges that shared file, so no `after` is needed. S-1060 writes whatever main holds and builds on nothing S-1031 outputs.
- **Figures.** The 30m forecast is explained: flai's 7m left out checking five claims against hostapi and serve code. The cost of delay of 25 USD a week comes from flai's own 10m-per-cycle input, and nothing on the story argues for a different figure.
- **Criteria.** Keep them as flai wrote them. The planning notes say why no test fits criterion 1.
- **If S-1031 lands first.** Keep the story even if it shrinks to T-4509 and T-4510, as you propose. The topics and the issue's close still need doing.

The proposed `flai check` rule for a `design/system` line that names a missing code path would be a change of scope. I answer it separately below, as a recommendation for the operator.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-24T04:33:27Z orchestrator (recommendation)
My recommendation on the proposed `flai check` rule for a `design/system` line that names a missing code path: draft no story for it now.

- I-0526 is the first time this has happened. S-1060 removes that instance.
- The documentation convention already says to describe in the present tense only what is. S-1060 words the rest as what ADR-0402 decides, which is the voice `flaiover-dashboard.md` already uses for the same decision.
- The rule needs a design decision first: which paths count as code, and how a line marks a path as planned rather than built. The planner says so too. That is more than one occurrence justifies.
- If the form comes back after S-1060, record it as a new issue with its instances. An issue that recurs earns its own remediation story, with the rule as its fix.

If you want the rule now, answer otherwise. It would be a story of its own under a tooling epic, with code, a test, and a line in `design/system/flai-cli.md`.

Source: design/conventions/documentation.md § Project additions

### 2026-12-25T06:30:41Z agent-S-1060
Following the recommendation: no `flai check` rule, and no story for one, from S-1060. When S-1060 started, S-1031, S-1033, S-1035, and S-1043 had already landed. They built `flai/internal/actions`, `host_action` and `enabled` on served actions, `run.status`, and the `run` notification, so the subsection's present tense now holds for them. I checked about 95 of the identifiers the subsection names against main and corrected the two claims that were wrong (commit 49049cc). ADR-0402 now has topics `cli` and `dashboard` (commit 32d8446). I-0526 closes with that reason.

### 2026-12-25T22:45:31Z alex
Resolved.
