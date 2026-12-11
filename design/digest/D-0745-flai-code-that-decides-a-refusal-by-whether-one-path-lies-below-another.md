---
id: D-0745
title: flai code that decides a refusal by whether one path lies below another compares the two with their symbolic links resolved too, as pathWithin in flai/cmd/verify.go does, since git answers a resolved path and the refusal fails open behind a link
kind: decision
sources: [S-0928, T-3949]
topics: [flai, cli, go, code, security]
paths: [flai/cmd/verify.go, flai/cmd/verify_test.go]
date: 2026-12-11
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0745 flai code that decides a refusal by whether one path lies below another compares the two with their symbolic links resolved too, as pathWithin in flai/cmd/verify.go does, since git answers a resolved path and the refusal fails open behind a link

In a story's agent container flai refuses `flai stream sync` and `flai task done`. `pathWithin` in `flai/cmd/verify.go` helps decide it: it says whether one path lies below another. It compared a main checkout's path, which git answers with every link resolved, with a path named through a link. Behind a symlinked folder, as below macOS's `/var`, the two never matched, so the commands ran where they must refuse.

S-0928 found it when integration tests failed with `TMPDIR` a symlink (T-3949), and fixed the code. From its Decisions (`wip/archive/agents/S-0928.md`):

```text
`pathWithin` in `flai/cmd/verify.go` is fixed in the code and not in the tests, because the refusal it decides failed open behind a symlink.
```

`pathWithin` now answers yes when the paths match as named or with the links of both resolved. A path that does not resolve, such as one that does not exist, is judged as named alone.

So a later check that compares a path git printed with one flai was given resolves both, and a test that fails only under a symlinked `TMPDIR` may be showing a fault in the code. D-0616 covers the tests whose comparison alone is wrong.

Source: S-0928 (wip/archive/agents/S-0928.md, Decisions).
