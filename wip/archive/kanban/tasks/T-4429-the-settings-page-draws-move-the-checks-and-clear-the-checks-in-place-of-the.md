---
id: T-4429
type: task
nature: improvement
title: The settings page draws Move the checks and Clear the checks in place of the commands
status: done
parent: S-1040
owner: alex
created: 2026-12-23T03:59:34Z
updated: 2026-12-24T22:04:25Z
transitions:
  - to: ready
    at: 2026-12-24T21:51:12Z
    by: agent-S-1040
  - to: in-progress
    at: 2026-12-24T21:51:13Z
    by: agent-S-1040
  - to: done
    at: 2026-12-24T22:04:25Z
    by: agent-S-1040
stream: S-1040
tags: [dashboard]
touches: [flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/settings.ts, flaiover/src/lib/settings.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4427]
usage:
  source: log
  seconds: 792
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 523
      output: 10086
      cache_read: 2932034
      cache_write: 97851
      cost: 1.4266
---
# T-4429 The settings page draws Move the checks and Clear the checks in place of the commands

## Work

Criterion 3, and criterion 4's page part. It waits for T-4427, whose methods the buttons run.

- `lib/settings.ts` (about lines 144–147) builds the command text that `SettingsPanel.svelte` shows in its `checks-hostwide` notice (about lines 544–556). Build two actions instead, in the shape `flaiover/src/lib/actions.ts` gives an action: `settings.checks_move` with params `{}` (the host API moves the list into the project the request arrives through), label **Move the checks**, follow `answer`; and `settings.checks_clear` with params `{}`, label **Clear the checks**, follow `answer`, and the confirm question flai's `actions.ChecksClear` asks: "Clear the host-wide checks? The list and its timeout are removed for good and moved into no project." Draw them with S-1032's `Actions.svelte`, which shows each run's outcome. Rewrite `HOSTWIDE_SETTLE` so it names no command. Once a run passes, read the panel's state again, so the notice goes once the list is gone.
- `design/system/flaiover-dashboard.md`: the `/settings/:page` row's sentence on the host-wide notice, and the inventory rows that are S-1040's: A26 (the thread now carries **Move the checks** and **Clear the checks**, `settings.checks_move` and `settings.checks_clear`), B136 (the methods exist; the refusal's words stay the CLI's), and C61 (the page draws the two buttons). Leave every row and section S-1038 owns as it is: the Upgrade flai subsection, the needs_flai wording, and rows C26–C38 (MS-0842).
- `docs/users/flaiover.md`: the checks section's sentence (about line 917) says the section draws **Move the checks** and **Clear the checks**, with the `settings` action on for every project, in place of the two commands.

## Done when

- Tests in `settings.test.ts` and `SettingsPanel.svelte.test.ts` find both buttons, a run that passes reading the state again, and no `flai serve checks` text.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043. Reviewed by agent-S-1040: the page's move takes no root, since the host API defaults to the request's project; the design rows A26 and B136 are written here because this task owns `flaiover-dashboard.md`.
