---
id: T-5001
type: task
nature: remediation
title: The Template upgrade page shows the blocks of an accepted file as approved, and the dashboard's guide says so
status: backlog
parent: S-1154
owner: alex
created: 2027-01-02T11:03:55Z
updated: 2027-01-02T11:03:55Z
transitions: []
stream: S-1154
tags: [flaiover, docs]
touches: [flaiover/src/lib/upgrade.ts, flaiover/src/routes/template-upgrade/template-upgrade.svelte.test.ts, docs/users/flaiover.md]
after: [T-4999]
---
# T-5001 The Template upgrade page shows the blocks of an accepted file as approved, and the dashboard's guide says so

## Work

The page already reads the file in view again after **Accept** and **Accept all**, and already draws an `approved` block gold, folded, with who approved it. So it needs no new code to show what T-4999 records. What is missing is the type of the answer, a test, and the guide.

- Add `blocks`, optional, to `UpgradeApproved` in `flaiover/src/lib/upgrade.ts`: the decisions the approval recorded, each a `BlockRecord`. It is optional because an older flai does not send it.
- Have the stand-in for flai in `template-upgrade.svelte.test.ts` settle a file's open blocks on `approve` and answer them, as flai now does, and test what the page shows after each button.
- In `docs/users/flaiover.md`, the step "Accept the files" says that accepting a file with an open block keeps the file as it is. Add that the open blocks are then settled as approved, by you, and that you can open one again and choose otherwise.

It waits for T-4999, whose answer and decisions it shows. It shares no file with T-5000, so the two can run together.

## Done when

- A test shows that **Accept** on a file with an open block leaves the block settled, gold, and reading Approved with the operator's name. Another shows the same for **Accept all** with the file in view.
- Failure cases are covered: when flai refuses the approval, the block stays open and the page shows flai's words; an answer without `blocks`, from an older flai, is shown as before.
- The guide's step says what accepting does to open blocks.
- `flai test` passes on the changed paths, with svelte-check and the markdown lint.

## Notes
