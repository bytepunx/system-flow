---
id: I-0498
title: flai test does not report an environment variable flai newly reads that docs/operators/settings.md does not name, so it first fails in the close-out
class: efficiency
status: closed
count: 1
cost: 15m
first_reported: 2026-12-16T22:27:31Z
last_reported: 2026-12-16T22:27:31Z
updated: 2026-12-17T03:48:10Z
---

# I-0498 flai test does not report an environment variable flai newly reads that docs/operators/settings.md does not name, so it first fails in the close-out

## Description
flai test does not report an environment variable flai newly reads that docs/operators/settings.md does not name, so it first fails in the close-out

## Instances

### 2026-12-16T22:27:31Z
Story: S-0978.
S-0978 had flai guard read CLAUDE_PROJECT_DIR. flai test passed every tier it selected, go-test and settings-index among them, since both run under -short and TestSettingsIndexIsComplete skips there. The close-out's integration tier then failed on it after 11m36s, which cost a whole second close-out. S-0592, which closed I-0304, brought the configuration's and the manifest's keys under -short, but not the environment variables.

## Remediation

Story S-0979 remediates this issue, created from it at 2026-12-17T03:27:19Z.
Closed 2026-12-17T03:48:10Z: fixed by S-0979: TestSettingsIndexIsComplete, which checks the environment variables, no longer skips under -short, and its walk enters no folder it excludes; the settings-index tier, now before go-test, is selected by install.sh, flaiover's sources, and every Go source, so flai test names a variable with no row in about 2s
