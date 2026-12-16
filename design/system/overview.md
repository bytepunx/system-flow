---
title: System overview
updated: 2026-12-16
status: active
topics: [all]
---

# System overview

system-flow is an agentic lean project management system. It treats a monorepo as the single source of truth for what the system is (`design/`), how it is explained to others (`docs/`), and what is being worked on right now (`wip/`). Agents and humans both read and write those folders, and tooling derives boards and metrics from them without a separate database.

## The four parts

```mermaid
flowchart LR
    STD[system-flow standard<br/>conventions in design/system] --> TPL[template repo<br/>bytepunx/system-flow-template]
    TPL --> CLI[flai CLI<br/>Go]
    CLI -->|flai new / flai import| REPO[(conforming monorepo)]
    CLI -->|flai dashboard| DASH[flaiover<br/>SvelteKit + Tailwind in Docker]
    DASH -->|reads and writes| REPO
    AGENT[coding agents] -->|read CLAUDE.md, write wip/| REPO
    HUMAN[operators] -->|kanban, charts, docs| DASH
```

1. **The standard.** A directory layout, a work item hierarchy with measurable front matter, and rules for how agents record their narrative. Defined in this folder and captured as decisions in `design/adrs`.
2. **The template.** A git repository that holds a rendered-on-demand skeleton of a conforming monorepo, including a baseline `CLAUDE.md`. Prototyped in `./template` in this repo and later published as its own repository. See [template.md](template.md).
3. **flai.** A Go CLI that creates conforming projects, imports existing ones, manages work items, validates the repo, and runs the dashboard. See [flai-cli.md](flai-cli.md).
4. **flaiover.** A SvelteKit dashboard, shipped as a Docker image, that renders documentation, searches `design/` and `wip/`, shows the kanban board, and charts flow metrics. See [flaiover-dashboard.md](flaiover-dashboard.md).

## Principles

- **Files are the database.** Every fact the tooling needs is in markdown front matter or in the directory structure. Tooling may cache but never owns state.
- **Measure the process, not the people.** Timestamps on state transitions exist so the *process* can be tuned. Metrics are aggregated by state and nature, not by owner.
- **Defer detail.** Epics get stories when they are next up. Stories get tasks when an agent starts them ([ADR-0021](../adrs/0021-story-ready-without-tasks.md)). Backlog items are one paragraph.
- **Recoverable by default.** If the environment dies, `wip/agents` plus the kanban item is enough for a fresh agent to resume without the human reconstructing context.
- **The repo builds itself.** system-flow is developed inside a system-flow monorepo. Every convention is exercised here before it is shipped in the template.
- **The operator works through flaiover.** What they can do there is streamlined over time, and each need for a shell on the host is friction to record and remove, unless a document gives the reason the step stays there ([ADR-0385](../adrs/0385-the-operator-works-through-flaiover-and-each-need-for-direct-shell-access-is.md)).

## Delivery sequence

| Order | Deliverable | Epic |
|-------|-------------|------|
| 0 | Agent conventions: `design/conventions`, norms every agent primes with, shipped by the template | E-0005 |
| 1 | Standard and template prototype | E-0001 |
| 2 | flai CLI | E-0002 |
| 3 | flaiover dashboard and Docker image | E-0003 |
| 4 | User-facing documentation | E-0004 |
| 5 | flaiover as the designer's workbench: authentication, threads, `flai mcp`, editing, review, presence, hub readiness | E-0006 |

Work on 2 and 3 starts once the template decisions in E-0001 are settled, which this document set represents. E-0005 was added on 2026-09-15 and takes priority over the remaining stories in every other epic; its design lands in `conventions.md` in this folder and an ADR.
