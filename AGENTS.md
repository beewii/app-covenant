# App Covenant development

Read README.md and the affected package doc.go before editing. The normative
contract is contract/openapi.yaml, its schemas, protocol.md, synchronization.md
and evolution.md. Preserve the draft version and the accepted technical decisions in evolution.md
unless explicitly changing the contract with consumers. Keep code and documentation in English with
ASCII punctuation; Unicode test data is intentional.

Use the Go standard library for the harness. Never import application packages
or depend on consumer applications, PostgreSQL, or this directory's location. Python
validators are isolated development tools. No nested Go module. No reference
SaaS implementation in tests: use controlled responses and injected faults.

Discovery must gate every write. Never provide a bypass. Verify TLS, refuse
redirects, bound request and execution duration, and redact diagnostics. Do not
claim deferred or blocked coverage as passed. Run make verify before completion.
