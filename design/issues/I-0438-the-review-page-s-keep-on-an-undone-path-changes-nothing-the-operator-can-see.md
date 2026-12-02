---
id: I-0438
title: The review page's Keep on an undone path changes nothing the operator can see while another blocker holds Accept, and Rebase and resolve is offered for blockers no rebase clears
class: defect
status: closed
count: 1
cost: 15m
first_reported: 2026-12-02T19:26:07Z
last_reported: 2026-12-02T19:26:07Z
updated: 2026-12-02T20:09:15Z
---

# I-0438 The review page's Keep on an undone path changes nothing the operator can see while another blocker holds Accept, and Rebase and resolve is offered for blockers no rebase clears

## Description
The review page's Keep on an undone path changes nothing the operator can see while another blocker holds Accept, and Rebase and resolve is offered for blockers no rebase clears

## Instances

### 2026-12-02T19:26:07Z
Reported from the authstar project (bytepunx/authstar), flaiover 0.61.1 with flai 1.115.6, at the operator's request on 2026-12-02. The operator's words: both stories are stuck, rebase and resolve does not work, and the Keep vs. Restore option appears to be ignoring my input.

What the logs show, 19:16 to 19:24 UTC: the dashboard's server handled no POST to /api/items/S-0065/accept or /restore, and flai serve answered no accept.run and no stream.restore. The only writes were two POSTs to /resolve, for S-0065 at 19:16:28 and S-0066 at 19:16:49, both answered 422: flai serve runs no rebase and resolve while its job for the story's entry into review runs. So nothing the operator did on the undone path's card reached flai.

Why Keep looks ignored: in Review.svelte, Keep and Keep the removal only store the reason in the page (kept); it is sent as keep_removals with Accept alone. canAccept also needs no other blocker, and S-0065 had one, unchecked acceptance criteria (criterion 4 waits on a thread). So after a reason is typed and kept, Accept stays off, nothing says the keep is held until Accept or what still holds Accept, and a reload drops the reason.

Why Rebase and resolve looks broken: resolveAt offers it beside any blocker. S-0065's blockers were the undone path (I-0437) and the unchecked criterion; S-0066's was that its kluster checks had not ended at its head. No rebase clears any of them: both branches were already on main. The first press was refused because the entry job was running, which for S-0065 took 5m11s and for S-0066 longer, each mostly waiting for flai serve's kluster pass, which deploys and checks one story at a time. A press after the job ends starts a job that passes in under a second and leaves the story in review with the same blockers, as S-0054 did twice in the same project at 18:52 that day, where the blocker was the main checkout's uncommitted system-flow.yaml.

Recommended: once a removal is kept, the card says it is sent when the story is accepted and names what still holds Accept; the reason typed survives a reload, held by flai or in the page's storage. Rebase and resolve is offered only when a blocker is one a rebase or a close-out can clear (verify_behind_main, a conflict, a stale tier), not for an undone path, unchecked criteria, a dirty main checkout, or kluster checks still running. While the entry job runs, the page shows it running with its step, as it shows a resolve job, in place of the button. A story whose only blocker is kluster checks not yet ended says it is waiting and for what, so it does not read as stuck.

## Impact
One occurrence in the authstar project on 2026-12-02 (S-0065 and S-0066), about 15m of the operator pressing Keep, Restore, and Rebase and resolve before asking for help; a guess at once per cycle while stories queue behind one another in review

- time_lost_per_cycle: 15m

## Remediation

Story S-0866 remediates this issue, created from it at 2026-12-02T19:26:12Z.
Closed 2026-12-02T20:09:15Z: S-0866: flai's acceptance preview gives resolvable and resolves (preview.ResolveClears, the rule the orchestrator's resolve hold also reads); the review page offers Rebase and resolve under the blockers only when resolvable, naming what it clears, follows the entry job when a resolve is refused beside it, and says a kluster-only story waits for its namespace; a kept removal's card says it is sent with Accept, lists what still holds Accept, and survives a reload in the browser's storage for the same undone record.
