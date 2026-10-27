# Lists, events, and recovery

## Lists (R-09)

Each collection path is its unit path without the final key segment. Memberships
are listed within one organization at
`/tenants/{tenantID}/organizations/{organizationID}/members`. Teams are listed
within one organization at
`/tenants/{tenantID}/organizations/{organizationID}/teams`, and team memberships
within one team at
`/tenants/{tenantID}/organizations/{organizationID}/teams/{teamID}/members`.
There is no instance-wide or tenant-wide membership, team, team membership, or
domain collection in this draft.

`limit` is an integer from 1 to 1000, default 100. Zero, negative, noninteger,
or above-maximum values are `400 invalid_parameter`, not silently clamped.
`cursor` is absent for the first page and opaque thereafter. Empty cursors are
invalid. A list page contains `items` and `next_cursor`; each item contains
`key`, `representation`, and `etag`. `next_cursor: null` terminates that
traversal. No total count or event cursor appears on a resource list.

Sort ascending by immutable canonical key: tenant UUID, hostname within a
tenant, organization UUID within a tenant, member UUID within a tenant, and
the organization/member pair for memberships (organization is fixed by the
path), team UUID within an organization, and member UUID within a team for
team memberships. Compare canonical ASCII strings bytewise, not using locale collation.
Names, slugs, emails, status, and ETags never participate in ordering.

Continuation means strictly after the last returned key. Cursors MUST be
tamper-evident and bound to the issuing instance, collection, parent scope,
and page size; changing those parameters returns `400 invalid_cursor`. Clients
repeat the same effective limit. Invalid syntax or a token for a different
endpoint is also 400. A recognized token outside retention is
`410 cursor_expired`. A list cursor and an event cursor are not interchangeable.
Retention duration is deployment policy; this draft promises no fixed duration.

Lists are not a database snapshot across pages. Every resource present for an
entire traversal appears exactly once in that traversal. A newly inserted key
before the continuation point may be absent; a new key after it may appear.
An update may appear in its old or new state. Each individual item MUST pair
the representation with its own ETag atomically. Replay covers these races.

## Event profile and atomic publication (R-10, R-11)

The [event schema](schemas/events.schema.json) defines a JSON CloudEvents
profile. Required attributes are `specversion`, `id`, `source`, `type`, `time`,
`datacontenttype`, `sequence`, `requestid`, and `data`. The wire specversion is
`1.0`. `source` is a stable absolute URI identifying the instance, independent
of the API prefix; it must survive endpoint moves. The configured application
base URL may seed it, but changing that URL must not silently change identity.
Event IDs are UUIDs unique within the source. Deduplicate by `(source, id)`.
`time` records the fact's timestamp, not delivery time or a sorting key.
`sequence` is a decimal string, avoiding loss in clients with 53-bit numbers.
`requestid` uses the transport request ID syntax; non-HTTP mutations generate
one locally. No actor identity is exposed in the public event envelope.

`data` contains only `resource_type`, `key`, and `etag`. Keys include the
tenant and, where needed, organization and member IDs or hostname. The ETag
describes the resulting resource version at the event's write. No email,
name, representation, identity claim, or secret is allowed anywhere in this
closed profile. References are still identifiers and must be access-controlled.

| Family | PUT event types | Local-console fact types |
| --- | --- | --- |
| `tenant` | `tenant.created.v1`, `tenant.updated.v1` | `tenant.status_changed.v1` |
| `tenant_domain` | `tenant_domain.created.v1`, `tenant_domain.updated.v1` | `tenant_domain.status_changed.v1` |
| `organization` | `organization.created.v1`, `organization.updated.v1` | `organization.status_changed.v1` |
| `member` | `member.created.v1`, `member.updated.v1` | `member.status_changed.v1`, `member.tenant_role_changed.v1` |
| `organization_membership` | `organization_membership.created.v1`, `organization_membership.updated.v1` | `organization_membership.granted.v1`, `organization_membership.role_changed.v1`, `organization_membership.status_changed.v1` |
| `team` | `team.created.v1`, `team.updated.v1` | `team.status_changed.v1` |
| `team_membership` | `team_membership.created.v1`, `team_membership.updated.v1` | `team_membership.granted.v1`, `team_membership.status_changed.v1` |

