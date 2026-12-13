---
id: ADR-0374
title: "The dashboard reaches the operator's assistant through five host methods, reads under no host action that list only while the assistant is on and writes under the assistant host action, and a watch in flai serve tells it as each turn starts, writes, and ends, wherever the turn was started"
status: accepted
date: 2026-12-13
supersedes: []
superseded_by: []
refines: [ADR-0029, ADR-0357, ADR-0373]
---

# ADR-0374 The dashboard reaches the operator's assistant through five host methods, reads under no host action that list only while the assistant is on and writes under the assistant host action, and a watch in flai serve tells it as each turn starts, writes, and ends, wherever the turn was started

## Context

ADR-0373 keeps the operator's conversations with a project's assistant in `flai serve`'s state folder and runs one turn per message, as a child of the process that takes the message: the shell's `flai assistant send`, or `flai serve` for the dashboard. The dashboard reaches a project only through flai on the host ([ADR-0029](0029-the-dashboard-reaches-a-project-only-through-flai-on-the-host.md)), so the Assistant page needs host methods for those conversations, and a notice whenever a turn starts, writes, and ends, so that it shows who is working, what is unread, and the reply as it is written, without asking on a timer.

A turn takes minutes. The store appends the reply only when the turn ends (ADR-0373, Consequences), so the reply as it is written is in the turn's log alone, the stream-json its harness writes in `flai serve`'s `agents` folder. A turn the shell started runs in another process than `flai serve`.

## Decision

The dashboard reaches the operator's assistant through five host methods, two reads under no host action that list conversations only while the assistant is on and three writes under the `assistant` host action, and a watch in `flai serve` tells it as each turn starts, writes, and ends, wherever the turn was started.

### 1. Reads

- `assistant.list` takes nothing and answers `{on, why, conversations}`. `on` is whether the assistant may run for the project, as `CheckAssistant` judges: the `assistant` host action on and `assistant.agent` not `enabled: false`; `why` says which is off and how to turn it on, empty while `on`. `conversations` lists each conversation, newest activity first, with its `id`, `title`, `updated`, its last message's `at` and `author` as `last_at` and `last_author`, `unread`, and `running`, whether a turn runs in it (its turn set and its process alive). While the assistant is off, `conversations` is empty: the conversations are the operator's, and the action is their consent to the dashboard's holder reaching them.
- `assistant.get` takes `{id, offset}` and answers `{id, title, updated, unread, running, offset, total, messages}`: the conversation's messages from `offset`, newest last, each with `author`, `text`, and `at`. It is refused while the assistant is off, and for an id the store has no conversation for.
- Both are answered in `flai serve`'s process from the store, and neither joins `guard.HostAPIReads`: no agent reads the operator's conversations through `flai hostapi`.

### 2. Writes

Each is a write under the `assistant` host action, journalled as every host action is.

- `assistant.send` takes `{id, text}`, with no `id` for a new conversation. It runs the turn in `flai serve`'s process, under the project's own context, as `Assist` does, and answers `{id}` once the message is in the conversation, before the turn ends. It is refused, with nothing written, as `Assist` refuses, and while a turn runs in the conversation, saying to wait for its reply.
- `assistant.read` takes `{id, at}` and marks the conversation read at `at`, the time of the newest message the operator saw, or now when `at` is empty.
- `assistant.delete` takes `{id}` and deletes the conversation as `DeleteConversation` does, refused while its turn runs.

### 3. The notice

- `flai serve` sends the dashboard the notification `assistant`, with the project, the `conversation`, and the `step`: `started` when a turn starts, `text` each time the turn's log holds more of the reply than at the last notice, and `ended` when it ends. A `text` notice carries `text`, the assistant's text the turn's log holds so far, its text blocks in order, so that a tab that missed a notice still shows the whole reply as written.
- A watch in `flai serve` makes them, as the job watch makes the kluster and checks notices ([ADR-0357](0357-a-story-s-card-names-its-running-deploy-and-checks-run-flai-serve-tells-the.md) §2): every second it reads the project's assistant runs in `agents.json`, and the log of each turn that runs, and compares them with its last look. So the notices come wherever the turn was started, in `flai serve` or in a shell, and come at most once a second per conversation.
- The dashboard's server passes each to the tabs following the project on their events socket, as a message of type `assistant` with the same fields ([ADR-0182](0182-the-dashboard-s-live-events-reach-the-browser-over-a-websocket.md)).

## Consequences

- The Assistant page lists, opens, and deletes conversations, marks them read, sends, and shows the reply as it is written, with no timer.
- A dashboard whose flai lacks the methods answers that flai as too old, naming the release that brings them, as for every method in its required list.
- The text notices carry the reply so far, so a long reply is sent again whole each second it grows; a turn's reply is bounded by what one turn writes.

## Alternatives considered

- **Notices from the process that runs the turn.** The shell's `flai assistant send` is not connected to the dashboard, so a turn started there would show nothing until it ended.
- **Only the text a notice adds.** Smaller, but delivery is at most once (ADR-0029), so a tab that missed one notice would show a reply with a hole in it.
- **`assistant.send` waiting for the turn.** A host request would then be held for minutes, and a turn would end with the tab that asked for it.
- **Reads under the host action too.** The page could then not list or say anything while the action is off; `assistant.list` says that instead and lists nothing.
