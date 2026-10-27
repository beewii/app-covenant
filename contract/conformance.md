# Conformance matrix and harness

These are conformance scenario specifications for the common draft. The root
README documents the `provisioning` runner and its deferred observations. All
requirement and scenario IDs are stable within this draft. A scenario's presence
here does not mean the runner executes every required oracle. See
[coverage boundaries](evolution.md) for application testing responsibilities.

## Requirement and coverage matrix

Runner coverage below describes the `provisioning` profile. Deferred checks
require application tests or additional runner capabilities. Static validation
checks artifacts independently of runtime reports. Results from one application
do not certify other consumers.

| Requirement | Normative reference | Scenarios | Runner coverage |
| --- | --- | --- | --- |
| R-01: Discovery and compatibility | [Discovery](protocol.md#discovery-and-authority-r-01-r-02) | S-01, S-02 | Manifest gates writes; relative prefix checked; controlled tests cover incompatible manifests |
| R-02: Transport and authority | [Authority](protocol.md#discovery-and-authority-r-01-r-02) | S-03, S-04, S-05 | Real TLS, request IDs and URI budgets; logs and rejected-write state require application fixtures |
| R-03: Resource keys and isolation | [Resources](protocol.md#resources-and-keys-r-03), [Teams](protocol.md#teams-r-03) | S-06, S-09, S-10 | PUT representations, keys, conflicts and team parents checked; GET/list isolation and routing deferred |
| R-04: Strict bodies and normalization | [Strict bodies](protocol.md#strict-bodies-and-normalization-r-04) | S-07, S-08 | HTTP normalization, validation and limits checked; durable rejection effects require application fixtures |
| R-05: Atomic and idempotent writes | [Complete writes](protocol.md#complete-writes-and-last-owner-r-05-r-06) | S-06, S-11, S-17 | PUT responses and normalized retries checked; durable state, timestamps and events deferred |
| R-06: Last-owner protection | [Last owner](protocol.md#complete-writes-and-last-owner-r-05-r-06) | S-12, S-13 | Bootstrap and concurrent transition responses checked; durable state requires application fixtures |
| R-07: ETags and preconditions | [ETag](protocol.md#etag-and-preconditions-r-07) | S-14, S-15, S-16 | Deferred |
| R-08: Stable errors | [Errors](protocol.md#errors-r-08) | S-03 through S-16, S-22 | Errors for implemented checks covered; cursor and precondition errors deferred |
| R-09: Resource enumeration | [Lists](synchronization.md#lists-r-09) | S-18, S-19 | Deferred |
| R-10: Event semantics | [Event profile](synchronization.md#event-profile-and-atomic-publication-r-10-r-11), [Instance-written locale](synchronization.md#instance-written-locale) | S-17, S-23, S-27, S-30 | Deferred; local/provisioning coexistence and instance-written locale need application fixtures |
| R-11: Atomic and isolated publication | [Publication](synchronization.md#event-profile-and-atomic-publication-r-10-r-11), [Instance-written locale](synchronization.md#instance-written-locale) | S-20, S-21, S-28, S-30 | Deferred; transaction barriers, rollback and database-role checks need application fixtures |
| R-12: Cursor and retention behavior | [Cursors](synchronization.md#cursor-capture-and-event-pages-r-12) | S-20, S-22 | Deferred |
| R-13: Consumer reconstruction | [Reconstruction](synchronization.md#reconstruction-algorithm-r-13) | S-19, S-22, S-23, S-24 | Deferred; requires consumer fixtures |
| R-14: Signed delivery and recovery | [Webhooks](synchronization.md#webhook-delivery-profile-r-14) | S-25, S-26 | Deferred; subscription management is outside the draft |
| R-15: Compatibility and evolution | [Versions](evolution.md#versions-r-15) | S-01, S-24, S-27, S-29 | Exact draft negotiation checked; static artifacts and runner faults tested separately; extension/coexistence checks deferred |

## Harness prerequisites and result rules

The runner accepts an instance base URL, CA trust, an authorized client
certificate/key, supported contract version, and a verification profile (`provisioning` by default).
Run against disposable data only. The consumer fixture must prepare its
storage, apply migrations and start a real listener with a generated test CA. Test rejected certificates with real TLS,
not only fabricated handler state. Keep a second tenant with colliding keys
and a second authorized URI for isolation and rate-limit tests.

Stateful tests retain a reconstructed map keyed by instance, family, and full
immutable key. Compare normalized representations to fresh authoritative GETs
after writers stop and publication catches up. Count unique event IDs rather
than deliveries. Report expected/actual status, code, key, profile and scenario;
redact certificates, secrets, email and name values from failure logs.

Publication tests require controlled transaction barriers on two database
connections, rollback injection, and deterministic retention expiry. These are
test-fixture capabilities, never public contract endpoints. A test requiring
an unavailable capability is skipped with a reason and does not count as a
pass. For timestamp-based conditions, advance the test clock by at least one
microsecond between distinct versions. Separately record the accepted timestamp
collision limitation rather than asserting a revision counter.

## Provisioning scenarios

| ID | Setup and action | Required oracle |
| --- | --- | --- |
| S-01 | Read valid, missing, malformed and unsupported manifests; attempt console reconciliation | Only exact supported draft permits writes; otherwise zero PUT attempts and an explicit incompatibility result |
| S-02 | Run identical fixtures with base prefixes `/v1` and `/v2`, preserving contract_version | Same relative routes and results; prefix never changes compatibility |
| S-03 | Connect with allowed cert, no cert, untrusted/expired cert, zero/two URI SANs, wrong URI, and matching CN only; try forwarded cert headers | Only one authorized URI on a verified certificate succeeds; handshake rejection has no JSON requirement; request-time denial uses 403 and the error envelope |
| S-04 | Supply valid ID, uppercase ID, 31/33 characters, nonhex, multiple headers, or no ID on successes and errors | Valid ID echoed unchanged; all other inputs replaced with 32 lowercase hex characters; selected ID correlates logs without logging rejected input |
| S-05 | Exceed a configured URI budget; use another URI; wait for Retry-After and retry | 429 rate_limited and positive Retry-After; no state change on rejected requests; second URI has its own budget; document replica-local scope |
| S-06 | For each of seven families, create, change every mutable field, GET for readback verification, repeat, suspend/reactivate | All PUT outcomes are 200 normalized bodies; omitted display_name and locale clear them; a supported locale is returned unchanged; roles never default; keys unchanged; no implicit related resources or onboarding email |
| S-07 | Run normalization fixtures for every family; trim/lowercase slugs/email/hostnames, trim names, roles and locale; padded statuses including member exception | Exact documented normalized output; member padded status and uppercase enums rejected; Unicode is not NFC/IDNA-rewritten |
| S-08 | Unknown property, missing required field/role, wrong type, null, non-canonical locale, extra JSON value, malformed media type, trailing whitespace, boundary-sized body, byte-limit text | Matching 400 or 415 code; no mutations. A valid JSON object padded to exactly 1048576 bytes is accepted; 1048577 fails invalid_json. Names at 200 UTF-8 bytes pass, 201 fail; email 320/321 and display_name 200/201 behave likewise. Slug 63/64, hostname 253/254 and labels 63/64 enforce ASCII bounds |
| S-09 | Reuse tenant slug, tenant-local email/org slug, organization-local team slug, hostname across tenants, organization/member UUID in a foreign tenant, or team UUID in another organization or tenant; repeat after suspension | 409 conflict without owning-tenant details; distinct tenants may reuse an email or organization slug; distinct organizations may reuse a team slug; GET/list isolation holds (read checks deferred by the runner) |
| S-10 | Use missing/foreign parents, including a team of another organization and a tenant member without organization membership for team memberships; use suspended parents; malformed/uppercase UUIDs, reserved hostname, IP, port, trailing dot, and domain whose tenant/domain is suspended | Correct 400/404 envelope; no cross-tenant or cross-organization association; a suspended organization membership still admits a team membership; only explicit active domain plus active tenant resolves publicly; suspended resources remain readable by control plane |
| S-11 | Repeat an identical PUT, including differently cased/spaced inputs that normalize identically | Same normalized representation and durable state; stable ETag; no new event (ETag and event checks deferred by the runner) |
| S-12 | Bootstrap without owners; add first tenant owner and first organization owner; attempt demotion and suspension separately; add a second owner and retry | Bootstrap permitted; last-owner transitions return 409 last_owner without mutation; transition with another active owner succeeds; parent suspension remains permitted |
| S-13 | With exactly two owners, concurrently demote/suspend each using different members or memberships, without If-Match | At most one owner-removing operation succeeds; at least one active owner remains in each tested scope. Also test mixed role/status changes and the case of an inactive second owner |

For S-08, a byte-valid email fixture need only satisfy the existing `@` rule;
do not accidentally impose a stricter email library. Build complete body sizes
by adding trailing whitespace to an otherwise valid object. For byte strings,
use both ASCII and multibyte characters, including 100 versus 101 U+00E9
characters in a name. The latter has 202 bytes despite only 101 characters.

## Read, publication and synchronization scenarios

| ID | Setup and action | Required oracle |
| --- | --- | --- |
| S-14 | GET/PUT/list all families; repeat normalized no-ops; sign in or attach a principal to an existing member; perform local no-op in a separate standalone fixture | GET shape equals PUT; list representation and ETag correspond atomically; unrelated sign-in/attachment and no-ops preserve ETag; genuine changes derive from microsecond updated_at |
| S-15 | PUT with current weak tag, same opaque strong spelling, tag list containing match, stale tag, malformed header, or `*`; include nonexistent unit and identical body with stale tag | Current weak/strong/list match succeeds; stale or missing unit returns 412; malformed syntax returns 400; `*` only succeeds on existing unit; no-op does not bypass stale condition |
| S-16 | Race distinct writes with the same ETag, then repeat without If-Match | Condition checked with mutation atomically; normally one 200/one 412 with distinct timestamp fixture; unconditional final state is one complete serialized write, never mixed fields |
| S-17 | Each family: creation, multi-field update, identical normalized retry, and rolled-back change | Exactly one created event, one updated event, zero no-op/rollback events; required references match; no email/name/representation anywhere; one request ID can correlate work without deduplicating it |
| S-18 | Enumerate >1000 items with limits omitted, 1, 1000, 0, 1001, fractional; rename mutable fields between pages; tamper/change scope or limit of cursor | Default 100/max 1000, invalid bounds 400; immutable ascending keys with exactly one occurrence of continuously present rows; next_cursor null ends traversal; wrong-scope/tampered cursors 400 |
| S-19 | Capture C0, start lists, insert keys before/after continuation; add a tenant with children; change names, statuses, roles and email mid-traversal; replay from C0 | Newly created parents trigger child discovery; reconstruction converges after writers stop; no use of a cursor captured after traversal |
| S-20 | Allocate n in transaction A and n+1 in B; commit B first; capture cursor and query feed while A is open; then commit A. Repeat with A rolled back | Horizon never passes unsettled n; after settlement feed exposes n then n+1, or only n+1 after rollback; no lost event from a cursor captured during the barrier; no claim of commit-order numbering |
| S-21 | Inject rollback after resource/audit/publication operations; attempt cross-tenant publication as public DB role; run CLI mutation; read tenant audit | No partial durable effects; forged publication rejected; CLI has reserved URI actor; URI actor does not break audit reader; journal and publication reference one committed fact |
| S-22 | Expire feed/list cursors, including a completely purged feed; resume; expire C0 during bootstrap | 410 cursor_expired triggers fresh C0 and complete rebuild, never silent truncation; valid empty feed returns resumable cursor; malformed/wrong endpoint cursor returns 400; no incomplete generation becomes authoritative |
| S-23 | Crash after applying a page but before checkpoint, resend a page/event and a webhook, delay an earlier GET until after a newer one | Duplicates harmless by key and source/id; apply before checkpoint; delayed reads cannot regress state; event ETag need not equal newer GET ETag; count facts by event ID, not ETag |
| S-24 | Add an unknown extension event; fail a required resource GET transiently; return unexpected 404 for an existing reference | Unknown unrelated type reported and checkpointed without loop; known resource failure retains checkpoint until repaired/rebuilt; no fabricated tombstone or silent missing state |

Application tests must exercise S-17, S-20 and S-21 against a publication
fixture and verify their publicly observable behavior through HTTP.
Preload an instance before publication is enabled, then run S-19/S-22 to verify
that list enumeration recovers resources lacking historical creation events.
The success criterion is equality of reconstructed current state, not zero
duplicate deliveries or matching historical event ETags.

## Delivery, coexistence and harness checks

| ID | Capability | Setup and action | Required oracle |
| --- | --- | --- | --- |
| S-25 | Webhook signatures | Verify a signature over exact body bytes; change one byte; replay a stale/future timestamp; rotate two secrets; retry after lost acknowledgement | Tampered/stale requests rejected, current trusted signature accepted, overlap accepts either secret, retries preserve event ID with refreshed attempt timestamp, no duplicate effects |
| S-26 | Consumer recovery | Stop console for one hour; drop all webhook deliveries; resume before and after feed retention expires | Autonomous polling resumes durable cursor or rebuilds after 410 without manual intervention; eventual state equality independent of webhook success |
| S-27 | Writer coexistence | Enable agreed ownership/coexistence mode, race local console with provisioning; local role+status change and no-op | Shared owner and precondition invariants; distinct local facts preserved; no no-op events; eventual convergence. Deferred by the runner; application fixtures must explicitly enable supported concurrent writers |
| S-28 | Publication progress | Hold an allocating transaction open during several publish attempts, then release it; exercise restart and committed records from both journals | Horizon may stall but eventually advances; no unseen lower record can appear behind a checkpoint; persisted source/id stay stable across restart |
| S-29 | Runner fault detection | Run against intentionally faulty targets (unknown-field acceptance, omitted events, stale-condition acceptance, broken horizon); package runner with a pinned contract version | Readable scenario failures and nonzero exit; no false pass from skipped capabilities; packaging and CI consumption documented before integration |
| S-30 | Instance-written locale | Under control-plane ownership of `member`, change a member's `locale` through the application's own interface; choose the stored value again; clear it; inject a rollback after the change; then PUT another `locale` from the control plane. In a control-plane fixture, choose different locales in two instances concurrently in both delivery orders, choose a locale while a control-plane PUT to that instance is unanswered, and lose a PUT response | One `member.updated.v1` with a request ID the control plane did not issue, GET returns the new canonical `locale`, every other field unchanged and still refused locally; no event for the repeated choice; clearing omits `locale`; a rolled-back change exposes no state or event; the control-plane PUT then replaces `locale`. The control-plane fixture adopts the value and writes it to a second instance with `If-Match` without rewriting the first, re-reads and adopts after `412`, never adopts a read-back its recorded write explains, defers an event that arrives during an unanswered PUT and then adopts the choice it reports, settles a lost response by retrying, and leaves every instance on the last adopted value. Deferred by the runner; application and control-plane fixtures must enable the scenario explicitly |

Out of scope: custom roles/catalogue, team roles, slug/identity search,
adoption/remapping, explicit provider identities, delete/tombstone/purge API,
and business resources.
Application extensions in these areas do not add endpoints to the common draft
or expand the runner's coverage.
