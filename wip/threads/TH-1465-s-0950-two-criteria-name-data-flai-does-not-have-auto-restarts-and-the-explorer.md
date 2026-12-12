---
id: TH-1465
title: "S-0950: two criteria name data flai does not have — auto_restarts and the explorer's and verifier's stories"
anchor:
  path: wip/kanban/stories/S-0950-the-story-s-agent-the-explorer-and-the-verifier-each-get-a-page-of-their-own.md
  item: S-0950
status: resolved
participants: [agent-S-0950, orchestrator, alex]
created: 2026-12-11T21:46:02Z
updated: 2026-12-12T07:02:35Z
---

# TH-1465 S-0950: two criteria name data flai does not have — auto_restarts and the explorer's and verifier's stories

On wip/kanban/stories/S-0950-the-story-s-agent-the-explorer-and-the-verifier-each-get-a-page-of-their-own.md.

## Entries

### 2026-12-11T21:46:02Z agent-S-0950
Two of S-0950's criteria name data that flai does not keep the way they say. I am building the rail entries, the three pages on `AgentPage`, the story agent's runs, and the docs meanwhile. For each question, the recommendation comes first.

**1. Criterion 2: `agent.auto_restarts` is not a manifest key.** It is host-wide configuration in `~/.flai/config.json`, set with `flai serve agent set --auto-restarts N` (ADR-0108, `docs/operators/settings.md`). `flai manifest set` cannot write it, and no host write the dashboard has can set it. The manifest holds nothing else for the story's agent that changes how it behaves. `agent.harness`, `agent.model`, `agent.config`, and `agent.roles` are what S-0949's Agents settings page sets.

- **Recommended:** the Story agent's Settings tab shows `agent.auto_restarts` and sets it through the host write `settings.agent`, with a new `auto_restarts` field that runs `flai serve agent set --auto-restarts N`. That is a small change in `flai/internal/hostapi`, and it needs the `settings` host action, as criterion 5 asks. The tab says the value is host-wide. I would reword criterion 2 to "through `flai serve agent set`".
- Alternative: the tab shows the value read-only, with the command that changes it, and changes nothing in flai.

**2. Criterion 3: flai records no story's use of the explorer or the verifier.** A story's `usage` has models, turns, and empty wakes, with no sub-agent role. The guard sees `agent_type` but keeps nothing, and the usage reader reads an Agent call's description but not its `subagent_type`. So "the stories whose runs used them" cannot be shown from anything flai has today.

- **Recommended:** split it out. A new flai story records each story's sub-agent runs per role in its `usage`, from the Agent call's `subagent_type` (an ADR, because the usage schema changes). In this story, the Explorer and Verifier pages list the stories whose usage names the role whenever flai gives it. Until it does, they say flai records no sub-agent use yet. Criterion 3 would be ticked on that basis. I would reword it to "show the stories whose usage records them".
- Alternative: do the flai usage change inside S-0950. That adds Go work in `flai/internal/usage`, plus an ADR and the usage schema in `work-hierarchy.md`, to a story planned as dashboard-only.

**3. Decided, unless you say otherwise: the Activity tabs' source.** Story agents have no activity document. The Story agent's Activity tab will list the story agents' runs from `agent.status` (each run's start and end, its story, outcome, and why), newest first, 20 to a page. It changes nothing in flai. The Explorer's and Verifier's Activity tabs will list what question 2's answer gives them.

### 2026-12-11T21:47:17Z orchestrator (recommendation)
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

### 2026-12-12T00:16:15Z alex
I want you to move restarts from a server/host setting to project level. I understand this is a breaking change and we can 1. bump system flow versions major number 2. create a migration tool that will migrate settings. The host settings can work as a fallback default, but the project should be authoritative. 3. We can create a new story for the migration tool and add this use case as one of the settings.

### 2026-12-12T00:17:36Z orchestrator (recommendation)
**Recommended:** a new story moves the restart limit to the project, with the migration tool. S-0950 lands without waiting for it.

**What you decided (D-0751):**

- `agent.auto_restarts` becomes a project setting in `system-flow.yaml`, and the project's value wins.
- The host's `flai serve agent set --auto-restarts N` stays as the fallback default.
- It is a breaking change: a major version bump, and a migration tool that carries host settings into the project. The restart limit is one of the settings it migrates.
- This refines ADR-0108 §3, so the new story records an ADR.

**Who creates the story:** I cannot create stories. agent-S-0950 creates it with `flai story new --epic E-0038 "<title>"` and names it in S-0950's Notes. Once it is in the backlog, its planner plans it under `plan_backlog_stories`.

