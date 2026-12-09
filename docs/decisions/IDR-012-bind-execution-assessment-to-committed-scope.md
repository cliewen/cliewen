---
id: IDR-012
type: decision
status: inferred
links: [CAP-002, AC-264, AN-043]
title: Bind execution assessment to the test scope committed with the revision
author: agent
accepted-by: []
---

# Bind execution assessment to the test scope committed with the revision

An absent runner cannot describe the tests it should have run. Commit the expected executable identities per runner alongside the reference manifest and load both from the revision being assessed. Reuse the manifest's producer, path, and subject identity so that a passing result cannot stand in for another executable with the same criterion or proof type. Treat test outcomes as runner-supplied claims and keep assessment optional and independent of corpus validation. [Execution assessment design](../design/README.md)
