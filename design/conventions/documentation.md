---
title: Documentation
updated: 2027-01-02
audience: agent
order: 50
status: active
topics: [all]
---

# Documentation

Where documents live, what every file carries, how it is written, and how it stays true. The full standard is `design/system/documentation-standard.md`.

## Rules

- Write everything in markdown with YAML front matter, so that people, agents, and flai read the same files. Two kinds of file are JSON instead, because tools read them as data: the design token file, DTCG JSON at the path the manifest's `design.tokens` names, `design/system/design-system.tokens.json` by default; and the component examples files, one `*.examples.json` per component under `design/components/`, as that folder's `README.md` says.
- Draw diagrams in Mermaid, and put no binary images under `design/` or `wip/`, because a change to an image cannot be read in a diff.
- Put each document where its audience and its concern belong, so that a reader knows which folder answers their question:
  - `design/system`: the current system
  - `design/adrs`: why decisions were made
  - `design/tech`: what it is built with
  - `design/conventions`: how we work
  - `design/experiments`: what experiments found
  - `docs/<audience>`: outward-facing guides
  - `wip/`: the state of the work
- Prefer editing an existing document over writing a new one, because a second document on a subject drifts from the first. A new file needs a reason a reader would agree with.
- Give every design and docs file at least `title`, `updated`, and `status` in its front matter, because flai and the dashboard read them. `updated` is an ISO date, changed on every meaningful edit. `README.md` files are indexes and are exempt.
- Double quote a title that contains a colon followed by a space, or that starts with a YAML-special character, because YAML misreads it otherwise.
- Write dates in ISO 8601 and UTC, and timestamps as `YYYY-MM-DDTHH:MM:SSZ`, so that they sort and compare. Timestamps are real: never write a time you did not observe, because flai computes durations from them.
- Name files and folders in lowercase kebab-case, work items `<ID>-<slug>.md`, and ADRs `NNNN-slug.md`, because flai finds items and ADRs by their names.
- Link between documents with relative paths, so that a link works in git hosting and in the dashboard alike.
- Do not link to line numbers, because they move with the next edit.
- Give every folder a reader might land in a `README.md` that says what it is for, because they may arrive there from a link.
- When behavior changes, change the documentation in the same commit, so that the two never disagree: `docs/` for users, `design/system` for builders, the convention file for agents.
- Write plainly: say what is, not what might be, because a reader acts on a document as fact. Use tables for parallel facts and prose for argument, and leave out filler and marketing, which tell the reader nothing. [communication.md](communication.md) says how to mention an ID and how sentences relate, and both hold in documents too, because a document's reader, the audience of its folder, arrives just as cold.
- Do not duplicate content. Link to the source of truth instead, because a copied paragraph is a future contradiction.
- Keep `design/tech` honest, because readers take it for what the system runs on: add a file when a dependency is added, change the version when it moves, and remove the file when the dependency goes.
- Cover every configuration setting in the operator documentation, with an index, so that an operator finds a setting quickly whether it is an argument, an environment variable, stored configuration, or a stored secret.
- Include runbooks in the operator documentation for installation, updates, deletion, backups, restores, and migrations, and say where dashboards, tools, and other operational information are, because an operator often needs them in a hurry.

## When in doubt

- If you cannot name the audience, you have not found the folder, because the folder follows from who reads the document.
- If a document has grown past what its audience will read, split it by audience and not by length, because a part cut by length still holds what its reader does not need.

<!-- system-flow:end-of-baseline -->

## Project additions
- Keep the operator documentation for flai and flaiover up to the rules above on settings and runbooks, which it has met since S-0028, the story that wrote the settings index and the runbooks:
  - `docs/operators/settings.md` indexes every setting. `make flai-reference` generates its flag table, and a test fails when a configuration key, manifest key, or environment variable has no row.
  - `docs/operators/runbooks/` has install, update, backup, restore, migrate, and delete.
  - A change that adds a setting, or changes how flai keeps its state, updates them in the same story, so that the operator never meets a setting nobody described.
- Update the user-facing command documentation in `docs/users/flai.md` in the same story that changes a command, because users read it to learn what the command does now.
- Describe each step or behaviour in its own sentence, paragraph, or list item, in the present tense, so that two stories that change two behaviours change different lines.
- Keep no sentence that lists which stories of an epic or an ADR have landed and which are still to come, and no forward reference such as "until S-nnnn" or "a later release", because the board holds the plan. Every sibling story rewrites such a line, so each acceptance stops the next on a rebase conflict that flai's merge by sections cannot settle. Two issues record it: I-0387, on stories of one epic that rewrite one section of a design document, and I-0414, on stories of one ADR that rewrite one line.
- Expect the advice `docs.unstarted-story` from `flai check` on a design or docs line, outside code, that names a story in backlog or ready. [ADR-0324](../adrs/0324-flai-check-advises-docs-unstarted-story-on-a-living-design-or-docs-line-that.md) decides it, so that the first story to write such a line sees it.
- When you plan two or more stories of one epic or ADR that change the same design or docs document, give each its own section, paragraph, or list item to write, named in its criteria or its `## Notes`, so that they do not meet on one line.
