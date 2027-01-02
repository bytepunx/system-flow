---
title: System design index
updated: 2026-12-31
status: active
---

# System design

Living documents describing system-flow as it currently is. Read them in this order the first time.

| Document | What it covers |
|----------|----------------|
| [overview.md](overview.md) | The four parts of system-flow and how they relate |
| [documentation-standard.md](documentation-standard.md) | Front matter, naming, and editing rules for all markdown |
| [conventions.md](conventions.md) | The `design/conventions/` folder: agent norms, topics, file format, precedence, priming |
| [continuous-improvement.md](continuous-improvement.md) | The `design/issues/` folder: recording recurring friction with counts and cost |
| [repository-layout.md](repository-layout.md) | The directory standard a conforming monorepo follows |
| [work-hierarchy.md](work-hierarchy.md) | Epics, stories, tasks, natures, states, and the front matter schema |
| [workflow.md](workflow.md) | How work moves through the board, WIP limits, and what an agent must do at each step |
| [agent-narrative.md](agent-narrative.md) | The `wip/agents` recovery narrative |
| [metrics.md](metrics.md) | How kanban, cycle time, burn-up, and statistics are derived from front matter |
| [project-manifest.md](project-manifest.md) | The `system-flow.yaml` file that marks a conforming project |
| [template.md](template.md) | The template repository: structure, manifest, variables, rendering |
| [flai-cli.md](flai-cli.md) | The `flai` command line tool |
| [flaiover-dashboard.md](flaiover-dashboard.md) | The `flaiover` web dashboard |
| [strategic-agents.md](strategic-agents.md) | How flai runs the planner, the orchestrator, and the analyzer: the planner's start, run, record, refusals, prompt, guard, and activity log |
| [pushing-from-the-board.md](pushing-from-the-board.md) | The finding of S-0052: the ways an acceptance made from the board could be pushed, what was tried, the recommendation, and the operator's decision (ADR-0026) |
| [dashboard-host-channel.md](dashboard-host-channel.md) | The finding of S-0071: what the dashboard does with the mounted clone, how flai on the host and the dashboard could talk with flai dialling in, what was tried, what each way exposes, the recommendation, and the operator's decision |
| [agent-coordination.md](agent-coordination.md) | The finding of S-0124: what flai does today when stories run in parallel, how others decide whether work may run at once, the ranked designs, and the designer's decision |
| [operator-preferences.md](operator-preferences.md) | The operator's standing preferences: the numbered rules the delegate decides by in their place, each with when it applies, the threads it came from, and whether the operator stated it or the delegate inferred it |
| [agent-context.md](agent-context.md) | The finding of S-0125: what an agent loads at session start, what a story says about what it needs, how others choose context, the ranked designs, and the designer's decision |
| [agent-memory.md](agent-memory.md) | The finding of S-0426: how an agent recalls and searches the project's documents today, what it costs and where it fails, the headings every candidate is judged under, the open source candidates and the state of the art, a trial, and the recommendation |
| [code-domains.md](code-domains.md) | The domains of flai's Go code: what each is for and offers, which way imports go, what a change costs in tests, and where the largest packages can be divided |
| [server-performance.md](server-performance.md) | The finding of S-0152: how a request's time is measured beneath its transport, what the dashboard's methods and the MCP tools take on this repository, and the seven causes of the pauses, each with a story |
| [release-signing.md](release-signing.md) | The finding of S-0193: how flai and flaiover are released, upgraded, and connected today, the ways to sign a release and verify it at upgrade and at image run, what each side can verify about the other at connection time, the recommendation, and the operator's decision |
| [agent-adapters.md](agent-adapters.md) | The finding of S-0339: where flai is tied to Anthropic and Claude Code today, what LiteLLM and OpenRouter offer and the harnesses that drive them, the abstractions that free flai's intent from a vendor and the recommendation, and the operator's decision and the epic |
| [design-system-tool.md](design-system-tool.md) | The finding of S-0380: what the dashboard's theme, document editor, and site menu, the host methods, and the prime pack offer a design system tool today, where and in what format a project keeps its design system, how the dashboard previews it live, how the operator and agents work on it together, and the operator's decision |
| [component-library.md](component-library.md) | The design of E-0026: the catalogue of a project's Svelte components and their props, the project's own dev server and harness on the host, the Components page, controls for props, live tokens, a story's worktree, examples, and flaiover's own components |
| [agent-prose.md](agent-prose.md) | How to make the prose flai's agents write easier to read, in two findings. The first covers how much they write, what checks it, prose linters, a local model to rewrite it, and the alternatives. The second covers why a reader without context cannot follow it, what Anthropic's guidance and reading research say, a trial with cold readers, and whether flai's own prompts shape the style. One recommendation draws on both |
| [workflow-agents.md](workflow-agents.md) | The finding of S-0951: what the story's agent, the close-out job, the send-back jobs, the explorer and the verifier, and the workflow file's `runs` and `verify` do today, the designs for a testing agent and a close-out agent and how a workflow file names each, the recommendation, and the operator's decision |
| [kluster.md](kluster.md) | How flai runs a project's kluster: one cluster per project, a namespace per story in review, the manifest's `kluster:` block, the commands' variables, the jobs `flai serve` runs, the hold on a failed deploy, the `kluster` host action, and the dashboard's Ops pages (ADR-0254) |
| [devex.md](devex.md) | Developer experience and operations components shipped by the template |
| [brief.md](brief.md) | The original brief, kept verbatim for reference |
