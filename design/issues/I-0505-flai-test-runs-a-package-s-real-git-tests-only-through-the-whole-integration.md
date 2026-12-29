---
id: I-0505
title: flai test runs a package's real-git tests only through the whole integration suite, so a task that adds them waits about 18 minutes to see them run once
class: efficiency
status: closed
count: 1
cost: 20m
first_reported: 2026-12-20T00:01:16Z
last_reported: 2026-12-20T00:01:16Z
updated: 2026-12-29T19:59:04Z
---

# I-0505 flai test runs a package's real-git tests only through the whole integration suite, so a task that adds them waits about 18 minutes to see them run once

## Description
flai test runs a package's real-git tests only through the whole integration suite, so a task that adds them waits about 18 minutes to see them run once

## Instances

### 2026-12-20T00:01:16Z
Story: S-1017.
S-1017's tasks added real-git tests to flai/internal/upgrade (session, approve, finish), gated under -short as code-quality.md asks. flai test on those paths runs go-test with -short, so the tests only compile there. The integration tier that runs them is all_only and runs go test ./... whole on one core: flai test --all --suite integration took 18m34s to report the four failures in flai/internal/upgrade, and each fix waits the same again. A way to run one package's tests without -short through flai test, such as the integration tier scoped to the packages the paths select, would turn that into seconds.

## Remediation
Closed 2026-12-29T19:59:04Z: S-1078: `flai test --suite integration-changed <paths>` runs the changed packages' Go tests without `-short`, real git included, with those of the packages that import them, on one core and without the whole suite. A story's close-out runs the same tier.
