---
id: D-0784
title: The dashboard's Repo forgets its cached board.get answer on an upgrade notice that names a story, since opening or ending a rebase merge changes no wip file
kind: decision
sources: [S-1028, T-4367]
topics: [flaiover, dashboard]
paths: [flaiover/src/lib/server/repo.ts, flaiover/src/lib/server/board.ts, flaiover/src/lib/components/BoardCard.svelte, flai/internal/serve/upgradewatch.go]
date: 2026-12-23
status: absorbed
absorbed_by: "design/system/flaiover-dashboard.md#views"
asked_again: []
cited: []
---

# D-0784 The dashboard's Repo forgets its cached board.get answer on an upgrade notice that names a story, since opening or ending a rebase merge changes no wip file

S-1028 decided this when it linked a story's board card to its merge page, which the card shows while `board.get` carries `merge` on the card.

From S-1028's narrative (`wip/archive/agents/S-1028.md`, Decisions, 2026-12-23):

> The board card's merge link follows the merge live. Opening or ending a merge changes no wip file, so the server's Repo forgets its board.get answer on an upgrade notice that names a story. The board page also reads the board again on the `merge` listener.

The board's cached answer is otherwise dropped only on a change under the watched folders, and a rebase merge lives in `.flai-cache/merge/S-nnnn/`, which flai serve does not watch for the board. So a story's merge changes reach the board only through flai serve's `upgrade` notice with a `story` field (T-4365), which `listen()` in `flaiover/src/lib/events.ts` routes to the `merge` listener. A later change to the card's merge field, or to how the board is cached, keeps both: the Repo's drop on that notice, and the board page's re-read on `merge`. The merge page itself is described in `design/system/flaiover-dashboard.md` under "The merge page (S-1028)".
