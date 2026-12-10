---
id: D-0570
title: A flaiover route test whose first case pays the route's cold import after vi.resetModules() gets a 30 s timeout on its describe block, since the import, not the test's own steps, outlasts vitest's 5 s default under load (I-0341)
kind: cause
sources: [I-0341, S-0669, T-3072]
topics: [testing, flaiover, sveltekit, code]
paths: [flaiover/src/routes/api/agent/agent.test.ts, design/issues/I-0341-agent-test-ts-s-does-not-ask-a-candidate-for-project-info-times-out-at-vitest-s.md]
date: 2026-11-10
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0570 A flaiover route test whose first case pays the route's cold import after vi.resetModules() gets a 30 s timeout on its describe block, since the import, not the test's own steps, outlasts vitest's 5 s default under load (I-0341)
