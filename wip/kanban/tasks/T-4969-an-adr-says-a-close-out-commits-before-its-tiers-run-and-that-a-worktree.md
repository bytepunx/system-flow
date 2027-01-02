---
id: T-4969
type: task
nature: remediation
title: An ADR says a close-out commits before its tiers run and that a worktree changed during the run gets no pass
status: backlog
parent: S-1147
owner: alex
created: 2027-01-02T10:22:12Z
updated: 2027-01-02T10:22:12Z
transitions: []
stream: S-1147
tags: [cli, adr]
touches: [design/adrs/README.md, design/system/workflow.md, design/system/workflow-agents.md, design/system/flai-cli.md]
---
# T-4969 An ADR says a close-out commits before its tiers run and that a worktree changed during the run gets no pass

## Work

Write the ADR with `flai adr new` and accept it. It refines ADR-0229 §5, which keeps a verdict under the commit the close-out made because "that commit holds exactly the files the run verified". I-0519 shows that this is not so. The close-out runs `git add -A` after its tiers, so it commits whatever was edited meanwhile, and `verifyPass.keep` in `flai/internal/serve/verifyjob.go` keeps the pass there without a check.

The plan proposes these decisions. Change one with a reason if the code speaks against it.

1. **Commit first.** The close-out commits what is outstanding before its first `flai verify`. The tiers then run on a commit, and the record names it. With something outstanding and no message, it stops there, before any tier runs.
2. **After a passing verify, only the recorded issues are committed.** `--record-issues` writes issue files after the run. Anything else outstanding then was edited during the run: the close-out commits none of it, names the paths, and stops. Settle how the scripts tell the two apart. The template's script cannot assume the design folder's name.
3. **`flai verify` checks its own worktree.** When the head or an uncommitted or untracked file differs at the end from what the run began with, the run does not pass, stops at a step of its own that names the paths, and is kept under no commit. This covers a project with no close-out script and a run over uncommitted files. Settle whether it also looks as each tier ends, so that a change stops the run early.
4. **No later run reuses a tier of such a run**, not even at the same head and base commit. Today `gate` in `flai/internal/verify/reuse.go` reuses there without reading `Clean`, so an edit that was made during the run and then taken back would leave its tiers reusable.
5. **`flai serve` keeps a verdict under the commit a close-out made only when** the run began clean and the commits since change only issue files. This also covers a worktree whose older script still commits last.

Say what the decision does not catch: an edit made and taken back between two looks.

Bring `design/system/workflow.md` ("The record" and "A close-out after a fix"), `design/system/workflow-agents.md` ("The close-out job"), and the `flai verify` row of `design/system/flai-cli.md` in line.

It waits for nothing. The other tasks build on its decisions.

## Done when

- The ADR is accepted, links ADR-0229, ADR-0156, and ADR-0415, and states each decision above or why it differs.
- The three design documents describe the new order of steps and when a verdict is kept.
- `flai check --strict` and the markdown lint pass.

## Notes
