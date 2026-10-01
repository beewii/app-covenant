# Conformance matrix and harness

These are executable-harness specifications. The root README documents the
implemented phase 0b subset and explicitly deferred observations. All
scenario IDs are stable within this draft. A phase names the earliest runtime
gate, not a claim that the current instance passes. Static artifact checks
belong to documentation phase 0a. Full target conformance includes phases 0b,
1, and 2; phase 3 delivery and phase 5 coexistence are separately reported.

## Requirement and evidence matrix

Finding IDs refer to the go-saas audit dated 2026-10-01. Descriptions below
retain the evidence when this directory is extracted. Xolo has not been
audited. Findings about future implementation do not imply application
changes in this documentation delivery.

| Requirement | Normative section | Audit finding and observed gap | Scenarios | Phase |
| --- | --- | --- | --- | --- |
| R-01 | protocol: Discovery | C-14: no manifest despite strict request decoding; C-52: go-saas `/v1` and Xolo `/v2` cannot declare compatibility | S-01, S-02 | 0b |
| R-02 | protocol: Authority | C-02: no real listener harness; C-17: request ID never read; C-18: no provisioning limiter | S-03, S-04, S-05 | 0b |
| R-03 | protocol: Resources | C-11: resource UUID differs from identity; C-12: unique keys survive suspension; C-26: new reads needed; C-54: explicit domain table must be common | S-06, S-09, S-10 | 0b writes; 2 reads |
| R-04 | protocol: Strict bodies | C-14: unknown fields are rejected; existing byte limits and normalization must survive extraction | S-07, S-08 | 0b |
| R-05 | protocol: Complete writes | C-02: provisioning persistence untested; C-19: upserts do not yet emit facts | S-06, S-11, S-17 | 0b; events in 1 |
| R-06 | protocol: Last owner | C-15: provisioning can remove last owner; bootstrap means transition protection, not mandatory owner on creation | S-12, S-13 | 0b, including concurrency |
| R-07 | protocol: ETag | C-04: unrelated writes change updated_at; C-05: weak If-Match deviates from RFC; C-53: no separate revision counter | S-14, S-15, S-16 | 2 |
| R-08 | protocol: Errors | C-15, C-17, C-18: new stable errors/headers needed | S-03 through S-16, S-22 | 0b; cursor/condition errors in 2 |
| R-09 | synchronization: Lists | C-27: existing ordering uses mutable fields; C-26: GET shape must equal PUT | S-18, S-19 | 2 |
| R-10 | synchronization: Profile | C-06: thin identifiers only; C-19: one PUT event versus distinct local facts; C-20: two internal journals; C-24: local no-op events | S-17, S-23, S-27 | 1; coexistence in 5 |
| R-11 | synchronization: Publication | C-08: CLI actor; C-09: reversed commit order and gaps; C-10: unsafe public publication writes; C-21: legacy audit reader cannot read URI actors; C-22: actor crosses contexts | S-20, S-21, S-28 | 1 |
| R-12 | synchronization: Cursors | C-23: retention mechanism missing; C-28: horizon must precede lists | S-20, S-22 | 2 |
| R-13 | synchronization: Reconstruction | C-28: lists are not a snapshot; C-29: replay has duplicates | S-19, S-22, S-23, S-24 | 2 |
| R-14 | synchronization: Webhooks | C-07: no new library required; C-31: secrets need isolation; C-32: autonomous polling required; C-34: latency measurement absent; C-35: new outbound network path | S-25, S-26 | 3 protocol; subscription design deferred |
| R-15 | evolution | C-13: harness packaging/CI unresolved; C-14: request additions incompatible; C-16: simultaneous writers impossible today; C-38: custom role catalogue deferred | S-01, S-24, S-27, S-29 | 0a artifacts; 0b negotiation; 5 coexistence |

## Harness prerequisites and result rules

The runner accepts an instance base URL, CA trust, an authorized client
certificate/key, supported contract version, and an explicitly selected phase.
Run against disposable data only. In go-saas, create the three database roles
before migrations, build assets before the binary, and start a real managed
listener with a generated test CA. Test rejected certificates with real TLS,
not only fabricated handler state. Keep a second tenant with colliding keys
and a second authorized URI for isolation and rate-limit tests.

Stateful tests retain a reconstructed map keyed by instance, family, and full
immutable key. Compare normalized representations to fresh authoritative GETs
after writers stop and publication catches up. Count unique event IDs rather
than deliveries. Report expected/actual status, code, key, phase and scenario;
redact certificates, secrets, email and name values from failure logs.

Publication tests require controlled transaction barriers on two database
connections, rollback injection, and deterministic retention expiry. These are
test-fixture capabilities, never public contract endpoints. A test requiring
an unavailable capability is skipped with a reason and does not count as a
pass. For timestamp-based conditions, advance the test clock by at least one
microsecond between distinct versions. Separately record the accepted D3
collision limitation rather than asserting a revision counter.

## Phase 0b scenarios

