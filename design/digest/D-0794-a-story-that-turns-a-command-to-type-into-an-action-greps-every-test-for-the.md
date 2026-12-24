---
id: D-0794
title: A story that turns a command to type into an action greps every test for the command's old words, since assertions in test files outside its touches still expect them
kind: decision
sources: [S-1033]
topics: [go, code, planning]
paths: [flai/internal/serve/outdated_test.go, flai/internal/serve/plan_test.go, flai/internal/serve/checks_test.go, flai/internal/serve/verifyjob_test.go, flai/internal/actions/action.go]
date: 2026-12-24
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0794 A story that turns a command to type into an action greps every test for the command's old words, since assertions in test files outside its touches still expect them

S-1033, one of E-0043's stories that replace a command the operator is told to type with an action the dashboard draws as a button, found its tests failing in files the planner had not named. Its narrative (`wip/archive/agents/S-1033.md`, Decisions) says:

> Six assertions in outdated_test.go, plan_test.go, checks_test.go, and verifyjob_test.go still expected flai host upgrade --version and flai image ensure; I changed them to the button's words and widened T-4394's and T-4395's touches to them.

A message's words are asserted far from the code that writes them. So a planner or story's agent on such a story runs `flai touches suggest <S-nnnn> --refs "<command>"`, or greps the tests for the command's words, and adds every test file that names them to the task that changes the message, before the task starts.

Source: S-1033.
