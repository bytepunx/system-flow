---
id: D-0772
title: flai image takes its docker program from the harness entry named container, not from each named container harness, and lists each image once by ref, the operator's image winning over flai's default of the same ref
kind: decision
sources: [S-0995, I-0470]
topics: [agents, harness, flai, cli]
paths: [flai/cmd/image.go, flai/internal/agentimage/agentimage.go]
date: 2026-12-17
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0772 flai image takes its docker program from the harness entry named container, not from each named container harness, and lists each image once by ref, the operator's image winning over flai's default of the same ref

S-0995 (T-4194) made `agentimage.Needed` take a resolver, so `flai image status`, `ensure`, and `build`, the image job, and `flai check`'s `agent.image` list the images of every named harness of type `container` (I-0470). Two choices came with it.

From S-0995's narrative (`wip/archive/agents/S-0995.md`, Decisions):

```text
T-4194 kept flai image's docker program from the entry named container, not
each named harness's, and dedupes images by ref with the operator's image
winning over flai's default of the same ref.
```

So a `--program` set on a named container harness does not change the docker that `flai image` runs. When two harnesses give one image ref, it appears once, as the operator's.
