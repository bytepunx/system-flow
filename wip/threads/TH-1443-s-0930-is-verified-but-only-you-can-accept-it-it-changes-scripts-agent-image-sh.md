---
id: TH-1443
title: "S-0930 is verified, but only you can accept it: it changes scripts/agent-image.sh, which Claude Code protects"
anchor:
  path: wip/kanban/stories/S-0930-agent-image-sh-fails-on-ubuntu-26-04-whose-sort-reads-t-as-an-empty-separator.md
  item: S-0930
status: resolved
participants: [orchestrator, alex]
created: 2026-12-11T02:26:20Z
updated: 2026-12-11T02:34:46Z
---

# TH-1443 S-0930 is verified, but only you can accept it: it changes scripts/agent-image.sh, which Claude Code protects

On wip/kanban/stories/S-0930-agent-image-sh-fails-on-ubuntu-26-04-whose-sort-reads-t-as-an-empty-separator.md.

## Entries

### 2026-12-11T02:26:20Z orchestrator
**Recommended:** accept S-0930, on the board or with:

```sh
flai accept S-0930 --by alex
```

**Why I cannot:** the acceptance preview lists one blocker, `protected_paths`. The branch changes `scripts/agent-image.sh`, so only you accept it (ADR-0106).

**What to read:** two lines in `scripts/agent-image.sh` change from `sort -t=` to `sort -t =`, with a comment. `scripts/agent-image-test.sh` gains a fake `sort` that refuses `-t=`.

**What was checked:** the close-out passed at `b81be5a70`, the branch's head. The verifier found criteria 1 and 3 met.

**What was not:** criterion 2's run in an `ubuntu:26.04` container. The story's agent ticked it, and the story's Notes say `agent-image-test` passed there with the script change alone. Neither the close-out nor the diff shows that run. The `system-flow check` workflow on main shows it once the acceptance is published.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2026-12-11T02:34:46Z alex
Resolved: S-0930 was accepted
