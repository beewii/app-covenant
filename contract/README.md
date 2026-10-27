# Common provisioning contract

Status: shared draft `0.1.0-draft.3` for Beewii applications. This directory
defines the target API independently of each application's implementation.
Verify compatibility per profile; passing `provisioning` does not certify the
full contract. See [coverage boundaries](evolution.md) for the runner's scope
and application testing responsibilities.

This contract directory is self-contained within App Covenant.
Its normative files do not depend on Go packages or application implementations.

| File | Purpose |
| --- | --- |
| [openapi.yaml](openapi.yaml) | OpenAPI 3.1.1 operations relative to an instance base URL |
| [schemas/resources.schema.json](schemas/resources.schema.json) | Request, normalized representation, key, and response schemas |
| [schemas/events.schema.json](schemas/events.schema.json) | Closed CloudEvents profile for the seven resource families |
| [protocol.md](protocol.md) | Normative transport, normalization, concurrency, and errors |
| [synchronization.md](synchronization.md) | Normative lists, publication, recovery, and webhook protocol |
| [evolution.md](evolution.md) | Compatibility, accepted decisions, and coverage boundaries |
| [examples/index.json](examples/index.json) | Fixture expectations and schema pointers |
| [conformance.md](conformance.md) | Requirements, conformance scenarios and runner coverage |
| [validation.md](validation.md) | Static validation procedure and its limits |
| [extensions/service-binding.md](extensions/service-binding.md) | Service binding extension, outside the draft, and its [schema](extensions/service-binding.schema.json) |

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
