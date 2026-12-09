---
id: ADR-0355
title: "flai serve tells the dashboard when a state's runs job starts, and the review page reads its story's job again on that notification while it follows none"
status: accepted
date: 2026-12-09
supersedes: []
superseded_by: []
topics: [dashboard, cli]
---

# ADR-0355 flai serve tells the dashboard when a state's runs job starts, and the review page reads its story's job again on that notification while it follows none

## Context

A story entering a state whose workflow `runs` names steps gets a state job from `flai serve` ([ADR-0312](0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md) §4, S-0810). S-0814 made the review page follow that job: `load()` reads `resolve.status` once, and follows a running job of kind `resolve` or `state` by polling it until it ends. A job that starts after the page loaded is never read, so the page shows it only after a reload (I-0421).

The page cannot key a second read on the story's move alone. The move reaches the page within about 300 ms, but `flai serve` records the state job at its next `lookStates` pass, up to about 10 s later, and sends the dashboard nothing when it does. A rebase and resolve job that `flai serve` asks for on its own ([ADR-0338](0338-flai-serve-asks-for-rebase-and-resolve-on-its-own-for-each-story-in-review.md)) starts the same way, unseen by an open page, though it does send the notification `resolve` with the step `rebase` as it starts.

## Decision

`flai serve` tells the dashboard when a state's runs job starts, and the review page reads its story's job again on that notification while it follows none.

- **The notification.** Once `startState` has recorded a state job that runs something and journaled its start, `flai serve` sends the channel notification `resolve`, the one a rebase and resolve job sends, with `project`, `story`, and the new step `state`. A job whose steps all skip is recorded ended at once and sends nothing, as it journals nothing. The dashboard's hub passes the step on as it passes the others, so the live-events socket sends `{type: 'resolve', story, step: 'state'}`, and the board reads `board.get` again on it as on every `resolve` (S-0867).
- **The review page.** The page listens on the live-events socket. On a `resolve` message for its story, of any step, while it follows no running job, it reads `resolve.status` again with the rules `load()` reads it by: a running job of kind `resolve` or `state` is followed, and a state job for the story's state that ended is shown with its log closed. While it follows a job, the message changes nothing: the poll already reads that job.

## Consequences

- A state job, or a rebase and resolve job `flai serve` asked for on its own, shows on an open review page within a second of `flai serve` recording it, with no reload.
- A dashboard older than this ignores the step it does not know; an older `flai serve` sends nothing, and the page shows the job after a reload as before.
- The notification carries no job: the page reads `resolve.status`, the one answer that says what job the story has.

## Alternatives considered

- **Read the job again on the story's move.** Too early: the job is recorded up to about 10 s after the move reaches the page, so the read finds no job, or the one before.
- **Poll `resolve.status` while the page is open.** A read every few seconds for each open review page, to find a job that starts rarely; the notification costs nothing until it is sent.
- **A notification of its own name, such as `state`.** A second method for the hub, the socket, and every listener, when `resolve` already says that a story's job moved on and the board already reads its card again on it.
