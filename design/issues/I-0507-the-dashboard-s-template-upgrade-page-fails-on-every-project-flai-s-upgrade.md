---
id: I-0507
title: "The dashboard's Template upgrade page fails on every project: flai's upgrade host methods refuse the project field the dashboard adds to every call"
class: defect
status: closed
count: 1
cost: 15m
first_reported: 2026-12-20T08:43:10Z
last_reported: 2026-12-20T08:43:10Z
updated: 2026-12-20T13:10:20Z
---

# I-0507 The dashboard's Template upgrade page fails on every project: flai's upgrade host methods refuse the project field the dashboard adds to every call

## Description
The dashboard's Template upgrade page fails on every project: flai's upgrade host methods refuse the project field the dashboard adds to every call

## Instances

### 2026-12-20T08:43:10Z
The operator opened Template upgrade (/template-upgrade) in the dashboard on a project other than system-flow. The page showed only: Could not read the template upgrade: params: unknown field "project"; upgrade.status takes no params; give {}. Cause: flaiover's channel (flaiover/src/lib/server/agent.ts, around line 849) adds project: <key> to the params of every call, and flai's channel (flai/internal/channel/channel.go, Client.call) checks that key and then passes the params on unchanged. strictParams in flai/internal/hostapi/upgrade.go decodes with DisallowUnknownFields, so it refuses project. Every upgrade method that reads its params through strictParams has the same flaw: upgrade.status, upgrade.file, upgrade.start, upgrade.approve, upgrade.block, upgrade.finish, and upgrade.abandon. The page is therefore unusable from any dashboard, on any project. S-1019's hostapi tests call the methods without project, so the tests passed. In flai 1.135.0 and flaiover 0.77.0 (E-0042). Fix: strictParams accepts and ignores project, which channel.go reserves for the channel (I-0163), or the channel strips project before it dispatches a call. Add a test that calls each upgrade method with project in its params. Until it is fixed, a template upgrade runs only from a shell, with flai upgrade start, approve, block, and finish.

## Remediation

Story S-1023 remediates this issue, created from it at 2026-12-20T12:13:25Z.
Closed 2026-12-20T13:10:20Z: S-1023 fixed it. Client.call in flai/internal/channel/channel.go checks the project key and then removes it from a call's params before dispatch, so the strict decoders of the upgrade.* methods and settings.harness_test no longer refuse it. TestUpgradeMethodsAnswerThroughTheChannelWithTheProjectKeyInTheirParams and TestSettingsHarnessTestAnswersThroughTheChannelWithTheProjectKeyInItsParams in flai/internal/hostapi reproduce the dashboard's call through a real channel. They fail on the old channel.go and pass now.
