---
title: Priming an agent with the documentation its story needs
updated: 2027-01-02
status: active
topics: [cli, conventions]
---

# Priming an agent with the documentation its story needs

The finding of S-0125, for E-0010. Every agent flai starts reads every convention, whatever its story, and then finds the design and the decisions it needs by itself, or does not. This document says what an agent loads today, what a story already says about what it will need, how agent tools and research choose context, and ranks the designs that fit flai. The decision and the stories that follow are recorded at the end once the designer has chosen.

## What an agent loads today

| Step | What | Size |
|------|------|------|
| Harness prompt | `harness.Prompt` in `flai/internal/harness/harness.go`: work the story, prime with `flai prime --cat` | one paragraph |
| `CLAUDE.md` | The map: layout, precedence, what to read | 6 KB |
| `flai prime --cat` | `design/conventions/README.md` and all twelve convention files in order (`flai/cmd/prime.go`, `internal/conventions`), then the open-issues table | 47 KB and 9 KB |
| Everything else | Whatever the agent chooses to open: `design/system`, `design/adrs`, `design/tech`, `docs/` | unmeasured |

Sizes of what the agent could need, in this repository on 2026-09-26 (a token is about four bytes):

| Corpus | Files | Size | Notes |
|--------|-------|------|-------|
| `design/conventions` | 13 | 47 KB | Loaded whole every session. `logging.md` and `telemetry.md` (7 KB) apply only to code that runs; `code-quality.md` (5 KB) only to code. |
| `design/adrs` | 47 | 179 KB | 8 superseded, 22 refine another. Immutable once accepted. |
| `design/system` | 19 | 283 KB | `flai-cli.md` is 71 KB, of which 63 KB is one `## Commands` section; `flaiover-dashboard.md` is 69 KB in 15 sections. |
| `design/tech` | 13 | 25 KB | Each has a `Where` row naming the part that uses it. |
| `design/issues/summary.md` | 1 | 9 KB | Every open issue, relevant or not. |

Two things are wrong with this. What is always loaded is not all needed: a documentation story reads the telemetry rules, a dashboard story reads every issue about releases. And what is needed is not loaded: the decisions and the design a story builds on are left to the agent to find, which costs turns and tokens when it looks and mistakes when it does not. Loading everything is not the answer either: `design/` is about 540 KB, some 135 thousand tokens, which would crowd out the work, and models use what sits in the middle of a long context worse than what sits at its ends.

## What a story already says

A story carries signals flai can read without a model. Measured on the 126 archived stories:

| Signal | Where | Coverage | What it points at |
|--------|-------|----------|-------------------|
| `tags` | Front matter | 106 of 126 non-empty | Manifest projects (`cli` → `flai`, `dashboard` → `flaiover`, `template`), so their paths, their design document, and the `design/tech` files whose `Where` names them |
| `touches` | Front matter, story and tasks | 90 of 126 | Paths, usually coarse (`flai/cmd`, `flaiover/src`) |
| Links and IDs in the body | Goal, criteria, notes | 52 name an ADR, 55 a `design/system` path | The exact documents |
| Parent epic | Front matter | all | The epic's own tags, touches, and links |
| Text | Title and goal | all | Anything, by matching words |

The documents link to each other too: `design/system` files link 37 of the 47 ADRs, and an ADR links what it supersedes and refines.

### A replay against the archive

For each archived story, which of the ADRs that existed when it was created does its body name, and would a selection have reached them? 26 stories named 44 such ADRs.

| Selection | ADRs reached | Recall |
|-----------|--------------|--------|
| Tags → the project's design document → every ADR it links | 34 | 77% |
| Lexical ranking (BM25) of ADRs against title and goal, top 5 | 35 | 80% |
| Same, top 10 | 38 | 86% |
| Links from tags, plus lexical top 5 | 41 | 93% |

Read it with care. The sample is small; today's design documents contain links added after some of these stories; and a story naming an ADR is a proxy for needing it, not proof. It is still enough to say two things. Neither the link graph nor word matching is enough alone, and together they miss little. And the tag walk is not selective: `flai-cli.md` links 27 ADRs, so selecting by component alone loads half of them. Precision has to come from sections, not whole documents.

## How others choose

| | Mechanism | How it works | Examples | Fit for flai |
|-|-----------|--------------|----------|--------------|
| A | Always on | A file loaded into every session | `CLAUDE.md`, a root `AGENTS.md`, `.github/copilot-instructions.md`, Cursor Always Apply, Windsurf Always On, Kiro `inclusion: always` | What `flai prime` does now. Right for the few rules every story needs. |
| B | Scoped by path | A rule declares the paths it governs and loads when the agent reads or edits a matching file | Claude Code `.claude/rules` with `paths:` and subdirectory `CLAUDE.md`, nested `AGENTS.md` (the nearest wins), Copilot `applyTo`, Cursor Apply to Specific Files, Windsurf Glob, Kiro `fileMatch` | Excellent. `touches` is the declared path set, known before the agent starts. |
| C | Described, loaded on demand | Only a name and a one-line description are in context; the body is read when the agent judges it relevant | Agent Skills ("progressive disclosure", about 100 tokens a skill), Cursor Apply Intelligently, Windsurf Model Decision, Kiro `auto` | Good as the fallback for everything not selected. flai has `flai doc show` and the MCP `doc_get`. |
| D | Manual | Loaded when a person or the agent names it | Cursor Apply Manually, Windsurf Manual, Kiro `manual` | The story's own links already do this. |
| E | Lexical retrieval | Rank chunks by term statistics (BM25) against the task | Anthropic's contextual retrieval pairs it with embeddings: embeddings alone cut failed retrievals by 35%, adding BM25 by 49% | Good. flai has BM25 in `flai/internal/search`. Deterministic and offline. |
| F | Embedding retrieval | Rank chunks by vector similarity | Most RAG systems | Poor fit: a model and a dependency, results that move with the model, a store to keep. The replay leaves little for it to add. |
| G | Structural map | A ranked outline of the repository fit to a budget | Aider's repository map: tree-sitter symbols ranked by a personalised PageRank toward the files in the chat, 1,000 tokens by default | Good for excerpts: an outline of a long document's headings lets the agent ask for the section it needs. |
| H | Just in time | Keep light identifiers (paths, queries) in context and fetch at run time with tools | Anthropic's context engineering guidance | The principle behind C and G. |
| I | Learned from history | Documents read or changed together with paths in past work | Co-change mining (ROSE) | Later: suggestions from the archive once selection has run for a while. |

Path scoping in these tools fires when the agent opens a file, so the first turns run without the rule. flai knows the story's `touches` before the agent starts, so it can select up front.

### What the evidence says

- Context is a budget. Models use information at the start and end of a long context better than in the middle (Liu et al., TACL 2024), and performance falls as input grows even on simple tasks (Chroma, 18 models, 2025).
- Instruction files are not free. Gloaguen et al. (arXiv 2602.11988) found repository context files did not generally raise task success and raised inference cost by over 20%; developer-written files gained 2.4 points, not significant, and repository overviews did not help. Lulla et al. (arXiv 2601.20404) found an `AGENTS.md` associated with 29% lower median runtime and 17% fewer output tokens at comparable completion. McMillan (arXiv 2605.10039, 1,650 Claude Code sessions) found file size, position, structure, and conflicts had no measurable effect on compliance; compliance fell with the amount of work done in the session.
- Read together: what helps is specific, relevant instruction; generic overviews cost tokens without improving results. That argues for selecting, not for loading more.

Every tool that does this well combines a small always-on core, scoping by path, and on-demand reading for the rest. None of them relies on retrieval alone for rules, because a rule that is missed is a rule that is broken.

## Candidate designs

### 1. A story's context pack: core, scoped, linked, ranked, and a catalog (recommended)

`flai prime --story S-nnnn` assembles, in order and within a budget:

1. **Core.** The conventions that apply to every story, in full. A convention says whether it is core or scoped.
2. **Scoped.** Conventions, `design/tech` files, and design sections whose declared scope overlaps the story's claim: its `touches`, its open tasks' `touches`, and its tags read as manifest project paths (the same claim ADR-0046 holds). The overlap test is the prefix test flai already has.
3. **Linked.** Every document or ADR the story, its parent epic, and its tasks name, followed one step: the ADRs a selected section links, the ADRs a selected ADR refines. Superseded ADRs are replaced by what supersedes them.
4. **Ranked.** The top sections of the remaining design and ADRs by BM25 against the story's title, goal, and criteria, to fill the budget.
5. **Catalog.** One line per document not loaded, path and title, and the heading outline of any document loaded only in part, so the agent reads the rest with `flai doc show` or `doc_get` when it needs it.

Every item carries its reason (`core`, `scope: flai/cmd`, `linked from S-0125`, `rank 0.82`), in the text output and in `--json`, so the designer can see why an agent knew what it knew. Long documents are cut at `##` headings, and a section over a size limit at its paragraphs and table rows, each chunk carrying its heading path. The harness prompt and `CLAUDE.md` change from `flai prime --cat` to `flai prime --story`; plain `flai prime` keeps its current output. An MCP tool returns the same pack.

Cheap: Go, the search package flai has, front matter. Explainable. Deterministic for a given repository and story. Its weakness is declared scope that is wrong or missing; the catalog is the safety net, and `flai check` can warn on a document with no scope.

### 2. Core plus catalog only

Load the core conventions and a catalog of everything else with one-line descriptions; the agent reads what it judges relevant. The pattern of Agent Skills. Simplest, and no scope to maintain. It spends turns on every story re-deciding what to read, and it depends on the agent reading a rule it does not know it is breaking.

### 3. Retrieval only

No scope metadata: rank every convention section, ADR, and design section against the story by BM25 (or embeddings) and load the top within a budget. No upkeep, but the replay shows a quarter of needed ADRs missed at top 5, rules become probabilistic, and the result changes with the story's wording.

### 4. A context list on the story

The designer or the refining agent writes `context:` on the story, and flai loads exactly that. Precise and transparent, and a burden at refinement that will be skipped. Design 1 already loads what the story links, which is this without a new field.

## Open choices for the designer

- Where the scope of an ADR lives, given accepted ADRs are immutable: derived from the design sections that link it (no new field), or an `applies_to:` field that may be added to an accepted ADR like `superseded_by`.
- Which conventions are core. Proposed scoped: `logging.md`, `telemetry.md`, `code-quality.md`, and the open-issues table filtered to issues whose instances name the claim's paths.
- The default budget, and what happens when core and scoped alone exceed it.
- Whether the harness switches to the pack at once or after a replay test shows it reaches what archived stories needed.

## Sources

