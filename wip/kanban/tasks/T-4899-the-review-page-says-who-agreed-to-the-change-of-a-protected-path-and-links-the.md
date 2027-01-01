---
id: T-4899
type: task
nature: feature
title: The review page says who agreed to the change of a protected path and links the thread, and a waiver links the thread it was given on
status: done
parent: S-1137
owner: alex
created: 2027-01-01T02:11:04Z
updated: 2027-01-01T17:54:54Z
transitions:
  - to: ready
    at: 2027-01-01T17:42:48Z
    by: agent-S-1137
  - to: in-progress
    at: 2027-01-01T17:42:48Z
    by: agent-S-1137
  - to: done
    at: 2027-01-01T17:54:54Z
    by: agent-S-1137
stream: S-1137
tags: [dashboard]
touches: [flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/waivers.ts, flaiover/src/lib/components/CriterionWaiver.svelte, flaiover/src/lib/components/CriterionWaiver.svelte.test.ts, design/components/flaiover/src/lib/components/CriterionWaiver.examples.json, "flaiover/src/routes/items/[id]/+page.svelte", "flaiover/src/routes/items/[id]/item.svelte.test.ts", design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4893, T-4898]
usage:
  source: log
  seconds: 726
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 13
      output: 12200
      cache_read: 2234746
      cache_write: 80735
      cost: 1.2088
---
# T-4899 The review page says who agreed to the change of a protected path and links the thread, and a waiver links the thread it was given on

## Work

Show on the dashboard what the delegate did. It waits for T-4898, which puts the agreement in the preview the page reads, and for T-4893, whose thread a waiver carries.

**The review page.** The box that names the protected files has three states:

| The preview says | The box says |
|------------------|--------------|
| An agreement stands | Who agreed, when, and a link to the thread, with the files below. It is a note and no warning |
| None, and the delegate may be asked | That you accept it, or the orchestrator does once the delegate agreed |
| None, and the delegate or the class is off | What it says today |

A story that changes the workflow file keeps today's warning, beside the note when there is one. One that changes the delegate's settings gets the same warning, and the list below it holds each key the preview names, such as `roles.delegate.permissions.spend`. Your own **Accept** works the same in every state.

The words come from `review.ts`, as the page's other states do. The link goes where the page's other thread links go.

**A waiver** says who gave it already, so the delegate's reads "Waived by delegate". Add the link to its thread when it has one. The item page says a criterion passes once it is ticked or "waived by you": leave out "by you".

Keep the examples of `CriterionWaiver` in step with the field. Describe both in `design/system/flaiover-dashboard.md` and in `docs/users/flaiover.md`.

## Done when

- Tests show each state of the box, and the workflow file's warning with an agreement beside it.
- Tests show the warning for the delegate's settings with its keys: alone, with a protected path, and with an agreement beside it.
- Tests show a waiver with a thread and one without.
- Failure cases are covered: a preview from an older flai that has neither an agreement nor settings in it, and an agreement with a thread and no files. The page shows what it has and no empty line or broken link.
- The link opens the thread, checked in the browser on a phone's width and a desktop's.
- Both themes meet the contrast the page's other notes do.
- `flai test` passes on the paths, and the two documents pass the markdown lint.

## Notes
