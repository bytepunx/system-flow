# analysis

What the analyzer found: one report per run, named for the day it ran and its focus, `<date>-<focus>.md`, the date as `YYYY-MM-DD` and the focus `bottlenecks`, `intent`, or `risk`, or `all` for a run asked for none. A report's front matter has `title`, `updated`, `status` (`draft` while the analyzer writes it, `active` once the run has ended, and `deprecated` when a later report replaces it), `focus`, and the window its metrics cover, `from` and `to`, as dates. It has one section per finding, with its evidence, its severity, and its estimated impact.

Only the analyzer writes here, and it adds a row below for each report it writes. A finding the operator acts on becomes a story or an issue; this folder records what was found, and `../system/` says how the system is. `flai check` validates every report, and warns of one with no row here and of a row with no report. Convention: `../conventions/strategic-agents.md`.

| Report | Focus | Window | Status |
|--------|-------|--------|--------|
| [2026-10-15-bottlenecks.md](2026-10-15-bottlenecks.md) | bottlenecks | 2026-09-15 to 2026-10-15 | active |
| [2026-11-07-all.md](2026-11-07-all.md) | all | 2026-10-08 to 2026-11-07 | active |
| [2026-11-16-all.md](2026-11-16-all.md) | all | 2026-10-17 to 2026-11-16 | active |
| [2026-11-27-all.md](2026-11-27-all.md) | all | 2026-10-28 to 2026-11-27 | active |
| [2026-12-02-all.md](2026-12-02-all.md) | all | 2026-11-02 to 2026-12-02 | active |
| [2026-12-07-all.md](2026-12-07-all.md) | all | 2026-11-07 to 2026-12-07 | active |
| [2026-12-14-all.md](2026-12-14-all.md) | all | 2026-11-14 to 2026-12-14 | active |
| [2026-12-21-all.md](2026-12-21-all.md) | all | 2026-11-21 to 2026-12-21 | active |
| [2026-12-30-all.md](2026-12-30-all.md) | all | 2026-11-30 to 2026-12-30 | active |
