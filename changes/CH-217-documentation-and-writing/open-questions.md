---
id: CH-217-open-questions
type: open-questions
title: Open questions for documentation and writing configuration
status: open
links: [CH-217]
---

# Open questions for documentation and writing configuration

## How should adopters get a Mermaid parser?

The review found that advisory Mermaid checking by default could repeatedly report incomplete results on a standard installation containing only the Go binary. A local probe worked using the source project's existing guide dependencies. It did not establish portability of that parser on ordinary installations.

The recommended first implementation keeps ordinary installations unchanged and makes Mermaid checking opt-in through an explicitly provisioned parser. Report incomplete when a requested parser is missing, incompatible or times out. Verify that Markdown with no Mermaid fences never starts the parser. Other options are to bundle a maintained parser across supported platforms, or to defer the Mermaid category until a portable implementation is available. The choice changes the adopter's installation or default experience and needs maintainer direction before the checker is implemented.
