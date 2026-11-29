---
id: ADR-0333
title: "A section merge merges a front matter block scalar both sides change by its lines, sentences, and words, and a rebase merges by sections every markdown file outside wip whose stopped versions carry the documentation standard's front matter"
status: accepted
date: 2026-11-29
supersedes: []
superseded_by: []
refines: [ADR-0175, ADR-0276, ADR-0287, ADR-0314]
---

# ADR-0333 A section merge merges a front matter block scalar both sides change by its lines, sentences, and words, and a rebase merges by sections every markdown file outside wip whose stopped versions carry the documentation standard's front matter

## Context

[I-0425](../issues/I-0425-the-acceptance-s-rebase-cannot-settle-the-orchestrator-s-role-file-and-the.md) records a stop that sent S-0852 back. Its acceptance's rebase stopped on five paths. They were the orchestrator's role file `design/workflows/roles/orchestrator.md`, its copies `template/root/design/workflows/roles/orchestrator.md` and `flai/internal/roles/baseline/orchestrator.md`, and the convention `design/conventions/strategic-agents.md` with its copy `template/root/design/conventions/strategic-agents.md`. The agent settled them by hand.

T-3665 rebuilt the stop's three versions of each path from S-0852's sixth commit, `f5658bf4b`. Its base is `9596c1edc` and ours is main at `b6b7bb13d`. It then ran `MergeMarkdown` and the gate on each. It found three causes:

- **The gate is all or nothing.** `resolvable` in `flai/internal/storygit/sync.go` settles a stop only when every conflicting path is one flai resolves. Three of the five paths were not, so nothing was merged, not even the two that were eligible.
- **Three paths are not eligible.** `sharedMarkdown` in `flai/internal/issues/generated.go` takes a markdown file under the manifest's design or docs folder, or inside `claims.shared` ([ADR-0276](0276-a-rebase-that-stops-on-a-markdown-file-under-the-manifest-s-design-or-docs.md)). The template's copies and the baseline copy lie outside both. On the convention's copy, `MergeMarkdown` itself settles the file.
- **A front matter block scalar does not merge.** The role file's paragraphs that both sides changed lie in its front matter's `start: |` block. `frontEntries` keeps a key with all its lines as one entry. `mergeFrontKey` fails a key both sides change differently, `updated` aside. Both sides inserted sentences at different places in one line of that block. The body's merge ([ADR-0287](0287-a-section-merge-merges-a-paragraph-both-sides-change-by-its-sentences-keeping.md), [ADR-0314](0314-a-section-merge-merges-a-line-both-sides-change-by-its-words-keeping-both.md)) would have settled such a change. The `updated:` line was not a cause: it takes the later date.

`design/conventions/strategic-agents.md` merges without error, byte-equal to the hand resolution. Both sides changed different words of its line 52, and the word merge settles that. It was left only because of the gate.

With the two fixes below, a prototype settles all five paths. Each result is byte-equal to the agent's resolution in `0c0bf4bda`, and the three role copies stay byte-equal to each other.

## Decision

A section merge merges a front matter block scalar both sides change by its value's lines, sentences, and words, and a rebase merges by sections a markdown file outside wip whose ours and theirs versions carry the documentation standard's `title`, `updated`, and `status`.

### A block scalar merges as body text

In a section merge's front matter, a key both sides change differently is merged by its value's lines when all of these hold:

- the key is a block scalar on all three sides: its key line ends in `|` or `>`, with or without a chomping sign or an indentation indicator;
- its key line is the same on all three sides.

The value's indented lines are merged with the same line merge the body's sections use: lines, then sentences ([ADR-0287](0287-a-section-merge-merges-a-paragraph-both-sides-change-by-its-sentences-keeping.md)), then words ([ADR-0314](0314-a-section-merge-merges-a-line-both-sides-change-by-its-words-keeping-both.md)). The key line and each line's indentation are kept as the sides have them. What the line merge cannot settle, such as both sides changing one word, leaves the file not settled.

These keys still leave the file not settled when both sides change them differently, as [ADR-0175](0175-a-rebase-that-stops-on-a-markdown-file-inside-the-manifest-s-shared-paths.md) has it:

- a block scalar whose key line differs between the sides;
- a list or a map;
- a one-line value.

`updated` keeps its rule: the later date.

### What a rebase merges by sections

A markdown file a rebase stops on is merged by sections when it is not an issue file or a generated file and any one of these holds:

- it is under the manifest's design or docs folder, as ADR-0276 has it;
- it is inside `claims.shared`, as ADR-0175 has it;
- it is outside the wip folder, and its front matter, in both the stop's ours and theirs versions, carries the documentation standard's `title`, `updated`, and `status`.

The third case is new. It reads the stop's index stages, `:2:` and `:3:`, so a conflict marker in the worktree does not hide the front matter. A version missing on either side does not qualify, such as a file one side deletes. It takes in a copy of a design document wherever a project keeps one: the template's `root/design` and `root/docs` here, flai's embedded baseline role files, and any sub-project's design or docs written to the standard.

The wip folder stays out, as ADR-0276 keeps it. The gate stays all or nothing: a stop settles only when every path in it does.

## Consequences

- A stop like S-0852's settles in `flai stream sync`, `flai task done`'s sync, `flai accept`, rebase and resolve, and the merge queue's batch. The stories are not sent back for it.
- The role files and the strategic-agents convention are hub files that many orchestrator stories edit. Their copies now merge as their design versions do, so the copies stay byte-equal when the design version settles.
- Sentences added by two stories to one paragraph of a start prompt land as the body's do: in one place, ours first. The prompt may read oddly where the two edits depend on each other. The story's review, the operator's acceptance, and the roles' byte-copy test are the check.
- Eligibility now reads two stages of a markdown file outside the design and docs folders at a stop: two `git show` calls per such path, only at a stop.
- A file a project writes without the standard's front matter outside the design and docs folders, such as a README or `CLAUDE.md`, is still left for the agent.
- The conflict log still records every path of a stop, settled or not, with no reason the merge gave up. That makes a cause hard to read after the fact, as it was here. Recording the reason is left to a story of its own.

## Alternatives considered

- **List the copies in the manifest.** A key naming extra paths to merge by sections. This needs a manifest key, its documentation, and an operator edit, and a copy shows up as a hub only after it has conflicted. Lost, as ADR-0276 lost adding hubs to `claims.shared`.
- **Take the template's mirror of the design and docs folders by path.** This covers `template/root/design` but not `flai/internal/roles/baseline`, and it names this repository's layout in flai. Lost.
- **Add the copies to `claims.shared`.** No code change, but it changes what holds a ready story: an overlap there never holds. That list is the operator's. Lost.
- **Merge every markdown file outside wip.** A file with no front matter convention has no section convention to rely on, as ADR-0276 said. Lost.
- **Merge every front matter key both sides change by its lines.** A list or map merged line by line could be left as YAML that parses but means neither side, such as a flow list cut at one item. Lost on correctness. A block scalar is text, and it merges as text.
- **Merge the eligible paths of a stop even when others are not, and leave only the rest.** This would have settled two of the five here. It changes what a stop hands the agent, a part-merged index, and it does not settle the stop on its own. Deferred.
