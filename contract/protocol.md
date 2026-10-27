# Provisioning protocol

## Discovery and authority (R-01, R-02)

The console configures an HTTPS base URL for each instance, including its path
prefix. Append contract paths to that prefix: a base ending in `/v1` produces
`/v1/manifest`; one ending in `/v2` produces `/v2/manifest`. Neither prefix
declares compatibility. Do not infer a contract version from an application
release or a route. The configured endpoint is trusted configuration.

`GET /manifest` returns `name` (application name), `version` (application
release, not necessarily SemVer), and `contract_version` (the contract release).
All three are nonempty strings. The console MUST read and validate the
manifest before any write and after an instance upgrade or reconnection. This
draft requires exact support for `0.1.0-draft.3`. Missing, malformed, unknown,
or unsupported contract versions stop writes and report incompatibility; a
legacy instance without a manifest is not conformant. The minimal manifest
does not advertise resources, custom roles, identity providers, or ownership.

All operations require TLS 1.3, a verified server certificate, and a valid
client certificate from the configured client CA. The client certificate MUST
have exactly one URI SAN, exactly matching an authorized URI. Common Name,
forwarded certificate headers, cookies, and bearer tokens convey no authority.
The URI grants instance-wide control-plane access, including suspended
resources; it is not a tenant-scoped browser identity. Certificate failures
normally fail the handshake with no HTTP body. A request-time authorization
failure returns `403 client_certificate_rejected`.

`X-Request-ID` is exactly 32 lowercase hexadecimal characters. Accept a single
valid incoming value unchanged; absent, multiple, uppercase, or malformed
values cause generation of 16 random bytes encoded as lowercase hex. Invalid
values are not logged. Echo the selected value on every HTTP response,
including errors, and correlate logs and mutation audit records with it.
Clients MUST use random identifiers, without personal data. TLS failures have
no response header. This identifier is not an idempotency key.

Rate limiting MUST apply per authorized URI SAN. Limits are
deployment settings, not compatibility constants. A process-local budget is
per replica and may reset on restart; it is not a fleet-wide quota. A rejected
request has no mutation and returns `429 rate_limited` with `Retry-After` as a
positive integer number of seconds. Clients back off with jitter.

## Resources and keys (R-03)

| Resource | Unit path | Immutable key | PUT fields |
| --- | --- | --- | --- |
| Tenant | `/tenants/{tenantID}` | `tenant_id` | `slug`, `name`, `status` |
| Domain | `/tenants/{tenantID}/domains/{hostname}` | `tenant_id`, `hostname` | `status` |
| Organization | `/tenants/{tenantID}/organizations/{organizationID}` | `tenant_id`, `organization_id` | `slug`, `name`, `status` |
| Member | `/tenants/{tenantID}/members/{memberID}` | `tenant_id`, `member_id` | `email`, optional `display_name`, optional `locale`, `tenant_role`, `status` |
| Membership | `/tenants/{tenantID}/organizations/{organizationID}/members/{memberID}` | `tenant_id`, `organization_id`, `member_id` | `role`, `status` |
| Team | `/tenants/{tenantID}/organizations/{organizationID}/teams/{teamID}` | `tenant_id`, `organization_id`, `team_id` | `slug`, `name`, `status` |
| Team membership | `/tenants/{tenantID}/organizations/{organizationID}/teams/{teamID}/members/{memberID}` | `tenant_id`, `organization_id`, `team_id`, `member_id` | `status` |

The console generates canonical lowercase UUIDs for tenants, organizations,
members, and teams. UUID syntax is `8-4-4-4-12` hexadecimal characters; no UUID version
or variant restriction is imposed. Uppercase, braces, and surrounding whitespace
are rejected. Memberships and team memberships have no separate UUID. Domains use a normalized
hostname, never a UUID.

Tenant slugs and hostnames are instance-unique. Organization slugs and member
emails are unique within a tenant. Team slugs are unique within an
organization; other organizations may reuse them. Organization and member UUIDs
cannot be reassigned across tenants; team UUIDs cannot be reassigned across
tenants or organizations. A foreign resource collision returns generic
`409 conflict`, without disclosing its owning tenant. Missing or foreign
parents for a membership, team, or team membership return
`404 parent_not_found`. GET of a missing or
foreign unit returns `404 not_found`. Child lists require an existing parent;
an existing parent with no children returns an empty page.

PUT cannot move a resource to another parent. Changing a slug or email does
not change the key. Suspension retains all keys and uniqueness reservations.
There is no deletion, tombstone, adoption, or identity reassignment operation.
Suspending a parent does not rewrite children's declared statuses. Control-plane
GET and lists include both statuses even when application access is suspended.

Tenant routing MUST use explicit domain records: an active domain pointing to
an active tenant resolves that tenant. Never derive tenancy from a hostname
pattern or tenant slug. The shared application hostname is reserved. Public
host-routing cache propagation is operational behavior, separate from these
control-plane reads. Lookup by slug or `(issuer, subject)` is a later extension.

## Teams (R-03)

