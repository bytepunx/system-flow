---
id: I-0466
title: TestMCPOverHTTPListensOnEveryAddress fails now and then with a connection reset by peer on its second address
class: defect
status: closed
count: 1
cost: 15m
first_reported: 2026-12-11T03:40:18Z
last_reported: 2026-12-11T03:40:18Z
updated: 2026-12-11T06:02:58Z
---

# I-0466 TestMCPOverHTTPListensOnEveryAddress fails now and then with a connection reset by peer on its second address

## Description
TestMCPOverHTTPListensOnEveryAddress fails now and then with a connection reset by peer on its second address

## Instances

### 2026-12-11T03:40:18Z
Story: S-0931.
S-0931's close-out stopped at the integration tier at 9f29cbc58: mcp_http_test.go:832, `127.0.0.2:42260: Get "http://127.0.0.2:42260/mcp": read tcp 127.0.0.1:44351->127.0.0.2:42260: read: connection reset by peer`. S-0931 changes nothing the HTTP MCP server uses. The test passed 20 times in a row by itself at the same commit, so it needs the whole suite's load. The cause was not looked for. I-0372, closed, was about tests losing a port; this failure is another: both listeners were bound and one reset a request. Cost: the close-out run again.

## Remediation

Story S-0932 remediates this issue, created from it at 2026-12-11T04:44:21Z.
Closed 2026-12-11T06:02:58Z: S-0932. Cause: on WSL2 with mirrored networking, every TCP answer to 127.0.0.1 is routed out to Windows and back. Linux dials 127.0.0.2 from 127.0.0.1, so the test's requests stayed on lo while the answers went through Windows, and about one such connection in 20,000 was reset, with no flai code involved. flai's server and the other tests were not at fault. Fix: TestMCPOverHTTPListensOnEveryAddress dials 127.0.0.2 from 127.0.0.3, so both directions stay on lo, and checks its connection's source, which fails without the fix.
