---
id: I-0546
title: Restoring a block of a template upgrade writes the project's lines beside the template lines they replaced, and the file can then be approved and landed
class: defect
status: open
count: 2
first_reported: 2026-12-25T05:14:38Z
last_reported: 2026-12-30T12:12:10Z
updated: 2027-01-02T09:00:30Z
---

# I-0546 Restoring a block of a template upgrade writes the project's lines beside the template lines they replaced, and the file can then be approved and landed

## Description
Restoring a block of a template upgrade writes the project's lines beside the template lines they replaced, and the file can then be approved and landed

## Instances

### 2026-12-25T05:14:38Z
Project: spotter.
Upgrading spotter to v1.1.92. A restore of a project-dropped block inserted the project's lines and left the template's in place: restored in flai/internal/upgrade/blocks.go replaces lines only when the start text holds lines of the block, and inserts otherwise. After the restores every file read as approved, but logging.md and safety.md had two updated: keys, scripts/lint-md.sh ran a second lint without the project's exclusion, scripts/test.sh and scripts/integration.sh ended in the template's 'no tests configured' line, the Makefile had two help recipes, and design/system/overview.md and docs/contributors/index.md had whole sections out of order. In wip/kanban/board.md ready: stood twice and order: was empty. flai check caught only the two conventions. An agent rebuilt the files from main plus the template's real changes. Proposed fix: a restore replaces the template lines the project's lines had replaced, and restoring every block of a file whose template did not change gives back the project's file.

### 2026-12-30T12:12:10Z
Project: broadkeep.
Upgrading 1.1.92 to 1.1.105, a convention file's front matter ended up with the date key twice, the project's line and the template's line, after its block was approved as on disk. The file was approved, then finish failed flai check --strict on the duplicate key. The assistant removed the template's line by hand.

## Remediation

Story S-1213 remediates this issue, created from it at 2027-01-02T09:00:30Z.
