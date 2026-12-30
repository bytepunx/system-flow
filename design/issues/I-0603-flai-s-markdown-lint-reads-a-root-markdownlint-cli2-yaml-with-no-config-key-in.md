---
id: I-0603
title: flai's markdown lint reads a root .markdownlint-cli2.yaml with no config key in place of .markdownlint.yaml, and follows no extends, so it lints wip/ with markdownlint's default rules
class: defect
status: closed
count: 1
cost: 30m
first_reported: 2026-12-30T13:49:21Z
last_reported: 2026-12-30T13:49:21Z
updated: 2026-12-30T16:10:55Z
---

# I-0603 flai's markdown lint reads a root .markdownlint-cli2.yaml with no config key in place of .markdownlint.yaml, and follows no extends, so it lints wip/ with markdownlint's default rules

## Description
flai's markdown lint reads a root .markdownlint-cli2.yaml with no config key in place of .markdownlint.yaml, and follows no extends, so it lints wip/ with markdownlint's default rules

## Instances

### 2026-12-30T13:49:21Z
Story: S-0150.
Met in authstar, its I-0103 (S-0117, flai 1.122.7; traced by S-0150 on 2026-12-30 at flai 1.136.29, commit 983ab5e0f). With a .markdownlint-cli2.yaml at the root holding only gitignore and ignores beside .markdownlint.yaml, flai check --strict reported 3698 wip/ warnings (MD022 2569, MD025 1127) that the project's rules allow, and exited 1; markdownlint-cli2 itself reported none. Cause, in flai/internal/mdlint/config.go (last changed in 0a6d34dc0, S-0600): Load returns the first file in ConfigFiles, where .markdownlint-cli2.yaml comes before .markdownlint.yaml, so .markdownlint.yaml is never read; Parse keeps only a cli2 file's config key, so a cli2 file without one gives an empty rule set and every rule takes default: true; and Parse skips extends, so config: {extends: .markdownlint.yaml} changes nothing. markdownlint-cli2 takes the rules from the `.markdownlint.*` file in the same folder when the cli2 file has no config key, and follows extends. TestConfig in flai/internal/mdlint/mdlint_test.go covers only a cli2 file that has a config key. Proposed fix: in Load, when the cli2 file found has no config key, go on down ConfigFiles and take the rules from the first `.markdownlint.*` file, keeping Path naming the file the rules came from and hashing both files' bytes so kept findings under .flai-cache are linted again when either changes; in Parse, follow extends, relative to the file naming it, refusing a cycle. Reproducing test in flai/internal/mdlint: a root with .markdownlint-cli2.yaml holding only `ignores: [node_modules/**]`, and .markdownlint.yaml with MD022: {lines_below: 0} and MD025: {front_matter_title: ''}; lint a wip/ file whose front matter holds a title, followed by a # Heading with text directly below it. It fails today with MD022 and MD025 and passes once Load reads .markdownlint.yaml; a second case gives the cli2 file config: {extends: .markdownlint.yaml} and expects the same. authstar works around it with no cli2 file at its root: the ignore list is scripts/lint-md.markdownlint-cli2.yaml, passed with --config.

## Remediation

Story S-1103 remediates this issue, created from it at 2026-12-30T15:04:39Z.
Closed 2026-12-30T16:10:55Z: Fixed by S-1103. `mdlint.Load` in `flai/internal/mdlint/config.go` now takes the rules from the file markdownlint-cli2 takes them from, and follows `extends` from file to file. `TestRulesComeFromTheFileMarkdownlintCli2TakesThemFrom` reproduces the cause: a cli2 file that only ignores paths beside `.markdownlint.yaml`, and one whose `config` extends a file. The fix goes further than the proposal above: a `.markdownlint.*` file wins even when the cli2 file has a `config` key, as it does in markdownlint-cli2 0.24.2. Once authstar runs a flai release with this fix, it can move its ignore list from `scripts/lint-md.markdownlint-cli2.yaml` back to its root.
