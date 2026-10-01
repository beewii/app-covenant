# Compatibility and delivery

## Versions (R-15)

`openapi: 3.1.1` identifies the specification format. `info.version` and the
manifest's `contract_version` identify this contract: `0.1.0-draft.1`.
The manifest's `version` identifies the application. The base URL prefix has
no version-negotiation meaning. Event type suffix `.v1` versions a payload
meaning, independently of all of these.

Draft compatibility is exact-match only. A future stable release will use
major/minor/patch versions, with breaking changes in a major release. The
console must maintain an explicit supported set/range and select only request
shapes accepted by the advertised version; a newer version is not automatically
supported. Release notes and conformance results accompany each release.

Request objects are closed. Adding even an optional request property is
incompatible with older instances that reject unknown fields. It needs a new
negotiated contract version; do not send the new shape to old instances. New
required fields, changed normalization, removed fields, changed meanings,
expanded required enum handling, or strengthened limits also require an
explicit compatibility decision and usually a major release after stability.

Consumers should ignore unknown response properties. The schemas in this
release describe exactly what its producers emit, rather than mandating strict
future response decoding. Adding a response property can be compatible if
older consumers ignore it. New unrelated event types may be compatible when
consumers can report and skip them while continuing their cursor. Changes to
an existing event's meaning require a new type version; a producer must retain
the known notifications needed to synchronize existing resource families.
Do not add emails or full representations to the thin event profile.

## Accepted decisions

| Decision | Preserved outcome |
| --- | --- |
| D1 | Console-generated UUIDs; natural domain and compound membership keys |
| D2 | UUID identifies a member resource; `(issuer, subject)` identifies a principal; email is the current pre-provisioning fallback; explicit binding and one-account-per-principal rules await phase 6 |
| D3 | Full-state PUT, optional If-Match with the documented weak comparison, ETag derived from microsecond updated_at, last writer wins otherwise |
| D4 | Suspension now; scheduled deletion and retention-based purge later; unique keys remain reserved |
| D5 | CloudEvents envelope and Standard Webhooks delivery profile |
| D6 | Exclusive internal user/URI actor, including reserved URI treatment for CLI and later erased actors |
| D7 | Explicit sequence and publication horizon, gaps allowed, no commit-order promise |
| D8 | Transactional publication table outside tenant RLS, protected against forged cross-tenant writes |

## Delivery boundaries

| Phase | Required outcome | Status in this delivery |
| --- | --- | --- |
| 0a, documentation | This specification, schemas, examples, and scenario/matrix definitions | Delivered as a draft |
| 0a, harness | Executable black-box runner, faulty-target checks, packaging/version pinning and CI consumption choice | Standalone runner and CI delivered locally; consumer CI pin awaits private repository publication |
| 0b | Five PUTs conform; real mTLS tests; minimal manifest; request IDs; rate limiting; concurrent last-owner protection | go-saas local profile passes: 297 passed, 0 failed/blocked, 24 deferred; exit 0 |
| 1 | Transactional audit/publication; effective-write events; rollback and reversed-commit guarantees | Target documented here |
| 2 | Unit GETs, ETags, lists, cursor capture, replay, retention/410, conditional PUT | Target documented here |
| 3 | Signed delivery, autonomous console recovery, worker/secret lifecycle and subscription design | Wire protocol only here |
| 4 | Full manifest catalogue and business resource extension conventions | Out of scope |
| 5 | Adoption, resource ownership, simultaneous local-console and provisioning writes | Concurrency scenario explicitly deferred |
| 6 | Explicit identity, account/principal uniqueness and provider logout | Out of scope |
| 7 | Deletion, purge and retained audit actors | Out of scope |

The go-saas local run on 2026-10-01 passes all applicable `0b` assertions,
including request IDs, strict bodies, rate limiting and concurrent last-owner
protection. Application tests also check durable values, timestamps and
rejected writes. The consumer target now requires harness exit code 0.

GET, ETag, publication and later-phase behavior remain outside this result.
Each Beewii application must verify its own implementation against the draft.
Phase 0a consumer CI closure still requires publication and an immutable pin.