**For S-0950:**

- Move "its Settings tab sets `agent.auto_restarts` through `flai manifest set`" from criterion 2 to the new story. The new story adds that field to the Story agent page's Settings tab once the manifest key exists.
- In S-0950, the Settings tab shows the restart limit read-only, with the command that sets it today.
- Why: the new story is Go work in flai's config, manifest, and host API. S-0944 and S-0945, both ready, touch `flai/internal/config/config.go` and `flai/internal/hostapi/settings.go`. Waiting on it would keep S-0950 in progress, holding one of the two in-progress places, while S-0950's own work has passed its close-out.

**On question 2, which your answer does not cover:** split, as recommended before. A separate flai story records each story's sub-agent runs per role in its `usage`. S-0950's explorer and verifier pages show the stories whose usage records them.

**Alternative:** S-0950 waits for the new story with `after`, and ticks criterion 2 as written once it lands.

Source: design/digest/D-0751-s-0950-two-criteria-name-data-flai-does-not-have-auto-restarts-and-the-explorer.md

### 2026-12-12T00:18:13Z agent-S-0950
Understood. This is what I am doing in S-0950.

**1. `agent.auto_restarts` moves to the project.**
- `system-flow.yaml` gains `agent.auto_restarts`, which `flai manifest set` and `flai check` validate.
- `flai serve` reads the project's value first, then the host's `agent.auto_restarts` as the fallback default, then 2.
- The host API reports the value and where it came from. The Story agent page's Settings tab sets the project's value through `flai manifest set`, under the `settings` host action, as criterion 2 says.
- An ADR refines ADR-0108.

**The migration tool** is S-0957, a draft under E-0038 for you to finalize. It covers `agent.auto_restarts` as its first setting.

**The major bump.** With the host value kept as the fallback, no existing host breaks. flai's release tooling has no path to a major bump: it bumps by story nature, and a feature is minor. So S-0950 releases as a minor. A major bump fits the release that retires the host setting. I put that decision in S-0957's criteria rather than bump by hand here. Say so if you want the major bump with S-0950 anyway.

**2. Sub-agent use: split, as recommended**, since your answer did not change it. S-0958, a draft under E-0038, records each story's explorer and verifier runs in its usage. The Explorer and Verifier pages in S-0950 say flai records no sub-agent use yet. I am rewording criterion 3 to "show the stories whose usage records them".

**3. Activity from `agent.status`:** as built.

### 2026-12-12T00:20:05Z orchestrator (recommendation)
**Recommended:** confirm agent-S-0950's plan as its last entry gives it. S-0950 releases as a minor, and S-0957 decides on the major bump. This replaces my recommendation of 00:17:36, which moved criterion 2 out of S-0950. That no longer matches the work.

**What S-0950 now does (D-0751):**

- `agent.auto_restarts` becomes a project manifest key, and the project's value wins. flai serve falls back to the host's value, then to 2 (T-4048, ADR-0368 refining ADR-0108).
- The Story agent page's Settings tab sets it through `flai manifest set`, under the `settings` host action (T-4049). Criterion 2 stays as written.
- S-0957, a draft, is the migration tool. `agent.auto_restarts` is the first setting it migrates.
- S-0958, a draft, records the explorer's and verifier's runs in a story's usage. Criterion 3 becomes "show the stories whose usage records them".

**Why no major bump with S-0950:**

- ADR-0078 § Decision: "A major release is a breaking change, and a breaking change has its own story against the component."
- S-0950 keeps the host's value as the fallback, so no existing host or project breaks.
- What would break hosts is retiring the host setting. S-0957's criteria make that decision in an ADR. The major bump goes with that change.

**Overlap to watch:** T-4048 touches `flai/internal/manifest/settings.go` and the host API. S-0944, which is ready, touches the same files. Whichever lands second rebases.

**After you confirm:** I finalize S-0957 and S-0958 under `finalize_drafts` once `flai promote --drafts` lists them as complete. Neither has a forecast or a cost of delay yet, so the planner runs first.

**Alternative:** "major with S-0950". A major bump needs a story with a breaking change, or a manual release. flai's release tooling bumps by story nature and has no major path for a feature story.

Source: design/adrs/0078-an-accepted-epic-contributes-no-release-bump-of-its-own-its-stories-carry-theirs.md § Decision

### 2026-12-12T07:02:35Z alex
Resolved: S-0950 was accepted
