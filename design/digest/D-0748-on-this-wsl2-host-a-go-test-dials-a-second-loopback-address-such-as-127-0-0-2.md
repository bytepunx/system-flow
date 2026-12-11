---
id: D-0748
title: On this WSL2 host a Go test dials a second loopback address such as 127.0.0.2 from 127.0.0.3, since dialled from 127.0.0.1 its answers go out through Windows and about one connection in 20,000 is reset (I-0466)
kind: cause
sources: [I-0466, S-0932, T-3956, T-3957, I-0467, S-0941, T-4030, T-4033]
topics: [testing, go, code, flai, cli]
paths: [flai/cmd/mcp_http_test.go, flai/cmd/mcp_http_permission_test.go]
date: 2026-12-11
status: active
absorbed_by: ""
asked_again: []
cited: [S-0941, T-4030, TH-1457]
---

# D-0748 On this WSL2 host a Go test dials a second loopback address such as 127.0.0.2 from 127.0.0.3, since dialled from 127.0.0.1 its answers go out through Windows and about one connection in 20,000 is reset (I-0466)

On this host, WSL2 with mirrored networking, a Go test that dials a second loopback address such as 127.0.0.2 dials it from 127.0.0.3, through `loopbackTransport` in `flai/cmd/mcp_http_test.go`. Dialled the usual way it is reset by its peer about once in 20,000 connections, with no flai code at fault.

The cause: Linux dials 127.0.0.2 from 127.0.0.1, and WSL2 routes every TCP answer to 127.0.0.1 out to Windows and back, while the requests stay on `lo`. `ip route get 127.0.0.1 from 127.0.0.2` answers `dev loopback0`. A connection both ways over `lo`, or both ways through Windows, as 127.0.0.1 to itself, was never reset in about a million tries.

The source is not 127.0.0.2 itself: a closed connection holds its port there for a minute, and 4 of 200 runs then failed to listen with `address already in use`. The test also checks its connection's source, since the reset is too rare to drive. From [I-0466](../issues/I-0466-testmcpoverhttplistensoneveryaddress-fails-now-and-then-with-a-connection-reset.md) and S-0932's narrative; [D-0444](D-0444-on-this-wsl2-host-with-mirrored-networking-a-dial-to-a-closed-local-port-such.md) is another effect of the same networking.

A dial from 127.0.0.1 to 127.0.0.1 is exposed too. [I-0467](../issues/I-0467-testastester-s-mcpoverhttp-case-fails-now-and-then-dialling-127-0-0-1-with-an-i.md), TestAsTester's MCPOverHTTP case failing now and then with a 30 s i/o timeout, was closed by S-0941 with this cause, inferred: "TCP to 127.0.0.1 is routed out to Windows and back (dev loopback0, table 127). A 30 s i/o timeout means that round trip dropped every SYN or SYN-ACK of one dial; lo does not drop them, and no flai code can stall the dial." A probe with no flai code made 286,800 dials under load and reproduced no stall, so the cause is the one place left that can drop SYNs, not a measured one.

S-0941's fix, in the test file alone: `testMCPOverHTTP` serves on 127.0.0.2 too, where it can be listened on, and its clients dial it from 127.0.0.3 through `loopbackTransport`, which now returns a `loopbackDialer` that records each connection. The case fails when a client connected from or to 127.0.0.1, which it does every time on Linux without the fix. `flai mcp http` is unchanged.

Still exposed, by I-0467's closing reason: the other tests in `flai/cmd/mcp_http_test.go` and `flai/cmd/mcp_http_permission_test.go` that dial httptest servers on 127.0.0.1. A like timeout or reset there has this cause, and the same fix (wip/archive/agents/S-0941.md, Decisions).
