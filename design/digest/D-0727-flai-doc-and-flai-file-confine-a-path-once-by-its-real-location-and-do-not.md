---
id: D-0727
title: flai doc and flai file confine a path once, by its real location, and do not check it again before the read, unlike ADR-0300's log.read, since turning a file into a link in that window needs write access to the checkout
kind: decision
sources: [S-0903, I-0392]
topics: [security, flai, cli, go, code]
paths: [flai/internal/docedit/confine.go, flai/internal/docedit/file.go, flai/internal/docedit/docedit.go, design/system/flai-cli.md]
date: 2026-12-09
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0727 flai doc and flai file confine a path once, by its real location, and do not check it again before the read, unlike ADR-0300's log.read, since turning a file into a link in that window needs write access to the checkout

S-0903 fixed I-0392: `flai file show` and `flai doc show` followed a symlink under `design/` or `docs/` out of the repository. `flai/internal/docedit/confine.go` now judges a path by its real location, every link followed, against the real root of the checkout or worktree it was found in. `design/system/flai-cli.md` records that check. It does not record that the check runs once, with no second check between it and the read.

The decision, from S-0903's Decisions (`wip/archive/agents/S-0903.md`):

```text
No re-check of the file between the confine and the read, unlike ADR-0300's log.read: changing a file into a link in that window needs write access to the checkout, which reaches the outside files already. The fix is for committed links, as I-0392 describes.
```

So a later story need not add a check-then-read guard to `docedit` for that window. ADR-0300 (`design/adrs/0300-the-dashboard-reads-a-log-flai-wrote-through-log-read-confined-to-the-project-s.md`) refuses a file that changes between the check and the read for `log.read`, which also reads flai serve's state folder, outside the checkout, where every served project's agent runs live.
