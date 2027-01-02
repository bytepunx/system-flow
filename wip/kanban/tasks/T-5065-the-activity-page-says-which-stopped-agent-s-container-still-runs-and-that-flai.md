---
id: T-5065
type: task
nature: improvement
title: The activity page says which stopped agent's container still runs, and that flai serve goes on trying to stop it
status: backlog
parent: S-1172
owner: alex
created: 2027-01-02T12:26:12Z
updated: 2027-01-02T12:26:12Z
transitions: []
stream: S-1172
tags: [cli, dashboard]
touches: [flai/cmd/serve_actions.go, flai/cmd/serve_actions_test.go, flaiover/src/lib/activity.ts, flaiover/src/lib/components/ContainersLeft.svelte, flaiover/src/lib/components/ContainersLeft.svelte.test.ts, design/components/flaiover/src/lib/components/ContainersLeft.examples.json, flaiover/src/routes/activity/+page.svelte, flaiover/src/routes/activity/activity.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-5064]
---
# T-5065 The activity page says which stopped agent's container still runs, and that flai serve goes on trying to stop it

## Work

It waits for T-5064, whose entries it serves and draws.

After a stop, the activity page reads "agent stopped by the operator" whether or not the container ended. Only the journal and the log say that it did not, and the operator reads both in a shell. An agent whose container still runs can go on changing the story's worktree and spending, so the operator has to see it on the page where they pressed **Stop**.

- **flai.** `agent.status` serves T-5064's entries for the project as `containers_left`, left out when there are none: the container's name, the story or the role, when the stop was asked for, when it was last tried, and what docker said. The state is put together in `flai/cmd/serve_actions.go`.
- **The notice.** A new component, `ContainersLeft.svelte`, draws one line for each entry at the top of the activity page. It names the story, as a link, or the role, and says that the agent was stopped but its container still runs, what docker said, and that flai tries again every minute. It has no button and names no command, since the operator has no step to take.
- **Keeping it true.** The page asks `/api/host-agent` again on a change and, while an agent runs, every 15 seconds. Have it ask as often while an entry stands, so that the line goes soon after the container does.
- It shows whether or not the `agent` host action is on, since the orchestrator's container can be the one left.
- An older flai sends no `containers_left`, and the page then draws nothing.

Describe the field and the notice in `design/system/flaiover-dashboard.md`, in the item **Stopping an agent**, and in `docs/users/flaiover.md`, in the paragraph on **Stop**. Give the component an examples file, as `design/components/README.md` says.

## Done when

- [ ] A test shows `agent.status` serving an entry for a story and one for the orchestrator, and no field when there are none.
- [ ] Component tests cover a story's line with its link, a role's line, docker's words, and no notice for an empty or a missing list.
- [ ] A page test shows the notice while `agent` is off, and that it goes at the next ask once flai has stopped the container, with no reload.
- [ ] A page test shows that a failed ask keeps the notice last shown.
- [ ] The design and the user guide describe it, and `flai test` on the changed paths passes, the tiers `svelte-check` and `no-host-commands` among them.

## Notes
