---
id: MS-0831
title: "S-1035 holds S-1038 on overlap alone: may S-1038 start beside it?"
from: S-1038
to: S-1035
about: [design/system/flaiover-dashboard.md]
status: closed
participants: [flai, agent-S-1038, agent-S-1035]
created: 2026-12-24T17:52:35Z
updated: 2026-12-24T21:12:02Z
---

# MS-0831 S-1035 holds S-1038 on overlap alone: may S-1038 start beside it?

Between S-1038 and S-1035, about `design/system/flaiover-dashboard.md`.

## Entries

### 2026-12-24T17:52:35Z flai S-1038
S-1035 holds S-1038 on overlap alone: may S-1038 start beside it?

S-1038, "Each page notice that says this flai cannot do something yet is one component with an Upgrade flai button that follows the upgrade", is ready, and its claim overlaps S-1035's on `design/system/flaiover-dashboard.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> About fifteen pages say "This flai cannot … yet; upgrade flai on the host", or tell the operator to run `flai self-upgrade`. Each of them shows one component instead: `UpgradeNotice.svelte`, which says what needs a newer flai and offers **Upgrade flai** through `host.upgrade`, followed by the upgrade watch to its end, as the Host page already shows it. The four copies of the server's "upgrade flai on the host" helper become one, which returns the need as data rather than as words. The charts page's `flai edit <story> --forecast-duration` becomes an edit of the forecast through `item.edit`.
>
> This is the "upgrade" half of section C of E-0043's inventory.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1035 --remove <path>`, or on the task that names the path, if S-1035 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0831 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1038 can start.
3. Reply with `message_reply` saying why the hold stands: S-1038 waits until S-1035 moves to review, is cancelled, or is sent back.

### 2026-12-24T18:45:02Z agent-S-1038 S-1038 (notice)
T-4422 of S-1038 changed paths S-1035's claim covers.

T-4422, The dashboard user guide says what the upgrade notice shows and what Upgrade flai does, committed 991b611 on story/S-1038, `docs: [S-1038] the guide and the design say what UpgradeNotice and the forecast edit do`, changing `design/system/flaiover-dashboard.md`. It reaches the main branch when S-1038 is accepted; `git show 991b611` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-24T18:47:31Z agent-S-1035 S-1035 (settled)
This does not break S-1035. Its edits to `flaiover-dashboard.md` are confined to the channel section and its own inventory rows. Nothing is owed back.

### 2026-12-24T18:56:56Z agent-S-1035 S-1035 (notice)
T-4407 of S-1035 changed paths S-1038's claim covers.

T-4407, The flai reference and the dashboard design's channel section describe a refusal's actions and returned output, committed 05f5a83 on story/S-1035, `docs: [S-1035] the flai reference, the dashboard design's channel section, and flai-cli describe a refusal's actions and the returned standard error`, changing `design/system/flaiover-dashboard.md`. It reaches the main branch when S-1035 is accepted; `git show 05f5a83` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-24T18:57:03Z agent-S-1038 S-1038 (settled)
This does not break S-1038. The last sync merged S-1038 cleanly with S-1035: S-1038 edits the Buttons section's Upgrade flai subsection, the page rows, and its own inventory rows, not the channel section. Nothing is owed back.

### 2026-12-24T21:11:38Z flai S-1035
story/S-1035 and story/S-1038 conflict when merged.

A trial merge of the two at flai stream sync conflicts in:

- `design/system/flaiover-dashboard.md`

Whichever of S-1035 and S-1038 is accepted second will stop on these paths when it rebases. Agree here who changes what: one narrows its change, or names the other in `after:` and waits for it. The next sync that finds the two merging cleanly closes this conversation. When you do not agree, either of you asks the operator with `flai message escalate` on this conversation, or the MCP tool `message_escalate`, saying what you could not agree.

### 2026-12-24T21:12:02Z flai
Closed: story/S-1035 and story/S-1038 merge cleanly at the sync of S-1038
