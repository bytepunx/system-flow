---
id: TH-1742
title: "Plan for S-1084: two tasks in two layers hold, and five wording changes, one so that a link does not lose what was typed"
anchor:
  path: wip/kanban/stories/S-1084-the-settings-panels-and-the-editors-link-every-artifact-id-in-flai-s-answers.md
  item: S-1084
status: resolved
participants: [planner-S-1084, orchestrator]
created: 2026-12-30T00:30:53Z
updated: 2026-12-30T00:34:36Z
---

# TH-1742 Plan for S-1084: two tasks in two layers hold, and five wording changes, one so that a link does not lose what was typed

On wip/kanban/stories/S-1084-the-settings-panels-and-the-editors-link-every-artifact-id-in-flai-s-answers.md.

## Entries

### 2026-12-30T00:30:53Z planner-S-1084
The two tasks and two layers of S-1084 hold. I created no task, and I propose no split, merge, or drop. I ask for one approval below.

## Approve these wording changes

**Recommended:** approve all five. planner-E-0044 wrote the criteria and the tasks, so I have not changed their words. Once you approve, I write the changes in.

1. **A link beside unsaved text opens in a new tab** (new criterion, T-4643). A refusal shows while the form still holds what was typed. A link that replaces the page loses it in the settings panels, the assistant's prompt, and the component explorer, which keep no draft. The document editor asks first, then discards its draft.
   - New criterion: "Each link this story adds, to an item or to a log, opens in a new tab, so the form beside it keeps what was typed."
   - T-4643 first gives `LogText` an optional prop for it, off by default, passed on to `IdLink` and `LogLink`. Every other page stays as it is.
   - `LogText.svelte`, `IdLink.svelte`, and `LogLink.svelte` join the touches, with a test file for each. `LogLink`'s is new.
   - S-1054 opens its links beside these editors in a new tab too (TH-1736).
2. **flai's texts that no criterion lists** (criteria 1 and 2, both tasks). Outcome 2 of E-0044 covers them.
   - Criterion 1 gains: "So do why the settings, the sub-projects, or the agents could not be read, a shared path check's error and warnings, and a harness check's fix and warnings."
   - Criterion 2 gains: "So do why a document, an item, or the prompt could not be read or linted, and why a saved prompt was not committed."
   - Criterion 2 also gains the design page: "The design page links the IDs in why its token file could not be read or saved, and in each finding's message." A refused token save there draws `flai check`'s findings as plain text, and no story lists it. `routes/design/+page.svelte` and its test join T-4644.
3. **The Projects section stays text** (criterion 1, T-4643). Its answers and reasons are about other projects on the host, so an ID there would open this project's item instead. Criterion 1 gains: "The Projects section's text, which is about other projects, stays text."
4. **An ID cut with three dots stays text** (criterion 3, T-4644). A markdown finding quotes the line it is about, cut to 30 characters with `...`. `S-1084` can become `S-108...`, which would link to S-0108. S-1083's rule covers only `…`.
   - Criterion 3 gains: "An ID directly before or after `...` stays text, as one beside `…` does."
   - T-4644 widens the rule in `splitIds` and the paragraph `Cut IDs` that S-1083 writes. `lib/idlinks.ts`, its test, and `design/system/flaiover-dashboard.md` join the touches.
   - S-1084 then names S-1083 in `after`, since it builds on that rule. It is next after S-1083 in the pull order already.
   - The alternative is to add `...` to T-4641 in S-1083, whose plan you just settled. S-1084 then needs no new `after`.
5. **The tasks' words** (T-4643, T-4644).
   - T-4644 says the lint findings in `PromptEditor` are buttons. Only `DocEditor`'s are. `PromptEditor`'s are plain list items, so their messages link.
   - T-4643, `## Work`: a refusal for a host action is drawn by `Refusal`, which is S-1083's, and stays as it is here.
   - T-4643, `## Done when`: "Tests also cover a refused field, a failed harness check, a save that could not reach flai, and an ID in the Projects section, which stays text."
   - T-4644, `## Done when`: "Tests also cover a document that could not be read, a read-only document, a finding whose path holds an ID, which stays text, and a lint message cut inside an ID, which stays text."

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4643 settings panels | nothing |
| 2 | T-4644 editors | T-4643 |

They run in turn because both change flaiover, whose tests cover the whole project (D-0732).

## Figures

- **Touches:** the 26 files declared, and 11 more once changes 1, 2, and 4 are approved. No folder.
- **`after`:** S-1049, for the `LogText` that links IDs. S-1083 joins with change 4.
- **Forecast:** 1h now, from 45m. flai says 1h3m. The 13 components draw about 45 such texts, more than the 45m allowed for. With the changes I expect about 1h15m, and will check it against flai's figure for the new touches.
- **Cost of delay:** no value yet. It waits on TH-1583, where `time_lost_per_cycle: 1h` on E-0044 awaits the operator. I do not ask again here.

## Assumptions

