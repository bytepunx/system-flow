---
id: D-0747
title: "A shell script here gives sort its separator as an argument of its own, sort -t = and never sort -t=, since uutils' sort, on Ubuntu 26.04 and so on GitHub's ubuntu-latest, reads -t= as an empty separator and exits 2"
kind: decision
sources: [S-0930, T-3950]
topics: [testing, ci, scripts]
paths: [scripts/agent-image.sh, scripts/agent-image-test.sh]
date: 2026-12-11
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0747 A shell script here gives sort its separator as an argument of its own, sort -t = and never sort -t=, since uutils' sort, on Ubuntu 26.04 and so on GitHub's ubuntu-latest, reads -t= as an empty separator and exits 2

S-0930 made the `system-flow check` workflow green again on main. GitHub's `ubuntu-latest` is now Ubuntu 26.04, whose coreutils are uutils', and its `sort` refused the `sort -t= -k1,1` in `scripts/agent-image.sh` with `separator must be exactly one character long: ''`, so the smoke tier failed in CI while it passed on the host. GNU, BSD, and uutils sort all take `sort -t = -k1,1`.

When a script passes on the host and fails on CI's Ubuntu 26.04, suspect a uutils difference and try the command in an `ubuntu:26.04` container. A failure inside a pipe hides `sort`'s exit, so it shows only as a wrong result.

To hold the fix on a host with GNU sort, `scripts/agent-image-test.sh` puts a fake `sort` on its `PATH` that refuses `-t=` and otherwise runs the host's. From the story's Decisions (`wip/archive/agents/S-0930.md`):

```text
`scripts/agent-image-test.sh` gained a fake `sort` that refuses `-t=`, so the bug fails the test on a host with GNU sort too.
```

S-0930 also searched `scripts/` and `template/` and found no other form uutils refuses: awk's `-F=` and `sort -t:` both work.

Sources: S-0930, T-3950.
