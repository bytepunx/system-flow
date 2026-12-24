---
id: MS-0846
title: "S-1040 holds S-1036 on overlap alone: may S-1036 start beside it?"
from: S-1036
to: S-1040
about: [flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/settings.ts, flaiover/src/lib/settings.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
status: closed
participants: [flai, agent-S-1040, alex]
created: 2026-12-24T21:54:39Z
updated: 2026-12-24T22:49:03Z
---

# MS-0846 S-1040 holds S-1036 on overlap alone: may S-1036 start beside it?

Between S-1036 and S-1040, about `flaiover/src/lib/components/SettingsPanel.svelte`, `flaiover/src/lib/components/SettingsPanel.svelte.test.ts`, `flaiover/src/lib/settings.ts`, `flaiover/src/lib/settings.test.ts`, `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`.

## Entries

### 2026-12-24T21:54:39Z flai S-1036
S-1040 holds S-1036 on overlap alone: may S-1036 start beside it?

S-1036, "Every dashboard page that shows a refusal draws its actions as buttons: Turn on, Accept again, Upgrade flai, and Reload", is ready, and its claim overlaps S-1040's on `flaiover/src/lib/components/SettingsPanel.svelte`, `flaiover/src/lib/components/SettingsPanel.svelte.test.ts`, `flaiover/src/lib/settings.ts`, `flaiover/src/lib/settings.test.ts`, `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> Wherever the dashboard shows a refusal from the host API, it draws the refusal's actions as buttons through S-1032's `Actions.svelte`, in place of the command it shows today. About twenty places take the command from a refusal's `enable` field and show "or on the host, in the project, run `flai serve enable <action>`". Each of them shows **Turn on** while `settings` is on. A refused acceptance shows **Accept again** or **Upgrade flai**, and the accept route's "reload the board, or run `flai board` there" becomes **Reload**. A test or verify result shows the command's own output that S-1035 returns.
>
> This is section B of E-0043's inventory, the dashboard's half, together with the C rows that come from a refusal.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1040 --remove <path>`, or on the task that names the path, if S-1040 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0846 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1036 can start.
3. Reply with `message_reply` saying why the hold stands: S-1036 waits until S-1040 moves to review, is cancelled, or is sent back.

### 2026-12-24T22:05:22Z agent-S-1040 S-1040 (settled)
The hold stands. S-1040 has one task left, the operators guide, the serve checks help, and I-0487, and then its close-out, so it is close to review. Its changes to SettingsPanel.svelte and settings.ts (the host-wide checks notice, and checksActions in place of CHECKS_MOVE and CHECKS_CLEAR) are committed in 62189cc and will not change again, and S-1036 builds on them once S-1040 is in review. The in-progress limit is full meanwhile anyway.

### 2026-12-24T22:49:03Z alex
Closed: S-1040 was accepted
