---
id: D-0808
title: A new script under scripts/ is committed executable, mode 100755, since scripts/smoke.sh runs it by its path, and a run through sh passes without the bit and hides the fault until the close-out's smoke tier
kind: cause
sources: [S-1076]
topics: [testing, code]
paths: [scripts/smoke.sh, scripts/no-git-identity-test.sh]
date: 2026-12-29
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0808 A new script under scripts/ is committed executable, mode 100755, since scripts/smoke.sh runs it by its path, and a run through sh passes without the bit and hides the fault until the close-out's smoke tier

S-1076 added `scripts/no-git-identity-test.sh`, which `scripts/smoke.sh` runs by its path. Smoke is among the last tiers of a close-out, so the fault cost the story a close-out run.

From S-1076's narrative (`wip/archive/agents/S-1076.md`, Decisions):

```text
The close-out's smoke tier found that scripts/no-git-identity-test.sh was
committed as 100644. Its own flai test runs had gone through sh, so they
passed. It is now 100755 (7ac9d77bc).
```

Before the task closes, run a new script by its path, not as `sh <script>`, and check the mode git records with `git ls-files -s scripts/`.

Source: S-1076.
