# Compatibility and coverage

## Versions (R-15)

`openapi: 3.1.1` identifies the specification format. `info.version` and the
manifest's `contract_version` identify this contract: `0.1.0-draft.3`.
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

## Changes in 0.1.0-draft.3

This draft adds the optional member `locale`: a canonical language tag for the
person's preferred interface language, written by the control plane with the
rest of the member, also writable by an instance as described below, and
returned by GET. A change is an ordinary member update,
so the event profile gains no type. Every other request shape and meaning is
unchanged from `0.1.0-draft.2`. An instance at `0.1.0-draft.3` accepts a member
without `locale`, so a console that supports both drafts writes the
`0.1.0-draft.2` shape unchanged and adds `locale` only for instances that
advertise `0.1.0-draft.3`.

The draft also lets an instance change a member's `locale` itself, so a person
can choose their language in any application: the instance publishes one
`member.updated.v1` with its own request ID, and a control plane adopts the
value it reads back and writes it to the other instances with `If-Match`
instead of rewriting it. `locale` is the only member field shared this way; every other field keeps
the family's owner. This amendment was made before any consumer implemented
`0.1.0-draft.3`, so the version is unchanged.

## Changes in 0.1.0-draft.2

This draft adds the `team` and `team_membership` families: unit PUT and GET,
per-organization team lists, per-team membership lists, their event types, and
runner coverage in the existing provisioning scenarios. Every other request
shape and meaning is unchanged from `0.1.0-draft.1`, but exact-match draft
negotiation means consoles and instances move to `0.1.0-draft.2` together.

## Accepted technical decisions

| Subject | Preserved outcome |
| --- | --- |
| Resource keys | Console-generated UUIDs; natural domain and compound membership and team membership keys |
| Member and principal identity | UUID identifies a member resource; `(issuer, subject)` identifies a principal; email is the pre-provisioning fallback; explicit binding and one-account-per-principal rules are outside this draft |
| Replacement and concurrency | Full-state PUT, optional If-Match with the documented weak comparison, ETag derived from microsecond updated_at, last writer wins otherwise |
| Resource lifecycle | Suspension retains unique keys; scheduled deletion and retention-based purge require an extension |
| Event delivery | CloudEvents envelope and Standard Webhooks delivery profile |
| Audit actors | Exclusive internal user/URI actor; reserved URI treatment for CLI and, in a lifecycle extension, erased actors |
| Publication ordering | Explicit sequence and publication horizon, gaps allowed, no commit-order promise |
| Publication isolation | Transactional publication table outside tenant RLS, protected against forged cross-tenant writes |
| Teams | Flat organization-scoped teams; a team membership requires the member's organization membership; no team roles, owners, or last-owner rule; removal by suspension |
| Member locale | Optional member field; canonical tag without variants or extensions; any valid tag is kept and the application serves the closest supported language; the only member field an instance may also write while the control plane owns the family, published as `member.updated.v1` with the instance's own request ID and adopted by the control plane, which handles each member one step at a time, unless its own recorded write explains the read-back; propagated from the current desired value with `If-Match` and re-read on `412`; last write wins; no dedicated event type |
| Service bindings | Extension outside the draft, no version negotiation: the [service binding](extensions/service-binding.md) resource is served only by applications that consume a provider, keyed by tenant and provider application ID, written by the control plane, never carrying a credential, and enabled by discovery or configuration; the draft, its runner and its closed manifest and event profile are unchanged |

## Coverage boundaries

The contract specifies more than the runner verifies. A successful
`provisioning` report covers only its applicable assertions. Deferred and
blocked checks never count as passed, and one application's results do not
certify other consumers.

| Capability | Contract scope | Runner coverage and application responsibility |
| --- | --- | --- |
| Contract artifacts | OpenAPI, schemas, examples and scenario definitions | `make validate` checks static consistency; it does not prove runtime behavior |
| Discovery, mTLS, request IDs and rate limiting | Required | Runner checks HTTP/TLS behavior; application tests verify log correlation and rejected writes without mutation |
| Seven resource PUTs, normalization, strict bodies, conflicts, team parents and last-owner protection | Required | Runner exercises S-01-S-13, including concurrent owner transitions; application tests verify durable state and side effects |
| Unit GET, ETags, lists, cursor capture, replay, retention and conditional PUT | Required | Deferred by the runner; application tests must cover reads, concurrency and reconstruction |
| Transactional audit/publication and effective-write events | Required | Deferred by the runner; application fixtures must test rollback, isolation, reversed commit order and publication progress |
| Signed webhooks and autonomous consumer recovery | Delivery wire protocol specified | Deferred by the runner; applications own delivery/recovery tests and subscription, worker and secret lifecycle design |
| Simultaneous local-console and provisioning writes | Scenario S-27 specifies shared invariants when coexistence is supported | Deferred by the runner; applications define ownership and test concurrent writers |
| Full discovery catalogue, business resources, team roles and settings, adoption, explicit identities, provider logout, deletion and purge | Application extensions outside this draft | No runner certification; each application documents and tests its extensions |

The runner's own controlled-server and fault-injection tests exercise discovery
gating, transport failures and the implemented provisioning checks. They do not
establish coverage for deferred read, event or recovery scenarios.

Each Beewii application must verify its implementation against the draft and
keep extension coverage separate. CI consumers pin an immutable App Covenant
commit. Publish runner interface changes before updating the consumer pin and
validate the paired conformance check; sibling checkouts support local testing.
