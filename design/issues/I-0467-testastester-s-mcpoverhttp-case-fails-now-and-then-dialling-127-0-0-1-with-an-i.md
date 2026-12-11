---
id: I-0467
title: TestAsTester's MCPOverHTTP case fails now and then dialling 127.0.0.1 with an i/o timeout
class: defect
status: open
count: 1
cost: 8m
first_reported: 2026-12-11T05:25:27Z
last_reported: 2026-12-11T05:25:27Z
updated: 2026-12-11T17:54:11Z
---

# I-0467 TestAsTester's MCPOverHTTP case fails now and then dialling 127.0.0.1 with an i/o timeout

## Description
TestAsTester's MCPOverHTTP case fails now and then dialling 127.0.0.1 with an i/o timeout

## Instances

### 2026-12-11T05:25:27Z
Story: S-0940.
S-0940's flai test failed once on flai/cmd/mcp_http_test.go:113, sending initialize: dial tcp 127.0.0.1:42024: i/o timeout, at a load average of about 12 with another story's suite running. The run again on the same code passed. The change does not reach that code. I-0466 and I-0309 are about the same tests' other network failures.

## Remediation

Story S-0941 remediates this issue, created from it at 2026-12-11T17:54:11Z.
