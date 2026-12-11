---
id: ADR-0365
title: "No thread stays open on a finished item, and none opens on one"
status: accepted
date: 2026-12-11
supersedes: []
superseded_by: []
refines: [ADR-0109]
---

# ADR-0365 No thread stays open on a finished item, and none opens on one

## Context

[ADR-0109](0109-archiving-an-item-resolves-the-threads-still-open-on-it.md) resolves the threads on what an acceptance or `flai archive` archives. Two ways were left for a thread to wait on an item nobody works:

- **A cancellation.** [ADR-0028](0028-cancelling-an-item-cancels-everything-open-under-it.md) cancels everything open under an item and leaves the threads on all of it open until someone archives it.
- **A thread opened after.** Nothing refused one on an item that was done, cancelled, or archived. The orchestrator's role told it to ask about a release on the most recently accepted story, and the curator's to ask on the item a digest entry came from. TH-1232 and TH-1388 were opened so, and waited where nobody looks.

flai opens threads of its own on stories too, and some can come after the story finished, such as the thread of a namespace's teardown that failed once its story was cancelled ([ADR-0254](0254-flai-runs-one-kluster-per-project-from-the-config-its-manifest-s-kluster-block.md)).

## Decision

Cancelling an item resolves the threads open on what it cancels, and no thread is opened on an item that is done, cancelled, or archived.

1. **A cancellation resolves its threads.** Moving an item to a state of the cancelled kind resolves each thread open or answered on it, on each item cancelled with it, and on each task of theirs that closed before. The entry is `Resolved: <id> was cancelled`, with `, with everything open under it` when it took others along, by whoever moves it. It does not repeat the move's reason, which the project's lint could refuse as an entry. `flai move`, the MCP tool `item_move`, and the dashboard name the threads in `resolved_threads`, and so does the dry run. A thread that cannot be resolved fails the call, which says that the item is cancelled.
2. **Opening a thread on a finished item is refused.** A done, cancelled, or archived item, named by its ID or its file's path, is refused by `threads.New`, and so by `flai thread new`, the MCP tool `thread_open`, and the dashboard, with an error that says to open it on a document or an open story instead. An item's file path, even one the item was archived from, now anchors the thread to the item as its ID does.
3. **A reply reopens no thread there.** A plain reply on a resolved thread opens it again, so on a finished item it is refused with the same words. A thread still open on one, left by an older flai, takes replies until someone resolves it.
4. **flai's own threads are never lost to the refusal.** Each that flai opens on a story goes through `threads.NewByFlai`, which opens it on `system-flow.yaml` when the story is finished, with a line saying why it is there. flai looks for its thread in both places before it opens another, and resolves it in both. An agent's thread is refused: the agent chooses where else to ask.
5. **Agents ask elsewhere.** The role files and conventions name where: the orchestrator's thread on a refused release goes on `system-flow.yaml`, and the curator's on the document the fact belongs in.

## Consequences

- A thread open on an item means someone works that item or will.
- A question about a finished story is asked on the document it would change, where the next reader of that document finds it.
- A task that is done refuses a thread while its story is open: the thread goes on the story.
- A thread already open on a finished item stays open until someone resolves it.

## Alternatives considered

- **Let the thread open and tell the operator.** The operator would still settle a thread with no story behind it, and `flai check` would warn `threads.archived` on it at every close-out.
- **Move every refused thread to a document.** flai cannot know which document an agent's question is about, so a question would be filed where nobody expects it. Only flai's own, which belong to the project, have one place to go.
- **Refuse on a cancellation while a thread is open.** The operator cancels over the question on purpose, as ADR-0109 found of an acceptance.
