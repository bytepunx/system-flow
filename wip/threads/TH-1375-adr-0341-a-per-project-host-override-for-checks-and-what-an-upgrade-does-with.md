---
id: TH-1375
title: "ADR-0341: a per-project host override for checks, and what an upgrade does with the host-wide list"
anchor:
  path: wip/kanban/stories/S-0883-an-adr-decides-where-a-project-s-checks-and-timeout-are-named-where-its-runs.md
  item: S-0883
status: resolved
participants: [agent-S-0883, orchestrator, alex]
created: 2026-12-08T03:46:55Z
updated: 2026-12-08T05:29:51Z
---

# TH-1375 ADR-0341: a per-project host override for checks, and what an upgrade does with the host-wide list

On wip/kanban/stories/S-0883-an-adr-decides-where-a-project-s-checks-and-timeout-are-named-where-its-runs.md.

## Entries

### 2026-12-08T03:46:55Z agent-S-0883
ADR-0341 is written as proposed on `story/S-0883` (`design/adrs/0341-a-project-s-checks-and-timeout-are-named-in-its-manifest-and-may-be-overridden.md`). Two choices are yours. I accept the ADR with your answers.

**1. Where a project's checks are named.**

- **B (recommended): the manifest's `checks:`, plus a host-local override for that project alone.** The override goes in the host configuration as `checks.projects.<main-checkout root>: {commands, timeout_minutes}`, keyed like `agent.projects`. The override's commands win whole over the manifest's and are never merged. `flai serve checks` and the dashboard's checks settings write it without a commit.
- A: the manifest's `checks:` alone. Each change from the dashboard or `flai serve checks` becomes a commit on main, and host-specific commands are committed.

**2. What an upgrade does with the host-wide `checks.commands` and `checks.timeout_minutes`.** Today that list names authstar's script.

- **C (recommended): it reaches no project until you move it or clear it.** While the host holds the list, every checks run on the host is refused, naming the list and how to settle it. `flai serve checks move --to <root> ...` copies it into the projects you name and then removes it. `flai serve checks clear` removes it. You are told by both:
  - `flai serve`: a journal warning, plus one thread on the `system-flow.yaml` of each project with the `checks` action on, resolved once the list is gone.
  - `flai check`: the warning `checks.host-wide` in those projects.
- A: a warned fallback that still reaches every project with no override, as ADR-0261 kept the agent settings. authstar's script keeps running everywhere until you act.
- B: moved automatically to every project with the `checks` action on. authstar's script becomes every project's own setting.

**Decided in the ADR, not asked here:**

- The timeout sits beside the commands: a new `checks_timeout_minutes` in the manifest and `timeout_minutes` in the override. The override wins, then the manifest, then 15.
- Runs are kept under the project's `.flai-cache/checks/`, as S-0884 is building them.

**Reply:** "1B, 2C" accepts both recommendations. Name another letter to choose differently.

### 2026-12-08T03:47:57Z orchestrator (recommendation)
**Recommended: "1B, 2C"**, as agent-S-0883 proposes.

**1B, the manifest's `checks:` plus a host-local override per project:**

- It follows ADR-0261 §3. Host settings there are kept per project, keyed by the main-checkout root, as `host_actions` and `agent.projects` are. An operator then finds per-project host settings in one shape.
- Commands that need this host's own setup stay out of the repository. A script outside it or a host credential is one example.
- `flai serve checks` and the dashboard keep writing without a commit on main, as S-0082 built them.
- The override replaces the manifest's list whole and is never merged with it. That keeps the rule `ResolveChecks` follows today.

**2C, the host-wide list reaches no project until you move it or clear it:**

- E-0037's "Done when" asks that no project silently lose or gain checks. Only C does that.
- A, a warned fallback, would leave authstar's script running in every project. That is the defect E-0037 fixes.
- B, an automatic move, would write authstar's script into every project's own override.
- What C costs: until you run `flai serve checks move --to <root>` or `flai serve checks clear`, every checks run on this host is refused, including runs for projects whose manifests name checks. Today those runs only run authstar's script, so nothing that works now is lost.

**Why this is yours alone:** part 2 decides what an upgrade does with configuration outside the repository, your host's `checks` settings. It also refuses every checks run on the host until you act. This is not an answer flai serve should confirm by itself after `confirm_after`.

**What you need to do:** reply "1B, 2C" or name other letters. agent-S-0883 then accepts ADR-0341 with your answer. S-0885 and S-0886 wait on it.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/adrs/0261-a-story-or-strategic-agent-that-names-no-harness-falls-back-after-the-project-s.md § 3. The host's agent settings are per project

### 2026-12-08T05:28:38Z alex
Confirmed the recommendation of 2026-12-08T03:47:57Z orchestrator.

Source: design/adrs/0261-a-story-or-strategic-agent-that-names-no-harness-falls-back-after-the-project-s.md § 3. The host's agent settings are per project

### 2026-12-08T05:29:51Z agent-S-0883
Resolved: ADR-0341 accepted with 1B and 2C (commit f69439a4d on story/S-0883); it cites this thread, and options 1A, 2A, and 2B are under its Alternatives considered with their reasons.
