---
id: D-0551
title: "TestComponentsServeEndsWhenViteExits failed under load because its crash-mode fake vite exited on a 300 ms timer that raced flai's 150 ms poll; the fake now exits only after it has answered once (I-0325)"
kind: cause
sources: [I-0325, S-0650, T-2836, I-0331, I-0329, S-0652, T-2841, T-2859]
topics: [testing, flai, go, code]
paths: [flai/cmd/components_test.go, design/issues/I-0325-testcomponentsserveendswhenviteexits-fails-under-load-the-fake-vite-exits.md, flai/internal/serve/components_test.go, flai/internal/components/devserver_test.go, design/issues/I-0331-testadevserverthatexitsonitsownisforgottenwithitserror-fails-the-integration.md]
date: 2026-11-10
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0551 TestComponentsServeEndsWhenViteExits failed under load because its crash-mode fake vite exited on a 300 ms timer that raced flai's 150 ms poll; the fake now exits only after it has answered once (I-0325)
