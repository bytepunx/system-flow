---
id: T-5063
type: task
nature: improvement
title: The user guide and the design say how a task sub-agent runs a new script and its test, and I-0529 is closed
status: backlog
parent: S-1171
owner: alex
created: 2027-01-02T12:17:43Z
updated: 2027-01-02T12:22:26Z
transitions: []
stream: S-1171
tags: [cli]
touches: [docs/users/flai.md, design/system/flai-cli.md, design/system/agent-context.md, design/issues/I-0529-flai-guard-refuses-a-sub-agent-s-sh-run-of-an-untracked-script-that-holds-git.md, design/issues/summary.md]
after: [T-5060, T-5062]
---
# T-5063 The user guide and the design say how a task sub-agent runs a new script and its test, and I-0529 is closed

## Work

It waits for T-5062, whose refusal it describes, and for T-5060, whose tier the issue's reason names.

- `docs/users/flai.md` § Sub-agents, beside the paragraph on what the guard reads in a script: a task sub-agent runs a new script directly when every command in it is one it may run, and runs the script's test through `flai test <paths>` otherwise. Say that this needs a test tier that runs a script's own test, that a project whose tiers run none needs one, and what it takes: a tier whose `paths` select the scripts and whose command runs the test of each file it is given. Add the three git commands where the guide lists git's reads.
- `design/system/flai-cli.md`, the `flai guard` row: the three commands and the refusal's words.
- `design/system/agent-context.md`, the paragraph on the guard: one sentence for this story, as the earlier changes of the guard have.
- Close the issue with `flai issue close I-0529 --reason`. The reason names the three reads, the `flai test` route, the tier, and the tests, and says that a script whose own work writes to git is still run by the story's agent.

Write each in a sentence of its own, since other guard stories change the same paragraphs.

## Done when

- [ ] The three documents say what the guard passes, what it refuses, and the `flai test` route, and the user guide says what a project without such a tier has to add.
- [ ] I-0529 is closed with a reason that says what fixed it and what the story's agent still runs, and `design/issues/summary.md` no longer lists it.
- [ ] `flai check --strict` and the markdown lint are clean.

## Notes

The story's agent closes the issue itself: the guard refuses a sub-agent `flai issue close`.
