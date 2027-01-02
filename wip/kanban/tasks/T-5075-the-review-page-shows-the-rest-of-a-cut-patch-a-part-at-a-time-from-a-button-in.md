---
id: T-5075
type: task
nature: improvement
title: The review page shows the rest of a cut patch, a part at a time, from a button in the file's panel
status: backlog
parent: S-1175
owner: alex
created: 2027-01-02T12:41:27Z
updated: 2027-01-02T12:41:27Z
transitions: []
stream: S-1175
tags: [dashboard]
touches: ["flaiover/src/routes/api/items/[id]/diff/patch/+server.ts", "flaiover/src/routes/api/items/[id]/diff/patch/patch.test.ts", flaiover/src/lib/server/agent.ts, flaiover/src/lib/components/DiffView.svelte, flaiover/src/lib/components/DiffView.svelte.test.ts, design/components/flaiover/src/lib/components/DiffView.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-5074]
---
# T-5075 The review page shows the rest of a cut patch, a part at a time, from a button in the file's panel

## Work

It waits for T-5074, whose `stream.patch` it calls and whose `head` and `next` it reads.

`DiffView.svelte`, which only the review page draws, says "some patches were cut for size; see the rest with `git diff`" above the files. A file's panel then ends in "Cut for size.", or says "Left out for size." and nothing more.

- **The route.** `GET /api/items/:id/diff/patch?path=&offset=` passes `stream.patch` through, in a new `+server.ts`. Through `newerFlai` in `$lib/server/upgrade.ts`, a flai without the method is answered as the 501 that says what it cannot do. Add `stream.patch` to `METHODS` in `flaiover/src/lib/server/agent.ts`, on a line of its own, with the flai release that brings it.
- **The button.** The panel of a cut file ends in a line that says so, with the button **Show more**. The panel of a file left out whole says that its changes were left out for size, with **Show the changes**. A press asks for the part from `next` and adds its text to the patch already there, before the lines are grouped, so that a run of added lines or a line cut between two parts reads as one. The button stays while there is a `next`, and then goes. It is off while a part is being read.
- **The summary.** In place of the `git diff` sentence, it says that large changes are shown in part, and that the rest is in each file's panel.
- **The branch moved.** When a part's `head` is not that of the patch shown, the texts do not fit together. Ask for the file again from offset 0 and show that in place of it. When the page reads the diff again with another `head`, drop the parts read before.
- **A failure.** It is shown in the panel, the patch already there stays, and the button asks again. A 501 draws `UpgradeNotice.svelte` there, as other pages do.
- The story is the diff's own `story`, so the review page passes nothing more.

Add to the component's examples a file cut for size and one left out, with the answers the harness gives for their next part, as [`design/components/README.md`](../../../design/components/README.md) says.

In `design/system/flaiover-dashboard.md`, give the route a row after the one of `GET /api/items/:id/diff`, add `head` and `next` to that row, and describe the button in the row of `/review/:id`. In `docs/users/flaiover.md`, the paragraph **Changes** says what the button does in place of "the rest is a `git diff` away".

## Done when

- [ ] A component test reproduces I-0535 on the page: a cut file and one left out each show all their lines after the presses they need, with no button left, and no text of the component names `git diff`.
- [ ] Component tests cover a run and a line that two parts share, a second press while a part is being read, a part from another `head`, a diff read again with another `head`, a failed part followed by one that passes, and a flai without the method.
- [ ] A route test covers the parameters passed through, a missing path and an offset that is no number, flai's refusal, and the 501.
- [ ] The design and the user guide describe the button and the route, and `flai test` on the changed paths passes, the tiers `svelte-check`, `design-routes`, `flaiover-flai`, and `no-host-commands` among them.

## Notes
