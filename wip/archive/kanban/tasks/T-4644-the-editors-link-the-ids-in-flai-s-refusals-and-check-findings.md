---
id: T-4644
type: task
nature: improvement
title: The editors link the IDs in flai's refusals and check findings
status: done
parent: S-1084
owner: agent
created: 2026-12-29T22:00:21Z
updated: 2026-12-30T11:55:13Z
transitions:
  - to: ready
    at: 2026-12-30T11:42:39Z
    by: agent-S-1084
  - to: in-progress
    at: 2026-12-30T11:42:39Z
    by: agent-S-1084
  - to: done
    at: 2026-12-30T11:55:13Z
    by: agent-S-1084
stream: S-1084
tags: [dashboard]
touches: [flaiover/src/lib/components/PromptEditor.svelte, flaiover/src/lib/components/PromptEditor.svelte.test.ts, flaiover/src/lib/components/DocEditor.svelte, flaiover/src/lib/components/DocEditor.svelte.test.ts, flaiover/src/lib/components/ItemEditor.svelte, flaiover/src/lib/components/ItemEditor.svelte.test.ts, flaiover/src/lib/components/NewAdrForm.svelte, flaiover/src/lib/components/NewAdrForm.svelte.test.ts, flaiover/src/lib/components/explorer/ExampleList.svelte, flaiover/src/lib/components/explorer/ExampleList.svelte.test.ts, flaiover/src/routes/design/+page.svelte, flaiover/src/routes/design/design.svelte.test.ts, flaiover/src/lib/idlinks.ts, flaiover/src/lib/idlinks.test.ts, design/system/flaiover-dashboard.md, flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/design/ProposalCompare.svelte, flaiover/src/lib/components/design/ProposalCompare.svelte.test.ts]
after: [T-4643]
usage:
  source: log
  seconds: 754
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 575
      output: 28307
      cache_read: 3187663
      cache_write: 252693
      cost: 2.8769
---
# T-4644 The editors link the IDs in flai's refusals and check findings

## Work

Criteria 2, 3, 4, and 5. It waits for the panels' task, whose new-tab prop on `LogText` it uses, and since both change flaiover, whose vitest and svelte-check tiers run over the whole project (D-0732).

- Draw each editor's refusal, a document's read-only reason in both places, and each finding's message with `LogText` and its new-tab prop. The path, line, level, and rule beside a message stay as they are.
- `DocEditor`, `ItemEditor`, and `PromptEditor`: also why the document, the item, or the prompt could not be read. `DocEditor` and `PromptEditor`: also why it could not be linted. `PromptEditor`: also why a saved prompt was not committed.
- `DocEditor`'s lint findings are buttons that lead to their line, and keep their text. `PromptEditor`'s lint findings are plain list items, so their messages link.
- `routes/design/+page.svelte`: why the design system, its guidance, its token file, the proposals, a proposal's design system, or the epics could not be read, why the token file could not be saved, and each finding's message. In "Could not read S-nnnn's design system", only the error after the colon changes here; the story before it is S-1054's.
- `lib/idlinks.ts`: `splitIds` leaves an ID directly before or after `...` as text, as S-1083 has it do beside `…`. A markdown finding quotes its line cut to 30 characters, at the end, at the start, or in the middle, so `S-1084` may arrive as `S-108...`.
- `design/system/flaiover-dashboard.md`, under `### Links to artifact IDs`: S-1083's paragraph `Cut IDs` names `...` too, and one new paragraph of its own says that a link beside a form that holds typed text opens in a new tab.
- E-0044's Notes: the line on cut IDs that S-1083 adds under `#### Cannot hold a link: left as text` names `...` too. Write it through flai, with `item_edit`.

## Done when

- Each test finds a link for an ID in a refused save's finding, and a refusal with no findings still draws. `DocEditor`'s lint buttons hold no link.
- Tests also cover a document that could not be read, a read-only document, a finding whose path holds an ID, which stays text, and a lint message cut inside an ID, which stays text.
- Tests of the design page find a link in a read error, a refused token save, and a finding's message.
- Unit tests of `splitIds` cover an ID directly before `...` and one directly after it, which stay text, and an ID with a space between it and `...`, which links.
- The design document and E-0044's Notes state both rules.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044. Changed by planner-S-1084 on 2026-12-30, as approved on TH-1742.
