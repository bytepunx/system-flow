---
id: D-0652
title: "Go tests run inside a close-out job inherit FLAI_VERIFY_PROGRESS=1 from flai serve, so a test that expects no progress output clears the variable with t.Setenv(closeout.ProgressEnv, \"\") first (I-0395)"
kind: cause
sources: [I-0395, S-0797, T-3491, S-0804]
topics: [testing, go, code, close-out]
paths: [flai/cmd/verify_test.go, flai/internal/serve/verifyjob.go]
date: 2026-11-17
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0652 Go tests run inside a close-out job inherit FLAI_VERIFY_PROGRESS=1 from flai serve, so a test that expects no progress output clears the variable with t.Setenv(closeout.ProgressEnv, "") first (I-0395)
