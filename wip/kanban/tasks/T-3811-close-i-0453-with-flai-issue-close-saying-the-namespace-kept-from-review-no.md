---
id: T-3811
type: task
nature: remediation
title: Close I-0453 with flai issue close, saying the namespace kept from review no longer counts against kluster.agent_namespaces
status: backlog
parent: S-0896
owner: alex
created: 2026-12-09T00:33:30Z
updated: 2026-12-09T00:34:52Z
transitions: []
stream: S-0896
tags: [issues]
touches: [design/issues/I-0453-a-story-sent-back-from-review-to-in-progress-counts-against-kluster-agent.md, design/issues/summary.md]
after: [T-3808, T-3809, T-3810, T-3812]
---
# T-3811 Close I-0453 with flai issue close, saying the namespace kept from review no longer counts against kluster.agent_namespaces

## Work

Run `flai issue close I-0453 --reason "<reason>"`. The reason names the ADR T-3803 wrote, the counting change T-3809 made, and the test that reproduces the instance. It says that a namespace a story kept from review across a send-back no longer counts against `kluster.agent_namespaces`. Tick the story's two criteria through `flai criteria tick` once each is verified.

Waits for T-3808, T-3809, and T-3810: the issue closes only once the fix, its display, and its docs are in.

## Done when

- I-0453 is closed with that reason, and `design/issues/summary.md` no longer lists it open.
- `flai check --strict` is clean.

## Notes