- Claude Code [memory and rules](https://code.claude.com/docs/en/memory); Anthropic [Agent Skills](https://platform.claude.com/docs/en/agents-and-tools/agent-skills/overview)
- Cursor [rules](https://cursor.com/docs/context/rules); GitHub Copilot [repository instructions](https://docs.github.com/en/copilot/how-tos/configure-custom-instructions/add-repository-instructions); Windsurf, now Devin Desktop, [rules and memories](https://docs.devin.ai/desktop/cascade/memories); Kiro [steering](https://kiro.dev/docs/steering/); [AGENTS.md](https://agents.md/)
- Aider [repository map](https://aider.chat/docs/repomap.html) and [its design](https://aider.chat/2023/10/22/repomap.html)
- Anthropic, [Effective context engineering for AI agents](https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents) (2025) and [Contextual Retrieval](https://www.anthropic.com/news/contextual-retrieval) (2024)
- Liu et al., [Lost in the Middle](https://arxiv.org/abs/2307.03172), TACL 2024; Chroma, [Context Rot](https://www.trychroma.com/research/context-rot) (2025)
- Preprints: Gloaguen et al., [Evaluating AGENTS.md](https://arxiv.org/abs/2602.11988); Lulla et al., [AGENTS.md and agent efficiency](https://arxiv.org/abs/2601.20404); McMillan, [instruction adherence in configuration files](https://arxiv.org/abs/2605.10039)
- Co-change: [Zimmermann et al., ROSE](https://thomas-zimmermann.com/publications/files/zimmermann-tse-2005.pdf)

The 2026 preprints are not peer reviewed and disagree on cost; only their direction is relied on here.

## Decision

[ADR-0047](../adrs/0047-an-agent-is-primed-with-what-its-story-s-topics-claim-and-links-select.md), 2026-09-26. On TH-0020 the designer chose design 1 with one change: conventions are selected section by section, by `topics` on the file and on headings, a name chosen so as not to overload `tags`, which decide release components. On TH-0021:

- `topics` may be set on an accepted ADR, with `flai adr topics` (not derived from the documents that link it).
- Conventions, `design/system`, and `design/tech` files carry `topics`; `[all]` is core. A convention without `topics` is `[all]`; a design or tech file without it is selected only by links or ranking.
- Every convention starts as `[all]`; the designer narrows them afterwards.
- No budget: everything selected is loaded; ranking adds a fixed five ADRs and five design sections.
- The harness prompt, `CLAUDE.md`, the template, and a new MCP `prime` tool switch to `flai prime --story` as soon as it exists.

A story's topics are its own and its epic's `topics`, plus the name, tags, and kind of the sub-projects its tags or claim reach, plus `code` when one of them is not the template.

The stories under E-0010 that build it, in order: S-0134 (topics on documents, `flai adr topics`, the check, every convention at `[all]`), S-0135 (topics on stories and epics, and a story's derived topics), S-0136 (`flai prime --story` filters conventions), S-0137 (design, tech, ADRs by topic, links, ranking, and the catalog), S-0138 (the harness, `CLAUDE.md`, the template, and an MCP `prime` tool switch to it).

## As built

S-0136 and S-0137 built the pack in `flai/internal/context`, printed by `flai prime --story` ([flai-cli.md](flai-cli.md)). Choices ADR-0047 left open:

- Sections are cut at every heading. A section chosen by topics or a `#fragment` link includes the sections below it. A ranked design section is one heading down to the next heading of any level. An ADR always loads whole.
- Links are markdown links, a document's repository path written out, and `ADR-nnnn` IDs. A link that does not resolve from where the item is now is matched by its tail, so an archived item's links still work.
- The one step is followed from every selected section, those chosen by topics included, because that is what reaches the decisions (below).
- A superseded ADR is replaced wherever it is chosen, and superseded ADRs are not ranked. The catalog marks them.
- Ranking indexes each unchosen section as one `flai/internal/search` document and drops common English words from the query. An ADR ranks by its best section.

The replay on 2026-09-29 (S-0137 notes) re-ran the archive with today's documents. 56 archived stories named 93 ADRs that existed when each was created. The counts leave out the story's own links:

| Selection | ADRs reached |
|-----------|--------------|
| Topics alone (no ADR carries topics yet) | 0 |
| Topics, then one step from the selected sections | 91 |
| The above, then ranking | 93 |
| Topics and ranking, no step | 68 |
| Ranking alone, top 5 | 47 |

A cli story's pack was about 500 KB: 22 design and tech files by topics, about 30 ADRs by links, and 10 ranked items. `flai prime --cat` is 56 KB. The bulk is whole-file topics (`[all]` on seven `design/system` files, `cli` on `flai-cli.md`) and the ADRs `flai-cli.md § Commands` links. Heading topics on those files are the remedy ADR-0047 names. TH-0029 and TH-0030 asked the designer about it; [ADR-0049](../adrs/0049-a-story-s-context-pack-fits-a-size-budget-what-the-story-names-loads-whole-what.md) answers with a budget and briefs, and S-0148 switched agents to the pack once S-0146 and S-0147 built them.

Since S-0148, with ADR-0049 built, the harness prompt, the MCP servers' instructions, `CLAUDE.md`, and `session-start.md` tell an agent with a story to prime with `flai prime --story <id>` or the MCP `prime`, and one without a story to prime with `flai prime --cat` ([conventions.md](conventions.md#priming)). The step [What an agent loads today](#what-an-agent-loads-today) measured is replaced: the pack instead of every convention, then what the agent fetches. The fetch is the agent's to choose, so every one of them carries the same rule: a brief is not the document, and when one bears on the story the agent reads the section that does, or the whole document, with `doc_get` and its heading before relying on it or changing what it describes. Packs of code stories stay over the 80 KB budget until the conventions' topics narrow (TH-0032); S-0148's own was 116 KB, over by what it names.

[agent-memory.md](agent-memory.md) (S-0426) measures the BM25 ranking that the pack's ranked step and `doc_search` share against 25 questions with known answers, beside SQLite FTS5 and embeddings fused by reciprocal rank, and [recommends](agent-memory.md#recommendation) how flai's search and the pack should change.

## Fitting the pack to a budget

S-0145 (2026-09-29) measured the S-0138 pack at 541 KB, about 135k tokens, against the 25k-token cap on an MCP tool result, and surveyed twelve ways of feeding an agent less: heading topics, a budget, BM25 and embedding retrieval, on-demand MCP tools, harness hooks, a memory layer, model-written digests, a scout sub-agent, prompt caching, a `context:` list, and splitting the long documents. The breakdown, the estimates, the comparison, and the recommendation are the proposed [ADR-0049](../adrs/0049-a-story-s-context-pack-fits-a-size-budget-what-the-story-names-loads-whole-what.md): a size budget, whole bodies only for what the story names, briefs (title, first paragraph, outline; an ADR's decision sentence) for what topics and links select, ranked sections to fill the budget, and `doc_search` plus a `heading` on `doc_get` so the agent fetches a section when it needs it. Estimated at about 80 KB for S-0138 with today's conventions. It supersedes ADR-0047's no-budget choice if accepted; the rest of ADR-0047 stands.

### As built, with a budget

S-0146 built ADR-0049's budget, briefs, and ranked fill in `flai/internal/context` ([flai-cli.md](flai-cli.md)). Choices ADR-0049 left open:

- The budget counts everything `flai prime --story` prints, the header included. A project sets it as `prime.budget` in `system-flow.yaml`, because a pack is the same for every agent on the project; `--budget` overrides it for one run.
- Briefs are never cut (TH-0032, the designer's choice). When the conventions, what is named, and the briefs exceed the budget, the header says which part took it over (`exceeded`: `conventions`, `named`, or `briefs`) and nothing is ranked. Since S-0563 this holds when the conventions alone take the pack over too ([ADR-0241](../adrs/0241-a-pack-whose-conventions-alone-exceed-its-budget-still-loads-what-is-named-and.md), TH-0805). Until then such a pack was the conventions and a catalog, a cliff that the open-issues table, at about 250 bytes per issue, moved: the orchestrator's general pack lost all 138 briefs a few KB of conventions or issues past it (I-0250). The pack tells the agent that a brief is not the document, and to read one whole when it bears on the story.
- Design briefs print under one `briefs` heading, ADR briefs one line each under `decisions`, each with its first reason and a count of the others. In the JSON a brief keeps that count, in `more`, and a loaded item keeps the list, in `also` (I-0261).
- The one step also reaches an ADR that refines a named or briefed one. A decision sentence of under five words, a bold lead-in, takes the next sentence with it.
- The ranked step tries every section that matches in rank order, not five and five, and keeps each that fits; an ADR whole first, then its best section.

Measured on 2026-09-29 on the S-0146 branch, with every convention still `[all]`:

| Story | Pack | Conventions and issues | Named | Briefs | Over by |
|-------|------|------------------------|-------|--------|---------|
| S-0138 | 125 KB | 57 KB | 36 KB: ADR-0047, ADR-0049, `conventions.md` | 55, 14 KB of text | named |
| S-0141 | 160 KB | 57 KB | 72 KB: `flaiover-dashboard.md` | 49 | named |
| S-0146 | 207 KB | 57 KB | 120 KB: ADR-0049, `agent-context.md`, `flai-cli.md` | 53 | named |

ADR-0049's estimate of 80 KB for S-0138 missed the 9 KB open-issues table and the header, and S-0138 was re-scoped after it to name 36 KB instead of 9 KB. The conventions and issues are more than half the budget before anything else. What takes packs furthest over is what stories and tasks name: a task that writes out `design/system/flai-cli.md` as a file to update loads all 86 KB of it. TH-0032 proposes briefing a path written out in plain text, keeping links and ADR IDs whole.

### Paths written out

[ADR-0050](../adrs/0050-a-document-a-story-names-only-by-its-path-written-out-is-briefed-when-it-is.md) (S-0149) refines ADR-0049's named step. A document the story, its epic, or its tasks name only by its repository path written out is briefed when the file is larger than an eighth of the budget (10 KB at 80 KB), and loads whole at or under it. A markdown link or an ADR ID to the same document still loads it whole, and a `#fragment` link still loads its section; the brief then outlines the rest with that section marked loaded. The brief's reason is `named in <ID>`, and the pack tells the agent that the story named the document, that it is briefed for its size, and that the agent reads it, or the sections it will change, before relying on it or changing it. A link is a reading instruction; a path is a pointer to where the work lands.

Measured on 2026-09-29 on the S-0149 branch against the flai before it, same documents, same 80 KB budget:

| Story | Pack before | Pack after | Named before | Named after | Briefed for size |
|-------|-------------|------------|--------------|-------------|------------------|
| S-0138 | 123 KB | 113 KB | 35 KB | 24 KB | `conventions.md` |
| S-0141 | 156 KB | 87 KB | 70 KB | 0 KB | `flaiover-dashboard.md` |
| S-0146 | 230 KB | 113 KB | 143 KB | 24 KB | `agent-context.md`, `conventions.md`, `flai-cli.md` |
| S-0147 | 188 KB | 102 KB | 101 KB | 15 KB | `flai-cli.md` |

What is left named is ADRs by ID (ADR-0047 9 KB, ADR-0049 15 KB), which ADR-0050 keeps whole. Every pack is still over the budget, now by the briefs or by those ADRs, because the conventions and open issues take 57 KB of the 80 KB; narrowing the conventions' topics is still the remedy.

### The design system

[ADR-0152](../adrs/0152-agents-build-ui-from-a-tailwind-v4-stylesheet-flai-generates-from-the-tokens.md) (S-0386) adds a step after the named one, before topics: the design system, for a story the guidance's front-matter `topics` reach (`all`, or a topic the story has). Those `topics` are the only record of which stories a design system reaches; `flai design init --project` writes sub-projects into them. The step loads two files whole, as if the story named them, with the reason `design system: topics <the guidance's topics that matched>`:

- The guidance, at the path the manifest gives (`design/system/design-system.md` by default).
- The token file, at the manifest's `design.tokens`, read as raw JSON text. It is the one file in a pack that is not markdown, and it is never ranked.

Each file larger than an eighth of the budget is briefed instead, as ADR-0050 briefs a path written out. The line under the brief says the design system reaches the story and to read it whole before building or changing UI. The token file's brief has no outline: it says the file is JSON that `doc_get` cannot read, and to read the file or run `flai design show --json`. A document the story links already is not loaded twice; the reason is listed on it. A sub-agent's pack briefs both files. A strategic pack does not get the design system. Without a token file the step gives the guidance alone. A project without a guidance document has no design system, and its packs are as before.

The convention `design-system.md` (`roles: [story, verify]`) goes with the step. It is in a story's pack, or a verifier's, only when the design system reaches the story: the project has a guidance document and its `topics` reach the story's. `flai prime`, `--cat`, and `--json` without a story leave it out when the project has no guidance document, and give it otherwise.

### The digest

The digest ([ADR-0191](../adrs/0191-the-digest-is-one-markdown-file-per-entry-under-the-design-folder-s-digest.md)) holds one entry per fact a past story learned, under `design/digest/`. [ADR-0194](../adrs/0194-a-story-s-pack-loads-the-digest-entries-its-topics-or-claim-select-ranked.md) (S-0430) gives the entries to the agents that need them, so an agent does not ask the operator again what a past story settled. It is built in `flai/internal/context/digest.go`.

A story's pack gains a step after the briefs and before the ranked sections:

- **What it selects.** An `active` or `compacted` entry that shares a topic other than `all` with the story, or whose paths meet the story's claim: the story's touches and its tasks', each path equal to the entry's, a folder holding it, or held by it. An `absorbed` entry never loads: the document its `absorbed_by` names says it now.
- **How it ranks.** By BM25 over each entry's title and body, against the story's title, goal, and criteria, the query the ranked step uses. An entry whose paths meet the claim ranks before one its topics alone select; within each, by score, then the newest first. An entry with no word in common with the query loads only when its paths meet the claim.
- **How much it takes.** Entries load in rank order while the digest's items and its heading stay within an eighth of the budget, 10 KB of 80 KB, and, on a pack within its budget before the step, the pack within the budget. One that does not fit is skipped and the next is tried. The share is a constant beside `DefaultBudget`, not a manifest key.
- **Over the budget.** When the pack is over its budget before the step, as `Exceeded` says, the step still loads its entries within its eighth, as every brief is kept on a pack over its budget (TH-0032); the ranked step loads nothing then. The operator chose this on TH-0624, since every pack here was over its budget before the step. A pack within its budget never goes over it because of the step.
- **How an entry loads.** Each is an item with `step: digest`, its ID `D-nnnn`, its path, title, size, and reason: `path: <the claimed path it meets>` or `topics: <the topics it shares>`, then `rank n`, and `; compacted` for a compacted entry. An active entry loads its title and body. A compacted entry loads as a one-line brief, since compaction left it no body. In text the entries print under a `digest` heading, which says they are what past stories decided and the operator answered, not the design: an agent that relies on one cites its `D-nnnn` in its narrative or thread, checks it against the design before changing what it describes, and asks the operator only what no entry answers.

A sub-agent's pack selects and ranks entries as the story's does and loads each as a one-line brief, after the design and ADR briefs, while the budget has room; those left out are counted with the briefs.

The orchestrator's pack, `flai prime --role orchestrate`, takes the `active` and `compacted` entries of kind `answer` or `recommendation`. It ranks them against each thread awaiting the operator ([ADR-0181](../adrs/0181-a-thread-awaits-an-agent-only-when-the-agent-takes-part-in-it-or-it-is-on-the.md)), by the thread's title and first entry, and takes each thread's best entry not yet taken, round by round, threads in ID order, within the same eighth of the budget. An entry with no word in common with a thread is not taken for it. The reason is `thread TH-nnnn; rank n`. With no thread awaiting the operator the step loads nothing. An entry's path is a valid `source` on `thread_reply`, so the orchestrator cites the answer the operator gave last time. A pack primed for the orchestrator's reasons ranks the same entries against the reasons' threads instead ([Primed for the orchestrator's reasons](#primed-for-the-orchestrators-reasons)). The planner's and the analyzer's packs take no digest step; they find entries with `doc_search`.

#### Measured

On this repository on 2026-10-23, after S-0429's seed (383 entries), with this branch's flai against main's, which has no digest step:

| Pack | Budget | Over budget before the step on | Without the step | With it | Digest entries, bytes |
|------|--------|--------------------------------|------------------|---------|-----------------------|
| S-0429 | 80 KB | conventions | 145,662 | 155,695 | 6, 7,793 |
| S-0400 | 80 KB | conventions | 145,866 | 156,190 | 6, 8,122 |
| S-0350 | 80 KB | conventions | 145,499 | 155,717 | 6, 7,960 |
| S-0429 | 240 KB | briefs | 311,719 | 342,430 | 18, 25,273 |
| S-0400 | 240 KB | briefs | 325,501 | 356,497 | 16, 26,157 |
| S-0350 | 240 KB | briefs | 349,203 | 380,136 | 19, 25,217 |
| orchestrator | 80 KB | briefs | 143,981 | 154,346 | 5 |
| orchestrator | 240 KB | nothing | 143,982 | 174,866 | 16 |

- Every pack grew by at most its eighth, the digest heading included: 10,240 bytes at 80 KB, 30,720 at 240 KB. The orchestrator's pack at 240 KB was within its budget before the step and stayed within it. No pack went over its budget because of the step alone.
- Every story pack was over its budget before the step, from its conventions at 80 KB and from its briefs at 240 KB. Under the first rule of ADR-0194, which loaded nothing on such a pack, none of them would have carried an entry. That is why TH-0624 chose to load the digest within its share whatever `Exceeded` says.
- Each story's first entries are those whose paths meet its claim, such as `path: docs/users/flai.md; rank 1` for S-0429.
- A sub-agent's pack carries no entry here: the explorer's pack for S-0429 fills its 40 KB with design briefs first, and 572 briefs are left out, entries among them. Its entries come after the briefs, as ADR-0194 says.

### Delivered in parts

ADR-0049 chose 80 KB so that the pack would fit an MCP tool result. It does not: Claude Code saves any tool result over 50,000 characters to a file, and I-0068 records eight stories whose `prime` result it saved, measured on 2026-10-06 at 161 to 198 KB of JSON. The conventions alone encode to 71 KB for a story's agent, and they are never cut, so no budget brings a story's pack under one result.

[ADR-0104](../adrs/0104-the-mcp-prime-tool-returns-a-context-pack-in-parts-of-at-most-40-000-bytes-of.md) (S-0261) refines ADR-0049: the MCP `prime` tool returns the pack in parts of at most 40,000 bytes of JSON each (`context.PartLimit`), and the agent reads every part, calling `prime` again with `part` 2, 3, and on up to `parts`. The pack's content, budget, and order are unchanged, and every brief is still printed (TH-0032). Part 1 carries the header, then conventions and items in the pack's order while they fit; each later part carries the story, its number, and the next ones; the catalog is in the last part. A convention or item too large for any part is split at line boundaries into chunks. `flai prime --part N` prints the same part. The budget still bounds the pack's text, not one result, and a briefed or catalogued document is still read with `doc_get` and its heading.

Later parts never repeat the topic sources: since T-0987 each part after the first carries an empty `topics` list. [I-0261](../issues/I-0261-a-story-s-prime-pack-came-in-22-parts-most-of-each-part-the-same-topic-sources.md)'s first instance took part 1's list for one that every part repeats. What made the packs large was that every brief loads on a pack over its budget ([ADR-0241](../adrs/0241-a-pack-whose-conventions-alone-exceed-its-budget-still-loads-what-is-named-and.md)), that a brief's JSON listed all its other reasons, and that a topic held one claim source per touches entry. S-0699 changed the last two, and left the first as the operator chose on TH-1023:

- T-2992: a topic holds one claim source per item and sub-project, its `paths` counting the touches entries no earlier item reached, and its `via` naming the first.
- T-3111: a brief's JSON carries the count of its other reasons in `more`, in place of the `also` list. A loaded item keeps its list.

`flai prime --story --json` with the 80 KB budget, measured on 2026-11-11 with flai built from main and from S-0699's branch, in bytes of JSON:

| Story | flai | Pack | Parts | Topics | Sources | Conventions | Named | Briefs | Briefs' `also` |
|-------|------|------|-------|--------|---------|-------------|-------|--------|----------------|
| S-0425 | main | 856,274 | 24 | 12,324 | 136 | 108,655 | 364,638 | 353,393 | 138,700 |
| S-0425 | S-0699 | 707,610 | 21 | 1,794 | 25 | 108,655 | 364,638 | 215,259 | 0 |
| S-0586 | main | 564,959 | 16 | 12,549 | 130 | 108,655 | 73,884 | 352,674 | 136,003 |
| S-0586 | S-0699 | 418,540 | 13 | 1,557 | 19 | 108,655 | 73,884 | 217,247 | 0 |

Each pack is about 147 KB and three parts smaller. About 300 briefs, at about 730 bytes each, are still half of S-0586's pack; S-0425's is larger for the documents it names. Narrower topics, or fewer briefs on a pack over its budget, are what would shrink it further; the second reverses ADR-0241.

## Sub-agents

An agent `flai serve` starts with `claude-code` worked its whole story in one context: every search, test log, and file it read stayed there and was read again from the cache on every later turn. S-0118's run cost 5.18 US dollars with 10.5M cache-read tokens for one Explore sub-agent it spawned on its own. [ADR-0059](../adrs/0059-a-story-s-agent-hands-search-test-runs-and-verification-to-an-explorer-and-a.md) (S-0175) makes sub-agents deliberate: the story's agent hands noisy work and pre-review verification to an explorer and a verifier that can only read, primed for their role, and keeps decisions, edits, and the designer to itself. ADR-0049 rejected a scout that reads more than the agent; these read less. S-0176 tries a third kind, a task sub-agent that works one task of a layer of the story's plan and edits only what that task touches; the story's agent still reviews and commits its work, moves the task, and asks the designer, and the guard still refuses it flai writes and git writes (`delegation.md`).

| Role | Does | Tools | Primes with |
|------|------|-------|-------------|
| `explore` | Searches and reads code, design, and logs; returns what it found, with paths and lines | `Read`, `Grep`, `Glob`; flai's `prime`, `doc_get`, `doc_search`, `item_get`, `thread_get`, `board`, `who_touches` | `prime --role explore` |
| `verify` | Reads the diff, runs the tests, lint, and `flai check`; returns what fails against the criteria and the conventions | The explorer's, and `Bash` to run them | `prime --role verify` |
| none | The cold reader: is given one text the story's agent wrote for the operator, and nothing else, and says what it understood and what it could not follow | `Read`, which it is told not to use | Nothing |

As built since S-0270, [ADR-0110](../adrs/0110-a-story-s-agent-runs-the-close-out-which-runs-flai-verify-itself-before-review.md) refines ADR-0059's hand-off: the verifier no longer runs the suite, the lint, `flai check`, or the close-out before review. The story's agent runs the close-out itself; the close-out runs `flai verify S-nnnn --record-issues`, and the agent reads its last line and the failing step's findings and fixes them. The verifier reviews the diff against the acceptance criteria and the conventions, and never runs the suite. It reads the run's result with `flai verify S-nnnn --last` only when its prompt says the run has ended. [ADR-0405](../adrs/0405-before-every-move-to-review-a-story-s-agent-has-its-verifier-review-the-diff-at.md) has the verifier review every story before each move to review, naming for each criterion the files that meet it or what is missing; the agent unticks each criterion it finds unmet. [ADR-0416](../adrs/0416-a-story-s-agent-has-its-verifier-review-the-diff-while-the-first-close-out-runs.md) has the first review run beside the first close-out, and bounds the review of a fix (below). Under `accept_reviews` the orchestrator reads or runs `flai verify` at the branch's head and hands its verifier the result. The table and the measurements below describe the verifier as ADR-0059 built it.

The reviews and the close-outs run in this order ([ADR-0416](../adrs/0416-a-story-s-agent-has-its-verifier-review-the-diff-while-the-first-close-out-runs.md); [workflow.md](workflow.md#definition-of-done-story) has it in the definition of done):

- **The first review.** The story's agent commits everything, syncs, and asks flai serve for the close-out. It then hands one fresh verifier the diff `main...<commit>`, at the commit it asked at, and each criterion.
- **A fixed commit.** The close-out may rebase the branch and commit while the verifier reads. So the verifier reads `git diff main...<commit>`, and a file with `git show <commit>:<path>` once the worktree's head is another commit. It leaves the close-out's result out of its verdict.
- **The wait.** The verifier runs in the foreground, and the agent then holds `wait_for_events` for `verified` ([Waiting for a sub-agent](#waiting-for-a-sub-agent)).
- **No edit meanwhile.** The agent edits nothing in the worktree until `verified`, even when the review is back: the close-out would commit the edit and record its pass over it. Then it fixes what both found in one commit.
- **The review of a fix.** The agent asks for the close-out again and, while it runs, hands a fresh verifier the reviewed commit, the new one, and the fix's diff between them. It adds each criterion found unmet, each other finding, the close-out's among them, and each criterion found met whose named files the fix changed. The verifier answers for each whether it is now met or settled, and names anything the fix broke.
- **The whole diff again.** It is reviewed again only when the fix changed a file that no finding named or asked for. The files flai writes itself do not count.
- **A stop the branch did not cause.** The agent asks for the close-out again, and for no review.
- **The move to review.** It needs a close-out passed at the branch's head, every criterion found met by a review or waived, and reviews that together cover the branch's own change at the head. The agent ticks each criterion again at the head with the files the review that found it met named.
- **Without flai serve.** The agent runs the close-out itself, launched in one message with the verifier where the harness runs them at once, and one after the other where it does not.
- **Without a verifier.** The agent reviews the diff itself while the close-out runs, and a fix in the same way.

The cold reader is a sub-agent of a different kind ([ADR-0439](../adrs/0439-before-the-operator-sees-a-text-a-story-s-agent-wrote-for-them-a-cold-reader.md), S-1115). The other two exist to keep reading out of the story's agent's context. This one exists because the agent knows the work, and so cannot see what its text leaves out for an operator who does not. It does not prime, since a pack would give it the context whose absence it is there to show. Its definition names one tool, `Read`, and tells it not to use it, because `flai guard` counts a definition with no `tools` line as one that has every tool.

The reader is not wholly cold. Claude Code gives a sub-agent the repository's `CLAUDE.md`, and S-1115's reader named memory notes and a git status as well, with the branch's name and its last commits' subjects. So it will miss some of what a stranger would stumble on. The definition tells it to answer from the text alone.

S-1115 ran the step on its own report (T-4801). The reader got right what was done, what was true, and what to do. It listed seven terms or names it could not follow, such as which story the report was about, and said that the report left out what follows if the operator wants no cold read at all. The read took 24,075 tokens and 6.9 seconds, by the launch's own result. flai's usage record had no cost for it while the story ran.

The template ships them as `.claude/agents/explorer.md`, `verifier.md`, and `cold-reader.md`. Their `tools` is an allowlist, so none has `item_move`, `item_edit`, `item_new`, `inbox`, `wait_for_work`, `wait_for_events`, `thread_open`, `thread_reply`, or `thread_resolve`, nor `Edit` or `Write`.

Each names a model cheaper than the story's agent's (S-0189), because none decides anything. The cold reader runs `sonnet`, since `haiku` misread the reports it was tried on, and no role of `agent.roles` reaches it: its model is its definition's. The explorer runs `haiku`, which is enough to find and read and quote paths and lines, and the verifier runs `sonnet`, because it judges a diff against the criteria and the conventions, and the defects it finds before review are what delegation buys (§ Measured). All are the harness's aliases rather than model IDs, so a project made from the template follows the harness's current model of each class without an edit. A project that wants another sets `model` in the definition; `inherit` runs a sub-agent on the story's agent's. A story or the project's default can name one per role too, without touching the definitions: the agent's `roles` map `explore` and `verify` to a harness, model, and config of their own (S-0189, [ADR-0065](../adrs/0065-a-story-s-agent-carries-a-model-per-sub-agent-role-and-claude-code-runs-each.md)). `flai serve` starts `claude-code` with `--agents` built from the project's definition of each such role, with the role's model over the definition's. A role on another harness, or with config, is refused, because a sub-agent runs in the story's own session. The `command` harness gets the roles as `FLAI_AGENT_ROLES`. Because the verifier runs a different model, the corrections it finds are the story's agent's to make. It makes them itself, never through a sub-agent, as `delegation.md` and the prompt say. The guard refuses any sub-agent the git and flai commands that would make or record a correction (`TestASubAgentCannotMakeTheCorrectionsItFinds`). It does not refuse a shell command that writes a file, such as `sed -i` or a redirection. The verifier has no `Edit` or `Write`, and its definition forbids those commands, but nothing stops a careless one (I-0052).

The verifier's `Bash` could still run `flai move` or `git commit`, and the built-in sub-agents have every flai tool. [ADR-0060](../adrs/0060-a-claude-code-pretooluse-hook-flai-guard-refuses-any-sub-agent-s-call-that.md) closes that: the template's `.claude/settings.json` runs `flai guard` as a `PreToolUse` hook before `Bash` and every flai MCP tool, and it refuses any sub-agent's flai MCP write or inbox call, flai command that writes, and git command that changes the worktree, the index, branches, or history, with exit 2 and the reason. The story's agent's calls carry no `agent_id` and pass. Before review a verifier sub-agent fed the guard command lines that got past its first form, which trusted the first word: an assignment with a path in it, `env -i`, `sudo -u`, `timeout`, `xargs`, `find -exec`, `bash -lc`. The guard now looks at every word and keys on `agent_id`, since a session started with `--agent` may carry an `agent_type` of its own; a refinement of ADR-0060, not a reversal. Since S-0246 it reads a heredoc's body as the input it is, not as commands, unless a shell on its line runs it (`bash <<EOF`, `cat <<EOF | sh`): six task sub-agents had a heredoc refused because its text, a Go comment or a script's words, named a flai write (I-0058). Since S-0287 it lets a sub-agent write an ADR, a document like the code and design it edits, with `flai adr new`, `topics`, and `accept`, or `adr_new`, and refuses it only the commit: `--commit` or `--autocommit` in any form, or `adr_new`'s `commit`, since a commit writes history and widens the story's touches ([ADR-0127](../adrs/0127-flai-guard-lets-a-story-s-sub-agent-write-an-adr-with-flai-adr-new-topics-and.md)). Task sub-agents refused every `flai adr` command had copied `internal/adr` by hand or guessed an ADR's number ([I-0062](../issues/I-0062-flai-guard-lets-a-task-sub-agent-run-flai-adr-new-but-refuses-flai-adr-topics.md)); the story's agent reviews and commits what they wrote with the task. Since S-0919 it reads a line as the shell would run it in five more places: a substitution inside double quotes, a backslash, a variable the line assigns, a script piped, redirected, or named to a shell, and `-h` given as a flag's value ([ADR-0361](../adrs/0361-flai-guard-reads-a-command-substitution-inside-double-quotes-removes-a.md), [I-0442](../issues/I-0442-flai-guard-s-reading-of-a-shell-line-passes-a-refused-command-inside-a-double.md)). Under a role's rules it refuses a program or a script it still cannot read and asks for it written out, so the residual ADR-0060 named narrows to a script written and run by a program the guard does not know, such as a make target, and a command a running script builds. Since S-1087 a read-only sub-agent and a strategic role are held to their write rule in the code a command runs too, as `python3 -c` or a script file, in what programs such as `curl -o` and `tar -x` write, and through a link under the temporary folder ([ADR-0414](../adrs/0414-flai-guard-judges-the-files-that-code-a-program-and-a-link-under-the-temporary.md), [I-0479](../issues/I-0479-flai-guard-s-reading-of-a-role-s-shell-line-knows-no-interpreter-that-writes.md)); [strategic-agents.md](strategic-agents.md) lists what still gets past it. This repository runs it as `scripts/flai.sh guard`.

### What the harness does, measured

A probe on 2026-10-01 with Claude Code 2.1.286, started as `flai serve` starts it (`claude -p`, flai's `--mcp-config`, `--strict-mcp-config`, `acceptEdits`, `--allowedTools Bash,mcp__flai`):

- The project's `.claude/agents/` load in a headless session started in the project: the init event lists them with the built-in `Explore`, `general-purpose`, and `Plan`. The adapter needs no flag.
- A definition's `tools` restricts MCP tools too: a sub-agent given `mcp__flai__item_get` and `mcp__flai__doc_search` had those and none of flai's others.
- A definition's own `mcpServers` did not connect under `--strict-mcp-config`, so a sub-agent cannot have a flai server, and a name, of its own.
- Sub-agents run in the background by default, and every event of theirs in the stream-json log carries `parent_tool_use_id`.
- A Bash pattern in a sub-agent's `disallowedTools` (`Bash(touch:*)`) removes `Bash` from it whole; a `hooks` block in a sub-agent's definition did not fire.
- A `PreToolUse` hook in the project's `.claude/settings.json` fires for a sub-agent's calls with `agent_type` and `agent_id` in its input, and for the session's agent without them. With `flai guard` as that hook, a `general-purpose` sub-agent's `item_move`, `git commit`, and `flai move` were refused and its `item_get` and `echo` ran.

### Waiting for a sub-agent

A story's agent must wait for the sub-agents it starts, and it waited for background ones in two ways that both failed. Holding `wait_for_events` ran each wait to its timeout, because the tool reports work items, threads, and narratives, and a sub-agent writes none of them; the sub-agent's finished notice came only when the call returned ([I-0083](../issues/I-0083-a-story-s-agent-waits-for-its-sub-agents-with-wait-for-events-which-cannot-see-them-finish-so-each-wait-runs-to-its-timeout.md)). Ending the turn worked for a short sub-agent, but `claude -p` ends the process ten minutes after the turn ends, with the sub-agent still running ([I-0084](../issues/I-0084-claude-code-ends-a-headless-agent-ten-minutes-after-its-turn-ends-even-while-its-background-sub-agent-is-still-working-and-flai-serve-leaves-the-story-in-progress-with-no-agent.md)). The start prompt already said not to poll `wait_for_events`, and agents did so anyway.

S-0285 measured on Claude Code 2.1.290, headless as `flai serve` runs it: a launch with the Agent tool's `run_in_background` set to false returned an 11-minute sub-agent's result as the tool's result, with the session alive throughout; three such launches in one message ran together, and the agent went on once all three had returned; a turn ended with a background sub-agent out ended the process 10m01s later, the sub-agent cut off and no `SubagentStop` fired. The `SubagentStart` and `SubagentStop` hooks' inputs carry `session_id`, `agent_id`, and `agent_type`.

[ADR-0092](../adrs/0092-a-story-s-agent-waits-for-a-sub-agent-by-launching-it-in-the-foreground-and.md) settles it:

- **How to wait.** The start prompt, `delegation.md`, and the `wait_for_events` description say to launch every sub-agent with `run_in_background` set to false, a layer's in one message, so that each result comes back as the tool's result however long it runs; never to end the turn while a sub-agent runs in the background; and that `wait_for_events` is for a thread awaiting the designer.
- **How to wait for a review and a close-out at once.** The agent asks for the close-out, launches the verifier in the foreground, and gets the review as the tool's result. It then holds `wait_for_events` until it reports `verified`. The guard lets that wait through, since no sub-agent runs once the launch has returned. A close-out that ended meanwhile is reported at that look ([ADR-0416](../adrs/0416-a-story-s-agent-has-its-verifier-review-the-diff-while-the-first-close-out-runs.md) §2).
- **What flai records.** The template's `.claude/settings.json` also runs `flai guard` as a `SubagentStart` and a `SubagentStop` hook, behind `[ -n "$FLAI_STORY" ] || exit 0`, so only in a story's agent's session. It keeps the session's running sub-agents in `.flai-cache/guard/<session_id>.json` in the project's main checkout, under a lock, since a layer's sub-agents start at once. These hooks never refuse and print nothing. Since S-0819 ([ADR-0315](../adrs/0315-flai-guard-forgets-a-foreground-sub-agent-once-its-launch-s-result-is-in-the.md)) the guard also prunes the record at the story's agent's `wait_for_events`, under the same lock, before it decides. It reads the session transcript the hook input's `transcript_path` names and drops each sub-agent whose foreground launch has its result there, an error or not. A result names its sub-agent by its `agentId`, or by the launch's `tool_use_id`, which the sub-agent's `subagents/agent-<id>.meta.json` beside the transcript gives as its `toolUseId`. A background launch's notice is not a result. A transcript it cannot read prunes nothing, and the record decides as before.
- **What flai refuses.** As the `PreToolUse` hook, it refuses the story's agent's own `wait_for_events` (no `agent_id`, `FLAI_STORY` set, no `FLAI_ROLE`) while the record lists a running sub-agent and no unresolved thread is on the story or one of its tasks. The refusal names the running sub-agents and says how to wait. A wait with such a thread open passes and returns on the designer's answer.
- **It fails open.** A record, a project, or threads it cannot read let the call through, as the guard does elsewhere.

The planner, the orchestrator, and an interactive session are not affected. A sub-agent that ends with no `SubagentStop` stays in the record. ADR-0092 took that as costless, and it was not: on 2026-11-15 two foreground task sub-agents ended on an API error, fired no `SubagentStop`, and held their story agents' `wait_for_events` for the rest of the session ([I-0374](../issues/I-0374-flai-guard-counts-a-sub-agent-that-ended-on-an-api-error-as-still-running-and.md), [I-0376](../issues/I-0376-flai-guard-counts-a-sub-agent-that-ended-on-an-api-error-as-still-running-and.md)). Since ADR-0315 such a foreground sub-agent no longer holds the wait: its launch's result is in the transcript by the agent's next call, so the prune drops it. A background sub-agent that ends with no `SubagentStop` still holds the wait, because its launch's result is the notice. A session that ended with a sub-agent out leaves it in a record that no later session reads. Whether `flai serve` restarts a story's agent that ended without finishing stays open on I-0084. This repository runs the hooks as `scripts/flai.sh guard`.

### Questions

A sub-agent that needs the designer says so in its final message, with the question and its recommended answer, and the story's agent asks it with `thread_open` on the story or the task. Of the three ways S-0175 offered:

- **(a) Returned in the final message: chosen.** One voice per story, nothing to build in flai, and it works the same for any harness with sub-agents.
- (b) The sub-agent calls `thread_open`, attributed to the parent: the server reports to an agent only what others changed, so the parent's `wait_for_events` would never see a thread opened under its own name. It is also the write the definitions leave out.
- (c) The harness's messaging between agents (`SendMessage`, agent teams): Claude Code only, and a sub-agent that asked could not wait for the answer; the parent can.

No ADR changes who may open threads: the story's agent still does.

### Attribution

A sub-agent's flai calls arrive on its parent's MCP connection under its parent's name; the server cannot tell them apart and is not changed to. They need not be told apart there: every flai tool a sub-agent has reads and uses no agent identity, so nothing is attributed to anyone. They are told apart in the log `flai serve` keeps for the agent, where each event of a sub-agent carries `parent_tool_use_id`, the `Agent` call that started it, whose input names the role.

### The role pack

`flai prime --story S-nnnn --role explore|verify`, and `role` on the MCP `prime` tool, return a pack sized for a sub-agent:

1. The conventions whose front matter `roles` are empty or list the role ([ADR-0068](../adrs/0068-a-convention-s-roles-list-every-agent-that-reads-it-the-story-s-agent-included.md)), with the sections the story's topics leave out taken out. No README and no open issues.
2. The story's `## Goal` and `## Acceptance criteria`.
3. Briefs, never bodies: what the story, its epic, and its tasks name, then the design system when it reaches the story ([The design system](#the-design-system)), then what their topics select, then the ADRs one step reaches, in that order while the budget has room. What does not fit is counted in the header; `doc_search` finds it.

The budget is half the project's (`prime.budget`, else 80 KB), or `--budget`. In the baseline the explorer reads `delegation`, `telemetry`, and the conventions without roles: `communication`, `documentation`, `safety`, and `tooling`. The verifier reads those, `code-quality`, and `logging`. The story's agent reads every baseline convention but `strategic-agents`, since each other lists `story` or carries no roles ([conventions.md](conventions.md#roles)). The exception is `design-system`: the story's agent and the verifier read it only when the design system reaches the story.

### Strategic packs

The planner, the orchestrator, and the analyzer (E-0016) work above a story, so neither the story's pack nor a sub-agent's fits them. [ADR-0075](../adrs/0075-the-planner-the-orchestrator-and-the-analyzer-prime-by-role-plan-orchestrate-or.md) (S-0207) primes each by role: `flai prime --role plan --epic E-nnnn` or `--story S-nnnn`, `flai prime --role orchestrate`, and `flai prime --role analyze`, or `role` with `epic` or `story` on the MCP `prime` tool. The pack is shaped like the story's agent's, in the same budget, because these agents are top level and have no one holding the detail for them:

1. Topics: the role's, `planning`, `orchestration`, or `analysis`, and for the planner its item's.
2. The conventions whose `roles` are empty or list the role, with the sections those topics leave out taken out. No README.
3. The open issues.
4. For the planner, what its item names, whole: a story with its epic and tasks, or an epic alone. An epic's pack does not load what its stories name: on E-0016 that came to 131 KB, past what a tool result carries. The planner reads the stories as items instead. Then the sections ranked highest against the item.
5. Briefs of the design, tech, and ADRs the topics select and the ADRs one step reaches, and a catalog of the rest. The design system step does not run.

In the baseline the planner reads `strategic-agents`, `work-management`, and the conventions without roles; the orchestrator the same and `decisions`; the analyzer `strategic-agents`, `continuous-improvement`, `code-quality`, `telemetry`, and the conventions without roles. `metrics.md` carries the topic `analysis`; `work-hierarchy.md` and `workflow.md` are `[all]` and so are briefed in every pack.

The delegate's pack, `flai prime --role decide`, holds [the operator's standing preferences](strategic-agents.md#the-standing-preferences) whole and before the briefs, whatever the budget (S-1139, [ADR-0433](../adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md) §9): every entry that applies, and none that was struck. Its header says how many apply and where the record is. A record with a problem is loaded as the file stands, and the header lists what is wrong; one that cannot be read is not loaded, and the header says so. In a project without the record neither is there. No other role's pack loads it so: to them it is a design document, which its topics select.

#### A role a project defines

A role a project defines in a role file under `design/workflows/roles/` ([ADR-0207](../adrs/0207-a-strategic-role-is-a-markdown-file-under-design-workflows-roles-whose-front.md), S-0415) primes the same way, by its `role` verb: `flai prime --role <role>`, or `role` on the MCP `prime` tool. Its pack takes from the file what the Go code gave the built-in roles:

- Its topics: the file's `topics`, first, with source kind `role`, then its item's.
- Its item: the file's `item` names the kinds it is primed for. `[epic, story]`, as the planner's file says, takes `--epic` or `--story`; `none`, as the orchestrator's, the analyzer's, and the curator's say, takes neither and primes for the whole project. A flag for a kind the file does not take is refused, naming the kinds it does.
- Its conventions: those whose `roles` are empty or list its verb.
- Its agent's name, in the header: "the" and the file's `name`, as "the reviewer".

A role file for `plan`, `orchestrate`, `analyze`, or `curate` gives that built-in role its topics and item kinds; with no file for it, as in a project made before role files, the built-in role keeps the ones flai holds, so its pack is byte for byte what it was. Only the orchestrator's pack takes the digest step. A role no file defines is refused, naming the strategic roles the project has: the four built-in ones, then the defined ones, sorted, then the delegate's `decide` when no role file gives it, which flai primes from its baseline ([ADR-0433](../adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md)). A role file that does not parse refuses every role but `explore` and `verify`, naming the file, its line, and its finding, rather than leave its role out of the pack it would define.

#### Primed for the orchestrator's reasons

`flai serve` starts the orchestrator for reasons ([ADR-0209](../adrs/0209-the-orchestrator-runs-for-a-reason-and-ends-started-by-flai-serve-on-the-events.md)), and a run for one thread does not need the whole project. [ADR-0217](../adrs/0217-a-pack-primed-for-the-orchestrator-s-reasons-loads-the-role-s-conventions-with.md) (S-0537) primes it for them: `flai prime --role orchestrate --reason <reason>`, repeatable, or `reasons` on the MCP `prime` tool. A reason is `thread:TH-nnnn`, `review:S-nnnn`, `planned:E-nnnn` or `planned:S-nnnn`, `draft:S-nnnn`, `release`, or `ready`. The start prompt names each run's ([strategic-agents.md](strategic-agents.md#primed-for-its-reasons-s-0537)). The pack, in the same budget, holds:

1. The conventions the orchestrator reads, once, cut by the section rule below. No README and no open issues.
2. Per reason, what it needs, each item once however many reasons name it, whole when any of them loads it whole: a thread with its entries and the item it is on, as its ID, title, type, and status, its `## Goal` and `## Acceptance criteria` verbatim, and a line saying its notes, tasks, and planning are left out and `item_get` gives it whole ([ADR-0218](../adrs/0218-a-thread-reason-loads-the-work-item-it-is-on-as-its-title-status-goal-and.md) §1); a review's story and its last `flai verify` result; the planned item, the items the planner wrote under it, and the planner's open thread on it; the draft; `release_evaluate`'s figures; or the board and `promote_candidates`' figures.
3. The digest's `answer` and `recommendation` entries ranked against the reasons' threads, those of `thread` reasons and the planner threads `planned` loads, as the general pack ranks them against the threads awaiting the operator ([The digest](#the-digest)), within a sixteenth of the budget, 5 KB of 80 KB (ADR-0218 §2). Every other pack keeps the eighth.

It holds no design or tech briefs, no ranked sections, and no catalog: `doc_search` and `doc_get` find the rest.

**The section rule.** A heading's topics narrow a section for every pack that reads the file, and `work-management.md` is read by every story's agent. So a reason pack reads a word beside `all`. A section whose effective topics are `all` alone is kept, as in every pack. A section tagged `all` and other words is kept only when one of them is a kind of the run's reasons or `orchestration`, the role's topic. Every other pack keeps it as before, since `all` matches every pack. The baseline tags "As the planner" `all, planning, planned`, the orchestrator's "Drafts and the ready column" `all, draft, ready` and "Accepting a story" `all, review`, "As the analyzer" `all, analysis`, "As the curator" `all, digest`, and `work-management.md`'s "Rules" `all, review, draft, planned`. `flai check` accepts these words on a heading ([conventions.md](conventions.md#topics)).

Measured on this repository on 2026-10-29 with this branch's flai, at the default 80 KB budget, against the general orchestrate pack's 177,226 bytes, after ADR-0218 trimmed a thread's item and capped the digest at a sixteenth. What the reasons load and the digest are the bytes of their text; the pack's size adds each item's heading and the header.

| Reasons | Pack, bytes | Of the general pack | Conventions | What the reasons load | Digest |
|---------|-------------|---------------------|-------------|-----------------------|--------|
| `thread:TH-0717` | 47,787 | 27.0% | 27,655 | 11,926 | 3,911 |
| `thread:TH-0719` | 44,614 | 25.2% | 27,655 | 8,927 | 3,911 |
| `thread:TH-0750` | 41,708 | 23.5% | 27,655 | 5,828 | 3,838 |
| `review:S-0536` | 80,474 | 45.4% | 55,876 | 21,789 | 0 |
| `draft:S-0542` | 63,282 | 35.7% | 51,885 | 9,009 | 0 |
| `ready` | 47,666 | 26.9% | 28,429 | 17,155 | 0 |
| `release` | 30,074 | 17.0% | 27,655 | 298 | 0 |

Before ADR-0218 the three thread packs were 62,808, 59,537, and 54,895 bytes, 31 to 35% of the general pack, with each story whole and up to 8,532 bytes of digest. The trimmed story is 955 to 3,014 bytes, and the digest prints within 5,120. A `review` or `draft` pack keeps `work-management.md`'s "Rules", about 24 KB. A quarter of the general pack is 44,306 bytes. A thread's pack is the conventions' 27,655 bytes, about 4 KB of header and item headings, the digest, the item trimmed, and the thread whole, which is what varies most: TH-0750's 4,873-byte thread is under the quarter, TH-0719's 7,046 bytes 308 over, and TH-0717's 8,912 bytes 3,481 over. Of the repository's 754 threads on 2026-10-29, the median is 2.8 KB, four in five are under 5 KB, and nine in ten are under 6 KB. A thread of up to about 6.5 KB primes under a quarter. S-0537's test measures copies of TH-0750 and S-0542, kept under `flai/internal/context/testdata/thread` (ADR-0218 §3). TH-0750 is larger than four in five of the threads.

### Measured

Read on 2026-10-01 at 09:18Z (S-0188) from the logs `flai serve` kept, with ADR-0051's reading: assistant events deduplicated by message ID, and each run's final `result` for its cost and turns. A sub-agent's calls are those whose events carry `parent_tool_use_id`. `result.usage` counts the story's agent only, while `modelUsage` and `total_cost_usd` include the sub-agents, so a sub-agent's share of the cost is estimated from its share of the run's input and cache tokens, as ADR-0051 apportions a task. Minutes run from a log's first event to its last. Every run S-0188 read is claude-opus-5-5 on the same host, and every sub-agent in them ran on the same model. Size is the story's commits outside `wip/` and lockfiles: distinct files, and lines added and removed summed over the commits. Two logs, S-0117's and S-0173's first, failed at their first call with an API error and are left out.

S-0194 and S-0191 were read the same way on 2026-10-02 at 16:55Z (S-0190). Their sub-agents ran on their own models, so a sub-agent's cost is not estimated but read from `modelUsage`, and only the story's agent ran `claude-opus-5-5`: their cache reads on Opus equal the agent's deduplicated reads exactly.

| Run | Nature | Size | Delegated | Model calls, agent / sub-agents | Cache reads, agent / sub-agents | Cost (sub-agents, est.) | Turns | Minutes |
|-----|--------|------|-----------|---------------------------------|---------------------------------|-------------------------|-------|---------|
| S-0194 | feature | 28, +672 −54 | S-0189's prompt: explorer (`haiku`), verifier ×2 (`sonnet`) | 130 / 44 | 18.06M / 1.95M | 7.32 (0.79: `haiku` 0.29, `sonnet` 0.50) | 145 | 25.3 |
| S-0191 | feature | 7, +126 −14 | S-0189's prompt: verifier ×3 (`sonnet`) | 73 / 13 | 6.37M / 0.28M | 3.30 (0.42: `sonnet` 0.42) | 87 | 8.4 |
| S-0184 | improvement | 29, +1092 −85 | released prompt: explorer, verifier | 124 / 46 | 23.30M / 2.91M | 10.82 (1.25) | 149 | 23.1 |
| S-0185 | remediation | 18, +433 −82 | released prompt: verifier ×3 | 105 / 38 | 15.48M / 1.66M | 7.83 (0.82) | 114 | 23.0 |
| S-0183 | remediation | 22, +204 −59 | convention only (1.26.3 prompt): verifier | 103 / 30 | 12.52M / 1.39M | 5.89 (0.61) | 115 | 16.0 |
| S-0175 | improvement | 56, +1560 −176 | by hand: Explore, general-purpose ×3 | 181 / 65 | 43.20M / 2.85M | 17.12 (1.13) | 201 | 40.8 |
| S-0118 | improvement | 23, +451 −83 | unprompted: Explore | 80 / 17 | 9.63M / 0.82M | 5.18 (0.43) | 90 | 15.7 |
| S-0179 | remediation | 43, +3114 −27 | none | 144 / 0 | 31.58M / 0 | 12.68 | 151 | 35.5 |
| S-0174 | remediation | 26, +1038 −51 | none | 143 / 0 | 25.25M / 0 | 9.19 | 158 | 22.7 |
| S-0173 | remediation | 28, +746 −134 | none | 103 / 0 | 13.06M / 0 | 5.19 | 145 | 13.9 |
| S-0180 | remediation | 12, +140 −28 | none | 83 / 0 | 8.27M / 0 | 3.56 | 93 | 11.5 |
| S-0119 | feature | 10, +171 −28 | none | 60 / 0 | 5.15M / 0 | 2.55 | 69 | 7.5 |
| S-0117 | remediation | 6, +89 −10 | none | 38 / 0 | 2.74M / 0 | 1.56 | 42 | 4.8 |

S-0184 and S-0185 are the two runs with the released prompt: flai 1.26.4, the first release with S-0175, which `flai serve` ran from 08:39Z. S-0183 started at 08:32Z under 1.26.3, after the definitions and `delegation.md` reached main, and delegated with the convention but not the prompt. S-0175's row is its finished run. An earlier reading at 08:13Z, before its last tasks, gave 12.00 US dollars estimated over 25.5 minutes.

S-0194 and S-0191 are the two runs with S-0189's prompt. S-0194 started at 10:07Z on 2026-10-02 under flai 1.26.6, the first release with S-0189, and S-0191 at 16:07Z under 1.27.0. Four other runs are reported apart below: S-0192 and S-0178 started under 1.28.0, whose prompt also hands each task to a sub-agent; S-0176 started under 1.26.5 and was itself the experiment with task sub-agents; and S-0193 ran on `claude-fable-5-1`.

Each delegating run is set against the non-delegating runs most like it in nature, size, and components. No improvement in the logs ran without delegating, so S-0184's comparable is a remediation.

| Delegating | Comparable | Why comparable | Cost | Minutes | Agent's cache reads per call |
|------------|------------|----------------|------|---------|------------------------------|
| S-0184 | S-0174 | Both change flai and flaiover, about 1,100 lines in 26 to 29 files | 10.82 against 9.19 | 23.1 against 22.7 | 188k against 177k |
| S-0185 | S-0174, S-0180 | All three are remediations centred on flai, and S-0185's size falls between the other two | 7.83 against 9.19 and 3.56 | 23.0 against 22.7 and 11.5 | 147k against 177k and 100k |
| S-0183 | S-0180 | Both are small remediations to flai, scripts, and design | 5.89 against 3.56 | 16.0 against 11.5 | 122k against 100k |
| S-0194 | S-0173, S-0174 | All three change flai and flaiover in 26 to 28 files, and S-0194's 726 lines fall just under S-0173's 880 | 7.32 against 5.19 and 9.19 | 25.3 against 13.9 and 22.7 | 139k against 127k and 177k |
| S-0191 | S-0119, S-0117 | Small changes in under a dozen files with design and issues, and S-0191's 140 lines fall between the other two | 3.30 against 2.55 and 1.56 | 8.4 against 7.5 and 4.8 | 87k against 86k and 72k |

What the runs show:

- **The sub-agents' own spend was about a tenth of each run, and no saving was measurable.** Sub-agents took 10 to 12% of the tokens in S-0183, S-0184, and S-0185: 0.61 to 1.25 US dollars a run. Each delegating run cost about what its size predicts from the runs that did not delegate. S-0184 cost more than S-0174 for the same size and time. S-0185 cost less than S-0174 at less than half its lines, but took as long. Story size explains most of the spread, and two or three runs on each side are too few to show whether the tenth was extra or replaced work the agent would have done.
- **Sub-agents were added to the story's agent's work, not taken from it.** S-0184's agent ran the whole Go suite three times, once before its verifier and twice after, and about a dozen other test or lint runs. It also made 25 `Read` and 86 `Bash` calls itself. S-0185's agent ran the suite three times around its three verifiers: one for tests and lint, then two for the diff. The agents already cut their own test output to the tail or the failures, so a sub-agent had little noise to take away.
- **What delegation bought was review before review.** S-0184's verifier found two convention gaps, and S-0185's found five points. Both agents fixed them before moving to review. S-0185's last verifier confirmed the five were addressed and found one more regression, which the agent fixed too. S-0184's explorer found that an earlier attempt's work was lost with its worktree, without the agent reading the history itself.
- **Agents delegate without the prompt, and more with it.** S-0183 delegated once under the convention alone, and S-0118 once before either existed. The two runs with the prompt delegated two and three times.
- Reading the logs: the stream's deduplicated cache reads fall short of `modelUsage` by under 1% in four of the five delegating runs (S-0118 by 81,606, S-0184 by 112,679, S-0185 by 72,830, S-0175 by 56,989), and match it exactly in S-0183 and in every run without sub-agents. `num_turns` is not the number of model calls, and the stream's output tokens are about 2% of the `result`'s.

What to change follows from this. Keep the verifier before review, which found defects. Make its run replace the agent's own full-suite runs rather than repeat them. Run both sub-agents on a cheaper model, since they read and run checks and decide nothing. S-0189 made both changes, and S-0190 measured them in S-0194 and S-0191.

What the runs with S-0189's prompt show:

- **Delegating still did not cost less than not delegating.** The sub-agents took 10.8% of S-0194's cost and 12.7% of S-0191's: 0.79 and 0.42 US dollars. S-0194 cost 41% more than S-0173, with fewer lines, and took 1.8 times as long. It cost less than S-0174, which was larger. S-0191 cost 29% more than S-0119, with fewer lines. Its agent also fixed main's markdown lint and recorded two issues, all outside its story. In both runs the story's agent alone cost more than its nearest comparable did in all: 6.53 against 5.19, and 2.87 against 2.55. Size and the work around the story explain more of the spread than delegation. With two runs on each side, a difference of a tenth cannot be seen.
- **The cheaper models did not make the sub-agents' share smaller, because a sub-agent pays to write its context.** A fresh sub-agent writes its context to the cache, which costs 12.5 times as much as reading it. The story's agent mostly reads a cache it has already written. Cache writes were 27% of S-0191's sub-agent input against 2% of its agent's, and 8% of S-0194's against 1%. In S-0191 the verifiers' cache writes cost 0.26 of their 0.42. The token shares were 5.5% in S-0191 and 10.4% in S-0194, below or near the dollar shares. The logs price `sonnet` at 2 and `haiku` at 1 US dollar per million input tokens. Opus came to 2.7 to 3.9 per million in these runs, so the cheaper rate only partly offsets the writes.
- **The verifier's runs replaced the agent's own whole-suite runs.** Neither agent ran the whole suite or the lint over the tree itself. Each ran only the tests for what it changed: two Go packages, one `-run`, and one vitest file in S-0194; one vitest file, and prettier and eslint on two files, in S-0191. The verifier's close-out runs were the only whole-suite runs. S-0184's and S-0185's agents had each run the suite three times besides their verifiers.
- **The verifier on `sonnet` still found what needed fixing before review.** S-0194's first verifier found a flaiover test failing on main's ADR index and a gap in the guides' wording, and the agent fixed both. S-0191's first verifier found main's markdown lint failing on TH-0067, outside the story (I-0056). Its second stopped at `flai check --strict` on the same thread (I-0057). Those two findings outside the story made S-0191's three verifier runs where the prompt asks for two. S-0194's confirming run cost 0.05.
- **The explorer on `haiku` read widely for little.** S-0194's explorer mapped where flai, flaiover, and the template handle an experiment story. It made 25 calls and read 1.34M tokens from the cache, for 0.29 US dollars. S-0191 did not use the explorer.

Four runs are reported apart, because their prompt or model differs:

| Run | Nature | Size | Delegated | Cost (sub-agents) | Minutes |
|-----|--------|------|-----------|-------------------|---------|
| S-0192 | feature | 4, +118 −12 | 1.28.0's prompt: a task sub-agent (`general-purpose`, Opus), verifier (`sonnet`) | 2.22 (0.66: Opus 0.51, `sonnet` 0.15) | 7.8 |
| S-0178 | remediation | 8, +335 −16 | 1.28.0's prompt: four `general-purpose` sub-agents on Opus (one reproduced the defect, three took a task each), verifier (`sonnet`) | 5.24 (1.48: Opus 1.31, `sonnet` 0.16) | 17.0 |
| S-0176 | experiment | 55, +1932 −173 | by hand under 1.26.5: explorer ×3 (`haiku`), task sub-agents and forks (Opus), verifier ×5 (`sonnet`) | 23.44 (9.07: Opus 6.91, `haiku` 0.72, `sonnet` 1.44) | 106.0 |
| S-0193 | research | 6, +281 −5 | S-0189's prompt on `claude-fable-5-1`: explorer (`haiku`), verifier ×3 (`sonnet`) | 10.91 (0.72: `haiku` 0.30, `sonnet` 0.42) | 34.7 |

`general-purpose` sub-agents run on the story's agent's model. With tasks handed to them, the sub-agents took 28 to 39% of a run's cost instead of a tenth. Most of that was Opus. S-0192 cost less than S-0119 with fewer lines. S-0178 cost more than S-0180 with more lines. This is too little to read a saving or a cost from.

What to change next:

- **Keep the explorer on `haiku`, the verifier on `sonnet`, and one verifier run in place of the agent's whole-suite runs.** The verifier found defects before review in both runs, and the agents stopped repeating its runs. The prompt needs no change for these two roles.
- **Stop a close-out from stopping on findings outside the story.** S-0191's third verifier run was spent on findings outside its story. TH-0056's answer makes such a finding a note that flai records as an issue, or counts on the issue that has it, without stopping the close-out. I-0057 counts it; a story should make `flai check` and `scripts/close-out.sh` do it.
- **Measure task sub-agents next, not the explorer and verifier again.** Since S-0189, every story run delegates, so no new runs without delegation come to compare against, and two runs a side cannot show a tenth. `general-purpose` task sub-agents now take about 30% of a run's cost on Opus, and S-0230 makes handing tasks to them the rule. Once S-0230 has run, measure them by a replay, as § A cheaper verifier, replayed did: one story's task run again from the same commit in a task sub-agent on Opus and on `sonnet`, its cost and its diff compared. Decide from that whether a task sub-agent gets a role and a model of its own.

### A cheaper verifier, replayed

Before the template's verifier moved to `sonnet`, S-0189 checked that a cheaper verifier still finds what S-0185's found. On 2026-10-01, S-0185's second verifier call was replayed word for word, its prompt taken from `flai serve`'s log. That call was the first to check the diff, and it ran on `claude-opus-5-5`. The replay ran on `sonnet` against a detached checkout of `fa6aaa3`, the last S-0185 commit before its review fixes. The prompt's paths and diff base were changed to that checkout and S-0185's base, and nothing else.

| Finding | Opus, first diff check | Sonnet, replay |
|---------|------------------------|----------------|
| Docs say `flai import` refuses an empty required variable before writing, but it moves folders first | Found | Found |
| `flai upgrade --var` is ignored when the project is already at the template's version | Found | Found |
| `--relock` now fails on an unreadable lock, because the lock is read before the relock branch | Not found; S-0185's final verifier found it after the fixes | Found |
| Missing tests (`internal/lock`, `--relock` recording vars, a refused dry-run, the lock unchanged on refusal) | Found | Found |
| A project made by an older `flai new` silently takes a fork variable's default | Found | Not found |
| A recorded empty value is refused as missing before a newer default is tried | Found (low) | Not found |
| The behaviour commit leaves the docs stale until the next commit | Found | Not found |
| The five manifest-held variables are copied into the lock's `vars`, where they have no effect; a fork variable holding a secret would be committed in the lock | Not found | Found (minor) |

| Run | Model | Tokens | Tool calls | Seconds |
|-----|-------|--------|------------|---------|
| S-0185, first diff check | claude-opus-5-5 | 78,082 | 20 | 181 |
| Replay | sonnet | 78,415 | 18 | 165 |

Sonnet found four of the six things Opus found, and the regression Opus found only on its last run. It missed two migration edge cases and the commit split. It read about as much and took about as long. Its tokens are billed at Sonnet's rate rather than Opus's. This is one replay of one prompt. It shows that a cheaper verifier still catches the defects that matter most, not that it catches as many.

## Tasks in parallel

S-0176 was an experiment ([its results](../experiments/S-0176-the-story-s-agent-plans-which-tasks-can-run-in-parallel-and-works-them-with-sub-agents.md)): the story's agent planned its tasks into layers as it wrote them, by each task's `touches` and `after` (a task's `after` names tasks of the same story, [work-hierarchy.md](work-hierarchy.md)), and worked each layer's tasks at once, one task sub-agent each. It reviewed, committed, and moved each task itself, and alone talked to the designer (`work-management.md`, `delegation.md`). `flai show`, the board, and the story's page show each task's state and the plan's layers. S-0230 adopted the plan and the hand-off, with the layers at once optional ([Adopted](#adopted-s-0230)). S-0176 was worked this way itself: layer 1 was T-0677 and T-0678, layer 2 T-0679 and T-0680, then T-0681 and T-0682 one at a time.

### Forks are not offered headless

The story asked that a task's sub-agent be a fork, which inherits the parent's conversation and prompt cache and so starts primed. In the `claude -p` session `flai serve` starts, the Agent tool refused `subagent_type: fork` ("Agent type 'fork' not found"); the types offered were `claude`, `Explore`, `explorer`, `general-purpose`, `Plan`, `statusline-setup`, and `verifier`. Each task therefore ran as a `general-purpose` sub-agent with a self-contained prompt: the task's and the story's files, the narrative's plan, the conventions to read, the paths it may touch, the sibling working beside it, and that it must not commit or write through flai. Starting fresh, a task sub-agent reads the code again for itself. In S-0176 the four read 18.0M cache tokens between them, against the story's agent's 13.0M by the end of layer 2.

| Task | Layer | Worktree | Minutes | Model calls | Cache reads | Interference reported |
|------|-------|----------|---------|-------------|-------------|-----------------------|
| T-0677, task `after` in flai | 1 | the story's, shared | 9.3 | 85 | 8.81M | none |
| T-0678, conventions and prompt | 1 | the story's, shared | 3.0 | 29 | 1.49M | none |
| T-0679, the plan in flai | 2 | its own | 6.7 | 53 | 4.57M | none possible |
| T-0680, the plan in flaiover | 2 | its own | 5.0 | 40 | 3.14M | none possible |

Minutes are the sub-agent's own, as the Agent tool reported them; calls and cache reads are its events in the log, deduplicated by message ID. A layer took as long as its slowest task: 9.3 minutes for layer 1, where the four tasks worked one after another would have taken 24.

### One worktree, or one per task

The fifth criterion asked whether parallel sub-agents need a worktree each, merged back by the story's agent, or whether tasks whose `touches` do not overlap can share the story's. S-0176 ran one layer each way.

- **Layer 1 shared the story's worktree.** T-0677 and T-0678 edited it at once, both in the flai Go module: T-0678 changed `internal/harness`, which `cmd` imports, while T-0677 ran `go test ./cmd/...`. Neither saw a build or a test fail from the other's edit; T-0678's harness change was one function and was finished within its first minutes. The story's agent committed T-0678's files by path while T-0677 was still editing, and T-0677's when it ended. T-0677 changed three files outside the `touches` it was given (`flai/cmd/items.go`, where `flai task new` lives; `flai/internal/itemedit`; `flai/internal/mcpserver/folder.go`) and named them in its report. None was T-0678's, but nothing would have stopped it: in one worktree, two tasks that reach the same file overwrite each other's edits silently.
- **Layer 2 gave each task its own worktree**, made by the story's agent from the story's branch (`git worktree add -b task/T-nnnn`), not by the Agent tool's worktree isolation, which makes a worktree of the checkout the session started in rather than the story's branch. Nothing could interfere. Each worktree cost setup the shared one had already paid: T-0680 ran `npm ci` for `flaiover`, and its server tests failed without a `bin/flai` until pointed at one. The merges had no conflict: T-0679 fast-forwarded, and T-0680 merged with one commit, which `flai stream sync` later rebased into a line.

What this shows, from one story: when the tasks of a layer do not overlap in `touches`, one worktree is enough, and it is cheaper. A task's declared `touches` are a guess made before its code is read, though, and T-0677's were wrong by three files. A worktree per task turns a wrong guess into a merge conflict the story's agent sees, instead of an overwrite nobody sees. The conventions S-0176 writes ask for the shared worktree, and for a review of each task's changed files against its `touches` before it is committed; a task that touched another's paths is redone after it. A worktree per task is for a layer whose tasks build or test what another changes, where a half-done edit can fail a sibling's tests.

### Measured against runs without the plan

TH-0059 settled how: three archived stories are replayed with the plan and set against their own original runs, which had none, and S-0176's own run is set against S-0189's. Each replay is S-0186, S-0185, or S-0182, chosen because each has three or more tasks of which at least two touch nothing in common. It ran on 2026-10-01 from 12:06Z in a scratch clone of the project with no remote. The clone was at `main` as it stood when the original began (`e33b80d`, `723efff`, `b8caca4`), with the story put back to `ready` as the 08:34Z snapshot of `wip/` held it. Over that went this branch's conventions and `.claude/agents/`, and a flai built from this branch for `scripts/flai.sh`, the MCP server, and the guard. The agent was started with the command `flai serve` builds (`harness` with the story's agent, model `claude-opus-5-5`, effort `high`) and the same environment. Measured as [Measured](#measured) measures, cost being the newest `result`'s. Minutes run from `in-progress` to `review`, less the time the agent sat waiting on the designer. S-0182's original waited 24.2 minutes, and its replay 13.2, for the same question, which the designer answered "Resolved." both times: in the replay, by the story's agent in the clone, with the original answer's words. Review defects come from one fresh verifier per story, which reviewed the original's and the replay's change blind, labelled X and Y, against the story as it stood in `ready`.

| Run | Plan | Layers (widest) | Minutes | Cost | Model calls, agent / sub-agents | Cache reads, agent / sub-agents | Review defects, high / medium / low |
|-----|------|-----------------|---------|------|---------------------------------|---------------------------------|-------------------------------------|
| S-0186, original | none | 1 (3, worked in turn) | 11.4 | 6.04 | 105 / 39 | 12.56M / 1.84M | 0 / 2 / 2 |
| S-0186, replay | 2 tasks, then 1 | 2 (2) | 10.9 | 5.13 | 73 / 49 | 8.05M / 2.02M | 0 / 1 / 2 |
| S-0185, original | none | 1 (3, worked in turn) | 22.4 | 7.83 | 105 / 38 | 15.48M / 1.66M | 0 / 0 / 2 |
| S-0185, replay | 1, then 3, then 1 | 3 (3) | 22.8 | 5.62 | 65 / 58 | 7.52M / 1.90M | 0 / 3 / 3 |
| S-0182, original | none | 1 (4, worked in turn) | 23.1 | 11.13 | 153 / 32 | 29.53M / 1.39M | 3 / 1 / 0 |
| S-0182, replay | 3 tasks, then 2 | 2 (3) | 42.9 | 12.10 | 132 / 171 | 22.43M / 7.43M | 0 / 1 / 2 |
| S-0189 | none | 1 (6, worked in turn) | 53.5 | 25.82 (est.) | 237 / 114 | 48.07M / 5.57M | none sent back |
| S-0176, to 13:14Z | 2, 2, 1, 1 | 4 (2) | 24.0 for its four build tasks | 17.79 (est.) | 143 / 306 | 24.75M / 22.08M | not yet reviewed |

What the runs show, against the hypothesis that a planned story reaches review a third sooner, at no more than half again the cost, with no more defects:

- **No story reached review sooner.** S-0186's replay saved half a minute and S-0185's lost a fraction of one. S-0182's took nearly twice as long. Its verifier failed the integration tier because the replay's own tree refused the `after` this branch's flai wrote on its tasks (see below), and the agent took the field out by hand. A layer ran in the time of its slowest task: S-0185's three tasks of layer 2 ran together, and S-0176's two layers of two took 16.0 sub-agent minutes where the four tasks one after another would have taken 24.0, about 8 minutes saved of the 23.9 the build took. But the tasks were short (S-0176's took three to nine minutes), and most of a run lies outside them. Priming, planning, reviewing each sub-agent's work, the verifier before review, and the close-out are the story's agent's alone, and none of them shrinks with the layers.
- **Cost did not rise.** Two replays cost 15 and 28% less than their originals, and S-0182's 9% more. The saving matches the story's agent's own context. With the tasks' reading and editing in sub-agents, it made 14 to 38% fewer calls and read 24 to 51% less from the cache. In S-0186 and S-0185 its sub-agents read little more than the originals' did; in S-0182 they read five times as much, and that replay cost more. The replays also carried S-0189's prompt (the explorer on `haiku`, the verifier on `sonnet`, one verifier run before review), which the originals did not, so the saving is not the plan's alone; S-0190 measures S-0189's change on its own. S-0176's sub-agents read almost as much as it did (22.08M against 24.75M), because each task sub-agent started fresh and read the code again: forks, which would start from the parent's cache, were not offered.
- **Defects neither rose nor fell consistently.** S-0186's replay had one medium finding where its original had two. S-0185's had three medium, where its original had none: `flai import` still moved folders before refusing, and `--var` at the current version did nothing. The original's own verifier had found exactly these, and the replay's did not. S-0182's replay found the cause its original missed: a done task's `touches` leave its story's claim, so a story the board will show held again is started. The blind reviewer failed the original on three criteria and the replay on none. That is one investigation run twice, and says more about variance than about the plan.
- **An older flai refuses a task's `after`.** In S-0182's replay, the tree's own flai, older than S-0176, was what the integration tier ran. It refused every task the replay's agent had planned with `after`, as [work-hierarchy.md](work-hierarchy.md) says a host with an older flai would. Adopting the plan needs the flai that carries it on the host, and `flai.minimum` raised, before any task carries `after`.
- **flai's per-task usage is wrong for tasks worked at once** (fixed in S-0230, [ADR-0071](../adrs/0071-a-task-s-usage-is-the-calls-of-the-sub-agents-started-for-it-and-an-even-share.md)). ADR-0051 apportions a run to a task by the time the task was in progress, which assumes one task at a time. S-0176's T-0679 and T-0680 each got the whole window, 5.08 US dollars, and the tasks summed to about 22 dollars against the run's 17.79 (I-0054).

### Recommendation

Adapt. Of what the story set out to show, only the cost held. Keep:

- **a task's `after` and the plan's display.** They make a story's order of work visible to the agent, the board, and the designer, at no cost.
- **handing a story's tasks to sub-agents.** It keeps the story's agent's context small, which is where the replays saved.

Drop:

- **the expectation of a faster story.** It did not appear on stories of three to five tasks of a few minutes each. Running a layer's tasks at once is worth it only where the tasks are long beside the story's fixed costs. On this evidence that is no story the project runs now, so the conventions do not require it. As this branch leaves them, `work-management.md`, `delegation.md`, and `harness.Prompt` ask for the plan and for each task to go to a task sub-agent, and allow a layer's tasks to run at once only when they are long.

Before any of it was adopted, three things were needed. The flai that carries a task's `after` had to be on the host, with `flai.minimum` raised. I-0054 had to be fixed, so that a task's usage is its sub-agent's calls and not its window. And it should be measured again once forks are offered to a headless session, since a fork would start from the parent's cache, not from nothing. The first two are done, and S-0230 adopted the `after` field, the display, and the hand-off of tasks to sub-agents, with the parallel layers optional ([ADR-0072](../adrs/0072-a-story-s-agent-plans-its-tasks-with-after-and-hands-each-to-a-task-sub-agent.md)). The third waits for forks.

### Adopted (S-0230)

S-0230 adopted what the [results document](../experiments/S-0176-the-story-s-agent-plans-which-tasks-can-run-in-parallel-and-works-them-with-sub-agents.md) recommended ([ADR-0072](../adrs/0072-a-story-s-agent-plans-its-tasks-with-after-and-hands-each-to-a-task-sub-agent.md), refining ADR-0059):

- **A task's `after` and the plan's display.** The story's agent plans its tasks as it writes them, each with its `touches` and `after`, and records the layers and why each task waits in the narrative's `## Decisions`. `flai show`, the board, and the story's page show the plan.
- **Each task to a task sub-agent.** The story's agent works the plan layer by layer and hands each task to a task sub-agent whose description names the task's ID. It reviews, commits, and moves each task itself.
- **A layer at once is optional.** Running a layer's tasks at once is the agent's choice, worth it only when the tasks are long beside the story's fixed costs.

The host's flai is 1.28.0, which carries a task's `after`, and `flai.minimum` is 1.28.0, published in commit `e7e9709`.

I-0054 is fixed ([ADR-0071](../adrs/0071-a-task-s-usage-is-the-calls-of-the-sub-agents-started-for-it-and-an-even-share.md)). A task is given the calls of the sub-agents started for it, known by the task ID their `Agent` call's description or prompt names, and an even share, among the tasks in progress at the time, of the story's agent's own calls while it was in progress. Read against S-0176's own log, 355 of its 543 calls were its 14 sub-agents', and every task sub-agent's description named its task.

Forks are still not offered headless. On 2026-10-02 the `claude -p` session `flai serve` started for S-0230 (Claude Code 2.1.286) refused `subagent_type: fork` with "Agent type 'fork' not found". The repeat measurement with forked task sub-agents waits for forks headless, and is filed on the board on the designer's word on TH-0069.
