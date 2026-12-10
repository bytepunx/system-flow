---
id: I-0462
title: markdownlint-cli2 0.20.0's lockfile holds two high advisories, in js-yaml and markdown-it, that npm audit fails on and only markdownlint-cli2 0.24.2 fixes
class: defect
status: closed
count: 1
cost: 5m
first_reported: 2026-12-09T20:53:53Z
last_reported: 2026-12-09T20:53:53Z
updated: 2026-12-10T03:52:45Z
---

# I-0462 markdownlint-cli2 0.20.0's lockfile holds two high advisories, in js-yaml and markdown-it, that npm audit fails on and only markdownlint-cli2 0.24.2 fixes

## Description
markdownlint-cli2 0.20.0's lockfile holds two high advisories, in js-yaml and markdown-it, that npm audit fails on and only markdownlint-cli2 0.24.2 fixes

## Instances

### 2026-12-09T20:53:53Z
Story: S-0905.
S-0905's vulnerability-scan workflow runs npm audit --audit-level=high on scripts/tools/markdownlint/package-lock.json, which pins markdownlint-cli2 0.20.0. On 2026-12-09 it gave 6 vulnerabilities, 2 high: js-yaml 4.0.0 to 4.3.1 (quadratic-CPU advisories) and markdown-it up to 14.3.2 (ReDoS and quadratic advisories), and a moderate one in katex through micromark-extension-math, so the npm-audit job fails for that folder. npm offers no fix but markdownlint-cli2 0.24.2, which it marks breaking: a new markdownlint may change what scripts/lint-md.sh reports across the repository and what flai's own lint is tested against (scripts/mdlint-fixtures.sh regenerates flai/internal/mdlint/testdata/cases/expected.txt). The tool lints this repository's own markdown, so the inputs are trusted and the risk is low. scripts/tools/pnpm's lockfile audits clean.

## Remediation

Story S-0926 remediates this issue, created from it at 2026-12-10T02:33:14Z.
Closed 2026-12-10T03:52:45Z: S-0926: markdownlint-cli2 is pinned at 0.24.2 in scripts/tools/markdownlint/package.json, and package-lock.json is rewritten from it. npm audit --audit-level=high in that folder, the command the npm-audit job runs, exits 0: the js-yaml and markdown-it high advisories are gone, and only 4 low advisories remain, through katex. The CI lint action moves to v25.1.0, which bundles the same 0.24.2. The repository lints clean under it, and flai's mdlint follows its one change: an email address right after a colon is now a bare email (MD034).