| ID | Setup and action | Required oracle |
| --- | --- | --- |
| S-01 | Read valid, missing, malformed and unsupported manifests; attempt console reconciliation | Only exact supported draft permits writes; otherwise zero PUT attempts and an explicit incompatibility result |
| S-02 | Run identical fixtures with base prefixes `/v1` and `/v2`, preserving contract_version | Same relative routes and results; prefix never changes compatibility |
| S-03 | Connect with allowed cert, no cert, untrusted/expired cert, zero/two URI SANs, wrong URI, and matching CN only; try forwarded cert headers | Only one authorized URI on a verified certificate succeeds; handshake rejection has no JSON requirement; request-time denial uses 403 and the error envelope |
| S-04 | Supply valid ID, uppercase ID, 31/33 characters, nonhex, multiple headers, or no ID on successes and errors | Valid ID echoed unchanged; all other inputs replaced with 32 lowercase hex characters; selected ID correlates logs without logging rejected input |
| S-05 | Exceed a configured URI budget; use another URI; wait for Retry-After and retry | 429 rate_limited and positive Retry-After; no state change on rejected requests; second URI has its own budget; document replica-local scope |
| S-06 | For each of five families, create, change every mutable field, GET when phase 2 is available, repeat, suspend/reactivate | All PUT outcomes are 200 normalized bodies; omitted display_name clears it; roles never default; keys unchanged; no implicit related resources or onboarding email |
| S-07 | Run normalization fixtures; trim/lowercase slugs/email/hostnames, trim names and roles; padded statuses including member exception | Exact documented normalized output; member padded status and uppercase enums rejected; Unicode is not NFC/IDNA-rewritten |
| S-08 | Unknown property, missing required field/role, wrong type, null, extra JSON value, malformed media type, trailing whitespace, boundary-sized body, byte-limit text | Matching 400 or 415 code; no mutations. A valid JSON object padded to exactly 1048576 bytes is accepted; 1048577 fails invalid_json. Names at 200 UTF-8 bytes pass, 201 fail; email 320/321 and display_name 200/201 behave likewise. Slug 63/64, hostname 253/254 and labels 63/64 enforce ASCII bounds |
| S-09 | Reuse tenant slug, tenant-local email/org slug, hostname across tenants, or organization/member UUID in a foreign tenant; repeat after suspension | 409 conflict without owning-tenant details; distinct tenants may reuse an email or organization slug; GET/list isolation holds in phase 2 |
| S-10 | Use missing/foreign parents, malformed/uppercase UUIDs, reserved hostname, IP, port, trailing dot, and domain whose tenant/domain is suspended | Correct 400/404 envelope; no cross-tenant association; only explicit active domain plus active tenant resolves publicly; suspended resources remain readable by control plane |
| S-11 | Repeat an identical PUT, including differently cased/spaced inputs that normalize identically | Same normalized representation and durable state; stable ETag in phase 2; no new event in phase 1 |
| S-12 | Bootstrap without owners; add first tenant owner and first organization owner; attempt demotion and suspension separately; add a second owner and retry | Bootstrap permitted; last-owner transitions return 409 last_owner without mutation; transition with another active owner succeeds; parent suspension remains permitted |
| S-13 | With exactly two owners, concurrently demote/suspend each using different members or memberships, without If-Match | At most one owner-removing operation succeeds; at least one active owner remains in each tested scope. Also test mixed role/status changes and the case of an inactive second owner |

For S-08, a byte-valid email fixture need only satisfy the existing `@` rule;
do not accidentally impose a stricter email library. Build complete body sizes
by adding trailing whitespace to an otherwise valid object. For byte strings,
use both ASCII and multibyte characters, including 100 versus 101 U+00E9
characters in a name. The latter has 202 bytes despite only 101 characters.

## Phase 1 and phase 2 scenarios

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

Phase 1 executes S-17, S-20 and S-21 against the publication fixture before
the feed exists. Repeat their public-observable parts through HTTP in phase 2.
Preload an instance before publication is enabled, then run S-19/S-22 to verify
that list enumeration recovers resources lacking historical creation events.
The success criterion is equality of reconstructed current state, not zero
duplicate deliveries or matching historical event ETags.

## Later phases and harness checks

| ID | Phase | Setup and action | Required oracle |
| --- | --- | --- | --- |
| S-25 | 3 | Verify a signature over exact body bytes; change one byte; replay a stale/future timestamp; rotate two secrets; retry after lost acknowledgement | Tampered/stale requests rejected, current trusted signature accepted, overlap accepts either secret, retries preserve event ID with refreshed attempt timestamp, no duplicate effects |
| S-26 | 3 | Stop console for one hour; drop all webhook deliveries; resume before and after feed retention expires | Autonomous polling resumes durable cursor or rebuilds after 410 without manual intervention; eventual state equality independent of webhook success |
| S-27 | 5 | Enable agreed ownership/coexistence mode, race local console with provisioning; local role+status change and no-op | Shared owner and precondition invariants; distinct local facts preserved; no no-op events; eventual convergence. Explicitly deferred because current managed/standalone modes prohibit simultaneous writers |
| S-28 | 1 | Hold an allocating transaction open during several publish attempts, then release it; exercise restart and committed records from both journals | Horizon may stall but eventually advances; no unseen lower record can appear behind a checkpoint; persisted source/id stay stable across restart |
| S-29 | 0a harness follow-up | Run against intentionally faulty targets (unknown-field acceptance, omitted events, stale-condition acceptance, broken horizon); package runner with a pinned contract version | Readable scenario failures and nonzero exit; no false pass from skipped capabilities; packaging and CI consumption documented before integration |

Out of scope: custom roles/catalogue, slug/identity search, adoption/remapping,
explicit provider identities, delete/tombstone/purge API, and business resources.
Their audit findings remain future work; this matrix does not invent endpoints
or certify those phases.
