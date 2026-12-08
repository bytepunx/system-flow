---
id: D-0712
title: "The dashboard's checks settings are a group of their own, PROJECT_CHECKS in flaiover/src/lib/settings.ts, not PER_PROJECT: checks have no host-wide fallback to save with everywhere, and they stay gated on the settings action for every project"
kind: decision
sources: [S-0887, T-3752]
topics: [dashboard, flaiover, checks, configuration]
paths: [flaiover/src/lib/settings.ts, flaiover/src/lib/components/SettingsPanel.svelte]
date: 2026-12-08
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0712 The dashboard's checks settings are a group of their own, PROJECT_CHECKS in flaiover/src/lib/settings.ts, not PER_PROJECT: checks have no host-wide fallback to save with everywhere, and they stay gated on the settings action for every project

T-3752's Work said to move the `check` and `checks_timeout` settings to `PER_PROJECT`. S-0887's agent found that `PER_PROJECT` means a project's entry over a host-wide fallback, saved for every project with `everywhere`, as the agent and harness settings are ([ADR-0261](../adrs/0261-a-story-or-strategic-agent-that-names-no-harness-falls-back-after-the-project-s.md)). Checks have no such fallback: a host-wide list reaches no project ([ADR-0341](../adrs/0341-a-project-s-checks-and-timeout-are-named-in-its-manifest-and-may-be-overridden.md) §4).

So the sub-agent took them out of `HOSTWIDE` into a new group, `PROJECT_CHECKS`, with no `everywhere` save. The group is still read-only until `settings` is on for every project, because flai's host API gates checks as host-wide: they are this project's alone, but programs run on the host.

From S-0887's narrative (`wip/archive/agents/S-0887.md`, Decisions):

```text
T-3752 (sub-agent): check and checks_timeout left HOSTWIDE for a new group
PROJECT_CHECKS in flaiover/src/lib/settings.ts, gated on settings for every
project with no everywhere save
```

`design/system/flaiover-dashboard.md` names the group and its gate; this entry keeps why it is not `PER_PROJECT`.