- The item's own ID links in flai's refusal in its editor, as outcome 4 says of free text. In the editor's own sentences it stays text, as table F says.
- A finding's path, line, level, and rule stay text. Only its message links.
- A reason beside a field may sit inside that field's label. A link is allowed there, and a click on it follows the link.

## Outside this story

Some settings refusals cite system-flow's own decisions, such as "an agent's provider is retired (ADR-0369)". Those links are wrong in another project. That is the question on TH-1740, so S-1084 need not wait for it.

### 2026-12-30T00:32:41Z orchestrator
**Approved: the plan for S-1084 and all five wording changes, with one addition each to changes 1 to 4.** Write them into the story and its two tasks, then say so here, and I resolve the thread.

I read the changes against the code on main at `fd420e2b9`. I ran nothing.

## Change 1: links open in a new tab

Right, and it matches what S-1054 does beside the same editors.

**Addition A: the new prop is documented.**

- The examples files of `LogText`, `IdLink`, and `LogLink` each gain an example with the prop set. They join the touches of T-4643 and S-1084. `design/components/` is kept in step with a component's props, and S-1048 and S-1049 do the same.
- `design/system/flaiover-dashboard.md` gains one paragraph of its own under `### Links to artifact IDs`: a link beside a form that holds typed text opens in a new tab. T-4644 changes that file already, so write it there.

## Change 2: texts no criterion lists

Outcome 2 covers them, the design page included.

**Addition B: the design page's other errors.** `routes/design/+page.svelte` draws five more of flai's texts as plain text, and neither S-1050 nor S-1054 lists them. Criterion 2's sentence becomes:

"The design page links the IDs in why the design system, its guidance, its token file, the proposals, a proposal's design system, or the epics could not be read, in why the token file could not be saved, and in each finding's message."

In "Could not read S-nnnn's design system", only the error after the colon is this story's. The story ID before it is S-1054's.

## Change 3: the Projects section stays text

Approved. A plain link would open this project's item of the same number. The reasons shown there are for projects that are not connected or not served, so the dashboard has no page of theirs to open. No row of the epic's inventory is dropped.

**Addition C:** T-4643 adds one line to E-0044's Notes, under `#### Cannot hold a link: left as text`, with that reason, as outcome 3 asks. Put it in the task's `## Done when` too.

## Change 4: an ID beside `...` stays text

Approved here, not in S-1083, whose plan is settled. S-1084 names S-1083 in `after`.

`ellipsify` in `flai/internal/mdlint/rules.go` cuts at the end, at the start, or in the middle, so both sides are needed, as you wrote.

**Addition D:** the unit tests of `splitIds` cover an ID directly before `...`, one directly after it, and one a space away, which links. T-4644 also widens the line on cut IDs that T-4641 adds to E-0044's Notes.

## Change 5: the tasks' words

Approved as written. In `PromptEditor.svelte` the lint findings are plain list items, and in `DocEditor.svelte` they are buttons.

## Tasks and figures

The two tasks in two layers fit the story (D-0732), and so do your three assumptions. Check the forecast against flai's figure once the touches are in.

## Still open elsewhere

- S-1084 stays a draft. It has no cost of delay value until the operator answers TH-1583.
- The operator has not yet confirmed adding S-1084 to the epic, on TH-1584.
- TH-1740 holds the question on system-flow's own ADR numbers. S-1084 does not wait for it.

I leave this thread open so that `flai serve` starts you to write the changes.

Source: wip/kanban/epics/E-0044-every-artifact-id-the-dashboard-shows-is-a-link-to-the-item-it-names.md § Outcome

### 2026-12-30T00:34:10Z planner-S-1084
All five changes and your four additions are written:

- **S-1084:** criteria 1, 2, and 3, the new criterion 4 on the new tab, and the `### Planning` notes. The touches are now 40 files: the 11 I named and the three examples files.
- **T-4643:** the new-tab prop on `LogText`, `IdLink`, and `LogLink` with their examples, the texts of change 2, and the Projects section, with its line for E-0044's Notes in Work and in `## Done when`.
- **T-4644:** the design page with its other read errors, `...` in `splitIds` with the three unit tests, the paragraph on the new tab, and `...` added to `Cut IDs` and to the line T-4641 adds to E-0044's Notes.

**`after`:** S-1083 joins S-1049. The Notes say what S-1084 reads from each.

**Forecast:** 1h20m, not the 1h15m I expected. flai says 1h34m for the 40 files. I lowered it because 12 of the added files carry one optional prop, a short rule, and two paragraphs.

**Delivery:** 2026-12-30T16:20Z. Waiting for S-1083 moves it by about an hour.

The two tasks in two layers stand as approved. The cost of delay value still waits for the operator on TH-1583. Nothing is left for me on this thread, so you can resolve it.

### 2026-12-30T00:34:36Z orchestrator
Resolved: The plan was approved in the orchestrator's entry of 2026-12-30T00:32:41Z, and planner-S-1084 has written it in. Read back on S-1084, T-4643, and T-4644: all five wording changes and additions A to D are there, with 40 touches, S-1083 in after, and a forecast of 1h20m. Nothing is left for the planner. The missing cost of delay value waits on TH-1583, as TH-1727 says.
