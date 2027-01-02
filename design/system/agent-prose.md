---
title: Simplifying agent-produced prose
updated: 2027-01-02
status: active
topics: [cli, template, communication]
---

# Simplifying agent-produced prose

How to make the prose flai's agents write easier to read. **The texts name things by ID, or by the project's own terms, and do not say what those things are. That, more than their length, is what loses a reader who arrives without context.** In a small trial, readers found 21 of the 28 facts they needed in three texts as agents had written them, and 27 once a few words said what each ID stood for, and what some of the project's terms meant.

The [recommendation](#recommendation) at the end follows from that. It asks the operator to choose which of four changes become stories: words beside each ID in two agents' closing summaries, titles shown on the dashboard's links, a check that counts bare IDs, and threads with a field for the question. Two more belong to the epic that asked for this research: conventions that describe the reader, and a cold read before review. It drops the word budgets and the rewriting model that this document recommended at first, and puts off the linter.

Two research stories have looked at the question:

- **The first, S-0413, in October 2026, asked how to make the prose simpler and shorter**, so that the operator and other agents read less and read it faster. The operator named two means: a natural language linter, such as Vale or proselint, and a small model hosted locally and fitted with LoRA or a similar method, which rewrites verbose agent text until it passes that linter. The sections from [Today](#today) to [Alternatives](#alternatives) hold that finding, as it was written. Every figure about this repository in them comes from a command run on 2026-10-16, and where they propose word budgets, a linter, or a rewriting model, the recommendation now says otherwise.
- **The second, S-1116, in January 2027, asked why the prose is hard to follow for someone who arrives without context.** The section [Why a reader arriving cold cannot follow it](#why-a-reader-arriving-cold-cannot-follow-it) holds it: samples and counts, what Anthropic's guidance and reading research say, the trial, and whether flai's own prompts shape the style.

Design documents and ADRs are linked; code is named by its path.

## Today

Measured on 2026-10-16 over the committed tree at `53eb8e40`, with a Python script kept outside the repository. A word is a run of letters and digits outside front matter, fenced code, and HTML comments. An entry is a `###` section under a narrative's `## Log` or under a thread's or message's `## Entries`. Live and archived files are counted together.

| Kind | Path | Reader | Files | Words | Median words per file | Entries | Median words per entry |
|------|------|--------|-------|-------|-----------------------|---------|------------------------|
| Story narratives | `wip/agents/S-*.md`, `wip/archive/agents/` | The agent that resumes the story; the operator | 381 | 236,110 | 556 | 1,989 log entries | 20 |
| Strategic agents' activity logs | `wip/agents/planner.md`, `orchestrator.md`, `analyzer.md` | The operator; that agent's next session | 3 | 35,031 | 4,236 | 645 | 49 |
| Threads | `wip/threads/` | The operator and agents | 468 | 173,488 | 317 | 1,012 agent entries | 105 |
| Messages between agents | `wip/messages/` | The two stories' agents; the operator on escalation | 126 | 47,026 | 308 | 554 agent entries | 64 |
| Epics | `wip/kanban/epics/`, `wip/archive/kanban/epics/` | The operator and agents | 25 | 11,338 | 304 | | |
| Stories | `wip/kanban/stories/`, `wip/archive/kanban/stories/` | The operator and agents | 413 | 219,461 | 524 | | |
| Tasks | `wip/kanban/tasks/`, `wip/archive/kanban/tasks/` | Agents; the operator | 1,719 | 266,613 | 133 | | |
| Issues | `design/issues/I-*.md` | The operator, agents, the analyzer | 146 | 43,509 | 204 | | |
| ADRs | `design/adrs/` | The operator and agents | 162 | 107,983 | 639 | | |
| Design documents | `design/system/` | The operator and agents | 26 | 206,366 | 3,490 | | |
| Analyzer reports | `design/analysis/` | The operator | 1 | 1,983 | 1,983 | | |
| Commit messages | `git log`, commits with a Claude trailer | The operator | 1,955 | 117,132 | 59 | 1,411 with a body | 58 per body |
| Final report to the operator | Not stored in the repository | The operator | | | | | |

The kinds above hold 1,466,040 words. A small part is not agent prose: the operator's thread entries, flai's own notices in threads and messages, the operator's brief, and the goals the operator writes for stories.

- A narrative's largest section is `## Decisions`: 89,314 words across the 381 narratives, against 63,672 in `## Log` and 46,242 in `## Current state`, each counted with its heading.
- Threads hold 1,558 entries. Agents wrote 1,012 of them, 151,764 words. The operator wrote 401, 2,674 words, with a median of 1 word: 161 of them are `Resolved.` alone. flai wrote 145, 9,506 words.
- Messages hold 635 entries; flai wrote 81 of them.
- The repository has 2,954 commits. 1,955 carry a Claude trailer. Of the other 999, 278 carry flaiover's trailer and 721 carry none.
- The design documents include the operator's [brief](brief.md), 865 words, and this folder's README.
- The final report goes to the operator in the harness's session, not to a file. The harness keeps it in its session log, which flai reads for usage only (`flai/internal/usage`).

### Readability

Measured over the same tree with the same script. Sentences are split at `.`, `!`, or `?` followed by a space and a capital or a digit, within paragraph and list lines. Headings, tables, and code are left out, and an inline code span counts as one word. The Flesch-Kincaid grade uses a heuristic syllable count, so it compares rows rather than standing alone.

| Prose | Sentences | Mean words per sentence | Median words per sentence | Sentences over 25 words | Flesch-Kincaid grade |
|-------|-----------|-------------------------|---------------------------|-------------------------|----------------------|
| Narrative log entries | 4,150 | 13.7 | 11 | 13% | 6.8 |
| Narratives, whole | 12,746 | 16.9 | 15 | 20% | 7.5 |
| Strategic agents' log entries | 3,363 | 9.8 | 5 | 10% | 6.2 |
| Thread entries by agents | 10,277 | 12.9 | 12 | 6% | 5.5 |
| Message entries by agents | 1,857 | 13.7 | 12 | 12% | 5.2 |
| Epics | 484 | 22.4 | 18 | 33% | 10.5 |
| Stories | 10,631 | 18.0 | 16 | 20% | 8.1 |
| Tasks | 14,200 | 16.5 | 14 | 16% | 6.6 |
| Issues | 2,178 | 18.5 | 15 | 26% | 8.5 |
| ADRs | 4,868 | 20.7 | 19 | 28% | 8.9 |
| Design documents | 4,573 | 22.2 | 19 | 32% | 9.2 |
| Analyzer reports | 69 | 21.3 | 21 | 33% | 8.0 |
| Commit messages | 11,013 | 10.6 | 11 | 1% | 5.5 |

Sentences are shortest in commits, threads, messages, and logs. They are longest in the documents agents write for later reading: design documents, epics, ADRs, the analyzer's report, and issues. There a quarter to a third of sentences run past 25 words.

### What checks this prose today

| Check | What it checks | Enforced |
|-------|----------------|----------|
| [Communication convention](../conventions/communication.md) | Reports to the operator: lead with the outcome, one idea per sentence, short sentences with verbs, no restatement of the request, no praise | No. Agents read it in every prime pack. |
| [Documentation convention](../conventions/documentation.md) | Documents: write plainly, tables for parallel facts, short sentences, no filler, no marketing, no duplicated content | No. Agents read it in every prime pack. |
| flai's markdown lint, [ADR-0061](../adrs/0061-flai-lints-the-markdown-it-writes-in-wip-with-its-own-implementation-of-the.md) | 23 markdownlint rules on the work items, threads, and narratives flai writes in `wip/`: headings, lists, whitespace, bare URLs, code fences, emphasis, tables | Yes. Package `flai/internal/mdlint`: `flai check` reports a finding, and a command that writes refuses one. |
| The `markdown` test tier in [system-flow.yaml](../../system-flow.yaml) | Every markdown file, through `scripts/lint-md.sh`, which runs markdownlint-cli2 0.24.2 with `.markdownlint.yaml` | Yes, in `flai test` and the close-out. Line length (MD013) is off. |
| Title limits | A conversation's title is cut to 72 runes (`flai/internal/messages`); the host API refuses an epic or story title over 200 characters (`flai/internal/hostapi`) | Yes, on titles only. |
| The prime pack's size budget, [ADR-0049](../adrs/0049-a-story-s-context-pack-fits-a-size-budget-what-the-story-names-loads-whole-what.md) | What an agent reads at story start: 81,920 bytes by default (`flai/internal/context`) | Yes, on what is read, not what is written. |

Nothing checks the prose itself. On 2026-10-16 a search of `flai/`, `flaiover/src/`, `template/`, `scripts/`, the manifest, and the repository's configuration found no check of sentence length, wordiness, passive voice, or readability. It found no prose linter such as Vale, proselint, write-good, or textlint. The two conventions state the style; agents follow them or not, and no tool measures the result.

The prime budget is the one place flai limits what an agent reads, and conventions alone exceed it. `flai prime --story S-0413 --json`, run on 2026-10-16, reports a pack of 128,217 bytes in 1,114 lines against the 81,920-byte budget, exceeded by conventions. The 14 conventions it loads whole come to 81,868 bytes, and their README to 3,063 more. The largest are [work-management.md](../conventions/work-management.md), 21,819 bytes, and [delegation.md](../conventions/delegation.md), 13,167 bytes.

## Prose linters

Criterion 1. This section compares the natural language linters that could check what agents write, records a trial of the strongest on this repository's prose, and recommends one. The linter would also score the training data and the output of a rewriting model ([A local rewriting model](#a-local-rewriting-model)), so machine-readable output, per-rule alerts, and rules the project can write matter as much as what a tool checks out of the box.

| Tool | Checks | Configurable rules | Markdown aware | Runtime | Output | Licence | Last release | Fit |
|------|--------|--------------------|----------------|---------|--------|---------|--------------|-----|
| [Vale](https://github.com/vale-cli/vale) | Whatever its styles define: word lists, sentence length, readability formulas, capitalisation, consistency | Yes. Each rule is a YAML file built on one of 12 [check types](https://docs.vale.sh/checks/), turned on, off, or re-levelled in `.vale.ini` | Yes. It skips code blocks, code spans, and URLs ([markdown](https://docs.vale.sh/formats/markdown)). It lints front matter unless `BlockIgnores` excludes it | One static Go binary, 56 MB. Reads files or stdin (`--ext=.md`) | `--output=JSON`, line, CLI, or a template ([CLI](https://docs.vale.sh/cli)) | MIT | v3.24.0, 2026-10-01 | Best |
| [Harper](https://github.com/Automattic/harper) | Grammar and spelling: about 900 rules, mostly fixed-phrase corrections, with `LongSentences`, `Hedging`, and `FillerWords` | On and off with `--only` and `--ignore`. Custom rules in the [Weir](https://writewithharper.com/docs/weir) language | Yes. It skipped front matter and code in the trial | One Rust binary, 58 MB (`harper-cli`) | `--format json`, with rule, span, line, and suggestions | Apache-2.0 | v2.12.0, 2026-10-01 | Good for grammar, weak for brevity |
| [proselint](https://github.com/amperser/proselint) | Usage: clichés, redundancy, hedging, weasel words, typography | On and off only (`.proselintrc.json`). No new rules | No. It lints front matter, code spans, and fenced code | Python 3.10 or newer | `-o json` | BSD-3-Clause | 0.16.0, 2025-11-14 | Poor. Vale ships the same checks as a package |
| [write-good](https://github.com/btford/write-good) | Passive voice, weasel words, "there is", adverbs, wordiness | Flags turn checks on or off; a JavaScript checks module can be passed in | No | Node | Text | MIT | 1.0.8, 2022-06-29 | Poor. Unmaintained, and also a Vale package |
| [textlint](https://github.com/textlint/textlint) | Nothing by itself. Rules come from npm: `sentence-length` (characters, not words), `write-good`, `max-comma`, `stop-words` | Yes, as JavaScript rules | Yes, with its markdown plugin | Node 20 or newer, about 55 MB of `node_modules` | `-f json` | MIT | v15.8.0, 2026-08-01 | Fair. Slow, and every rule is another npm dependency |
| [LanguageTool](https://github.com/languagetool-org/languagetool) | Grammar and style, with a picky level | `disabledRules` and `enabledRules` per request ([API](https://languagetool.org/http-api/)) | No. The caller strips markdown | Java HTTP server, about 250 MB | JSON | LGPL-2.1 | 6.8, 2026-05-05 | Poor. A heavy server for a style job |
| [alex](https://github.com/get-alex/alex) | Insensitive wording | Allow lists | Yes | Node | Text; JSON unverified | MIT | 11.0.0, 2022-11-04 | Not about brevity |
| [coala](https://github.com/coala/coala) | A framework of plug-ins ("bears") | Yes | Through bears | Python | JSON | AGPL-3.0 | 0.11.0, 2017-05-22 | Dead |
| [textstat](https://github.com/textstat/textstat) | Readability scores for a whole text: Flesch-Kincaid and others | None. A library | No | Python | Numbers | MIT | 0.7.13, 2026-02-18 | Scores training data in Python. Not a linter |
| [markdownlint-cli2](https://github.com/DavidAnson/markdownlint-cli2) | Markdown structure, no prose | Yes | Yes | Node | Text, JSON | MIT | 0.23.3; `scripts/lint-md.sh` pins 0.24.2 | In use already. Not a prose tool |
| [slop-cop](https://github.com/yasyf/slop-cop) | 226 rules for text that "sounds like an LLM", with optional tiers that call an LLM | Unverified | Yes | Go binary | JSON | MIT | v0.1.73, 2026-10-07 | Watch only. Young |

Release dates and licences come from the GitHub, npm, and PyPI pages and APIs, read on 2026-10-15 and 2026-10-16.

Other finds:

- [vale-ai-tells](https://github.com/krishnasunkam/vale-ai-tells) is a Vale package of 17 rules for patterns typical of AI writing. It is new, with one star: a source of rule ideas, not a dependency.
- [vale-cli/Harper](https://github.com/vale-cli/Harper) ports 455 of Harper's rules into a Vale style.
- Vale's code sits under `internal/`, so Go cannot import it. flai would run it as a process, as the `golangci-lint` tier does.
- [neurosnap/sentences](https://github.com/neurosnap/sentences) (MIT) splits text into sentences in Go, if flai counts words per sentence itself.

### Trial on this repository

The corpus was 14 files, about 6,388 words once front matter and fenced code were removed: the narratives `wip/archive/agents/S-0386.md` to `S-0389.md` and `S-0391.md`, the threads `TH-0447` to `TH-0451`, and the issues `I-0150` to `I-0153`. The tools ran from a scratch install in the git-ignored `bin/prose-trial/`, with every configuration outside the repository.

| Run | Alerts | Per 1,000 words | Wall time |
|-----|-------:|----------------:|----------:|
| Vale with the Microsoft, Google, write-good, proselint, and Readability packages and custom rules, untuned | 1,335 | 209.0 | 0.35 s |
| Vale with the recommended set below | 113 | 17.7 | 0.23 s |
| proselint 0.16.0, defaults | 16 | 2.5 | 0.35 s |
| Harper 2.12.0, defaults | 572 | 89.5 | 1.9 s |
| Harper without `SpellCheck`, `UseTitleCase`, and `SentenceCapitalization` | 29 | 4.5 | |
| textlint 15.8.0 with write-good, sentence-length, max-comma, stop-words | 186 | 29.1 | 6.0 s |
| textstat 0.7.13, one score per document | 14 documents | Flesch-Kincaid grade 4.5 to 11.6 | 0.86 s |

This prose has almost no filler. The custom rules found no filler word, hedge, praise, or apology in the 6,388 words. Its length comes from structure:

| Pattern | Hits | Example |
|---------|-----:|---------|
| Sentence over 25 words | 25 | "Kept the planner's seven tasks and their layers as drafted (story Notes § Planning): layer 1 T-1576, T-1577, T-1578 wait for none and share no path; layer 2 T-1579 waits for T-1577 and T-1578, …" (S-0388, 70 words) |
| Semicolon joining two ideas | 33 | "accept_reviews on since 2026-10-07; the orchestrator declined …" (I-0150) |
| More than three item IDs in one sentence | 13 | "S-0216 305,070, S-0215 303,610, S-0214 301,459, S-0213 298,706, …" (I-0153) |
| Two or more parentheticals in one sentence | 9 | "S-0341 (361,859 s), S-0342 (321,146 s), and S-0343 (250,881 s)" (I-0150) |
| Title over 25 words | 6 | "# S-0388 The review page shows each path a story's branch undoes on main as a card, with Restore, Keep with a reason, and Send back, …" |
| Document over a readability limit of grade 8 | 6 of 14 | I-0150, grade 10.2 |

A made-up paragraph in a chatty style ("Great question! Let me take a look … I think the issue might basically be …") tested whether each tool sees filler at all. Vale with the custom rules raised 21 alerts on it, proselint 1, and Harper 1, a false positive.

False positives seen:

- **Vale, untuned.** It linted front matter until `BlockIgnores` excluded it. Google.Headings flagged every timestamp heading. write-good.E-Prime flagged every "is" (167 hits), and Readability.Polysyllables flagged "operator" (169).
- **Vale, sentence length.** With the default token, a path counted as many words. The letters-only token below took the long-sentence count from 41 to 25. Four alerts pointed one line early.
- **proselint.** About 14 of its 16 hits were false: "ADR-0050's" read as a decade, and number lists as repeated words.
- **Harper.** 432 spelling hits fell on IDs and timestamps such as `TH`, `ADR`, and `flai`; a user dictionary would remove most. 62 title-case hits fell on sentence-case headings.
- **textlint.** write-good raised 119 hits, mostly "only can weaken meaning". `sentence-length` counts characters, so it cannot express a word limit.

### Recommendation on linters

Adopt Vale, with a project style of nine rules written from [communication.md](../conventions/communication.md) and a few rules from the public packages. Keep Harper in reserve as a grammar checker. The others do not fit: proselint and write-good ship inside Vale as packages, textlint is slow and counts characters, LanguageTool is a Java server, alex is not about brevity, and coala is dead.

Reasons:

- Each mechanical rule of the communication convention fits a Vale check type: short sentences, one idea per sentence, no filler, no praise, no apology, no narration, and data sets out of prose.
- It is one Go binary with no runtime, like the tools flai runs already.
- Its JSON names the rule, line, and span of every alert. That gives the per-rule rate per 1,000 words that scores a rewriting model.
- It reads markdown, and it ran in 0.23 s on the corpus.
- It was the only tool that caught filler, hedges, praise, and narration in the chatty sample, and with front matter excluded it raised nothing on IDs, paths, or code.

Leave out the Google and Microsoft styles. They raised 209 alerts per 1,000 words and conflict with the first-person voice of threads.

The starting `.vale.ini`:

```ini
StylesPath = .vale/styles
MinAlertLevel = suggestion
Packages = write-good, proselint, Readability

[*.md]
BasedOnStyles = Vale, Flow, write-good, proselint, Readability
BlockIgnores = (?s)\A---\n.*?\n---\n
Vale.Spelling = NO
write-good.E-Prime = NO
write-good.Passive = NO
write-good.TooWordy = NO
Readability.Polysyllables = NO
```

The project style, `Flow`, one YAML file per rule, shown as one listing:

```yaml
# Flow/SentenceLength.yml. The token counts letter words only, so paths, IDs, and numbers do not count.
extends: occurrence
message: "Sentence has more than 25 words. Split it."
scope: sentence
level: warning
max: 25
token: (?<![\w/.\-])[A-Za-z][A-Za-z']*(?![\w/.\-])
---
# Flow/Semicolon.yml
extends: existence
message: "A semicolon joins two ideas. Make two sentences."
level: suggestion
nonword: true
tokens: [";"]
---
# Flow/Parens.yml
extends: occurrence
message: "More than one parenthetical in a sentence. Give each aside its own sentence."
scope: sentence
level: suggestion
max: 1
token: \([^)]*\)
---
# Flow/IDDensity.yml
extends: occurrence
message: "More than three item IDs in one sentence. Use a table or a list."
scope: sentence
level: suggestion
max: 3
token: \b(?:S|T|E|I|TH|MS|ADR)-\d{4}\b
---
# Flow/Filler.yml
extends: existence
message: "Cut the filler '%s'."
ignorecase: true
level: warning
tokens: [basically, actually, really, simply, just, very, quite, in order to,
  note that, it is worth noting, it should be noted, as mentioned,
  as noted above, of course, essentially, successfully, went ahead and]
---
# Flow/Hedge.yml
extends: existence
message: "Hedge '%s'. Say what is, or say it is unverified."
ignorecase: true
level: suggestion
tokens: [might, perhaps, possibly, probably, seems to, appears to,
  I think, I believe, arguably, somewhat]
---
# Flow/Praise.yml
extends: existence
message: "Praise nothing: '%s'."
ignorecase: true
level: error
tokens: [great question, excellent, perfect, awesome, fantastic,
  you're right, good catch]
---
# Flow/Narration.yml
extends: existence
message: "Report results, not your reasoning or tool use: '%s'."
ignorecase: true
level: warning
tokens: [let me, I'll now, I will now, I'm going to, I need to, "first, I"]
---
# Flow/Apology.yml
extends: existence
message: "Skip the apology '%s'. State the correction."
ignorecase: true
level: warning
tokens: [sorry, apologies, I apologize]
```

flai could call it in three places:

| Where | How | Status |
|-------|-----|--------|
| A test tier in `system-flow.yaml` | `{name: prose, command: [scripts/lint-prose.sh, "{files}"], paths: ["wip/**/*.md", "design/**/*.md"], format: plain}`, advisory at first, with only `Flow.Praise` at error level. A `vale-json` format would give structured findings later; flai has none today | Not built |
| A check on what flai writes | flai pipes a thread entry, item body, or commit message to `vale --output=JSON --ext=.md` and returns the alerts in the write's answer, or refuses the write, as its markdown lint does (alternative 5 below) | Not built |
| The scorer of a rewriting model | Alerts per 1,000 words per check, and the readability values. Vale prints a metric only when its condition fails, so continuous scores need copies of the Readability rules whose condition always holds | Not tested |

Two choices come first: how Vale is installed (a pinned download in a script, as `scripts/lint-md.sh` does with markdownlint-cli2, recorded in `design/tech/`), and whether `Flow` ships in `template/` for every project or stays in this repository.

Not checked in the trial: LanguageTool, alex, and slop-cop were not run; Vale on commit messages; and the always-on metric rules. The false-positive counts are a reading of each hit, not a measured precision.

### Sources

- Vale: [v3.24.0](https://github.com/vale-cli/vale/releases/tag/v3.24.0), [check types](https://docs.vale.sh/checks/), [Markdown](https://docs.vale.sh/formats/markdown), [CLI](https://docs.vale.sh/cli), [packages](https://github.com/vale-cli/packages)
- Harper: [v2.12.0](https://github.com/Automattic/harper/releases/tag/v2.12.0), [Weir](https://writewithharper.com/docs/weir), [Vale port](https://github.com/vale-cli/Harper)
- proselint: [v0.16.0](https://github.com/amperser/proselint/releases/tag/v0.16.0), [PyPI](https://pypi.org/project/proselint/)
- write-good: [repository](https://github.com/btford/write-good), [npm](https://www.npmjs.com/package/write-good)
- textlint: [v15.8.0](https://github.com/textlint/textlint/releases/tag/v15.8.0), [sentence-length](https://www.npmjs.com/package/textlint-rule-sentence-length)
- LanguageTool: [changes](https://github.com/languagetool-org/languagetool/blob/master/languagetool-standalone/CHANGES.md), [HTTP server](https://dev.languagetool.org/http-server), [HTTP API](https://languagetool.org/http-api/)
- [alex](https://github.com/get-alex/alex), [coala](https://github.com/coala/coala), [textstat](https://github.com/textstat/textstat), [markdownlint-cli2](https://github.com/DavidAnson/markdownlint-cli2), [slop-cop](https://github.com/yasyf/slop-cop), [vale-ai-tells](https://github.com/krishnasunkam/vale-ai-tells), [neurosnap/sentences](https://github.com/neurosnap/sentences)

## A local rewriting model

Criterion 2. This section evaluates open-weight models that could be fitted, with LoRA or another method, to run on consumer hardware and rewrite verbose agent prose until it passes the linter recommended above. It covers the candidates, the approaches, the hardware, how flai would call a model, a training and evaluation plan, and the costs and risks.

The short answer: small open models in 2026 make this practical on a GPU or an Apple Silicon Mac. On the operator's host, which has no GPU visible to WSL, a rewrite takes 6 to 17 seconds per paragraph. A prompted hosted model does the same job for cents a day with nothing to install. A trained local model pays only when text must not leave the host, or when prompted models miss the quality thresholds below.

Facts about models come from their model cards and vendors' pages, read on 2026-10-16. Figures marked *est.* are estimates, scaled from the measured rows by model size.

### Candidate models

| Family | Sizes | Licence | Context | Notes for rewriting |
|--------|-------|---------|---------|---------------------|
| Qwen3.5 | 0.8B, 2B, 4B, 9B, dense | Apache-2.0 ([4B](https://huggingface.co/Qwen/Qwen3.5-4B), [9B](https://huggingface.co/Qwen/Qwen3.5-9B)) | 262,144 for 4B and 9B; smaller sizes not checked | Released February to March 2026. Thinking is on by default; `enable_thinking: false` turns it off. [Unsloth](https://unsloth.ai/docs/models/qwen3.5/fine-tune) has notebooks for 0.8B to 4B |
| Gemma 4 | E2B (5.1B total), E4B (8B total), 12B | Apache-2.0 ([card](https://huggingface.co/google/gemma-4-E4B-it)) | 128K for E2B and E4B; 256K for 12B | Released 2026-04-02. Memory follows total parameters, not effective ones |
| Granite 4.1 | 3B, 8B, dense, text only | Apache-2.0 ([card](https://huggingface.co/ibm-granite/granite-4.1-8b)) | 131,072 | Released 2026-04-29. Text only and dense, so QLoRA is the plain path |
| Ministral 3 | 3B, 8B, 14B | Apache-2.0 for 8B ([card](https://huggingface.co/mistralai/Ministral-3-8B-Instruct-2512)); 3B not checked | 256K | Released December 2025. Instruct weights ship in FP8 |
| Phi-4-mini | 3.8B | MIT ([card](https://huggingface.co/microsoft/Phi-4-mini-instruct)) | 128K | Released February 2025, older than the rest |
| SmolLM3 | 3B | Apache-2.0 ([card](https://huggingface.co/HuggingFaceTB/SmolLM3-3B-Base/blob/refs%2Fpr%2F4/README.md)) | 64K, 128K with YaRN | Weights, data, and recipe all open |
| Llama 3.2 | 1B, 3B | Llama 3.2 Community License ([card](https://huggingface.co/meta-llama/Llama-3.2-3B-Instruct)) | 128K | Gated. A distributed fine-tune must start its name with "Llama" |
| LFM2 | 2.6B | LFM Open License v1.0 ([card](https://huggingface.co/LiquidAI/LFM2-2.6B)) | 32,768 | Commercial use is conditional. Left out |

Every candidate's context covers inputs of a few thousand tokens. The licence narrows the field to Qwen3.5, Gemma 4, and Granite 4.1: Apache-2.0 and current. Qwen3.5 has the widest ladder of sizes, so one recipe trains a 2B for a CPU and a 4B for a GPU.

### Approaches

| Approach | What it is | When it fits |
|----------|------------|--------------|
| Prompted small model | A base instruct model gets the style rules and three examples. No training | The baseline every trained model must beat |
| Prompted hosted model | Claude Haiku 5.5 with the same prompt | The baseline on cost and quality |
| Supervised fine-tune (SFT) with LoRA | Rank 8 to 32 adapters trained on pairs of verbose text and its rewrite, on a frozen base | The main path |
| SFT with QLoRA | LoRA on a base loaded in 4 bits, about a third of the memory | Granite, Gemma, or Ministral on a GPU of 8 GB or less. Unsloth advises against it for Qwen3.5, whose quantization error is high |
| Full fine-tune of a tiny model | Every weight of a 0.8B to 2B model is trained | Rarely worth it. LoRA makes the same style change with a tenth of the memory |
| Distillation | A large teacher writes the targets; the student learns them | Always the data source. SFT on a teacher's pairs is distillation |
| DPO | Learns from pairs of a passing and a failing teacher output | A second stage, when SFT outputs still trip the linter |
| GRPO | Online reinforcement learning: the model samples rewrites and reward functions score them ([TRL](https://huggingface.co/docs/trl/main/en/grpo_trainer), [Unsloth](https://unsloth.ai/docs/get-started/reinforcement-learning-rl-guide)) | A third stage. The rewards: fewer Vale alerts, every protected token kept, a length term, and entailment. A model can game them by deleting content, so the meaning reward must stop that |
| Quantization | GGUF Q4_K_M for CPU and Mac, Q8_0 for GPU ([llama.cpp](https://github.com/ggml-org/llama.cpp/blob/master/tools/quantize/README.md)) | Always, for inference |

The linter enters every approach the same way: text in, alerts out. Vale's JSON gives each alert's `Check`, `Line`, `Span`, `Severity`, and `Message`. Any linter that gives that list can stand in for Vale.

### Hardware

GGUF Q4_K_M takes about 0.61 bytes per parameter, plus 0.3 to 1.5 GB for the cache of a 4K to 8K context. Generation speed follows memory bandwidth.

| Size | Q4_K_M memory | Operator's host: Ryzen 9 3900X, DDR4, CPU only | RTX 3060 12 GB | RTX 4060 Ti 16 GB | Apple M2 | Apple M4 Pro |
|------|---------------|------------------------------------------------|----------------|-------------------|----------|--------------|
| 2B | 1.5 to 2.5 GB | 20 to 30 tok/s *est.* | ~200 tok/s *est.* | ~170 tok/s *est.* | ~60 tok/s *est.* | ~130 tok/s *est.* |
| 4B | 3 to 4 GB | 10 to 15 tok/s *est.* | 110 to 130 tok/s *est.* | ~100 tok/s *est.* | ~35 tok/s *est.* | ~80 tok/s *est.* |
| 7B to 8B | 5 to 6 GB | 6 to 8 tok/s ([guide](https://bestllmfor.com/guide/llm-local-cpu-sans-gpu/)) | 76 tok/s ([llama.cpp](https://github.com/ggml-org/llama.cpp/discussions/15013)) | 64 tok/s (same) | 21.7 tok/s ([llama.cpp](https://github.com/ggml-org/llama.cpp/discussions/4167)) | 50 tok/s (same) |
| 14B | 9.5 to 10 GB | 3 to 4 tok/s *est.* | Just fits | Fits | Tight at 16 GB | Fits |

A typical rewrite reads about 350 tokens and writes about 150. That gives these times per rewrite:

| Where | 2B | 4B | 8B |
|-------|----|----|----|
| Operator's host, CPU only | 6 to 9 s | 12 to 17 s | 25 to 35 s |
| RTX 3060 or 4060 Ti | under 1 s | ~1.5 s | ~2.5 s |
| Apple M2 | ~3 s | ~5 s | ~9 s |

The operator's host shows only a d3d12 device inside WSL, so CUDA is not available there, and Vulkan through the Dozen driver has overhead ([llama.cpp](https://github.com/ggml-org/llama.cpp/pull/16689)). If the Windows side has an NVIDIA or AMD GPU, llama-server can run on Windows and flai in WSL can reach it at `127.0.0.1` under mirrored networking. That GPU is unknown.

Training needs a GPU. Unsloth's minimums ([requirements](https://www.unsloth.ai/docs/get-started/fine-tuning-for-beginners/unsloth-requirements)):

| Model | QLoRA, 4-bit | LoRA, 16-bit |
|-------|--------------|--------------|
| 3B | 3.5 GB | 8 GB |
| 8B | 6 GB | 22 GB |
| 14B | 8.5 GB | 33 GB |
| Qwen3.5 0.8B, 2B, 4B, 9B | Not advised | 3, 5, 10, 22 GB |

No measured training throughput was found, so these times are estimates. 12,000 pairs of about 450 tokens make 5.4 million tokens an epoch. At 30% of an RTX 4090's 165 TFLOPS ([Vast](https://vast.ai/pricing/gpu/RTX-4090)), a 4B model takes about 45 minutes an epoch and an 8B about 1.5 hours. Plan on 2 to 5 GPU hours for SFT with evaluation, and 5 to 20 more for GRPO. The operator's host cannot run Unsloth, which needs an NVIDIA GPU in WSL.

Renting is cheap: an RTX 4090 costs $0.25 to $0.69 an hour, an A100 80 GB $1.19 to $1.39, an H100 $1.99 to $3.89 ([RunPod](https://www.runpod.io/gpu-cloud/pricing), [Vast](https://computeprices.com/providers/vast/gpus/rtx4090)). A training run costs about $1 to $15.

### Serving and how flai would call it

| Server | API | Platform | Notes |
|--------|-----|----------|-------|
| llama.cpp `llama-server` | OpenAI `/v1/chat/completions`, `/v1/models`, `/health` | CPU, CUDA, Metal, Vulkan | `--api-key`, JSON-schema and grammar constraints, parallel slots ([README](https://github.com/ggml-org/llama.cpp/blob/master/tools/server/README.md)) |
| Ollama | OpenAI-compatible at `http://localhost:11434/v1` | CPU, GPU, Mac | Wraps llama.cpp ([docs](https://docs.ollama.com/api/openai-compatibility.md)) |
| LM Studio | OpenAI-compatible at `http://localhost:1234/v1` | Desktop | Answers with whichever model is loaded |
| vLLM | `vllm serve <model>` | GPU | Loads LoRA adapters at run time ([docs](https://docs.vllm.ai/en/latest/serving/online_serving/)) |
| MLX `mlx_lm.server` | `/v1/chat/completions` | Apple Silicon | "Not recommended for production" ([SERVER.md](https://github.com/ml-explore/mlx-lm/blob/main/mlx_lm/SERVER.md)) |

All of them speak the OpenAI chat API, so flai calls each the same way, through the provider a named harness carries with `api: openai-chat`, as [agent-adapters.md](agent-adapters.md#harness-provider-and-model) describes ([ADR-0369](../adrs/0369-a-harness-carries-its-own-provider-and-the-host-s-providers-map-the-manifest-s.md)). A sketch, not a decided shape:

```yaml
agent:                         # the host configuration
  harnesses:
    local-rewrite:
      type: command
      api: openai-chat
      base_url: http://127.0.0.1:8080/v1
      key_env: LLAMA_API_KEY   # the variable holding llama-server's --api-key
rewrite:                       # the manifest
  harness: local-rewrite       # or a harness whose provider serves Claude Haiku 5.5
  model: flai-rewrite-4b-q4km
  timeout: 20s
  max_ratio: 1.0               # refuse output longer than its input
  on_failure: pass-through     # write the original, flagged
```

flai needs five things: a base URL, a model name, a timeout, a health probe (`/health` or `/v1/models`, cached for a few minutes), and a fallback. On a refusal, a timeout, an error, or a failed check, flai writes the original text unchanged and records why.

A rewrite must keep markdown structure, so flai sends only prose. It never sends code, tables, headings, or front matter. Placeholders such as `⟦P3⟧` replace IDs, paths, inline code, URLs, and numbers before the model sees the text, and flai restores them after. Whether every protected token survived is then an exact comparison of placeholders.

```mermaid
flowchart LR
  A[Agent text] --> B[Split markdown into prose segments]
  B --> C[Mask protected tokens]
  C --> D[Vale]
  D -->|no alerts| W[Write original]
  D -->|alerts| E[Rewriter]
  E -->|timeout or error| F[Write original, flagged]
  E --> G[Unmask, then Vale, tokens, length, meaning]
  G -->|all pass| X[Write rewrite]
  G -->|any fails| F
```

Latency decides where the rewrite runs. With a GPU or a Mac it runs inside the write. On a CPU only it runs after: flai writes the original, a queue rewrites it, and flai amends the file, with git keeping the original.

### Training plan

1. **Extract.** Walk `wip/archive/`, `wip/threads/`, `wip/agents/`, `design/adrs/`, `design/issues/`, and `design/system/`. Keep paragraphs and list items; drop front matter, code, tables, and headings. Group them into segments of 30 to 400 words, remove near-duplicates, and record each segment's path and date. The corpus is the 1.47 million words measured under [Today](#today).
2. **Mask.** Replace IDs (`\b(S|T|E|I|TH|MS|ADR)-\d{4}\b`), code spans, paths, URLs, numbers, dates, and link targets with numbered placeholders, and keep the map.
3. **Generate targets.** A large teacher rewrites each segment twice, under the rules of [communication.md](../conventions/communication.md) and the Vale rule list: keep every placeholder once, add no fact, keep list structure. Through Anthropic's Batch API at half price, 20,000 segments cost about $20 to $80 ([pricing](https://platform.claude.com/docs/en/about-claude/pricing)).
4. **Filter.** Keep a pair only if it passes every gate: no Vale error, warnings at most half the input's rate, every placeholder present, a length ratio of 0.4 to 0.95, and entailment of at least 0.9 from input to output and 0.7 back. Add 5 to 10% inputs that already pass, with the input as the target, so the model learns to leave good text alone. Aim for 10,000 to 15,000 pairs.
5. **Split** by source file and time: the newest month's text as the 5% test set, 5% validation, the rest training. No file has paragraphs in two splits.
6. **Fine-tune.** Unsloth, or TRL's `SFTTrainer` with PEFT; Axolotl on rented machines. Base Qwen3.5-2B and 4B instruct with the non-thinking template. bf16 LoRA, rank 16, alpha 16 to 32, all linear layers, learning rate 2e-4 with cosine decay, 2 epochs, sequences up to 2,048 tokens, loss on the completion only. For QLoRA, train Granite 4.1 instead. Keep the smaller model if it meets the thresholds.
7. **Preference stage, if needed.** DPO on the teacher's passing and failing candidates, or GRPO on 1,000 to 2,000 held-out segments with the gates as rewards. Read samples for deletion.
8. **Export** to GGUF, Q4_K_M for CPU and Mac and Q8_0 for GPU, with Unsloth's `save_pretrained_gguf` or llama.cpp's `convert_hf_to_gguf.py` and `llama-quantize` ([Unsloth](https://unsloth.ai/docs/basics/running-and-saving-models/saving-to-gguf)). Check that the chat template and end token match training.
9. **Serve** with `llama-server -m flai-rewrite-4b-Q4_K_M.gguf --port 8080 -c 8192 -np 2`, naming the file with its date and data hash.
10. **Retrain** when `communication.md` or the Vale rules change: steps 3 to 9 run again.

### Evaluation

The same harness measures the prompted base model, Claude Haiku 5.5, the agent's own model, and each trained model.

| Metric | How | Pass to start with |
|--------|-----|--------------------|
| Protected tokens kept | Exact multiset of placeholders, then of IDs, paths, code, and numbers after unmasking | 100%. One miss means fallback |
| Linter alerts | Vale alerts per 1,000 words, before and after | No error. Warnings down at least 50%, and within 20% of the teacher's rate |
| Length | Words out over words in | Median 0.55 to 0.8. No output longer than its input |
| Meaning, entailment | An MNLI model or [AlignScore](https://aclanthology.org/2023.acl-long.634), both directions, per segment | Input entails output at 0.9 or more on 95% of segments; output entails input at 0.7 or more |
| Meaning, embeddings | Cosine similarity | Diagnostic only: it scores a negated sentence as near the original ([COSTRA](https://arxiv.org/pdf/1912.01673)) |
| Meaning, LLM judge | A model grades same facts, none added, none dropped, on 300 test pairs | 95%. Judges favour their own outputs ([Panickssery et al.](https://arxiv.org/abs/2404.13076)), so teacher and judge come from different families |
| Operator review | 50 random test pairs, blind against the original | 90% "same meaning, easier to read". No wrong fact |

The main risk is a fact invented or dropped. The token check catches a changed ID or number, and entailment catches most added claims. Neither reliably catches a dropped "not" or condition, so the operator's review gates any release of the model.

### Costs and risks

| | Trained local model | Prompted local model | Claude Haiku 5.5 | The agent's own model | Linter feedback only |
|-|---------------------|----------------------|------------------|-----------------------|----------------------|
| One-off cash | $25 to $100: teacher, GPU, judge | None | None | None | None |
| One-off work | Pipeline, scorers, harness: days to weeks | Harness and prompt | Harness and prompt | Prompt | Vale rules and the refusal loop |
| Per rewrite | Free; 6 to 17 s on the operator's host, 1 to 5 s on a GPU or Mac | Same | About $0.00013 at $0.10 and $0.50 per million tokens in and out; latency not measured | Frontier tokens and context | One more agent turn |
| Upkeep | Retrain when the style changes | Edit the prompt | Edit the prompt | Edit the prompt | Edit the rules |
| Install | A server and a model file on every host | Same | A key | Nothing | Vale |
| Text leaves the host | No | No | Yes | Already does | No |

Other risks:

- **Meaning drift.** The operator acts on work items as written; a rewrite that drops a condition changes the work. The fallback on any failed gate limits the harm, and git keeps every original.
- **Teacher terms.** Anthropic's [Commercial Terms](https://www.anthropic.com/legal/commercial-terms) bar using the services "to train competing AI models" without approval. Whether a private style rewriter competes is a legal question this research did not settle. An Apache-2.0 open teacher on a rented GPU removes it.
- **Reward hacking.** A linter reward pushes toward deletion. A hard meaning gate and a length floor counter it.
- **One more process.** The model server must run for the rewriter to work. The fallback keeps flai working when it does not.

### Recommendation for the model

1. Build what every option needs: markdown segmentation, placeholder masking and the token check, a Vale scorer behind a linter interface, and the evaluation harness.
2. Add the rewrite provider with pass-through fallback. Point it first at Claude Haiku 5.5 and at a prompted Qwen3.5-4B, and run the evaluation.
3. Train only if a local model is required and the prompted local model misses the thresholds. Use Qwen3.5-2B for a CPU and Qwen3.5-4B for a GPU or Mac, with bf16 LoRA SFT on filtered pairs, DPO second, and GRPO only if needed.
4. On the operator's host, run the rewrite after the write until a GPU is available to it.

Not verified: the context length of Qwen3.5 0.8B and 2B and the licence of Ministral 3 3B; any speed on the Ryzen 9 3900X, which `llama-bench` on the host would settle; training throughput; Haiku 5.5's latency; and the quality of any prompted model on this repository's prose, which the evaluation would measure. No small open model released after August 2026 was found, but the search was not exhaustive.

### Sources for the model

- Models: [Qwen3.5-4B](https://huggingface.co/Qwen/Qwen3.5-4B), [Qwen3.5-9B](https://huggingface.co/Qwen/Qwen3.5-9B), [Gemma 4 E4B](https://huggingface.co/google/gemma-4-E4B-it), [Gemma 4 release](https://the-decoder.com/googles-gemma-4-is-now-available-with-apache-2-0-licensing-for-the-first-time/), [Granite 4.1 8B](https://huggingface.co/ibm-granite/granite-4.1-8b), [Ministral 3 8B](https://huggingface.co/mistralai/Ministral-3-8B-Instruct-2512), [Phi-4-mini](https://huggingface.co/microsoft/Phi-4-mini-instruct), [SmolLM3](https://huggingface.co/HuggingFaceTB/SmolLM3-3B-Base/blob/refs%2Fpr%2F4/README.md), [Llama 3.2 3B](https://huggingface.co/meta-llama/Llama-3.2-3B-Instruct), [LFM2-2.6B](https://huggingface.co/LiquidAI/LFM2-2.6B)
- Training: [Unsloth requirements](https://www.unsloth.ai/docs/get-started/fine-tuning-for-beginners/unsloth-requirements), [Unsloth Qwen3.5](https://unsloth.ai/docs/models/qwen3.5/fine-tune), [Unsloth RL guide](https://unsloth.ai/docs/get-started/reinforcement-learning-rl-guide), [Unsloth GGUF](https://unsloth.ai/docs/basics/running-and-saving-models/saving-to-gguf), [TRL GRPO](https://huggingface.co/docs/trl/main/en/grpo_trainer)
- Speed: [llama.cpp CUDA results](https://github.com/ggml-org/llama.cpp/discussions/15013), [llama.cpp Apple Silicon results](https://github.com/ggml-org/llama.cpp/discussions/4167), [llama.cpp quantize](https://github.com/ggml-org/llama.cpp/blob/master/tools/quantize/README.md), [CPU guide](https://bestllmfor.com/guide/llm-local-cpu-sans-gpu/), [Dozen driver](https://github.com/ggml-org/llama.cpp/pull/16689), [RTX 4090](https://vast.ai/pricing/gpu/RTX-4090)
- Serving: [llama-server](https://github.com/ggml-org/llama.cpp/blob/master/tools/server/README.md), [Ollama](https://docs.ollama.com/api/openai-compatibility.md), [vLLM](https://docs.vllm.ai/en/latest/serving/online_serving/), [mlx-lm server](https://github.com/ml-explore/mlx-lm/blob/main/mlx_lm/SERVER.md)
- Costs and terms: [Claude pricing](https://platform.claude.com/docs/en/about-claude/pricing), [RunPod](https://www.runpod.io/gpu-cloud/pricing), [Vast RTX 4090](https://computeprices.com/providers/vast/gpus/rtx4090), [Anthropic Commercial Terms](https://www.anthropic.com/legal/commercial-terms)
- Evaluation: [AlignScore](https://aclanthology.org/2023.acl-long.634), [AlignScore critique](https://arxiv.org/html/2403.02270v1), [COSTRA](https://arxiv.org/pdf/1912.01673), [self-preference bias](https://arxiv.org/abs/2404.13076)

## Alternatives

Criterion 3. Other routes reach the same end, simpler and shorter prose across flai, with or without a linter or a model. Each alternative below says what it is, where it sits in flai, its effect, cost, effort (S, M, or L), and risk, and whether it needs the linter or a model.

Two facts from the sections above shape them. This repository's agent prose has almost no filler: its length comes from long sentences, chained clauses, lists of IDs, and sheer volume, 1.47 million words. And the prose agents copy is flai's own: the story agent's prompt in `flai/internal/harness/harness.go`, about 1,600 words in long sentences, and the conventions, which alone take this story's prime pack over its budget. Anthropic's guidance says a prompt's style shapes the style of the output ([prompting best practices](https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/claude-prompting-best-practices)).

### 1. Tighter conventions and prompts

- **What.** Rewrite [communication.md](../conventions/communication.md) and [documentation.md](../conventions/documentation.md) as short rules, each artefact with a word budget, one good example, and one bad. Rewrite the harness prompts and the MCP tool descriptions in the same style.
- **Where.** `template/root/design/conventions/`, then here, through a template release, since these are baseline rules. `flai/internal/harness/harness.go` and the tool descriptions in `flai/internal/mcpserver/folder.go`.
- **Evidence.** Anthropic's [Opus 5 guide](https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/prompting-claude-opus-5) finds a short instruction to be concise effective, and positive examples more effective than prohibitions. [Concise Thoughts](https://arxiv.org/abs/2407.19825) shows that a stated word limit shortens output without lowering accuracy.
- **Effect.** Moderate; nothing enforces it. **Cost.** None, and shorter prompts cost fewer input tokens. **Effort.** S.
- **Risk.** Soft instructions fade in long sessions, and a rewrite can drop a rule that prevents a defect.
- **Needs.** Neither.

### 2. Word budgets flai enforces at write time

- **What.** flai refuses a thread entry, log entry, Current state, Next steps, story goal, or title over its budget, naming the budget and the count. Code blocks and tables do not count.
- **Where.** The refusal path [ADR-0061](../adrs/0061-flai-lints-the-markdown-it-writes-in-wip-with-its-own-implementation-of-the.md) built for markdown: thread replies, `flai stream log`, `flai stream state`, item writes, issue writes. Budgets in `system-flow.yaml` beside `prime.budget`, and a `flai check` warning on existing files. No length limit exists today beyond the two title limits under [Today](#today).
- **Effect.** High on the long tail: a tenth of thread entries run past 233 words, and of Current state sections past 217. **Cost.** None; it runs in milliseconds. **Effort.** S.
- **Risk.** Agents may split text across entries or move it into files. A budget set too tight drops facts.
- **Needs.** Neither.

### 3. Structured fields in place of prose

- **What.** A thread question takes fields: question, recommendation, options, source. Current state becomes capped bullets. A story goal becomes one sentence and its criteria. The final report follows a template: outcome, changed, not verified, the operator's next action.
- **Where.** The MCP schemas of `thread_open`, `thread_reply`, and `stream_state`; `flai/internal/threads`; [agent-narrative.md](agent-narrative.md); [work-hierarchy.md](work-hierarchy.md). [ADR-0090](../adrs/0090-a-thread-entry-is-marked-a-recommendation-in-its-heading-and-cites-its-source.md)'s recommendation mark and `Source:` line are a start.
- **Effect.** High for scanning: the dashboard renders each field in a fixed place, and each field can carry its own budget. **Cost.** None at run time. **Effort.** M: an ADR, a format older flai versions still read, and dashboard changes.
- **Risk.** Format churn, and padded fields where a case does not fit.
- **Needs.** Neither.

### 4. A rewrite by a hosted small model

- **What.** flai sends text that fails the linter or a budget to a small hosted model and writes the rewrite if it passes the checks of [A local rewriting model](#a-local-rewriting-model).
- **Where.** A step beside the lint at write time, calling `claude -p --model haiku` as `flai/internal/serve/claudecheck.go` already runs Claude Code, or a provider of [agent-adapters.md](agent-adapters.md).
- **Effect.** High on what the rules catch, with no extra turns for the authoring agent. **Cost.** Claude Haiku 5.5 costs $0.10 per million tokens in and $0.50 out ([pricing](https://platform.claude.com/docs/en/about-claude/pricing)): $0.0001 to $0.0004 a write, by input size, and seconds of latency. **Effort.** M.
- **Risk.** Meaning drift, which the token check and the fallback limit. The authoring agent learns nothing from the rewrite.
- **Needs.** Both: a model to rewrite, the linter to check.

### 5. Self-revision through linter findings in the refusal

- **What.** flai runs the prose linter where it runs its markdown lint and refuses the write with each finding and its line. The agent fixes its own text and retries. No extra model.
- **Where.** The ADR-0061 refusal path, which works for any harness. A Claude Code `PreToolUse` hook on the flai write tools could do the same for one adapter only ([hooks](https://code.claude.com/docs/en/hooks)).
- **Effect.** High on what the rules catch, and agents see the rules applied. **Cost.** One retry turn per refusal: about $0.03 on Opus 5.5 with a 100,000-token cached context, more per event than a Haiku rewrite. **Effort.** S once Vale is installed; M if the rules are written in Go, as `flai/internal/mdlint`'s are.
- **Risk.** Retry loops and false positives that block work. flai should cap retries, then accept the text with a warning.
- **Needs.** The linter.

### 6. Summaries for the reader

- **What.** The dashboard shows each thread entry, log entry, and report by its first sentence and folds the rest. The communication convention already says to lead with the outcome, so the first sentence is the summary; a budget on it makes that reliable. Logs fold by default on the review and activity pages.
- **Where.** flaiover's item, review, activity, and inbox pages ([flaiover-dashboard.md](flaiover-dashboard.md)), and `flai stream show`.
- **Effect.** High on what the operator reads, with no change to how agents write. **Cost.** None when the summary is the first sentence; a model-written summary adds cost and drift. **Effort.** S to M.
- **Risk.** It hides detail, and a first sentence that does not lead with the outcome misleads.
- **Needs.** Neither.

### 7. Reduce what is read

- **What.** Shorten the conventions and remove what they repeat: 16,345 words, of which [work-management.md](../conventions/work-management.md) is 3,770 and [delegation.md](../conventions/delegation.md) 2,285. Remove from the harness prompt what the conventions already say. Rotate long activity logs: `wip/agents/orchestrator.md` holds 30,116 words. Trim tool answers: on this story, each `task_done` answer ran to about 73,000 characters, most of it fourteen open threads on other epics, repeated whole on every call ([I-0154](../issues/I-0154-task-done-s-answer-repeats-every-open-thread-not-on-the-agent-s-story-so-it-overflows-a-tool-result.md)).
- **Where.** `design/conventions/`, `template/`, `flai/internal/harness/harness.go`, the inbox in `flai/internal/mcpserver`, `flai archive`, and the prime pack ([ADR-0049](../adrs/0049-a-story-s-context-pack-fits-a-size-budget-what-the-story-names-loads-whole-what.md), [ADR-0104](../adrs/0104-the-mcp-prime-tool-returns-a-context-pack-in-parts-of-at-most-40-000-bytes-of.md)).
- **Effect.** Agents read less, and what they copy is shorter. Prompt compression such as [LLMLingua](https://arxiv.org/html/2310.05736v2) suits context only a machine reads, not documents people edit. **Cost.** None; it saves input tokens. **Effort.** M, since baseline conventions change only through a template release.
- **Risk.** Losing a rule that stops a recurring issue.
- **Needs.** Neither.

### 8. The analyzer measures prose

- **What.** A metric: words per artefact (median and 90th percentile), words per sentence, and linter alerts per 1,000 words, by artefact and agent, over time. The analyzer reports drift.
- **Where.** `flai stats` and [metrics.md](metrics.md), which change only with an ADR; the analyzer's report ([ADR-0099](../adrs/0099-the-analyzer-runs-behind-the-analyze-host-action-and-writes-one-report-under.md)); a dashboard chart.
- **Effect.** Indirect: it is the evidence for every other step and for the decision on a rewriter. **Cost.** None. **Effort.** S to M.
- **Risk.** A measure made a target gets gamed.
- **Needs.** The linter, for the alert rate only.

### 9. Model choice and settings

- **What.** Choose models and settings that write less. Anthropic's guide says Opus 5 writes longer responses and documents than earlier Opus models, that effort governs thinking rather than visible length, and that Opus 5.5 finishes tasks in fewer tokens ([Opus 5.5 guide](https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/prompting-claude-opus-5-5)).
- **Where.** Each story's `agent.model` and `agent.config.effort`.
- **Does not help.** A hard output-token cap cuts text off rather than shortening it. A Claude Code custom output style drops Claude Code's own conciseness instructions unless it restates them ([output styles](https://code.claude.com/docs/en/output-styles)).
- **Effect.** Low to moderate. **Cost.** Neutral or lower. **Effort.** S.
- **Risk.** Weaker work.
- **Needs.** Neither.

### 10. A style judge at review

- **What.** The verifier, or a Haiku call, scores a story's new prose against a rubric drawn from the communication convention before review, and reports without refusing.
- **Where.** The verifier's prompt ([ADR-0059](../adrs/0059-a-story-s-agent-hands-search-test-runs-and-verification-to-an-explorer-and-a.md)) or `flai verify`.
- **Effect.** Catches what no rule can: a restated request, narrated reasoning, a buried outcome. **Cost.** Cents a story. **Effort.** S.
- **Risk.** Model judges favour length and formatting ([Length-Controlled AlpacaEval](https://arxiv.org/abs/2404.04475)), so the rubric must reward brevity outright.
- **Needs.** A model.

### Comparison

| Route | Where | Operator reads less | Simpler sentences | Money | Latency | Effort | Risk | Linter | Model |
|-------|-------|---------------------|-------------------|-------|---------|--------|------|--------|-------|
| 1 Conventions and prompts | Conventions, `harness.go` | Some | Some | None | None | S | Low | No | No |
| 2 Write-time budgets | ADR-0061 refusal path | Much | Little | None | ms | S | Medium | No | No |
| 3 Structured fields | MCP schemas, threads, narrative | Much | Some | None | None | M | Medium | No | No |
| 4 Hosted rewrite | Write step | Some | Much | $0.0001 to $0.0004 a write | Seconds | M | Medium | Yes | Hosted |
| 5 Self-revision | ADR-0061 refusal path | Some | Much | ~$0.03 a refusal | One agent turn | S to M | Medium | Yes | No |
| 6 Reader summaries | Dashboard pages | Much | None | None | None | S to M | Low | No | No |
| 7 Read less | Conventions, prompts, tool answers | Agents do | Some | Saves | None | M | Medium | No | No |
| 8 Prose metric | `flai stats`, analyzer | Indirect | Indirect | None | None | S to M | Low | Optional | No |
| 9 Model and settings | Story `agent` | Little | Little | Neutral | None | S | Medium | No | No |
| 10 Style judge | Verifier | Little | Some | Cents a story | Minutes | S | Medium | No | Hosted |
| Linter gate alone | Vale at the refusal path, as 5 | Some | Much | ~$0.03 a refusal | One agent turn | M | Medium | Yes | No |
| Linter and local LoRA rewriter | Vale and a local model at write time, as 4 | Some | Much | Hardware and training | Seconds with a GPU | L | High | Yes | Local |

### Sources for the alternatives

- Anthropic: [prompting best practices](https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/claude-prompting-best-practices), [prompting Opus 5](https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/prompting-claude-opus-5), [prompting Opus 5.5](https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/prompting-claude-opus-5-5), [pricing](https://platform.claude.com/docs/en/about-claude/pricing), [structured outputs](https://platform.claude.com/docs/en/build-with-claude/structured-outputs)
- Claude Code: [hooks](https://code.claude.com/docs/en/hooks), [output styles](https://code.claude.com/docs/en/output-styles)
- Research: [Concise Thoughts](https://arxiv.org/abs/2407.19825), [Verbosity ≠ Veracity](https://arxiv.org/abs/2411.07858), [Length-Controlled AlpacaEval](https://arxiv.org/abs/2404.04475), [G-Eval](https://aclanthology.org/2023.emnlp-main.153), [LLMLingua](https://arxiv.org/html/2310.05736v2)
- Plain language: [Federal Plain Language Guidelines, short sentences](https://cybercemetery.unt.edu/oilspill/20121007091104mp_/http:/www.plainlanguage.gov/howto/guidelines/bigdoc/writeShortSent.cfm), [Simplified Technical English](https://en.wikipedia.org/wiki/Simplified_Technical_English), [Google, short sentences](https://developers.google.com/tech-writing/one/short-sentences), [Microsoft, top 10 tips](https://learn.microsoft.com/style-guide/top-10-tips-style-voice), [BLUF](https://en.wikipedia.org/wiki/BLUF_(communication))

Not verified: the latency of a Haiku rewrite; the cost of a retry turn on a real story; and whether agents here write longer on Opus 5.5 than on other models.

## Why a reader arriving cold cannot follow it

The first finding, above, counted length and looked for filler. This one asks a different question: when the operator, or an agent with no history, opens a thread, a narrative, or a report for the first time, what stops them from understanding it? Measured and read on 2027-01-02. The samples come from the repository as it stood at commit `c98c3970`, on 2026-12-30, the evening before this research was proposed, so nothing in them was written with it in mind.

The operator had already described the problem, in an answer on 2026-10-31 to a question about the nine steps recommended at the end of this document: "provide the steps in question - referring to them by number only means nothing to me without the reference" ([digest entry D-0435](../digest/D-0435-which-of-s-0413-s-nine-prose-steps-become-stories-provide-the-steps-in-question.md)).

### What the samples show

The operator's assistant, which proposed this research in a conversation with the operator on 2026-12-30, named three causes: IDs stand where a description should be, the words that connect one sentence to the next are missing, and everything is given the same weight. The samples confirm the first everywhere, and the other two only in part.

#### IDs stand where a description should be

In narratives and reports, about six in ten of the IDs a reader meets for the first time leave a gap: the reader needs to know what the thing is, and nothing beside the ID says so. In threads it is about four in ten.

| Kind of text | Pieces | Words | IDs per 1,000 words | First mentions | Sampled | Explained | Citation only | Bare |
|---|---|---|---|---|---|---|---|---|
| Threads: the first entry, where an agent wrote it | 391 | 145,284 | 48 | 3,419 | 50 | 25 | 4 | 21 (42%) |
| Narratives: Current state and Next steps | 227 | 18,321 | 63 | 585 | 50 | 14 | 5 | 31 (62%) |
| The analyzer's reports | 5 | 25,533 | 33 | 428 | 50 | 11 | 7 | 32 (64%) |

**How it was counted.** The texts are the threads created, the narratives last updated, and the reports written in December 2026. A script found every ID of a story, task, epic, issue, thread, message, decision, or digest entry, and kept its first mention in each piece. A piece's own ID was left out. The script then drew 50 first mentions of each kind at random, and each was judged by reading the words around it:

- *Explained*: words in the same sentence, list item, or table row say what the thing is, does, or asks.
- *Citation only*: the sentence is complete without the ID, which only marks where the fact is recorded. A cold reader loses nothing.
- *Bare*: neither. A status ("is closed") or a type ("the story") does not say what a thing is.

A second rater, a sub-agent that saw the definitions and the excerpts but not the first rater's labels, gave the same label to 140 of the 150, and counted 21, 29, and 33 bare. With 50 per kind, each percentage could be off by about 14 points, so the gap between threads and the other two is likely but not certain.

#### Connecting words are rare in narratives, but not in threads

A connecting word is one that tells the reader how two statements relate: because, so, but, although, therefore, unless, and a few like them. The table gives the share of sentences that hold at least one. Two sets of pages written for outside readers, counted the same way, give a comparison.

| Text | Sentences | With a connecting word | Median words per sentence |
|---|---|---|---|
| Threads | 7,791 | 13.1% | 12 |
| Narratives | 1,219 | 2.8% | 11 |
| The analyzer's reports | 810 | 6.3% | 17 |
| United States plain-language pages | 336 | 11.6% | 14 |
| Anthropic's prompting guides | 1,501 | 8.4% | 15 |

Threads give reasons as often as the comparison pages do, and reports somewhat less often. Narratives almost never do: they are lists of events, and the reader has to work out which one caused which. The count is rough, because a colon or a new line can carry the same link, and because tables were left out.

#### The point comes first in fewer than half of the threads

Of the 391 threads, 343 use words that ask for, recommend, or settle something (a question mark, "recommend", "confirm", "decide", and the like), or that say no answer is needed. Only 166 use them in the first paragraph. In the other 177, the reader learns what is wanted of them partway down, after details whose importance they could not yet judge. The median thread is 329 words long. This is a count of words, not a judgement of each thread, so it shows the size of the problem and no more.

#### A possible fourth cause: working records written into the text

Commit hashes and criterion numbers may add to the load in the same way as bare IDs. The assistant did not name them, and nothing here measures their effect. Of 227 narratives, 213 carry a commit hash in Current state or Next steps, and 91 cite a criterion by its number alone. An agent resuming the work needs the hash. A person reading to learn how the work stands does not.

#### Three samples

**A thread**, the plan for the epic that puts the story agent's prompt into data files (`wip/threads/TH-1528-plan-for-e-0040-eleven-draft-stories-from-the-adr-to-the-end-to-end-test.md`). Its first entry says, under "Tasks and their layers":

```text
S-0998: T-4227 and T-4228 together; T-4229 (after T-4228); T-4230 (after T-4227, T-4229); T-4231.
```

The line gives an order for five tasks and does not say what any of them does. Nor does the rest of that entry, and the ten lines beside this one have the same form. To judge the order, the reader would have to open 44 task files.

**A narrative**, of a story that was sent back from review (`wip/archive/agents/S-1038.md`). Its whole Current state reads:

```text
S-1038 is back up for review after TH-1640. The rebase over S-1037 is resolved as MS-0840 agreed, and the PlannerPanel test is scoped to its host-action notices. The close-out passed every step at 5ae9ae8, and the branch merges cleanly with S-1014, S-1035, and S-1039. The doc files are shared with S-1040, S-1041, and S-1042 (MS-0842 to MS-0844).
```

The reader learns that something passed. They do not learn what the story delivers, why it was sent back, what was agreed, or whether the shared files matter. Each answer exists, in a different file.

**A report**, [the analysis of 2026-12-07](../analysis/2026-12-07-all.md), on issues with no story:

```text
`flai check` warns `issues.no-story` on 18 of them, against 7 on 2026-12-02: I-0390, I-0391, I-0392, I-0393, I-0394, I-0403, I-0404, I-0416, I-0417, I-0418, I-0419, I-0420, I-0421, I-0424, I-0427, I-0429, I-0433, and I-0434.
```

The count and its growth are clear. The list is not: the reader cannot tell whether any of the 18 is serious.

Some prose here already works. A thread of 2026-12-30 (`wip/threads/TH-1794-record-an-issue-s-1091-s-thread-sends-you-to-the-agents-page-for-a-sub-agent.md`) opens with what it recommends, then says what is wrong, when it matters, and how to get round it. It says what the story it names added, so a reader who has never heard of that story can still answer.

### What the sources say about the seven remedies

The assistant proposed seven remedies in the same conversation. They are checked here against two kinds of source: what Anthropic publishes about prompting its models, and what reading research and plain-language guidelines say about readers without context. All were read on 2027-01-02. A source that could not be opened is left out.

Anthropic's guidance supports two remedies outright and three in part, and does not cover two. Research and guidelines support three outright and two in part, and say nothing about the two that concern prompting a model. No remedy is contradicted outright, but the fourth needs rewording.

| Remedy | Anthropic's guidance | Research and plain-language guidelines |
|---|---|---|
| 1. Describe the reader, instead of listing rules | **Supported, but beside rules, not instead of them.** Its text for reports begins by describing the reader: "intelligent but low-context", and has "not seen your tool calls". It goes on to list rules as well | **Supported.** How much a text must spell out depends on what its reader knows (studies) |
| 2. Give each rule its reason | **Supported.** A reason helps the model give "more targeted responses", and it "can generalize from the explanation" | **Not covered.** The sources are about readers, not about instructing a writer |
| 3. An ID never stands alone: words beside its first mention say what it is | **Supported in part.** The text asks for self-contained messages, no "undefined references", and to "say what the thing is". It does not name IDs | **Supported.** A cross-reference must describe what it points to, and abbreviations should be replaced or defined (guidelines). Unexplained abbreviations made a text feel harder (one experiment) |
| 4. Ask for full sentences that say why, not for short sentences | **Supported in part.** It asks for full sentences, and for prose "where ideas connect". It asks for short sentences too | **Supported in part.** Words such as *because* and *but* help readers, above all in difficult texts (studies). Guidelines ask for short sentences as well, provided the link between them survives |
| 5. Write the prompts in the prose you want back | **Supported in part, weakly.** "Your prompt's formatting might influence Claude's." That is about formatting, not sentences, and it says *might* | **Not covered** |
| 6. Have a reader with no context read the text before review | **Not covered** for what the model writes. The nearest advice is about prompts: show yours to a colleague with little context | **Supported in part.** Guidelines recommend asking 6 to 9 readers to say in their own words what a text means, but doubt that it pays for a text with few readers |
| 7. A few lines for the operator on top, the record for agents below | **Not covered** as a split between two readers. It does ask for the key points "in the first few sentences" | **Supported.** Address separate audiences separately, and put the main point before the background (guidelines) |

#### What Anthropic says

Two pages matter most, and they are about different models.

- **The guide to Opus 5.6**, the model flai's agents run on here, says what to do when its writing is hard to follow: "remove outdated style rules from your system prompt, such as rules that tell the model to drop grammar for brevity". In Anthropic's testing the model "wrote more naturally without such rules, which made its writing easier to read". It also says this model already writes more concisely than Opus 5.5, and is in rare cases too terse ([guide](https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/prompting-claude-opus-5-6)).
- **The guide to Fable 5.2** describes a problem close to this one: after long agentic work, the people who read the final report "usually haven't seen the tool calls or files behind it, so the report needs to make sense on its own". It gives a text of two paragraphs to add to the system prompt. In testing, that text made reports less dense and cut the number of semicolons ([guide](https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/prompting-claude-fable-5-2)). The guide for Opus 5.6 does not repeat it, so whether it works there has to be tried.

Three more points come from the general advice. Giving the reason behind an instruction helps, saying what to do works better than saying what not to do, and matching the prompt's style to the output wanted is listed as one way to steer formatting ([best practices](https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/claude-prompting-best-practices)). The guide to Opus 5 adds that the first sentence should answer "what happened" or "what did you find", and that examples of the style wanted tend to work better than prohibitions ([guide](https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/prompting-claude-opus-5)). Claude Code's documentation says that short, specific standing instructions are followed more consistently ([memory](https://code.claude.com/docs/en/memory)).

Two of these points bear on the first finding. Its section on [tighter conventions and prompts](#1-tighter-conventions-and-prompts) asks for shorter text, and the guide to Opus 5.6 now warns about one way of getting it. That section also relies on the prompt's style shaping the output, for which the current page offers only the hedged sentence about formatting.

#### What the research says

These are studies. Except where noted, only the abstract was read, so they are cited for their main result and no more.

- **Readers who lack background need the links spelled out.** Students who knew little about a subject understood more from a text that stated its connections, and readers who knew the subject could gain from one that left them to be worked out ([McNamara and others, 1996](https://eric.ed.gov/?id=EJ520492); [McNamara and Kintsch, 1996](https://eric.ed.gov/?id=EJ538963)). A later study of 143 readers found that skilled readers with background gained from the explicit text as well ([O'Reilly and McNamara, 2007](https://eric.ed.gov/?id=EJ772185)). A review read in full describes both results ([PMC4090711](https://pmc.ncbi.nlm.nih.gov/articles/PMC4090711/)). Spelling things out is therefore the safer choice for a text that the operator and an agent both read.
- **Words that give a cause or a contrast help, and words that only add do not.** Among 794 adolescents reading 20 Dutch texts, connecting words of cause and contrast (the kind *because* and *but* belong to) improved understanding, mostly in the difficult texts and close to the word itself. Words that only add, such as *also*, made it worse ([Kleijn and others, 2019](https://eric.ed.gov/?id=EJ1219080)).
- **Headings and overviews change what is remembered**, often without changing how much ([Lorch and Lorch, 1996](https://eric.ed.gov/?id=EJ526856)). Putting the point on top therefore steers the reader to it.
- **Shortening sentences to satisfy a formula does not make a text clear.** An early and often cited paper argues against using readability formulas to guide writing ([Davison and Kantor, 1982](https://eric.ed.gov/?id=EJ257811)).
- **Unexplained abbreviations put readers off.** In an experiment with 98 students, they made a passage feel harder. The article is partly opinion, and it measured how the text felt, not what was understood. It adds that writers overestimate how familiar their own abbreviations are ([APS Observer](https://www.psychologicalscience.org/observer/alienating-the-audience-how-abbreviations-hamper-scientific-communication)).

#### What plain-language guidelines say

These are the United States government's guidelines. They rest on practice more than on experiments.

- **On connecting words**, writers leave them out far more often than they overdo them, because "as writers familiar with our own material, we think they aren't needed" ([style](https://digital.gov/guides/plain-language/writing/style)).
- **On cross-references**, which is what an ID is, repeat brief material in place of a reference to it. Where a reference stays, it must describe what it points to, so that readers "can decide if they need to read it" ([cross-references](https://github.com/GSA/plainlanguage.gov/blob/main/_pages/guidelines/design/minimize-cross-references.md)).
- **On two audiences**, mixing what each needs makes it harder for both to find their part ([separate audiences](https://github.com/GSA/plainlanguage.gov/blob/main/_pages/guidelines/audience/address-separate-audiences-separately.md)).
- **On testing**, ask 6 to 9 readers to say in their own words what each part means, and avoid questions they can answer with yes or no. Wherever they misunderstand, the document is at fault. The page adds that the method suits short documents, and "probably isn't worth the time" for documents that go to a small number of people. The readers here are few, but the test is made by a model and takes seconds, so that doubt weighs less ([paraphrase testing](https://github.com/GSA/plainlanguage.gov/blob/main/_pages/guidelines/test/paraphrase-testing.md)).

#### How the fourth remedy should read

"Full sentences, not short ones" sets up a choice that the sources do not make. Both kinds of source want sentences that are complete, short enough to follow, and joined where one is the reason for the next. Agents here already write short sentences: the median has 11 words in narratives and 12 in threads. What narratives lack is the joining. The remedy should therefore ask for complete sentences that say how each fact bears on the last, and leave their length alone.

### The trial: three pieces rewritten and read cold

The sources say what should help. This trial, run on 2027-01-02, tried it on three pieces that agents had written for the operator in December 2026. Fresh agents rewrote each piece, and other fresh agents, who had not seen the work, read one version each and said what they understood.

Saying what each ID stands for, and what some of the project's terms mean, made most of the difference. Readers needed 28 facts from the three pieces. They found 21 in the originals, and 27 once a few words had been put beside each ID, and beside each term that the writer's notes explained, and nothing else had been changed. Full rewrites did no better on facts, whether under today's convention (26.5) or under new instructions (27.5). They did cure a fault that the added words caused: two readers complained of long brackets in the middle of sentences. Plain or chained wording in the instructions made no difference that the trial could detect.

#### How it was run

The three pieces were:

- **A thread**: an agent asks whether the last task of its story may move to a story of its own (`wip/threads/TH-1433-s-0917-waits-only-on-th-1419-may-t-3888-move-to-a-story-of-its-own-with-after-s.md`, title and first entry).
- **A narrative**: the Current state quoted in the samples above, with its Next steps (`wip/archive/agents/S-1038.md`).
- **A report**: the finding that the board had run out of ready work while 18 open issues had no story (`design/analysis/2026-12-07-all.md`, Finding 2).

Each piece was read in five versions:

- **Original**, as the agent wrote it.
- **IDs explained**: the original, word for word, with a few words added beside each ID to say what it is, and beside each command, field, or other name of the project's own that the notes explain.
- **Today's convention**: rewritten under the whole text of `design/conventions/communication.md`, as it stood at commit `50abdb80c`.
- **New instructions, plain**: rewritten under instructions made from the remedies above, in full sentences.
- **New instructions, chained**: rewritten under the same instructions, worded as one long chain of clauses, the way flai's tool descriptions are.

The facts each reader would need were written down before any rewriting: 10 for the thread, and 9 each for the other two. Each rewrite was made by a fresh sub-agent, given the original, one set of instructions, and notes saying in a line or so what each ID is. Each version was then read by one fresh sub-agent, which saw that version and the questions, and nothing else of the trial. Another marked the answers against the facts, with one point for each fact found and half for a part of it. It saw the answers under random codes and was not told how the versions differed. Every agent ran on Opus 5.6.

The version with only its IDs explained was added after the others, to find out which part of a rewrite did the work. A second marker then marked all fifteen answers under new codes. It gave the first twelve the same number of facts as the first marker had, and the table shows its figures. For the references not followed, the markers counted each ID or name that a reader listed once, and left out ordinary words and anything the reader called clear. What counts as a name is a judgement, but the two markers differed by at most one on any answer.

#### What the readers understood

| Piece | Version | Words | Facts found | References not followed (IDs among them) | Reader's own score, 1 to 5 |
|---|---|---|---|---|---|
| Thread | Original | 211 | 8.5 of 10 | 20 (12) | 3 |
| | IDs explained | 369 | 10 | 5 (1) | 4 |
| | Today's convention | 378 | 10 | 7 (1) | 4 |
| | New instructions, plain | 462 | 10 | 7 (1) | 4 |
| | New instructions, chained | 408 | 10 | 13 (6) | 4 |
| Narrative | Original | 87 | 5 of 9 | 18 (14) | 2 |
| | IDs explained | 269 | 9 | 8 (3) | 4 |
| | Today's convention | 277 | 9 | 8 (3) | 4 |
| | New instructions, plain | 406 | 9 | 8 (5) | 4 |
| | New instructions, chained | 396 | 9 | 3 (0) | 4 |
| Report | Original | 312 | 7.5 of 9 | 40 (27) | 3 |
| | IDs explained | 665 | 8 | 17 (2) | 3 |
| | Today's convention | 939 | 7.5 | 23 (1) | 4 |
| | New instructions, plain | 1,153 | 8.5 | 15 (1) | 4 |
| | New instructions, chained | 1,091 | 8.5 | 21 (3) | 3 |
| **All three** | **Original** | **610** | **21 of 28** | **78 (53)** | |
| | **IDs explained** | **1,303** | **27** | **30 (6)** | |
| | **Today's convention** | **1,594** | **26.5** | **38 (5)** | |
| | **New instructions, plain** | **2,021** | **27.5** | **30 (7)** | |
| | **New instructions, chained** | **1,895** | **27.5** | **37 (9)** | |

Neither marker counted a wrong statement in any reader's answers. Readers who could not follow a text mostly said so, or marked what they wrote as a guess.

- **What the readers of the originals could not follow was mostly IDs**: 53 of the 78 references they listed. Once explained, IDs were 6 of 30. What remained in every version was mostly the project's own vocabulary: `flai serve`, the close-out, "validate", and in the report the field names and terms such as "queue tier".
- **The narrative gained most.** The reader of the original wrote: "I can tell that the work is ready and waiting on the operator, but not what the work is, why it came back, or what the operator should weigh." Every other version told its reader all nine facts. The thread and the report lost their readers less to begin with.
- **Explaining the IDs and terms cost about 700 words, and everything past that bought little.** That version is twice as long as the original. The new instructions made the texts longer by half again, for half a fact more.
- **Words put into brackets are a crude cure.** The reader of the thread said the brackets "slowed me down", and the reader of the narrative had to read the first paragraph twice. The full rewrites put the same words into sentences, and nobody complained of them.
- **Explaining is not the same as asking.** The report with its IDs explained still left its reader to "infer what the reader is meant to do". The full rewrites said it.
- **Nor is it the same as advising.** Four of the report's five readers said that they could not choose among the 18 issues, or that nothing told them which mattered most. No version told them, because the original did not.
- **Today's convention did well here because its writers had the notes.** It asks for no words beside an ID, except in a decision made for the operator. The writers were handed those words and used them.

#### One piece in every version

The narrative, as it was written:

```text
## Current state

S-1038 is back up for review after TH-1640. The rebase over S-1037 is resolved as MS-0840 agreed, and the PlannerPanel test is scoped to its host-action notices. The close-out passed every step at 5ae9ae8, and the branch merges cleanly with S-1014, S-1035, and S-1039. The doc files are shared with S-1040, S-1041, and S-1042 (MS-0842 to MS-0844).

## Next steps

1. flai serve resolves TH-1640 once S-1038 is in validate, and runs the state's job again.
2. The operator accepts or sends back S-1038.
```

With its IDs explained:

```text
## Current state

S-1038 (this story: one component, with an Upgrade flai button, for every dashboard notice that says this version of flai cannot do something yet) is back up for review after TH-1640 (the thread that sent the story back from review, because its automatic rebase onto main stopped on a conflict in Actions.svelte). The rebase over S-1037 (the story that landed first and gave the notices about a switched-off host action one component with a Turn on button) is resolved as MS-0840 (the conversation between the two stories' agents, which agreed that S-1038 keeps S-1037's change whole and adds its own lines on top) agreed, and the PlannerPanel test (a test of S-1037's that counted Turn on buttons, on a page where S-1038 adds more) is scoped to its host-action notices. The close-out passed every step at 5ae9ae8, and the branch merges cleanly with S-1014 (a comparison of work before and after a process change), S-1035 (refusals that carry their steps as buttons), and S-1039 (clearing a budget hold from the dashboard). The doc files are shared with S-1040 (moves host-wide checks into the dashboard), S-1041 (moves reminder settings there), and S-1042 (moves pushing a branch there) (MS-0842 to MS-0844, the conversations that agreed who changes which part of those files, so the three waiting stories can start now).

## Next steps

1. flai serve resolves TH-1640 once S-1038 is in validate (the state after review, in which flai serve rebases the story and runs its checks again before the operator accepts it), and runs the state's job again.
2. The operator accepts or sends back S-1038.
```

Under today's convention:

```text
## Current state

S-1038 is ready for review again. It turns every dashboard notice that says this version of flai cannot do something yet into one component with an Upgrade flai button, which follows the upgrade to its end.

**Why it came back.** The automatic rebase onto main stopped on a conflict in `Actions.svelte` (thread TH-1640). S-1037, which landed first, had changed the same file to give the notices about a switched-off host action one component with a Turn on button.

**What changed.**

- The conflict is resolved as the two stories' agents agreed in conversation MS-0840: S-1037's change stays whole, and S-1038 adds its own lines on top.
- The PlannerPanel test, which came with S-1037, now counts only the Turn on buttons inside the host-action notices. S-1038 adds other buttons to the same page.

**Checks.** The close-out passed every step at commit 5ae9ae8.

**Other stories.**

- The branch merges cleanly with the other open stories:
  - S-1014, a comparison of work before and after a process change
  - S-1035, refusals that carry their steps as buttons
  - S-1039, clearing a budget hold from the dashboard
- Three stories waiting to start change the same two documentation files as S-1038:
  - S-1040, host-wide checks in the dashboard
  - S-1041, reminder settings in the dashboard
  - S-1042, pushing a branch from the dashboard
- Those three can start now. Conversations MS-0842 to MS-0844 agreed who changes which part of the files.

## Next steps

1. S-1038 moves to validate, the state after review. There, flai serve resolves thread TH-1640, rebases the story, and runs its checks again.
2. The operator then accepts S-1038 or sends it back.
```

Under the new instructions in plain sentences:

```text
## Current state

This story is ready for review again, and the conflict that sent it back is resolved. The operator will need to accept it or send it back, once flai serve has rebased it and run its checks again in validate, the state after review.

The story, S-1038, changes the dashboard's notices that say this version of flai cannot do something yet. They all become one component with an Upgrade flai button, which follows the upgrade to its end.

Review sent it back because its automatic rebase onto main stopped on a conflict in one file, Actions.svelte. Another story, S-1037, had landed first and changed the same file, to give the notices about a switched-off host action one component with a Turn on button. The agents of the two stories agreed that this story would keep S-1037's change whole and add its own lines on top, and the conflict is now resolved that way.

One of S-1037's tests also had to change. It counted the Turn on buttons on a page to which this story adds buttons, so it now counts only those inside the host-action notices.

Every step of the close-out has passed since then, and the branch merges cleanly with the three other stories that were open at the time.

Three stories waiting to start change the same two documentation files as this one. Their agents and this story's have agreed who changes which part, so those stories can start now and need not wait for this one.

## Next steps

1. Once the story is in validate, flai serve rebases it, runs its checks again, and resolves the thread that sent it back.
2. The operator then accepts the story or sends it back.

## For the record

- The close-out passed at commit 5ae9ae8.
- Thread that sent the story back, which flai serve resolves in validate: TH-1640.
- Agreement with S-1037's agent on the conflict: MS-0840.
- Test narrowed to the host-action notices: the PlannerPanel test.
- Open stories the branch merges cleanly with: S-1014 (a comparison of work before and after a process change), S-1035 (refusals that carry their steps as buttons), and S-1039 (clearing a budget hold from the dashboard).
- Waiting stories that share the two documentation files: S-1040, S-1041, and S-1042, which move host-wide checks, reminder settings, and pushing a branch into the dashboard. The agreements on who changes which part are MS-0842 to MS-0844.
```

Under the new instructions in chained clauses:

```text
## Current state

This story, S-1038, is back up for review, because the conflict that sent it back has been resolved. The operator will need to accept it or send it back, but only after flai serve has rebased it and run its checks again.

The story changes the dashboard: every notice that says this version of flai cannot do something yet becomes one component with an Upgrade flai button, which follows the upgrade to its end.

It was sent back because its automatic rebase onto main stopped on a conflict in one file, `Actions.svelte`. Another story, S-1037, had landed first and changed the same file, to give the notices about a switched-off host action one component with a Turn on button. The two stories' agents agreed how to resolve the conflict, and the rebase now does what they agreed: it keeps S-1037's change whole and adds this story's own lines on top.

One of S-1037's tests, the PlannerPanel test, had to change as well. It counted the Turn on buttons on a page to which this story adds buttons, so it now counts only those inside the host-action notices.

With both changes in, the story's close-out passed every step, and its branch merges cleanly with the three other stories that were open then. Three more stories, waiting to start, change the same two documentation files as this one. Their agents have agreed who changes which part, so those stories can start now.

## Next steps

1. Once the story moves to validate, the state after review, flai serve resolves the thread that sent the story back, then rebases the story and runs its checks again.
2. The operator then accepts the story or sends it back.

## For the record

- The close-out passed at commit 5ae9ae8.
- Thread that sent the story back, which flai serve resolves in validate: TH-1640.
- Conversation that agreed how to resolve the conflict with S-1037: MS-0840.
- Open stories the branch merges cleanly with: S-1014 (a comparison of work before and after a process change), S-1035 (refusals that carry their steps as buttons), and S-1039 (clearing a budget hold from the dashboard).
- Waiting stories that share the two documentation files: S-1040, S-1041, and S-1042, which move host-wide checks, reminder settings, and pushing a branch into the dashboard. The conversations that divided the files are MS-0842 to MS-0844.
```

#### The instructions and the questions, word for word

For the version with its IDs explained:

```text
Leave the text as it is, word for word, with one change: where an ID first appears, add a few words beside it that say what it is, taken from the notes. Treat commands, field names, and tool names the same way where the notes explain them. Do not reorder, join, split, or cut anything else, and add nothing that the notes do not say.
```

The new instructions in plain sentences:

```text
Write for someone who has just arrived. They are intelligent and know software, but they have not followed this work, they have opened none of its files, and this may be the only text about it that they read.

Start with what they need most: how things stand, and what you want from them, if anything. They decide from the first few lines whether to read on.

The first time you mention something by its ID, say in a few words what it is. An ID means nothing to someone who has not looked it up, and a reader who has to open a file for each one loses the thread. Where the reader can do without the ID, leave it out.

Write complete sentences, and say how one fact leads to the next, with words such as because, so, and but. You know why one thing followed from another, and the reader can learn it only from you. Let a sentence be as long as that takes.

Put what only the next agent needs, such as commit hashes, job names, and bare lists of IDs, at the end under the heading "For the record". The next agent cannot resume without it, but it stands in the way of someone who is trying to understand.

Keep everything that would change what the reader decides.
```

The same instructions in chained clauses:

```text
Write for a reader arriving cold (intelligent, software-literate, none of the work followed, no file of it opened, this text perhaps the only one read of it); open with the state and the ask, if any, since the reader decides there whether to read on; give each ID, at its first mention, the few words that say what it is, or drop it where the reader can do without it, an ID alone telling nothing until looked up and each look-up losing the reader the thread; write complete sentences that say how each fact leads to the next (because, so, but), the reader having no other source for what the writer knows, a sentence as long as that takes; put what only the next agent needs (commit hashes, job names, bare ID lists) last, under "For the record", needed to resume and in the way of understanding; keep whatever would change the reader's decision.
```

What each reader was asked:

```text
You are the reader. Someone has sent you the text in the one file you were given. Read it once or twice, as you would a message at work. Use only that text: open no other file, search nothing, and do not use what you may know of this project from elsewhere. If you cannot tell something from the text, say so; do not guess.

Answer in your own words, without copying sentences:

1. What is this text about, and how do things stand?
2. What has happened, and why?
3. What is the reader asked to decide or do, if anything? What follows from each choice?
4. What happens next, and who does it?
5. Which words, names, or references could you not follow? List every one. For an ID, list it if the text does not tell you what it stands for.
6. From 1 (lost) to 5 (clear), how well did you understand the text?
```

#### The limits of the trial

- **It is small.** One writer and one reader made each version's result, so a gap of a fact or two between the four later versions means nothing. The gap between the originals and the rest is larger, but four of its six or so facts come from the narrative alone.
- **It measures what the writers left out, as well as how they wrote.** At least six of the 28 facts stand in full only in the notes, such as what the narrative's story delivers and what kinds of problem the 18 issues are. They are on the list because the reader needed them. No reader of an original could have found them there.
- **The writers only wrote, and were handed what each ID is.** An agent at the end of a long story has to remember to explain an ID, with much else in mind. The samples above show how often that fails.
- **The readers were models, and not wholly cold.** Claude Code gives each sub-agent this repository's `CLAUDE.md`, which explains stories, tasks, and the board. They were told to use only the text. A person with no such background would probably follow less, and the operator, who knows the project, would follow more.
- **The markers could tell some versions apart**, because a reader of an original lists many IDs it could not follow.

### Whether flai's own prompts shape how agents write

What flai's prompts ask for seems to shape what agents write, most clearly where flai refuses the opposite. No good evidence was found that the wording of the prompts themselves does. Rewriting them in plain sentences is therefore not worth a story for the sake of the agents' prose. Changing the few lines that ask for IDs is.

Agents read these texts from flai before they write a word, or while they work. They were measured on 2027-01-02, at commit `a4e271fe` on main, by the sentence rule used for the samples above. A sentence counts as long when it has more than 40 words.

| Text | Words | Median words per sentence | Long sentences | Semicolons per 1,000 words | Parentheses per 1,000 words |
|---|---|---|---|---|---|
| The prompt that starts a story's agent | 2,636 | 33 | 35% | 3.5 | 6.0 |
| The bodies of four roles: planner, orchestrator, analyzer, curator | 5,407 | 20 | 15% | 3.7 | 6.1 |
| The prompts that start those four roles | 6,698 | 32 | 33% | 4.6 | 5.3 |
| The descriptions of the MCP server's 56 tools | 17,170 | 35 | 42% | 13.2 | 17.2 |
| The conventions | 26,652 | 17 | 10% | 5.5 | 8.0 |
| *For comparison: what agents wrote* | | | | | |
| Threads | 134,584 | 12 | 0.5% | 2.1 | 7.1 |
| Narratives | 15,912 | 11 | 1% | 5.0 | 13.5 |
| The analyzer's reports | 22,096 | 17 | 5% | 9.3 | 16.5 |

The first text is the prompt that started this story's agent. The role prompts come from `flai role show <role> --json`, the tool descriptions from a `tools/list` request to `flai mcp`, and the conventions from `design/conventions/`. Words are counted here as runs of text between spaces, so the agents' totals are 7 to 14 percent lower than those above.

#### The evidence that wording does not carry over

- **The repository.** The prompts are written in long chained sentences, and the agents do not write that way. In the start prompt about one sentence in three has more than 40 words. In threads it is one in 200. What the agents' sentences do match is the instruction: the communication convention asks for short sentences, and they write short sentences.
- **The trial.** Two sets of instructions said the same thing in plain sentences and in chained clauses. Readers found the same number of facts in the results. The chained set left no steady trace in the texts: it gave more parentheses in the report (25 against 2), fewer in the thread (2 against 8), and the same number in the narrative (3).
- **Anthropic's guidance** says only that a prompt's formatting "might" influence the output's.

One likeness points the other way. The analyzer's reports use parentheses nearly as often as the tool descriptions do, and semicolons more often than other agents' texts. A likeness is not a cause: a report is also the text with the most figures to fit in.

#### The evidence that instructions carry over, and where they fall short

- **Agents are told to refer to things by ID, and they do.** That does not prove that the one causes the other. The communication convention says: "Refer to things via item ID, the file path, or the person." The planner's prompt asks for a summary "that names by ID" the stories and tasks it created, and the curator's asks the same for its entries. Neither asks for words beside the ID.
- **Where flai refuses an ID, none is written.** Since 2027-01-01 the communication convention has a stricter rule for a decision made for the operator. No ID may stand in the verdict, the one line the operator reads first, and flai refuses a verdict that has one. None of the 35 verdicts written since has one.
- **Where the rule only asks, bare IDs remain.** In the rest of such a decision, no ID may stand "without words beside it that say what it is", and the convention gives the reason. Of 50 first mentions drawn from those 35 decisions, 19 are explained, 15 are citations only, and 16 (32%) are bare. In threads at large 42% are bare, a difference that could be chance at this size. One rater judged these. `flai check` has a test for the rule, but it finds only a sentence that holds nothing except IDs and words that join them, so it reported none of the 16.

#### Whether a rewrite is worth a story

**Not for style.** It would touch about 32,000 words of prompts and tool descriptions, and nothing here suggests the agents' prose would change. It would also carry risk. Many clauses in those texts were added to stop a particular defect, and the tests in `flai/internal/harness/harness_test.go` assert many of them word for word. A story already planned, which moves the prompt of a story's agent into a data file, needs that text to stay the same to the byte.

**Yes for the lines that ask for IDs**, which is a small change. The first is the line in the communication convention, which every agent reads. The next are the closing lines of the planner's and the curator's prompts, where the one-line summary goes into a log that the operator reads.

There may be another reason to rewrite the tool descriptions. Claude Code's documentation says that short and specific instructions are followed more consistently, and 17,170 words are neither. That is about whether agents obey, not about how they write, and this story did not test it.

## Recommendation

Revised on 2027-01-02, after the second finding. The first version had nine steps, and most of them aimed at shorter text. The second finding says that shortness is not what helps a reader with no context. In the trial they missed a quarter of what they needed in texts that were already short, and nearly all of it came back once a few words said what each ID stood for, and what some of the project's terms meant. Those words doubled the length.

So make every ID arrive with a few words that say what it is. Have someone with no context read the text before the operator does. Then measure whether both helped. Word budgets and the rewriting model are dropped.

### What becomes of the nine steps

| Step, as first recommended | What becomes of it | Why |
|---|---|---|
| 1. Measure: `flai stats` reports the words in each kind of text, the words per sentence, and the linter's findings | **Changed** | Those figures would have shown nothing wrong: agents' sentences are already short. Sample instead the share of IDs left bare, the sentences with a connecting word, and how early the request stands |
| 2. Prompts and conventions: give each kind of text a word budget, with one good and one bad example | **Changed** | The examples stand. In place of the budget come a description of the reader and a reason for each rule |
| 3. Budgets: flai refuses an entry, a Current state, or a title that is over its word budget | **Dropped**, except for single lines | The shortest narrative that a reader understood had 269 words, against 87 in the original, so a budget drawn from today's texts would have refused it. Anthropic warns against rules that drop grammar for brevity. A limit still suits a line read in a list, such as a title. flai already has one for the line that sums up a decision made for the operator, 25 words ([ADR-0433](../adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md)) |
| 4. The linter: Vale checks the prose that a story changes, and its findings block nothing | **Put off** | Two of its proposed rules work against this finding. One allows a single parenthesis in a sentence, and one objects to more than three IDs in a sentence whether or not they are explained. Most of the others look for filler, hedging, and praise, which are not what stops readers |
| 5. Self-revision: flai refuses a text that fails the linter | **Changed** | A refusal works for what a program can judge, such as whether a line holds an ID. Whether a text can be understood is not such a thing. A cold read takes this step's place, and refuses nothing |
| 6. Reader summaries: the review and activity pages show the first sentence and fold the rest | **Stands, but later** | It helps only when the first lines say what matters. Of 343 threads that seem to ask for or settle something, 166 say so in the first paragraph |
| 7. Read less: an agent's inbox lists only its own story's threads, and the conventions drop what they repeat | **Half built, half stands** | The inbox an agent gets when it starts a story or closes a task is built ([ADR-0179](../adrs/0179-task-done-and-story-start-carry-an-inbox-that-lists-the-story-s-threads-and.md)). The conventions have grown from 16,345 words to about 27,000. This step saves agents' reading, and does not help the operator follow a text |
| 8. Structured threads: the question, the recommendation, and the options are separate fields | **Stands** | It puts the request where the reader finds it. Decisions made for the operator have such fields already (ADR-0433) |
| 9. Rewriter experiment: a small hosted model rewrites text that fails the linter | **Dropped** | What the reader lacks is not in the text, so a model that gets the text alone can only shorten it. flai would have to hand it what each ID stands for, and flai can show that to the reader without a model. The same holds for a locally trained model |

### What to do instead, in order

The epic that asked for this research, E-0047, already takes in the changes to the conventions and the cold read, and the finding corrects how it describes each. This story creates no other. The operator chooses at review which of the remaining four become stories. Changing the conventions and the two closing lines comes first, because it is cheap and goes straight to the main cause.

1. **Describe the reader in the communication and documentation conventions, give each rule its reason, and ask for words beside every ID and project term.**
   - *Needs:* a template release.
   - *Worked if:* three weeks after, a sample drawn as above, with 150 first mentions of each kind, shows at most 40% of IDs bare in narratives, against 62% now, and at most 30% in threads, against 42%. The sample counts IDs alone; whether the project's terms are explained is left to the cold read. Count the sentences with a connecting word, and the threads that put their request first, in the same texts.
   - *Corrections to how the epic describes it:*
     - The line "Refer to things via item ID, the file path, or the person" has to be replaced. Adding a rule beside it would leave two that disagree.
     - The rule that asks for full sentences should not speak against short ones. The sources want both, and what is missing is the link between sentences.
     - The words beside an ID belong in the sentence, or in a few words of parenthesis. Long brackets made two readers stumble.
     - Commit hashes, job names, and bare lists of IDs go at the end, under a heading of their own.
2. **Ask for words beside each ID in the closing lines of the planner's and the curator's prompts.**
   - *Needs:* nothing. It changes a few words, and could join the change to the conventions.
   - *Worked if:* ten summaries in those two agents' logs, read after the change, leave no ID bare.
3. **Have a reader with no context read what a story wrote for the operator, before review.**
   - *Needs:* an ADR.
   - *Worked if:* over the first ten stories, the read leads to a change in the text in at least three. If it does not, drop it.
   - *Corrections to how the epic describes it:*
     - Act first on the reader's list of what it could not follow. In the trial it shows what to fix, name by name, where an account of the facts shows only that something is missing. It fell from 78 references to between 30 and 38.
     - The cold-read story under that epic means to choose the reader's model by a trial of Haiku against Sonnet. Every reader here ran on Opus 5.6, so nothing here shows that either notices as much. Add an Opus reader to that trial as the yardstick.
     - A sub-agent is given the repository's `CLAUDE.md`, so it knows what a story and a board are, and will miss some of what a stranger would stumble on.
4. **Let the dashboard supply the words.** flai knows the title of every item, and the dashboard already turns an ID into a link. It could show the title when the reader points at the link, or beside the ID's first mention.
   - *Needs:* nothing. Titles here are long, so the display has to shorten them.
   - *Worked if:* the operator says they open fewer items only to learn what they are.
   - This helps with every text already written, which no rule for writers can do.
5. **Count bare IDs in `flai check`, as advice.** The test it has for decisions finds only a sentence made of nothing but IDs and joining words, and would miss most of what the samples show.
   - *Needs:* a better test for "words beside it". The 150 mentions judged here can serve to try it on.
   - *Worked if:* it agrees with a reader's judgement on at least 8 of 10 mentions. Below that, leave the counting to an occasional sample.
6. **Make the question, the recommendation, and the options fields of a thread, then show first sentences and fold the rest.** These are the earlier steps on structured threads and reader summaries.
   - *Needs:* an ADR, and the change to the conventions first, since fields full of bare IDs would be no clearer.
   - *Worked if:* every thread that asks for something shows it in its first lines.

The conventions still repeat themselves. Dropping what they repeat is worth doing for the agents' sake whenever a story touches them. Leave the style of flai's prompts and tool descriptions as it is.
