---
id: D-0728
title: "In review, a checks run alone whose manifest or kluster block cannot be read at the namespace's commit fails at the checks step and sends the story back, as after a deploy; a checks run an agent or the operator asks for is refused instead"
kind: decision
sources: [S-0901, T-3870]
topics: [kluster, checks, flai]
paths: [flai/internal/serve/kluster.go, flai/internal/serve/checks.go, design/system/kluster.md, design/adrs/0353-a-story-s-checks-run-takes-its-commands-and-timeout-from-the-host-s-override.md]
date: 2026-12-09
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0728 In review, a checks run alone whose manifest or kluster block cannot be read at the namespace's commit fails at the checks step and sends the story back, as after a deploy; a checks run an agent or the operator asks for is refused instead

ADR-0353 §3 and §5 say a story's checks run whose `system-flow.yaml` or `kluster:` block cannot be read at the commit its namespace was deployed with is refused before it starts, naming the commit, and never falls back to main's. `design/system/kluster.md` § The steps and their variables says the same.

S-0901 found in T-3870's review that the review's checks run alone (S-0835, `kluster.ReviewNeeds`) would then end refused with no thread, so a story in review would sit with nothing telling its agent why. Its narrative records the decision:

```text
The review's checks run alone, whose manifest or block cannot be read at the namespace's commit, fails at the checks step and sends the story back like the after-deploy path, rather than ending refused with no thread (found in T-3870's review); an asked run is still refused.
```

So the kluster pass treats that case as a failed checks run: it opens the checks' thread and moves the story by the send-back transition. A run asked for through `flai checks run`, its `--job`, or `kluster_checks` is still refused, naming the commit.

Sources: S-0901 (`wip/archive/agents/S-0901.md` § Decisions), T-3870; [ADR-0353](../adrs/0353-a-story-s-checks-run-takes-its-commands-and-timeout-from-the-host-s-override.md).