A team groups members of one organization. Teams are flat: a team has no
parent team, and a member may belong to several teams of the organization. The
parents of a team membership are its team, which MUST belong to the path's
organization, and the organization membership with the same `member_id` in
that organization. Either parent missing or foreign returns
`404 parent_not_found`; a member without that organization membership is a
missing parent even when the tenant member exists. The parent organization
membership may have any status.

Team memberships carry no role. The common draft defines no team owner,
team-scoped role, or last-owner rule for teams, so no team transition returns
`409 last_owner`. Who may manage a team in a local console is application
policy; applications may attach their own team settings as extensions outside
this draft. Removal from a team is declared with `status=suspended`. Suspending
a team, an organization membership, or a member leaves team membership
statuses unchanged, consistent with the rule above. Effective access through
a team is application behavior and requires every relevant level to be active.

## Strict bodies and normalization (R-04)

PUT requires `Content-Type: application/json`; media-type parameters such as
`charset=utf-8` are accepted. A body MUST be one JSON object with only declared
fields and correct JSON types. Trailing whitespace is accepted; a second JSON
value, unknown field, malformed JSON, or oversized body is `400 invalid_json`.
The limit is 1,048,576 bytes, inclusive, across the entire body, including
whitespace. Preserve this error status rather than introducing a 413.
Required absent fields or invalid normalized values are
`400 invalid_representation`. Null is not a representation or a field value.
Duplicate property names and incorrectly cased property names are not portable
input and MUST NOT be emitted by a console; this draft adds no server rejection
guarantee for those two legacy decoder edge cases.

Apply normalization before validation and comparison with stored state:

| Field | Normalization | Validation after normalization |
| --- | --- | --- |
| `slug` | Trim Unicode whitespace, lowercase | 1-63 ASCII letters `a-z`, digits, or interior hyphens; first/last alphanumeric |
| `name` | Trim Unicode whitespace | 1-200 UTF-8 bytes; no U+0000-U+001F or U+007F |
| `hostname` | Trim Unicode whitespace, lowercase | 1-253 ASCII bytes; DNS labels of 1-63 bytes, same alphabet/boundaries as slug; no IP address, scheme, port, path, trailing dot, or shared application hostname |
| `email` | Trim Unicode whitespace, lowercase | 1-320 UTF-8 bytes, contains `@`, no U+0000-U+001F or U+007F |
| `display_name` | Trim Unicode whitespace | 0-200 UTF-8 bytes; no U+0000-U+001F or U+007F |
| `locale` | Trim Unicode whitespace | Empty, or a canonical language tag: 2-3 lowercase letters, then optionally `-` and a 4-letter script with only its first letter uppercase, then optionally `-` and a 2-letter uppercase or 3-digit region; at most 12 ASCII bytes |
| `status` (except member) | Trim Unicode whitespace | Exactly `active` or `suspended` |
| `status` (member) | None | Exactly `active` or `suspended` |
| `tenant_role` | Trim Unicode whitespace | Exactly `owner` or `member`, required |
| `role` | Trim Unicode whitespace | Exactly `owner`, `admin`, or `member`, required |

The member status exception preserves the existing auth-context validation.
Roles and statuses are never lowercased.

Unicode whitespace trimming and lowercase mapping follow the existing Go
`strings.TrimSpace` and `strings.ToLower` behavior. Do not add NFC normalization,
IDNA conversion, or provider-specific email rewriting. Internationalized
hostnames must already be ASCII (for example, punycode). Email validation is
deliberately the existing minimal check, not JSON Schema `format: email` or
mailbox verification. All decoded text must be valid UTF-8.

`maxLength` counts Unicode characters in JSON Schema, not UTF-8 bytes. The
normalized schemas use character upper bounds plus `x-maxUtf8Bytes` annotations;
implementations and semantic tests MUST enforce the byte limit separately.
Request string schemas allow surrounding whitespace and uppercase that are
normalized by the server; their structural validity alone is insufficient.

Omitting `display_name` clears it. An empty normalized display name is omitted
from the returned member representation.

`locale` is the person's preferred language for the application's interface.
Omitting it clears it, and an empty normalized value is omitted from the
returned representation, like `display_name`. Its case is significant and never
rewritten: `fr-FR` is valid, `fr-fr`, `FR` and `fr_FR` are
`400 invalid_representation`. Variants, extensions and private-use subtags are
outside this draft. An application keeps any valid tag and serves the closest
language it supports, falling back to its default; it never rejects a valid tag
because it does not offer that language.

