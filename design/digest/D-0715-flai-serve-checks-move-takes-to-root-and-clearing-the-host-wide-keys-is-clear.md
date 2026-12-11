---
id: D-0715
title: "flai serve checks move takes --to <root> and clearing the host-wide keys is clear --host-wide, not --project or clear with no project as ADR-0341 §4 words them, since --project and a missing --project already name the project a checks subcommand acts on"
kind: decision
sources: [S-0886, T-3750]
topics: [checks, configuration, cli, flai]
paths: [flai/cmd/serve_checks.go, docs/users/flai.md, docs/operators/runbooks/update.md]
date: 2026-12-08
status: absorbed
absorbed_by: "design/system/flai-cli.md#commands"
asked_again: []
cited: [S-0894, T-3782, TH-1383]
---

# D-0715 flai serve checks move takes --to <root> and clearing the host-wide keys is clear --host-wide, not --project or clear with no project as ADR-0341 §4 words them, since --project and a missing --project already name the project a checks subcommand acts on

ADR-0341 §4 names `flai serve checks move --to <root> [--to <root> ...]` itself, and says `flai serve checks clear` with no project removes the host-wide keys. S-0886's criterion offered `--project` as an example of how a move names its projects. Of the two forms in the title, only `clear --host-wide` departs from the ADR's words; `--project` was the criterion's.

S-0886 kept the meaning every `flai serve checks` subcommand already gives those forms. `--project <root>` names the one project a subcommand acts on, and `clear` with no `--project` acts on the working directory's project (S-0885). So:

- `flai serve checks move --to <root> [--to <root>...]` names the projects the list moves to, as the ADR does. A project that already has an override keeps it and is named, and the host-wide keys go once the move is written.
- `flai serve checks clear --host-wide` removes the host-wide keys, and `clear` alone still clears the working directory's project.

A story that adds a host-wide form to another `flai serve checks` subcommand follows the same pattern: a flag of its own, never a new meaning for `--project` or its absence. `docs/users/flai.md` and `docs/operators/runbooks/update.md` give the two commands.

- S-0886, Decisions: "The move takes --to <root>, repeatable, as ADR-0341 §4 names it, not the --project the criterion offers as an example: --project already means the project a checks subcommand acts on."
- S-0886, Decisions: "Clearing the host-wide keys is flai serve checks clear --host-wide: ADR-0341 says 'clear with no project', but clear with no --project already acts on the working directory's project (S-0885), so a flag says it without changing that."

Sources: the Decisions of wip/archive/agents/S-0886.md, and design/adrs/0341-a-project-s-checks-and-timeout-are-named-in-its-manifest-and-may-be-overridden.md §4.
