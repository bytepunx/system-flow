---
id: T-4759
type: task
nature: remediation
title: flai's markdown lint reads its rules from the file markdownlint-cli2 reads them from, and follows extends
status: done
parent: S-1103
owner: alex
created: 2026-12-30T15:09:01Z
updated: 2026-12-30T16:15:41Z
transitions:
  - to: ready
    at: 2026-12-30T16:06:57Z
    by: agent-S-1103
  - to: in-progress
    at: 2026-12-30T16:06:57Z
    by: agent-S-1103
  - to: done
    at: 2026-12-30T16:10:26Z
    by: agent-S-1103
stream: S-1103
tags: [cli, mdlint]
touches: [flai/internal/mdlint/config.go, flai/internal/mdlint/mdlint_test.go, flai/internal/mdlint/kept_test.go, flai/internal/check/check_test.go, docs/users/flai.md]
usage:
  source: log
  seconds: 209
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 204
      output: 4704
      cache_read: 1211729
      cache_write: 42290
      cost: 0.6756
    - model: claude-sonnet-5-6
      input: 34
      output: 17065
      cache_read: 813408
      cache_write: 150484
      cost: 0.6283
---
# T-4759 flai's markdown lint reads its rules from the file markdownlint-cli2 reads them from, and follows extends

## Work

First, since the documents and the issue's close describe what it does. Read the answer on the plan's thread first: it stands over what follows.

`Load` in `flai/internal/mdlint/config.go` takes the first file in `ConfigFiles`, where the cli2 files come first, and `Parse` skips `extends`. The pinned markdownlint-cli2 0.24.2 does otherwise. Its `markdownlint-cli2.mjs` lints with `markdownlintConfig || markdownlintOptions?.config`: a root `.markdownlint.*` file wins even over a cli2 file that has a `config` key. The planner ran it on scratch projects and saw the same.

1. **Precedence.** Look for the `.markdownlint.*` files first, in their present order, then the cli2 files. A cli2 file with no `config` key and no `.markdownlint.*` file beside it still lints with markdownlint's defaults, as markdownlint-cli2 does. Correct the comment on `ConfigFiles`.
2. **Files flai cannot run.** When the root's only `.markdownlint.*` file is `.markdownlint.cjs` or `.markdownlint.mjs`, markdownlint-cli2 takes the rules from it, whatever a cli2 file says. flai cannot, so it lints nothing there, as ADR-0061 asks: report nothing rather than something markdownlint would not.
3. **`extends`.** Follow it in a `.markdownlint.*` file and in a cli2 file's `config`, and in each file it leads to. As markdownlint does, resolve it against the folder of the file that names it, with a leading `~` as the home folder, and lay the naming file's keys over the extended file's, each key's value replaced whole. An overridden key keeps its place in the extended file's order, since keys apply in order.
4. **Refusals.** Return an error naming both files when `extends` leads to a file that is missing, cannot be parsed, or was read already, a cycle. markdownlint-cli2 fails on a missing file and did not end within 15 seconds on a cycle. `flai check` then warns `markdown.config` and a write is refused, as for a malformed configuration today. When the file is missing, say that flai reads a file's path and no package name.
5. **The hash.** `Hash` covers every file the rules came from, so findings kept under `.flai-cache` are linted again when an extended file changes. `Path` names the root file the rules came from.

`TestConfig` in `mdlint_test.go` expects a cli2 file's `config` to win over `.markdownlint.yaml`. That is the wrong order: turn the case round.

`Parse` takes bytes and no path, and tests in other packages call it: keep its signature, and say in its comment what it does with `extends`.

## Done when

- A test in `flai/internal/mdlint/mdlint_test.go` reproduces I-0603: a root with `.markdownlint-cli2.yaml` holding only `ignores`, and `.markdownlint.yaml` with MD022 `lines_below: 0` and MD025 `front_matter_title: ""`. A file whose front matter has a title, with text directly under its heading, has no finding. It fails without the change.
- A second case gives the cli2 file `config: {extends: base.yaml}` with those rules in `base.yaml` and no `.markdownlint.*` file, and expects no finding.
- Tests cover the precedence: `.markdownlint.yaml` over a cli2 file that has a `config` key; a cli2 file's `config` when it stands alone; a cli2 file without one alone, which gives the defaults; and `.markdownlint.cjs` beside a cli2 file, which lints nothing.
- Tests cover `extends`: a chain of two files in different folders, and a key the naming file overrides.
- Tests cover the failures: an extended file that is missing, one that does not parse, and a cycle, each an error that names the files and ends.
- A test in `kept_test.go` changes only the extended file and expects every file linted again.
- A test in `flai/internal/check/check_test.go` expects one `markdown.config` warning for a missing extended file.
- `flai test` passes on the changed files.

## Notes
