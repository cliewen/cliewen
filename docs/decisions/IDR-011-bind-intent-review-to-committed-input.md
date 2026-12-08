---
id: IDR-011
type: decision
status: inferred
author: agent
accepted-by: []
links: [CAP-009, G-016]
title: Bind proposal intent review to committed input
---

# Bind proposal intent review to committed input

Cliewen assembles a proposal review packet from Git commits and checks the resulting report against its input digest. A separate reviewer supplied by the host assesses the proposal and produces the report. The maintainer decides the disposition of findings. The [intent review design](../capabilities/CAP-009-product-intent/design.md) defines the exchange, and the [workflow design](../design/README.md) locates it before implementation.

The [provider pilot](../analysis/AN-040-review-provider-pilot.md) found that provider exit codes did not establish completeness or readiness. A built-in command that launched a particular provider would also inherit its runtime and require adopters to install it. A committed, portable packet lets Cliewen check the exact inputs while the host selects a reviewer. Independence and the quality of the assessment remain matters for the maintainer.
