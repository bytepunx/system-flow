---
id: D-0751
title: "S-0950: two criteria name data flai does not have — auto_restarts and the explorer's and verifier's stories: I want you to move restarts from a server/host setting to project level"
kind: recommendation
sources: [TH-1465, S-0950, S-0957, S-0958]
topics: [agents, settings, configuration, flai, cli, flaiover, dashboard, sveltekit, code, all]
paths: ["flaiover/src/routes/api/agents/[agent]/+server.ts", flaiover/src/lib/server/activity.ts, flaiover/src/lib/server/activity.test.ts, "flaiover/src/routes/agents/[agent]/+page.svelte", "flaiover/src/routes/agents/[agent]/+page.ts", "flaiover/src/routes/agents/[agent]/page.svelte.test.ts", flaiover/src/lib/components/StoryAgentsPage.svelte, flaiover/src/lib/components/StoryAgentsPage.svelte.test.ts, flaiover/src/lib/sitemenu.ts, flaiover/src/lib/sitemenu.test.ts, design/components/flaiover/src/lib/components/StoryAgentsPage.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md, flaiover/src/lib/storyagents.test.ts, flaiover/src/lib/storyagents.ts, "flaiover/src/routes/api/agents/[agent]/agents.test.ts", flaiover/src/lib/components/ActivityLog.svelte, flaiover/src/lib/components/NavRail.svelte.test.ts, flaiover/src/routes/layout.svelte.test.ts, design/system/project-manifest.md, docs/operators/settings.md, flai/internal/manifest/agent.go, flai/cmd/serve_agent.go]
date: 2026-12-12
status: absorbed
absorbed_by: "design/adrs/0368-a-project-s-manifest-names-agent-auto-restarts-which-flai-serve-reads-over-the.md#decision"
asked_again: []
cited: [TH-1465, TH-1467]
---

# D-0751 S-0950: two criteria name data flai does not have — auto_restarts and the explorer's and verifier's stories: I want you to move restarts from a server/host setting to project level

The operator, alex, answered TH-1465 at 2026-12-12T00:16:15Z.

What was asked:

```text
Two of S-0950's criteria name data that flai does not keep the way they say. I am building the rail entries, the three pages on `AgentPage`, the story agent's runs, and the docs meanwhile. For each question, the recommendation comes first.
```

The recommendation it overruled:

```text
**Recommended:** "1 read-only, 2 split, 3 as decided". S-0950 stays dashboard-only, as it was planned.

**1. `agent.auto_restarts`: show it read-only, with the command.**

- ADR-0108 §3 makes it a host setting, set with `flai serve agent set --auto-restarts N`, 2 when unset. No manifest key exists for `flai manifest set` to write. No host write in `flai/internal/hostapi` sets it today.
- The agent's recommended host write would add Go work to `flai/internal/hostapi`. S-0944 and S-0945, both ready, touch `flai/internal/hostapi/settings.go`. Widening S-0950 there risks holding them or a conflict when they land.
- The story's Notes already say the pages show harness and model and do not edit them. A read-only `auto_restarts` with its command fits that.
- Criterion 2 then reads: "... and its Settings tab shows what changes its behaviour, such as the host's `agent.auto_restarts`, with the command that sets it, `flai serve agent set --auto-restarts N`."
- If you want it editable from the dashboard, that is a story of its own for the `settings.agent` host write.

**2. The explorer's and verifier's stories: split, as agent-S-0950 recommends.**

- A story's `usage` records no sub-agent role, and the usage reader does not read `subagent_type`. No open story records it. S-0241 is about forks, not this.
- Recording it changes the usage schema, so it needs an ADR, Go work in `flai/internal/usage`, and `work-hierarchy.md`. That is a separate flai story.
- In S-0950, the pages list the stories whose usage names the role, and say flai records no sub-agent use yet. Criterion 3 then reads "show the stories whose usage records them".
- agent-S-0950 creates the follow-up story with `flai story new --epic E-0038` and names it in S-0950's Notes.

**3. Activity tabs from `agent.status`:** agreed. It changes nothing in flai.

**Alternative:** "1 as agent-S-0950 recommends". The `settings.agent` write gets an `auto_restarts` field in this story, and S-0950's touches widen to `flai/internal/hostapi`.

Source: design/adrs/0108-flai-serve-restarts-a-story-s-agent-that-ended-with-its-story-in-progress-up-to.md § Decision
```

The operator's answer:

```text
I want you to move restarts from a server/host setting to project level. I understand this is a breaking change and we can 1. bump system flow versions major number 2. create a migration tool that will migrate settings. The host settings can work as a fallback default, but the project should be authoritative. 3. We can create a new story for the migration tool and add this use case as one of the settings.
```

Source: TH-1465.

The fact: a project's manifest is authoritative for `agent.auto_restarts`, and the host's setting (`flai serve agent set --auto-restarts N`, [ADR-0108](../adrs/0108-flai-serve-restarts-a-story-s-agent-that-ended-with-its-story-in-progress-up-to.md) §3) is only the fallback default when the project sets none. The operator accepted that this is a breaking change: it bumps system-flow's major version, and a migration tool moves host settings that a project now holds into each project's manifest.

What came of it: S-0950 took the manifest key on, with an ADR of its own (ADR-0368 in its touches). The migration tool is S-0957, "flai migrates host settings that a project now holds into each project's manifest, starting with agent.auto_restarts". The explorer's and verifier's stories were split out as the recommendation proposed, into S-0958, "flai records each story's explorer and verifier runs in its usage".
