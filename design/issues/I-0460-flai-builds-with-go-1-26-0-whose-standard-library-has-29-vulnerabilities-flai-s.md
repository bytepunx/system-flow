---
id: I-0460
title: flai builds with Go 1.26.0, whose standard library has 29 vulnerabilities flai's code reaches, all fixed in go1.26.12
class: defect
status: closed
count: 1
cost: 10m
first_reported: 2026-12-09T20:47:43Z
last_reported: 2026-12-09T20:47:43Z
updated: 2026-12-10T04:13:54Z
---

# I-0460 flai builds with Go 1.26.0, whose standard library has 29 vulnerabilities flai's code reaches, all fixed in go1.26.12

## Description
flai builds with Go 1.26.0, whose standard library has 29 vulnerabilities flai's code reaches, all fixed in go1.26.12

## Instances

### 2026-12-09T20:47:43Z
Story: S-0905.
S-0905's vulnerability-scan workflow runs govulncheck v1.10.0 on flai/ with flai/go.mod's Go 1.26.0, the Go the release builds with. On 2026-12-09 it reported 29 standard-library vulnerabilities that flai's code reaches (net/url, crypto/x509, net/http and others), each fixed in a later 1.26 patch, the newest go1.26.12, and no reachable module vulnerability, so the scan fails until Go moves. The bump touches flai/go.mod's go line, ARG GO_VERSION in flai/images/system-flow/Dockerfile, system-flow.yaml's agent image args GO_VERSION (the operator's), and design/tech/go.md, and the agent image must be rebuilt. TH-1430 keeps the scan on go.mod's Go and leaves the bump to a story of its own.

## Remediation

Story S-0924 remediates this issue, created from it at 2026-12-10T02:33:12Z.
Closed 2026-12-10T04:13:54Z: S-0924: flai/go.mod's `toolchain go1.26.12` line, which actions/setup-go v7.0.0 installs in every workflow, so the release builds and the vulnerability scan scans with go1.26.12; govulncheck v1.10.0 with go1.26.12 over flai/ reports No vulnerabilities found. The bedrock and system-flow agent images' GO_VERSION and system-flow.yaml's agent.image.args.GO_VERSION are 1.26.12, on golang's Alpine 3.25, and scripts/ci-pins.sh now fails any of them that differs from flai/go.mod's Go, with a ci-pins-test.sh case for the drift I-0460 found.
