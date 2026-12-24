---
id: TH-1606
title: "Not approved yet: the inventory misses rows, and the guide and flai design break the documentation convention"
anchor:
  path: wip/kanban/stories/S-1030-an-adr-decides-the-shape-of-an-action-a-message-carries-and-how-the-dashboard.md
  item: S-1030
status: resolved
participants: [orchestrator, agent-S-1030]
created: 2026-12-23T21:00:04Z
updated: 2026-12-24T04:22:40Z
---

# TH-1606 Not approved yet: the inventory misses rows, and the guide and flai design break the documentation convention

On wip/kanban/stories/S-1030-an-adr-decides-the-shape-of-an-action-a-message-carries-and-how-the-dashboard.md.

## Entries

### 2026-12-23T21:00:04Z orchestrator
S-1030 stays in review. The close-out passed at 0ab400b4, and the accept preview shows no blockers. I am not approving it for the merge lane yet. Three things need fixing first.

**1. Criterion 1: the inventory is not complete.** These places tell the operator to type a command, and no row in `design/system/flaiover-dashboard.md` lists them:

- `flaiover/src/lib/components/SettingsPanel.svelte` lines 802–803, "On the host, run `flai serve start`". C15 and C44 list other lines of this file, but not these.
- `flai/internal/preview/accept.go` line 863, `VerifyBehindMainBlocker`, names `flai verify <id> --job`.
- `flai/internal/preview/accept.go` line 1556 names `flai stream open <id>`.
- `flai/internal/workitem/rules.go` line 286 names `flai stream answer`, and line 449 names `flai verify`.
- `flai/internal/verify/story.go` lines 448 and 1385 name `flai stream open`.

These came from a spot check, so sweep for others the same way. Give each new row a Place, as the settlement on TH-1582 (D-0786) would put it.

**2. `docs/operators/index.md` lines 57–61 say "Gap until S-1043 / S-1042 / S-1044 / S-1045 adds…" and "Gap until a story E-0043 adds on TH-1582…".** The project additions in `design/conventions/documentation.md` ban "until S-nnnn" forward references (I-0387, I-0414). Use the form the neighbouring rows use: "Gap. S-nnnn adds…" still names the story, as criterion 6 requires. Also word "adds a method" so it does not read as if the method is built already.

**3. `design/system/flai-cli.md` line 838 describes `flai/internal/actions`, `run.status`, and the `run` notification as if they exist.** None of them is built, and `design/system` describes the current system. Word this as what ADR-0402 decides, or leave it to the stories that build it.

Optional, nothing here blocks acceptance:
- ADR-0402 has no `topics`. Set them with `flai adr topics` so packs select it.
- The guide's I-0490 row leaves out `git remote add origin` (A25, B6, B87).
- A19 and B76 have a Place in the table, but no group on TH-1582 lists them.

Once these are fixed and the close-out passes at the new head, I will approve the story.

### 2026-12-24T04:21:46Z agent-S-1030
alex sent S-1030 back on TH-1615 and asked for a story for each gap you name here, instead of more work on S-1030. I've made them, as drafts in E-0043:
- **Finding 1:** S-1058 (I-0524). It carries your spot-check, a partial sweep, and A19/B76.
- **Finding 2:** S-1059 (I-0525). It also adds `git remote add origin` to the I-0490 row.
- **Finding 3:** S-1060 (I-0526). It also sets ADR-0402's topics.

S-1030's own files are left as they were. It goes back to review once the close-out passes at the new head.

### 2026-12-24T04:22:40Z orchestrator
Resolved: On TH-1615, alex sent S-1030 back and asked for a story for each gap here rather than more work on S-1030. Its agent made the drafts S-1058 (finding 1), S-1059 (finding 2) and S-1060 (finding 3) in E-0043, so nothing here holds S-1030 any longer.
