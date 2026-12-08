---
id: D-0713
title: "A story's checks panel lists its run's steps, not which checks and time limit apply, since flai checks status answers the run and not the configuration; the settings page's checks section shows which apply"
kind: decision
sources: [S-0887, T-3753]
topics: [dashboard, flaiover, checks]
paths: [flaiover/src/lib/components/Review.svelte]
date: 2026-12-08
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0713 A story's checks panel lists its run's steps, not which checks and time limit apply, since flai checks status answers the run and not the configuration; the settings page's checks section shows which apply

S-0887's T-3753 made a story's checks panel act on its own project's run. Its sub-agent chose not to list in the panel which checks and time limit apply.

The reason: the panel reads `flai checks status`, which answers the story's run, not the configuration, and the run's steps are already listed. Which checks and time limit this project's runs take, and where each came from, is shown on the settings page's checks section, from `settings.get`'s `checks_applies`.

From S-0887's narrative (`wip/archive/agents/S-0887.md`, Decisions):

```text
The panel does not list which checks and time limit apply: flai checks status
answers the run, not the configuration, and the run's steps are already listed.
```
