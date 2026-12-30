---
id: D-0820
title: A script under scripts/ is not edited while a flai test tier or a close-out runs it, since sh reads the file as it runs and an edit then fails a run whose tests all passed
kind: cause
sources: [S-1085]
topics: [testing, verify]
paths: [scripts/integration.sh, scripts/close-out.sh]
date: 2026-12-30
status: active
absorbed_by: ""
asked_again: []
cited: [T-4684]
---

# D-0820 A script under scripts/ is not edited while a flai test tier or a close-out runs it, since sh reads the file as it runs and an edit then fails a run whose tests all passed

S-1085's agent started `flai test --suite integration-changed flai/internal/taskdone`, which runs `scripts/integration.sh`, and edited that script before the run ended. The run failed though every package had passed. From its narrative (`wip/archive/agents/S-1085.md`, Decisions):

```text
The first `flai test --suite integration-changed flai/internal/taskdone`
failed after its last package had passed, only because scripts/integration.sh
was edited while sh was still reading it. It is run again with the script left
alone.
```

The second run passed in 14m5s with the scripts left alone. So a story that changes a script a tier runs finishes its edits to it, comments included, before it starts that tier, and leaves it alone until the run ends. When a run fails after its last test passed, check whether its script changed meanwhile before looking for a cause in the code, and run it again.

Source: S-1085.
