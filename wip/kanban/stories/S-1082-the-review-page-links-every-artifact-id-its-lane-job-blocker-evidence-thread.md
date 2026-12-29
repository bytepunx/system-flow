---
id: S-1082
type: story
nature: improvement
title: The review page links every artifact ID its lane, job, blocker, evidence, thread, and refusal text names
status: backlog
parent: E-0044
owner: agent
created: 2026-12-29T22:00:03Z
updated: 2026-12-29T23:43:13Z
transitions: []
tags: [dashboard]
topics: [dashboard]
touches: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/components/CriterionWaiver.svelte, flaiover/src/lib/components/CriterionWaiver.svelte.test.ts, flaiover/src/lib/components/AcceptFindings.svelte, flaiover/src/lib/components/AcceptFindings.svelte.test.ts, flaiover/src/lib/components/ForgeStatus.svelte, flaiover/src/lib/components/ForgeStatus.svelte.test.ts, flaiover/src/lib/components/VerifySuites.svelte, flaiover/src/lib/components/VerifySuites.svelte.test.ts]
after: [S-1048, S-1049]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
draft: true
forecast:
  duration: 55m
  delivery: 2026-12-30T13:22:00Z
  basis: "Its own forecast of 55m; 23rd in the pull order with an in-progress limit of 4, behind S-1014, S-1067, S-1080, S-0241, S-1068, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1048, S-1049, S-1050, S-1051, S-1052, S-1053, S-1054, S-1055 and S-1081."
  by: flai
  at: 2026-12-29T23:43:13Z
---
# S-1082 The review page links every artifact ID its lane, job, blocker, evidence, thread, and refusal text names

## Goal

The review page is where the operator reads why a story cannot be accepted, and most of that text is flai's: a blocker, a lane hold, a job that waits on another story, a send-back. It names stories, tasks, threads, and ADRs, and draws nearly all of them as plain text. Each of these texts links every ID it names.

This adds to E-0044's inventory the places of `Review.svelte` and the components it draws that no table lists. S-1053 links the page's issue lists.

## Acceptance criteria

- [ ] flai's text on what the story waits for is drawn through `LogText` and links its IDs: the lane section's approval, place, step, room, passed-over reasons, holds, and exit reason; the Rebase and resolve box's answer, error, end reason, what it clears, its `Waits on` line, and its round and round reasons; and the merge queue's refusal with its reasons.
- [ ] The acceptance blockers, the approval waits, the pull request's blockers, the running verify's and the kluster's waiting lines, and a send-back's reason and blockers link their IDs the same way.
- [ ] A criterion's words, its evidence's test line, and a waiver's reason and refusal link their IDs. The task that evidence names is an `IdLink`.
- [ ] A thread drawn under a blocker links the item it is on, and the IDs its title and last entry name.
- [ ] A refused acceptance links the IDs flai's words name and keeps its file buttons. So do `AcceptFindings`' messages and branch story, `ForgeStatus`' push reason and check summaries, and the verify notes' messages in `Review.svelte` and `VerifySuites.svelte`.
- [ ] The reviewed story's own ID stays text in the page's own sentences, such as `S-nnnn is accepted`, and in the headings table F lists.
- [ ] Each changed component's test finds a link for an ID in each of these texts, and a text with no ID reads as it did.

## Tasks

- T-4637 The review page's lane, job, blocker, and queue text link the IDs they name
- T-4638 A criterion, its evidence and waiver, and a thread under a blocker link the IDs they name
- T-4639 A refused acceptance, its findings, the forge's lines, and the verify notes link the IDs they name

## Notes

Found on 2026-12-29, when planner-E-0044 planned the epic again: E-0043 and the review page's own stories (S-1064, S-1066, S-1075) landed after the inventory of 2026-12-22. The two places S-1048's sweep was to settle on this page, `Waits on` and the blockers, are here.

Texts that hold a list of paths or a file button keep both: the ID split runs on what the file split leaves.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `Review.svelte` and its test | Criteria 1 to 7. Layout: the explorer listed each plain text on the page. |
| `CriterionWaiver.svelte` and its test | Criterion 3. Layout: it draws a waiver's reason and flai's refusal of one. The item page draws it too. |
| `AcceptFindings.svelte`, `ForgeStatus.svelte`, `VerifySuites.svelte`, and their tests | Criterion 5. Layout: the review page draws flai's messages through them. |

Not taken: `lib/review.ts`, whose words stay strings that `LogText` splits; the components' examples files, since no prop changes; `docs/users/flaiover.md` and `design/system/flaiover-dashboard.md` from co-change, since S-1048 and S-1049 describe the rule and the renderers. No folder touch.

Tasks and layers: a chain of three, since all change flaiover (D-0732) and each changes `Review.svelte`.

`after`: S-1048 and S-1049. This story reads S-1048's `IdLink.svelte` for the evidence's task and a thread's item, and S-1049's `LogText.svelte`, which links IDs, for the rest.

Related: `flai touches suggest` lists `lib/review.ts` and `routes/items/[id]/+page.svelte` first; the item page's own unticked criteria are S-1050's.

Figures:

- Forecast 55m, raised from `flai forecast`'s 36m (124 s per unit over size 17). About 25 texts sit in a page of 2600 lines, reached in three passes that each add their assertions. Delivery is flai's, which moves it with the pull order.
- Cost of delay: none yet. `flai cod` refuses it while neither the story nor E-0044 has inputs. The input is asked on TH-1583, where `time_lost_per_cycle: 1h` on E-0044 awaits the operator.
