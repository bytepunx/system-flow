---
id: T-4502
type: task
nature: research
title: Sweep flaiover/src for text that tells a reader to type a command, and add each miss to the inventory's tables C and D
status: done
parent: S-1058
owner: alex
created: 2026-12-24T04:26:06Z
updated: 2026-12-24T06:34:12Z
transitions:
  - to: ready
    at: 2026-12-24T06:23:41Z
    by: agent-S-1058
  - to: in-progress
    at: 2026-12-24T06:23:42Z
    by: agent-S-1058
  - to: done
    at: 2026-12-24T06:34:12Z
    by: agent-S-1058
stream: S-1058
tags: [dashboard, docs]
touches: [design/system/flaiover-dashboard.md]
after: [T-4501]
usage:
  source: log
  seconds: 630
  estimated: true
  priced_by: estimate
  models:
    - model: claude-haiku-5-5
      input: 29
      output: 32079
      cache_read: 1397736
      cache_write: 132086
      cost: 0.1661
    - model: claude-opus-5-5
      input: 23
      output: 13465
      cache_read: 1639003
      cache_write: 55138
      cost: 1.0383
---
# T-4502 Sweep flaiover/src for text that tells a reader to type a command, and add each miss to the inventory's tables C and D

## Work

Search every non-test TypeScript, JavaScript, and Svelte file of `flaiover/src` for text a page, a notice, a refusal, or an answer shows that tells the operator to type a command. Start with what I-0524 names: `flaiover/src/lib/components/SettingsPanel.svelte` lines 802–803 (`flai serve start`), `flaiover/src/lib/storyagents.ts` lines 46 and 91, `flaiover/src/lib/settings.ts` lines 146–147 (checks move and clear), and `flaiover/src/lib/server/auth.ts` line 39. Hand the search to explorers, by folder under `flaiover/src`.

For each place not already a row in `design/system/flaiover-dashboard.md` § Actions a message carries (E-0043), add a row to table C, numbered on from the last row, with its file, line, function or markup, the text, its audience, and the host API method and status that could take the step. Leave its Place empty for the settlement task. Add each place checked that tells no one to type a command to table D with its reason.

It waits for T-4501 because both add rows to the same tables in `design/system/flaiover-dashboard.md`.

## Done when

- Every folder of `flaiover/src` has been searched, and the task's Notes say by what pattern.
- Each place in `flaiover/src` that tells a reader to type a command is a row in table C, or a line in table D with its reason.
- `flai check --strict` and the markdown lint pass on `design/system/flaiover-dashboard.md`.

## Notes
