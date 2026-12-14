---
id: S-0963
type: story
nature: feature
title: Configuration/Agents enabled does not agree with Configuration/Features
status: backlog
owner: alex
created: 2026-12-14T20:18:54Z
updated: 2026-12-14T20:18:54Z
transitions: []
tags: [dashboard, cli]
touches: [flaiover/src, flai/cmd]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: alex
    at: 2026-12-14T20:18:54Z
---
# S-0963 Configuration/Agents enabled does not agree with Configuration/Features

## Goal

I noticed that the Assistant agent shows as enabled in the Configuration/Agents panel, even if the Features pane does not have the assistant agent ticked. In this case, going to Flow/Assistant says it's not enabled.

All agent's `enabled` setting through the Configuration/Agents should be authoritative and the Features page should no longer have boxes for turning on agents in a separate spot. Use only Configuration/Agents to determine which agents are turned on or off.

## Acceptance criteria
- [ ] The Features page no longer controls which agents are enabled.
- [ ] All agents being enabled or not is controlled from the Configuration/Agents page

## Tasks

## Notes
