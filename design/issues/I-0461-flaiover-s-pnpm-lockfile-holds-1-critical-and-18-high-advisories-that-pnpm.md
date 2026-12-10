---
id: I-0461
title: flaiover's pnpm lockfile holds 1 critical and 18 high advisories that pnpm audit fails on, most fixed by patch updates and one only by SvelteKit 3
class: defect
status: closed
count: 1
cost: 10m
first_reported: 2026-12-09T20:47:49Z
last_reported: 2026-12-09T20:47:49Z
updated: 2026-12-10T20:37:17Z
---

# I-0461 flaiover's pnpm lockfile holds 1 critical and 18 high advisories that pnpm audit fails on, most fixed by patch updates and one only by SvelteKit 3

## Description
flaiover's pnpm lockfile holds 1 critical and 18 high advisories that pnpm audit fails on, most fixed by patch updates and one only by SvelteKit 3

## Instances

### 2026-12-09T20:47:49Z
Story: S-0905.
S-0905's vulnerability-scan workflow runs pnpm audit --audit-level=high on flaiover/pnpm-lock.yaml. On 2026-12-09 the whole lockfile gave 1 critical, 18 high, 21 moderate, and 13 low (--prod alone: 9 high, 4 moderate, 9 low), so the job fails. High in production: @grpc/grpc-js 1.14.4 (fixed 1.14.5), devalue 5.9.2 (5.9.3), dompurify 3.4.15 (3.5.0), lodash-es 4.17.23 (4.18.0, reached only by moving mermaid to 12.4.1, whose chevrotain 13 drops it), markdown-it 15.0.2 (15.0.3), ws 8.21.3 (8.23.0). Dev: cross-spawn 7.0.6 via eslint, the critical (7.1.1), undici 8.10.2 via jsdom (8.12.2), source-map-js 1.2.1 (1.2.2), vite 8.3.0 (8.3.3). In a scratch copy, pnpm update of those within raised floors (vite ^8.4.2, markdown-it ^15.0.3, mermaid ^12.4.1, ws ^8.23.1) cleared every production advisory and left one high: @sveltejs/kit 2.70.3 GHSA-3r8g-jcqq-3p5j, fixed only in Kit 3.1.1, a denial of service in remote-function form parsing, which flaiover does not use (no *.remote.* files or $app/server imports). That one needs Kit 3 or an auditConfig.ignoreGhsas entry with its reason.

## Remediation

Story S-0925 remediates this issue, created from it at 2026-12-10T02:33:13Z.
Closed 2026-12-10T20:37:17Z: S-0925 raised the floors of vite, markdown-it, mermaid, and ws in flaiover/package.json and moved the lockfile past every fixable high and critical advisory, and ignores the one left, GHSA-3r8g-jcqq-3p5j in SvelteKit 2, in flaiover/pnpm-workspace.yaml, since flaiover has no remote functions, which src/lib/audit-ignores.test.ts holds true. pnpm audit --audit-level=high exits 0.