Local creation uses the corresponding `created.v1` type except membership
and team membership grants, which use `granted.v1`. The public `member` vocabulary maps existing
internal `account.*` facts without exposing a storage table name. An
[instance-written locale](#instance-written-locale) is the one local change
published with a PUT event type, `member.updated.v1`: the type does not tell
which writer made the change, and only the control plane's own records do.

Each effective PUT creates exactly one event, even if several fields change.
An identical normalized PUT creates none. Local-console operations preserve
distinct facts: changing membership role and status emits two events with
distinct IDs and sequence values, referring to the same resulting ETag. Local
no-ops create none. Do not collapse several facts merely because they share a
resource, request ID, or ETag. Scenario S-27 specifies concurrency checks for
applications that support simultaneous local and provisioning writers.

Resource change, audit fact, and publication record MUST commit atomically;
rollback exposes none. Internal audit retains the authenticated URI SAN or
local actor separately from the event payload. The actor must be exclusively
an internal user or URI, including a reserved non-certificate URI for CLI
actions. The publication table remains outside tenant RLS and is populated in
the same transaction. Its write boundary must prevent cross-tenant forged facts
from the public role. A restricted trigger is one implementation approach;
this requirement adds no public endpoint.

Publish in sequence order only when every lower allocated sequence has
committed or been abandoned. A committed higher sequence waits behind an
unsettled lower one. An aborted transaction can leave a gap; gap-free numbering
and commit-order numbering are NOT guaranteed. Publication must eventually
advance after outstanding transactions settle. A client must never advance
past an event that can become visible later. `MAX(sequence)` over visible
rows alone cannot establish this horizon.

### Instance-written locale

When an instance changes a member's `locale` itself, the change, its audit fact
and its publication commit atomically like any local fact; a rollback exposes
none of them. It emits exactly one `member.updated.v1` for the member, with a
request ID the instance generated. It never reuses a request ID received from
the control plane. Both kinds of request ID share one syntax, so this guarantee
is behavioral: an observer cannot check it from the event. Choosing the value
already stored is a no-op and emits nothing. A person may also clear their
choice: the instance then stores the empty value, the representation omits
`locale`, and the application serves its default language.

A control plane that writes members keeps, durably, a desired representation of
each member: the one it last wrote or adopted. For each instance it also keeps
the ETag that its last successful PUT of that member returned, recorded durably
in the same step as that PUT's outcome. It handles each member one step at a
time across all instances: an event, a read-back or a PUT for a member starts
only after the previous one for that member is answered. An event that arrives
meanwhile waits, and the control plane does not checkpoint past it until it is
handled. A PUT whose response is lost stays unanswered until the control plane
retries it with the same body and condition and gets an answer.

An event whose ETag is the one recorded for the control plane's last PUT to
that instance is its own write. After any other member event, the control plane
reads the member back. A read-back equal to the desired representation records
its ETag as the control plane's own. It MUST adopt the returned `locale`,
including its absence, as the person's choice when the representation differs
from its desired representation only by `locale` and its ETag is not the one
recorded for its last PUT to that instance. Any other difference is handled by
its own reconciliation rules, outside this draft.

Adopting records the value as desired, then writes the desired representation
to every other instance that supports this draft, never back to the instance
that changed it. Each PUT is built from the desired representation when it is
sent, never from an earlier one, and carries `If-Match` with the ETag the
control plane last read from or recorded for that instance. A
`412 precondition_failed` means the member changed there meanwhile: the control
plane reads it back and applies the adoption rule before writing again, so a
choice made concurrently in that instance is adopted instead of overwritten,
and the other instances are then written with that newer value. Because each
member is handled one step at a time and each PUT carries the current desired
value, every instance that supports this draft ends on the last value the
control plane adopts once its writes are answered. The event stays an
invalidation notice: the value is always read by GET, never carried in the
event.

## Cursor capture and event pages (R-12)

`GET /events/cursor` returns `{"cursor":"<opaque published horizon>"}`,
including on an empty instance. It captures the highest safe published horizon,
not the highest allocated or merely committed number.

`GET /events?cursor=...&limit=...` requires that event cursor and uses the same
limit bounds as lists. The cursor denotes an exclusive lower bound. A page
contains `items` (events in increasing sequence order), `next_cursor` (always
a nonempty string), and `has_more` (boolean). The page MUST NOT skip a
published event after its input cursor. When truncated, `next_cursor` denotes
the last delivered position; otherwise it may advance through settled gaps to
the captured published horizon. `has_more` reports whether that horizon has
more items. False means caught up to that response's horizon, not end of feed.
An empty page has `has_more: false`, with a cursor equal to or safely beyond
the input position. Poll again from `next_cursor`.

Event cursors are instance/feed-bound and independent of page size; consumers
may change `limit` between polls. No tenant or type filters are offered, so a
single cursor covers all seven families and tenants. Tokens must distinguish
invalid input (400) from an expired recognized position (410). Purging must
retain sufficient low-watermark information to detect lost history even if
the publication table becomes empty. A cursor must never be silently reset to
the earliest retained event. Neither cursor capture nor feed pages refresh
the history represented by an old position.

Delivery is at least once: restarting from a previous checkpoint or receiving a
webhook can repeat an event. Repeating a request may return more newly
published events; it need not be byte-identical. Consumers MUST durably apply
work before persisting the returned checkpoint. Never checkpoint a page whose
required resource re-reads have failed.

## Reconstruction algorithm (R-13)

1. Verify the manifest and capture C0 from `/events/cursor` BEFORE the first
   resource list. Store it with a new reconstruction generation.
2. Enumerate all tenants, then each tenant's domains, organizations, and
   members, then every organization's memberships and teams, then every team's
   memberships. Include suspended rows.
   Store entries by immutable key with the returned representation and ETag.
3. Consume `/events` starting from C0. For each referenced key, GET the current
   resource; the event body is an invalidation notice, never a past state to
   apply. A newly discovered tenant, organization, or team also triggers
   enumeration of its child collections. Their concurrent changes are still covered by C0.
4. Apply those reads durably and then checkpoint `next_cursor`. Serialize
   reads/applies per key, or reject outdated in-flight completions, so a slow
   earlier read cannot overwrite a later one. Do not order ETags numerically.
5. When caught up, publish the new generation and continue polling. New writes
   may keep arriving: success is convergence after writes and publication
   settle, not equality to a fictitious cross-page snapshot.

On any `410`, abandon the incomplete traversal or old checkpoint, capture a
fresh C0, and rebuild ALL collections into a fresh generation. Replace the old
generation only after replay; merging a partial rebuild into old state is not
sufficient. If retention expires during a rebuild, repeat it. Deployment must
allow enough retention for a practical rebuild; no fixed throughput SLA is
specified here.

A replay GET may return a version newer than the event ETag. Store that current
version; never require historical GET support. In this version there is no
delete, so an authenticated GET of a committed event reference returning 404
is an inconsistency, not a tombstone: retry, report, and resynchronize without
silently advancing past unresolved work. Unknown extension event types must
be reported and checkpointed without an infinite retry loop; they cannot
replace required known events for these seven families in a compatible version.

## Webhook delivery profile (R-14)

This specifies the delivery wire protocol. Subscription endpoints are outside
this draft.
Use HTTPS POST with a single structured CloudEvent and
`Content-Type: application/cloudevents+json`. Verify the receiver's TLS
certificate; do not follow redirects. Bound connection time and response size.

Follow [Standard Webhooks 1.0.0](https://github.com/standard-webhooks/standard-webhooks/blob/main/spec/standard-webhooks.md):
`webhook-id` stays stable across retries; `webhook-timestamp` is the attempt's
Unix seconds. Sign the exact bytes `id.timestamp.body` using HMAC-SHA256.
Decode the base64 secret after removing `whsec_`. Send base64 signatures as
`v1,<signature>` in `webhook-signature`, space-separated during rotation.
Validate against a trusted secret in constant time before parsing the body.

This profile uses the CloudEvent UUID as webhook ID. The receiver rejects
timestamps more than 300 seconds in the past or future and deduplicates
authenticated `(source, id)` values. Retries refresh the attempt timestamp and
signature, preserving the event and ID. During rotation sign with both old and
new secrets, then retire the old after receiver cutover. Accept either valid
signature during overlap. Acknowledge durable acceptance with 2xx; retries
must tolerate duplicate acknowledgements and lost responses.

The console MUST poll the feed on startup, reconnection, and periodically
without waiting for a webhook. After an hour offline it resumes its durable
feed cursor or rebuilds on 410. Webhooks do not advance that cursor and are
not required for correctness. Retry schedules, subscription CRUD, storage of
secrets, and delivery metrics are application implementation responsibilities.
