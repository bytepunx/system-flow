---
id: I-0434
title: flai guard refuses a story's agent a Bash line that names a path under flai/internal/kluster/, reading it as the kluster program
class: efficiency
status: closed
count: 1
cost: 5m
first_reported: 2026-11-29T10:20:46Z
last_reported: 2026-11-29T10:20:46Z
updated: 2026-12-09T16:05:51Z
---

# I-0434 flai guard refuses a story's agent a Bash line that names a path under flai/internal/kluster/, reading it as the kluster program

## Description
flai guard refuses a story's agent a Bash line that names a path under flai/internal/kluster/, reading it as the kluster program

## Instances

### 2026-11-29T10:20:46Z
Story: S-0862.
S-0862's agent ran `wc -l flai/internal/serve/kluster.go ... flai/internal/kluster/deploy.go flai/internal/kluster/request.go` in its worktree. flai guard refused it: "the story's agent cannot run \"flai/internal/kluster/\": the project's cluster is flai's ... an agent runs the kluster program only as kluster status (ADR-0292 §2)". The line runs wc, not kluster; the guard took a path argument whose segment is `kluster` for the program. Every sub-agent of S-0862 (T-3681 to T-3684) had to be told to write such paths with a glob (`flai/internal/k*ster/...`) or cd first, and `git apply` of patches touching that folder passed only because the paths were inside the patch file. The guard should match the kluster program only as a command word (the first word of a simple command, or after a pipe, `&&`, `;`, `exec`, `sudo`, and the like), not as a path segment of an argument.

## Remediation

Story S-0913 remediates this issue, created from it at 2026-12-09T00:06:22Z.
Closed 2026-12-09T16:05:51Z: S-0913 fixed it: flai guard's shell reading (parse in flai/internal/guard/guard_shell.go) keeps a brace expansion such as flai/internal/kluster/{deploy.go,request.go} in its word and splits a line at a brace only where it is a group's own word, so a path naming the kluster folder is an argument, not the kluster program; TestNoAgentRunsTheKlusterProgramOrFlaisKubeconfig and TestCommandsKeepARedirectionWhole reproduce it
