---
id: T-5058
type: task
nature: improvement
title: "Ops › Main checkout draws a project with no git, a missing .git/config, and a repository with no commit, each with what puts it right"
status: backlog
parent: S-1170
owner: alex
created: 2027-01-02T12:13:24Z
updated: 2027-01-02T12:13:43Z
transitions: []
stream: S-1170
tags: [dashboard]
touches: [flaiover/src/lib/checkout.ts, flaiover/src/lib/components/MainCheckout.svelte, flaiover/src/lib/components/MainCheckout.svelte.test.ts, design/components/flaiover/src/lib/components/MainCheckout.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-5056]
---
# T-5058 Ops › Main checkout draws a project with no git, a missing .git/config, and a repository with no commit, each with what puts it right

## Work

It waits for T-5056, whose `git` and `empty` it reads. It runs beside the task on the container harness's refusal, which changes other files.

- Add both keys to `MainStatus` in `flaiover/src/lib/checkout.ts`, optional, since an older flai sends neither. The page then draws what it drew before.
- While `git` says there is no repository, or that the config is missing or a folder, draw one section in `MainCheckout.svelte` in place of the others: what is wrong, what it stops, and the action flai serves, through `Actions`. Without a repository nothing can be accepted or published and no story can start. Without the config the agents that run on a container harness in the main checkout cannot start. Once the run passes, the page reads the state again and shows its words at the top, as for the other buttons.
- For a state with no button, draw flai's reason above the sections, which stay when flai gives their data.
- After a repaired config the Remote section says that there is no remote and has its form, as it does now.
- For a repository with no commit, say under Branch that it has none yet, and that its files have to be committed before a story starts, in place of saying that it is on no branch.

Give the component's examples a set of props for each new state. Describe it in the `/ops/checkout` row of `design/system/flaiover-dashboard.md`, and in a paragraph of its own under "Main checkout" in `docs/users/flaiover.md`.

## Done when

- [ ] Component tests cover each of the states with its button or its reason. The other sections are not drawn beside a button.
- [ ] Component tests cover the button's run: one that passes, after which the state is read again and its words are shown, and one that is refused, whose words are shown.
- [ ] A test covers a repository with no commit, and one an answer with neither key.
- [ ] No text of the page gives a command to type, and the examples pass `flai check`.
- [ ] The two documents describe it, and `flai test` on the changed paths passes.

## Notes
