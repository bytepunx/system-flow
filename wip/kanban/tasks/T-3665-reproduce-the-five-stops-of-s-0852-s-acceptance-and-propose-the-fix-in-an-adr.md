---
id: T-3665
type: task
nature: research
title: Reproduce the five stops of S-0852's acceptance and propose the fix in an ADR
status: done
parent: S-0859
owner: alex
created: 2026-11-29T07:41:40Z
updated: 2026-11-29T08:09:37Z
transitions:
  - to: ready
    at: 2026-11-29T08:03:18Z
    by: agent-S-0859
  - to: in-progress
    at: 2026-11-29T08:03:18Z
    by: agent-S-0859
  - to: done
    at: 2026-11-29T08:09:37Z
    by: agent-S-0859
stream: S-0859
tags: [flai, sync, merge]
touches: [design/adrs/README.md]
usage:
  source: log
  seconds: 379
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 55
      output: 13819
      cache_read: 4757796
      cache_write: 100001
      cost: 1.8552
---
# T-3665 Reproduce the five stops of S-0852's acceptance and propose the fix in an ADR

## Work

Find why the section merge left each of the five paths of TH-1341 for the agent, and propose one fix from what you find.

- Rebuild base, ours (main), and theirs (S-0852) for each path: `design/workflows/roles/orchestrator.md`, `template/root/design/workflows/roles/orchestrator.md`, `flai/internal/roles/baseline/orchestrator.md`, `design/conventions/strategic-agents.md`, and `template/root/design/conventions/strategic-agents.md`. Main's side is the commits of S-0837, S-0856, S-0854, and S-0845 on those files (`0385103a1`, `f1c01c79d`, `f8621e156`, `b00932f94`, `39ab3d385`, `b338d9724`); S-0852's side is its change in `0c0bf4bda` and the commits before it on its branch. `.flai-cache/conflicts.jsonl` holds the stop at 2026-11-29T07:06:10Z.
- Run `storygit.MergeMarkdown` on each in a throwaway test, and record its error per path.
- The planner's reading, to confirm or correct:
  - The two copies under `template/root/` and the baseline copy fail eligibility. `sharedMarkdown` in `flai/internal/issues/generated.go` takes only the design and docs folders and `claims.shared`.
  - The role file's changed paragraphs lie inside its front matter's `start: |` block. `frontEntries` in `flai/internal/storygit/mdmerge.go` keeps a multi-line key whole, so both sides changing it fail. Only `updated` has a rule.
  - The cause on `design/conventions/strategic-agents.md`, whose body both sides changed on different lines, is not yet known. A rebase replays the branch commit by commit, so an earlier S-0852 commit may have met main's line.
- Write an ADR with `flai adr new`, refining ADR-0276 and ADR-0175. It states the fix for each cause found and the alternatives weighed. For eligibility, one is a markdown file outside wip that carries the documentation standard's front matter (`title`, `updated`, `status`); another is a manifest list of extra paths; another is the template's mirror of the design and docs folders. Accept it with `flai adr accept`.
- If a cause needs a fix that neither T-3666 nor T-3667 covers, say so in this task's Notes and add a task to the story with `flai task new`.

Nothing waits before it: it is the first layer.

## Done when

- Each of the five paths has its cause written in this task's Notes, from `MergeMarkdown`'s error or the eligibility predicate.
- An accepted ADR under `design/adrs/` names the fix for each cause, and `flai check --strict` is clean.

## Notes

The stop was on S-0852's sixth commit, `f5658bf4b`, the first to touch any of the five paths. Base `9596c1edc`, ours `b6b7bb13d` (main before the acceptance), theirs `f5658bf4b`, hand resolution `0c0bf4bda`. Paths 1 to 3 are byte-equal on every side, and so are paths 4 and 5.

| Path | Eligible | `MergeMarkdown` | Cause |
|------|----------|-----------------|-------|
| `design/workflows/roles/orchestrator.md` | yes | `front matter key "start": both sides change it differently` | the `start` block scalar is one front matter entry |
| `template/root/design/workflows/roles/orchestrator.md` | no | as above | eligibility, then the block scalar |
| `flai/internal/roles/baseline/orchestrator.md` | no | as above | eligibility, then the block scalar |
| `design/conventions/strategic-agents.md` | yes | settles, byte-equal to the hand resolution | none of its own: the gate |
| `template/root/design/conventions/strategic-agents.md` | no | settles | eligibility |

The planner's third reading was wrong. `resolvable` in `flai/internal/storygit/sync.go` settles a stop only when every conflicting path is one flai resolves. Paths 2, 3, and 5 were not, so no path was merged, not even 1 and 4. The `updated:` line was not a cause.

In the role file, both sides inserted sentences at different words of one line of the `start:` block (ours after word 164, theirs after word 239 of base line 105). Theirs also changed lines 91 and 107, and ours line 109. A prototype that ran `mergeLines` on the block's lines settled all five, each byte-equal to `0c0bf4bda`.

ADR-0333 decides both fixes: T-3666 builds the block scalar merge and T-3667 the front matter eligibility. No other task is needed. The gate stays all or nothing, and the ADR defers changing it. The repro texts are in the worktree's ignored `bin/S-0859/repro/<1-5>/` (`base.md`, `ours.md`, `theirs.md`, `resolved.md`).
