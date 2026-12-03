---
id: S-0867
type: story
nature: improvement
title: Rebase and resolve is a first-class feature
status: backlog
owner: alex
created: 2026-12-03T20:46:56Z
updated: 2026-12-03T20:46:56Z
transitions: []
tags: [dashboard, cli]
touches: [flaiover/src, flaiover/cmd]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1h
    by: alex
    at: 2026-12-03T20:46:56Z
---
# S-0867 Rebase and resolve is a first-class feature

## Goal

If a story in review needs to be rebased, tested, then resolved due to changes landing on main, it needs to be a first-class, fully automated behavior. It should not rely on the user clicking a button.

When work needs to be rebased, it should take place automatically. Rebase should begin without an agent and then only escalate to an agent if there are conflicts or changes required.

## Acceptance criteria
- [ ] When a story needs to be rebased, it happens automatically - never prompt the user
- [ ] An agent should only be invoked where programmatic automation for things like simple rebase calls cannot be implemented
- [ ] If no code was changed, *do not* re-run all the automated test suites as part of the rebase work
- [ ] If a conflict occurs, have an agent resolve the conflict
- [ ] Display a status message on the story card to say what step of the rebase it's on. e.g. rebasing: resolving conflicts

## Tasks

## Notes
