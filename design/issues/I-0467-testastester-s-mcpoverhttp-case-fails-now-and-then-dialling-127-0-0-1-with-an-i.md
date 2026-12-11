---
id: I-0467
title: TestAsTester's MCPOverHTTP case fails now and then dialling 127.0.0.1 with an i/o timeout
class: defect
status: closed
count: 1
cost: 8m
first_reported: 2026-12-11T05:25:27Z
last_reported: 2026-12-11T05:25:27Z
updated: 2026-12-11T19:39:47Z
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
Closed 2026-12-11T19:39:47Z: S-0941. Cause, inferred: on this WSL2 host with mirrored networking, TCP to 127.0.0.1 is routed out to Windows and back (dev loopback0, table 127). A 30 s i/o timeout means that round trip dropped every SYN or SYN-ACK of one dial; lo does not drop them, and no flai code can stall the dial. A probe with no flai code made 286,800 dials and reproduced no stall, so the cause is the one place left that can drop SYNs, not a measured one. Fix: testMCPOverHTTP serves on 127.0.0.2 too, where it can be listened on, and its clients dial it from 127.0.0.3 through loopbackTransport, so both directions stay on lo. The case fails when a client connected otherwise, which it does every time on Linux without the fix. flai mcp http is unchanged. Still exposed: the other tests in flai/cmd/mcp_http_test.go and mcp_http_permission_test.go that dial httptest servers on 127.0.0.1; a like timeout there has this cause.
