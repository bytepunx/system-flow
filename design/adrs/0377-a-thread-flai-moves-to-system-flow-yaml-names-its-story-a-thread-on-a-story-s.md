---
id: ADR-0377
title: "A thread flai moves to system-flow.yaml names its story, a thread on a story's narrative is on that story, and flai thread resolve --finished resolves every thread left open on a finished item"
status: accepted
date: 2026-12-14
supersedes: []
superseded_by: []
refines: [ADR-0109, ADR-0365]
topics: [threads, cli]
---

# ADR-0377 A thread flai moves to system-flow.yaml names its story, a thread on a story's narrative is on that story, and flai thread resolve --finished resolves every thread left open on a finished item

## Context

[ADR-0109](0109-archiving-an-item-resolves-the-threads-still-open-on-it.md) resolves the threads on what an acceptance or `flai archive` archives, and [ADR-0365](0365-no-thread-stays-open-on-a-finished-item-and-none-opens-on-one.md) resolves those on what a cancellation cancels. Both find a thread by its anchor: the item's ID or its file's path. Threads about a finished story still stayed open:

- **flai's own threads moved to `system-flow.yaml`.** `threads.NewByFlai` opens a thread on `system-flow.yaml` when its story has finished (ADR-0365 §4). It named the story only in its text, so the story's acceptance, cancellation, and archive did not find it.
- **Threads on a story's narrative.** A thread anchored on `wip/agents/S-nnnn.md` had a path anchor and no item. The narrative mirror, the inbox, and every resolve passed it over, and `New` let one open on the narrative of a story that was done.
- **`flai formula stop`'s cancellations.** It cancels the step tasks after the stopped step through `TransitionAll`, not `flai move`, and left their threads open.
- **Threads left before.** A thread left open by an older flai, or by a cancellation whose resolve failed after its commit, had no way out but `flai thread resolve` once per thread.
- **`threads.archived` saw only archived anchors.** `flai check` named an open thread on an archived item, and none on a done or cancelled item that waits for its archive.

## Decision

A thread about a story is on that story wherever it is anchored, and every thread left open on a finished item is resolved.

1. **A thread flai moves records its story.** A thread `threads.NewByFlai` opens on `system-flow.yaml` because its item finished records the story the item is or belongs to in a new front matter field, `story: S-nnnn`. It is written only when set, after the anchor. `Validate` refuses a value that is not a story ID. `OpenByFlai` does not take a thread on `system-flow.yaml` whose `story` names another story.
2. **A narrative anchor is on its story.** A thread anchored on `wip/agents/S-nnnn.md` or `wip/archive/agents/S-nnnn.md` is on that story. It stays a path anchor, so a heading in it is checked against the narrative. `threads.StoryOf` returns the `story` field, then the anchored story, then an anchored task's story, then the story whose narrative the anchor is. So the narrative mirror and the inbox take these threads as the story's. `threads.OnItems`, `ResolveOnItems`, `OnCancelled`, and `ResolveCancelled` take both kinds. So `flai accept`, `flai archive`, `flai move … cancelled`, the MCP tool `item_move`, and their dry runs resolve or list them, with the same words as before. `New` refuses a thread on a finished story's narrative as on the story.
3. **`flai formula stop` resolves the threads on what it cancels.** After everything else of the stop is written, it resolves each thread open or answered on a step task it cancelled, with `Resolved: T-nnnn was cancelled`. `--json` names them in `resolved_threads`, and the text output in a `resolved …` line.
4. **`flai thread resolve --finished` sweeps the rest.** It resolves each thread open or answered on a finished item, found by its anchor, its narrative, or its `story` field. An epic or a story is finished when it is done, cancelled, or archived. A task is finished when it is cancelled or archived, or when its story is finished. A done task of an open story is not: its story's acceptance resolves the thread. The entry is `Resolved: <id> was accepted`, `was cancelled`, or `was archived`, the words an acceptance, a cancellation, and an archive give; on a task whose story finished, `<id>` is the story. `--dry-run` lists them and writes nothing. `--json` gives `resolved_threads`, `threads`, and `dry_run`. It refuses a thread ID or `--reason` with `--finished`. `flai check`'s `threads.archived` warns on the same set, and its message names `flai thread resolve --finished`.

## Consequences

- No thread about a story outlives its acceptance, its cancellation, or its archive, wherever it is anchored.
- The inbox, which lists open threads only, drops each thread these resolve.
- `story` is a new thread field in `flai/internal/workitem/front-matter-fields.txt`. Publishing a flai that writes it raises `system-flow.yaml`'s `flai.minimum`. An older flai's `flai check` reports `threads.unknown-field` on a thread that has it.
- The unscoped `flai check` of a project with threads left open on done or cancelled items warns `threads.archived` on each, until someone runs `flai thread resolve --finished` in the main checkout. A story's close-out still leaves out those outside the story ([ADR-0137](0137-a-close-out-records-no-threads-archived-and-a-check-scoped-to-a-story-leaves.md)).
- A thread on an archived story's narrative keeps a valid `threads.anchor`: `flai check` reads the narrative where archiving moved it.
- A thread flai moved to `system-flow.yaml` before the field existed has no `story`; the sweep does not find it, and it is resolved by hand.

## Alternatives considered

- **Anchor a narrative's thread on its story, `anchor.item`.** `flai check` would then check a heading against the story's file, not the narrative, and every reader of `Anchor.Item` would change. A path anchor whose story `itemOf` derives keeps both.
- **Leave the threads open and hide them from the inbox.** The files would stay open, `flai check` would still warn, and the narrative mirror would still show them.
- **An archive for threads.** Moving resolved threads out of `wip/threads` changes where every reader looks, and settles nothing that resolving them does not.
- **Find flai's moved threads by their text.** The line `NewByFlai` writes names the item, not always the story, and text is not a contract.
