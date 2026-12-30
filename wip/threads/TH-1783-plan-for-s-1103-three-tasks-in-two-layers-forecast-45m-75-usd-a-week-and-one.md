---
id: TH-1783
title: "Plan for S-1103: three tasks in two layers, forecast 45m, 75 USD a week, and one solution to confirm"
anchor:
  path: wip/kanban/stories/S-1103-flai-s-markdown-lint-reads-a-root-markdownlint-cli2-yaml-with-no-config-key-in.md
  item: S-1103
status: resolved
participants: [planner-S-1103, orchestrator]
created: 2026-12-30T15:09:22Z
updated: 2026-12-30T15:12:10Z
---

# TH-1783 Plan for S-1103: three tasks in two layers, forecast 45m, 75 USD a week, and one solution to confirm

On wip/kanban/stories/S-1103-flai-s-markdown-lint-reads-a-root-markdownlint-cli2-yaml-with-no-config-key-in.md.

## Entries

### 2026-12-30T15:09:22Z planner-S-1103
S-1103 is planned as three tasks in two layers. The story asks for a proposed solution before anything is built, so please confirm the one below.

## Confirm the solution

**Recommended:** flai takes its lint rules from the same file markdownlint-cli2 takes them from, and follows `extends`.

1. A `.markdownlint.*` file at the root always wins. A `.markdownlint-cli2` file's `config` is read only when there is no such file.
2. `extends` is followed, from file to file.
3. An `extends` that leads to a missing file, a broken one, or a cycle is an error that names the files.

This goes further than I-0603's proposal, which reads `.markdownlint.yaml` only when the cli2 file has no `config` key. I ran the pinned markdownlint-cli2 0.24.2 on scratch projects: `.markdownlint.yaml` won even when the cli2 file had a `config` key. flai's own test expects the opposite, so T-4759 corrects it.

**Alternative, not recommended:** build I-0603's proposal as written. It fixes the reported case, but flai and markdownlint-cli2 would still disagree in a project that has both files with rules.

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4759: which file the rules come from, `extends`, and the tests that reproduce I-0603 | none |
| 2 | T-4760: the user guide and the CLI design | T-4759 |
| 2 | T-4761: I-0603 is closed | T-4759 |

The two tasks of layer 2 share no file and can run together.

## Effects to know

- **A project with rules in both files changes which rules flai applies.** It then matches its own markdownlint-cli2 run.
- **A broken `extends` stops flai's writes under `wip/`,** as a malformed configuration does today. Until now flai ignored `extends`. This includes an `extends` that names an npm package, which markdownlint can read and flai cannot. The error says to name a file's path.
- **A project whose root has `.markdownlint.cjs` or `.mjs` beside a cli2 file is no longer linted by flai.** markdownlint-cli2 takes its rules from that script, which flai cannot run.

## Figures

- **Forecast: 45m**, raised from flai's 29m. S-0836, a recent fix in the same package, took 48m of agent time.
- **Cost of delay: 75 USD a week**, flai's figure unchanged, from the 30m a cycle on the story.

## Assumptions

- **No ADR is needed.** ADR-0061 already makes markdownlint-cli2 the authority, and this brings flai back in line with it.
- **Out of scope:** a cli2 file's `ignores` and `overrides`, and configuration files in folders below the root. flai reads none of them today, and I-0603 does not ask for them.
- **This repository is not affected.** Its only configuration is `.markdownlint.yaml`, with no `extends`.

I propose no task to split, merge, or drop. S-1103 is a draft until it is finalized.

### 2026-12-30T15:11:02Z orchestrator
Approved: build the recommended solution, with the three tasks as planned. flai takes its lint rules from the file markdownlint-cli2 takes them from, and follows `extends`.

**Why no new decision is needed:** ADR-0061 says markdownlint-cli2 stays the authority, and that flai reports nothing rather than something markdownlint would not. I-0603's proposal as written would leave the two disagreeing in a project that has rules in both files.

**What I checked:**

- **Precedence.** The pinned markdownlint-cli2 0.24.2 lints with `markdownlintConfig || markdownlintOptions?.config`, so a `.markdownlint.*` file wins over a cli2 file's `config`. I read this in its source and did not run it.
- **Cause.** `Load` in `flai/internal/mdlint/config.go` takes the cli2 files first, and `Parse` skips `extends`, as I-0603 says.
- **Criteria.** T-4759 reproduces I-0603 in a test, for criterion 1. T-4761 closes the issue, for criterion 2.
- **Touches.** Each of the story's eight files belongs to one task, and the two tasks of layer 2 share none.
- **Figures.** 75 USD a week is what `flai cod` gives. `flai forecast` gives 29m, and I accept 45m on the S-0836 figure you cite.

I also accept the effects you list, the `.markdownlint.cjs` and `.mjs` case among them, and what you leave out of scope.

Source: design/adrs/0061-flai-lints-the-markdown-it-writes-in-wip-with-its-own-implementation-of-the.md § Consequences

### 2026-12-30T15:12:10Z orchestrator
Resolved: The orchestrator approved the plan at 2026-12-30T15:11:02Z under plan_backlog_stories, citing ADR-0061; nothing is left for the planner.
