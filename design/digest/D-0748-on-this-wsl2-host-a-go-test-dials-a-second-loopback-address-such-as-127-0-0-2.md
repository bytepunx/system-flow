---
id: D-0748
title: On this WSL2 host a Go test dials a second loopback address such as 127.0.0.2 from 127.0.0.3, since dialled from 127.0.0.1 its answers go out through Windows and about one connection in 20,000 is reset (I-0466)
kind: cause
sources: [I-0466, S-0932, T-3956, T-3957]
topics: [testing, go, code, flai]
paths: [flai/cmd/mcp_http_test.go]
date: 2026-12-11
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0748 On this WSL2 host a Go test dials a second loopback address such as 127.0.0.2 from 127.0.0.3, since dialled from 127.0.0.1 its answers go out through Windows and about one connection in 20,000 is reset (I-0466)

On this host, WSL2 with mirrored networking, a Go test that dials a second loopback address such as 127.0.0.2 dials it from 127.0.0.3, through `loopbackTransport` in `flai/cmd/mcp_http_test.go`. Dialled the usual way it is reset by its peer about once in 20,000 connections, with no flai code at fault.

The cause: Linux dials 127.0.0.2 from 127.0.0.1, and WSL2 routes every TCP answer to 127.0.0.1 out to Windows and back, while the requests stay on `lo`. `ip route get 127.0.0.1 from 127.0.0.2` answers `dev loopback0`. A connection both ways over `lo`, or both ways through Windows, as 127.0.0.1 to itself, was never reset in about a million tries.

The source is not 127.0.0.2 itself: a closed connection holds its port there for a minute, and 4 of 200 runs then failed to listen with `address already in use`. The test also checks its connection's source, since the reset is too rare to drive. From [I-0466](../issues/I-0466-testmcpoverhttplistensoneveryaddress-fails-now-and-then-with-a-connection-reset.md) and S-0932's narrative; [D-0444](D-0444-on-this-wsl2-host-with-mirrored-networking-a-dial-to-a-closed-local-port-such.md) is another effect of the same networking.
