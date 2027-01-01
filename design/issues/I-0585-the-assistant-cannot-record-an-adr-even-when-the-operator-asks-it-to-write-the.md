---
id: I-0585
title: The assistant cannot record an ADR, even when the operator asks it to write the project's decisions
class: efficiency
status: closed
count: 1
cost: 10m
first_reported: 2026-12-30T00:14:45Z
last_reported: 2026-12-30T00:14:45Z
updated: 2027-01-01T02:39:37Z
---

# I-0585 The assistant cannot record an ADR, even when the operator asks it to write the project's decisions

## Description
The assistant cannot record an ADR, even when the operator asks it to write the project's decisions

## Instances

### 2026-12-30T00:14:45Z
Project: ghoster.
The operator asked the assistant to write a new project's founding ADRs with its system and technology documents. flai guard refused flai adr new because the assistant's role file lists no such call, while the assistant may write other design documents from the shell under run_commands. The assistant recorded the decisions in a design document instead. The operator has to record each ADR on the dashboard's ADRs page or with flai adr new in a shell, or have a story's agent do it. flai doc lint, which only reads, is refused too, so the assistant checks what it wrote with the project's lint script.

## Remediation
Closed 2027-01-01T02:39:37Z: S-1131: edit_documents opens flai adr new, accept, and topics to the assistant on the main checkout (ADR-0434), and every agent may run flai doc lint and flai file show.
