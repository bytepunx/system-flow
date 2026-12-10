---
id: T-3926
type: task
nature: remediation
title: The whole repository lints clean under the new markdownlint-cli2
status: backlog
parent: S-0926
owner: alex
created: 2026-12-10T02:36:22Z
updated: 2026-12-10T02:36:38Z
transitions: []
stream: S-0926
tags: [markdownlint, dependencies]
touches: [".markdownlint.yaml"]
after: [T-3925]
---
# T-3926 The whole repository lints clean under the new markdownlint-cli2

## Work

A new markdownlint may report findings that 0.20.0 passed. It may add rules, change a rule's defaults, or parse an edge case differently, and the `markdown` tier and CI then fail on files this story never meant to change (I-0462).

Run `scripts/lint-md.sh` with no files, which lints every markdown file with the globs and the config that `system-flow-check.yml` uses. Handle each finding the new pin reports in one of two ways:

- Fix the markdown where the rule fits how this repository writes. `markdownlint-cli2 --fix` fixes most rules. Run it only on the files named, and review the diff.
- Where a new rule or a changed default contradicts how this repository writes, set the rule in `.markdownlint.yaml` with a comment saying why, as `MD060` is. Then decide whether `template/root/.markdownlint.yaml` needs the same line, and say which in the narrative's `## Decisions`. Template projects run the newest markdownlint through `npx`, so they meet the rule already.

The files this changes cannot be named before the lint runs. `flai task done` widens the touches with them. When the lint reports nothing, record that in `## Notes` and change no file.

This task waits for T-3925, since it lints with the pin that task installs. It shares no path with T-3928, so the two run together.

## Done when

- [ ] `scripts/lint-md.sh`, with no files, exits 0 with the new pin.
- [ ] Each rule set or turned off in `.markdownlint.yaml` carries a comment giving the reason, and `## Decisions` names it.
- [ ] `## Notes` lists the findings the new pin reported, by rule and count, or says it reported none.

## Notes
