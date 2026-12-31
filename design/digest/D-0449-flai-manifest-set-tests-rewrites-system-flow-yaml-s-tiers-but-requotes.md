---
id: D-0449
title: "flai manifest set tests= rewrites system-flow.yaml's tiers but requotes unrelated paths lines, so a story that changes one tier hand-edits the manifest and validates it with flai check"
kind: decision
sources: [S-0547, S-0644, S-0805, S-0927, S-0931]
topics: [testing, cli, flai]
paths: [system-flow.yaml, flai/internal/manifest/settings.go, flai/internal/verify/select_test.go]
date: 2026-11-02
status: absorbed
absorbed_by: design/system/project-manifest.md
asked_again: []
cited: [S-0805, S-0839, S-0927, S-0931, T-2560, T-4812, T-4827, TH-1172, TH-1298]
---

# D-0449 flai manifest set tests= rewrites system-flow.yaml's tiers but requotes unrelated paths lines, so a story that changes one tier hand-edits the manifest and validates it with flai check

S-0547 added `when: ["flai/**", "template/**"]` to this repository's `integration` and `smoke` tiers. Its narrative (`wip/archive/agents/S-0547.md`, § Decisions) records why it did not use flai's own command: "It is hand-edited in `system-flow.yaml`: `flai manifest set tests=` wrote the same tiers but requoted four unrelated `paths` lines, which would add conflicts with S-0548. `flai check` validates the hand edit."

So a story that changes one test tier while another open story also changes `system-flow.yaml` edits the tier by hand, keeps the other lines as they are, and runs `flai check` on the result, rather than rewriting the whole `tests` list with `flai manifest set`. The design does not record the requoting; `design/system/project-manifest.md` describes the keys only.

S-0644 did the same when it added the `design-routes` tier: "The manifest's `tests` block is edited by hand, as S-0592 did for `settings-index` (38e021d62); no flai command writes it." A repository-manifest test in `flai/internal/verify/select_test.go` then holds the new tier in the manifest, as S-0644's `TestRepositoryManifestChecksTheDashboardDesignsRoutesWhenEitherChanges` does.

S-0805 held to it again when it gave every tier of this repository a `suite:` (`wip/archive/agents/S-0805.md`, § Decisions): "system-flow.yaml's tiers are edited by hand, not with flai manifest set tests=, which requotes unrelated paths lines (D-0449)."

S-0927 did so to take `queue` and `when` out of the two tiers again, when the patterns moved to `verify.when` in `design/workflows/board.md` (ADR-0359): "`system-flow.yaml`'s tiers are edited by hand, as D-0449 and D-0703 say, since no flai command takes a retired key out without requoting other lines" (`wip/archive/agents/S-0927.md`, § Decisions).

S-0931 ended the need for it on 2026-12-11. `flai manifest set tests=` now keeps each tier's field whose value does not change on its lines as they were, quotes and comments included, and writes anew only the fields that change. Its narrative (`wip/archive/agents/S-0931.md`, § Decisions): "A field whose value does not change keeps its lines as they are. That keeps the comments inside a list over several lines where they were, and leaves the quotes of unchanged fields alone, which D-0449 works around." So, with flai 1.115.60 or newer, a story changes a tier with the command, not by hand. `design/system/project-manifest.md`, under `flai manifest set`'s "How it writes", says so.

Sources: the narratives of S-0547, S-0644, S-0805, S-0927, and S-0931, § Decisions.
