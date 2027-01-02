---
id: I-0619
title: Goroutines in the tests of the MCP server and flai order can report on a test that failed first, which panics the test binary
class: impression
status: open
count: 1
first_reported: 2026-12-31T07:12:33Z
last_reported: 2026-12-31T07:12:33Z
updated: 2027-01-02T09:00:48Z
---

# I-0619 Goroutines in the tests of the MCP server and flai order can report on a test that failed first, which panics the test binary

## Description
Goroutines in the tests of the MCP server and flai order can report on a test that failed first, which panics the test binary

## Instances

### 2026-12-31T07:12:33Z
Story: S-1110.
Found by reading, in the review of S-1110; none was seen to fail. Goroutines in the tests of flai/internal/mcpserver (heldWork and holds in server_test.go; held in work_test.go; two in timing_test.go, one of them in checkHolds, which runs calls given by server_test.go, work_test.go, and folder_test.go; three in permission_test.go, through askPermission) and one in flai/cmd/order_test.go report on their test, some through call or askPermission, which can call Fatalf off the test's goroutine. On success the test receives from each, so it ends after them. When the test fails or times out first, the goroutine can outlive it, and a late report then panics the test binary, as in I-0541, and hides the first failure.

## Remediation

Story S-1226 remediates this issue, created from it at 2027-01-02T09:00:48Z.
