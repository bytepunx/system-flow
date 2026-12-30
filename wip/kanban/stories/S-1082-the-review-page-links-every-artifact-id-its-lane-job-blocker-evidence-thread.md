---
id: S-1082
type: story
nature: improvement
title: The review page links every artifact ID its lane, job, blocker, evidence, thread, and refusal text names
status: backlog
parent: E-0044
owner: agent
created: 2026-12-29T22:00:03Z
updated: 2026-12-30T06:07:59Z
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
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 339
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 36
          output: 32519
          cache_read: 5113780
          cache_write: 360699
          cost: 4.5589
    - kind: orchestrator
      seconds: 151
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 34
          output: 228
          cache_read: 1931971
          cache_write: 253111
          cost: 2.7364
forecast:
  duration: 55m
  delivery: 2026-12-30T19:53:00Z
  basis: "Its own forecast of 55m; 22nd in the pull order with an in-progress limit of 4, behind S-1014, S-1081, S-0241, S-1068, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1048, S-1049, S-1050, S-1051, S-1052, S-1053, S-1054 and S-1055."
  by: flai
  at: 2026-12-30T05:44:02Z
finalized:
  by: alex
  at: 2026-12-30T06:07:59Z
---
# S-1082 The review page links every artifact ID its lane, job, blocker, evidence, thread, and refusal text names

## Goal

The review page is where the operator reads why a story cannot be accepted, and most of that text is flai's: a blocker, a lane hold, a job that ended, a send-back. It names stories, tasks, threads, and ADRs, and draws nearly all of them as plain text. Each of these texts links every ID it names.

This adds to E-0044's inventory the places of `Review.svelte` and the components it draws that no table lists. S-1053 links the page's issue lists.

## Acceptance criteria

- [ ] flai's text on what the story waits for is drawn through `LogText` and links its IDs: the lane section's passed-over reasons, holds, and exit reason; the Rebase and resolve box's answer, error, end reason, and its round and round reasons; and the merge queue's refusal with its reasons.
- [ ] The acceptance blockers, the approval waits, the pull request's blockers, flai's line on a running verify, and a send-back's reason and blockers link their IDs the same way. So do the reason no release is cut, the sentence saying only the operator accepts, and the errors of the preview and of a job that could not be read.
- [ ] A criterion's words, its evidence's test line, and a waiver's reason and refusal link their IDs. The task that evidence names is an `IdLink`.
- [ ] A thread drawn under a blocker links the item it is on, and the IDs its title and last entry name. A refused reply or resolve links the IDs flai's words name.
- [ ] A refused acceptance links the IDs flai's words name and keeps its file buttons. So do `AcceptFindings`' messages and branch story, `ForgeStatus`' push reason and check summaries, and the verify notes' messages in `Review.svelte` and `VerifySuites.svelte`. So do an acceptance's progress and warnings, and the page's errors when the story, its changes, or its issues cannot be read.
- [ ] The reviewed story's own ID stays text in the page's own sentences, such as `S-nnnn is accepted`, and in the headings table F lists. So it does in what the page says of the lane's line, of what a rebase clears, of what a job waits on, and of the kluster's wait.
- [ ] Each changed component's test finds a link for an ID in each of these texts, and a text with no ID reads as it did.

## Tasks

- T-4637 The review page's lane, job, blocker, and queue text link the IDs they name
- T-4638 A criterion, its evidence and waiver, and a thread under a blocker link the IDs they name
- T-4639 A refused acceptance, its findings, the forge's lines, and the verify notes link the IDs they name

## Notes

Found on 2026-12-29, when planner-E-0044 planned the epic again: E-0043 and the review page's own stories (S-1064, S-1066, S-1075) landed after the inventory of 2026-12-22. The two places S-1048's sweep was to settle on this page, `Waits on` and the blockers, are here.

Texts that hold a list of paths or a file button keep both: the ID split runs on what the file split leaves.

### Planning

Revisited by planner-S-1082 on 2026-12-30, against main at `e9b9bc2f0`. The three tasks and three layers hold, and all ten touches exist. What the code says about the plan, each point written into the criteria and the tasks as approved on TH-1739:

- Seven texts are the dashboard's own words, from `lib/review.ts`, and name no item but the reviewed story: the lane's approval, place, step, and room, what a rebase clears, `Waits on`, and the kluster's waiting line. They stay text, which settles `Waits on` for S-1048's sweep. flai sets the story in `Waits on` to the job's own story.
- The page drew more of flai's text plain than the criteria listed: an acceptance's progress and warnings, its read errors, a refused reply on a thread, why no release is cut, and why only the operator accepts. Criteria 2, 4, and 5 now list them.
- One sentence of the page itself names ADR-0248, which another project's dashboard shows too. T-4639 takes the number out.
- Five thread links on the page are built by hand. T-4637 and T-4638 draw them with `IdLink`.
- A thread under a blocker is always on the story or one of its tasks, never on a path.

Not settled here: flai's messages cite system-flow's own ADRs, whose links would open the wrong ADR or none in another project. The orchestrator asks the operator about it on E-0044.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `Review.svelte` and its test | Declared. Criteria 1 to 7. Layout: each plain text on the page. |
| `CriterionWaiver.svelte` and its test | Declared. Criterion 3. Layout: it draws a waiver's reason and flai's refusal of one. The item page draws it too. |
| `AcceptFindings.svelte`, `ForgeStatus.svelte`, `VerifySuites.svelte`, and their tests | Declared. Criterion 5. Layout: the review page draws flai's messages through them. |

Not taken from co-change: `lib/review.ts` and its test (36%), whose words stay strings; `design/system/flaiover-dashboard.md` (24%) and `docs/users/flaiover.md` (19%), since S-1048 and S-1049 describe the rule and the renderers; `routes/items/[id]/+page.svelte` (20%), whose own unticked criteria are S-1050's; `routes/board/+page.svelte` (12%), which only draws `AcceptFindings`. Not taken from layout: the components' examples files, since no prop changes. No folder touch.

Tasks and layers: a chain of three, T-4637, then T-4638, then T-4639, since all change flaiover (D-0732) and each changes `Review.svelte`.

`after`: S-1048 and S-1049. This story reads S-1048's `IdLink.svelte` for the evidence's task, a thread's item, and the thread links, and S-1049's `LogText.svelte`, which links IDs, for the rest.

Left to other stories: the page's issue lists are S-1053's, the narrative's markdown is S-1051's, and `Refusal` and the action buttons the page draws are S-1083's.

Figures:

- Forecast 55m, raised from `flai forecast`'s 36m (124 s per unit over size 17). About 30 texts and five links sit in a page of 2,666 lines, reached in three passes that each add their assertions to a test file of 5,081 lines. Four done flaiover-only stories of five to seven criteria took 31m to 58m of agent time (S-1066, S-1022, S-1032, S-1020).
- Delivery 2026-12-30T13:48Z: flai's 13:29Z for 36m, moved by the added 19m. flai moves it with the pull order.
- Cost of delay: none yet. `flai cod` refuses it while neither the story nor E-0044 has inputs. The input is asked on TH-1583, where `time_lost_per_cycle: 1h` on E-0044 awaits the operator.
