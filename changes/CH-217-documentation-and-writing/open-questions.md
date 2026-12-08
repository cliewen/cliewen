---
id: CH-217-open-questions
type: open-questions
title: Open questions for documentation and writing configuration
status: resolved
links: [CH-217]
---

# Open questions for documentation and writing configuration

## How should adopters get a Mermaid parser?

The review found that advisory Mermaid checking by default could repeatedly report incomplete results on a standard installation containing only the Go binary. A local probe worked using the source project's existing guide dependencies. It did not establish portability of that parser on ordinary installations.

The maintainer chose opt-in Mermaid checking with an explicitly provisioned, version-pinned parser. Cliewen will expect Mermaid 11.16.0 and accept its trusted package directory only as a command argument. The checker reports incomplete when the requested parser is missing, incompatible or times out, and skips parser startup when no selected document contains a Mermaid fence.
