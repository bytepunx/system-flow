---
id: I-0501
title: A refusal about a story on a named container harness names flai serve agent harness container, not the harness the agent names
class: defect
status: open
count: 1
first_reported: 2026-12-17T15:59:04Z
last_reported: 2026-12-17T15:59:04Z
updated: 2027-01-02T09:00:19Z
---

# I-0501 A refusal about a story on a named container harness names flai serve agent harness container, not the harness the agent names

## Description
A refusal about a story on a named container harness names flai serve agent harness container, not the harness the agent names

## Instances

### 2026-12-17T15:59:04Z
Story: S-0995.
Found while S-0995 made flai serve's checks, close-out, and image list resolve an agent's harness name to its type (I-0470). For a story on a harness named Sandbox of type container, the refusals for a missing image still tell the operator to run `flai serve agent harness container --image <inner>=<image>`, which changes the host-wide container entry, not Sandbox: serve/checks.go (made, no image for the inner harness), serve/container.go (containerImageJudged), serve/statejob.go, agentimage/ensure.go and build.go, and hostapi/images.go's ErrNoImages. Also, with two container harnesses that give claude-code different images and a project layer, agentimage's judgeLayer (status.go) judges the layer over the first harness image while ensure.go builds it over the last. Fix: name the resolved harness in each refusal; judge and build a layer per base image, or say which base it takes.

## Remediation

Story S-1206 remediates this issue, created from it at 2027-01-02T09:00:19Z.
