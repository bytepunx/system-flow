---
id: ADR-0385
title: "The operator works through flaiover, and each need for direct shell access is friction to record and remove, except where a document gives the reason a step stays in a shell"
status: accepted
date: 2026-12-16
supersedes: []
superseded_by: []
refines: [ADR-0014]
topics: [dashboard, conventions]
---

# ADR-0385 The operator works through flaiover, and each need for direct shell access is friction to record and remove, except where a document gives the reason a step stays in a shell

## Context

The operator said on 2026-12-16:

> For now, we are using points of friction as opportunities to refine our system and ensure things work as intended. The goal is always to streamline what the operator can accomplish through flaiover and remove reasons the operator needs to intervene directly with shell access.

No document says this. Decisions that follow it each argue it again for their own case:

- [ADR-0039](0039-a-settings-host-action-turned-on-only-in-a-shell-lets-the-dashboard-change-the.md) lets the dashboard change the host's settings, and keeps the one consent to that in a shell.
- [ADR-0040](0040-one-flai-host-per-machine-runs-flai-serve-and-each-project-s-mcp-server-as-its.md) lets the dashboard restart `flai serve` and upgrade flai without a shell.
- [ADR-0259](0259-enabling-kluster-on-a-project-with-no-kluster-block-writes-one-naming-only-its.md) works a project's kluster from the dashboard, and names the two steps that stay outside it.
- [ADR-0381](0381-the-operator-s-assistant-clones-a-repository-with-git-clone-and-imports-one.md) and [ADR-0383](0383-the-operator-s-assistant-publishes-this-project-with-flai-release-pending-or.md) let the operator's assistant import a repository and publish one, so that the operator opens no shell for either.

[ADR-0014](0014-design-issues.md) records friction in `design/issues/` with its count and cost. It does not say that a trip to the shell is friction, so such trips are made and forgotten.

The case that prompted this decision came from another project. Its operator asked the assistant to release a fix to a dependency, and the assistant twice told them to do it by hand. A resumed conversation had not picked up the assistant's current instructions, which S-0975 addresses, and two permissions did not exist, which S-0976 addresses.

## Decision

**The operator works through flaiover, and each need for direct shell access is friction to record and remove, except where a document gives the reason a step stays in a shell.** This refines ADR-0014 with one more kind of friction.

1. **The goal.** What the operator can do through flaiover is streamlined over time, and the reasons to open a shell on the host are removed. This part lasts.
2. **How it is pursued now.** Friction met in use is how the system is refined. Each time the operator has to use a shell for something flaiover could do, or an agent has to send them to one, it is recorded as an issue under `design/issues/`, like any other friction. The operator chooses which issues become stories.
3. **What a new feature owes.** The operator can use it from the dashboard, or its design says why not.
4. **What it does not do.** It removes no consent, permission, or host action that protects the operator, and it is no argument for a wider default. A step whose point is that the operator gives it on the host stays there.
5. **What may stay in a shell.** A step stays only for a reason a document gives. Turning the `settings` host action on is the example: ADR-0039 keeps it in a shell because a dashboard switch for it would make the dashboard token alone worth a shell on the host, and ADR-0259 § 6 keeps that. A step with no such reason is a gap, and has an issue.

## Consequences

- A design, a plan, and a review have one principle to judge a change by, and a later ADR can link this one instead of arguing it again.
- The [operators guide](../../docs/operators/index.md#what-you-still-do-in-a-shell) keeps the one list of what the operator still does in a shell. Each step there names its reason and the decision behind it, or the open issue that records it as a gap. A change that adds, moves, or removes such a step changes the list.
- Writing the list files the gaps that nobody had recorded, so the count of open issues rises at once. Nothing is fixed by that.
- A feature that first ships for the CLI alone needs a sentence in its design saying why, or an issue.
- A step that has a reason today can lose it. Taking it out of the shell then is a decision of its own, which supersedes or refines the one that kept it there.

## Alternatives considered

- **Leave it to each decision.** Five ADRs have argued it already, and a change that needs no ADR is held to nothing.
- **No shell step at all.** It would put the consents that protect the operator, `settings` first, behind the dashboard token they guard against.
- **A `flai check` rule that finds a shell step with no reason.** Whether a step could be the dashboard's, and whether a reason holds, is a judgement. The list and the issues carry it.
- **Keep the gaps in the list alone.** A row in a guide has no count and no cost, and no way to become a story. ADR-0014's issues have all three.
