---
id: D-0811
title: "recordedActs and nextActs in flai/internal/serve stay two functions: the one records a failed start's actions for any later state of the story, the other answers for the state it is in now"
kind: decision
sources: [S-1072]
topics: [flai, go, code, agents, dashboard]
paths: [flai/internal/serve/agents_start.go, flai/internal/serve/restart.go, flaiover/src/lib/components/StoryAgent.svelte, flaiover/src/lib/components/HostAgentNotice.svelte]
date: 2026-12-29
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0811 recordedActs and nextActs in flai/internal/serve stay two functions: the one records a failed start's actions for any later state of the story, the other answers for the state it is in now

Both functions turn **Start its agent** into **Restart the agent** in the actions a failed start's error carries, so they look like one function written twice. S-1072's verifier raised it, and the story's agent left them apart. From its narrative (`wip/archive/agents/S-1072.md`, Decisions):

> Two of the verifier's findings are left. **Restart the agent** on a failed run shows whatever the story's state, so in backlog or review flai refuses it with its reason under the button, as it does when the story moves while the page is open. `recordedActs` stays apart from `nextActs`: the one records for any later state, the other answers for the state now.

`recordedActs` (`agents_start.go`) writes to the run, which is read long after the start failed, so it always records `agent.restart`, which is taken in ready and in progress alike. `nextActs` (`restart.go`) answers the operator's own start at once, so it keeps `agent.start` for a story in a state the pull takes from.

So a **Restart the agent** button that flai refuses on a failed run of a story in backlog or review is expected, not a defect.

Source: S-1072.
