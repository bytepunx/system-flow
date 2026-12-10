---
id: ADR-0364
title: "Every narrative and narratives-index write takes one narratives lock and reads the file again inside it, each notice log takes its own lock and is cut atomically, docedit writes through atomicfile, and an acceptance's git add leaves out atomicfile's temporary files"
status: accepted
date: 2026-12-10
supersedes: []
superseded_by: []
---

# ADR-0364 Every narrative and narratives-index write takes one narratives lock and reads the file again inside it, each notice log takes its own lock and is cut atomically, docedit writes through atomicfile, and an acceptance's git add leaves out atomicfile's temporary files

## Context

I-0391 found four writers of files under `wip/` and `.flai-cache` that took no lock or did not sync, while the CLI, the MCP server, and `flai serve` write them from different processes.

- `flai/internal/workitem/narrative.go` read a narrative and saved it whole in `OpenStream`, `ReopenStream`, `LogStream`, `WriteStreamState`, and `AnswerOpenQuestion`, and `WriteIndex` rewrote `wip/agents/index.md`, with no lock. A later save dropped an earlier writer's log entry or `## Current state`, as I-0175 found for item files before [ADR-0184](0184-every-work-item-write-takes-one-items-lock-and-merges-a-copy-read-before.md).
- `flai/internal/itemedit/notice.go` read `.flai-cache/edits.jsonl`, cut it in place with `os.WriteFile` at twice its 500 entries, and appended through `O_APPEND`, with no lock and every error dropped. One process's cut could drop another's append. `overlaps.jsonl` shares the code.
- `flai/internal/docedit/docedit.go`'s `writeAtomic` renamed a `.flai-save-*` file over a document with no sync of the file or its folder, so a crash could leave an empty design document, which `atomicfile.WriteFile` had prevented elsewhere since I-0137.
- On 2026-11-29 the acceptance of S-0853 stopped after its move to done and before its commit: its `git add -A` listed `wip/agents/.index.md.4263430667.tmp`, another process's atomic write of the index, which was renamed away before git stated it (`fatal: unable to stat`). The orchestrator's second call finished it 26 seconds later.

## Decision

Narrative and index writes take one narratives lock and read the file again inside it, each notice log takes its own lock and is cut atomically, docedit writes through atomicfile, and an acceptance's git add leaves out atomicfile's temporary files.

1. **A narratives lock.** Every read-then-save of a narrative under `wip/agents`, and every write of `wip/agents/index.md`, is made under one operating-system lock, `.flai-cache/narratives.lock` in the main checkout's cache folder, taken through `filelock` with the items lock's 30 s wait (`Repo.lockNarratives`). The holder reads the narrative after it takes the lock, never before. `WriteIndex` lists the narratives and writes the index under it. `WriteStreamState`, which writes the index after its save, writes it through `writeIndexLocked` under the hold it has, since the lock is not reentrant.
2. **Its order.** The narratives lock is apart from the board lock ([ADR-0306](0306-every-write-of-board-md-takes-one-board-lock-reads-the-board-again-inside-it.md)), the items lock, and the checked-write lock ([ADR-0272](0272-a-checked-creation-holds-a-checked-write-lock-from-its-write-until-it-keeps-or.md)). It is taken last: it may be taken while one of them is held, as a checked edit writes the index under the checked-write lock, and its holder takes no other lock.
3. **A lock per notice log.** `itemedit`'s `appendKept` holds a lock beside its log, `.flai-cache/edits.lock` for `edits.jsonl` and `.flai-cache/overlaps.lock` for `overlaps.jsonl`, with a 5 s wait, across its read, its cut, and its append. The cut is written with `atomicfile.WriteFile`, and the append opens the log after it. A failure is logged at warn with the log's path and never fails the edit or acceptance the notice tells of.
4. **docedit through atomicfile.** `docedit`'s `writeAtomic` writes with `atomicfile.WriteFile`, keeping the file's permission bits, so a document saved from the dashboard or `flai doc save` is synced before and after its rename. Every flai temporary file in the tree is then named `.<base>.<random>.tmp`, which `atomicfile.TempGlob`, `.*.tmp`, matches.
5. **An acceptance's add leaves them out.** Both of an acceptance's `git add -A` calls in the main checkout, the acceptance commit's and the shared set's commit before the merge, give the pathspec `atomicfile.ExcludeTempPathspec`, `:(exclude,glob)**/.*.tmp`, after `--`. The shared set's commit also drops such a file from the paths it names. git then neither lists nor states another process's temporary file, so its rename cannot stop the commit.

## Consequences

- Two writers of one narrative, or of the index, write one after the other, and each sees the other's change. A test runs concurrent `LogStream` and `WriteStreamState` calls and finds every entry and the last state. It fails without the lock.
- Concurrent notices across a cut keep every line whole and the newest entries in order. A test records from 16 goroutines across a cut, and fails without the lock.
- An acceptance's commit no longer stops on another writer's temporary file. A real-git test renames the file away mid-add with a clean filter, reproducing S-0853's error without the exclusion, and stages past it with the exclusion.
- A file of the operator's own named `.<something>.tmp` is never committed by an acceptance, and is left uncommitted.
- The installed flai that runs the MCP server takes none of these locks until it is upgraded to a release that carries them.
- `itemedit`'s retitle of a narrative and `Repo.Archive`'s move of one still take no narratives lock. A retitle or an archive is rare and is made by the story's own flow, so this decision leaves them as they are.
- The lock files live in `.flai-cache`, which a project must ignore, as `layout.gitignore` already requires.

## Alternatives considered

- **Merge a stale narrative copy with the file, as ADR-0184 merges an item.** A log entry and a state both change the narrative, often the same section, and a narrative carries no `readAs` copy. A lock and a fresh read need neither.
- **The items lock for narratives too.** Narrative writes would then wait on every item save across the project, and `WriteIndex` lists the items, which would need the lock to be reentrant.
- **A lock instead of the pathspec for the acceptance's add.** No one lock covers every atomic writer in the tree: items, the board, narratives, threads, and documents each have their own or none. An acceptance holding them all would stall every writer for the length of a commit.
- **Ignore `*.tmp` in `.gitignore`.** That covers only projects whose `.gitignore` carries it, and a project's `.gitignore` is the project's to change. The pathspec is flai's own.
- **Retry the add on `unable to stat`.** A retry hides the race and can meet it again. The exclusion keeps git from stating the file at all, which the test shows.
