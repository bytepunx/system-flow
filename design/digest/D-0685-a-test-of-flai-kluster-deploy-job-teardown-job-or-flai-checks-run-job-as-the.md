---
id: D-0685
title: A test of flai kluster deploy --job, teardown --job, or flai checks run --job as the host runs them makes the main checkout's .flai-cache/kluster first, since a checkout without it asks through the story's agent cache folder
kind: decision
sources: [S-0849, T-3658]
topics: [kluster, go, code, testing]
paths: [flai/cmd/kluster_test.go, flai/internal/kluster/request.go]
date: 2026-11-29
status: active
absorbed_by: ""
asked_again: []
cited: [TH-1339]
---

# D-0685 A test of flai kluster deploy --job, teardown --job, or flai checks run --job as the host runs them makes the main checkout's .flai-cache/kluster first, since a checkout without it asks through the story's agent cache folder

Under [ADR-0327](../adrs/0327-a-story-s-container-asks-flai-serve-for-its-kluster-jobs-through-a-requests.md) §1, `kluster.RequestsFor` in `flai/internal/kluster/request.go` picks where a `--job` command asks. It asks through the main checkout's `.flai-cache/kluster/requests/` when `.flai-cache/kluster` is there, as it is on a host. When it is absent, as in a story's container, it asks through `.flai-cache/agents/S-nnnn/kluster-requests/`. A fresh test project has no `.flai-cache/kluster`, so a test that means the host's path has to make it. Otherwise the command asks through the story's folder, and a test that waits on the main checkout's folder sees nothing.

- S-0849, Decisions: "T-3658 widened its touches to flai/cmd/kluster_test.go. Under ADR-0327 §1, a checkout with no .flai-cache/kluster asks through the story's folder, so the host --job tests' fixture jobProject now makes the main checkout's .flai-cache/kluster, as a host has it. The alternative was to change RequestsFor's rule, which would go against the ADR."

`jobProject` in `flai/cmd/kluster_test.go` does this with `os.MkdirAll(kluster.Dir(root), 0o755)`. A test of the container's path leaves the folder out.

Sources: the Decisions of wip/archive/agents/S-0849.md.
