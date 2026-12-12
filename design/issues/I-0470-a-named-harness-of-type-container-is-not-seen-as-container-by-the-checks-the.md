---
id: I-0470
title: A named harness of type container is not seen as container by the checks, the verify job, or the image list, which compare the harness name to container
class: defect
status: open
count: 1
first_reported: 2026-12-12T21:15:56Z
last_reported: 2026-12-12T21:15:56Z
updated: 2026-12-12T21:15:56Z
---

# I-0470 A named harness of type container is not seen as container by the checks, the verify job, or the image list, which compare the harness name to container

## Description
A named harness of type container is not seen as container by the checks, the verify job, or the image list, which compare the harness name to container

## Instances

### 2026-12-12T21:15:56Z
Story: S-0944.
S-0944 resolves an agent's harness name to its type at the start (ADR-0372), but the checks container (serve/checks.go checksContainerOf), the verify job's container (serve/verifyjob_container.go), and the images the project needs (agentimage.Needed, read by serve/imagejob.go, check/image.go, cmd/image.go) still compare the agent's harness to the literal container. An agent on a harness of type container under a name of its own, such as Sandbox, starts in its container, but its checks and verify run on the host, and flai image ensure builds no image for it. They should resolve the name through the project's harnesses and take the named harness's images, as the start does.

## Remediation
