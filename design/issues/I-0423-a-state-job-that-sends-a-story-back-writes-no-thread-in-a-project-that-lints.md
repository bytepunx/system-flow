---
id: I-0423
title: A state job that sends a story back writes no thread in a project that lints its markdown, so the story's agent is never started on it
class: defect
status: closed
count: 1
cost: 20m
first_reported: 2026-11-29T00:00:02Z
last_reported: 2026-11-29T00:00:02Z
updated: 2026-11-29T00:06:53Z
---

# I-0423 A state job that sends a story back writes no thread in a project that lints its markdown, so the story's agent is never started on it

## Description
A state job that sends a story back writes no thread in a project that lints its markdown, so the story's agent is never started on it

## Instances

### 2026-11-29T00:00:02Z
Story: S-0815.
S-0815's T-3466 test (flai/internal/serve/suites_e2e_test.go) failed a suite in the integration state of a project made from the template. flai serve's state job sent S-0001 back to in-progress, but wrote no thread: the job's reason said the thread would fail the project's markdown lint, MD040 fenced-code-language, at its "The last lines it printed" block. threadText in flai/internal/serve/statejob.go opened that fence with no language, where every other thread flai serve writes gives its fence the language text. statejob_test.go's lab project has no markdown lint, so it never showed. So in any project from the template a failed suite on entering a state sent the story back silently and its agent was never started. Fixed in S-0815's T-3661: the fence's language is text.

## Remediation
Closed 2026-11-29T00:06:53Z: S-0815 (T-3661): threadText's fence is text; flai/internal/serve/suites_e2e_test.go's failing-tier subtest, on a project made from the template with its markdown lint, covers it.
