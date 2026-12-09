---
id: TH-1387
title: "This host holds a host-wide checks list: every checks run is refused until it is moved or cleared"
anchor:
  path: system-flow.yaml
status: resolved
participants: [flai serve]
created: 2026-12-08T11:41:54Z
updated: 2026-12-08T21:12:25Z
---

# TH-1387 This host holds a host-wide checks list: every checks run is refused until it is moved or cleared

On system-flow.yaml.

## Entries

### 2026-12-08T11:41:54Z flai serve
This host's configuration holds a host-wide checks list, which reaches no project since ADR-0341: every checks run on this host, in this project too, is refused, with:

> this host's configuration still holds a host-wide checks list (checks.commands: golden-path; checks.timeout_minutes: 15), which reaches no project since ADR-0341: every checks run on this host is refused until the operator moves it to the projects it was written for with flai serve checks move --to <root> [--to <root> ...], or removes it with flai serve checks clear --host-wide

If the list was written for this project, run `flai serve checks move --to /home/alex/git/bytepunx/system-flow` in a shell on the host, naming any other project it was written for with a `--to` of its own; else remove it with `flai serve checks clear --host-wide`. Once the host-wide keys are gone, each project runs its own checks, and flai serve resolves this thread.

### 2026-12-08T21:12:25Z flai serve
Resolved: The host-wide checks list is gone from this host's configuration: each project runs its own checks, its override, else its manifest's `checks:`.
