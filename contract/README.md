# Common provisioning contract

Status: shared draft `0.1.0-draft.1`, prepared on 2026-10-01. This directory
describes the target, not the API currently implemented by go-saas. Xolo's
code has not been inspected; its maintainers must validate this draft before
either application claims compatibility. The independent phase 0b harness is
delivered at the module root; it does not add application endpoints or migrations.

This contract directory is self-contained within App Covenant.
Its normative files do not depend on Go packages or the surrounding audit.

| File | Purpose |
| --- | --- |
| [openapi.yaml](openapi.yaml) | OpenAPI 3.1.1 operations relative to an instance base URL |
| [schemas/resources.schema.json](schemas/resources.schema.json) | Request, normalized representation, key, and response schemas |
| [schemas/events.schema.json](schemas/events.schema.json) | Closed CloudEvents profile for the five resource families |
| [protocol.md](protocol.md) | Normative transport, normalization, concurrency, and errors |
| [synchronization.md](synchronization.md) | Normative lists, publication, recovery, and webhook protocol |
| [evolution.md](evolution.md) | Compatibility, accepted decisions, and delivery boundaries |
| [examples/index.json](examples/index.json) | Fixture expectations and schema pointers |
| [conformance.md](conformance.md) | Requirement-to-audit matrix and future harness scenarios |
| [validation.md](validation.md) | Static validation procedure and its limits |

MUST, MUST NOT, SHOULD, and MAY express requirements. OpenAPI defines the wire
surface; JSON Schema defines structural constraints; the prose additionally
defines normalization, UTF-8 byte limits, transactions, and temporal behavior.
A schema-valid document is not necessarily a valid operation. Implementations
must satisfy all three. Conflicting statements are draft defects, not a choice
of behavior for implementers.

Authoritative format references:

- [OpenAPI 3.1.1](https://spec.openapis.org/oas/v3.1.1.html).
- [JSON Schema 2020-12 validation](https://json-schema.org/draft/2020-12/json-schema-validation).
- [RFC 9110, If-Match](https://www.rfc-editor.org/rfc/rfc9110.html#section-13.1.1).
- [CloudEvents 1.0.2](https://github.com/cloudevents/spec/blob/v1.0.2/cloudevents/spec.md), using wire `specversion: "1.0"`.
- [Standard Webhooks 1.0.0](https://github.com/standard-webhooks/standard-webhooks/blob/main/spec/standard-webhooks.md), consulted on 2026-10-01.

The original go-saas `docs/audit/` remains preserved historical evidence in
that application repository. Finding IDs in
the conformance matrix refer to that audit; their meaning is reproduced here
so extraction does not require copying it.