`locale` is the one member field an instance MAY also change itself, including
while the control plane owns the `member` family: a person can choose their
language in any application. Such a local change writes only `locale`, sets a
value valid under the rule above or clears it, and publishes its event as
described in
[Instance-written locale](synchronization.md#instance-written-locale). Every
other member field stays owned as before. A later control-plane PUT replaces
`locale` like any other field: the last write wins.

All other member fields are required; no implicit role or status default is
permitted. Member writes only declare the
tenant account: no identity binding, invitation email, or implicit membership
is created. Explicit `(issuer, subject)` binding is outside this draft.

## Complete writes and last owner (R-05, R-06)

PUT creates or replaces all mutable fields and returns `200` with the
normalized representation, without IDs or timestamps in the body. GET returns
exactly the same representation shape. One successful write is atomic. An
identical normalized PUT has no state, timestamp, audit, or publication effect.
A lost response can therefore be retried. Without a precondition, the last
serialized writer wins; request arrival order is not promised.

Reject a transition that removes the last active tenant owner
or the last active organization owner with `409 last_owner`. Tenant owners
are member records with `tenant_role=owner` and `status=active`. Organization
owners are membership records with `role=owner` and `status=active`. These are
separate declared-state counts, matching the local console's current rule:
parent suspension or the member's status does not rewrite membership status
or redefine the organization's count. This is not a guarantee that an owner
can sign in while ancestors or the account are suspended.

Check both role demotion and suspension. Counts and writes MUST be serialized
within the affected tenant or organization so concurrent attempts to remove
different owners cannot both succeed. Do not rely on a count before the
transaction. Failed transitions produce no event. Bootstrap is allowed while
no owner has yet been added: creating the tenant, organization, ordinary
members, and ordinary memberships before the first active owner is valid.
Once an active owner exists, no successful owner-removing transition may leave
its scope with zero active owners. Suspension of the tenant or organization
itself is still allowed.

## ETag and preconditions (R-07)

Every successful unit GET and PUT MUST return `ETag`. Each list item carries
the same validator as its representation. Encode it as
`W/"u-<unix-microseconds>"`, where the decimal integer is the resource's
`updated_at` in microseconds since the Unix epoch. For example,
`W/"u-1790812800123456"`. Preserve all six subsecond digits in the derivation;
HTTP dates rounded to seconds are unsuitable. Treat the token as opaque.

An unchanged normalized representation MUST retain its ETag. Sign-in, identity
attachment, or other changes outside the representation MUST NOT change it.
No-op local console writes must obey this rule too. Two updates can share a
microsecond timestamp: this contract accepts that collision risk. ETags are not
sequence numbers and need not increase with commit order. This draft does not promise
perfect conflict detection in a timestamp collision.

An optional `If-Match` on PUT accepts `*` or a comma-separated list of valid
HTTP entity tags. `*` requires an existing resource. Otherwise an existing
resource matches if any supplied tag has the same opaque value as the current
tag, ignoring `W/`. Both weak and strong spellings of that value match. A
nonexistent resource or stale condition returns `412 precondition_failed`,
even if the requested body would be a no-op. Malformed conditions return
`400 invalid_precondition`. A condition never creates a missing resource.

This weak comparison under `If-Match` is the contract's explicit deviation from
[RFC 9110 section 13.1.1](https://www.rfc-editor.org/rfc/rfc9110.html#section-13.1.1),
which requires strong comparison. The origin must evaluate it; do not delegate
it to an intermediary with standard HTTP precondition semantics. Authentication
and request validation precede it. Compare and mutate atomically under the
same resource/scope lock; evaluate last-owner protection before committing.
Two distinct concurrent updates using one ETag normally yield one 200 and one
412; the documented microsecond collision remains a limitation.

## Errors (R-08)

Errors use `{"error":{"code":"...","message":"..."}}` and
`Content-Type: application/json`. Codes are stable machine values. Messages
are English, may evolve, and never contain database details or another
tenant's identifiers. Clients branch on code and status, not message text.

| HTTP | Code | Meaning |
| --- | --- | --- |
| 400 | `invalid_json` | Body decoding, unknown field, or 1 MiB limit |
| 400 | `invalid_representation` | Required field, key, enum, or normalized field invalid |
| 400 | `invalid_hostname` | Domain hostname invalid or reserved |
| 400 | `invalid_precondition` | Malformed If-Match syntax |
| 400 | `invalid_cursor` | Malformed, tampered, or wrong-scope cursor |
| 400 | `invalid_parameter` | Invalid limit, missing required query, or unsupported query parameter |
| 403 | `client_certificate_rejected` | Request-time certificate authorization failed |
| 404 | `not_found` | Unit, route, or unsupported method not found |
| 404 | `parent_not_found` | Parent missing or unavailable in the requested scope |
| 409 | `conflict` | Unique key collision or forbidden reassignment |
| 409 | `last_owner` | Transition would remove the last active owner |
| 410 | `cursor_expired` | A previously valid cursor can no longer be resumed |
| 412 | `precondition_failed` | If-Match does not match current state |
| 415 | `unsupported_media_type` | PUT media type missing, malformed, or unsupported |
| 429 | `rate_limited` | Retry after the supplied Retry-After delay |
| 500 | `internal_error` | Unexpected server failure without diagnostic disclosure |

No 201 or 204 write response is used. Unsupported methods retain the current
404 behavior. On 409 or 412, re-read and reconcile deliberately. On network
failure, 429, or 500, retry with backoff; a conditional retry may return 412
after the original write succeeded. Never treat an error as permission to
discard a precondition silently.
